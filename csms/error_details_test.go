package csms

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
)

// CALLERROR details must be a JSON object. A handler that supplies something
// else must still get its CALL answered.
func TestNonObjectErrorDetailsStillAnswersTheCall(t *testing.T) {
	for name, details := range map[string]any{"string": "text", "array": []int{1}, "unmarshalable": make(chan int)} {
		t.Run(name, func(t *testing.T) {
			router := NewRouter()
			if err := router.Handle(protocol.OCPP16, "Fail", func(context.Context, *Session, json.RawMessage) (any, error) {
				return nil, &CallError{Code: NotSupported, Description: "no", Details: details}
			}); err != nil {
				t.Fatal(err)
			}
			conn := interopDial(t, Config{Router: router}, protocol.OCPP16)
			if err := conn.WriteMessage(websocket.TextMessage, []byte(`[2,"1","Fail",{}]`)); err != nil {
				t.Fatal(err)
			}
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			_, data, err := conn.ReadMessage()
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), `[4,"1","NotSupported","no",{}]`) {
				t.Fatalf("response = %s", data)
			}
		})
	}
}

// A []byte holds JSON, like json.RawMessage; encoding it as base64 would
// silently lose it.
func TestByteSliceErrorDetailsAreSentAsJSON(t *testing.T) {
	if got := string(errorDetails([]byte(`{"reason":"busy"}`))); got != `{"reason":"busy"}` {
		t.Fatalf("details = %s", got)
	}
	if got := string(errorDetails([]byte(`not json`))); got != `{}` {
		t.Fatalf("details = %s", got)
	}
}
