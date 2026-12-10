package csms

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v16"
)

// startCallPeer connects a raw Charging Station and returns the server's
// session, the CALLs the station receives, and a function that answers one.
func startCallPeer(t *testing.T, config Config) (*Session, <-chan protocol.Call, func(string)) {
	t.Helper()
	connected := make(chan *Session, 1)
	config.OnConnect = func(session *Session) { connected <- session }
	server, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	conn := dialTestStation(t, httpServer.URL, protocol.OCPP16)
	t.Cleanup(func() { _ = conn.Close() })
	calls := make(chan protocol.Call, 10)
	go func() {
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if message, err := protocol.Decode(data); err == nil {
				if call, ok := message.(protocol.Call); ok {
					calls <- call
				}
			}
		}
	}()
	answer := func(id string) {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(`[3,"`+id+`",{"status":"Accepted"}]`)); err != nil {
			t.Error(err)
		}
	}
	return <-connected, calls, answer
}

func reset(ctx context.Context, session *Session) error {
	_, err := Call[v16.ResetRequest, v16.ResetConfirmation](ctx, session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft})
	return err
}

func receiveCall(t *testing.T, calls <-chan protocol.Call) protocol.Call {
	t.Helper()
	select {
	case call := <-calls:
		return call
	case <-time.After(2 * time.Second):
		t.Fatal("station did not receive a CALL")
		return protocol.Call{}
	}
}

func expectNoCall(t *testing.T, calls <-chan protocol.Call) {
	t.Helper()
	select {
	case call := <-calls:
		t.Fatalf("CALL %s sent while an earlier one was unanswered", call.ID)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestCallsAreSentOneAtATime(t *testing.T) {
	session, calls, answer := startCallPeer(t, Config{})
	results := make(chan error, 3)
	for range 3 {
		go func() { results <- reset(context.Background(), session) }()
	}
	for range 3 {
		call := receiveCall(t, calls)
		expectNoCall(t, calls)
		answer(call.ID)
	}
	for range 3 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
}

func TestAllowConcurrentCalls(t *testing.T) {
	session, calls, answer := startCallPeer(t, Config{AllowConcurrentCalls: true})
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- reset(context.Background(), session) }()
	}
	first, second := receiveCall(t, calls), receiveCall(t, calls)
	answer(first.ID)
	answer(second.ID)
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
}

func TestWaitingCallHonorsItsDeadlineAndIsNeverSent(t *testing.T) {
	session, calls, answer := startCallPeer(t, Config{})
	first := make(chan error, 1)
	go func() { first <- reset(context.Background(), session) }()
	call := receiveCall(t, calls)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := reset(ctx, session); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waiting Call error = %v, want DeadlineExceeded", err)
	}
	answer(call.ID)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	expectNoCall(t, calls)
}

func TestTimedOutCallLetsTheNextOneThrough(t *testing.T) {
	session, calls, answer := startCallPeer(t, Config{})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := reset(ctx, session); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v", err)
	}
	receiveCall(t, calls)
	second := make(chan error, 1)
	go func() { second <- reset(context.Background(), session) }()
	answer(receiveCall(t, calls).ID)
	if err := <-second; err != nil {
		t.Fatal(err)
	}
}

func TestWaitingCallFailsWhenSessionCloses(t *testing.T) {
	session, calls, _ := startCallPeer(t, Config{})
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- reset(context.Background(), session) }()
	}
	receiveCall(t, calls)
	_ = session.Close()
	for range 2 {
		select {
		case err := <-results:
			if !errors.Is(err, ErrSessionClosed) {
				t.Fatalf("error = %v, want ErrSessionClosed", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Call did not return after the session closed")
		}
	}
}

func TestMaxPendingCallsCountsWaitingCalls(t *testing.T) {
	session, calls, _ := startCallPeer(t, Config{MaxPendingCalls: 2})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- reset(ctx, session) }()
	}
	receiveCall(t, calls) // one in flight, the other waiting
	deadline := time.Now().Add(time.Second)
	for pendingCallCount(session) != 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if err := reset(ctx, session); !errors.Is(err, ErrTooManyPendingCalls) {
		t.Fatalf("error = %v, want ErrTooManyPendingCalls", err)
	}
	cancel()
	for range 2 {
		if err := <-results; !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
	}
}
