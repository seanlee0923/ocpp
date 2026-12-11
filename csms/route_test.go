package csms

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/seanlee0923/ocpp/protocol"
)

// A middleware is told what it wraps, including whether it is a CALL or a SEND.
func TestMiddlewareReceivesTheRoute(t *testing.T) {
	router := NewRouter()
	var routes []Route
	router.Use(func(route Route, next Handler) Handler {
		routes = append(routes, route)
		return next
	})
	handler := func(context.Context, *Session, json.RawMessage) (any, error) { return nil, nil }
	if err := router.Handle(protocol.OCPP21, "Heartbeat", handler); err != nil {
		t.Fatal(err)
	}
	if err := router.HandleSend(protocol.OCPP21, "NotifyPeriodicEventStream", handler); err != nil {
		t.Fatal(err)
	}
	router.lookup(protocol.OCPP21, "Heartbeat", callKind)
	router.lookup(protocol.OCPP21, "NotifyPeriodicEventStream", sendKind)

	want := []Route{
		{Version: protocol.OCPP21, Action: "Heartbeat", MessageType: protocol.CallType},
		{Version: protocol.OCPP21, Action: "NotifyPeriodicEventStream", MessageType: protocol.SendType},
	}
	if len(routes) != 2 || routes[0] != want[0] || routes[1] != want[1] {
		t.Fatalf("routes = %+v, want %+v", routes, want)
	}
}
