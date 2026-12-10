package csms

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

func TestSingleHandlerPreservesArrivalOrder(t *testing.T) {
	const count = 200
	var mu sync.Mutex
	var handled []int
	router := NewRouter()
	if err := router.Handle(protocol.OCPP16, "Number", func(_ context.Context, _ *Session, raw json.RawMessage) (any, error) {
		var payload struct{ N int }
		if err := json.Unmarshal(raw, &payload); err != nil {
			return nil, err
		}
		mu.Lock()
		handled = append(handled, payload.N)
		mu.Unlock()
		return map[string]any{}, nil
	}); err != nil {
		t.Fatal(err)
	}
	conn := interopDial(t, Config{Router: router, MaxConcurrentHandlers: 1, MaxQueuedHandlers: count}, protocol.OCPP16)
	for i := range count {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf(`[2,"%d","Number",{"N":%d}]`, i, i))); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	for range count {
		if _, _, err := conn.ReadMessage(); err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(handled) != count || !slices.IsSorted(handled) {
		t.Fatalf("handled %d messages out of order: %v", len(handled), handled)
	}
}
