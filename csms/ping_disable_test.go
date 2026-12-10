package csms

import (
	"errors"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
)

func TestNegativePingIntervalSendsNoPing(t *testing.T) {
	conn := interopDial(t, Config{PingInterval: -1, PongTimeout: -1}, protocol.OCPP16)
	pinged := make(chan struct{}, 1)
	conn.SetPingHandler(func(string) error {
		select {
		case pinged <- struct{}{}:
		default:
		}
		return nil
	})
	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	select {
	case <-pinged:
		t.Fatal("server sent a ping with PingInterval disabled")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestNegativePongTimeoutKeepsSilentStation(t *testing.T) {
	disconnected := make(chan error, 1)
	interopDial(t, Config{
		PingInterval: 10 * time.Millisecond, PongTimeout: -1,
		OnDisconnect: func(_ *Session, err error) { disconnected <- err },
	}, protocol.OCPP16) // never reads, so never answers a ping
	select {
	case err := <-disconnected:
		t.Fatalf("disconnected with PongTimeout disabled: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestZeroPingSettingsSelectDefaults(t *testing.T) {
	server, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if server.config.PingInterval != 30*time.Second || server.config.PongTimeout != 90*time.Second {
		t.Fatalf("ping %v, pong %v", server.config.PingInterval, server.config.PongTimeout)
	}
}

func TestOtherNegativeTimeoutsAreStillRejected(t *testing.T) {
	for _, config := range []Config{{WriteTimeout: -1}, {IdleTimeout: -1}} {
		if _, err := New(config); !errors.Is(err, ErrInvalidConfiguration) {
			t.Errorf("%+v: error = %v", config, err)
		}
	}
}

func TestLastPongAtIsRecordedWithPongTimeoutDisabled(t *testing.T) {
	connected := make(chan *Session, 1)
	conn := interopDial(t, Config{
		PingInterval: 10 * time.Millisecond, PongTimeout: -1,
		OnConnect: func(session *Session) { connected <- session },
	}, protocol.OCPP16)
	go func() { // reading is what answers the pings
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	session := <-connected
	deadline := time.Now().Add(2 * time.Second)
	for session.Info().LastPongAt.IsZero() {
		if time.Now().After(deadline) {
			t.Fatal("LastPongAt was never set")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
