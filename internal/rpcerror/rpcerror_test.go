package rpcerror

import (
	"testing"

	"github.com/seanlee0923/ocpp/protocol"
)

func TestForInvalidMessage(t *testing.T) {
	for _, test := range []struct {
		name  string
		data  string
		reply bool   // on OCPP 2.x
		id    string // on OCPP 2.x
		id16  string // on OCPP 1.6, "" if nothing is sent
	}{
		{"truncated JSON", `[2,"1","Heartbeat",`, true, "-1", ""},
		{"not an array", `{}`, true, "-1", ""},
		{"bad CALL keeps its ID", `[2,"abc","Heartbeat"]`, true, "abc", "abc"},
		{"overlong ID", `[2,"0123456789012345678901234567890123456789","A",{}]`, true, "-1", ""},
		{"bad CALLRESULT", `[3,"1",[]]`, false, "", ""},
		{"bad CALLERROR", `[4,"1"]`, false, "", ""},
		{"bad CALLRESULTERROR", `[5,"1"]`, false, "", ""},
		{"bad SEND", `[6,"1"]`, false, "", ""},
	} {
		message, reply := ForInvalidMessage(protocol.OCPP21, []byte(test.data))
		if reply != test.reply || reply && message.ID != test.id {
			t.Errorf("%s: reply = %v, ID = %q", test.name, reply, message.ID)
		}
		if reply {
			if message.Code != protocol.RpcFrameworkError {
				t.Errorf("%s: code = %s", test.name, message.Code)
			}
			if _, err := protocol.Encode(message); err != nil {
				t.Errorf("%s: %v", test.name, err)
			}
		}
		message, reply = ForInvalidMessage(protocol.OCPP16, []byte(test.data))
		if reply != (test.id16 != "") || reply && (message.ID != test.id16 || message.Code != protocol.FormationViolation) {
			t.Errorf("%s: OCPP 1.6 reply = %v, %+v", test.name, reply, message)
		}
	}
}

// Only a CALL whose ID can be read is answered by default, and never a frame
// with invalid UTF-8, which has to end the connection.
func TestForReadableCall(t *testing.T) {
	for _, test := range []struct {
		name string
		data string
		id   string // "" if no answer
	}{
		{"missing payload", `[2,"m1","Heartbeat"]`, "m1"},
		{"action is not a string", `[2,"m2",42,{}]`, "m2"},
		{"payload is not an object", `[2,"m3","Heartbeat",[]]`, "m3"},
		{"duplicate key in the payload", `[2,"m4","Heartbeat",{"a":1,"a":2}]`, "m4"},
		{"truncated JSON", `[2,"m5","Heartbeat",`, ""},
		{"not JSON", `hello`, ""},
		{"not an array", `{"messageTypeId":2,"messageId":"m6"}`, ""},
		{"empty array", `[]`, ""},
		{"message type only", `[2]`, ""},
		{"ID is not a string", `[2,42,"Heartbeat",{}]`, ""},
		{"empty ID", `[2,"","Heartbeat",{}]`, ""},
		{"overlong ID", `[2,"0123456789012345678901234567890123456789","A",{}]`, ""},
		{"CALLRESULT", `[3,"m7",[]]`, ""},
		{"SEND", `[6,"m8"]`, ""},
		{"invalid UTF-8", "[2,\"m9\",\"Heartbeat\",{\"a\":\"\xff\"}]", ""},
	} {
		for version, code := range map[protocol.Version]protocol.ErrorCode{
			protocol.OCPP16: protocol.FormationViolation, protocol.OCPP201: protocol.RpcFrameworkError, protocol.OCPP21: protocol.RpcFrameworkError,
		} {
			message, reply := ForReadableCall(version, []byte(test.data))
			if reply != (test.id != "") || reply && (message.ID != test.id || message.Code != code) {
				t.Errorf("%s on %s: reply = %v, %+v", test.name, version, reply, message)
			}
		}
	}
}
