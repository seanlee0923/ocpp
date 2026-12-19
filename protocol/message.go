package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/seanlee0923/ocpp/internal/validation"
)

// IsValidationError reports whether err is a generated OCPP payload
// constraint violation.
func IsValidationError(err error) bool { return validation.IsError(err) }

type MessageTypeID int

const (
	CallType       MessageTypeID = 2
	CallResultType MessageTypeID = 3
	CallErrorType  MessageTypeID = 4
	// CallResultErrorType is OCPP 2.1's CALLRESULTERROR.
	CallResultErrorType MessageTypeID = 5
	SendType            MessageTypeID = 6
)

var ErrInvalidMessage = errors.New("invalid OCPP message")

// ErrInvalidUTF8 is the ErrInvalidMessage of a message that is not valid UTF-8.
// RFC 6455 §8.1 requires failing the connection, with close code 1007.
var ErrInvalidUTF8 = fmt.Errorf("%w: JSON contains invalid UTF-8", ErrInvalidMessage)

// ErrBinaryMessage is the reason a connection ends when a binary WebSocket
// message arrives: OCPP-J only uses text messages. RFC 6455 close code 1003.
var ErrBinaryMessage = errors.New("OCPP only accepts WebSocket text messages")

type UnsupportedMessageTypeError struct {
	ID   string
	Type MessageTypeID
}

func (e *UnsupportedMessageTypeError) Error() string {
	return fmt.Sprintf("%v: unknown message type %d", ErrInvalidMessage, e.Type)
}

func (e *UnsupportedMessageTypeError) Unwrap() error { return ErrInvalidMessage }

const (
	MaxUniqueIDLength         = 36
	MaxActionLength           = 64
	MaxErrorCodeLength        = 64
	MaxErrorDescriptionLength = 255
)

// Message is implemented by the OCPP-J wire frame types Call, CallResult,
// CallError, CallResultError, and Send. It is sealed because Encode cannot safely
// serialize arbitrary external implementations.
type Message interface {
	Type() MessageTypeID
	UniqueID() string
	ocppMessage()
}

// Payload is implemented by every generated OCPP request and confirmation.
// It describes the wire action and version and validates itself against the
// corresponding official OCPP JSON Schema.
type Payload interface {
	ActionName() string
	Version() Version
	Direction() PayloadDirection
	SchemaName() string
	Validate() error
	ValidateJSON([]byte) error
}

type PayloadDirection uint8

const (
	RequestPayload PayloadDirection = iota + 1
	ConfirmationPayload
)

type Call struct {
	ID      string
	Action  string
	Payload json.RawMessage
}

// Send is an OCPP 2.1 unconfirmed message. The receiver must not return a
// CALLRESULT or CALLERROR.
type Send struct {
	ID      string
	Action  string
	Payload json.RawMessage
}

func (m Call) Type() MessageTypeID { return CallType }
func (m Call) UniqueID() string    { return m.ID }
func (Call) ocppMessage()          {}

func (m Send) Type() MessageTypeID { return SendType }
func (m Send) UniqueID() string    { return m.ID }
func (Send) ocppMessage()          {}

type CallResult struct {
	ID      string
	Payload json.RawMessage
}

func (m CallResult) Type() MessageTypeID { return CallResultType }
func (m CallResult) UniqueID() string    { return m.ID }
func (CallResult) ocppMessage()          {}

type CallError struct {
	ID          string
	Code        ErrorCode
	Description string
	Details     json.RawMessage
}

func (m CallError) Type() MessageTypeID { return CallErrorType }
func (m CallError) UniqueID() string    { return m.ID }
func (CallError) ocppMessage()          {}

// CallResultError is an OCPP 2.1 message reporting that a CALLRESULT could
// not be processed. ID is that of the CALLRESULT it refers to. It is never
// answered.
type CallResultError struct {
	ID          string
	Code        ErrorCode
	Description string
	Details     json.RawMessage
}

func (m CallResultError) Type() MessageTypeID { return CallResultErrorType }
func (m CallResultError) UniqueID() string    { return m.ID }
func (CallResultError) ocppMessage()          {}

// DecodeVersion decodes a frame received on a connection that negotiated
// version. Unlike Decode, it reports a message type that version does not
// define (SEND and CALLRESULTERROR before OCPP 2.1) as an
// *UnsupportedMessageTypeError, whatever the rest of the frame looks like.
func DecodeVersion(version Version, data []byte) (Message, error) {
	return decode(data, func(messageType MessageTypeID) bool {
		return version == OCPP21 || (messageType != SendType && messageType != CallResultErrorType)
	})
}

// Decode decodes an OCPP-J frame of any message type known to any supported
// version.
func Decode(data []byte) (Message, error) {
	return decode(data, func(MessageTypeID) bool { return true })
}

func decode(data []byte, defined func(MessageTypeID) bool) (Message, error) {
	if !utf8.Valid(data) {
		return nil, ErrInvalidUTF8
	}
	if err := validateJSONSyntax(data); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var fields []json.RawMessage
	if err := decoder.Decode(&fields); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMessage, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing JSON value", ErrInvalidMessage)
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("%w: empty array", ErrInvalidMessage)
	}

	var messageType MessageTypeID
	if err := json.Unmarshal(fields[0], &messageType); err != nil {
		return nil, fmt.Errorf("%w: invalid message type", ErrInvalidMessage)
	}

	if !defined(messageType) {
		return nil, unsupportedMessageType(messageType, fields)
	}

	switch messageType {
	case CallType:
		if len(fields) != 4 {
			return nil, fmt.Errorf("%w: CALL requires 4 fields", ErrInvalidMessage)
		}
		var id, action string
		if err := json.Unmarshal(fields[1], &id); err != nil || !validLength(id, MaxUniqueIDLength) {
			return nil, fmt.Errorf("%w: invalid CALL unique ID", ErrInvalidMessage)
		}
		if err := json.Unmarshal(fields[2], &action); err != nil || !validLength(action, MaxActionLength) {
			return nil, fmt.Errorf("%w: invalid CALL action", ErrInvalidMessage)
		}
		payload, ok := receivedPayload(fields[3])
		if !ok {
			return nil, fmt.Errorf("%w: CALL payload must be an object", ErrInvalidMessage)
		}
		return Call{ID: id, Action: action, Payload: payload}, nil
	case SendType:
		if len(fields) != 4 {
			return nil, fmt.Errorf("%w: SEND requires 4 fields", ErrInvalidMessage)
		}
		var id, action string
		if err := json.Unmarshal(fields[1], &id); err != nil || !validLength(id, MaxUniqueIDLength) {
			return nil, fmt.Errorf("%w: invalid SEND unique ID", ErrInvalidMessage)
		}
		if err := json.Unmarshal(fields[2], &action); err != nil || !validLength(action, MaxActionLength) {
			return nil, fmt.Errorf("%w: invalid SEND action", ErrInvalidMessage)
		}
		payload, ok := receivedPayload(fields[3])
		if !ok {
			return nil, fmt.Errorf("%w: SEND payload must be an object", ErrInvalidMessage)
		}
		return Send{ID: id, Action: action, Payload: payload}, nil
	case CallResultType:
		if len(fields) != 3 {
			return nil, fmt.Errorf("%w: CALLRESULT requires 3 fields", ErrInvalidMessage)
		}
		var id string
		if err := json.Unmarshal(fields[1], &id); err != nil || !validLength(id, MaxUniqueIDLength) {
			return nil, fmt.Errorf("%w: invalid CALLRESULT", ErrInvalidMessage)
		}
		payload, ok := receivedPayload(fields[2])
		if !ok {
			return nil, fmt.Errorf("%w: invalid CALLRESULT", ErrInvalidMessage)
		}
		return CallResult{ID: id, Payload: payload}, nil
	case CallErrorType:
		return decodeError("CALLERROR", fields)
	case CallResultErrorType:
		decoded, err := decodeError("CALLRESULTERROR", fields)
		if err != nil {
			return nil, err
		}
		return CallResultError(decoded.(CallError)), nil
	default:
		return nil, unsupportedMessageType(messageType, fields)
	}
}

// decodeError decodes the five-field layout CALLERROR and CALLRESULTERROR
// share.
func decodeError(name string, fields []json.RawMessage) (Message, error) {
	if len(fields) != 5 {
		return nil, fmt.Errorf("%w: %s requires 5 fields", ErrInvalidMessage, name)
	}
	var id, code, description string
	if json.Unmarshal(fields[1], &id) != nil || !validLength(id, MaxUniqueIDLength) || json.Unmarshal(fields[2], &code) != nil || !validLength(code, MaxErrorCodeLength) || json.Unmarshal(fields[3], &description) != nil || utf8.RuneCountInString(description) > MaxErrorDescriptionLength || !isObject(fields[4]) {
		return nil, fmt.Errorf("%w: invalid %s", ErrInvalidMessage, name)
	}
	return CallError{ID: id, Code: ErrorCode(code), Description: description, Details: fields[4]}, nil
}

func unsupportedMessageType(messageType MessageTypeID, fields []json.RawMessage) error {
	id := "-1"
	if len(fields) > 1 {
		var candidate string
		if json.Unmarshal(fields[1], &candidate) == nil && validLength(candidate, MaxUniqueIDLength) {
			id = candidate
		}
	}
	return &UnsupportedMessageTypeError{ID: id, Type: messageType}
}

func Encode(message Message) ([]byte, error) {
	switch m := message.(type) {
	case Call:
		if !validLength(m.ID, MaxUniqueIDLength) || !validLength(m.Action, MaxActionLength) || !isObject(normalizedObject(m.Payload)) {
			return nil, fmt.Errorf("%w: invalid CALL", ErrInvalidMessage)
		}
		return json.Marshal([]any{CallType, m.ID, m.Action, normalizedObject(m.Payload)})
	case Send:
		if !validLength(m.ID, MaxUniqueIDLength) || !validLength(m.Action, MaxActionLength) || !isObject(normalizedObject(m.Payload)) {
			return nil, fmt.Errorf("%w: invalid SEND", ErrInvalidMessage)
		}
		return json.Marshal([]any{SendType, m.ID, m.Action, normalizedObject(m.Payload)})
	case CallResult:
		if !validLength(m.ID, MaxUniqueIDLength) || !isObject(normalizedObject(m.Payload)) {
			return nil, fmt.Errorf("%w: invalid CALLRESULT", ErrInvalidMessage)
		}
		return json.Marshal([]any{CallResultType, m.ID, normalizedObject(m.Payload)})
	case CallError:
		if !validLength(m.ID, MaxUniqueIDLength) || !validLength(string(m.Code), MaxErrorCodeLength) || utf8.RuneCountInString(m.Description) > MaxErrorDescriptionLength || !isObject(normalizedObject(m.Details)) {
			return nil, fmt.Errorf("%w: invalid CALLERROR", ErrInvalidMessage)
		}
		return json.Marshal([]any{CallErrorType, m.ID, m.Code, m.Description, normalizedObject(m.Details)})
	case CallResultError:
		if !validLength(m.ID, MaxUniqueIDLength) || !validLength(string(m.Code), MaxErrorCodeLength) || utf8.RuneCountInString(m.Description) > MaxErrorDescriptionLength || !isObject(normalizedObject(m.Details)) {
			return nil, fmt.Errorf("%w: invalid CALLRESULTERROR", ErrInvalidMessage)
		}
		return json.Marshal([]any{CallResultErrorType, m.ID, m.Code, m.Description, normalizedObject(m.Details)})
	default:
		return nil, fmt.Errorf("unsupported message type %T", message)
	}
}

func validLength(value string, maximum int) bool {
	length := utf8.RuneCountInString(value)
	return length > 0 && length <= maximum
}

func validateJSONSyntax(data []byte) error {
	if !utf8.Valid(data) {
		return errors.New("JSON contains invalid UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := parseJSONValue(decoder, 0); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return errors.New("JSON contains a trailing value")
		}
		return err
	}
	return nil
}

// maxJSONDepth bounds how deeply nested a `{`/`[` frame's JSON is allowed to
// be. Without a limit, a frame well within the default ReadLimit (e.g.
// ~500K nested `[`) drives a matching amount of Go call-stack growth in
// parseJSONValue — a real stack overflow, which is an unrecoverable runtime
// fatal error (not a panic), crashing the whole process rather than just
// rejecting one frame. 64 comfortably covers any real OCPP payload shape.
const maxJSONDepth = 64

func parseJSONValue(decoder *json.Decoder, depth int) error {
	if depth > maxJSONDepth {
		return fmt.Errorf("JSON nesting exceeds maximum depth of %d", maxJSONDepth)
	}
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("JSON object key is not a string")
			}
			if _, duplicate := seen[key]; duplicate {
				return fmt.Errorf("duplicate JSON object key %q", key)
			}
			seen[key] = struct{}{}
			if err := parseJSONValue(decoder, depth+1); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil {
			return err
		}
		if closing != json.Delim('}') {
			return errors.New("invalid JSON object closing delimiter")
		}
	case '[':
		for decoder.More() {
			if err := parseJSONValue(decoder, depth+1); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil {
			return err
		}
		if closing != json.Delim(']') {
			return errors.New("invalid JSON array closing delimiter")
		}
	default:
		return fmt.Errorf("unexpected JSON delimiter %q", delimiter)
	}
	return nil
}

// receivedPayload returns the payload of a received CALL, SEND or CALLRESULT.
// With no payload OCPP-J allows `null` as well as `{}` (1.6 §4.2.1, 2.x Part 4
// §4.1.5); `null` is read as `{}`, and anything but an object is refused.
func receivedPayload(raw json.RawMessage) (json.RawMessage, bool) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return json.RawMessage(`{}`), true
	}
	return raw, isObject(raw)
}

func isObject(raw json.RawMessage) bool {
	var object map[string]json.RawMessage
	return json.Unmarshal(raw, &object) == nil && object != nil
}

func normalizedObject(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}
