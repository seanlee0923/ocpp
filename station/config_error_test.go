package station

import (
	"errors"
	"testing"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
)

func TestConfigurationErrorsWrapErrInvalidConfiguration(t *testing.T) {
	valid := Config{URL: "ws://localhost", Identity: "CP-001", Version: protocol.OCPP16}
	st, err := New(valid)
	if err != nil {
		t.Fatal(err)
	}
	invalid := func(change func(*Config)) error {
		config := valid
		change(&config)
		_, err := New(config)
		return err
	}
	for name, err := range map[string]error{
		"no identity":        invalid(func(c *Config) { c.Identity = "" }),
		"unknown version":    invalid(func(c *Config) { c.Version = "ocpp9" }),
		"negative timeout":   invalid(func(c *Config) { c.CallTimeout = -1 }),
		"bad keepalive":      invalid(func(c *Config) { c.PingInterval, c.PongTimeout = time.Second, time.Second }),
		"negative delay":     invalid(func(c *Config) { c.ReconnectPolicy = &ReconnectPolicy{InitialDelay: -1} }),
		"SetURL":             st.SetURL("http://localhost"),
		"SetKeepalive":       st.SetKeepalive(0, time.Second),
		"SetKeepalive order": st.SetKeepalive(time.Second, time.Second),
	} {
		if !errors.Is(err, ErrInvalidConfiguration) {
			t.Errorf("%s: error = %v, want ErrInvalidConfiguration", name, err)
		}
	}
}
