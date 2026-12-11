# 구조와 책임 범위

**한국어** | [English](en/architecture.md)

```text
Charging Station (station.Station, 또는 다른 구현)
      │ OCPP-J WebSocket
      ▼
  csms.Server ── session, timeout, CALL correlation, shutdown
      │
      ▼
  csms.Router ── version + Action dispatch, middleware
      │
      ▼
 Typed handler ── generated request / confirmation
      │
      ▼
Application ── DB, cache, queue, authorization, billing, PKI
```

라이브러리는 WebSocket, OCPP-J frame, schema 검증, typed routing, session lifecycle과
동시성 제어를 담당한다. 애플리케이션은 충전기·EVSE·connector·transaction 저장, idToken
승인, 예약, smart charging 정책, 과금, 인증서 발급과 firmware 배포를 담당한다.

`v16`, `v201`, `v21`은 공식 Schema에서 생성된 단일 패키지다. request와 confirmation은
`protocol.Payload`를 구현한다. `profiles/ocpp16`, `profiles/ocpp201`, `profiles/ocpp21`은
자주 쓰는 Action과 BootNotification registration gate를 제공하는 선택적 convenience
계층이다. wrapper가 없는 Action도 `csms.Handle`과 `csms.Call`로 사용할 수 있다.

`Session`과 내부 WebSocket은 서버가 소유한다. 애플리케이션은 raw frame을 쓰지 않고 typed
API를 사용해야 pending CALL, unique ID와 응답 상관관계가 유지된다.

## 충전기 쪽

```text
Application ── 충전 제어, 계측, 설정 저장
      │
      ▼
 station.Call / station.Handle ── generated request / confirmation
      │
      ▼
 station.Station ── 접속, 재연결, keepalive, CALL correlation
      │ OCPP-J WebSocket
      ▼
CSMS (csms.Server, 또는 다른 구현)
```

`station`은 `csms`와 코드를 공유하지 않고, 생성 타입과 `protocol` codec만 함께 쓴다.
`Station` 하나가 충전기 하나이며, 여러 대를 운영하는 것은 애플리케이션이 관리한다.
연결이 끊긴 동안의 메시지는 보관하지 않으므로, 오프라인 큐가 필요하면 애플리케이션이
구현한다.

## 메시지 타입

버전별 타입은 `req`, `conf` 하위 패키지 없이 단일 패키지에 있습니다.

```go
import (
    "github.com/seanlee0923/ocpp/v16"
    "github.com/seanlee0923/ocpp/v201"
    "github.com/seanlee0923/ocpp/v21"
)
```

모든 생성 메시지는 `protocol.Payload`를 구현합니다.

```go
var payload protocol.Payload = v201.BootNotificationRequest{}

payload.ActionName()
payload.Version()
payload.Direction()
payload.SchemaName()
err := payload.Validate()
```
