package station

import (
	"errors"
	"testing"

	"github.com/seanlee0923/ocpp/protocol"
)

// New and SetURL accept the same URLs: ones that can be dialed.
func TestNewAndSetURLCheckTheURL(t *testing.T) {
	valid := Config{URL: "ws://localhost", Identity: "CP-001", Version: protocol.OCPP16}
	st, err := New(valid)
	if err != nil {
		t.Fatal(err)
	}
	for url, ok := range map[string]bool{
		"ws://localhost":                true,
		"wss://csms.example.com:443":    true,
		"ws://localhost:8080/ocpp/1.6/": true,
		"ws://[::1]:8080":               true,
		"":                              false,
		"localhost:8080":                false,
		"http://localhost":              false,
		"ws://":                         false,
		"ws://user:password@localhost":  false,
		"ws://localhost?token=abc":      false,
		"ws://localhost#fragment":       false,
		"ws://local host":               false,
	} {
		config := valid
		config.URL = url
		_, newErr := New(config)
		for name, err := range map[string]error{"New": newErr, "SetURL": st.SetURL(url)} {
			if ok && err != nil {
				t.Errorf("%s(%q) = %v, want success", name, url, err)
			}
			if !ok && !errors.Is(err, ErrInvalidConfiguration) {
				t.Errorf("%s(%q) = %v, want ErrInvalidConfiguration", name, url, err)
			}
		}
	}
}
