package ocpp16

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v16"
)

// pendingStation connects a station whose BootNotification was answered
// Pending and returns the server's session for it.
func pendingStation(t *testing.T) (*Profile, *websocket.Conn, *csms.Session) {
	t.Helper()
	router := csms.NewRouter()
	profile, err := NewProfile(router)
	if err != nil {
		t.Fatal(err)
	}
	registerTestHandlers(t, profile, &testHandlers{bootStatus: v16.BootNotificationConfirmationStatusPending})
	server, err := csms.New(csms.Config{Router: router, Versions: []protocol.Version{protocol.OCPP16}})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	conn := dialStation(t, httpServer.URL)
	t.Cleanup(func() { _ = conn.Close() })
	boot(t, conn)
	session, ok := server.Session("CP-001")
	if !ok {
		t.Fatal("no session")
	}
	return profile, conn, session
}

// answer reads the CALL the CSMS sends and replies with payload.
func answer(t *testing.T, conn *websocket.Conn, payload string) {
	t.Helper()
	call, ok := readMessage(t, conn).(protocol.Call)
	if !ok {
		t.Fatal("expected a CALL")
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[3,"`+call.ID+`",`+payload+`]`)); err != nil {
		t.Fatal(err)
	}
}

func timeout(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// OCPP 1.6 4.2: while Pending the Central System may read and change the
// configuration, but not start or stop transactions remotely.
func TestPendingAllowsConfigurationButNotRemoteTransactions(t *testing.T) {
	profile, conn, session := pendingStation(t)
	done := make(chan error, 1)
	go func() {
		_, err := profile.CallGetConfiguration(timeout(t), session, v16.GetConfigurationRequest{})
		done <- err
	}()
	answer(t, conn, `{}`)
	if err := <-done; err != nil {
		t.Fatalf("GetConfiguration while Pending: %v", err)
	}
	if _, err := profile.CallRemoteStartTransaction(timeout(t), session, v16.RemoteStartTransactionRequest{IDTag: "TAG"}); !errors.Is(err, ErrNotBooted) {
		t.Fatalf("RemoteStartTransaction = %v, want ErrNotBooted", err)
	}
	if _, err := profile.CallRemoteStopTransaction(timeout(t), session, v16.RemoteStopTransactionRequest{TransactionID: 1}); !errors.Is(err, ErrNotBooted) {
		t.Fatalf("RemoteStopTransaction = %v, want ErrNotBooted", err)
	}
}

func trigger(t *testing.T, profile *Profile, conn *websocket.Conn, session *csms.Session, status string) {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := profile.CallTriggerMessage(timeout(t), session, v16.TriggerMessageRequest{
			RequestedMessage: v16.TriggerMessageRequestRequestedMessageHeartbeat,
		})
		done <- err
	}()
	answer(t, conn, `{"status":"`+status+`"}`)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestPendingAcceptsOnlyTriggeredMessages(t *testing.T) {
	profile, conn, session := pendingStation(t)
	if response := heartbeat(t, conn); response.Type() != protocol.CallErrorType {
		t.Fatalf("unrequested Heartbeat = %#v", response)
	}
	trigger(t, profile, conn, session, "Accepted")
	if response := heartbeat(t, conn); response.Type() != protocol.CallResultType {
		t.Fatalf("triggered Heartbeat = %#v", response)
	}
	// Only the requested action is let through.
	sendCall(t, conn, "authorize", v16.AuthorizeRequest{IDTag: "TAG-001"})
	if response := readMessage(t, conn); response.Type() != protocol.CallErrorType {
		t.Fatalf("Authorize = %#v", response)
	}
}

func TestPendingDeclinedTriggerAllowsNothing(t *testing.T) {
	profile, conn, session := pendingStation(t)
	trigger(t, profile, conn, session, "Rejected")
	if response := heartbeat(t, conn); response.Type() != protocol.CallErrorType {
		t.Fatalf("Heartbeat after declined trigger = %#v", response)
	}
}

func TestAllowAllWhilePending(t *testing.T) {
	profile, conn, _ := pendingStation(t)
	profile.AllowAllWhilePending(true)
	if response := heartbeat(t, conn); response.Type() != protocol.CallResultType {
		t.Fatalf("Heartbeat = %#v", response)
	}
	profile.AllowAllWhilePending(false)
	if response := heartbeat(t, conn); response.Type() != protocol.CallErrorType {
		t.Fatalf("Heartbeat = %#v", response)
	}
}

func TestAllowAllWhilePendingDoesNotAdmitRejected(t *testing.T) {
	profile, conn, _ := startProfileServer(t, v16.BootNotificationConfirmationStatusRejected)
	profile.AllowAllWhilePending(true)
	boot(t, conn)
	if response := heartbeat(t, conn); response.Type() != protocol.CallErrorType {
		t.Fatalf("Heartbeat = %#v", response)
	}
}

// A new BootNotification starts over: what was requested before it no longer
// admits anything.
func TestBootNotificationClearsRequestedMessages(t *testing.T) {
	profile, conn, session := pendingStation(t)
	trigger(t, profile, conn, session, "Accepted")
	if response := heartbeat(t, conn); response.Type() != protocol.CallResultType {
		t.Fatalf("triggered Heartbeat = %#v", response)
	}
	boot(t, conn)
	if response := heartbeat(t, conn); response.Type() != protocol.CallErrorType {
		t.Fatalf("Heartbeat after a new BootNotification = %#v", response)
	}
	// And asking again works.
	trigger(t, profile, conn, session, "Accepted")
	if response := heartbeat(t, conn); response.Type() != protocol.CallResultType {
		t.Fatalf("Heartbeat after asking again = %#v", response)
	}
}
