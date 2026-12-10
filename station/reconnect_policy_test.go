package station

import (
	"testing"
	"time"
)

func TestReconnectPolicyZeroValueDoesNotSpin(t *testing.T) {
	policy := ReconnectPolicy{}.withDefaults()
	for attempt, want := range []time.Duration{time.Second, 2 * time.Second, 4 * time.Second} {
		if got := policy.backoff(attempt); got != want {
			t.Errorf("backoff(%d) = %v, want %v", attempt, got, want)
		}
	}
	if got := policy.backoff(1000); got != time.Minute {
		t.Errorf("backoff(1000) = %v, want the 1m cap", got)
	}
}

func TestReconnectPolicyAddsRandomDelay(t *testing.T) {
	policy := ReconnectPolicy{InitialDelay: time.Second, RandomRange: time.Second}.withDefaults()
	seen := make(map[time.Duration]bool)
	for range 50 {
		delay := policy.delay(0)
		if delay < time.Second || delay >= 2*time.Second {
			t.Fatalf("delay = %v, want within [1s, 2s)", delay)
		}
		seen[delay] = true
	}
	if len(seen) < 2 {
		t.Fatal("delay never varied")
	}
}

func TestReconnectPolicyRandomDelayDefaultsAndCanBeDisabled(t *testing.T) {
	if got := (ReconnectPolicy{InitialDelay: 3 * time.Second}).withDefaults().RandomRange; got != 3*time.Second {
		t.Errorf("default RandomRange = %v, want InitialDelay", got)
	}
	policy := ReconnectPolicy{InitialDelay: time.Second, RandomRange: -1}.withDefaults()
	if got := policy.delay(0); got != time.Second {
		t.Errorf("delay with jitter disabled = %v, want 1s", got)
	}
}

func TestReconnectPolicyKeepsExplicitValues(t *testing.T) {
	policy := ReconnectPolicy{InitialDelay: 2 * time.Minute, Multiplier: 0.5}.withDefaults()
	if policy.MaxDelay != 2*time.Minute || policy.Multiplier != 1 {
		t.Fatalf("policy = %+v", policy)
	}
	if got := policy.backoff(5); got != 2*time.Minute {
		t.Errorf("backoff = %v, want 2m", got)
	}
}

func TestNewDoesNotModifyCallerReconnectPolicy(t *testing.T) {
	caller := &ReconnectPolicy{}
	if _, err := New(Config{URL: "ws://localhost", Identity: "CP-001", Version: "ocpp1.6", ReconnectPolicy: caller}); err != nil {
		t.Fatal(err)
	}
	if *caller != (ReconnectPolicy{}) {
		t.Fatalf("caller policy was modified: %+v", *caller)
	}
}
