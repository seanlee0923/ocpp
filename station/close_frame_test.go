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

func TestStationSendsCloseFrame(t *testing.T) {
	tests := []struct {
		name       string
		disconnect func(st *Station, cancel context.CancelFunc, peer *websocket.Conn) error
		code       int
	}{
		{
			name: "stop",
			disconnect: func(st *Station, _ context.CancelFunc, _ *websocket.Conn) error {
				st.Stop()
				return nil
			},
			code: websocket.CloseNormalClosure,
		},
		{
			name: "reconnect",
			disconnect: func(st *Station, _ context.CancelFunc, _ *websocket.Conn) error {
				st.Reconnect()
				return nil
			},
			code: websocket.CloseNormalClosure,
		},
		{
			name: "context canceled",
			disconnect: func(_ *Station, cancel context.CancelFunc, _ *websocket.Conn) error {
				cancel()
				return nil
			},
			code: websocket.CloseNormalClosure,
		},
		{
			name: "invalid message",
			disconnect: func(_ *Station, _ context.CancelFunc, peer *websocket.Conn) error {
				return peer.WriteMessage(websocket.TextMessage, []byte("not OCPP-J"))
			},
			code: websocket.CloseProtocolError,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			peers := make(chan *websocket.Conn, 4)
			upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP16)}}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				peer, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				peers <- peer
			}))
			defer server.Close()

			connected := make(chan struct{}, 4)
			st, err := New(Config{
				URL:       "ws" + strings.TrimPrefix(server.URL, "http"),
				Identity:  "CP-1",
				Version:   protocol.OCPP16,
				OnConnect: func(*Station) { connected <- struct{}{} },
			})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() { done <- st.Run(ctx) }()
			defer func() {
				cancel()
				<-done
			}()

			var peer *websocket.Conn
			select {
			case peer = <-peers:
			case <-time.After(2 * time.Second):
				t.Fatal("station did not connect")
			}
			defer peer.Close()
			select {
			case <-connected:
			case <-time.After(2 * time.Second):
				t.Fatal("OnConnect was not called")
			}

			if err := test.disconnect(st, cancel, peer); err != nil {
				t.Fatal(err)
			}
			if err := peer.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}
			_, _, err = peer.ReadMessage()
			var closeErr *websocket.CloseError
			if !errors.As(err, &closeErr) || closeErr.Code != test.code {
				t.Fatalf("read error = %v, want close code %d", err, test.code)
			}
		})
	}
}
