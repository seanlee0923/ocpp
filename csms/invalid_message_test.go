package csms

import (
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

var invalidFrames = []string{
	`[2,"1","Heartbeat",`,
	"[2,\"1\",\"Heartbeat\",{\"a\":\"\xff\"}]",
	`[2,"1","Heartbeat",{"a":1,"a":2}]`,
	`[3,"unknown",[]]`,
}

func TestIgnoreInvalidMessagesKeepsTheSession(t *testing.T) {
	for _, version := range []protocol.Version{protocol.OCPP16, protocol.OCPP201} {
		t.Run(string(version), func(t *testing.T) {
			conn := interopDial(t, Config{IgnoreInvalidMessages: true}, version)
			for _, frame := range append(invalidFrames, `[2,"after","Unregistered",{}]`) {
				if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
					t.Fatal(err)
				}
			}
			code, want := "RpcFrameworkError", 3
			if version == protocol.OCPP16 {
				// 1.6 can only answer a CALL whose ID can be read.
				code, want = "FormationViolation", 2
			}
			var replies int
			for {
				_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
				_, data, err := conn.ReadMessage()
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(data), `"after"`) {
					break
				}
				if !strings.Contains(string(data), code) {
					t.Fatalf("unexpected response %s", data)
				}
				replies++
			}
			// The broken CALLRESULT is never answered.
			if replies != want {
				t.Fatalf("%s replies = %d, want %d", code, replies, want)
			}
		})
	}
}

// By default a CALL that is not valid but whose ID can be read is answered
// with a CALLERROR, and the session carries on.
func TestInvalidCallWithReadableIDIsAnswered(t *testing.T) {
	for _, version := range []protocol.Version{protocol.OCPP16, protocol.OCPP201, protocol.OCPP21} {
		code := "RpcFrameworkError"
		if version == protocol.OCPP16 {
			code = "FormationViolation"
		}
		t.Run(string(version), func(t *testing.T) {
			disconnected := make(chan error, 1)
			conn := interopDial(t, Config{OnDisconnect: func(_ *Session, err error) { disconnected <- err }}, version)
			for id, frame := range map[string]string{
				"m1": `[2,"m1","Heartbeat"]`,
				"m2": `[2,"m2",42,{}]`,
				"m3": `[2,"m3","Heartbeat",[]]`,
				"m4": `[2,"m4","Heartbeat",{"a":1,"a":2}]`,
			} {
				if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
					t.Fatal(err)
				}
				_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
				_, data, err := conn.ReadMessage()
				if err != nil {
					t.Fatalf("%s: %v", frame, err)
				}
				if want := `[4,"` + id + `","` + code + `"`; !strings.HasPrefix(string(data), want) {
					t.Fatalf("%s: response %s, want it to start with %s", frame, data, want)
				}
			}
			// Still a working session.
			if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"after","Unregistered",{}]`)); err != nil {
				t.Fatal(err)
			}
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			if _, data, err := conn.ReadMessage(); err != nil || !strings.Contains(string(data), `"after","NotImplemented"`) {
				t.Fatalf("after the invalid CALLs: %s, %v", data, err)
			}
			select {
			case err := <-disconnected:
				t.Fatalf("disconnected: %v", err)
			default:
			}
		})
	}
}

// Anything else that is not valid OCPP-J ends the session by default. Invalid
// UTF-8 does so even when the ID could be read, as RFC 6455 requires.
func TestInvalidMessageStillDisconnectsByDefault(t *testing.T) {
	for _, frame := range []string{
		`[2,"1","Heartbeat",`,
		"[2,\"1\",\"Heartbeat\",{\"a\":\"\xff\"}]",
		`[3,"unknown",[]]`,
		`{"messageTypeId":2,"messageId":"m1"}`,
		`[]`,
		`[2,"","Heartbeat",{}]`,
		`[2,42,"Heartbeat",{}]`,
	} {
		disconnected := make(chan error, 1)
		conn := interopDial(t, Config{OnDisconnect: func(_ *Session, err error) { disconnected <- err }}, protocol.OCPP201)
		if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
			t.Fatal(err)
		}
		select {
		case <-disconnected:
		case <-time.After(2 * time.Second):
			t.Fatalf("%q did not disconnect", frame)
		}
	}
}
