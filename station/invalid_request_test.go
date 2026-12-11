package station

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v16"
	"github.com/seanlee0923/ocpp/v201"
)

// A request that breaks the schema is answered with the code saying how, the
// same codes csms.Handle uses.
func TestStationReportsHowARequestIsInvalid(t *testing.T) {
	tests := []struct {
		name    string
		version protocol.Version
		payload string
		code    protocol.ErrorCode
	}{
		{"wrong type", protocol.OCPP201, `{"requestId":"1"}`, protocol.TypeConstraintViolation},
		{"missing field", protocol.OCPP201, `{}`, protocol.OccurrenceConstraintViolation},
		{"unknown field", protocol.OCPP201, `{"requestId":1,"extra":true}`, protocol.PropertyConstraintViolation},
		{"wrong type 1.6", protocol.OCPP16, `{"connectorId":"1","type":"Operative"}`, protocol.TypeConstraintViolation},
		{"missing field 1.6", protocol.OCPP16, `{}`, protocol.OccurenceConstraintViolation},
		{"bad value 1.6", protocol.OCPP16, `{"connectorId":1,"type":"Sometimes"}`, protocol.PropertyConstraintViolation},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			peers := make(chan *websocket.Conn, 1)
			upgrader := websocket.Upgrader{Subprotocols: []string{string(test.version)}}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if peer, err := upgrader.Upgrade(w, r, nil); err == nil {
					peers <- peer
				}
			}))
			defer server.Close()

			st, err := New(Config{URL: "ws" + strings.TrimPrefix(server.URL, "http"), Identity: "CP-1", Version: test.version})
			if err != nil {
				t.Fatal(err)
			}
			action := "GetDisplayMessages"
			if test.version == protocol.OCPP16 {
				action = "ChangeAvailability"
				err = Handle(st, func(context.Context, v16.ChangeAvailabilityRequest) (v16.ChangeAvailabilityConfirmation, error) {
					t.Error("handler called for an invalid request")
					return v16.ChangeAvailabilityConfirmation{}, nil
				})
			} else {
				err = Handle(st, func(context.Context, v201.GetDisplayMessagesRequest) (v201.GetDisplayMessagesConfirmation, error) {
					t.Error("handler called for an invalid request")
					return v201.GetDisplayMessagesConfirmation{}, nil
				})
			}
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
			defer func() { _ = peer.Close() }()
			if err := peer.WriteMessage(websocket.TextMessage, []byte(`[2,"1","`+action+`",`+test.payload+`]`)); err != nil {
				t.Fatal(err)
			}
			if err := peer.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Fatal(err)
			}
			_, data, err := peer.ReadMessage()
			if err != nil {
				t.Fatal(err)
			}
			message, err := protocol.DecodeVersion(test.version, data)
			if err != nil {
				t.Fatal(err)
			}
			callError, ok := message.(protocol.CallError)
			if !ok || callError.Code != string(test.code) {
				t.Fatalf("response = %s, want CALLERROR %s", data, test.code)
			}
		})
	}
}
