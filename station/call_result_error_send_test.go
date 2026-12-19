package station_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
	"github.com/seanlee0923/ocpp/v201"
	"github.com/seanlee0923/ocpp/v21"
)

// OCPP 2.1 Part 2 FR.06 (2.1): an invalid response is answered with a
// CALLRESULTERROR, which also ends the Call waiting for it.
func TestStationAnswersAnInvalidCallResultWithCallResultError(t *testing.T) {
	for _, test := range []struct {
		name    string
		version protocol.Version
		reply   string
		want    string
	}{
		{"2.1 schema violation", protocol.OCPP21, `[3,"%s",{"idTokenInfo":{"status":"Bogus"}}]`, `[5,"%s","PropertyConstraintViolation"`},
		{"2.1 missing field", protocol.OCPP21, `[3,"%s",{"status":"Bogus"}]`, `[5,"%s","OccurrenceConstraintViolation"`},
		{"2.1 payload is not an object", protocol.OCPP21, `[3,"%s",[]]`, `[5,"%s","FormatViolation"`},
		{"2.0.1 schema violation", protocol.OCPP201, `[3,"%s",{"idTokenInfo":{"status":"Bogus"}}]`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			upgrader := websocket.Upgrader{Subprotocols: []string{string(test.version)}}
			seen := make(chan string, 4)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()
				_, data, err := conn.ReadMessage()
				if err != nil {
					return
				}
				message, err := protocol.Decode(data)
				if err != nil {
					return
				}
				id := message.UniqueID()
				_ = conn.WriteMessage(websocket.TextMessage, []byte(strings.ReplaceAll(test.reply, "%s", id)))
				_ = conn.SetReadDeadline(time.Now().Add(600 * time.Millisecond))
				if _, data, err := conn.ReadMessage(); err == nil {
					seen <- strings.ReplaceAll(string(data), id, "%s")
				}
			}))
			defer server.Close()

			st, err := station.New(station.Config{URL: wsURL(server.URL), Identity: "CP-001", Version: test.version})
			if err != nil {
				t.Fatal(err)
			}
			runInBackground(t, st)
			waitConnected(t, st)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			var callErr error
			if test.version == protocol.OCPP21 {
				_, callErr = station.Call[v21.AuthorizeRequest, v21.AuthorizeConfirmation](ctx, st, v21.AuthorizeRequest{IDToken: v21.AuthorizeRequestIDToken{IDToken: "T1", Type: "Central"}})
			} else {
				_, callErr = station.Call[v201.AuthorizeRequest, v201.AuthorizeConfirmation](ctx, st, v201.AuthorizeRequest{IDToken: v201.AuthorizeRequestIDToken{IDToken: "T1", Type: v201.AuthorizeRequestIDTokenEnumCentral}})
			}
			if callErr == nil {
				t.Fatal("Call succeeded with an invalid confirmation")
			}
			select {
			case got := <-seen:
				if test.want == "" || !strings.HasPrefix(got, test.want) {
					t.Fatalf("the CSMS received %s, want %q", got, test.want)
				}
			case <-time.After(time.Second):
				if test.want != "" {
					t.Fatal("no CALLRESULTERROR was sent")
				}
			}
		})
	}
}

// An invalid response nobody is waiting for is handled like any other invalid
// message: it ends the connection.
func TestStationEndsTheConnectionOnAnInvalidUnsolicitedCallResult(t *testing.T) {
	upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP21)}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`[3,"nobody-asked",[]]`))
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, _, _ = conn.ReadMessage()
	}))
	defer server.Close()
	disconnected := make(chan error, 1)
	st, err := station.New(station.Config{
		URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP21,
		OnDisconnect: func(_ *station.Station, err error) { disconnected <- err },
	})
	if err != nil {
		t.Fatal(err)
	}
	runInBackground(t, st)
	select {
	case <-disconnected:
	case <-time.After(2 * time.Second):
		t.Fatal("the station kept the connection")
	}
}
