package station

import (
	"testing"
	"time"
)

// Zero values must bound calls and handshakes the same way csms does, so a
// Call with context.Background() cannot block forever.
func TestNewAppliesDefaultTimeoutsAndLimits(t *testing.T) {
	st, err := New(Config{URL: "ws://localhost", Identity: "CP-001", Version: "ocpp1.6"})
	if err != nil {
		t.Fatal(err)
	}
	if st.config.CallTimeout != 30*time.Second {
		t.Errorf("CallTimeout = %v, want 30s", st.config.CallTimeout)
	}
	if st.config.MaxPendingCalls != 100 {
		t.Errorf("MaxPendingCalls = %d, want 100", st.config.MaxPendingCalls)
	}
	if st.config.HandshakeTimeout != 10*time.Second {
		t.Errorf("HandshakeTimeout = %v, want 10s", st.config.HandshakeTimeout)
	}
}

func TestNewKeepsExplicitTimeoutsAndLimits(t *testing.T) {
	st, err := New(Config{
		URL: "ws://localhost", Identity: "CP-001", Version: "ocpp1.6",
		CallTimeout: time.Minute, MaxPendingCalls: 5, HandshakeTimeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.config.CallTimeout != time.Minute || st.config.MaxPendingCalls != 5 || st.config.HandshakeTimeout != time.Second {
		t.Fatalf("config = %+v", st.config)
	}
}
