package csms

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

func dialWithProtocols(t *testing.T, config Config, identity string, subprotocols ...string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	server, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	dialer := websocket.Dialer{Subprotocols: subprotocols}
	conn, response, err := dialer.Dial("ws"+strings.TrimPrefix(httpServer.URL, "http")+"/"+identity, nil)
	if conn != nil {
		t.Cleanup(func() { _ = conn.Close() })
	}
	return conn, response, err
}

func legacyOnly(identity string, _ *http.Request) (protocol.Version, bool) {
	if strings.HasPrefix(identity, "LEGACY-") {
		return protocol.OCPP16, true
	}
	return "", false
}

func TestFallbackVersionAcceptsStationWithoutSubprotocol(t *testing.T) {
	connected := make(chan *Session, 1)
	conn, response, err := dialWithProtocols(t, Config{
		FallbackVersion: legacyOnly,
		OnConnect:       func(session *Session) { connected <- session },
	}, "LEGACY-1")
	if err != nil {
		t.Fatal(err)
	}
	if got := response.Header.Get("Sec-WebSocket-Protocol"); got != "" {
		t.Errorf("server selected a subprotocol the station never offered: %q", got)
	}
	select {
	case session := <-connected:
		if session.Version() != protocol.OCPP16 {
			t.Fatalf("version = %s", session.Version())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("session did not connect")
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"1","Unregistered",{}]`)); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, data, err := conn.ReadMessage(); err != nil || !strings.Contains(string(data), "NotImplemented") {
		t.Fatalf("response = %s, %v", data, err)
	}
}

func TestFallbackVersionRejections(t *testing.T) {
	for _, test := range []struct {
		name         string
		config       Config
		identity     string
		subprotocols []string
	}{
		{"no fallback configured", Config{}, "LEGACY-1", nil},
		{"fallback declines", Config{FallbackVersion: legacyOnly}, "CP-001", nil},
		{"unsupported subprotocol offered", Config{FallbackVersion: legacyOnly}, "LEGACY-1", []string{"ocpp1.5"}},
		{"fallback outside configured versions", Config{FallbackVersion: legacyOnly, Versions: []protocol.Version{protocol.OCPP21}}, "LEGACY-1", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, response, err := dialWithProtocols(t, test.config, test.identity, test.subprotocols...)
			if err == nil {
				t.Fatal("connection was accepted")
			}
			if response == nil || response.StatusCode != http.StatusBadRequest {
				t.Fatalf("response = %v, err = %v", response, err)
			}
		})
	}
}
