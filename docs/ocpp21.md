# OCPP 2.1

**한국어** | [English](en/ocpp21.md)

WebSocket subprotocol은 `ocpp2.1`이며 생성 타입은 Edition 2 Schema를 기준으로 한다.
2.0.1 Core API 외에 smart charging, dynamic schedule, DER, tariff/payment, battery swap,
periodic event stream, certificate와 firmware 관련 typed wrapper를 제공한다.

## SEND 메시지와 서버 API

OCPP 2.1의 `NotifyPeriodicEventStream`은 응답 없는 SEND 메시지입니다. 일반 typed
handler와 분리된 API(`HandleNotifyPeriodicEventStream` 또는 `csms.HandleSend`)로
등록하며 CSMS는 CALLRESULT나 CALLERROR를 보내지 않습니다.

```go
err := profile21.HandleNotifyPeriodicEventStream(func(
    ctx context.Context,
    session *csms.Session,
    request v21.NotifyPeriodicEventStreamRequest,
) error {
    // stream 값을 저장하거나 전달합니다.
    return nil
})
```

OCPP 2.1 Profile은 Core 외에 다음 서버 API를 제공합니다.

- 스마트 충전과 에너지 전송
- 우선 충전과 동적 스케줄, aFRR 신호
- DER 제어와 상태 보고
- tariff, 비용, 정산, 웹 결제, VAT 검증
- 배터리 교환
- 주기 이벤트 스트림
- 인증서, ISO 15118 인증서와 firmware lifecycle

주기 이벤트 스트림의 방향은 다음과 같습니다.

- Charging Station → CSMS CALL: `OpenPeriodicEventStream`, `ClosePeriodicEventStream`
- CSMS → Charging Station CALL: `GetPeriodicEventStream`, `AdjustPeriodicEventStream`
- Charging Station → CSMS SEND: `NotifyPeriodicEventStream`

## 알려진 한계

`DataTransfer`의 `data`는 `any` 타입이라 받은 `"data": null`과 `data`가 없는 경우를 구분하지
못하며, 그대로 다시 보내면 `data`가 빠진다. 보낼 때 `null`이 필요하면
`Data: json.RawMessage("null")`을 쓴다. ([#52](https://github.com/seanlee0923/ocpp/issues/52))

## 애플리케이션의 몫

Profile은 typed 통신 경계와 Boot 상태만 관리합니다. 스케줄 계산, DER 상태, tariff와
정산 저장소, CA/OCSP/CRL, private key, firmware 파일 및 서명 검증은 라이브러리
사용자가 구현합니다.

새로운 Action도 업무 서비스를 내장하지 않는다. DER 제어 정책, tariff 계산, payment provider,
인증서 CA와 firmware 검증은 handler가 애플리케이션 인프라에 연결한다. 생성 request와
confirmation을 사용하면 profile convenience wrapper가 없는 Action도 공통 typed API로 처리할
수 있다.
