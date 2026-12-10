package ocpp201

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v201"
)

func TestPendingRules(t *testing.T) {
	router := csms.NewRouter()
	profile, err := NewProfile(router)
	if err != nil {
		t.Fatal(err)
	}
	if err := profile.HandleBootNotification(func(context.Context, *csms.Session, v201.BootNotificationRequest) (v201.BootNotificationConfirmation, error) {
		return v201.BootNotificationConfirmation{CurrentTime: "2026-01-01T00:00:00Z", Interval: 300, Status: v201.BootNotificationConfirmationRegistrationStatusEnumPending}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := profile.HandleNotifyReport(func(context.Context, *csms.Session, v201.NotifyReportRequest) (v201.NotifyReportConfirmation, error) {
		return v201.NotifyReportConfirmation{}, nil
	}); err != nil {
		t.Fatal(err)
	}
	connected := make(chan *csms.Session, 1)
	server, err := csms.New(csms.Config{Router: router, OnConnect: func(session *csms.Session) { connected <- session }})
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	dialer := websocket.Dialer{Subprotocols: []string{string(protocol.OCPP201)}}
	conn, _, err := dialer.Dial("ws"+strings.TrimPrefix(httpServer.URL, "http")+"/CP-001", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	session := <-connected

	read := func() protocol.Message {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			t.Fatal(err)
		}
		message, err := protocol.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		return message
	}
	send := func(frame string) protocol.Message {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
			t.Fatal(err)
		}
		return read()
	}
	if response := send(`[2,"boot","BootNotification",{"reason":"PowerUp","chargingStation":{"model":"m","vendorName":"v"}}]`); response.Type() != protocol.CallResultType {
		t.Fatalf("boot = %#v", response)
	}

	const report = `[2,"report","NotifyReport",{"requestId":1,"generatedAt":"2026-01-01T00:00:00Z","seqNo":0}]`
	rejected, ok := send(report).(protocol.CallError)
	if !ok || rejected.Code != string(csms.SecurityError) {
		t.Fatalf("unrequested NotifyReport = %#v, want SecurityError", rejected)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := profile.CallRequestStartTransaction(ctx, session, v201.RequestStartTransactionRequest{}); !errors.Is(err, ErrNotBooted) {
		t.Fatalf("RequestStartTransaction = %v, want ErrNotBooted", err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := profile.CallGetBaseReport(ctx, session, v201.GetBaseReportRequest{RequestID: 1, ReportBase: v201.GetBaseReportRequestReportBaseEnumFullInventory})
		done <- err
	}()
	call := read().(protocol.Call)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[3,"`+call.ID+`",{"status":"Accepted"}]`)); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	for range 2 { // a report can span several messages
		if response := send(report); response.Type() != protocol.CallResultType {
			t.Fatalf("requested NotifyReport = %#v", response)
		}
	}
}

func TestTriggeredActionNames(t *testing.T) {
	for requested, want := range map[string]string{
		"Heartbeat": "Heartbeat", "SignChargingStationCertificate": "SignCertificate",
		"SignCombinedCertificate": "SignCertificate", "CustomTrigger": "",
	} {
		if got := triggeredAction(requested); got != want {
			t.Errorf("triggeredAction(%q) = %q, want %q", requested, got, want)
		}
	}
}
