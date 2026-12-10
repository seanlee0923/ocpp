package csms

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

// A message still waiting for a handler slot when the connection drops must
// not be handled afterwards.
func TestQueuedHandlerDoesNotRunAfterDisconnect(t *testing.T) {
	for _, slots := range []int{1, 2} {
		var late atomic.Int32
		for range 30 {
			router := NewRouter()
			started := make(chan struct{}, slots)
			if err := router.Handle(protocol.OCPP16, "Block", func(ctx context.Context, _ *Session, _ json.RawMessage) (any, error) {
				started <- struct{}{}
				<-ctx.Done()
				return map[string]any{}, nil
			}); err != nil {
				t.Fatal(err)
			}
			if err := router.Handle(protocol.OCPP16, "Queued", func(context.Context, *Session, json.RawMessage) (any, error) {
				late.Add(1)
				return map[string]any{}, nil
			}); err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			conn := interopDial(t, Config{
				Router: router, MaxConcurrentHandlers: slots,
				OnDisconnect: func(*Session, error) { close(done) },
			}, protocol.OCPP16)
			for range slots {
				if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"b","Block",{}]`)); err != nil {
					t.Fatal(err)
				}
				<-started
			}
			if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"q","Queued",{}]`)); err != nil {
				t.Fatal(err)
			}
			time.Sleep(5 * time.Millisecond)
			_ = conn.Close()
			<-done
		}
		if got := late.Load(); got != 0 {
			t.Errorf("MaxConcurrentHandlers=%d: queued handler ran after disconnect %d times in 30", slots, got)
		}
	}
}
