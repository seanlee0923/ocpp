package station

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
)

// Stop must interrupt a connection attempt at any point, including just as the
// TCP connection is established, which is what stopping as soon as the peer
// accepts it hits.
func TestStopRightAfterTCPConnectDoesNotWaitForTheHandshake(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	accepted := make(chan net.Conn)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			accepted <- conn // never answers the handshake
		}
	}()

	for attempt := range 50 {
		st, err := New(Config{
			URL: "ws://" + listener.Addr().String(), Identity: "CP-1", Version: protocol.OCPP16,
			HandshakeTimeout: time.Minute,
		})
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- st.Run(context.Background()) }()
		conn := <-accepted
		st.Stop()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = conn.Close()
			t.Fatalf("attempt %d: Run had not returned 5s after Stop", attempt)
		}
		_ = conn.Close()
	}
}
