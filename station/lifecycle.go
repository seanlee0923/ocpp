package station

import (
	"context"
	"crypto/tls"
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
	if err := validateURL(endpoint); err != nil {
		return err
	}
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	s.settings.url = endpoint
	return nil
}

func validateURL(endpoint string) error {
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "ws" && parsed.Scheme != "wss") || parsed.Host == "" {
		return invalidConfiguration("URL must be a ws:// or wss:// address")
	}
	// The identity is appended to the path, and the WebSocket dialer refuses
	// credentials in a URL, so none of these could ever be dialed.
	if parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return invalidConfiguration("URL must not contain credentials, a query or a fragment; use BasicAuth for credentials")
	}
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
// same meaning and restrictions: zero selects the default, a negative value
// disables. It applies from the next connection; call Reconnect to apply it
// now.
func (s *Station) SetKeepalive(pingInterval, pongTimeout time.Duration) error {
	pingInterval, pongTimeout, err := keepalive(pingInterval, pongTimeout)
	if err != nil {
		return err
	}
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	s.settings.pingInterval, s.settings.pongTimeout = pingInterval, pongTimeout
	return nil
}

// keepalive fills in the defaults for zero values. A negative value, which
// disables, is kept.
func keepalive(pingInterval, pongTimeout time.Duration) (time.Duration, time.Duration, error) {
	if pingInterval == 0 {
		pingInterval = defaultPingInterval
	}
	if pongTimeout == 0 {
		pongTimeout = defaultPongTimeout
	}
	// Otherwise the connection times out before a ping can be answered.
	if pingInterval > 0 && pongTimeout > 0 && pongTimeout <= pingInterval {
		return 0, 0, invalidConfiguration("PongTimeout (%v) must be greater than PingInterval (%v)", pongTimeout, pingInterval)
	}
	return pingInterval, pongTimeout, nil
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
// if any. The Station then stays stopped: Run returns ErrStopped, including
// one that was started just before and has not got going yet, until Reset is
// called. Safe to call more than once.
func (s *Station) Stop() {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if !isClosed(s.stopCh) {
		close(s.stopCh)
	}
	if conn, err := s.currentConn(); err == nil {
		conn.close(ErrStopped)
	}
}

// Reset makes a stopped Station usable again, keeping its handlers and
// settings:
//
//	st.Stop()
//	st.Reset()
//	go st.Run(ctx)
//
// It does nothing if the Station is not stopped.
func (s *Station) Reset() {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if isClosed(s.stopCh) {
		s.stopCh = make(chan struct{})
	}
}

// activeRun is what other goroutines need to know about the Run in progress.
type activeRun struct {
	ctx  context.Context
	stop <-chan struct{}
	// finalAt is set while Run is reporting a disconnect it will return
	// after, unless Reconnect is called. Guarded by runMu.
	finalAt *uint64
}

// ending reports whether run is on its way to returning.
func (s *Station) ending(run *activeRun) bool {
	return run.ctx.Err() != nil || isClosed(run.stop) ||
		run.finalAt != nil && *run.finalAt == s.reconnectRequests.Load()
}

// beginRun claims the Station for one Run, returning the claim and the
// function that releases it. A previous Run that is ending is waited for.
func (s *Station) beginRun(ctx context.Context) (*activeRun, func(), error) {
	for {
		s.runMu.Lock()
		if s.active == nil {
			run := &activeRun{ctx: ctx, stop: s.stopCh}
			s.active = run
			s.runMu.Unlock()
			return run, func() {
				s.runMu.Lock()
				defer s.runMu.Unlock()
				s.active = nil
			}, nil
		}
		ending := s.ending(s.active)
		s.runMu.Unlock()
		if !ending {
			return nil, nil, ErrAlreadyRunning
		}
		select {
		case <-time.After(5 * time.Millisecond):
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
}

// setFinal records whether run will return unless Reconnect is called after
// the given number of requests.
func (s *Station) setFinal(run *activeRun, requests *uint64) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	run.finalAt = requests
}

func isClosed(channel <-chan struct{}) bool {
	select {
	case <-channel:
		return true
	default:
		return false
	}
}
