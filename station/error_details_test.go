package station

import (
	"testing"

	"github.com/seanlee0923/ocpp/protocol"
)

func TestStationByteSliceErrorDetailsAreSentAsJSON(t *testing.T) {
	response := normalizeCallError(protocol.OCPP16, &CallError{Code: protocol.GenericError, Details: []byte(`{"reason":"busy"}`)})
	if string(response.Details) != `{"reason":"busy"}` {
		t.Fatalf("details = %s", response.Details)
	}
}
