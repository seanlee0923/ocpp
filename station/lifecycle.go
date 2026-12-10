package station

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/url"
	"time"
)

// dialSettings are the parts of Config that can change while a Station
// exists. They are read each time it connects.
type dialSettings struct {
	url          string
	basicAuth    *BasicCredentials
	tlsConfig    *tls.Config
	pingInterval time.Duration
	pongTimeout  time.Duration
}

func (s *Station) currentSettings() dialSettings {
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	return s.settings
}

// SetURL changes the CSMS endpoint, as Config.URL. It applies from the next
// connection; call Reconnect to apply it now.
func (s *Station) SetURL(endpoint string) error {
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "ws" && parsed.Scheme != "wss") || parsed.Host == "" {
		return fmt.Errorf("station: URL must be a ws:// or wss:// address")
	}
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	s.settings.url = endpoint
	return nil
}

// SetBasicAuth changes the credentials, as Config.BasicAuth; nil removes
// them. It applies from the next connection; call Reconnect to apply it now.
func (s *Station) SetBasicAuth(credentials *BasicCredentials) {
	if credentials != nil {
		copied := *credentials
		credentials = &copied
	}
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	s.settings.basicAuth = credentials
}

// SetTLSConfig changes the TLS configuration, as Config.TLSConfig. It applies
// from the next connection; call Reconnect to apply it now.
//
// To renew only a client certificate this is not needed: set
// tls.Config.GetClientCertificate, which is consulted on every handshake.
func (s *Station) SetTLSConfig(config *tls.Config) {
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	s.settings.tlsConfig = config
}

// SetKeepalive changes Config.PingInterval and Config.PongTimeout, with the
// same meaning and restrictions; zero disables. It applies from the next
// connection; call Reconnect to apply it now.
func (s *Station) SetKeepalive(pingInterval, pongTimeout time.Duration) error {
	if pingInterval < 0 || pongTimeout < 0 {
		return fmt.Errorf("station: PingInterval and PongTimeout must not be negative")
	}
	if pingInterval > 0 && pongTimeout > 0 && pongTimeout <= pingInterval {
		return fmt.Errorf("station: PongTimeout must be greater than PingInterval")
	}
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	s.settings.pingInterval, s.settings.pongTimeout = pingInterval, pongTimeout
	return nil
}

// Reconnect drops the current connection and dials again at once, without the
// ReconnectPolicy delay and even if there is no policy. While Run is waiting
// to retry, it retries immediately. It does nothing if Run is not in
// progress.
//
// It returns without waiting. Inbound CALLs being handled get up to 5s to
// send their responses first, so a handler may call it, for example after
// accepting a new password. OnDisconnect receives ErrReconnectRequested.
func (s *Station) Reconnect() {
	s.reconnectRequests.Add(1)
	select {
	case s.wake <- struct{}{}:
	default:
	}
	if conn, err := s.currentConn(); err == nil {
		go retire(conn)
	}
}

// retire closes conn once the CALLs it is handling have been answered.
func retire(conn *stationConn) {
	deadline := time.Now().Add(disconnectHandlerGrace)
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for conn.inFlight.Load() > 0 && time.Now().Before(deadline) {
		select {
		case <-conn.closed:
			return
		case <-ticker.C:
		}
	}
	conn.close(ErrReconnectRequested)
}

// Stop ends Run's connect/reconnect loop and closes the current connection,
// if any. Run can be called again afterwards; handlers stay registered.
//
// Stop before the first Run makes that Run return ErrStopped at once.
// Otherwise it does nothing when Run is not in progress. Safe to call more
// than once.
func (s *Station) Stop() {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if s.runDone == nil && s.hasRun {
		return
	}
	if !isClosed(s.stopCh) {
		close(s.stopCh)
	}
	if conn, err := s.currentConn(); err == nil {
		conn.close(ErrStopped)
	}
}

// beginRun claims the Station for one Run, returning the channel Stop closes
// to end it and the function that releases the claim. A Run that is still
// winding down after Stop is waited for.
func (s *Station) beginRun(ctx context.Context) (<-chan struct{}, func(), error) {
	for {
		s.runMu.Lock()
		if s.runDone == nil {
			if s.hasRun {
				s.stopCh = make(chan struct{})
			}
			s.hasRun = true
			done := make(chan struct{})
			s.runDone = done
			stop := s.stopCh
			s.runMu.Unlock()
			return stop, func() {
				s.runMu.Lock()
				defer s.runMu.Unlock()
				s.runDone = nil
				close(done)
			}, nil
		}
		stopping, previous := isClosed(s.stopCh), s.runDone
		s.runMu.Unlock()
		if !stopping {
			return nil, nil, ErrAlreadyRunning
		}
		select {
		case <-previous:
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
}

func isClosed(channel <-chan struct{}) bool {
	select {
	case <-channel:
		return true
	default:
		return false
	}
}
