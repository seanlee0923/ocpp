# Boot registration state and reconnects

[한국어](../registration.md) | **English**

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
