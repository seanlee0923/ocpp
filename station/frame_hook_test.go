package station_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v16"
)

func TestStationOnFrameSeesRequestBeforeResponse(t *testing.T) {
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

	var mu sync.Mutex
	var seen []string
	st, err := station.New(station.Config{
		URL: wsURL(httpServer.URL), Identity: "CP-001", Version: protocol.OCPP16,
		OnFrame: func(_ *station.Station, frame protocol.Frame) {
			mu.Lock()
			defer mu.Unlock()
			seen = append(seen, frame.Direction.String()+" "+string(frame.Data))
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := runInBackground(t, st)
	waitConnected(t, st)
	if _, err := station.Call[v16.HeartbeatRequest, v16.HeartbeatConfirmation](ctx, st, v16.HeartbeatRequest{}); err != nil {
		t.Fatal(err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || !strings.HasPrefix(seen[0], "OUT [2,") || !strings.HasPrefix(seen[1], "IN [3,") {
		t.Fatalf("frames = %q", seen)
	}
}
