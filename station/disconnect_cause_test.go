package station

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

// OnDisconnect is told why the Station ended the connection itself, not the
// read error that closing it produces.
func TestOnDisconnectReportsWhyTheStationDisconnected(t *testing.T) {
	tests := []struct {
		name       string
		disconnect func(*Station, context.CancelFunc)
		want       error
	}{
		{"stop", func(st *Station, _ context.CancelFunc) { st.Stop() }, ErrStopped},
		{"context canceled", func(_ *Station, cancel context.CancelFunc) { cancel() }, context.Canceled},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP16)}}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				peer, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = peer.Close() }()
				for {
					if _, _, err := peer.ReadMessage(); err != nil {
						return
					}
				}
			}))
			defer server.Close()

			connected := make(chan struct{}, 1)
			causes := make(chan error, 1)
			st, err := New(Config{
				URL: "ws" + strings.TrimPrefix(server.URL, "http"), Identity: "CP-1", Version: protocol.OCPP16,
				OnConnect:    func(*Station) { connected <- struct{}{} },
				OnDisconnect: func(_ *Station, cause error) { causes <- cause },
			})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- st.Run(ctx) }()
			select {
			case <-connected:
			case <-time.After(2 * time.Second):
				t.Fatal("station did not connect")
			}

			test.disconnect(st, cancel)
			select {
			case cause := <-causes:
				if !errors.Is(cause, test.want) {
					t.Fatalf("OnDisconnect cause = %v, want %v", cause, test.want)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("OnDisconnect was not called")
			}
			if err := <-done; !errors.Is(err, test.want) {
				t.Fatalf("Run = %v, want %v", err, test.want)
			}
		})
	}
}
