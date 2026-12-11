# ocpp

[한국어](README.md) | **English**

[![Go Reference](https://pkg.go.dev/badge/github.com/seanlee0923/ocpp.svg)](https://pkg.go.dev/github.com/seanlee0923/ocpp)
[![CI](https://github.com/seanlee0923/ocpp/actions/workflows/ci.yml/badge.svg)](https://github.com/seanlee0923/ocpp/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/seanlee0923/ocpp/branch/main/graph/badge.svg)](https://codecov.io/gh/seanlee0923/ocpp)

A Go library providing an OCPP-J CSMS WebSocket server. It handles OCPP 1.6,
2.0.1, and 2.1 on a single transport layer, with message types generated from
the official JSON Schemas and type-safe routing.

The module path is `github.com/seanlee0923/ocpp`.

## Key features

- OCPP-J server built on Gorilla WebSocket
- `ocpp1.6`, `ocpp2.0.1`, `ocpp2.1` subprotocol negotiation
- CALL, CALLRESULT, CALLERROR, and OCPP 2.1 SEND frame encode/decode
- Fully generated message types for OCPP 1.6, 2.0.1 Edition 4, and 2.1 Edition 2
- Go request/confirmation validation generated from the official OCA JSON Schemas
- Typed inbound handlers and typed outbound calls per Action
- Charging Station identity based sessions and duplicate-connection policy
- Security Profile 0, 1, 2, 3 handshake policies
- Ping/Pong, idle timeout, graceful shutdown, handler backpressure
- Default unique ID generator with support for injecting a custom one
- `OnFrame` hook for recording raw messages in both directions
- `station` package: a typed Charging Station client with reconnect/backoff

## Requirements

- Go 1.26 or later (1.26.12 or later recommended for standard library security fixes)
- A Charging Station that speaks OCPP-J WebSocket

Main dependency:

- `github.com/gorilla/websocket`

## Support status

| Area | OCPP 1.6 | OCPP 2.0.1 | OCPP 2.1 |
|---|---:|---:|---:|
| Generated message types | Done | Done | Done |
| Generated Go validation code | Done | Done | Done |
| Shared WebSocket transport | Done | Done | Done |
| Core Profile API | Done | Done | Done |

The CSMS server was the priority and its API has now stabilized. A
Charging Station client is also available via the `station` package — see
"Charging Station client" below.

## Quick start

Create a Router and an OCPP 1.6 Profile, then pass the same Router to the
CSMS Server.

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

A Charging Station uses its identity as the WebSocket path.

```text
ws://localhost:8080/CP-001
Sec-WebSocket-Protocol: ocpp1.6
```

The same code is available as a runnable example in
[`examples/ocpp16-csms`](examples/ocpp16-csms).

[`examples/external-data-transfer`](examples/external-data-transfer) shows
how an HTTP API or queue event outside the OCPP handler flow can look up the
current session by identity and initiate a CALL. Run it, connect the Charging
Station to `ws://localhost:8080/{cpid}`, then request an OCPP 1.6
`DataTransfer` externally:

```sh
curl -X POST http://localhost:8081/stations/CP-001/data-transfer \
  -H 'Content-Type: application/json' \
  -d '{"vendorId":"com.example","messageId":"Sync","data":"{\"enabled\":true}"}'
```

## Message types

Types per version live in a single package each, with no `req`/`conf`
subpackages.

```go
import (
    "github.com/seanlee0923/ocpp/v16"
    "github.com/seanlee0923/ocpp/v201"
    "github.com/seanlee0923/ocpp/v21"
)
```

Every generated message implements `protocol.Payload`.

```go
var payload protocol.Payload = v201.BootNotificationRequest{}

payload.ActionName()
payload.Version()
payload.Direction()
payload.SchemaName()
err := payload.Validate()
```

## Documentation

- [Getting started](docs/en/getting-started.md)
- [Architecture and responsibilities](docs/en/architecture.md)
- [Inbound handlers](docs/en/handlers.md)
- [Outbound CALL](docs/en/outbound-calls.md)
- [Sessions and connection lifecycle](docs/en/sessions.md)
- [Authentication and TLS](docs/en/security.md)
- [Validation and error handling](docs/en/validation-and-errors.md)
- [OCPP 1.6](docs/en/ocpp16.md)
- [OCPP 2.0.1](docs/en/ocpp201.md)
- [OCPP 2.1](docs/en/ocpp21.md)
- [Production configuration](docs/en/production.md)

Small, compilable examples live in [`examples`](examples). DB, cache, queue,
and business rules are wired up in application handlers; this library does
not impose any particular infrastructure.

Network input goes through generated Go validation code before it is decoded
into a Go type, so unknown properties, required fields, enums, length,
range, and format constraints are all checked. The official JSON Schema
sources and the code generation tooling are not included in the library
distribution.

## OCA Schema provenance

Message types and validation code were generated on 2026-07-16 from the
Part 3 JSON Schemas downloaded from the official OCA download page. After
generation, the original JSON files and the generator tooling were removed
from the repository.

- Official download: https://openchargealliance.org/my-oca/ocpp/
- OCPP 1.6 all files and errata ZIP SHA-256:
  `2a1d80284ca60449e85951fc55bc0538b5d45bd6f97c6d9228745acacb52c11b`
- OCPP 2.0.1 Edition 4 all files ZIP SHA-256:
  `192482c82a5e27a2319d2142be2d8c074b68a22851ff5a12d0541efc1eda775a`
- OCPP 2.1 Edition 2 all files ZIP SHA-256:
  `a306ddcca06936ba9de3c1c436d728fc74289367aa1c393f73b0deb2180c217e`
- OCPP 1.6 Security Whitepaper edition 4 `JSON_schemas.zip` SHA-256:
  `5c69b84a5b4efe99d90a6c432034f726894c51a02203c274c00c361caf15a889`

OCA replaces the whole 2.0.1 and 2.1 ZIPs with every errata release, so a
download made now may not match the values above. The JSON Schema ZIPs inside
have not changed.

- OCPP 2.0.1 `OCPP-2.0.1_part3_JSON_schemas.zip`:
  `6279c40b74929cce7fca439622194a8890a0d250de5665f3e4d80ef8529c51ce`
- OCPP 2.1 `OCPP-2.1_part3_JSON_schemas.zip`:
  `af012407f31f6e24600068c0f96759115a40eadcacb48e0a10eae8ccaf1cc499`

At generation time there were 56 OCPP 1.6 files, 128 OCPP 2.0.1 files, and
181 OCPP 2.1 files, each verified byte-for-byte identical to the official
ZIP contents. 22 files were later added to `v16` from the Security Whitepaper
schemas. Copyright and licensing of OCPP and the original schemas
belong to the Open Charge Alliance.

A checksum only proves the source schema wasn't tampered with — it doesn't
prove the Go code generated from it actually reflects that schema
faithfully. To verify that part yourself, see
[seanlee0923/ocpp-schema-gen](https://github.com/seanlee0923/ocpp-schema-gen),
an independent generator that reproduces the 365 generated files of the three
versions above from scratch and lets you diff them byte-for-byte
against this repository's `v16`/`v201`/`v21` files. Running it with
`-version 1.6` on the whitepaper ZIP's `schema` directory reproduces the other
22.

## Typed inbound handlers

Actions outside the official OCPP Profiles can also be registered through
the shared typed API.

```go
err := csms.Handle(router, func(
    ctx context.Context,
    session *csms.Session,
    request v16.AuthorizeRequest,
) (v16.AuthorizeConfirmation, error) {
    return v16.AuthorizeConfirmation{
        IDTagInfo: v16.AuthorizeConfirmationIDTagInfo{
            Status: v16.AuthorizeConfirmationIDTagInfoStatusAccepted,
        },
    }, nil
})
```

Registration is rejected if the request and confirmation disagree on
version, Action, or direction. Registering the same `version + action` twice
returns `csms.ErrHandlerAlreadyRegistered` and leaves the existing handler in
place. There is no API for replacing a handler at runtime.

Invalid requests are converted into a constraint CALLERROR based on the
cause and the OCPP-J version.

- Unknown property, enum, length/range/format: `PropertyConstraintViolation`
- Missing required field, array item count: OCPP 1.6
  `OccurenceConstraintViolation`, OCPP 2.0.1/2.1
  `OccurrenceConstraintViolation`
- JSON field type mismatch: `TypeConstraintViolation`
- Payload syntax error: OCPP 1.6 `FormationViolation`, OCPP 2.0.1/2.1
  `FormatViolation`

An invalid confirmation is converted into `InternalError`. An unknown
MessageType is ignored, as OCPP-J requires, and the connection stays open;
on OCPP 2.0.1/2.1 it is also reported with a `MessageTypeNotSupported`
CALLERROR. An OCPP 2.1 `CALLRESULTERROR` is delivered to
`Config.OnCallResultError`.

## OCPP 1.6 Core Profile

Actions initiated by the Charging Station are registered as independent
handlers. Business logic such as DB lookups, authorization, billing, and
transaction storage is implemented by the library user.

```go
profile.HandleHeartbeat(heartbeatHandler)
profile.HandleStatusNotification(statusNotificationHandler)
profile.HandleAuthorize(authorizeHandler)
profile.HandleStartTransaction(startTransactionHandler)
profile.HandleMeterValues(meterValuesHandler)
profile.HandleStopTransaction(stopTransactionHandler)
profile.HandleDataTransfer(dataTransferHandler)
```

Before BootNotification results in `Accepted`, any other OCPP 1.6 inbound
Action is rejected with `ProtocolError`.

Register an After handler when initial settings must be sent only after the
BootNotificationConfirmation has actually been written. Multiple callbacks
for the same Action are allowed and run in registration order, so they may be
split by setting or application module.

```go
profile.HandleBootNotificationAfter(func(
    ctx context.Context,
    session *csms.Session,
    request v16.BootNotificationRequest,
    confirmation v16.BootNotificationConfirmation,
) error {
    if confirmation.Status != v16.BootNotificationConfirmationStatusAccepted {
        return nil
    }
    callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    _, err := profile.CallChangeConfiguration(callCtx, session,
        v16.ChangeConfigurationRequest{Key: "HeartbeatInterval", Value: "300"})
    return err
})
```

After handlers run synchronously and sequentially while holding an inbound
handler slot for that session. Give every outbound CALL a short individual
deadline, and keep both the callback count and sequential CALL count small
because those deadlines can accumulate. Send long-running work to an
application-owned bounded worker queue.

```go
state := profile.State(session)
booted := profile.IsBooted(session)
```

Actions initiated by the CSMS are invoked as typed calls.

```go
confirmation, err := profile.CallReset(ctx, session, v16.ResetRequest{
    Type: v16.ResetRequestTypeSoft,
})
```

Provided outbound API:

- `CallDataTransfer`
- `CallChangeConfiguration`
- `CallGetConfiguration`
- `CallReset`
- `CallRemoteStartTransaction`
- `CallRemoteStopTransaction`
- `CallChangeAvailability`
- `CallUnlockConnector`
- `CallTriggerMessage`

DataTransfer is bidirectional, so both `HandleDataTransfer` and
`CallDataTransfer` are provided.

### Security Whitepaper messages

Added by the OCA white paper
[Improved security for OCPP 1.6-J](https://openchargealliance.org/my-oca/ocpp/)
(edition 4).

| Purpose | Station → CSMS (`Handle...`) | CSMS → Station (`Call...`) |
|---|---|---|
| Issue and renew certificates | `SignCertificate` | `ExtendedTriggerMessage`, `CertificateSigned` |
| Manage root certificates | | `InstallCertificate`, `GetInstalledCertificateIds`, `DeleteCertificate` |
| Security events and logs | `SecurityEventNotification`, `LogStatusNotification` | `GetLog` |
| Signed firmware update | `SignedFirmwareStatusNotification` | `SignedUpdateFirmware` |

To renew a certificate, ask with `CallExtendedTriggerMessage`
(`SignChargePointCertificate`), receive the station's CSR in
`HandleSignCertificate`, and send the signed certificate with
`CallCertificateSigned`. Signing the CSR and storing certificates are up to the
application.

### Boot registration state and reconnects

A profile applies the specification's restrictions according to how it
answered BootNotification.

| State | CSMS → station (`Call...`) | Station → CSMS |
|---|---|---|
| `Accepted` | all allowed | all handled |
| `Pending` | only remote start and stop return `ErrNotBooted` | only messages the CSMS asked for |
| `Rejected` | all return `ErrNotBooted` | all rejected |

While `Pending`, "asked for" means requested through the profile's
`CallTriggerMessage` (on 1.6 also `CallExtendedTriggerMessage`), or on 2.0.1/2.1
`CallGetBaseReport`/`CallGetReport` (`NotifyReport`). Rejections are
`ProtocolError` on 1.6 and, as the specification requires, `SecurityError` on
2.0.1/2.1. BootNotification is always handled, and clears what was requested
before it.

A profile cannot see requests sent with `csms.Call`. If you send them that way,
or want your own rule, accept everything while `Pending` and decide in your
handlers using `profile.State(session)`.

```go
profile.AllowAllWhilePending(true)
```

OCPP-J says a reconnecting Charging Station does not send BootNotification
again, so a session whose state is unknown is let through by default. To apply
the registration state you stored, set a restorer.

```go
profile.SetRegistrationRestorer(func(ctx context.Context, session *csms.Session) (ocpp16.RegistrationState, error) {
    accepted, err := store.IsAccepted(ctx, session.Identity())
    if err != nil {
        return ocpp16.RegistrationUnknown, err // refuse this message, ask again on the next
    }
    if !accepted {
        return ocpp16.RegistrationRejected, nil // it must send BootNotification first
    }
    return ocpp16.RegistrationAccepted, nil
})
```

## OCPP 2.0.1 Core Profile

`profiles/ocpp201` provides the OCPP 2.0.1 Boot registration state and the
Core typed API. Business data and TransactionEvent ordering policy are
managed by the application handler.

```go
profile, err := ocpp201.NewProfile(router)
if err != nil {
    return err
}

err = profile.HandleBootNotification(func(
    ctx context.Context,
    session *csms.Session,
    request v201.BootNotificationRequest,
) (v201.BootNotificationConfirmation, error) {
    return v201.BootNotificationConfirmation{
        CurrentTime: time.Now().UTC().Format(time.RFC3339),
        Interval:    300,
        Status: v201.BootNotificationConfirmationRegistrationStatusEnumAccepted,
    }, nil
})
```

Handlers for `Heartbeat`, `StatusNotification`, `Authorize`,
`TransactionEvent`, `MeterValues`, and `NotifyReport`, initiated by the
Charging Station, can be registered independently. On the CSMS side,
`GetVariables`, `SetVariables`, `GetBaseReport`, `RequestStartTransaction`,
`RequestStopTransaction`, and `Reset` are invoked as typed calls.

Registration state works as in 1.6
([Boot registration state and reconnects](#boot-registration-state-and-reconnects)).
Outbound calls on a `Pending` or `Rejected` session return
`ocpp201.ErrNotBooted`.

OCPP 2.1's `NotifyPeriodicEventStream` is a SEND message with no response.
It is registered through an API separate from regular typed handlers, and
the CSMS never sends a CALLRESULT or CALLERROR for it.

```go
err := profile21.HandleNotifyPeriodicEventStream(func(
    ctx context.Context,
    session *csms.Session,
    request v21.NotifyPeriodicEventStreamRequest,
) error {
    // Store or forward the stream values.
    return nil
})
```

Beyond Core, the OCPP 2.1 Profile provides the following server API:

- Smart charging and energy transfer
- Priority charging, dynamic schedules, and aFRR signals
- DER control and status reporting
- Tariffs, cost, settlement, web payment, and VAT validation
- Battery swap
- Periodic event streams
- Certificates, ISO 15118 certificates, and firmware lifecycle

Periodic event stream directions:

- Charging Station → CSMS CALL: `OpenPeriodicEventStream`,
  `ClosePeriodicEventStream`
- CSMS → Charging Station CALL: `GetPeriodicEventStream`,
  `AdjustPeriodicEventStream`
- Charging Station → CSMS SEND: `NotifyPeriodicEventStream`

The Profile only manages the typed transport boundary and Boot state.
Schedule computation, DER state, tariff and settlement storage, CA/OCSP/CRL,
private keys, and firmware file and signature verification are implemented
by the library user.

## Shared outbound call

Actions without a Profile wrapper can use `csms.Call` directly.

```go
confirmation, err := csms.Call[v16.ResetRequest, v16.ResetConfirmation](
    ctx,
    session,
    v16.ResetRequest{Type: v16.ResetRequestTypeSoft},
)
```

A remote CALLERROR is returned as `*csms.RemoteCallError`. Call timeout and
the maximum number of pending calls are controlled by the Server
configuration.

```go
server, err := csms.New(csms.Config{
    CallTimeout:     30 * time.Second,
    MaxPendingCalls: 100,
})
```

A custom unique ID generator must be concurrency-safe; empty IDs and IDs
that duplicate a currently pending call are rejected.

## Sessions and duplicate connections

If the same Charging Station identity is already connected, a new
connection is rejected with HTTP `409 Conflict` by default.

```go
server, err := csms.New(csms.Config{
    OnDuplicateSession: func(
        ctx context.Context,
        attempt csms.DuplicateSessionAttempt,
    ) (csms.DuplicateSessionDecision, error) {
        return csms.ReplaceExistingSession, nil
    },
})
```

Even under the replacement policy, the existing session is closed only
after the new WebSocket upgrade succeeds.

```go
session, ok := server.Session("CP-001")
sessions := server.Sessions()
count := server.SessionCount()
```

## Connection lifecycle

```go
server, err := csms.New(csms.Config{
    WriteTimeout:          10 * time.Second,
    PingInterval:          30 * time.Second,
    PongTimeout:           90 * time.Second,
    IdleTimeout:           0,
    MaxConcurrentHandlers: 16,
})
```

`Session.Info()` exposes connection time, last send/receive, last pong, and
state.

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

err := server.Shutdown(ctx)
```

During shutdown, new connections are rejected with HTTP
`503 Service Unavailable`, and active sessions and handler contexts are
terminated.

## Security profiles

Supported OCPP-J handshake policies:

- Profile 0: unauthenticated WebSocket
- Profile 1: Basic Authentication
- Profile 2: TLS 1.2+ with Basic Authentication
- Profile 3: TLS 1.2+ with a verified client certificate

```go
limiter, err := csms.NewIPRateLimiter(20, time.Minute)

server, err := csms.New(csms.Config{
    Security: csms.SecurityConfig{
        Profile:          csms.SecurityProfileTLSBasicAuth,
        HandshakeLimiter: limiter,
        Authenticator: csms.AuthenticatorFunc(func(
            ctx context.Context,
            request csms.AuthenticationRequest,
        ) (csms.Principal, error) {
            if !verify(request.Identity, request.Basic.Password) {
                return csms.Principal{}, csms.ErrAuthenticationFailed
            }
            return csms.Principal{ID: request.Identity}, nil
        }),
    },
})
```

TLS handshake and certificate chain verification are handled by the outer
`http.Server`'s `tls.Config`. The library checks the verified TLS state and
passes credentials to the Authenticator; the Session stores only a
`Principal`, never a password.

## API compatibility

This project follows Semantic Versioning. During `v0.x`, the public API may
change while working toward a first stable release, and changes are
recorded in release notes. From `v1.0.0` onward, source compatibility of
the existing public API is preserved within the same major version.

`csms.Config` should be constructed with keyed field literals. A zero value
for a duration or limit selects the documented default, except
`IdleTimeout: 0`, which disables idle detection. A negative `PingInterval`
or `PongTimeout` disables it; other negative durations and
limits are rejected with `csms.ErrInvalidConfiguration`.
`Server.Shutdown` is safe to call multiple times, but the server cannot be
restarted after shutdown.

Applications never write raw WebSocket frames directly; they use
`csms.Call` or a version-specific profile's typed `Call...` methods. This
path manages pending CALL registration, unique ID validation, and response
correlation together.

Errors that can be branched on:

- `csms.ErrInvalidConfiguration`
- `csms.ErrInvalidHandlerRegistration`
- `csms.ErrHandlerAlreadyRegistered`
- `csms.ErrUniqueIDGeneration`
- `csms.ErrDuplicateUniqueID`
- `csms.ErrTooManyPendingCalls`
- `csms.ErrSessionClosed`, `csms.ErrSessionReplaced`, `csms.ErrServerShutdown`

Use `errors.Is` and `errors.As` instead of string comparison. A CALLERROR
sent by a Charging Station is returned as `*csms.RemoteCallError`, whose
`Code` is a `csms.ErrorCode`.

## Verification

```sh
GOCACHE=/tmp/ocpp-build-cache go vet ./...
GOCACHE=/tmp/ocpp-build-cache go test ./...
GOCACHE=/tmp/ocpp-build-cache go test -race ./...
golangci-lint run ./...
```

WebSocket integration tests use a local loopback port.

Real, cross-package execution coverage (including the generated types) is
measured with the following. As of 2026-07-19 it's 66.5%; hand-written core
packages such as `csms`/`internal` are individually in the 80%s. The 387
generated types (`v16`/`v201`/`v21`, marked `DO NOT EDIT`) and `examples/`
have essentially no branching logic or aren't meant to be tested, which drags
the local number down, so the Codecov badge reports a number computed with
those paths excluded via `codecov.yml`.

```sh
GOCACHE=/tmp/ocpp-build-cache go test -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | tail -1
```

The regular suite includes a bounded load test that processes 800 CALLs
across 16 sessions, and a concurrent outbound pending-call limit test. It
also includes regression tests confirming that sessions, pending calls, the
read loop, profile state, and goroutines are released after repeated
abrupt disconnects. Long-running soak tests are opt-in and log heap/goroutine
statistics before and after the run.

```sh
OCPP_SOAK_DURATION=30m GOCACHE=/tmp/ocpp-build-cache go test -race \
  -timeout 35m -run '^TestSessionSoak$' ./csms
```

`go test`'s default `-timeout` is 10 minutes, so you must pass a `-timeout`
longer than `OCPP_SOAK_DURATION`.

Benchmarks cover frame encode/decode, schema validation, Router dispatch, and
a full WebSocket loopback round trip.

```sh
GOCACHE=/tmp/ocpp-build-cache go test -run '^$' -bench . -benchmem ./...
```

Reference numbers below (Apple M2, median of `-benchtime=1s -count=3`;
actual results vary with hardware and system load).

| Benchmark | Time/op | Bytes/op | Allocs/op |
|---|---:|---:|---:|
| `DecodeCall` | 5.85 µs | 4.8 KB | 115 |
| `EncodeCallResult` | 1.55 µs | 969 B | 21 |
| `ValidateJSONSmall` (BootNotification) | 1.37 µs | 1.8 KB | 27 |
| `ValidateJSONLarge` (100-item array) | 57.0 µs | 55.6 KB | 1026 |
| `ValidateThenUnmarshalSmall` | 2.41 µs | 2.2 KB | 37 |
| `ValidateThenUnmarshalLarge` | 95.1 µs | 65.9 KB | 1143 |
| `RouterLookup`, 0 middleware | 16.1 ns | 0 B | 0 |
| `RouterLookup`, 5 middleware | 122.2 ns | 128 B | 6 |
| `InboundCallRoundTrip` (full WebSocket loopback round trip) | 30.8 µs | 6.0 KB | 86 |
| `InboundCallRoundTrip`, with `Config.Metrics` set (~0%, within measurement noise) | 30.8 µs | 6.0 KB | 86 |
| `OutboundCallRoundTrip` (`csms.Call` full round trip) | 35.4 µs | 12.9 KB | 202 |
| `OutboundCallRoundTrip`, with `Config.Metrics` set (+2.9%) | 36.5 µs | 12.9 KB | 202 |

Even a full round trip over a real network stays in the tens of
microseconds, so throughput is unlikely to be a bottleneck for OCPP, where a
single Charging Station sends a message every few minutes at most. For
deployments where many sessions send large-array payloads (such as
`NotifyPeriodicEventStream`) concurrently, see the
`ValidateJSONLarge`/`ValidateThenUnmarshalLarge` numbers.

Configuring `Config.Metrics` dispatches events through a fixed worker pool.
In the same-run comparison above, the inbound CALL difference was within
measurement noise, while outbound `csms.Call` increased by about 2.9%; the
allocation count was unchanged on both paths. Actual cost depends on the
`Metrics.Record` implementation. Leaving `Config.Metrics` unset avoids the
dispatch cost.

## Structured logging

A `csms.Logger` can be injected without depending on any specific logging
library.

```go
server, err := csms.New(csms.Config{
    Router: router,
    Logger: csms.LoggerFunc(func(ctx context.Context, record csms.LogRecord) {
        // Forward to an application logger such as slog, zap, or zerolog.
    }),
})
```

The default log record exposes only identity, OCPP version, message type,
message ID, Action, error code, and a normalized reason. It never carries
payloads, Authorization headers, certificate contents, idTokens, or handler
error strings. A panicking logger does not stop the protocol server.

## Metrics hook and server status

A `csms.Metrics` hook can be injected without depending on any specific
metrics library. It receives an event at each stage of session connect/
disconnect, inbound CALL/SEND, and outbound `csms.Call`, carrying identity,
OCPP version, message type, Action, elapsed `Duration`, and an error code.

```go
server, err := csms.New(csms.Config{
    Router: router,
    Metrics: csms.MetricsFunc(func(ctx context.Context, event csms.MetricEvent) {
        // Aggregate into application metrics, e.g. Prometheus counters/histograms.
    }),
})
```

Like `Logger`, a panicking `Metrics` implementation never affects the
protocol server. Outbound `csms.Call` distinguishes a successful send
(`MetricOutboundCallSent`) from its final outcome — completed, failed, timed
out, canceled, or rejected because `MaxPendingCalls` was reached.

`Metrics.Record` is dispatched by a fixed pool of worker goroutines per
`Server`, shared through a queue, so it never blocks the caller — a slow or
hung `Record` implementation cannot delay handler processing or an outbound
`csms.Call`'s cancellation responsiveness. In exchange, `Record` must be
safe for concurrent use and carries no ordering guarantee. Once the queue
(a fixed internal capacity) is full, further events are dropped rather than
queued — a healthy `Record` implementation never reaches that bound.
`Server.Shutdown` stops these workers too.

However, if a `Record` implementation blocks forever instead of returning,
that worker is occupied permanently, permanently reducing the pool's
effective concurrency by one — unlike a handler's `ctx`, this worker
goroutine has no separate cancellation/timeout mechanism, so `Record` itself
must return promptly or enforce its own internal timeout (`Server.Shutdown`
waits for such a worker until its `ctx` expires, at which point `Shutdown`
itself returns a timeout error).

Server status is available via `Server.Snapshot()` and `Server.Healthy()`.
The library does not impose an HTTP endpoint — wire them into whatever route
your application prefers.

```go
mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(struct {
        Healthy bool                `json:"healthy"`
        Server  csms.ServerSnapshot `json:"server"`
    }{server.Healthy(), server.Snapshot()})
})
```

[`examples/metrics-hook`](examples/metrics-hook) shows an in-process counter
together with a status endpoint.

## Charging Station client

The `station` package is a real OCPP-J Charging Station client with
reconnect/backoff. It offers typed outbound `station.Call` and typed inbound
`station.Handle` over the same generated v16/v201/v21 types, the same way
`csms.Call`/`csms.Handle` do on the server side.

```go
st, err := station.New(station.Config{
    URL: "wss://csms.example.com", Identity: "STATION-01", Version: protocol.OCPP16,
    ReconnectPolicy: &station.ReconnectPolicy{InitialDelay: time.Second, MaxDelay: 30 * time.Second, Multiplier: 2},
})
go st.Run(ctx) // reconnects automatically per ReconnectPolicy on disconnect

confirmation, err := station.Call[v16.BootNotificationRequest, v16.BootNotificationConfirmation](
    ctx, st, v16.BootNotificationRequest{ChargePointVendor: "Acme", ChargePointModel: "X1"},
)
```

`CallTimeout` (30s), `MaxPendingCalls` (100), and `HandshakeTimeout` (10s)
default to the same values as in `csms`.

Zero fields of `ReconnectPolicy` use the defaults (1s first delay, 60s cap,
multiplier 2). So that Charging Stations do not all return at once after a
CSMS restart, each delay gets a random addition of up to `RandomRange`
(default `InitialDelay`); a negative value disables it.

Handlers registered via `station.Handle` survive reconnects. A pending Call
on a connection that drops fails immediately (no offline queueing). Basic
Auth/TLS (including mTLS) are configured via `Config.BasicAuth`/
`Config.TLSConfig`.

### Restarting and changing settings

A stopped station can `Run` again after `Reset`, with its handlers kept.

```go
st.Stop()
st.Reset()
go st.Run(ctx)
```

`Stop` holds until `Reset`, so one that arrives right after `go st.Run(ctx)` is
not lost.

The server URL, password, TLS configuration and keepalive can be changed; changes
apply from the next connection. Call `Reconnect` to apply them now.

```go
st.SetBasicAuth(&station.BasicCredentials{Username: "STATION-01", Password: newPassword})
st.Reconnect()
```

`SetURL`, `SetTLSConfig`, and `SetKeepalive` work the same way. `Reconnect`
sends the responses of CALLs being handled before disconnecting, so it can be
called from the handler of the CSMS's `ChangeConfiguration` that carries a new
password. The OCPP version and identity cannot be changed. To renew only a
client certificate, use `tls.Config.GetClientCertificate`, which is read on
every connection.

### Keepalive

`Config.PingInterval` makes the station originate WebSocket pings.
`Config.PongTimeout` closes the connection with `station.ErrPongTimeout` — and
hands it to `ReconnectPolicy` like any other failure — if the CSMS sends
nothing at all for that long. Both default to 0 (disabled); when both are set,
`PongTimeout` must be greater than `PingInterval`.

```go
st, err := station.New(station.Config{
    URL: "wss://csms.example.com", Identity: "STATION-01", Version: protocol.OCPP16,
    PingInterval: 30 * time.Second, // the station pings first
    PongTimeout:  90 * time.Second, // drop and reconnect if the CSMS goes quiet
})
```

`PongTimeout` is reset by **any** inbound frame — an OCPP message, a ping from
the CSMS, or a pong — so it measures "the CSMS has gone quiet" rather than "a
pong went missing". Against a CSMS that pings its clients, enabling
`PongTimeout` alone is enough for half-open detection.

> **A WebSocket ping is not an OCPP Heartbeat.** A CSMS enforcing an
> OCPP-level idle timeout (this library's own `csms.Config.IdleTimeout` is one
> such implementation, and it does **not** count pongs as activity) is not
> satisfied by ping/pong. Send a real Heartbeat with `station.Call` on the
> interval the BootNotification confirmation returned — that is application
> territory, not the library's.

Running many chargers is the caller's responsibility —
keep your own `map[string]*station.Station`; this package only owns
protocol/session mechanics. See
[`examples/station-client`](examples/station-client).

## Roadmap

- Paid OCA OCTT and official certification are optional, post-release steps

Prometheus and OpenTelemetry turned out not to need a dedicated hook — the
existing `csms.Metrics` and `csms.Router` middleware/caller-supplied `ctx`
are enough, so both were dropped from the roadmap. See
[`examples/prometheus-hook`](examples/prometheus-hook) and
[`examples/otel-hook`](examples/otel-hook).

## Changelog

[CHANGELOG.en.md](CHANGELOG.en.md)

## License

[MIT](LICENSE)
