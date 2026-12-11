# OCPP 1.6

[한국어](../ocpp16.md) | **English**

The WebSocket subprotocol is `ocpp1.6`. This project supports only OCPP-J
(JSON over WebSocket); SOAP binding is not supported.

## Core Profile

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

For the restrictions by registration state, see [Boot registration state and reconnects](registration.md). Any other generated Action can be used through `csms.Handle` or `csms.Call`.

## Security Whitepaper messages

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

## Left to the application

The OCPP 1.6 transaction ID is an integer assigned by the CSMS application.
idTag authorization, connector and transaction storage, and reservation and
charging profile policy are implemented in handlers.
