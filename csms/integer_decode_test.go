package csms

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v16"
	"github.com/seanlee0923/ocpp/v201"
	"github.com/seanlee0923/ocpp/v21"
)

// evChargingNeedsWithIntegralNumbers is the NotifyEVChargingNeeds payload
// from issue #2: draft-06 integers written with a zero fraction or an
// exponent, which ValidateJSON accepts.
const evChargingNeedsWithIntegralNumbers = `{"evseId":1.0,"maxScheduleTuples":2e1,"chargingNeeds":{"requestedEnergyTransfer":"AC_three_phase","acChargingParameters":{"energyAmount":20000.0,"evMinCurrent":6,"evMaxCurrent":32,"evMaxVoltage":400}}}`

func checkEVChargingNeeds(t *testing.T, request v201.NotifyEVChargingNeedsRequest) {
	t.Helper()
	ac := request.ChargingNeeds.AcChargingParameters
	if request.EVSEID != 1 || request.MaxScheduleTuples == nil || *request.MaxScheduleTuples != 20 || ac == nil || ac.EnergyAmount != 20000 {
		t.Errorf("decoded request = %+v, ac = %+v", request, ac)
	}
}

// TestServerAcceptsIntegralNumbersForIntegerFields reproduces issue #2 end
// to end: the CSMS used to answer FormatViolation for a payload that passed
// schema validation.
func TestServerAcceptsIntegralNumbersForIntegerFields(t *testing.T) {
	router := NewRouter()
	called := make(chan struct{}, 1)
	if err := Handle(router, func(_ context.Context, _ *Session, request v201.NotifyEVChargingNeedsRequest) (v201.NotifyEVChargingNeedsConfirmation, error) {
		checkEVChargingNeeds(t, request)
		called <- struct{}{}
		return v201.NotifyEVChargingNeedsConfirmation{Status: v201.NotifyEVChargingNeedsConfirmationNotifyEVChargingNeedsStatusEnumAccepted}, nil
	}); err != nil {
		t.Fatal(err)
	}
	server, err := New(Config{Router: router, Versions: []protocol.Version{protocol.OCPP201}})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	conn := dialTestStation(t, httpServer.URL, protocol.OCPP201)
	defer conn.Close()

	frame, err := protocol.Encode(protocol.Call{ID: "needs-1", Action: "NotifyEVChargingNeeds", Payload: json.RawMessage(evChargingNeedsWithIntegralNumbers)})
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteMessage(websocket.TextMessage, frame); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	message, err := protocol.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if result, ok := message.(protocol.CallResult); !ok || result.ID != "needs-1" {
		t.Fatalf("response = %s, want a CALLRESULT for needs-1", data)
	}
	select {
	case <-called:
	default:
		t.Fatal("typed handler was not called")
	}
}

func TestTypedAfterHandlerAcceptsIntegralNumbers(t *testing.T) {
	router := NewRouter()
	if err := HandleAfter(router, func(_ context.Context, _ *Session, request v201.NotifyEVChargingNeedsRequest, _ v201.NotifyEVChargingNeedsConfirmation) error {
		checkEVChargingNeeds(t, request)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	handler := router.lookupAfter(protocol.OCPP201, "NotifyEVChargingNeeds")[0]
	confirmation := v201.NotifyEVChargingNeedsConfirmation{Status: v201.NotifyEVChargingNeedsConfirmationNotifyEVChargingNeedsStatusEnumAccepted}
	if err := handler(context.Background(), nil, json.RawMessage(evChargingNeedsWithIntegralNumbers), confirmation); err != nil {
		t.Fatal(err)
	}
}

func TestTypedSendHandlerAcceptsIntegralNumbers(t *testing.T) {
	router := NewRouter()
	called := false
	if err := HandleSend(router, func(_ context.Context, _ *Session, request v21.NotifyPeriodicEventStreamRequest) error {
		called = true
		if request.ID != 3 || request.Pending != 0 || len(request.Data) != 1 || request.Data[0].T != 1.5 {
			t.Errorf("decoded request = %+v", request)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	handler, ok := router.lookup(protocol.OCPP21, "NotifyPeriodicEventStream", sendKind)
	if !ok {
		t.Fatal("SEND handler was not registered")
	}
	raw := json.RawMessage(`{"id":3.0,"pending":0e0,"basetime":"2026-01-01T00:00:00Z","data":[{"t":1.5,"v":"x"}]}`)
	if _, err := handler(context.Background(), nil, raw); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("SEND handler was not called")
	}
}

func TestCallAcceptsIntegralNumbersInConfirmation(t *testing.T) {
	connected := make(chan *Session, 1)
	server, err := New(Config{
		Versions:  []protocol.Version{protocol.OCPP16},
		OnConnect: func(session *Session) { connected <- session },
	})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	conn := dialTestStation(t, httpServer.URL, protocol.OCPP16)
	defer conn.Close()
	session := <-connected

	stationErr := make(chan error, 1)
	go func() {
		_, data, err := conn.ReadMessage()
		if err != nil {
			stationErr <- err
			return
		}
		message, err := protocol.Decode(data)
		if err != nil {
			stationErr <- err
			return
		}
		call, ok := message.(protocol.Call)
		if !ok {
			stationErr <- errors.New("unexpected outbound message")
			return
		}
		encoded, err := protocol.Encode(protocol.CallResult{ID: call.ID, Payload: json.RawMessage(`{"listVersion":7.0}`)})
		if err != nil {
			stationErr <- err
			return
		}
		stationErr <- conn.WriteMessage(websocket.TextMessage, encoded)
	}()

	confirmation, err := Call[v16.GetLocalListVersionRequest, v16.GetLocalListVersionConfirmation](
		context.Background(), session, v16.GetLocalListVersionRequest{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if confirmation.ListVersion != 7 {
		t.Fatalf("listVersion = %d, want 7", confirmation.ListVersion)
	}
	if err := <-stationErr; err != nil {
		t.Fatal(err)
	}
}
