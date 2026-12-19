package csms

import (
	"errors"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

// RFC 6455 §7.4.1: 1003 for a binary message, 1007 for invalid UTF-8, 1002
// for other messages that break OCPP-J.
func TestCloseCodeOfAMessageThatEndsTheConnection(t *testing.T) {
	for _, test := range []struct {
		name        string
		messageType int
		data        string
		want        int
	}{
		{"binary message", websocket.BinaryMessage, `[2,"1","Heartbeat",{}]`, websocket.CloseUnsupportedData},
		{"invalid UTF-8 in a CALL", websocket.TextMessage, "[2,\"1\",\"Heartbeat\",{\"a\":\"\xff\"}]", websocket.CloseInvalidFramePayloadData},
		{"invalid UTF-8 outside a CALL", websocket.TextMessage, "\xff", websocket.CloseInvalidFramePayloadData},
		{"truncated JSON", websocket.TextMessage, `[2,"1","Heartbeat",`, websocket.CloseProtocolError},
		{"not an array", websocket.TextMessage, `{}`, websocket.CloseProtocolError},
	} {
		t.Run(test.name, func(t *testing.T) {
			conn := interopDial(t, Config{}, protocol.OCPP201)
			if err := conn.WriteMessage(test.messageType, []byte(test.data)); err != nil {
				t.Fatal(err)
			}
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, _, err := conn.ReadMessage()
			var closed *websocket.CloseError
			if !errors.As(err, &closed) || closed.Code != test.want {
				t.Fatalf("closed with %v, want code %d", err, test.want)
			}
		})
	}
}
