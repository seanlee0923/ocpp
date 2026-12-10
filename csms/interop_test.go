package csms

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

func interopDial(t *testing.T, config Config, version protocol.Version) *websocket.Conn {
	t.Helper()
	server, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	dialer := websocket.Dialer{Subprotocols: []string{string(version)}}
	conn, _, err := dialer.Dial("ws"+strings.TrimPrefix(httpServer.URL, "http")+"/CP-001", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// A Charging Station that never answers pings but keeps sending frames is
// alive: neither OCPP messages nor its own pings may let PongTimeout expire.
func TestAnyInboundFrameKeepsSessionAlive(t *testing.T) {
	for name, send := range map[string]func(*websocket.Conn, int) error{
		"message": func(conn *websocket.Conn, i int) error {
			return conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf(`[2,"%d","Unregistered",{}]`, i)))
		},
		"ping": func(conn *websocket.Conn, _ int) error {
			return conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(time.Second))
		},
	} {
		t.Run(name, func(t *testing.T) {
			disconnected := make(chan error, 1)
			conn := interopDial(t, Config{
				PingInterval: 100 * time.Millisecond, PongTimeout: 400 * time.Millisecond,
				OnDisconnect: func(_ *Session, err error) { disconnected <- err },
			}, protocol.OCPP16)
			conn.SetPingHandler(func(string) error { return nil }) // never pong
			pong := make(chan struct{}, 100)
			conn.SetPongHandler(func(string) error { pong <- struct{}{}; return nil })
			go func() {
				for {
					if _, _, err := conn.ReadMessage(); err != nil {
						return
					}
				}
			}()
			for i := range 24 { // 1.2s, three times PongTimeout
				if err := send(conn, i); err != nil {
					t.Fatalf("send: %v", err)
				}
				select {
				case err := <-disconnected:
					t.Fatalf("disconnected while sending: %v", err)
				case <-time.After(50 * time.Millisecond):
				}
			}
			if name == "ping" && len(pong) == 0 {
				t.Fatal("server did not answer the station's ping")
			}
		})
	}
}

func TestUnknownMessageTypeIsIgnoredUnder16(t *testing.T) {
	conn := interopDial(t, Config{}, protocol.OCPP16)
	for _, frame := range []string{
		`[9,"future-1",{}]`,
		`[6,"send-1","NotifyPeriodicEventStream",{}]`,
		`[5,"result-1","GenericError","",{}]`,
		`[2,"call-1","Unregistered",{}]`,
	} {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"call-1","NotImplemented"`) {
		t.Fatalf("first response = %s, want the CALLERROR for call-1", data)
	}
}

func TestCallResultErrorIsReported(t *testing.T) {
	received := make(chan protocol.CallResultError, 1)
	conn := interopDial(t, Config{
		OnCallResultError: func(_ *Session, message protocol.CallResultError) { received <- message },
	}, protocol.OCPP21)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[5,"id-1","FormatViolation","bad",{}]`)); err != nil {
		t.Fatal(err)
	}
	select {
	case message := <-received:
		if message.ID != "id-1" || message.Code != "FormatViolation" {
			t.Fatalf("message = %+v", message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("OnCallResultError was not called")
	}
	// It is never answered, and the connection stays usable.
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"call-1","Unregistered",{}]`)); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"call-1"`) {
		t.Fatalf("first response = %s, want the answer to call-1", data)
	}
}

func TestPanickingCallResultErrorCallbackKeepsSession(t *testing.T) {
	router := NewRouter()
	if err := router.Handle(protocol.OCPP21, "Ping", func(context.Context, *Session, json.RawMessage) (any, error) {
		return map[string]any{}, nil
	}); err != nil {
		t.Fatal(err)
	}
	conn := interopDial(t, Config{
		Router:            router,
		OnCallResultError: func(*Session, protocol.CallResultError) { panic("boom") },
	}, protocol.OCPP21)
	for _, frame := range []string{`[5,"id-1","GenericError","",{}]`, `[2,"call-1","Ping",{}]`} {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, data, err := conn.ReadMessage(); err != nil || !strings.HasPrefix(string(data), `[3,"call-1"`) {
		t.Fatalf("response = %s, %v", data, err)
	}
}
