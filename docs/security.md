# 인증과 TLS

**한국어** | [English](en/security.md)

`csms.SecurityConfig`는 WebSocket handshake 정책을 구성한다.

| 값 | 정책 |
|---|---|
| `SecurityProfileUnsecured` | TLS/Basic Auth를 강제하지 않음 |
| `SecurityProfileBasicAuth` | Basic Auth 요구 |
| `SecurityProfileTLSBasicAuth` | TLS와 Basic Auth 요구 |
| `SecurityProfileTLSClientCertificate` | TLS와 검증된 client certificate 요구 |

Profile 1 이상에서는 `Authenticator`가 필요하다.

```go
Security: csms.SecurityConfig{
    Profile: csms.SecurityProfileBasicAuth,
    Authenticator: csms.AuthenticatorFunc(func(
        ctx context.Context,
        request csms.AuthenticationRequest,
    ) (csms.Principal, error) {
        if !validCredential(request.Identity, request.Basic) {
            return csms.Principal{}, csms.ErrAuthenticationFailed
        }
        return csms.Principal{ID: request.Identity}, nil
    }),
},
```

Basic Auth username은 기본적으로 URL identity와 같아야 한다. 특별한 배포 환경에서만
`AllowBasicUsernameMismatch`를 사용한다. password byte slice는 callback이 끝난 뒤 지워지므로
보관하지 않는다.

Profile 2/3의 TLS는 `http.Server` 또는 앞단 TLS listener가 제공해야 한다. client certificate는
Go TLS가 검증한 `VerifiedChains`가 있어야 한다. reverse proxy에서 전달한 임의 header를
인증된 TLS 정보로 신뢰하지 않는다.

`HandshakeLimiter`, `ValidateIdentity`, `OnEvent`로 rate limit, identity 정책과 보안 이벤트를
연결할 수 있다. OCPP 인증서 Action의 transport 타입은 제공하지만 CA, private key, OCSP/CRL과
인증서 lifecycle은 애플리케이션 인프라의 책임이다.

`Authenticator.Authenticate`와 `HandshakeLimiter.Allow`는 해당 handshake 하나를 처리하는
HTTP goroutine에서 동기 실행되므로, 느리거나 멈춘 구현체는 그 Charging Station 한 대의
연결 시도만 지연시키고 서버 전체를 막지는 않는다 — 다만 영원히 반환하지 않으면 그 goroutine과
대기 중인 upgrade는 클라이언트가 TCP 연결을 유지하는 한 계속 남는다. 두 콜백 모두 빠르게
반환해야 한다.

## TLS 설정과 인증서 검증

OCPP 2.0.1/2.1(Part 2 A00.FR.318)은 CSMS가 다음 네 가지 암호 스위트를 지원하도록 요구합니다.
`TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256`, `TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384`,
`TLS_RSA_WITH_AES_128_GCM_SHA256`, `TLS_RSA_WITH_AES_256_GCM_SHA384`. Go의 기본 설정은 RSA 키 교환
스위트를 제공하지 않으므로, 그것만 지원하는 충전기는 접속하지 못합니다. `tls.Config`에
`csms.TLSCipherSuites()`를 지정하세요. ECDSA 스위트에는 ECDSA 키의 인증서가 필요하므로, 모든
충전기를 받으려면 RSA와 ECDSA 인증서를 `Certificates`에 함께 넣습니다. TLS 최소 버전은 1.2입니다
(A00.FR.313).

```go
TLSConfig: &tls.Config{
    MinVersion:   tls.VersionTLS12,
    CipherSuites: csms.TLSCipherSuites(),
},
```

Profile 3에서는 라이브러리가 인증서 체인이 검증됐는지만 확인합니다. 아래 두 가지는
`Authenticator`에서 직접 확인해야 합니다.

- 인증서가 이 충전기의 것인지: subject의 CN이 충전기 식별자인지 (A00.FR.405)
- 인증서를 운영사가 발급했는지: subject의 O(organization)가 운영사 이름인지 (A00.FR.404)

[mTLS 예제](../examples/mtls)가 둘 다 보여 줍니다. 비밀번호는 UTF-8 문자열로 보내야 하고(A00.FR.205)
OCPP 2.0.1은 최소 16자를 요구하므로, 비밀번호 정책은 `Authenticator`에서 정합니다.

실행 가능한 설정 예제:

- [Security Profile 1 Basic Auth](../examples/basic-auth)
- [Security Profile 2 TLS와 Basic Auth](../examples/tls-basic-auth)
- [Security Profile 3 mutual TLS](../examples/mtls)

TLS 예제는 실제 인증서를 저장소에 포함하지 않고 환경변수로 certificate, private key와
client CA 경로를 받는다.

## 접속 속도 제한

`HandshakeLimiter`로 접속 시도를 제한합니다. `NewIPRateLimiter`는 IP별 고정 윈도우 제한입니다.

```go
limiter, err := csms.NewIPRateLimiter(20, time.Minute)

server, err := csms.New(csms.Config{
    Security: csms.SecurityConfig{
        Profile:          csms.SecurityProfileTLSBasicAuth,
        HandshakeLimiter: limiter,
        Authenticator: csms.AuthenticatorFunc(func(
            ctx context.Context,
            request csms.AuthenticationRequest,
        ) (csms.Principal, error) {
            if !verify(request.Identity, request.Basic.Password) {
                return csms.Principal{}, csms.ErrAuthenticationFailed
            }
            return csms.Principal{ID: request.Identity}, nil
        }),
    },
})
```

`HandshakeLimiter`를 설정하지 않으면(기본) 접속 제한은 없습니다.

### 로드 밸런서나 프록시 뒤에서

> **주의:** `NewIPRateLimiter`는 TCP 접속의 상대 주소(`RemoteAddr`)로 구분합니다. 앞에 로드
> 밸런서나 프록시가 있으면 모든 충전기가 그 IP 하나로 보여 제한을 함께 나눠 씁니다. 서버를
> 재시작해 충전기들이 한꺼번에 접속하면 대부분이 `429 Too Many Requests`를 받을 수 있습니다.
> 원본 IP를 그대로 넘기는 L4 로드 밸런서라면 해당하지 않습니다.

라이브러리는 `X-Forwarded-For`를 읽지 않습니다. 클라이언트가 지어낼 수 있는 값이라, 어떤
프록시를 믿을지는 배포 환경만 알기 때문입니다. 대신 요청 header를 넘겨주므로 감싸서 씁니다.

```go
limiter, err := csms.NewIPRateLimiter(20, time.Minute)
if err != nil {
    return err
}

behindLB := csms.HandshakeLimiterFunc(func(ctx context.Context, attempt csms.HandshakeAttempt) bool {
    if values := attempt.Header.Values("X-Forwarded-For"); len(values) > 0 {
        // 맨 오른쪽이 우리 로드 밸런서가 붙인 값이다.
        // 그 왼쪽 값들은 클라이언트가 위조할 수 있다.
        parts := strings.Split(values[len(values)-1], ",")
        attempt.RemoteAddr = strings.TrimSpace(parts[len(parts)-1])
    }
    return limiter.Allow(ctx, attempt)
})

server, err := csms.New(csms.Config{
    Router:   router,
    Security: csms.SecurityConfig{HandshakeLimiter: behindLB},
})
```

이 예시는 서버에 **로드 밸런서를 거쳐서만** 접근할 수 있고, 앞단의 프록시가 하나일 때
안전합니다. 직접 접근이 가능하면 header를 위조해 제한을 피할 수 있습니다. IP 대신 충전기
identity(`attempt.Identity`)로 제한하거나, 끄고 로드 밸런서의 제한 기능을 써도 됩니다.
