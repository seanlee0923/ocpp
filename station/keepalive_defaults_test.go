package station

import (
	"errors"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
)

// Keepalive settings mean what they do in csms.Config: zero selects the
// default and a negative value disables.
func TestKeepaliveDefaults(t *testing.T) {
	tests := []struct {
		name               string
		ping, pong         time.Duration
		wantPing, wantPong time.Duration
		wantInvalidConfig  bool
	}{
		{name: "zero selects the defaults", wantPing: 30 * time.Second, wantPong: 90 * time.Second},
		{name: "both disabled", ping: -1, pong: -1, wantPing: -1, wantPong: -1},
		{name: "ping only disabled", ping: -1, wantPing: -1, wantPong: 90 * time.Second},
		{name: "pong timeout only disabled", pong: -1, wantPing: 30 * time.Second, wantPong: -1},
		{name: "custom", ping: time.Second, pong: time.Minute, wantPing: time.Second, wantPong: time.Minute},
		{name: "pong timeout alone below the default ping", pong: 10 * time.Second, wantInvalidConfig: true},
		{name: "ping alone above the default pong timeout", ping: 2 * time.Minute, wantInvalidConfig: true},
		{name: "pong timeout not above ping", ping: time.Second, pong: time.Second, wantInvalidConfig: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := Config{URL: "ws://localhost", Identity: "CP-001", Version: protocol.OCPP16}
			config.PingInterval, config.PongTimeout = test.ping, test.pong
			created, newErr := New(config)

			config.PingInterval, config.PongTimeout = 0, 0
			changed, err := New(config)
			if err != nil {
				t.Fatal(err)
			}
			setErr := changed.SetKeepalive(test.ping, test.pong)

			if test.wantInvalidConfig {
				if !errors.Is(newErr, ErrInvalidConfiguration) || !errors.Is(setErr, ErrInvalidConfiguration) {
					t.Fatalf("New = %v, SetKeepalive = %v, want ErrInvalidConfiguration", newErr, setErr)
				}
				return
			}
			if newErr != nil || setErr != nil {
				t.Fatalf("New = %v, SetKeepalive = %v", newErr, setErr)
			}
			for how, st := range map[string]*Station{"New": created, "SetKeepalive": changed} {
				settings := st.currentSettings()
				if settings.pingInterval != test.wantPing || settings.pongTimeout != test.wantPong {
					t.Errorf("%s: ping %v, pong %v; want %v, %v", how, settings.pingInterval, settings.pongTimeout, test.wantPing, test.wantPong)
				}
			}
		})
	}
}
