package csms

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	v16 "github.com/seanlee0923/ocpp/v16"
)

// A station that answers and closes the connection at once, as one does to
// reconnect, still delivers its answer to the Call.
func TestCallReturnsTheResponseOfAStationThatClosesAtOnce(t *testing.T) {
	connected := make(chan *Session, 1)
	server, err := New(Config{Versions: []protocol.Version{protocol.OCPP16}, OnConnect: func(session *Session) { connected <- session }})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()

	failures := 0
	for i := range 300 {
		conn, _, err := (&websocket.Dialer{Subprotocols: []string{"ocpp1.6"}}).Dial(
			"ws"+strings.TrimPrefix(httpServer.URL, "http")+fmt.Sprintf("/CP-%d", i), nil)
		if err != nil {
			t.Fatal(err)
		}
		session := <-connected
		result := make(chan error, 1)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, err := Call[v16.ResetRequest, v16.ResetConfirmation](ctx, session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft})
			result <- err
		}()
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		message, err := protocol.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`[3,"`+message.UniqueID()+`",{"status":"Accepted"}]`))
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "reconnecting"), time.Now().Add(time.Second))
		_ = conn.Close()
		if err := <-result; err != nil {
			failures++
			if failures == 1 {
				t.Logf("Call returned %v although the station had answered", err)
			}
		}
	}
	if failures > 0 {
		t.Fatalf("%d of 300 Calls lost their response", failures)
	}
}
