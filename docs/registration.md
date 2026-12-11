# Boot 등록 상태와 재연결

**한국어** | [English](en/registration.md)

BootNotification에 답한 상태에 따라 profile이 스펙대로 제한합니다.

| 상태 | CSMS → 충전기 (`Call...`) | 충전기 → CSMS |
|---|---|---|
| `Accepted` | 전부 가능 | 전부 처리 |
| `Pending` | 원격 시작·정지만 `ErrNotBooted` | CSMS가 요청한 메시지만 처리 |
| `Rejected` | 전부 `ErrNotBooted` | 전부 거부 |

`Pending`에서 "요청한 메시지"는 profile의 `CallTriggerMessage`(1.6은
`CallExtendedTriggerMessage`도)로 요청한 메시지와, 2.0.1/2.1의
`CallGetBaseReport`/`CallGetReport`(`NotifyReport`)로 요청한 것입니다. 거부는 1.6에서는
`ProtocolError`, 2.0.1/2.1에서는 스펙이 정한 `SecurityError`입니다. BootNotification은 항상
처리하며, 그때 이전에 요청한 것은 초기화됩니다.

profile은 `csms.Call`로 직접 보낸 요청은 알 수 없습니다. 그렇게 쓰거나 직접 규칙을 정하려면
`Pending`의 메시지를 모두 받고 핸들러에서 `profile.State(session)`으로 판단합니다.

```go
profile.AllowAllWhilePending(true)
```

재연결한 충전기는 OCPP-J 규정상 BootNotification을 다시 보내지 않으므로, 상태를 모르는
세션은 기본적으로 통과시킵니다. 저장해 둔 등록 상태를 적용하려면 restorer를 지정합니다.

```go
profile.SetRegistrationRestorer(func(ctx context.Context, session *csms.Session) (ocpp16.RegistrationState, error) {
    accepted, err := store.IsAccepted(ctx, session.Identity())
    if err != nil {
        return ocpp16.RegistrationUnknown, err // 이 메시지는 거부, 다음 메시지에서 다시 조회
    }
    if !accepted {
        return ocpp16.RegistrationRejected, nil // BootNotification부터 하게 함
    }
    return ocpp16.RegistrationAccepted, nil
})
```
