# 테스트

**한국어** | [English](en/testing.md)

## 외부 구현과의 상호운용 테스트

직접 만든 구현끼리만 맞추면 같은 오해를 양쪽이 공유할 수 있으므로, 다른 팀이 만든
OCPP 구현과 실제로 접속해 확인했습니다. 2026-12-11, `v0.8.0` 코드 기준입니다.

| 상대 | 종류 | 버전 |
|---|---|---|
| [SteVe](https://github.com/steve-community/steve) | CSMS | 3.15.0 |
| [CitrineOS](https://github.com/citrineos/citrineos-core) | CSMS | 2.1.0 |
| [EVerest](https://github.com/EVerest/everest-demo) | 충전기 | 2025.10.0 |

### `station` (충전기 클라이언트)

| 상대 | OCPP | 확인한 것 | 결과 |
|---|---|---|---|
| CitrineOS | 2.1 | Basic Auth 접속, 충전기→CSMS 메시지와 트랜잭션, CSMS→충전기 요청, keepalive, 재접속, 종료 | 61/61 |
| CitrineOS | 2.0.1 | 위와 같음 | 60/60 |
| CitrineOS | 1.6 | 위와 같음 | 35/38 ¹ |
| CitrineOS | 1.6, 2.0.1, 2.1 | Security Profile 2·3 접속과 메시지 교환, 틀린 비밀번호·신뢰할 수 없는 서버·인증서 없음·다른 충전기의 인증서 거절 | 통과 |
| SteVe | 1.6 | Core와 원격 조작 전반, keepalive, 재접속 | 통과 |
| SteVe | 1.6 | Security Whitepaper 메시지 11종, CSR 전송부터 서명된 인증서 수신까지 | 통과 |

¹ 나머지 3개(`LogStatusNotification`, `SignedFirmwareStatusNotification`,
`SignedUpdateFirmware`)는 CitrineOS 1.6에 구현이 없습니다. 같은 메시지는 SteVe와 통과합니다.

### `csms` (서버)

| 상대 | OCPP | 확인한 것 | 결과 |
|---|---|---|---|
| EVerest | 2.1 | `profiles/ocpp21`, CSMS→충전기 요청, 원격 시작부터 종료까지의 트랜잭션 | 통과 |
| EVerest | 2.0.1 | 위와 같음, CSMS 재시작 후 재접속 | 통과 |
| EVerest | 1.6 | `profiles/ocpp16`, 요청과 트랜잭션, Security Whitepaper 메시지 | 통과 |
| EVerest | 1.6 | Security Profile 2 접속 → 인증서 발급 → 그 인증서로 Security Profile 3 접속 | 통과 |

### 확인하지 못한 것

- OCPP 2.1에서 새로 생긴 기능 대부분(DER 제어, 주기 이벤트 스트림, 배터리 교환 등).
  테스트 상대가 지원하지 않습니다.
- `csms`의 OCPP 2.x TLS 접속은 외부 충전기와 확인하지 않았습니다(1.6에서만 확인).
- 실제 충전기 하드웨어.
- OCA 공식 인증(OCTT)은 받지 않았습니다.

## 테스트 실행

```sh
GOCACHE=/tmp/ocpp-build-cache go vet ./...
GOCACHE=/tmp/ocpp-build-cache go test ./...
GOCACHE=/tmp/ocpp-build-cache go test -race ./...
golangci-lint run ./...
```

WebSocket 통합 테스트는 로컬 loopback port를 사용합니다.

패키지 경계를 넘는 실제 실행 커버리지(생성 타입 포함)는 다음으로 측정합니다.
2026-07-19 기준 66.5%이며, `csms`/`internal` 등 손으로 작성한 핵심 패키지는 개별적으로
80%대입니다. 생성 타입 387개(`v16`/`v201`/`v21`, `DO NOT EDIT` 헤더)와 `examples/`는
분기 로직이 사실상 없거나 테스트 대상이 아니라 로컬 측정치를 낮춰 보이게 만드므로,
Codecov 배지는 `codecov.yml`에서 이 경로들을 제외하고 집계한 값을 보여줍니다.

```sh
GOCACHE=/tmp/ocpp-build-cache go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | tail -1
```

일반 suite에는 16개 세션에서 총 800개 CALL을 처리하는 bounded load와 concurrent
outbound pending-call 상한 테스트가 포함됩니다. 반복적인 비정상 연결 종료 뒤 세션,
pending call, read loop, profile 상태와 goroutine이 해제되는 회귀 테스트도 포함됩니다.
장시간 soak는 opt-in이며 종료 전후 heap/goroutine 통계를 로그로 남깁니다.

```sh
OCPP_SOAK_DURATION=30m GOCACHE=/tmp/ocpp-build-cache go test -race \
  -timeout 35m -run '^TestSessionSoak$' ./csms
```

`go test`의 기본 `-timeout`은 10분이므로 `OCPP_SOAK_DURATION`보다 긴 `-timeout`을
반드시 함께 지정해야 합니다.

## 벤치마크

frame encode/decode, schema 검증, Router dispatch와 WebSocket loopback 왕복 전체
경로에 대한 벤치마크도 있습니다.

```sh
GOCACHE=/tmp/ocpp-build-cache go test -run '^$' -bench . -benchmem ./...
```

참고용 측정치입니다(Apple M2, `-benchtime=1s -count=3`의 중앙값; 실제 수치는
하드웨어와 시스템 부하에 따라 달라집니다).

| 벤치마크 | 시간/op | 메모리/op | 할당/op |
|---|---:|---:|---:|
| `DecodeCall` | 5.85 µs | 4.8 KB | 115 |
| `EncodeCallResult` | 1.55 µs | 969 B | 21 |
| `ValidateJSONSmall` (BootNotification) | 1.37 µs | 1.8 KB | 27 |
| `ValidateJSONLarge` (배열 100개) | 57.0 µs | 55.6 KB | 1026 |
| `ValidateThenUnmarshalSmall` | 2.41 µs | 2.2 KB | 37 |
| `ValidateThenUnmarshalLarge` | 95.1 µs | 65.9 KB | 1143 |
| `RouterLookup`, 미들웨어 0개 | 16.1 ns | 0 B | 0 |
| `RouterLookup`, 미들웨어 5개 | 122.2 ns | 128 B | 6 |
| `InboundCallRoundTrip` (실제 WebSocket loopback 전체 왕복) | 30.8 µs | 6.0 KB | 86 |
| `InboundCallRoundTrip`, `Config.Metrics` 설정 (약 0%, 측정 잡음 범위) | 30.8 µs | 6.0 KB | 86 |
| `OutboundCallRoundTrip` (`csms.Call` 실제 왕복) | 35.4 µs | 12.9 KB | 202 |
| `OutboundCallRoundTrip`, `Config.Metrics` 설정 (+2.9%) | 36.5 µs | 12.9 KB | 202 |

CALL 하나를 실제 네트워크까지 왕복시켜도 30µs대이므로, OCPP처럼 충전기 한 대가
몇 분에 한 번 메시지를 보내는 저빈도 프로토콜에서는 처리량이 병목이 될 가능성이
낮습니다. 배열이 큰 payload(예: `NotifyPeriodicEventStream`)를 아주 많은 세션이
동시에 보내는 배포에서는 `ValidateJSONLarge`/`ValidateThenUnmarshalLarge` 수치를
참고하세요.

`Config.Metrics`를 설정하면 고정 워커 풀로 이벤트를 dispatch한다. 같은 실행에서
측정한 결과 inbound CALL 차이는 측정 잡음 범위였고, outbound `csms.Call`은 약 2.9%
늘었으며 두 경로 모두 allocation 수는 변하지 않았다. 실제 비용은 `Metrics.Record`
구현에 따라 달라진다. `Config.Metrics`를 설정하지 않으면 dispatch 비용이 발생하지 않는다.
