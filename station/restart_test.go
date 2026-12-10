package station_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v16"
)

type connection struct {
	session  *csms.Session
	password string
}

// startRecordingCSMS starts a CSMS that reports every connection with the
// Basic Auth password it presented.
func startRecordingCSMS(t *testing.T, useTLS bool) (*httptest.Server, <-chan connection) {
	t.Helper()
	connections := make(chan connection, 100)
	passwords := make(chan string, 100)
	server, err := csms.New(csms.Config{
		OnConnect: func(session *csms.Session) { connections <- connection{session, <-passwords} },
		OnDuplicateSession: func(context.Context, csms.DuplicateSessionAttempt) (csms.DuplicateSessionDecision, error) {
			return csms.ReplaceExistingSession, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, password, _ := r.BasicAuth()
		passwords <- password
		server.ServeHTTP(w, r)
	})
	var httpServer *httptest.Server
	if useTLS {
		httpServer = httptest.NewTLSServer(handler)
	} else {
		httpServer = httptest.NewServer(handler)
	}
	t.Cleanup(httpServer.Close)
	return httpServer, connections
}

func nextConnection(t *testing.T, connections <-chan connection) connection {
	t.Helper()
	select {
	case c := <-connections:
		return c
	case <-time.After(3 * time.Second):
		t.Fatal("station did not connect")
		return connection{}
	}
}

func newTestStation(t *testing.T, config station.Config) *station.Station {
	t.Helper()
	if config.Identity == "" {
		config.Identity = "CP-001"
	}
	config.Version = protocol.OCPP16
	st, err := station.New(config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Stop)
	return st
}

func run(st *station.Station) <-chan error {
	result := make(chan error, 1)
	go func() { result <- st.Run(context.Background()) }()
	return result
}

func waitResult(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return")
		return nil
	}
}

func reset(t *testing.T, session *csms.Session) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := csms.Call[v16.ResetRequest, v16.ResetConfirmation](ctx, session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft}); err != nil {
		t.Fatal(err)
	}
}

func TestStationRunsAgainAfterStopAndKeepsHandlers(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(server.URL)})
	if err := station.Handle(st, func(context.Context, v16.ResetRequest) (v16.ResetConfirmation, error) {
		return v16.ResetConfirmation{Status: v16.ResetConfirmationStatusAccepted}, nil
	}); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		result := run(st)
		reset(t, nextConnection(t, connections).session)
		st.Stop()
		st.Stop() // a second Stop must not poison the next Run
		if err := waitResult(t, result); !errors.Is(err, station.ErrStopped) {
			t.Fatalf("Run = %v, want ErrStopped", err)
		}
		st.Stop() // nor one while nothing is running
		st.Reset()
	}
}

// Run may be called right after Stop, before the previous Run has returned.
func TestStationRunImmediatelyAfterStop(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(server.URL)})
	result := run(st)
	for range 20 {
		nextConnection(t, connections)
		st.Stop()
		st.Reset()
		next := run(st)
		if err := waitResult(t, result); !errors.Is(err, station.ErrStopped) {
			t.Fatalf("previous Run = %v, want ErrStopped", err)
		}
		result = next
	}
	nextConnection(t, connections)
}

// Stop holds until Reset, however it is ordered with Run.
func TestStationStaysStoppedUntilReset(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(server.URL)})
	st.Stop()
	for range 2 {
		if err := waitResult(t, run(st)); !errors.Is(err, station.ErrStopped) {
			t.Fatalf("Run = %v, want ErrStopped", err)
		}
	}
	st.Reset()
	run(st)
	nextConnection(t, connections)
}

func TestStationStopRightAfterGoRunIsNeverLost(t *testing.T) {
	server, _ := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(server.URL)})
	for range 100 {
		st.Reset()
		result := run(st)
		st.Stop() // possibly before Run has started
		if err := waitResult(t, result); !errors.Is(err, station.ErrStopped) {
			t.Fatalf("Run = %v, want ErrStopped", err)
		}
	}
}

func TestStationResetWhileRunningDoesNothing(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(server.URL)})
	result := run(st)
	nextConnection(t, connections)
	st.Reset()
	st.Stop()
	if err := waitResult(t, result); !errors.Is(err, station.ErrStopped) {
		t.Fatalf("Run = %v, want ErrStopped", err)
	}
}

// Without a ReconnectPolicy Run is on its way out during OnDisconnect, so a
// new Run started there must wait for it rather than be refused.
func TestStationRunFromOnDisconnect(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	var st *station.Station
	var once sync.Once
	second := make(chan error, 1)
	st = newTestStation(t, station.Config{URL: wsURL(server.URL), OnDisconnect: func(*station.Station, error) {
		once.Do(func() {
			go func() { second <- st.Run(context.Background()) }()
			time.Sleep(50 * time.Millisecond)
		})
	}})
	run(st)
	_ = nextConnection(t, connections).session.Close()
	nextConnection(t, connections)
	select {
	case err := <-second:
		t.Fatalf("second Run = %v", err)
	default:
	}
}

func TestStationRunRightAfterCancel(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(server.URL), OnDisconnect: func(*station.Station, error) {
		time.Sleep(50 * time.Millisecond)
	}})
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() { first <- st.Run(ctx) }()
	nextConnection(t, connections)
	waitConnected(t, st)
	cancel()
	run(st)
	nextConnection(t, connections)
	if err := waitResult(t, first); !errors.Is(err, context.Canceled) {
		t.Fatalf("first Run = %v", err)
	}
}

// Stop during the wait Reconnect makes for a running handler is what ends the
// connection, and OnDisconnect must not promise a new one.
func TestStationStopAfterReconnectIsNotReportedAsReconnect(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	causes := make(chan error, 4)
	requested := make(chan struct{})
	st := newTestStation(t, station.Config{URL: wsURL(server.URL), OnDisconnect: func(_ *station.Station, err error) { causes <- err }})
	if err := station.Handle(st, func(ctx context.Context, _ v16.ResetRequest) (v16.ResetConfirmation, error) {
		st.Reconnect()
		close(requested)
		<-ctx.Done()
		return v16.ResetConfirmation{Status: v16.ResetConfirmationStatusAccepted}, nil
	}); err != nil {
		t.Fatal(err)
	}
	result := run(st)
	session := nextConnection(t, connections).session
	go func() {
		_, _ = csms.Call[v16.ResetRequest, v16.ResetConfirmation](context.Background(), session, v16.ResetRequest{Type: v16.ResetRequestTypeSoft})
	}()
	<-requested
	st.Stop()
	if err := waitResult(t, result); !errors.Is(err, station.ErrStopped) {
		t.Fatalf("Run = %v", err)
	}
	if cause := <-causes; errors.Is(cause, station.ErrReconnectRequested) {
		t.Fatalf("OnDisconnect cause = %v", cause)
	}
}

func TestStationRejectsConcurrentRun(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(server.URL)})
	run(st)
	nextConnection(t, connections)
	if err := waitResult(t, run(st)); !errors.Is(err, station.ErrAlreadyRunning) {
		t.Fatalf("second Run = %v, want ErrAlreadyRunning", err)
	}
}

// A password change arrives as a CALL: the handler must be able to reconnect
// without losing its own response.
func TestStationReconnectFromHandlerWithNewPassword(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	causes := make(chan error, 10)
	st := newTestStation(t, station.Config{
		URL:          wsURL(server.URL),
		BasicAuth:    &station.BasicCredentials{Username: "CP-001", Password: "old"},
		OnDisconnect: func(_ *station.Station, cause error) { causes <- cause },
	})
	if err := station.Handle(st, func(_ context.Context, request v16.ChangeConfigurationRequest) (v16.ChangeConfigurationConfirmation, error) {
		st.SetBasicAuth(&station.BasicCredentials{Username: "CP-001", Password: request.Value})
		st.Reconnect()
		time.Sleep(50 * time.Millisecond) // still not answered after Reconnect returns
		return v16.ChangeConfigurationConfirmation{Status: v16.ChangeConfigurationConfirmationStatusAccepted}, nil
	}); err != nil {
		t.Fatal(err)
	}
	run(st) // no ReconnectPolicy: Reconnect must work without one
	first := nextConnection(t, connections)
	if first.password != "old" {
		t.Fatalf("password = %q", first.password)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := csms.Call[v16.ChangeConfigurationRequest, v16.ChangeConfigurationConfirmation](
		ctx, first.session, v16.ChangeConfigurationRequest{Key: "AuthorizationKey", Value: "new"},
	); err != nil {
		t.Fatalf("response was lost: %v", err)
	}
	if second := nextConnection(t, connections); second.password != "new" {
		t.Fatalf("password after reconnect = %q", second.password)
	}
	if cause := <-causes; !errors.Is(cause, station.ErrReconnectRequested) {
		t.Fatalf("disconnect cause = %v", cause)
	}
}

func TestStationSetURLMovesToAnotherServer(t *testing.T) {
	oldServer, oldConnections := startRecordingCSMS(t, false)
	newServer, newConnections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(oldServer.URL)})
	run(st)
	nextConnection(t, oldConnections)
	if err := st.SetURL(wsURL(newServer.URL)); err != nil {
		t.Fatal(err)
	}
	st.Reconnect()
	nextConnection(t, newConnections)
}

func TestStationSetTLSConfigUpgradesToWSS(t *testing.T) {
	plain, plainConnections := startRecordingCSMS(t, false)
	secure, secureConnections := startRecordingCSMS(t, true)
	st := newTestStation(t, station.Config{URL: wsURL(plain.URL)})
	run(st)
	nextConnection(t, plainConnections)
	if err := st.SetURL("wss" + strings.TrimPrefix(secure.URL, "https")); err != nil {
		t.Fatal(err)
	}
	st.SetTLSConfig(secure.Client().Transport.(*http.Transport).TLSClientConfig.Clone())
	st.Reconnect()
	nextConnection(t, secureConnections)
}

func TestStationReconnectSkipsTheRetryDelay(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{
		URL:             "ws://127.0.0.1:1", // nothing listens here
		ReconnectPolicy: &station.ReconnectPolicy{InitialDelay: time.Hour},
	})
	run(st)
	time.Sleep(100 * time.Millisecond) // the first dial has failed; now waiting
	if err := st.SetURL(wsURL(server.URL)); err != nil {
		t.Fatal(err)
	}
	st.Reconnect()
	nextConnection(t, connections)
}

func TestStationReconnectWhileNotRunningDoesNothing(t *testing.T) {
	server, connections := startRecordingCSMS(t, false)
	st := newTestStation(t, station.Config{URL: wsURL(server.URL)})
	st.Reconnect()
	result := run(st)
	nextConnection(t, connections)
	select {
	case err := <-result:
		t.Fatalf("Run ended: %v", err)
	case <-connections:
		t.Fatal("reconnected because of an earlier Reconnect")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestStationSetterValidation(t *testing.T) {
	st := newTestStation(t, station.Config{URL: "ws://localhost"})
	for _, url := range []string{"", "localhost:80", "http://localhost", "ws://", "ws://user:pw@localhost", "ws://localhost/?a=b", "ws://localhost/?", "ws://localhost/#x"} {
		if err := st.SetURL(url); err == nil {
			t.Errorf("SetURL(%q) accepted", url)
		}
	}
	if err := st.SetKeepalive(-1, 0); err == nil {
		t.Error("negative ping interval accepted")
	}
	if err := st.SetKeepalive(time.Minute, time.Second); err == nil {
		t.Error("pong timeout shorter than ping interval accepted")
	}
	if err := st.SetKeepalive(time.Second, time.Minute); err != nil {
		t.Error(err)
	}
}
