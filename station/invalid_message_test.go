package station_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/station"
)

func TestStationIgnoreInvalidMessages(t *testing.T) {
	upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP201)}}
	responses := make(chan string, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		// Deliberately no conn.Close(): see TestStationRejectsBinaryFrames.
		for _, frame := range []string{`[2,"1",`, `[2,"after","Unregistered",{}]`} {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				return
			}
		}
		for range 2 {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			responses <- string(data)
		}
	}))
	defer server.Close()

	st, err := station.New(station.Config{URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP201, IgnoreInvalidMessages: true})
	if err != nil {
		t.Fatal(err)
	}
	runInBackground(t, st)
	for _, want := range []string{`"-1","RpcFrameworkError"`, `"after","NotImplemented"`} {
		select {
		case got := <-responses:
			if !strings.Contains(got, want) {
				t.Fatalf("response = %s, want %s", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("no response containing %s", want)
		}
	}
}

// By default a CALL that is not valid but whose ID can be read is answered
// with a CALLERROR, and the connection stays open; anything else, and invalid
// UTF-8 above all, closes it.
func TestStationAnswersInvalidCallWithReadableID(t *testing.T) {
	for version, code := range map[protocol.Version]string{
		protocol.OCPP16: "FormationViolation", protocol.OCPP201: "RpcFrameworkError", protocol.OCPP21: "RpcFrameworkError",
	} {
		t.Run(string(version), func(t *testing.T) {
			upgrader := websocket.Upgrader{Subprotocols: []string{string(version)}}
			replies := make(chan string, 10)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()
				for _, frame := range []string{`[2,"m1","Reset"]`, `[2,"m2",42,{}]`, `[2,"after","Unregistered",{}]`} {
					if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
						return
					}
				}
				for range 3 {
					_, data, err := conn.ReadMessage()
					if err != nil {
						return
					}
					replies <- string(data)
				}
			}))
			defer server.Close()

			var disconnected atomic.Bool
			st, err := station.New(station.Config{
				URL: wsURL(server.URL), Identity: "CP-001", Version: version,
				OnDisconnect: func(*station.Station, error) { disconnected.Store(true) },
			})
			if err != nil {
				t.Fatal(err)
			}
			runInBackground(t, st)
			for _, want := range []string{`[4,"m1","` + code + `"`, `[4,"m2","` + code + `"`, `[4,"after","NotImplemented"`} {
				select {
				case got := <-replies:
					if !strings.HasPrefix(got, want) {
						t.Fatalf("reply %s, want it to start with %s", got, want)
					}
				case <-time.After(2 * time.Second):
					t.Fatalf("no reply starting with %s", want)
				}
			}
			if disconnected.Load() {
				t.Fatal("the station disconnected")
			}
		})
	}
}

func TestStationStillDisconnectsOnInvalidMessageByDefault(t *testing.T) {
	for _, frame := range []string{
		`[2,"m1","Reset",`,
		"[2,\"m1\",\"Reset\",{\"a\":\"\xff\"}]",
		`[3,"unknown",[]]`,
		`[]`,
	} {
		upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP201)}}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer func() { _ = conn.Close() }()
			_ = conn.WriteMessage(websocket.TextMessage, []byte(frame))
			_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
			_, _, _ = conn.ReadMessage()
		}))
		disconnected := make(chan error, 1)
		st, err := station.New(station.Config{
			URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP201,
			OnDisconnect: func(_ *station.Station, err error) { disconnected <- err },
		})
		if err != nil {
			t.Fatal(err)
		}
		runInBackground(t, st)
		select {
		case <-disconnected:
		case <-time.After(2 * time.Second):
			t.Fatalf("%q did not disconnect", frame)
		}
		st.Stop()
		server.Close()
	}
}

// RFC 6455 §7.4.1: the station tells the CSMS why it ends the connection, with
// 1003 for a binary message and 1007 for invalid UTF-8.
func TestStationCloseCodeOfAMessageThatEndsTheConnection(t *testing.T) {
	for _, test := range []struct {
		name        string
		messageType int
		data        string
		want        int
	}{
		{"binary message", websocket.BinaryMessage, `[2,"1","Reset",{}]`, websocket.CloseUnsupportedData},
		{"invalid UTF-8", websocket.TextMessage, "[2,\"1\",\"Reset\",{\"a\":\"\xff\"}]", websocket.CloseInvalidFramePayloadData},
		{"truncated JSON", websocket.TextMessage, `[2,"1","Reset",`, websocket.CloseProtocolError},
	} {
		t.Run(test.name, func(t *testing.T) {
			upgrader := websocket.Upgrader{Subprotocols: []string{string(protocol.OCPP201)}}
			closed := make(chan error, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := upgrader.Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = conn.Close() }()
				_ = conn.WriteMessage(test.messageType, []byte(test.data))
				_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
				_, _, err = conn.ReadMessage()
				closed <- err
			}))
			defer server.Close()
			st, err := station.New(station.Config{URL: wsURL(server.URL), Identity: "CP-001", Version: protocol.OCPP201})
			if err != nil {
				t.Fatal(err)
			}
			runInBackground(t, st)
			select {
			case err := <-closed:
				var closeError *websocket.CloseError
				if !errors.As(err, &closeError) || closeError.Code != test.want {
					t.Fatalf("closed with %v, want code %d", err, test.want)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("the station did not end the connection")
			}
		})
	}
}
