// Package rpcerror builds the CALLERROR that answers a frame which is not a
// valid OCPP-J message, shared by csms and station.
package rpcerror

import (
	"encoding/json"
	"unicode/utf8"

	"github.com/seanlee0923/ocpp/protocol"
)

// callID returns the unique ID of data if it is a CALL whose ID can be read,
// even when the rest of it is not valid.
func callID(data []byte) (string, bool) { return idOf(data, protocol.CallType) }

// idOf returns the unique ID of data if it is a message of the given type
// whose ID can be read, even when the rest of it is not valid.
func idOf(data []byte, want protocol.MessageTypeID) (string, bool) {
	var fields []json.RawMessage
	if json.Unmarshal(data, &fields) != nil || len(fields) < 2 {
		return "", false
	}
	var messageType protocol.MessageTypeID
	if json.Unmarshal(fields[0], &messageType) != nil || messageType != want {
		return "", false
	}
	var id string
	if json.Unmarshal(fields[1], &id) != nil {
		return "", false
	}
	if length := utf8.RuneCountInString(id); length == 0 || length > protocol.MaxUniqueIDLength {
		return "", false
	}
	return id, true
}

// code is the CALLERROR code for a CALL that is not valid OCPP-J: 1.6 has no
// code for the framing itself, only FormationViolation for a message that does
// not conform to its structure.
func code(version protocol.Version) protocol.ErrorCode {
	if version == protocol.OCPP16 {
		return protocol.FormationViolation
	}
	return protocol.RpcFrameworkError
}

func callError(version protocol.Version, id string) protocol.CallError {
	return protocol.CallError{
		ID: id, Code: code(version),
		Description: "message is not a valid OCPP-J message", Details: json.RawMessage(`{}`),
	}
}

// ForReadableCall returns the CALLERROR that answers data when it is a CALL
// that is not valid but whose ID can be read, so the connection can stay open:
// the sender is waiting for an answer to that ID. It returns false for anything
// else, and always for invalid UTF-8, which RFC 6455 §8.1 requires to fail the
// WebSocket connection.
func ForReadableCall(version protocol.Version, data []byte) (protocol.CallError, bool) {
	if !utf8.Valid(data) {
		return protocol.CallError{}, false
	}
	id, ok := callID(data)
	if !ok {
		return protocol.CallError{}, false
	}
	return callError(version, id), true
}

// ForReadableResult returns the CALLRESULTERROR that answers data when it is
// a CALLRESULT that is not valid but whose ID can be read. Only OCPP 2.1 has
// CALLRESULTERROR; elsewhere, and for invalid UTF-8, it returns false.
func ForReadableResult(version protocol.Version, data []byte) (protocol.CallResultError, bool) {
	if version != protocol.OCPP21 || !utf8.Valid(data) {
		return protocol.CallResultError{}, false
	}
	id, ok := idOf(data, protocol.CallResultType)
	if !ok {
		return protocol.CallResultError{}, false
	}
	return protocol.CallResultError{
		ID: id, Code: protocol.FormatViolation,
		Description: "message is not a valid OCPP-J response", Details: json.RawMessage(`{}`),
	}, true
}

// ForInvalidMessage returns the CALLERROR to answer data with, and false if
// nothing should be sent: a frame that is recognizably a response or a SEND
// must not be answered, and OCPP 1.6 can only answer a CALL whose ID can be
// read. On OCPP 2.x, when the message ID cannot be read the CALLERROR carries
// "-1", as OCPP-J requires.
func ForInvalidMessage(version protocol.Version, data []byte) (protocol.CallError, bool) {
	if id, ok := callID(data); ok {
		return callError(version, id), true
	}
	if version == protocol.OCPP16 {
		return protocol.CallError{}, false
	}
	var fields []json.RawMessage
	if json.Unmarshal(data, &fields) == nil && len(fields) > 0 {
		var messageType protocol.MessageTypeID
		if json.Unmarshal(fields[0], &messageType) == nil {
			switch messageType {
			case protocol.CallResultType, protocol.CallErrorType, protocol.CallResultErrorType, protocol.SendType:
				return protocol.CallError{}, false
			}
		}
	}
	return callError(version, "-1"), true
}
