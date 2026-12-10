package station_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v16"
)

func TestStationSingleHandlerPreservesArrivalOrder(t *testing.T) {
	const count = 200
	upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP16)}}
	start := make(chan struct{})
	done := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		<-start
		for i := range count {
			frame := fmt.Sprintf(`[2,"%d","UnlockConnector",{"connectorId":%d}]`, i, i)
			if conn.WriteMessage(websocket.TextMessage, []byte(frame)) != nil {
				return
			}
		}
		for range count {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
		close(done)
	}))
	defer server.Close()

	st, err := station.New(station.Config{
		URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP16,
		MaxConcurrentHandlers: 1, MaxQueuedHandlers: count,
	})
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var handled []int
	if err := station.Handle(st, func(_ context.Context, request v16.UnlockConnectorRequest) (v16.UnlockConnectorConfirmation, error) {
		mu.Lock()
		handled = append(handled, request.ConnectorID)
		mu.Unlock()
		return v16.UnlockConnectorConfirmation{Status: v16.UnlockConnectorConfirmationStatusUnlocked}, nil
	}); err != nil {
		t.Fatal(err)
	}
	runInBackground(t, st)
	waitConnected(t, st)
	close(start)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("station did not answer every CALL")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(handled) != count || !slices.IsSorted(handled) {
		t.Fatalf("handled %d messages out of order: %v", len(handled), handled)
	}
}
