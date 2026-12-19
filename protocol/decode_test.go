package protocol_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v16"
	"github.com/seanlee0923/ocpp/v201"
)

func TestDecodePayloadValidatesAndDecodes(t *testing.T) {
	request, err := protocol.DecodePayload[v16.BootNotificationRequest]([]byte(`{"chargePointVendor":"Example","chargePointModel":"AC-22K"}`))
	if err != nil {
		t.Fatal(err)
	}
	if request.ChargePointVendor != "Example" || request.ChargePointModel != "AC-22K" {
		t.Fatalf("request = %+v", request)
	}
}

func TestDecodePayloadAcceptsIntegersWithZeroFraction(t *testing.T) {
	raw := []byte(`{"evseId":1.0,"chargingNeeds":{"requestedEnergyTransfer":"DC","dcChargingParameters":{"evMaxCurrent":2e2,"evMaxVoltage":800.00}}}`)
	request, err := protocol.DecodePayload[v201.NotifyEVChargingNeedsRequest](raw)
	if err != nil {
		t.Fatal(err)
	}
	dc := request.ChargingNeeds.DcChargingParameters
	if request.EVSEID != 1 || dc == nil || dc.EVMaxCurrent != 200 || dc.EVMaxVoltage != 800 {
		t.Fatalf("request = %+v, dc = %+v", request, dc)
	}
}

func TestDecodePayloadRejectsSchemaViolations(t *testing.T) {
	for _, raw := range []string{
		`{"chargePointVendor":"Example"}`, // required chargePointModel missing
		`{"chargePointVendor":"Example","chargePointModel":"AC-22K","unknown":1}`,
		`{"chargePointVendor":"Example","chargePointModel":1}`,
		`{`,
	} {
		if _, err := protocol.DecodePayload[v16.BootNotificationRequest]([]byte(raw)); err == nil {
			t.Errorf("%s: decoded without error", raw)
		}
	}
}

func TestDecodePayloadRejectsNonIntegralNumbers(t *testing.T) {
	_, err := protocol.DecodePayload[v16.UnlockConnectorRequest]([]byte(`{"connectorId":1.5}`))
	if err == nil {
		t.Fatal("connectorId 1.5 decoded without error")
	}
}

func TestDecodePayloadRejectsNonConcreteTypeParameters(t *testing.T) {
	raw := []byte(`{"chargePointVendor":"Example","chargePointModel":"AC-22K"}`)
	if _, err := protocol.DecodePayload[*v16.BootNotificationRequest](raw); err == nil || !strings.Contains(err.Error(), "non-pointer") {
		t.Fatalf("pointer type parameter error = %v", err)
	}
	if _, err := protocol.DecodePayload[protocol.Payload](raw); err == nil || !strings.Contains(err.Error(), "non-pointer") {
		t.Fatalf("interface type parameter error = %v", err)
	}
}

// ExampleDecodePayload reads a typed request inside router middleware, which
// receives the raw payload before csms.Handle has validated or decoded it.
func ExampleDecodePayload() {
	auditEVChargingNeeds := func(route csms.Route, next csms.Handler) csms.Handler {
		return func(ctx context.Context, session *csms.Session, payload json.RawMessage) (any, error) {
			if route.Version == protocol.OCPP201 && route.Action == "NotifyEVChargingNeeds" {
				request, err := protocol.DecodePayload[v201.NotifyEVChargingNeedsRequest](payload)
				if err == nil {
					fmt.Println("evseId", request.EVSEID)
				}
			}
			return next(ctx, session, payload)
		}
	}

	router := csms.NewRouter()
	router.Use(auditEVChargingNeeds)

	// The middleware runs like this for an inbound CALL:
	route := csms.Route{Version: protocol.OCPP201, Action: "NotifyEVChargingNeeds", MessageType: protocol.CallType}
	handler := auditEVChargingNeeds(route, func(context.Context, *csms.Session, json.RawMessage) (any, error) {
		return nil, nil
	})
	_, _ = handler(context.Background(), nil, json.RawMessage(`{"evseId":1.0,"chargingNeeds":{"requestedEnergyTransfer":"DC"}}`))
	// Output: evseId 1
}

func TestDecodePayloadReportsDecodeFailures(t *testing.T) {
	// 1e30 has a zero fractional part, so schema validation accepts it, but
	// it does not fit in a Go int.
	_, err := protocol.DecodePayload[v16.GetLocalListVersionConfirmation]([]byte(`{"listVersion":1e30}`))
	if err == nil || !strings.Contains(err.Error(), "decode GetLocalListVersionResponse.json") {
		t.Fatalf("error = %v, want a decode error naming the schema", err)
	}
}

// With no payload OCPP-J allows null as well as {}; null is read as {}.
func TestDecodeReadsANullPayloadAsEmpty(t *testing.T) {
	for _, frame := range []string{
		`[2,"1","Heartbeat",null]`,
		`[2,"1","Heartbeat", null ]`,
		`[3,"1",null]`,
		`[6,"1","NotifyPeriodicEventStream",null]`,
	} {
		message, err := protocol.DecodeVersion(protocol.OCPP21, []byte(frame))
		if err != nil {
			t.Errorf("%s: %v", frame, err)
			continue
		}
		var payload json.RawMessage
		switch value := message.(type) {
		case protocol.Call:
			payload = value.Payload
		case protocol.CallResult:
			payload = value.Payload
		case protocol.Send:
			payload = value.Payload
		}
		if string(payload) != `{}` {
			t.Errorf("%s: payload = %s, want {}", frame, payload)
		}
	}
	// Anything that is not an object or null is still refused, and so is a
	// null where the specification allows no null.
	for _, frame := range []string{
		`[2,"1","Heartbeat",[]]`, `[2,"1","Heartbeat","x"]`, `[2,"1","Heartbeat",0]`, `[3,"1",[]]`,
		`[4,"1","GenericError","d",null]`,
	} {
		if _, err := protocol.DecodeVersion(protocol.OCPP21, []byte(frame)); err == nil {
			t.Errorf("%s was accepted", frame)
		}
	}
}
