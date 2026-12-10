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
			var rpcErrors int
			for {
				_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
				_, data, err := conn.ReadMessage()
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(data), `"after"`) {
					break
				}
				if !strings.Contains(string(data), "RpcFrameworkError") {
					t.Fatalf("unexpected response %s", data)
				}
				rpcErrors++
			}
			// The broken CALLRESULT is never answered.
			want := 0
			if version != protocol.OCPP16 {
				want = 3
			}
			if rpcErrors != want {
				t.Fatalf("RpcFrameworkError replies = %d, want %d", rpcErrors, want)
			}
		})
	}
}

func TestInvalidMessageStillDisconnectsByDefault(t *testing.T) {
	for _, frame := range invalidFrames {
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
