package station_test

import (
	"bufio"
	"context"
	"crypto/sha1" //nolint:gosec // the WebSocket accept key is defined with SHA-1
	"encoding/base64"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
)

// answerHandshake accepts connections on a listener and answers each upgrade
// request by hand, with extraHeaders added to a 101 response.
func answerHandshake(t *testing.T, extraHeaders string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = conn.Close() }()
				request, err := http.ReadRequest(bufio.NewReader(conn))
				if err != nil {
					return
				}
				sum := sha1.Sum([]byte(request.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11")) //nolint:gosec // see above
				_, _ = conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n" +
					"Sec-WebSocket-Accept: " + base64.StdEncoding.EncodeToString(sum[:]) + "\r\n" +
					"Sec-WebSocket-Protocol: ocpp2.0.1\r\n" + extraHeaders + "\r\n"))
				_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
				_, _ = conn.Read(make([]byte, 1))
			}()
		}
	}()
	return "ws://" + listener.Addr().String()
}

// RFC 6455 §4.1: the station offers no extension, so the connection fails if
// the CSMS enables one.
func TestStationRejectsAnExtensionItDidNotOffer(t *testing.T) {
	for name, test := range map[string]struct {
		headers       string
		wantConnected bool
	}{
		"no extension (control)": {"", true},
		"permessage-deflate":     {"Sec-WebSocket-Extensions: permessage-deflate; server_no_context_takeover; client_no_context_takeover\r\n", false},
		"an unknown extension":   {"Sec-WebSocket-Extensions: x-unknown\r\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			var connected atomic.Bool
			st, err := station.New(station.Config{
				URL: answerHandshake(t, test.headers), Identity: "CP-001", Version: protocol.OCPP201,
				OnConnect: func(*station.Station) { connected.Store(true) },
			})
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			result := make(chan error, 1)
			go func() { result <- st.Run(ctx) }()
			if test.wantConnected {
				for deadline := time.Now().Add(time.Second); !connected.Load(); time.Sleep(time.Millisecond) {
					if time.Now().After(deadline) {
						t.Fatal("did not connect")
					}
				}
				st.Stop()
				<-result
				return
			}
			err = <-result
			if err == nil || !strings.Contains(err.Error(), "extension") {
				t.Fatalf("Run = %v, want an error about the extension", err)
			}
			if connected.Load() {
				t.Fatal("OnConnect was called")
			}
		})
	}
}
