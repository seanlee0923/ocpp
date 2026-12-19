package csms

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v201"
	"github.com/seanlee0923/ocpp/v21"
)

// OCPP 2.1 Part 2 FR.06 (2.1): an invalid response is answered with a
// CALLRESULTERROR, which also ends the Call waiting for it. Earlier versions
// have no CALLRESULTERROR.
func TestInvalidCallResultIsAnsweredWithCallResultError(t *testing.T) {
	for _, test := range []struct {
		name    string
		version protocol.Version
		reply   string // sent in answer to the CALL, with %s for its ID
		want    string // start of the CALLRESULTERROR; "" if none must be sent
	}{
		{"2.1 schema violation", protocol.OCPP21, `[3,"%s",{"status":"Bogus"}]`, `[5,"%s","PropertyConstraintViolation"`},
		{"2.1 missing field", protocol.OCPP21, `[3,"%s",{}]`, `[5,"%s","OccurrenceConstraintViolation"`},
		{"2.1 payload is not an object", protocol.OCPP21, `[3,"%s",[]]`, `[5,"%s","FormatViolation"`},
		{"2.0.1 schema violation", protocol.OCPP201, `[3,"%s",{"status":"Bogus"}]`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			connected := make(chan *Session, 1)
			server, err := New(Config{OnConnect: func(session *Session) { connected <- session }})
			if err != nil {
				t.Fatal(err)
			}
			httpServer := httptest.NewServer(server)
			defer httpServer.Close()
			conn, _, err := (&websocket.Dialer{Subprotocols: []string{string(test.version)}}).Dial("ws"+strings.TrimPrefix(httpServer.URL, "http")+"/CP-001", nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = conn.Close() }()
			session := <-connected

			result := make(chan error, 1)
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if test.version == protocol.OCPP21 {
					_, err := Call[v21.ResetRequest, v21.ResetConfirmation](ctx, session, v21.ResetRequest{Type: v21.ResetRequestResetEnumImmediate})
					result <- err
					return
				}
				_, err := Call[v201.ResetRequest, v201.ResetConfirmation](ctx, session, v201.ResetRequest{Type: v201.ResetRequestResetEnumImmediate})
				result <- err
			}()
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, data, err := conn.ReadMessage()
			if err != nil {
				t.Fatal(err)
			}
			message, err := protocol.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			id := message.UniqueID()
			if err := conn.WriteMessage(websocket.TextMessage, []byte(strings.ReplaceAll(test.reply, "%s", id))); err != nil {
				t.Fatal(err)
			}

			select {
			case err := <-result:
				if err == nil {
					t.Fatal("Call succeeded with an invalid confirmation")
				}
			case <-time.After(3 * time.Second):
				t.Fatal("the Call is still waiting")
			}
			_ = conn.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
			_, data, err = conn.ReadMessage()
			if test.want == "" {
				if err == nil {
					t.Fatalf("unexpected message %s", data)
				}
				return
			}
			if want := strings.ReplaceAll(test.want, "%s", id); err != nil || !strings.HasPrefix(string(data), want) {
				t.Fatalf("got %s, %v, want it to start with %s", data, err, want)
			}
			// The connection stays open.
			if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"after","Unregistered",{}]`)); err != nil {
				t.Fatal(err)
			}
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			if _, data, err := conn.ReadMessage(); err != nil || !strings.Contains(string(data), `"after","NotImplemented"`) {
				t.Fatalf("after the CALLRESULTERROR: %s, %v", data, err)
			}
		})
	}
}

// A response nobody is waiting for is not answered, and an invalid one is
// handled like any other invalid message: it ends the connection, or is
// dropped with IgnoreInvalidMessages.
func TestInvalidUnsolicitedCallResultIsNotAnswered(t *testing.T) {
	disconnected := make(chan error, 1)
	conn := interopDial(t, Config{OnDisconnect: func(_ *Session, err error) { disconnected <- err }}, protocol.OCPP21)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[3,"nobody-asked",[]]`)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-disconnected:
	case <-time.After(2 * time.Second):
		t.Fatal("an invalid response nobody waits for did not end the connection")
	}

	kept := interopDial(t, Config{IgnoreInvalidMessages: true}, protocol.OCPP21)
	if err := kept.WriteMessage(websocket.TextMessage, []byte(`[3,"nobody-asked",[]]`)); err != nil {
		t.Fatal(err)
	}
	if err := kept.WriteMessage(websocket.TextMessage, []byte(`[2,"after","Unregistered",{}]`)); err != nil {
		t.Fatal(err)
	}
	_ = kept.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := kept.ReadMessage()
	if err != nil || !strings.Contains(string(data), `"after","NotImplemented"`) {
		t.Fatalf("got %s, %v, want the answer to the next CALL first", data, err)
	}
}
