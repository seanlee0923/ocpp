# Authentication and TLS

[한국어](../security.md) | **English**

`csms.SecurityConfig` configures the WebSocket handshake policy.

| Value | Policy |
|---|---|
| `SecurityProfileUnsecured` | No TLS/Basic Auth enforced |
| `SecurityProfileBasicAuth` | Basic Auth required |
| `SecurityProfileTLSBasicAuth` | TLS and Basic Auth required |
| `SecurityProfileTLSClientCertificate` | TLS and a verified client certificate required |

An `Authenticator` is required for Profile 1 and above.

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

By default the Basic Auth username must match the URL identity. Use
`AllowBasicUsernameMismatch` only for special deployments. The password
byte slice is cleared after the callback returns, so it should not be
retained.

TLS for Profile 2/3 must be provided by `http.Server` or a front-end TLS
listener. A client certificate requires `VerifiedChains` as verified by Go's
TLS stack. Arbitrary headers forwarded by a reverse proxy are never trusted
as verified TLS information.

`HandshakeLimiter`, `ValidateIdentity`, and `OnEvent` let you wire in rate
limiting, identity policy, and security events. The library provides the
transport type for OCPP certificate Actions, but the CA, private keys,
OCSP/CRL, and certificate lifecycle are the application infrastructure's
responsibility.

`Authenticator.Authenticate` and `HandshakeLimiter.Allow` run synchronously
on the HTTP goroutine handling that one handshake, so a slow or hung
implementation only stalls that single Charging Station's connection
attempt rather than the whole server — but if it never returns, that
goroutine and the pending upgrade leak for as long as the client keeps the
underlying TCP connection open. Both should return promptly.

## TLS configuration and certificate checks

OCPP 2.0.1/2.1 (Part 2 A00.FR.318) require a CSMS to support four cipher suites:
`TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256`, `TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384`,
`TLS_RSA_WITH_AES_128_GCM_SHA256` and `TLS_RSA_WITH_AES_256_GCM_SHA384`. Go does not
offer the RSA key exchange suites by default, so a Charging Station that supports
only those cannot connect. Set `csms.TLSCipherSuites()` in the `tls.Config`. The
ECDSA suites need a certificate with an ECDSA key, so to serve every station give
`Certificates` both an RSA and an ECDSA certificate. The minimum TLS version is
1.2 (A00.FR.313).

```go
TLSConfig: &tls.Config{
    MinVersion:   tls.VersionTLS12,
    CipherSuites: csms.TLSCipherSuites(),
},
```

With Profile 3 the library only checks that the certificate chain was verified.
Two more checks are up to your `Authenticator`:

- that the certificate belongs to this station: the subject's CN is the station
  identity (A00.FR.405)
- that the operator issued it: the subject's O (organization) is the operator's
  name (A00.FR.404)

The [mTLS example](../../examples/mtls) shows both. The password has to be sent as a
UTF-8 string (A00.FR.205) and OCPP 2.0.1 asks for at least 16 characters, so the
password policy is for your `Authenticator` to set.

Runnable configuration examples:

- [Security Profile 1 Basic Auth](../../examples/basic-auth)
- [Security Profile 2 TLS with Basic Auth](../../examples/tls-basic-auth)
- [Security Profile 3 mutual TLS](../../examples/mtls)

The TLS examples do not include real certificates in the repository; they
read the certificate, private key, and client CA paths from environment
variables.

## Rate limiting

`HandshakeLimiter` limits connection attempts. `NewIPRateLimiter` applies a fixed window per IP.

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

Without a `HandshakeLimiter` (the default) connection attempts are not limited.

### Behind a load balancer or proxy

> **Note:** `NewIPRateLimiter` tells clients apart by the TCP peer address
> (`RemoteAddr`). Behind a load balancer or proxy, every charging station appears
> to have that one address and they share a single limit, so after a restart,
> when they all reconnect at once, most of them may get `429 Too Many Requests`.
> This does not apply to an L4 load balancer that preserves the source address.

The library does not read `X-Forwarded-For`: a client can put anything in it, and
only your deployment knows which proxy to trust. It does pass you the request
headers, so wrap the limiter.

```go
limiter, err := csms.NewIPRateLimiter(20, time.Minute)
if err != nil {
    return err
}

behindLB := csms.HandshakeLimiterFunc(func(ctx context.Context, attempt csms.HandshakeAttempt) bool {
    if values := attempt.Header.Values("X-Forwarded-For"); len(values) > 0 {
        // The rightmost value was added by our load balancer.
        // The ones to its left can be forged by the client.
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

This is safe only if the server can be reached **through the load balancer
alone**, with a single proxy in front; with direct access, a client can forge the
header to avoid the limit. You can also limit by charging station identity
(`attempt.Identity`) instead, or leave this off and use the load balancer's own
rate limiting.
