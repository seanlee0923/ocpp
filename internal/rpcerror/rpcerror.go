// Package rpcerror builds the CALLERROR that answers a frame which is not a
// valid OCPP-J message, shared by csms and station.
package rpcerror

import (
	"encoding/json"
	"unicode/utf8"

	"github.com/seanlee0923/ocpp/protocol"
)

// ForInvalidMessage returns the CALLERROR to answer data with, and false if
// nothing should be sent: OCPP 1.6 has no error code for it, and a frame that
// is recognizably a response or a SEND must not be answered. When the message
// ID cannot be read the CALLERROR carries "-1", as OCPP-J requires.
func ForInvalidMessage(version protocol.Version, data []byte) (protocol.CallError, bool) {
	if version == protocol.OCPP16 {
		return protocol.CallError{}, false
	}
	id := "-1"
	var fields []json.RawMessage
	if json.Unmarshal(data, &fields) == nil && len(fields) > 0 {
		var messageType protocol.MessageTypeID
		if json.Unmarshal(fields[0], &messageType) == nil {
			switch messageType {
			case protocol.CallResultType, protocol.CallErrorType, protocol.CallResultErrorType, protocol.SendType:
				return protocol.CallError{}, false
			}
		}
		var candidate string
		if len(fields) > 1 && json.Unmarshal(fields[1], &candidate) == nil {
			if length := utf8.RuneCountInString(candidate); length > 0 && length <= protocol.MaxUniqueIDLength {
				id = candidate
			}
		}
	}
	return protocol.CallError{
		ID: id, Code: string(protocol.RpcFrameworkError),
		Description: "message is not a valid OCPP-J message", Details: json.RawMessage(`{}`),
	}, true
}
