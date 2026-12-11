# ocpp

[한국어](README.md) | **English**

[![Go Reference](https://pkg.go.dev/badge/github.com/seanlee0923/ocpp.svg)](https://pkg.go.dev/github.com/seanlee0923/ocpp)
[![CI](https://github.com/seanlee0923/ocpp/actions/workflows/ci.yml/badge.svg)](https://github.com/seanlee0923/ocpp/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/seanlee0923/ocpp/branch/main/graph/badge.svg)](https://codecov.io/gh/seanlee0923/ocpp)

A Go library for OCPP 1.6, 2.0.1 and 2.1, with a CSMS server (`csms`) and a
charging station client (`station`). It handles the protocol; business logic such
as storage, authorization and billing goes in your handlers.

## Features

- Message types generated from the official OCA JSON Schemas, with every payload
  sent or received validated
- Type-safe handlers and calls per Action
- Security Profiles 0–3 (Basic Auth, TLS, client certificates)
- The OCPP 1.6 Security Whitepaper and OCPP 2.1 SEND
- Reconnection, keepalive and graceful shutdown
- Logging and metrics hooks, with no dependency on a particular library

## Installation

Requires Go 1.26 or later (1.26.12 or later recommended for standard library
security fixes).

```sh
go get github.com/seanlee0923/ocpp
```

## Quick start

### CSMS server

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

A charging station connects with its identity as the path, such as
`ws://localhost:8080/CP-001`.

To send a request to a connected station, look up its session and call it.

```go
session, ok := server.Session("CP-001")
if ok {
    confirmation, err := profile.CallReset(ctx, session, v16.ResetRequest{
        Type: v16.ResetRequestTypeSoft,
    })
}
```

### Charging station client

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
go st.Run(ctx) // reconnects by itself when the connection drops

// Call once connected, for example from Config.OnConnect.
confirmation, err := station.Call[v16.BootNotificationRequest, v16.BootNotificationConfirmation](
    ctx, st, v16.BootNotificationRequest{ChargePointVendor: "Acme", ChargePointModel: "X1"},
)
```

Runnable programs are in [`examples`](examples).

## Testing

The library is checked by connecting it to OCPP implementations written by
others.

| Ours | Peer | OCPP | Covered |
|---|---|---|---|
| `station` | CitrineOS 2.1.0 | 1.6, 2.0.1, 2.1 | Messages, Security Profiles 1–3 |
| `station` | SteVe 3.15.0 | 1.6 | Remote operations, Security Whitepaper |
| `csms` | EVerest 2025.10.0 | 1.6, 2.0.1, 2.1 | Messages, transactions (and Security Profiles 1–3 on 1.6) |

Detailed results, what is not covered, unit tests and benchmarks are in the
[testing guide](docs/en/testing.md).

## Documentation

| | |
|---|---|
| Start | [Getting started](docs/en/getting-started.md) · [Architecture](docs/en/architecture.md) |
| Server | [Inbound handlers](docs/en/handlers.md) · [Outbound calls](docs/en/outbound-calls.md) · [Sessions](docs/en/sessions.md) · [Authentication and TLS](docs/en/security.md) |
| Station | [Charging station client](docs/en/station.md) |
| Versions | [OCPP 1.6](docs/en/ocpp16.md) · [OCPP 2.0.1](docs/en/ocpp201.md) · [OCPP 2.1](docs/en/ocpp21.md) · [Boot registration](docs/en/registration.md) |
| Operations | [Validation and errors](docs/en/validation-and-errors.md) · [Production](docs/en/production.md) · [Testing](docs/en/testing.md) |

## API compatibility

This project follows Semantic Versioning. In `v0.x` the public API may change,
and changes are recorded in the [CHANGELOG](CHANGELOG.en.md). From `v1.0.0`,
source compatibility is kept within a major version.

## OCA Schema provenance

`v16`, `v201` and `v21` are generated from the Open Charge Alliance's official
JSON Schemas. You can reproduce the same files yourself with
[ocpp-schema-gen](https://github.com/seanlee0923/ocpp-schema-gen). Checksums of
the sources are in [schema sources](docs/en/schema-sources.md). Copyright of OCPP
and the original schemas belongs to the Open Charge Alliance.

## License

[MIT](LICENSE)
