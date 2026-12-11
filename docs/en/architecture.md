# Architecture and responsibilities

[한국어](../architecture.md) | **English**

```text
Charging Station (station.Station, or another implementation)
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

The library owns WebSocket transport, OCPP-J framing, schema validation,
typed routing, session lifecycle, and concurrency control. The application
owns storing charge points, EVSEs, connectors, and transactions; idToken
authorization; reservations; smart charging policy; billing; certificate
issuance; and firmware distribution.

`v16`, `v201`, and `v21` are single packages generated from the official
Schemas. Requests and confirmations implement `protocol.Payload`.
`profiles/ocpp16`, `profiles/ocpp201`, and `profiles/ocpp21` are optional
convenience layers that provide commonly used Actions and the
BootNotification registration gate. Actions without a wrapper can still be
used through `csms.Handle` and `csms.Call`.

`Session` and the underlying WebSocket are owned by the server.
Applications should use the typed API instead of writing raw frames so that
pending CALLs, unique IDs, and response correlation stay consistent.

## The station side

```text
Application ── charging control, metering, stored settings
      │
      ▼
 station.Call / station.Handle ── generated request / confirmation
      │
      ▼
 station.Station ── connection, reconnection, keepalive, CALL correlation
      │ OCPP-J WebSocket
      ▼
CSMS (csms.Server, or another implementation)
```

`station` shares no code with `csms` beyond the generated types and the
`protocol` codec. One `Station` is one charging station; running several is up to
the application. Messages are not kept while disconnected, so an application that
needs an offline queue implements it.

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
