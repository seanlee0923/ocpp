package station_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v16"
)

// TestStationHandleAcceptsIntegralNumbers mirrors csms's issue #2 fix on
// the station side: a CSMS CALL whose integer field is written as 1.0 passes
// schema validation and must reach the handler instead of being rejected.
func TestStationHandleAcceptsIntegralNumbers(t *testing.T) {
	upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP16)}}
	response := make(chan protocol.Message, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		// Left open on purpose, like TestStationRejectsMalformedInboundCallPayload,
		// so Run does not return while the test is still asserting.
		encoded, err := protocol.Encode(protocol.Call{ID: "1", Action: "UnlockConnector", Payload: json.RawMessage(`{"connectorId":1.0}`)})
		if err != nil {
			t.Error(err)
			return
		}
		if err := conn.WriteMessage(websocket.TextMessage, encoded); err != nil {
			return
		}
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		message, err := protocol.Decode(data)
		if err != nil {
			t.Error(err)
			return
		}
		response <- message
	}))
	defer server.Close()

	st, err := station.New(station.Config{URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP16})
	if err != nil {
		t.Fatal(err)
	}
	if err := station.Handle(st, func(_ context.Context, request v16.UnlockConnectorRequest) (v16.UnlockConnectorConfirmation, error) {
		if request.ConnectorID != 1 {
			t.Errorf("connectorId = %d, want 1", request.ConnectorID)
		}
		return v16.UnlockConnectorConfirmation{Status: v16.UnlockConnectorConfirmationStatusUnlocked}, nil
	}); err != nil {
		t.Fatal(err)
	}
	runInBackground(t, st)

	select {
	case message := <-response:
		if result, ok := message.(protocol.CallResult); !ok || result.ID != "1" {
			t.Fatalf("response = %#v, want a CALLRESULT for id 1", message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server never received the station's response")
	}
}

func TestStationCallAcceptsIntegralNumbersInConfirmation(t *testing.T) {
	upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP16)}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		message, err := protocol.Decode(data)
		if err != nil {
			t.Error(err)
			return
		}
		call, ok := message.(protocol.Call)
		if !ok {
			t.Errorf("message = %#v, want a CALL", message)
			return
		}
		payload := json.RawMessage(`{"currentTime":"2026-01-01T00:00:00Z","interval":300.0,"status":"Accepted"}`)
		encoded, err := protocol.Encode(protocol.CallResult{ID: call.ID, Payload: payload})
		if err != nil {
			t.Error(err)
			return
		}
		_ = conn.WriteMessage(websocket.TextMessage, encoded)
		// Keep the connection open until the station has read the result.
		_, _, _ = conn.ReadMessage()
	}))
	defer server.Close()

	st := dialStation(t, server.URL, "CP-001", nil)
	confirmation, err := station.Call[v16.BootNotificationRequest, v16.BootNotificationConfirmation](
		context.Background(), st, v16.BootNotificationRequest{ChargePointVendor: "Example", ChargePointModel: "AC-22K"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if confirmation.Interval != 300 {
		t.Fatalf("interval = %d, want 300", confirmation.Interval)
	}
}
