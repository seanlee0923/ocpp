package protocol_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/seanlee0923/ocpp/protocol"
)

func TestCallResultErrorRoundTrip(t *testing.T) {
	frame := `[5,"id-1","FormatViolation","bad payload",{}]`
	message, err := protocol.DecodeVersion(protocol.OCPP21, []byte(frame))
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := message.(protocol.CallResultError)
	if !ok || decoded.ID != "id-1" || decoded.Code != "FormatViolation" || decoded.Description != "bad payload" {
		t.Fatalf("message = %#v", message)
	}
	encoded, err := protocol.Encode(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != frame {
		t.Fatalf("encoded = %s", encoded)
	}
}

func TestCallResultErrorRejectsBadShape(t *testing.T) {
	if _, err := protocol.Decode([]byte(`[5,"id-1",{}]`)); !errors.Is(err, protocol.ErrInvalidMessage) {
		t.Fatalf("error = %v", err)
	}
	if _, err := protocol.Encode(protocol.CallResultError{ID: "id-1", Details: json.RawMessage(`[]`)}); err == nil {
		t.Fatal("encoded an invalid CALLRESULTERROR")
	}
}

func TestDecodeVersionTreats21MessageTypesAsUnknownBefore21(t *testing.T) {
	for _, version := range []protocol.Version{protocol.OCPP16, protocol.OCPP201} {
		for _, frame := range []string{`[5,"id-1",{}]`, `[6,"id-1","Action",{}]`, `[6,"id-1"]`} {
			_, err := protocol.DecodeVersion(version, []byte(frame))
			var unsupported *protocol.UnsupportedMessageTypeError
			if !errors.As(err, &unsupported) || unsupported.ID != "id-1" {
				t.Errorf("%s %s: error = %v, want unsupported type with ID id-1", version, frame, err)
			}
		}
	}
}
