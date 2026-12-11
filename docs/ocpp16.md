# OCPP 1.6

**한국어** | [English](en/ocpp16.md)

WebSocket subprotocol은 `ocpp1.6`이다. 이 프로젝트는 JSON over WebSocket인 OCPP-J만 지원하며
SOAP binding은 지원하지 않는다.

## Core Profile

충전기에서 시작하는 Action은 독립적인 handler로 등록합니다. DB 조회, 승인, 과금,
transaction 저장 등의 업무 로직은 라이브러리 사용자가 구현합니다.

```go
profile.HandleHeartbeat(heartbeatHandler)
profile.HandleStatusNotification(statusNotificationHandler)
profile.HandleAuthorize(authorizeHandler)
profile.HandleStartTransaction(startTransactionHandler)
profile.HandleMeterValues(meterValuesHandler)
profile.HandleStopTransaction(stopTransactionHandler)
profile.HandleDataTransfer(dataTransferHandler)
```

BootNotification 결과가 `Accepted`가 되기 전에는 다른 OCPP 1.6 inbound Action이
`ProtocolError`로 거부됩니다.

BootNotificationConfirmation이 실제 전송된 뒤 초기 설정을 내려야 한다면 After
handler를 등록합니다. 같은 Action에 여러 개를 등록할 수 있고 등록 순서대로 실행되므로,
설정별 또는 모듈별로 나눌 수 있습니다.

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

After handler는 해당 세션의 inbound handler 슬롯을 점유한 채 동기·순차 실행됩니다.
각 outbound CALL에 짧은 개별 deadline을 설정하고, timeout은 callback 수만큼 누적될 수
있으므로 callback 개수와 callback 안의 순차 CALL 수도 작게 유지하세요. 긴 작업은
애플리케이션이 관리하는 bounded worker queue로 넘기는 편이 안전합니다.

```go
state := profile.State(session)
booted := profile.IsBooted(session)
```

CSMS에서 시작하는 Action은 typed call로 호출합니다.

```go
confirmation, err := profile.CallReset(ctx, session, v16.ResetRequest{
    Type: v16.ResetRequestTypeSoft,
})
```

제공되는 outbound API:

- `CallDataTransfer`
- `CallChangeConfiguration`
- `CallGetConfiguration`
- `CallReset`
- `CallRemoteStartTransaction`
- `CallRemoteStopTransaction`
- `CallChangeAvailability`
- `CallUnlockConnector`
- `CallTriggerMessage`

DataTransfer는 양방향이므로 `HandleDataTransfer`와 `CallDataTransfer`를 모두
제공합니다.

등록 상태에 따른 제한은 [Boot 등록 상태와 재연결](registration.md)을 참고하세요. 나머지 생성 Action도 `csms.Handle` 또는 `csms.Call`로 사용할 수 있습니다.

## Security Whitepaper 메시지

OCA의 [Improved security for OCPP 1.6-J](https://openchargealliance.org/my-oca/ocpp/)
백서(edition 4)가 추가한 메시지입니다.

| 용도 | 충전기 → CSMS (`Handle...`) | CSMS → 충전기 (`Call...`) |
|---|---|---|
| 인증서 발급·갱신 | `SignCertificate` | `ExtendedTriggerMessage`, `CertificateSigned` |
| 루트 인증서 관리 | | `InstallCertificate`, `GetInstalledCertificateIds`, `DeleteCertificate` |
| 보안 이벤트·로그 | `SecurityEventNotification`, `LogStatusNotification` | `GetLog` |
| 서명된 펌웨어 업데이트 | `SignedFirmwareStatusNotification` | `SignedUpdateFirmware` |

인증서 갱신은 `CallExtendedTriggerMessage`(`SignChargePointCertificate`)로 요청하고,
충전기가 보낸 CSR을 `HandleSignCertificate`에서 받은 뒤, 서명한 인증서를
`CallCertificateSigned`로 보냅니다. CSR 서명과 인증서 저장은 애플리케이션이 구현합니다.

## 애플리케이션의 몫

OCPP 1.6 transaction ID는 CSMS 애플리케이션이 할당하는 integer다. idTag 승인, connector와
transaction 저장, reservation과 charging profile 정책은 handler에서 구현한다.
