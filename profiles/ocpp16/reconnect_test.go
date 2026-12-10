package ocpp16

import (
	"context"
	"errors"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v16"
)

func startProfileServer(t *testing.T, bootStatus v16.BootNotificationConfirmationStatus) (*Profile, *websocket.Conn, func() *websocket.Conn) {
	t.Helper()
	router := csms.NewRouter()
	profile, err := NewProfile(router)
	if err != nil {
		t.Fatal(err)
	}
	registerTestHandlers(t, profile, &testHandlers{bootStatus: bootStatus})
	server, err := csms.New(csms.Config{
		Router: router, Versions: []protocol.Version{protocol.OCPP16},
		OnDuplicateSession: func(context.Context, csms.DuplicateSessionAttempt) (csms.DuplicateSessionDecision, error) {
			return csms.ReplaceExistingSession, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	dial := func() *websocket.Conn {
		conn := dialStation(t, httpServer.URL)
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	return profile, dial(), dial
}

func boot(t *testing.T, conn *websocket.Conn) {
	t.Helper()
	sendCall(t, conn, "boot", v16.BootNotificationRequest{ChargePointVendor: "Example", ChargePointModel: "AC-22K"})
	if response := readMessage(t, conn); response.Type() != protocol.CallResultType {
		t.Fatalf("BootNotification response type = %d", response.Type())
	}
}

func heartbeat(t *testing.T, conn *websocket.Conn) protocol.Message {
	t.Helper()
	sendCall(t, conn, "heartbeat", v16.HeartbeatRequest{})
	return readMessage(t, conn)
}

// OCPP-J: a reconnecting Charging Station does not send BootNotification
// again, so its messages must still be accepted.
func TestReconnectWithoutBootNotificationIsAccepted(t *testing.T) {
	_, first, dial := startProfileServer(t, v16.BootNotificationConfirmationStatusAccepted)
	boot(t, first)
	_ = first.Close()
	second := dial()
	if response := heartbeat(t, second); response.Type() != protocol.CallResultType {
		t.Fatalf("Heartbeat after reconnect = %#v", response)
	}
}

func TestPendingAndRejectedRegistrationsAreBlocked(t *testing.T) {
	for _, status := range []v16.BootNotificationConfirmationStatus{
		v16.BootNotificationConfirmationStatusPending,
		v16.BootNotificationConfirmationStatusRejected,
	} {
		t.Run(string(status), func(t *testing.T) {
			_, conn, _ := startProfileServer(t, status)
			boot(t, conn)
			if response := heartbeat(t, conn); response.Type() != protocol.CallErrorType {
				t.Fatalf("Heartbeat = %#v, want CALLERROR", response)
			}
		})
	}
}

func TestRegistrationRestorerIsAskedOncePerSession(t *testing.T) {
	profile, conn, _ := startProfileServer(t, v16.BootNotificationConfirmationStatusAccepted)
	var calls atomic.Int32
	profile.SetRegistrationRestorer(func(context.Context, *csms.Session) (RegistrationState, error) {
		calls.Add(1)
		return RegistrationAccepted, nil
	})
	for range 3 {
		if response := heartbeat(t, conn); response.Type() != protocol.CallResultType {
			t.Fatalf("Heartbeat = %#v", response)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("restorer calls = %d, want 1", calls.Load())
	}
}

func TestRegistrationRestorerErrorRefusesAndRetries(t *testing.T) {
	profile, conn, _ := startProfileServer(t, v16.BootNotificationConfirmationStatusAccepted)
	var calls atomic.Int32
	profile.SetRegistrationRestorer(func(context.Context, *csms.Session) (RegistrationState, error) {
		if calls.Add(1) == 1 {
			return RegistrationUnknown, errors.New("database is down")
		}
		return RegistrationUnknown, nil
	})
	response := heartbeat(t, conn)
	if callError, ok := response.(protocol.CallError); !ok || callError.Code != string(csms.InternalError) {
		t.Fatalf("Heartbeat = %#v, want InternalError", response)
	}
	if response := heartbeat(t, conn); response.Type() != protocol.CallResultType {
		t.Fatalf("Heartbeat after recovery = %#v", response)
	}
}

func TestRegistrationRestorerIsCalledOnceForSimultaneousMessages(t *testing.T) {
	profile, conn, _ := startProfileServer(t, v16.BootNotificationConfirmationStatusAccepted)
	var calls atomic.Int32
	profile.SetRegistrationRestorer(func(context.Context, *csms.Session) (RegistrationState, error) {
		calls.Add(1)
		time.Sleep(50 * time.Millisecond)
		return RegistrationAccepted, nil
	})
	for range 5 {
		sendCall(t, conn, "heartbeat", v16.HeartbeatRequest{})
	}
	for range 5 {
		if response := readMessage(t, conn); response.Type() != protocol.CallResultType {
			t.Fatalf("Heartbeat = %#v", response)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("restorer calls = %d, want 1", calls.Load())
	}
}
