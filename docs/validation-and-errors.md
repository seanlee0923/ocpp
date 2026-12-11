# 검증과 오류 처리

**한국어** | [English](en/validation-and-errors.md)

생성 payload는 `Validate`와 `ValidateJSON`을 제공한다. 네트워크 입력은 struct decode 전에 raw
JSON으로 검증되어 unknown property, required, enum, 타입, 길이, 범위와 format 위반을 막는다.
직접 `json.Unmarshal`한 값은 자동 검증되지 않으므로 애플리케이션에서 생성 타입을 별도로
사용할 때는 `Validate()`를 호출한다.

OCPP 2.x 스키마는 JSON Schema draft-06이라 `integer`가 소수부가 0인 모든 숫자를 뜻한다.
`20000.0`이나 `2e4`도 정수로 검증을 통과하며, typed handler(`Handle`, `HandleSend`,
`HandleAfter`)와 `Call`은 이 값을 생성 타입의 `int` 필드로 디코딩한다. OCPP 1.6 payload에도
같은 규칙을 적용한다. router middleware나 raw `Handler`처럼 원본 payload를 받는 곳에서는 생성
타입에 직접 `json.Unmarshal`하지 말고 `protocol.DecodePayload[T](payload)`를 쓴다. typed handler와
같은 스키마 검증과 디코딩을 수행한다. `json.Unmarshal`은 이런 값을 `int`로 받지 않아 오류가 나고
스키마 검증도 하지 않는다.

Inbound request 위반은 OCPP-J CALLERROR로 변환된다.

| 제약 | 결과 |
|---|---|
| unknown property, enum, 길이·범위·format | `PropertyConstraintViolation` |
| required 또는 배열 항목 수 | version별 occurrence violation |
| JSON field 타입 | `TypeConstraintViolation` |
| payload 문법 | 1.6 `FormationViolation`, 2.x `FormatViolation` |

OCPP 1.6 wire spelling은 `OccurenceConstraintViolation`, OCPP 2.x는
`OccurrenceConstraintViolation`이다. 라이브러리는 이 규격 차이를 그대로 유지한다.

분기 가능한 주요 오류에는 설정, handler 등록, unique ID, pending limit와 session 종료
sentinel이 있다. 문자열을 비교하지 말고 `errors.Is`를 사용한다. 원격 CALLERROR와 생성 검증
오류는 각각 `errors.As`와 `protocol.IsValidationError`로 확인한다.

handler의 일반 Go error는 내부 내용을 노출하지 않는 `InternalError`가 된다. 공개 close reason과
구조화 로그에도 credential, payload, idToken과 handler error 문자열을 포함하지 않는다.

## CALLERROR 타입

handler에서 반환하는 `CallError`와 상대가 보낸 `RemoteCallError`는 `csms`와 `station`이 같은
타입을 쓴다(`protocol.HandlerError`, `protocol.RemoteError`). 어느 쪽 이름으로 `errors.As`를
해도 잡힌다. `Details`는 JSON 객체로 인코딩되는 값이어야 하며, 아니면 빈 객체로 전송된다.

## 프로토콜 수준의 처리

잘못된 confirmation은 `InternalError`로 변환됩니다. 알 수 없는 MessageType은 OCPP-J
규정대로 무시하며 연결을 유지합니다. OCPP 2.0.1/2.1에서는 `MessageTypeNotSupported`
CALLERROR로도 알립니다. OCPP 2.1의 `CALLRESULTERROR`는 `Config.OnCallResultError`로
전달됩니다.

## 분기할 수 있는 오류

### 서버 (`csms`)

- `csms.ErrInvalidConfiguration`
- `csms.ErrInvalidHandlerRegistration`
- `csms.ErrHandlerAlreadyRegistered`
- `csms.ErrUniqueIDGeneration`
- `csms.ErrDuplicateUniqueID`
- `csms.ErrTooManyPendingCalls`
- `csms.ErrSessionClosed`, `csms.ErrSessionReplaced`, `csms.ErrServerShutdown`
- `csms.ErrPongTimeout`, `csms.ErrIdleTimeout`
- `csms.ErrHandlerQueueFull`
- `csms.ErrAuthenticationFailed`, `csms.ErrAuthenticationUnavailable` (`Authenticator`가 반환)

### 충전기 (`station`)

- `station.ErrInvalidConfiguration`
- `station.ErrInvalidHandlerRegistration`, `station.ErrHandlerAlreadyRegistered`
- `station.ErrUniqueIDGeneration`, `station.ErrDuplicateUniqueID`
- `station.ErrTooManyPendingCalls`
- `station.ErrNotConnected`
- `station.ErrStopped`, `station.ErrReconnectRequested`, `station.ErrAlreadyRunning`
- `station.ErrPongTimeout`
- `*station.HandshakeError` — CSMS가 접속을 거절함 (`errors.As`)


오류 비교에는 문자열 대신 `errors.Is`와 `errors.As`를 사용합니다. Charging Station이 보낸
CALLERROR는 `*csms.RemoteCallError`로(`station`에서는 CSMS가 보낸 것이
`*station.RemoteCallError`로) 반환되며 `Code`는 `protocol.ErrorCode`입니다.
