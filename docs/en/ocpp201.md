# OCPP 2.0.1

[한국어](../ocpp201.md) | **English**

The WebSocket subprotocol is `ocpp2.0.1`, and generated types are based on the
Edition 4 Schemas.

## Core Profile

`profiles/ocpp201` provides the Boot registration state and the Core typed API.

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
        Status:      v201.BootNotificationConfirmationRegistrationStatusEnumAccepted,
    }, nil
})
```

- Station → CSMS handlers: `Heartbeat`, `StatusNotification`, `Authorize`,
  `TransactionEvent`, `MeterValues`, `NotifyReport`
- CSMS → station calls: `GetVariables`, `SetVariables`, `GetBaseReport`,
  `RequestStartTransaction`, `RequestStopTransaction`, `Reset`

Actions without a wrapper (Device Model, monitoring, display, reservation, smart
charging, certificates, firmware and more) are available through the generated
types with `csms.Handle` and `csms.Call`.

Registration state works as in 1.6
([Boot registration state and reconnects](registration.md)). Outbound calls on a
`Pending` or `Rejected` session return `ocpp201.ErrNotBooted`.

## Left to the application

In 2.0.1, TransactionEvent is the center of the transaction lifecycle, replacing
1.6's Start/StopTransaction. Consistency and persistence of transactionId, seqNo
and eventType are the application's responsibility.
