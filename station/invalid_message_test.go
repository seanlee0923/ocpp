package station_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
)

func TestStationIgnoreInvalidMessages(t *testing.T) {
	upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP201)}}
	responses := make(chan string, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		// Deliberately no conn.Close(): see TestStationRejectsBinaryFrames.
		for _, frame := range []string{`[2,"1",`, `[2,"after","Unregistered",{}]`} {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				return
			}
		}
		for range 2 {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			responses <- string(data)
		}
	}))
	defer server.Close()

	st, err := station.New(station.Config{URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP201, IgnoreInvalidMessages: true})
	if err != nil {
		t.Fatal(err)
	}
	runInBackground(t, st)
	for _, want := range []string{`"-1","RpcFrameworkError"`, `"after","NotImplemented"`} {
		select {
		case got := <-responses:
			if !strings.Contains(got, want) {
				t.Fatalf("response = %s, want %s", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("no response containing %s", want)
		}
	}
}
