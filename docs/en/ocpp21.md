# OCPP 2.1

[한국어](../ocpp21.md) | **English**

The WebSocket subprotocol is `ocpp2.1`, and generated types are based on
the Edition 2 Schemas. Beyond the 2.0.1 Core API, it provides typed
wrappers for smart charging, dynamic schedules, DER, tariff/payment,
battery swap, periodic event streams, certificates, and firmware.

## SEND messages and server API

OCPP 2.1's `NotifyPeriodicEventStream` is a SEND message with no response.
It is registered separately from regular typed handlers, with
`HandleNotifyPeriodicEventStream` or `csms.HandleSend`, and the CSMS never sends
a CALLRESULT or CALLERROR for it.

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

## Known limitations

The `data` of `DataTransfer` is an `any`, so a received `"data": null` cannot be told
from no `data`, and sending it on leaves `data` out. To send `null`, use
`Data: json.RawMessage("null")`. ([#52](https://github.com/seanlee0923/ocpp/issues/52))

## Left to the application

The Profile only manages the typed transport boundary and Boot state.
Schedule computation, DER state, tariff and settlement storage, CA/OCSP/CRL,
private keys, and firmware file and signature verification are implemented
by the library user.

The new Actions do not embed any business service either. DER control
policy, tariff calculation, payment providers, certificate CAs, and
firmware verification are wired to application infrastructure by the
handler. Using the generated requests and confirmations lets Actions
without a profile convenience wrapper be handled through the shared typed
API as well.
