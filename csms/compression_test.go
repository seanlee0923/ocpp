package csms

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v201"
)

func dialWithCompression(t *testing.T, config Config, version protocol.Version) (*websocket.Conn, string) {
	t.Helper()
	server, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	dialer := websocket.Dialer{Subprotocols: []string{string(version)}, EnableCompression: true}
	conn, response, err := dialer.Dial("ws"+strings.TrimPrefix(httpServer.URL, "http")+"/CP-001", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn, response.Header.Get("Sec-WebSocket-Extensions")
}

// OCPP 2.0.1 and 2.1 Part 4: a CSMS SHALL support RFC 7692 compression.
// OCPP 1.6-J recommends against it.
func TestCompressionIsNegotiatedOnOCPP2x(t *testing.T) {
	for _, test := range []struct {
		name    string
		version protocol.Version
		config  Config
		want    bool
	}{
		{"2.0.1", protocol.OCPP201, Config{}, true},
		{"2.1", protocol.OCPP21, Config{}, true},
		{"1.6", protocol.OCPP16, Config{}, false},
		{"2.0.1, disabled", protocol.OCPP201, Config{DisableCompression: true}, false},
		{"2.1, disabled", protocol.OCPP21, Config{DisableCompression: true}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, extensions := dialWithCompression(t, test.config, test.version)
			if got := strings.Contains(extensions, "permessage-deflate"); got != test.want {
				t.Fatalf("Sec-WebSocket-Extensions = %q, want permessage-deflate: %v", extensions, test.want)
			}
		})
	}
}

// A compressed connection carries OCPP in both directions.
func TestCompressedConnectionCarriesCalls(t *testing.T) {
	router := NewRouter()
	if err := Handle(router, func(context.Context, *Session, v201.HeartbeatRequest) (v201.HeartbeatConfirmation, error) {
		return v201.HeartbeatConfirmation{CurrentTime: "2026-01-01T00:00:00Z"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	conn, extensions := dialWithCompression(t, Config{Router: router}, protocol.OCPP201)
	if !strings.Contains(extensions, "permessage-deflate") {
		t.Fatalf("compression was not negotiated: %q", extensions)
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"1","Heartbeat",{}]`)); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil || !strings.HasPrefix(string(data), `[3,"1",{"currentTime":"2026-01-01T00:00:00Z"}`) {
		t.Fatalf("got %s, %v", data, err)
	}
}

// ReadLimit bounds a message once decompressed. A compressed message small
// enough on the wire used to expand to any size.
func TestReadLimitAppliesToADecompressedMessage(t *testing.T) {
	disconnected := make(chan error, 1)
	conn, extensions := dialWithCompression(t, Config{
		ReadLimit:    1 << 16,
		OnDisconnect: func(_ *Session, err error) { disconnected <- err },
	}, protocol.OCPP201)
	if !strings.Contains(extensions, "permessage-deflate") {
		t.Fatalf("compression was not negotiated: %q", extensions)
	}
	conn.EnableWriteCompression(true)
	writer, err := conn.NextWriter(websocket.TextMessage)
	if err != nil {
		t.Fatal(err)
	}
	zeros := strings.Repeat("0", 1<<20)
	for range 16 { // 16 MiB, about 16 KiB on the wire
		// The server may end the connection before the last of it is written.
		if _, err := io.WriteString(writer, zeros); err != nil {
			break
		}
	}
	_ = writer.Close()

	select {
	case err := <-disconnected:
		if err == nil || !strings.Contains(err.Error(), "read limit") {
			t.Fatalf("disconnect cause = %v, want the read limit", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the oversized message was accepted")
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, _, err = conn.ReadMessage()
	if closeError, ok := err.(*websocket.CloseError); !ok || closeError.Code != websocket.CloseMessageTooBig {
		t.Fatalf("closed with %v, want code 1009", err)
	}
}
