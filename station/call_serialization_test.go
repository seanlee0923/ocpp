package station_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v16"
)

func TestStationCallSerialization(t *testing.T) {
	for _, concurrent := range []bool{false, true} {
		name := "one at a time"
		if concurrent {
			name = "concurrent allowed"
		}
		t.Run(name, func(t *testing.T) {
			ids := make(chan string, 10)
			answers := make(chan string, 10)
			upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP16)}}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()
				go func() {
					for {
						_, data, err := conn.ReadMessage()
						if err != nil {
							return
						}
						if message, err := protocol.Decode(data); err == nil {
							ids <- message.UniqueID()
						}
					}
				}()
				for {
					select {
					case id := <-answers:
						if conn.WriteMessage(websocket.TextMessage, []byte(`[3,"`+id+`",{"currentTime":"2026-01-01T00:00:00Z"}]`)) != nil {
							return
						}
					case <-r.Context().Done():
						return
					case <-time.After(5 * time.Second):
						return
					}
				}
			}))
			defer server.Close()

			st, err := station.New(station.Config{URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP16, AllowConcurrentCalls: concurrent})
			if err != nil {
				t.Fatal(err)
			}
			runInBackground(t, st)
			waitConnected(t, st)

			results := make(chan error, 2)
			for range 2 {
				go func() {
					_, err := station.Call[v16.HeartbeatRequest, v16.HeartbeatConfirmation](context.Background(), st, v16.HeartbeatRequest{})
					results <- err
				}()
			}
			receive := func() string {
				select {
				case id := <-ids:
					return id
				case <-time.After(2 * time.Second):
					t.Fatal("CSMS did not receive a CALL")
					return ""
				}
			}
			first := receive()
			if concurrent {
				second := receive()
				answers <- first
				answers <- second
			} else {
				select {
				case <-ids:
					t.Fatal("second CALL sent while the first was unanswered")
				case <-time.After(200 * time.Millisecond):
				}
				answers <- first
				answers <- receive()
			}
			for range 2 {
				if err := <-results; err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
