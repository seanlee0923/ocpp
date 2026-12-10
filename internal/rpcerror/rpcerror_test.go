package rpcerror

import (
	"testing"

	"github.com/seanlee0923/ocpp/protocol"
)

func TestForInvalidMessage(t *testing.T) {
	for _, test := range []struct {
		name  string
		data  string
		reply bool
		id    string
	}{
		{"truncated JSON", `[2,"1","Heartbeat",`, true, "-1"},
		{"not an array", `{}`, true, "-1"},
		{"bad CALL keeps its ID", `[2,"abc","Heartbeat"]`, true, "abc"},
		{"overlong ID", `[2,"0123456789012345678901234567890123456789","A",{}]`, true, "-1"},
		{"bad CALLRESULT", `[3,"1",[]]`, false, ""},
		{"bad CALLERROR", `[4,"1"]`, false, ""},
		{"bad CALLRESULTERROR", `[5,"1"]`, false, ""},
		{"bad SEND", `[6,"1"]`, false, ""},
	} {
		message, reply := ForInvalidMessage(protocol.OCPP21, []byte(test.data))
		if reply != test.reply || reply && message.ID != test.id {
			t.Errorf("%s: reply = %v, ID = %q", test.name, reply, message.ID)
		}
		if reply {
			if _, err := protocol.Encode(message); err != nil {
				t.Errorf("%s: %v", test.name, err)
			}
		}
		if _, reply := ForInvalidMessage(protocol.OCPP16, []byte(test.data)); reply {
			t.Errorf("%s: replied on OCPP 1.6", test.name)
		}
	}
}
