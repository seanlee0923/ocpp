package station_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v16"
)

func TestStationSlowOnFrameDoesNotPoisonTheConnection(t *testing.T) {
	router := csms.NewRouter()
	if err := csms.Handle(router, func(context.Context, *csms.Session, v16.HeartbeatRequest) (v16.HeartbeatConfirmation, error) {
		return v16.HeartbeatConfirmation{CurrentTime: "2026-01-01T00:00:00Z"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	server, err := csms.New(csms.Config{Router: router})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()

	var slow atomic.Bool
	slow.Store(true)
	st, err := station.New(station.Config{
		URL: wsURL(httpServer.URL), Identity: "CP-001", Version: protocol.OCPP16,
		OnFrame: func(_ *station.Station, frame protocol.Frame) {
			if frame.Direction == protocol.FrameOutbound && slow.CompareAndSwap(true, false) {
				time.Sleep(150 * time.Millisecond)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	runInBackground(t, st)
	waitConnected(t, st)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := station.Call[v16.HeartbeatRequest, v16.HeartbeatConfirmation](ctx, st, v16.HeartbeatRequest{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("first Call error = %v, want DeadlineExceeded", err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := station.Call[v16.HeartbeatRequest, v16.HeartbeatConfirmation](ctx, st, v16.HeartbeatRequest{}); err != nil {
		t.Fatalf("second Call: %v", err)
	}
}
