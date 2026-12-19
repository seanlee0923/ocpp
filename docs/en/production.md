# Production configuration

[한국어](../production.md) | **English**

## HTTP and shutdown

Use `csms.Server` as the Handler of an `http.Server`. On a process signal,
call `csms.Server.Shutdown` first, then `http.Server.Shutdown`. Give the
shutdown context enough deadline for business handlers to finish cleanly.

## Limits and timeouts

- `ReadLimit`: caps abnormally large WebSocket messages
- `HandshakeTimeout`: caps the upgrade
- `CallTimeout`: caps an outbound CALL with no deadline
- `MaxPendingCalls`: per-session cap on pending outbound requests
- `MaxConcurrentHandlers`: per-session cap on concurrently running inbound
  handlers. With 1, messages are handled one at a time in arrival order (with
  more, order is not guaranteed)
- `WriteTimeout`, `PingInterval`, `PongTimeout`, `IdleTimeout`: connection lifecycle

A negative `PingInterval` or `PongTimeout` disables it.

Zero selects the documented default, except `IdleTimeout: 0`, which
disables idle detection. Other negative durations and limits are rejected as
invalid configuration. Construct `Config` with keyed fields, propagate the
handler's context to DB and outbound calls, and avoid unbounded background
goroutines.

After handlers run synchronously in registration order after the CALLRESULT
write while continuing to occupy one `MaxConcurrentHandlers` slot for that
session. Each callback receives a fresh `CallTimeout`, so N callbacks making
blocking CALLs can accumulate up to roughly N times that bound. Use a short
individual deadline for each CALL and keep both callback count and sequential
CALL count small; send long work to a bounded worker queue. Holding the slot
too long can delay the same station's post-Boot StatusNotification/Heartbeat
and eventually fill `MaxQueuedHandlers`.

## Recording raw messages

`Config.OnFrame` receives the raw content of every message sent and received,
including inbound ones that fail to parse, which is what you need to track down
interoperability problems with a charger. Unlike `Logger` it includes the
payload, so storing or masking sensitive data such as idTokens is the
application's responsibility.

The hook runs synchronously where the message is handled, so it counts toward
response times. If storing can be slow, queue the frame and return.

```go
frames := make(chan entry, 10000)
go store(frames)

server, err := csms.New(csms.Config{
    OnFrame: func(session *csms.Session, frame protocol.Frame) {
        select {
        case frames <- entry{session.Identity(), frame.Direction, frame.Data}:
        default: // Dropped when full. Block here instead if loss is unacceptable.
        }
    },
})
```

`station.Config.OnFrame` works the same way.

## Malformed messages

A message that is not valid OCPP-J is handled like this:

| Received | By default |
|---|---|
| A CALL whose message ID can be read (payload missing, action not a string, payload not an object, ...) | Answered with a CALLERROR, and the **connection stays open**: `FormationViolation` on 1.6, `RpcFrameworkError` on 2.x |
| Any other broken message (broken JSON, an ID that cannot be read, not an array, a malformed response) | The connection is closed |
| Invalid UTF-8 | The connection is closed (RFC 6455 §8.1) |
| (2.1) An invalid CALLRESULT whose ID can be read | Answered with a `CALLRESULTERROR`, and the `Call` waiting for it ends with an error. The connection stays open |

A CALL has a peer waiting for its answer, so when the ID can be read the
library says which message was wrong instead of dropping the connection.

If a charger sends one of the messages that close the connection now and then,
set `Config.IgnoreInvalidMessages`: only that message is dropped and the
connection stays open, invalid UTF-8 included. On OCPP 2.x, one that could have
been a CALL is answered with an `RpcFrameworkError`, with the ID `"-1"` when it
cannot be read. Use `OnFrame` to see what was received.

## WebSocket compression

OCPP 2.0.1 and 2.1 require a CSMS to support WebSocket compression (RFC 7692,
`permessage-deflate`). `csms.Server` negotiates it when the Charging Station
offers it, on 2.0.1 and 2.1 connections only; 1.6 recommends against compression,
so it is not negotiated there. Set `Config.DisableCompression` to turn it off.

`Config.ReadLimit` also applies to a message once it is decompressed, since a
small compressed frame can expand to something very large. A message over the
limit closes the connection with code `1009`. `station` does not offer
compression.

## Proxy and TLS

If TLS is terminated at a reverse proxy, the current core does not
interpret proxy headers as a verified client certificate. mTLS Security
Profile 3 assumes the CSMS process receives the verified Go TLS state
directly. Restrict origin, identity, and authentication policy to match
your deployment.

## Observability and sensitive data

Logging and metrics are hooks, with no dependency on a particular library.

```go
server, err := csms.New(csms.Config{
    Router: router,
    Logger: csms.LoggerFunc(func(ctx context.Context, record csms.LogRecord) {
        // Forward to an application logger such as slog, zap, or zerolog.
    }),
})
```

```go
server, err := csms.New(csms.Config{
    Router: router,
    Metrics: csms.MetricsFunc(func(ctx context.Context, event csms.MetricEvent) {
        // Aggregate into application metrics, e.g. Prometheus counters/histograms.
    }),
})
```

```go
mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(struct {
        Healthy bool                `json:"healthy"`
        Server  csms.ServerSnapshot `json:"server"`
    }{server.Healthy(), server.Snapshot()})
})
```

A `csms.Logger` can be wired into an application logger. Default metadata
never includes payloads, passwords, certificates, idTokens, or handler
error text. A panic in the logger callback is isolated from the server.

`csms.Metrics` follows the same principle, observing session connect/
disconnect, inbound CALL/SEND, and each stage of outbound `csms.Call`. It
only carries identity, OCPP version, message type, Action, elapsed time, and
an error code — never a payload. Panics are isolated the same way as
`Logger`. Outbound `csms.Call` distinguishes the send itself
(`MetricOutboundCallSent`) from its final outcome — completed, failed, timed
out, canceled, or rejected because `MaxPendingCalls` was reached.
`Metrics.Record` is dispatched by a fixed worker pool per `Server` consuming
a shared bounded queue, so it never blocks the caller. A slow or hung
implementation cannot delay handler processing or an outbound `csms.Call`'s
cancellation responsiveness, but a call that never returns permanently
occupies one worker. `Record` must be safe for concurrent use, event ordering
is not guaranteed, and further events are dropped when the queue is full.
`Record` always receives `context.Background()`: the
events that report a timeout, cancellation, or shutdown are produced exactly
when the original context may already be canceled, so propagating it would
let a Metrics implementation that defensively no-ops when `ctx.Err() != nil`
silently drop those events. `Config.Metrics` costs nothing when unset; for measured numbers when it is
set, see the [benchmarks](testing.md#benchmarks).

`Server.Snapshot()` and `Server.Healthy()` expose the active session count,
per-session status, and shutdown state. The library does not impose an HTTP
endpoint shape — define whatever path and payload your health/readiness
probes need.

Do not use `MetricEvent.Identity` (the charging station identity) directly
as a label. In a deployment with thousands or tens of thousands of charging
stations, every distinct identity creates a new time series, which is a
well-known operational failure mode for cardinality-sensitive backends like
Prometheus. Whether identity-scoped labels are safe depends on deployment
size — a judgment call the library cannot make correctly for every user (fine
for a small depot, dangerous for a large public network) — so no official
Prometheus adapter package is provided. Use `Identity` for filtering or
branching logic instead of passing it through as a label.

OpenTelemetry tracing has no dedicated hook either — `csms.Router` middleware
can hand handlers a new `ctx`, so inbound tracing is just middleware, and
outbound `csms.Call` needs nothing more than the caller starting its own span
and passing that `ctx` in. Unlike `MetricEvent.Identity`, a span attribute
does not create a persistent time series per value, so attaching identity as
an attribute is fine.

[`examples/structured-logger`](../../examples/structured-logger) shows
wiring up the standard `log/slog`,
[`examples/metrics-hook`](../../examples/metrics-hook) shows an in-process
metrics counter with a status endpoint,
[`examples/prometheus-hook`](../../examples/prometheus-hook) shows wiring
Prometheus counters/histograms directly, with no official adapter, using
cardinality-safe labels,
[`examples/otel-hook`](../../examples/otel-hook) shows wiring OpenTelemetry
spans with no dedicated tracing hook, using middleware and the caller's own
`ctx`, and
[`examples/graceful-shutdown`](../../examples/graceful-shutdown) shows
signal-based shutdown.

Before release, run `go test -race ./...` and an opt-in soak, and check the
goroutine/heap trend.
