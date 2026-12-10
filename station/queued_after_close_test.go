package station_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v16"
)

func TestStationQueuedHandlerDoesNotRunAfterDisconnect(t *testing.T) {
	var late atomic.Int32
	for range 30 {
		started := make(chan struct{}, 1)
		upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP16)}}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer func() { _ = conn.Close() }()
			_ = conn.WriteMessage(websocket.TextMessage, []byte(`[2,"b","Reset",{"type":"Soft"}]`))
			<-started
			_ = conn.WriteMessage(websocket.TextMessage, []byte(`[2,"q","UnlockConnector",{"connectorId":1}]`))
			time.Sleep(5 * time.Millisecond)
		}))
		done := make(chan struct{})
		st, err := station.New(station.Config{
			URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP16, MaxConcurrentHandlers: 1,
			OnDisconnect: func(*station.Station, error) { close(done) },
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := station.Handle(st, func(ctx context.Context, _ v16.ResetRequest) (v16.ResetConfirmation, error) {
			started <- struct{}{}
			<-ctx.Done()
			return v16.ResetConfirmation{Status: v16.ResetConfirmationStatusAccepted}, nil
		}); err != nil {
			t.Fatal(err)
		}
		if err := station.Handle(st, func(context.Context, v16.UnlockConnectorRequest) (v16.UnlockConnectorConfirmation, error) {
			late.Add(1)
			return v16.UnlockConnectorConfirmation{Status: v16.UnlockConnectorConfirmationStatusUnlocked}, nil
		}); err != nil {
			t.Fatal(err)
		}
		result := make(chan error, 1)
		go func() { result <- st.Run(context.Background()) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("station did not disconnect")
		}
		<-result
		server.Close()
	}
	if got := late.Load(); got != 0 {
		t.Errorf("queued handler ran after disconnect %d times in 30", got)
	}
}
