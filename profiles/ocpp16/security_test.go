package ocpp16

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v16"
)

func noError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// connectStation runs a station against a server using profile's router and
// returns it with the server's session for it.
func connectStation(t *testing.T, router *csms.Router, register func(*station.Station)) (*station.Station, *csms.Session) {
	t.Helper()
	server, err := csms.New(csms.Config{Router: router, Versions: []protocol.Version{protocol.OCPP16}})
	noError(t, err)
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)

	connected := make(chan struct{}, 1)
	st, err := station.New(station.Config{
		URL:       "ws" + strings.TrimPrefix(httpServer.URL, "http"),
		Identity:  "CP-001",
		Version:   protocol.OCPP16,
		OnConnect: func(*station.Station) { connected <- struct{}{} },
	})
	noError(t, err)
	register(st)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = st.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	select {
	case <-connected:
	case <-timeout(t).Done():
		t.Fatal("station did not connect")
	}
	// The server registers the session just after the handshake completes, and
	// a round trip guarantees it has.
	_, err = station.Call[v16.BootNotificationRequest, v16.BootNotificationConfirmation](timeout(t), st, v16.BootNotificationRequest{ChargePointVendor: "v", ChargePointModel: "m"})
	noError(t, err)
	session, ok := server.Session("CP-001")
	if !ok {
		t.Fatal("no session")
	}
	return st, session
}

func accept[Req, Conf protocol.Payload](t *testing.T, st *station.Station, confirmation Conf) {
	t.Helper()
	noError(t, station.Handle(st, func(context.Context, Req) (Conf, error) { return confirmation, nil }))
}

func TestSecurityWhitepaperMessages(t *testing.T) {
	router := csms.NewRouter()
	profile, err := NewProfile(router)
	noError(t, err)
	noError(t, profile.HandleBootNotification(func(context.Context, *csms.Session, v16.BootNotificationRequest) (v16.BootNotificationConfirmation, error) {
		return v16.BootNotificationConfirmation{Status: "Accepted", CurrentTime: "2026-01-01T00:00:00Z", Interval: 60}, nil
	}))
	noError(t, profile.HandleSignCertificate(func(context.Context, *csms.Session, v16.SignCertificateRequest) (v16.SignCertificateConfirmation, error) {
		return v16.SignCertificateConfirmation{Status: "Accepted"}, nil
	}))
	noError(t, profile.HandleSecurityEventNotification(func(context.Context, *csms.Session, v16.SecurityEventNotificationRequest) (v16.SecurityEventNotificationConfirmation, error) {
		return v16.SecurityEventNotificationConfirmation{}, nil
	}))
	noError(t, profile.HandleLogStatusNotification(func(context.Context, *csms.Session, v16.LogStatusNotificationRequest) (v16.LogStatusNotificationConfirmation, error) {
		return v16.LogStatusNotificationConfirmation{}, nil
	}))
	noError(t, profile.HandleSignedFirmwareStatusNotification(func(context.Context, *csms.Session, v16.SignedFirmwareStatusNotificationRequest) (v16.SignedFirmwareStatusNotificationConfirmation, error) {
		return v16.SignedFirmwareStatusNotificationConfirmation{}, nil
	}))

	st, session := connectStation(t, router, func(st *station.Station) {
		accept[v16.ExtendedTriggerMessageRequest](t, st, v16.ExtendedTriggerMessageConfirmation{Status: "Accepted"})
		accept[v16.CertificateSignedRequest](t, st, v16.CertificateSignedConfirmation{Status: "Accepted"})
		accept[v16.InstallCertificateRequest](t, st, v16.InstallCertificateConfirmation{Status: "Accepted"})
		accept[v16.GetInstalledCertificateIdsRequest](t, st, v16.GetInstalledCertificateIdsConfirmation{Status: "NotFound"})
		accept[v16.DeleteCertificateRequest](t, st, v16.DeleteCertificateConfirmation{Status: "Accepted"})
		accept[v16.GetLogRequest](t, st, v16.GetLogConfirmation{Status: "Accepted"})
		accept[v16.SignedUpdateFirmwareRequest](t, st, v16.SignedUpdateFirmwareConfirmation{Status: "Accepted"})
	})
	ctx := timeout(t)

	// Charging Station to CSMS.
	_, err = station.Call[v16.SignCertificateRequest, v16.SignCertificateConfirmation](ctx, st, v16.SignCertificateRequest{Csr: "csr"})
	noError(t, err)
	_, err = station.Call[v16.SecurityEventNotificationRequest, v16.SecurityEventNotificationConfirmation](ctx, st, v16.SecurityEventNotificationRequest{Type: "FirmwareUpdated", Timestamp: "2026-01-01T00:00:00Z"})
	noError(t, err)
	_, err = station.Call[v16.LogStatusNotificationRequest, v16.LogStatusNotificationConfirmation](ctx, st, v16.LogStatusNotificationRequest{Status: "Uploaded"})
	noError(t, err)
	_, err = station.Call[v16.SignedFirmwareStatusNotificationRequest, v16.SignedFirmwareStatusNotificationConfirmation](ctx, st, v16.SignedFirmwareStatusNotificationRequest{Status: "Installed"})
	noError(t, err)

	// CSMS to Charging Station.
	_, err = profile.CallExtendedTriggerMessage(ctx, session, v16.ExtendedTriggerMessageRequest{RequestedMessage: "SignChargePointCertificate"})
	noError(t, err)
	_, err = profile.CallCertificateSigned(ctx, session, v16.CertificateSignedRequest{CertificateChain: "chain"})
	noError(t, err)
	_, err = profile.CallInstallCertificate(ctx, session, v16.InstallCertificateRequest{CertificateType: "CentralSystemRootCertificate", Certificate: "pem"})
	noError(t, err)
	_, err = profile.CallGetInstalledCertificateIds(ctx, session, v16.GetInstalledCertificateIdsRequest{CertificateType: "CentralSystemRootCertificate"})
	noError(t, err)
	_, err = profile.CallDeleteCertificate(ctx, session, v16.DeleteCertificateRequest{CertificateHashData: v16.DeleteCertificateRequestCertificateHashData{
		HashAlgorithm: "SHA256", IssuerNameHash: "a", IssuerKeyHash: "b", SerialNumber: "1",
	}})
	noError(t, err)
	_, err = profile.CallGetLog(ctx, session, v16.GetLogRequest{LogType: "SecurityLog", RequestID: 1, Log: v16.GetLogRequestLog{RemoteLocation: "https://example.com/logs"}})
	noError(t, err)
	_, err = profile.CallSignedUpdateFirmware(ctx, session, v16.SignedUpdateFirmwareRequest{RequestID: 2, Firmware: v16.SignedUpdateFirmwareRequestFirmware{
		Location: "https://example.com/fw", RetrieveDateTime: "2026-01-01T00:00:00Z", SigningCertificate: "pem", Signature: "sig",
	}})
	noError(t, err)
}

// A Pending station may be asked to renew its certificate (white paper
// A00.FR.430), so what it is asked for has to be accepted. Two of the trigger
// values are not the name of the message they ask for.
func TestPendingAcceptsExtendedTriggeredMessages(t *testing.T) {
	tests := []struct {
		requested v16.ExtendedTriggerMessageRequestRequestedMessage
		action    string
		payload   protocol.Payload
	}{
		{"SignChargePointCertificate", "SignCertificate", v16.SignCertificateRequest{Csr: "csr"}},
		{"FirmwareStatusNotification", "SignedFirmwareStatusNotification", v16.SignedFirmwareStatusNotificationRequest{Status: "Idle"}},
		{"LogStatusNotification", "LogStatusNotification", v16.LogStatusNotificationRequest{Status: "Idle"}},
	}
	for _, test := range tests {
		for _, status := range []string{"Accepted", "Rejected"} {
			t.Run(string(test.requested)+"/"+status, func(t *testing.T) {
				profile, conn, session := pendingStation(t)
				noError(t, profile.HandleSignCertificate(func(context.Context, *csms.Session, v16.SignCertificateRequest) (v16.SignCertificateConfirmation, error) {
					return v16.SignCertificateConfirmation{Status: "Accepted"}, nil
				}))
				noError(t, profile.HandleSignedFirmwareStatusNotification(func(context.Context, *csms.Session, v16.SignedFirmwareStatusNotificationRequest) (v16.SignedFirmwareStatusNotificationConfirmation, error) {
					return v16.SignedFirmwareStatusNotificationConfirmation{}, nil
				}))
				noError(t, profile.HandleLogStatusNotification(func(context.Context, *csms.Session, v16.LogStatusNotificationRequest) (v16.LogStatusNotificationConfirmation, error) {
					return v16.LogStatusNotificationConfirmation{}, nil
				}))

				sendCall(t, conn, "early", test.payload)
				if response := readMessage(t, conn); response.Type() != protocol.CallErrorType {
					t.Fatalf("unrequested %s = %#v", test.action, response)
				}
				done := make(chan error, 1)
				go func() {
					_, err := profile.CallExtendedTriggerMessage(timeout(t), session, v16.ExtendedTriggerMessageRequest{RequestedMessage: test.requested})
					done <- err
				}()
				answer(t, conn, `{"status":"`+status+`"}`)
				noError(t, <-done)

				want := protocol.CallResultType
				if status == "Rejected" {
					want = protocol.CallErrorType
				}
				sendCall(t, conn, "requested", test.payload)
				if response := readMessage(t, conn); response.Type() != want {
					t.Fatalf("%s after %s trigger = %#v", test.action, status, response)
				}
			})
		}
	}
}
