# 운영 환경 구성

**한국어** | [English](en/production.md)

## HTTP와 종료

`csms.Server`를 `http.Server`의 Handler로 사용하고 프로세스 signal에서 먼저
`csms.Server.Shutdown`, 이어서 `http.Server.Shutdown`을 호출한다. shutdown context에는
업무 handler가 정리될 충분한 deadline을 둔다.

## 제한과 timeout

- `ReadLimit`: 비정상적으로 큰 WebSocket message 제한
- `HandshakeTimeout`: upgrade 제한
- `CallTimeout`: deadline 없는 outbound CALL 제한
- `MaxPendingCalls`: 세션별 outbound 대기 요청 상한
- `MaxConcurrentHandlers`: 세션별 inbound handler 동시 실행 상한. 1이면 도착한 순서대로
  하나씩 처리한다(2 이상은 순서를 보장하지 않는다)
- `WriteTimeout`, `PingInterval`, `PongTimeout`, `IdleTimeout`: 연결 생명주기

`PingInterval`과 `PongTimeout`은 음수로 두면 꺼진다.

0은 문서화된 기본값을 선택하지만 `IdleTimeout: 0`은 idle 감지를 비활성화한다. 그 밖의 음수 duration과
limit은 잘못된 설정으로 거부된다. `Config`는 keyed field로 작성하고 handler는 전달된 context를
DB와 외부 요청에 전파하며 무제한 background goroutine을 만들지 않는다.

After handler는 CALLRESULT 전송 뒤에도 해당 세션의 `MaxConcurrentHandlers` 슬롯을 점유한
채 등록 순서대로 동기 실행된다. callback마다 새 `CallTimeout`이 적용되므로 N개 callback의
blocking CALL은 최악에 N배까지 누적될 수 있다. 각 CALL에 짧은 개별 deadline을 사용하고
callback 수와 callback 내부의 순차 CALL 수도 작게 유지한다. 긴 작업은 bounded worker
queue로 넘긴다. 슬롯이 오래 점유되면 같은 세션의 Boot 직후 StatusNotification/Heartbeat가
지연되고 `MaxQueuedHandlers`가 가득 찰 수 있다.

## 원시 메시지 기록

`Config.OnFrame`은 송수신하는 모든 메시지의 원문을 넘긴다. 파싱에 실패한 수신 메시지도
포함되므로 충전기와의 interop 문제를 추적할 때 쓴다. `Logger`와 달리 payload가 그대로
들어 있어 idToken 같은 민감 정보를 저장·마스킹할 책임은 애플리케이션에 있다.

훅은 메시지를 처리하는 자리에서 동기로 호출되므로 응답 시간에 포함된다. 저장이 느릴 수
있으면 queue에 넣고 바로 반환한다.

```go
frames := make(chan entry, 10000)
go store(frames)

server, err := csms.New(csms.Config{
    OnFrame: func(session *csms.Session, frame protocol.Frame) {
        select {
        case frames <- entry{session.Identity(), frame.Direction, frame.Data}:
        default: // 가득 차면 버린다. 유실이 안 되면 여기서 기다리게 한다.
        }
    },
})
```

`station.Config.OnFrame`도 같다.

## 깨진 메시지

유효한 OCPP-J가 아닌 메시지를 받으면 이렇게 처리한다.

| 받은 것 | 기본 동작 |
|---|---|
| 메시지 ID를 읽을 수 있는 CALL (payload 누락, Action이 문자열이 아님, payload가 객체가 아님 등) | CALLERROR로 답하고 **연결 유지**. 1.6은 `FormationViolation`, 2.x는 `RpcFrameworkError` |
| 그 밖의 깨진 메시지 (깨진 JSON, ID를 읽을 수 없음, 배열이 아님, 형태가 틀린 응답) | 연결을 닫음 |
| 잘못된 UTF-8 | 연결을 닫음 (RFC 6455 §8.1) |
| (2.1) 잘못된 CALLRESULT, ID를 읽을 수 있음 | `CALLRESULTERROR`로 답하고 그 응답을 기다리던 `Call`을 오류로 끝냄. 연결 유지 |

CALL은 상대가 응답을 기다리고 있으므로, ID를 읽을 수 있으면 끊지 않고 어떤 메시지가 문제였는지
알려 준다.

위의 "연결을 닫음"인 메시지도 가끔 보내는 충전기가 있으면 `Config.IgnoreInvalidMessages`를 켠다.
해당 메시지만 버리고 연결을 유지하며, 잘못된 UTF-8도 마찬가지다. OCPP 2.x에서는 CALL이었을 수
있는 경우 ID를 읽을 수 없으면 `"-1"`로 `RpcFrameworkError`를 보낸다. 무엇을 받았는지는
`OnFrame`으로 확인한다.

## WebSocket 압축

OCPP 2.0.1과 2.1은 CSMS가 WebSocket 압축(RFC 7692, `permessage-deflate`)을 지원하도록 요구합니다.
`csms.Server`는 충전기가 제안할 때만 이를 협상하며, 2.0.1과 2.1 연결에만 적용합니다. 1.6은 압축을
권장하지 않아 협상하지 않습니다. 쓰지 않으려면 `Config.DisableCompression`을 켭니다.

`Config.ReadLimit`은 압축을 푼 뒤의 메시지 크기에도 적용됩니다. 압축된 프레임은 작아도 풀면 크게
부풀 수 있기 때문입니다. 한도를 넘으면 close 코드 `1009`로 연결을 닫습니다. 충전기(`station`)는
압축을 제안하지 않습니다.

## Proxy와 TLS

TLS를 reverse proxy에서 종료한다면 현재 core는 proxy header를 인증된 client certificate로
해석하지 않는다. mTLS Security Profile 3은 CSMS 프로세스가 검증된 Go TLS state를 직접 받는
구성을 기준으로 한다. origin, identity와 인증 정책은 배포 환경에 맞게 제한한다.

## 관측과 민감 정보

로그와 메트릭은 특정 라이브러리에 의존하지 않고 hook으로 연결합니다.

```go
server, err := csms.New(csms.Config{
    Router: router,
    Logger: csms.LoggerFunc(func(ctx context.Context, record csms.LogRecord) {
        // slog, zap, zerolog 등 애플리케이션 logger로 전달합니다.
    }),
})
```

```go
server, err := csms.New(csms.Config{
    Router: router,
    Metrics: csms.MetricsFunc(func(ctx context.Context, event csms.MetricEvent) {
        // Prometheus counter/histogram 등 애플리케이션 metrics로 집계합니다.
    }),
})
```

```go
mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(struct {
        Healthy bool               `json:"healthy"`
        Server  csms.ServerSnapshot `json:"server"`
    }{server.Healthy(), server.Snapshot()})
})
```

`csms.Logger`를 애플리케이션 logger에 연결할 수 있다. 기본 metadata에는 payload, password,
certificate, idToken과 handler error text가 포함되지 않는다. logger callback panic은 서버에서
격리된다.

`csms.Metrics`는 같은 원칙으로 세션 연결/해제, inbound CALL/SEND, outbound `csms.Call`의
각 단계를 관측한다. identity, OCPP version, message type, Action, 소요 시간, error code만
전달하며 payload는 포함하지 않는다. panic은 `Logger`와 동일하게 격리된다. outbound
`csms.Call`은 전송(`MetricOutboundCallSent`)과 최종 결과(완료/실패/timeout/취소/
`MaxPendingCalls` 초과 거부)를 구분해서 관측할 수 있다. `Metrics.Record`는 `Server`당
고정된 worker pool이 공유 큐를 소비하는 방식으로 dispatch되어 호출자를 블로킹하지 않는다.
느리거나 멈춘 구현체가 handler 처리나 outbound `csms.Call`의 취소 응답성을 지연시키지는
않지만, 영원히 반환하지 않는 호출은 worker 하나를 계속 점유한다. `Record`는 동시 호출에
안전해야 하고 이벤트 도착 순서를 보장하지 않으며, bounded queue가 가득 차면 초과분은
버려진다.
`Record`에는 항상 `context.Background()`가 전달된다 — timeout/cancel/shutdown을
보고하는 이벤트가 정확히 그 시점엔 원래 context가 이미 취소돼 있을 수 있어서, 원래
context를 그대로 넘기면 `ctx.Err() != nil`일 때 아무 것도 안 하는 방어적 `Record`
구현체가 그 이벤트들을 조용히 놓치게 된다. `Config.Metrics`를 설정하지 않으면 비용이 없고, 설정했을 때의
실측치는 [벤치마크](testing.md#벤치마크)를 참고한다.

`Server.Snapshot()`과 `Server.Healthy()`로 활성 세션 수, 세션별 상태, shutdown 여부를
조회할 수 있다. 라이브러리는 HTTP endpoint 형식을 강제하지 않으므로 health/readiness
probe에 필요한 경로와 payload 형식은 애플리케이션이 직접 정의한다.

`MetricEvent.Identity`(충전기 identity)는 label로 그대로 쓰면 안 된다. 충전기가 수천~수만
대인 배포에서 라벨마다 새 time series가 생겨 Prometheus 같은 cardinality-민감 백엔드에서
운영 사고로 이어질 수 있다. 어떤 배포 규모에서 identity별 라벨이 안전한지는 라이브러리가
대신 정할 수 없는 판단이라(작은 depot는 괜찮고 대형 공용망은 위험), 공식 Prometheus
adapter 패키지는 제공하지 않는다. `Identity`는 필터링/분기 조건으로만 쓰고 라벨로는 쓰지
않는 걸 권장한다.

OpenTelemetry tracing에도 전용 훅이 없다 — `csms.Router` middleware가 handler에
새 `ctx`를 넘길 수 있어서 inbound는 middleware로, outbound `csms.Call`은 호출자가
자기 `ctx`로 span을 만들어 넘기는 것만으로 충분하다. `MetricEvent.Identity`와 달리
span attribute는 값마다 영구 time series를 만들지 않으므로 identity를 attribute로
붙여도 cardinality 문제가 없다.

[`examples/structured-logger`](../examples/structured-logger)는 표준 `log/slog` 연결을,
[`examples/metrics-hook`](../examples/metrics-hook)은 in-process metrics 카운터와 상태
endpoint를, [`examples/prometheus-hook`](../examples/prometheus-hook)은 공식 adapter 없이
Prometheus counter/histogram에 cardinality-safe하게 직접 연결하는 방법을,
[`examples/otel-hook`](../examples/otel-hook)은 전용 tracing 훅 없이 middleware와
호출자 `ctx`만으로 OpenTelemetry span을 연결하는 방법을,
[`examples/graceful-shutdown`](../examples/graceful-shutdown)은 signal 기반 종료를
보여준다.

release 전에는 `go test -race ./...`와 opt-in soak를 실행하고 goroutine/heap 추이를 확인한다.
