# Validation and error handling

[한국어](../validation-and-errors.md) | **English**

Generated payloads provide `Validate` and `ValidateJSON`. Network input is
validated as raw JSON before it is decoded into a struct, blocking unknown
properties and violations of required, enum, type, length, range, and
format constraints. A value produced by calling `json.Unmarshal` directly is
not automatically validated, so applications that use generated types on
their own should call `Validate()` explicitly.

The OCPP 2.x schemas are JSON Schema draft-06, where `integer` means any
number with a zero fractional part. Values such as `20000.0` or `2e4` pass
validation as integers, and the typed handlers (`Handle`, `HandleSend`,
`HandleAfter`) and `Call` decode them into the generated types' `int` fields.
The same rule applies to OCPP 1.6 payloads. Where you receive a raw payload,
such as in router middleware or a raw `Handler`, use
`protocol.DecodePayload[T](payload)` instead of calling `json.Unmarshal` on a
generated type: it performs the same schema validation and decoding as the
typed handlers. `json.Unmarshal` fails on such values, because
`encoding/json` does not decode them into an `int`, and it skips schema
validation.

Inbound request violations are converted into an OCPP-J CALLERROR.

| Constraint | Result |
|---|---|
| Unknown property, enum, length/range/format | `PropertyConstraintViolation` |
| Required field or array item count | Version-specific occurrence violation |
| JSON field type | `TypeConstraintViolation` |
| Payload syntax | 1.6 `FormationViolation`, 2.x `FormatViolation` |

The OCPP 1.6 wire spelling is `OccurenceConstraintViolation`; OCPP 2.x uses
`OccurrenceConstraintViolation`. The library preserves this spec
inconsistency as-is.

Errors that can be branched on include configuration, handler registration,
unique ID, pending limit, and session closure sentinels. Use `errors.Is`
instead of comparing strings. A remote CALLERROR and a generated validation
error can be checked with `errors.As` and `protocol.IsValidationError`
respectively.

A plain Go error returned by a handler becomes an `InternalError` that does
not expose its internal content. Public close reasons and structured logs
likewise never include credentials, payloads, idTokens, or handler error
strings.

## CALLERROR types

`csms` and `station` share one type for the `CallError` a handler returns and
one for the `RemoteCallError` a peer sends (`protocol.HandlerError`,
`protocol.RemoteError`), so `errors.As` with either package name matches.
`Details` must encode to a JSON object; anything else is sent as an empty one.
