package protocol

import (
	"encoding/json"
	"fmt"
)

// ErrorCode is the error code of a CALLERROR or CALLRESULTERROR.
type ErrorCode string

// The RPC framework error codes. OCPP 1.6 spells two of them differently:
// FormationViolation and OccurenceConstraintViolation, where 2.0.1 and 2.1
// have FormatViolation and OccurrenceConstraintViolation.
const (
	NotImplemented                ErrorCode = "NotImplemented"
	NotSupported                  ErrorCode = "NotSupported"
	FormationViolation            ErrorCode = "FormationViolation"
	FormatViolation               ErrorCode = "FormatViolation"
	InternalError                 ErrorCode = "InternalError"
	ProtocolError                 ErrorCode = "ProtocolError"
	SecurityError                 ErrorCode = "SecurityError"
	PropertyConstraintViolation   ErrorCode = "PropertyConstraintViolation"
	OccurenceConstraintViolation  ErrorCode = "OccurenceConstraintViolation"
	OccurrenceConstraintViolation ErrorCode = "OccurrenceConstraintViolation"
	TypeConstraintViolation       ErrorCode = "TypeConstraintViolation"
	// Deprecated: the OCPP-J errata removed MessageTypeNotSupported; an unknown
	// message type is ignored without a response. The library no longer sends
	// it, but a peer may.
	MessageTypeNotSupported ErrorCode = "MessageTypeNotSupported"
	RpcFrameworkError       ErrorCode = "RpcFrameworkError"
	GenericError            ErrorCode = "GenericError"
)

// HandlerError is returned by an inbound CALL handler to choose the CALLERROR
// that answers it. csms.CallError and station.CallError are this type.
//
// A Code the connection's OCPP version does not define is sent as
// InternalError. Details must marshal to a JSON object; anything else is sent
// as an empty object.
type HandlerError struct {
	Code        ErrorCode
	Description string
	Details     any
}

func (e *HandlerError) Error() string { return e.Description }

// RemoteError is a CALLERROR the peer returned for an outbound CALL.
// csms.RemoteCallError and station.RemoteCallError are this type.
type RemoteError struct {
	Code        ErrorCode
	Description string
	Details     json.RawMessage
}

func (e *RemoteError) Error() string {
	return fmt.Sprintf("OCPP CALLERROR %s: %s", e.Code, e.Description)
}
