# ocpp

**한국어** | [English](README.en.md)

[![Go Reference](https://pkg.go.dev/badge/github.com/seanlee0923/ocpp.svg)](https://pkg.go.dev/github.com/seanlee0923/ocpp)
[![CI](https://github.com/seanlee0923/ocpp/actions/workflows/ci.yml/badge.svg)](https://github.com/seanlee0923/ocpp/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/seanlee0923/ocpp/branch/main/graph/badge.svg)](https://codecov.io/gh/seanlee0923/ocpp)

OCPP 1.6, 2.0.1, 2.1을 위한 Go 라이브러리입니다. CSMS 서버(`csms`)와 충전기
클라이언트(`station`)를 제공합니다. 통신만 담당하며, DB·승인·과금 같은 업무 로직은
핸들러에서 직접 구현합니다.

## 특징

- 공식 OCA JSON Schema에서 생성한 메시지 타입. 송수신하는 모든 payload를 검증합니다.
- Action별 타입 안전 핸들러와 호출
- Security Profile 0~3 (Basic Auth, TLS, 클라이언트 인증서)
- OCPP 1.6 Security Whitepaper, OCPP 2.1 SEND 지원
- 재연결, keepalive, graceful shutdown
- 로깅·메트릭 hook (특정 라이브러리에 의존하지 않음)

## 설치

Go 1.26 이상이 필요합니다(표준 라이브러리 보안 수정을 받으려면 1.26.12 이상 권장).

```sh
go get github.com/seanlee0923/ocpp
```

## 빠른 시작

### CSMS 서버

```go
package main

import (
    "context"
    "log"
    "net/http"
    "time"

    "github.com/seanlee0923/ocpp/csms"
    "github.com/seanlee0923/ocpp/profiles/ocpp16"
    "github.com/seanlee0923/ocpp/protocol"
    "github.com/seanlee0923/ocpp/v16"
)

func main() {
    router := csms.NewRouter()
    profile, err := ocpp16.NewProfile(router)
    if err != nil {
        log.Fatal(err)
    }

    err = profile.HandleBootNotification(func(
        ctx context.Context,
        session *csms.Session,
        request v16.BootNotificationRequest,
    ) (v16.BootNotificationConfirmation, error) {
        return v16.BootNotificationConfirmation{
            CurrentTime: time.Now().UTC().Format(time.RFC3339),
            Interval:    300,
            Status:      v16.BootNotificationConfirmationStatusAccepted,
        }, nil
    })
    if err != nil {
        log.Fatal(err)
    }

    server, err := csms.New(csms.Config{
        Router:   router,
        Versions: []protocol.Version{protocol.OCPP16},
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Fatal(http.ListenAndServe(":8080", server))
}
```

충전기는 `ws://localhost:8080/CP-001`처럼 identity를 경로로 해서 접속합니다.

연결된 충전기에 요청을 보낼 때는 세션을 찾아 호출합니다.

```go
session, ok := server.Session("CP-001")
if ok {
    confirmation, err := profile.CallReset(ctx, session, v16.ResetRequest{
        Type: v16.ResetRequestTypeSoft,
    })
}
```

### 충전기 클라이언트

```go
st, err := station.New(station.Config{
    URL:             "ws://localhost:8080",
    Identity:        "CP-001",
    Version:         protocol.OCPP16,
    ReconnectPolicy: &station.ReconnectPolicy{},
})
if err != nil {
    log.Fatal(err)
}
go st.Run(ctx) // 끊기면 자동으로 다시 연결합니다

// 연결된 뒤에 호출합니다. Config.OnConnect에서 부르면 됩니다.
confirmation, err := station.Call[v16.BootNotificationRequest, v16.BootNotificationConfirmation](
    ctx, st, v16.BootNotificationRequest{ChargePointVendor: "Acme", ChargePointModel: "X1"},
)
```

실행할 수 있는 코드는 [`examples`](examples)에 있습니다.

## 테스트

다른 팀이 만든 OCPP 구현과 실제로 접속해 확인합니다.

| 우리 쪽 | 상대 | OCPP | 확인한 범위 |
|---|---|---|---|
| `station` | CitrineOS 2.1.0 | 1.6, 2.0.1, 2.1 | 메시지 교환, Security Profile 1~3 |
| `station` | SteVe 3.15.0 | 1.6 | 원격 조작, Security Whitepaper |
| `csms` | EVerest 2025.10.0 | 1.6, 2.0.1, 2.1 | 메시지 교환, 트랜잭션 (1.6은 Security Profile 1~3 포함) |

항목별 결과와 확인하지 못한 범위, 단위 테스트와 벤치마크는
[테스트 문서](docs/testing.md)에 있습니다.

## 문서

| | |
|---|---|
| 처음 | [시작하기](docs/getting-started.md) · [구조와 책임 범위](docs/architecture.md) |
| 서버 | [Inbound handler](docs/handlers.md) · [Outbound CALL](docs/outbound-calls.md) · [세션과 연결](docs/sessions.md) · [인증과 TLS](docs/security.md) |
| 충전기 | [Charging Station 클라이언트](docs/station.md) |
| 버전별 | [OCPP 1.6](docs/ocpp16.md) · [OCPP 2.0.1](docs/ocpp201.md) · [OCPP 2.1](docs/ocpp21.md) · [Boot 등록 상태](docs/registration.md) |
| 운영 | [검증과 오류 처리](docs/validation-and-errors.md) · [운영 환경 구성](docs/production.md) · [테스트](docs/testing.md) |

## API 호환성

Semantic Versioning을 따릅니다. `v0.x`에서는 공개 API가 바뀔 수 있고 변경 사항은
[CHANGELOG](CHANGELOG.md)에 기록합니다. `v1.0.0`부터는 같은 major version 안에서
source compatibility를 유지합니다.

## OCA Schema 출처

`v16`, `v201`, `v21`은 Open Charge Alliance의 공식 JSON Schema에서 생성했습니다.
[ocpp-schema-gen](https://github.com/seanlee0923/ocpp-schema-gen)으로 같은 파일을 직접
재현해 확인할 수 있습니다. 원본의 checksum은 [Schema 출처](docs/schema-sources.md)에
있으며, OCPP와 원본 Schema의 저작권은 Open Charge Alliance에 있습니다.

## 라이선스

[MIT](LICENSE)
