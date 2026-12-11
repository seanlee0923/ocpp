package station

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

// passwordServer accepts connections that send the password "right" and
// answers others with 401.
func passwordServer(t *testing.T) string {
	t.Helper()
	upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP16)}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, password, _ := r.BasicAuth(); password != "right" {
			w.Header().Set("Retry-After", "7")
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		peer, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = peer.Close() }()
		for {
			if _, _, err := peer.ReadMessage(); err != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	return "ws" + strings.TrimPrefix(server.URL, "http")
}

func TestRunReportsWhyTheCSMSRefused(t *testing.T) {
	var reported []error
	st, err := New(Config{
		URL: passwordServer(t), Identity: "CP-1", Version: protocol.OCPP16,
		BasicAuth:      &BasicCredentials{Username: "CP-1", Password: "wrong"},
		OnConnectError: func(_ *Station, err error) { reported = append(reported, err) },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err = st.Run(ctx)

	var refused *HandshakeError
	if !errors.As(err, &refused) {
		t.Fatalf("Run = %v, want a *HandshakeError", err)
	}
	if refused.StatusCode != http.StatusUnauthorized || refused.Header.Get("Retry-After") != "7" {
		t.Fatalf("status = %d, Retry-After = %q", refused.StatusCode, refused.Header.Get("Retry-After"))
	}
	if !errors.Is(err, websocket.ErrBadHandshake) {
		t.Fatalf("Run = %v, want it to still match websocket.ErrBadHandshake", err)
	}
	if !strings.Contains(err.Error(), "401") {
		t.Fatalf("error text %q does not name the status", err)
	}
	if len(reported) != 1 || reported[0] != err {
		t.Fatalf("OnConnectError got %v, want the error Run returned", reported)
	}
}

// With a ReconnectPolicy, Run keeps going, so OnConnectError is the only way
// to learn of the refusal, and it can fix the cause.
func TestOnConnectErrorCanFixTheCredentials(t *testing.T) {
	connected := make(chan struct{}, 1)
	st, err := New(Config{
		URL: passwordServer(t), Identity: "CP-1", Version: protocol.OCPP16,
		BasicAuth:       &BasicCredentials{Username: "CP-1", Password: "wrong"},
		ReconnectPolicy: &ReconnectPolicy{InitialDelay: time.Hour},
		OnConnect:       func(*Station) { connected <- struct{}{} },
		OnConnectError: func(st *Station, err error) {
			var refused *HandshakeError
			if errors.As(err, &refused) && refused.StatusCode == http.StatusUnauthorized {
				st.SetBasicAuth(&BasicCredentials{Username: "CP-1", Password: "right"})
				st.Reconnect()
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = st.Run(ctx)
	}()
	defer func() {
		cancel()
		<-done
	}()
	select {
	case <-connected:
	case <-time.After(3 * time.Second):
		t.Fatal("did not connect with the corrected password")
	}
}

func TestOnConnectErrorWithoutAnHTTPResponse(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	_ = listener.Close() // nothing listens there now

	reported := make(chan error, 1)
	st, err := New(Config{
		URL: "ws://" + address, Identity: "CP-1", Version: protocol.OCPP16,
		OnConnectError: func(_ *Station, err error) { reported <- err },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	runErr := st.Run(ctx)
	var refused *HandshakeError
	if runErr == nil || errors.As(runErr, &refused) {
		t.Fatalf("Run = %v, want a network error", runErr)
	}
	select {
	case <-reported:
	default:
		t.Fatal("OnConnectError was not called")
	}
}

// Stop interrupting a handshake is not a failed attempt.
func TestOnConnectErrorNotCalledWhenStopped(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	accepted := make(chan net.Conn, 1)
	go func() {
		if conn, err := listener.Accept(); err == nil {
			accepted <- conn // never answers the handshake
		}
	}()

	st, err := New(Config{
		URL: "ws://" + listener.Addr().String(), Identity: "CP-1", Version: protocol.OCPP16,
		OnConnectError: func(_ *Station, err error) { t.Errorf("OnConnectError(%v) after Stop", err) },
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- st.Run(context.Background()) }()
	select {
	case conn := <-accepted:
		defer func() { _ = conn.Close() }()
	case <-time.After(2 * time.Second):
		t.Fatal("station did not dial")
	}
	st.Stop()
	if err := <-done; !errors.Is(err, ErrStopped) {
		t.Fatalf("Run = %v, want ErrStopped", err)
	}
}
