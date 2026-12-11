# Charging Station client

[한국어](../station.md) | **English**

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

## Connection failures

`OnConnectError` is called each time an attempt to connect fails. If the CSMS
refused it with an HTTP response, a `*station.HandshakeError` holds the status.
With a `ReconnectPolicy`, `Run` keeps retrying, so this is where you learn of the
failure.

```go
OnConnectError: func(st *station.Station, err error) {
    var refused *station.HandshakeError
    if errors.As(err, &refused) && refused.StatusCode == http.StatusUnauthorized {
        log.Print("the password was rejected")
    }
},
```

## Restarting and changing settings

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

## Keepalive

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
[`examples/station-client`](../../examples/station-client).
