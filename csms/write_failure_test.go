package csms

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v16"
)

// A deadline that expires while OnFrame runs must cost only that Call, not the
// connection's ability to send.
func TestSlowOnFrameDoesNotPoisonTheConnection(t *testing.T) {
	var slow atomic.Bool
	slow.Store(true)
	session, calls, answer := startCallPeer(t, Config{OnFrame: func(_ *Session, frame protocol.Frame) {
		if frame.Direction == protocol.FrameOutbound && slow.CompareAndSwap(true, false) {
			time.Sleep(150 * time.Millisecond)
		}
	}})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := reset(ctx, session); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("first Call error = %v, want DeadlineExceeded", err)
	}
	second := make(chan error, 1)
	go func() { second <- reset(context.Background(), session) }()
	answer(receiveCall(t, calls).ID)
	if err := <-second; err != nil {
		t.Fatalf("second Call: %v", err)
	}
}

// Once a write times out nothing more can be sent, so the session must close
// and let the Charging Station reconnect.
func TestWriteTimeoutClosesTheSession(t *testing.T) {
	connected := make(chan *Session, 1)
	server, err := New(Config{
		Versions:     []protocol.Version{protocol.OCPP16},
		WriteTimeout: 30 * time.Second,
		OnConnect:    func(session *Session) { connected <- session },
	})
	if err != nil {
		t.Fatal(err)
	}
	dialStalledStation(t, newTestHTTPServer(t, server).URL, protocol.OCPP16)
	session := <-connected

	large := strings.Repeat("x", 1<<20)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_, err = Call[v16.DataTransferRequest, v16.DataTransferConfirmation](ctx, session, v16.DataTransferRequest{VendorID: "test", Data: &large})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want DeadlineExceeded", err)
	}
	select {
	case <-session.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("session stayed open after a failed write")
	}
	if !errors.Is(session.Err(), ErrSessionClosed) {
		t.Fatalf("session error = %v, want ErrSessionClosed", session.Err())
	}
}
