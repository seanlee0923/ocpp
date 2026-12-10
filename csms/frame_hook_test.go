package csms

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

type observedFrame struct {
	identity  string
	direction protocol.FrameDirection
	data      string
}

func nextFrame(t *testing.T, frames <-chan observedFrame) observedFrame {
	t.Helper()
	select {
	case frame := <-frames:
		return frame
	case <-time.After(2 * time.Second):
		t.Fatal("OnFrame was not called")
		return observedFrame{}
	}
}

func TestOnFrameObservesBothDirectionsVerbatim(t *testing.T) {
	frames := make(chan observedFrame, 10)
	router := NewRouter()
	if err := router.Handle(protocol.OCPP16, "Echo", func(context.Context, *Session, json.RawMessage) (any, error) {
		return map[string]any{}, nil
	}); err != nil {
		t.Fatal(err)
	}
	conn := interopDial(t, Config{
		Router: router,
		OnFrame: func(session *Session, frame protocol.Frame) {
			frames <- observedFrame{session.Identity(), frame.Direction, string(frame.Data)}
		},
	}, protocol.OCPP16)

	request := `[2, "1", "Echo", {"keep":  "spacing"}]`
	if err := conn.WriteMessage(websocket.TextMessage, []byte(request)); err != nil {
		t.Fatal(err)
	}
	if got := nextFrame(t, frames); got != (observedFrame{"CP-001", protocol.FrameInbound, request}) {
		t.Fatalf("inbound frame = %+v", got)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, response, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	if got := nextFrame(t, frames); got != (observedFrame{"CP-001", protocol.FrameOutbound, string(response)}) {
		t.Fatalf("outbound frame = %+v, wire = %s", got, response)
	}
}

func TestOnFrameObservesFramesThatCannotBeParsed(t *testing.T) {
	frames := make(chan observedFrame, 10)
	conn := interopDial(t, Config{
		OnFrame: func(session *Session, frame protocol.Frame) {
			frames <- observedFrame{session.Identity(), frame.Direction, string(frame.Data)}
		},
	}, protocol.OCPP16)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"not":`)); err != nil {
		t.Fatal(err)
	}
	if got := nextFrame(t, frames); got.data != `{"not":` {
		t.Fatalf("frame = %+v", got)
	}
}

func TestPanickingOnFrameDoesNotBreakTheSession(t *testing.T) {
	conn := interopDial(t, Config{
		OnFrame: func(*Session, protocol.Frame) { panic("boom") },
	}, protocol.OCPP16)
	for _, id := range []string{"1", "2"} {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"`+id+`","Unregistered",{}]`)); err != nil {
			t.Fatal(err)
		}
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		if _, data, err := conn.ReadMessage(); err != nil || !strings.Contains(string(data), "NotImplemented") {
			t.Fatalf("response = %s, %v", data, err)
		}
	}
}
