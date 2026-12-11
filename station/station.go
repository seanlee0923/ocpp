package station

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/seanlee0923/ocpp/internal/rpcerror"
	"github.com/seanlee0923/ocpp/protocol"
)

const defaultMaxConcurrentHandlers = 16
const defaultWriteTimeout = 10 * time.Second
const defaultReadLimit = 1 << 20 // 1MB, matching csms.Config.ReadLimit's default

// These match the corresponding csms.Config defaults.
const (
	defaultCallTimeout      = 30 * time.Second
	defaultMaxPendingCalls  = 100
	defaultHandshakeTimeout = 10 * time.Second
)

// disconnectHandlerGrace bounds how long Run waits, after a connection
// ends, for that connection's in-flight dispatch-spawned handler
// goroutines to actually exit before calling OnDisconnect and moving on to
// the next reconnect attempt. conn.ctx is already canceled by then, so a
// well-behaved handler (one that respects ctx, as documented) typically
// returns almost immediately — this grace period only narrows, not
// eliminates, the window where a fast reconnect could otherwise fire
// OnConnect (and a fresh handler invocation) while a handler from the
// just-closed connection is still running, matching csms.Server's
// equivalent disconnectHandlerGrace. Deliberately short: this fires on
// every disconnect, not just a graceful shutdown.
const disconnectHandlerGrace = 5 * time.Second

var (
	ErrNotConnected               = errors.New("station: not connected")
	ErrStopped                    = errors.New("station: stopped")
	ErrTooManyPendingCalls        = errors.New("station: too many pending calls")
	ErrDuplicateUniqueID          = errors.New("station: duplicate unique ID")
	ErrUniqueIDGeneration         = errors.New("station: unique ID generation failed")
	ErrPongTimeout                = errors.New("station: WebSocket pong timeout")
	ErrHandlerAlreadyRegistered   = errors.New("station: handler already registered for this action")
	ErrInvalidHandlerRegistration = errors.New("station: invalid handler registration")
	ErrAlreadyRunning             = errors.New("station: Run is already in progress")
	ErrReconnectRequested         = errors.New("station: reconnect requested")
)

// ConnectionState is the current state of a Station's connection to its
// configured CSMS.
type ConnectionState uint32

const (
	Disconnected ConnectionState = iota
	Connecting
	Connected
)

func (state ConnectionState) String() string {
	switch state {
	case Connecting:
		return "connecting"
	case Connected:
		return "connected"
	default:
		return "disconnected"
	}
}

// BasicCredentials are sent as an HTTP Basic Auth Authorization header on
// the WebSocket handshake request, matching csms's server-side
// SecurityProfileBasicAuth/SecurityProfileTLSBasicAuth handling.
type BasicCredentials struct {
	Username string
	Password string
}

// ReconnectPolicy configures exponential backoff between reconnect
// attempts. A nil ReconnectPolicy on Config disables automatic reconnect:
// Run returns as soon as the connection drops. Zero fields select the
// defaults, so &ReconnectPolicy{} is a usable policy.
type ReconnectPolicy struct {
	InitialDelay time.Duration // default 1s
	MaxDelay     time.Duration // default 60s, or InitialDelay if that is longer
	Multiplier   float64       // default 2; values below 1 are treated as 1
	// RandomRange is the upper bound of a random duration added to every
	// delay, so that Charging Stations dropped at the same moment (a CSMS
	// restart) do not all reconnect at once. OCPP 2.x requires this.
	// Default: InitialDelay. A negative value disables it.
	RandomRange time.Duration
}

const (
	defaultReconnectInitialDelay = time.Second
	defaultReconnectMaxDelay     = time.Minute
	defaultReconnectMultiplier   = 2
)

func (policy ReconnectPolicy) withDefaults() ReconnectPolicy {
	if policy.InitialDelay == 0 {
		policy.InitialDelay = defaultReconnectInitialDelay
	}
	if policy.MaxDelay == 0 {
		policy.MaxDelay = max(defaultReconnectMaxDelay, policy.InitialDelay)
	}
	switch {
	case policy.Multiplier == 0:
		policy.Multiplier = defaultReconnectMultiplier
	case policy.Multiplier < 1:
		policy.Multiplier = 1
	}
	if policy.RandomRange == 0 {
		policy.RandomRange = policy.InitialDelay
	}
	return policy
}

// delay returns how long to wait before reconnect attempt number attempt
// (from 0). The policy must have its defaults applied.
func (policy ReconnectPolicy) delay(attempt int) time.Duration {
	delay := policy.backoff(attempt)
	if policy.RandomRange > 0 {
		delay += rand.N(policy.RandomRange)
	}
	return delay
}

// backoff is delay without the random part.
func (policy ReconnectPolicy) backoff(attempt int) time.Duration {
	delay := float64(policy.InitialDelay)
	for range attempt {
		if policy.Multiplier == 1 || delay >= float64(policy.MaxDelay) {
			break
		}
		delay *= policy.Multiplier
	}
	if delay >= float64(policy.MaxDelay) {
		return policy.MaxDelay
	}
	return time.Duration(delay)
}

// Config controls a Station. Zero values select the documented default;
// New rejects negative durations/limits.
type Config struct {
	URL             string // base CSMS endpoint; Station appends "/"+Identity
	Identity        string
	Version         protocol.Version
	BasicAuth       *BasicCredentials // nil = no Authorization header
	TLSConfig       *tls.Config       // nil = ws://; non-nil enables wss:// (set Certificates here for mTLS)
	ReconnectPolicy *ReconnectPolicy  // nil = do not auto-reconnect
	// CallTimeout bounds an outbound Call whose ctx has no deadline, and each
	// inbound handler invocation. Default: 30s.
	CallTimeout time.Duration
	// MaxPendingCalls bounds unfinished Calls, including those waiting their
	// turn; further ones fail with ErrTooManyPendingCalls. Default: 100.
	MaxPendingCalls int
	// MaxConcurrentHandlers bounds how many inbound handlers run at once.
	// Default: 16. With 1, messages are handled one at a time in the order
	// they arrived; with more, the order is not guaranteed.
	MaxConcurrentHandlers int
	// MaxQueuedHandlers bounds how many inbound CALLs may be admitted
	// (running or waiting for a free MaxConcurrentHandlers slot) at once.
	// Default: 4x MaxConcurrentHandlers, matching csms.Config.MaxQueuedHandlers.
	// Once full, a further inbound CALL gets an immediate CALLERROR
	// instead of an unbounded number of goroutines piling up waiting for a
	// slot.
	MaxQueuedHandlers int
	HandshakeTimeout  time.Duration // default 10s
	// WriteTimeout bounds how long a single WebSocket write (an outbound
	// Call's CALL frame, or an inbound CALL's CALLRESULT/CALLERROR
	// response) may take, matching csms.Config.WriteTimeout. Default: 10s.
	// Without this, a stalled write (e.g. the CSMS not reading) could block
	// indefinitely regardless of any context deadline the caller passed to
	// Call, since a context deadline alone does nothing to bound a
	// blocking WriteMessage call — this is the actual socket-level
	// deadline that does.
	WriteTimeout time.Duration
	// ReadLimit bounds the size in bytes of a single inbound WebSocket
	// message, matching csms.Config.ReadLimit. Default: 1MB. Without this,
	// a malicious or misbehaving CSMS sending an oversized message could
	// make the Station buffer an unbounded amount of memory reading it.
	ReadLimit int64
	// PingInterval makes the Station originate a WebSocket ping every
	// interval. Zero (the default) disables it, since a CSMS is normally
	// the side that pings — but a CSMS that does not ping, yet drops
	// connections it considers silent, needs the Station to keep the
	// connection warm itself. Unlike csms.Config.PingInterval, which
	// defaults to 30s, zero here means off so that enabling keepalive is
	// always the caller's explicit choice.
	//
	// Note this is a WebSocket-level ping, not an OCPP Heartbeat. A CSMS
	// enforcing an OCPP-level idle timeout (csms.Config.IdleTimeout is one
	// such implementation, and it deliberately does not count pongs as
	// activity) is only satisfied by an actual Heartbeat message, which is
	// application-owned: send it with station.Call on the interval the
	// BootNotification confirmation returned.
	PingInterval time.Duration
	// PongTimeout bounds how long the CSMS may stay completely silent
	// before the connection is treated as dead and closed with
	// ErrPongTimeout, which feeds ReconnectPolicy like any other
	// connection failure. Zero (the default) disables it, leaving reads
	// unbounded — a half-open peer then goes undetected until the OS TCP
	// stack notices, which can take many minutes.
	//
	// Any inbound frame resets it: a pong, an OCPP message, or a ping from
	// the CSMS. It therefore measures "the CSMS has gone quiet", not
	// "a pong specifically went missing", so it is usable on its own
	// against a CSMS that pings its clients or sends regular traffic.
	// Pairing it with PingInterval is what makes it reliable against a
	// CSMS that would otherwise send nothing for long stretches; when both
	// are set, PongTimeout must be greater than PingInterval so at least
	// one ping can be answered before the deadline expires.
	PongTimeout time.Duration
	// AllowConcurrentCalls lets Call send a CALL while an earlier one on the
	// same connection is unanswered. By default CALLs are sent one at a time,
	// as OCPP-J requires: a further Call waits until the earlier one is
	// answered or gives up, and that wait counts against its ctx deadline.
	// A handler that uses Call before returning its response can therefore
	// stall against a peer that does not answer an outstanding CALL until its
	// own is answered.
	AllowConcurrentCalls bool
	OnConnect            func(*Station)
	// OnDisconnect is called when a connection ends, with the reason:
	// ErrStopped after Stop, ErrReconnectRequested after Reconnect, Run's
	// ctx.Err() when ctx ends, and otherwise the error that broke it.
	OnDisconnect func(*Station, error)
	// OnCallResultError is called when an OCPP 2.1 CSMS reports with a
	// CALLRESULTERROR that it could not process a CALLRESULT this Station
	// sent. The message's ID is that of the original CALL. It runs like a
	// handler: concurrently with the read loop, within MaxConcurrentHandlers.
	OnCallResultError func(*Station, protocol.CallResultError)
	// OnFrame observes every WebSocket data message, inbound and outbound,
	// with its raw bytes, including inbound ones that fail to parse. It is
	// called synchronously on the path of that message: inbound before it is
	// processed, outbound just before it is written (so a request is always
	// observed before its response). It therefore adds to response times, and
	// anything slow, such as a database write, should be handed to another
	// goroutine. It may be called concurrently and must not use Call.
	OnFrame func(*Station, protocol.Frame)
	// IgnoreInvalidMessages keeps the connection open when a message is not
	// valid OCPP-J (broken JSON, invalid UTF-8, wrong shape), dropping just
	// that message. OCPP 2.x peers are told with an RpcFrameworkError
	// CALLERROR when the message could have been a CALL. By default such a
	// message closes the connection. Use OnFrame to see what was received.
	IgnoreInvalidMessages bool
	UniqueIDGenerator     func() string // default uuid.NewString
}

func (config Config) validate() error {
	if config.URL == "" {
		return fmt.Errorf("station: URL is required")
	}
	if config.Identity == "" {
		return fmt.Errorf("station: Identity is required")
	}
	if config.Version == "" {
		return fmt.Errorf("station: Version is required")
	}
	if !config.Version.Valid() {
		return fmt.Errorf("station: unsupported OCPP version %q", config.Version)
	}
	if config.CallTimeout < 0 {
		return fmt.Errorf("station: CallTimeout must not be negative")
	}
	if config.MaxPendingCalls < 0 {
		return fmt.Errorf("station: MaxPendingCalls must not be negative")
	}
	if config.MaxConcurrentHandlers < 0 {
		return fmt.Errorf("station: MaxConcurrentHandlers must not be negative")
	}
	if config.MaxQueuedHandlers < 0 {
		return fmt.Errorf("station: MaxQueuedHandlers must not be negative")
	}
	if config.HandshakeTimeout < 0 {
		return fmt.Errorf("station: HandshakeTimeout must not be negative")
	}
	if config.WriteTimeout < 0 {
		return fmt.Errorf("station: WriteTimeout must not be negative")
	}
	if config.ReadLimit < 0 {
		return fmt.Errorf("station: ReadLimit must not be negative")
	}
	if config.PingInterval < 0 {
		return fmt.Errorf("station: PingInterval must not be negative")
	}
	if config.PongTimeout < 0 {
		return fmt.Errorf("station: PongTimeout must not be negative")
	}
	// Mirrors csms.New's equivalent check: with a PongTimeout at or below
	// PingInterval, the deadline expires before the first ping it is
	// supposed to be waiting on could ever be answered, so the connection
	// would be torn down on a perfectly healthy CSMS.
	if config.PingInterval > 0 && config.PongTimeout > 0 && config.PongTimeout <= config.PingInterval {
		return fmt.Errorf("station: PongTimeout must be greater than PingInterval")
	}
	if config.ReconnectPolicy != nil {
		if config.ReconnectPolicy.InitialDelay < 0 || config.ReconnectPolicy.MaxDelay < 0 {
			return fmt.Errorf("station: ReconnectPolicy delays must not be negative")
		}
		if multiplier := config.ReconnectPolicy.Multiplier; math.IsNaN(multiplier) || math.IsInf(multiplier, 0) {
			return fmt.Errorf("station: ReconnectPolicy.Multiplier must not be NaN or infinite")
		}
	}
	return nil
}

type callOutcome struct {
	payload json.RawMessage
	err     error
}

// RemoteCallError is a CALLERROR returned by the CSMS in response to a
// Station-initiated Call.
type RemoteCallError = protocol.RemoteError

// CallError lets a Handle handler control the CALLERROR's code and
// description precisely, instead of the default "InternalError" wrapping
// any other returned error.
type CallError = protocol.HandlerError

// normalizeCallError makes a handler-returned *CallError's fields safe to
// encode as a wire CALLERROR before ever attempting to send it, mirroring
// how csms's handleCall validates/truncates a handler-returned CallError.
// Without this, a handler that returns an invalid code, an overlong
// description, or Details that isn't a JSON object makes protocol.Encode
// fail, and the CSMS would be left with no response at all.
func normalizeCallError(version protocol.Version, callError *CallError) protocol.CallError {
	code := callError.Code
	if !validCallErrorCode(version, code) {
		code = protocol.InternalError
	}
	value := callError.Details
	// A []byte holds JSON; json.Marshal would encode it as base64.
	if encoded, ok := value.([]byte); ok {
		value = json.RawMessage(encoded)
	}
	details := json.RawMessage(`{}`)
	if raw, err := json.Marshal(value); err == nil {
		var object map[string]json.RawMessage
		if json.Unmarshal(raw, &object) == nil && object != nil {
			details = raw
		}
	}
	return protocol.CallError{
		Code:        string(code),
		Description: truncateRunes(callError.Description, protocol.MaxErrorDescriptionLength),
		Details:     details,
	}
}

func validCallErrorCode(version protocol.Version, code protocol.ErrorCode) bool {
	switch code {
	case protocol.NotImplemented, protocol.NotSupported, protocol.InternalError, protocol.ProtocolError,
		protocol.SecurityError, protocol.PropertyConstraintViolation, protocol.TypeConstraintViolation, protocol.GenericError:
		return true
	}
	if version == protocol.OCPP16 {
		return code == protocol.FormationViolation || code == protocol.OccurenceConstraintViolation
	}
	return code == protocol.FormatViolation || code == protocol.OccurrenceConstraintViolation ||
		code == protocol.MessageTypeNotSupported || code == protocol.RpcFrameworkError
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

// stationConn is the state of one underlying WebSocket connection. A fresh
// stationConn replaces the old one on every reconnect; pending calls do not
// survive a reconnect, matching how csms.Session.closeWithError cancels
// pending calls on close. ctx is canceled when the connection closes, so
// inbound-CALL handlers (which run with ctx, not context.Background()) can
// observe disconnection instead of running indefinitely, matching how
// csms.Session runs handlers with its own session-scoped context.
type stationConn struct {
	conn         *websocket.Conn
	ctx          context.Context
	cancel       context.CancelFunc
	writeMu      sync.Mutex
	callSlot     chan struct{} // nil when concurrent CALLs are allowed
	onFrame      func(protocol.Frame)
	writeTimeout time.Duration
	pongTimeout  time.Duration
	pendingMu    sync.Mutex
	pending      map[string]chan callOutcome
	closed       chan struct{}
	closeOnce    sync.Once
	cause        error // why it was closed; read only after close returns
	handlerWG    sync.WaitGroup
	inFlight     atomic.Int32 // handlers admitted and not yet finished
	pingInterval time.Duration
	// lastHandler is closed when the most recently admitted handler finishes.
	// Only the read loop touches it.
	lastHandler chan struct{}
}

// newStationConn derives conn's ctx from parent (Run's ctx), not
// context.Background(): handler invocations should inherit any values the
// caller attached to Run's ctx, and observe the caller canceling Run
// directly rather than only through runConnection's watcher goroutine
// forcing the socket closed.
func newStationConn(parent context.Context, conn *websocket.Conn, writeTimeout, pongTimeout time.Duration) *stationConn {
	ctx, cancel := context.WithCancel(parent)
	c := &stationConn{
		conn: conn, ctx: ctx, cancel: cancel,
		writeTimeout: writeTimeout, pongTimeout: pongTimeout,
		pending: make(map[string]chan callOutcome), closed: make(chan struct{}),
	}
	if pongTimeout > 0 {
		// Ignored deliberately, matching how csms.Server arms its own first
		// read deadline: the only way this fails is an underlying
		// connection that is already broken, in which case readLoop's very
		// first ReadMessage fails with the same cause and Run handles it as
		// an ordinary connection failure. There is no separate recovery to
		// do here, and newStationConn has no error to return.
		_ = c.touchReadDeadline()
		conn.SetPongHandler(func(string) error { return c.touchReadDeadline() })
		// Overriding the ping handler replaces gorilla's default one, which
		// is what actually answers the CSMS's pings — so this has to send
		// the pong itself, or the CSMS would see the Station stop replying
		// the moment PongTimeout is enabled. Matching gorilla's default, a
		// closed connection or a temporary write failure is not treated as
		// fatal to the read loop.
		conn.SetPingHandler(func(data string) error {
			_ = c.touchReadDeadline()
			deadline := time.Now().Add(writeTimeout)
			if writeTimeout <= 0 {
				deadline = time.Now().Add(defaultWriteTimeout)
			}
			err := conn.WriteControl(websocket.PongMessage, []byte(data), deadline)
			if errors.Is(err, websocket.ErrCloseSent) {
				return nil
			}
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				return nil
			}
			return err
		})
	}
	return c
}

// touchReadDeadline pushes the read deadline out by a full pongTimeout,
// marking the CSMS as alive. Only ever called from the read goroutine —
// from readLoop itself, or from the ping/pong handlers gorilla invokes
// inside a read call — so it needs no synchronization with the writer.
func (c *stationConn) touchReadDeadline() error {
	if c.pongTimeout <= 0 {
		return nil
	}
	return c.conn.SetReadDeadline(time.Now().Add(c.pongTimeout))
}

// pingLoop originates a WebSocket ping every interval until the connection
// closes, mirroring csms.Session.pingLoop. A failed ping means the
// connection is gone, so it closes the connection, which unblocks readLoop
// and lets Run's reconnect logic take over.
func (c *stationConn) pingLoop(interval time.Duration) {
	if interval <= 0 {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			deadline := time.Now().Add(c.writeTimeout)
			if c.writeTimeout <= 0 {
				deadline = time.Now().Add(defaultWriteTimeout)
			}
			if err := c.conn.WriteControl(websocket.PingMessage, nil, deadline); err != nil {
				c.close(err)
				return
			}
		case <-c.closed:
			return
		}
	}
}

func (c *stationConn) close(cause error) {
	c.closeOnce.Do(func() {
		c.cause = cause
		close(c.closed)
		c.cancel()
		c.pendingMu.Lock()
		pending := c.pending
		c.pending = nil
		c.pendingMu.Unlock()
		for _, response := range pending {
			response <- callOutcome{err: cause}
		}
		c.sendCloseFrame(cause)
		_ = c.conn.Close()
	})
}

// closeFrameTimeout bounds the wait to write a close frame behind a stalled
// write. It is much shorter than the write timeout because Stop waits for it.
const closeFrameTimeout = time.Second

// sendCloseFrame tells the CSMS why the Station is ending the connection, so
// it can tell that apart from a broken link. Nothing is sent when the
// connection failed by itself. Best effort: the connection is closed whether
// or not the frame gets through.
func (c *stationConn) sendCloseFrame(cause error) {
	var code int
	var reason string
	switch {
	case errors.Is(cause, ErrStopped), errors.Is(cause, context.Canceled), errors.Is(cause, context.DeadlineExceeded):
		code, reason = websocket.CloseNormalClosure, "station stopped"
	case errors.Is(cause, ErrReconnectRequested):
		code, reason = websocket.CloseNormalClosure, "reconnecting"
	case errors.Is(cause, protocol.ErrInvalidMessage):
		code, reason = websocket.CloseProtocolError, "invalid OCPP message"
	default:
		return
	}
	timeout := closeFrameTimeout
	if c.writeTimeout > 0 && c.writeTimeout < timeout {
		timeout = c.writeTimeout
	}
	_ = c.conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(timeout))
}

// waitHandlers blocks until every dispatch-spawned handler goroutine for
// this connection has exited, or ctx expires first — mirroring
// csms.Session.waitHandlers.
func (c *stationConn) waitHandlers(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		c.handlerWG.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *stationConn) registerCall(id string, maxPending int) (<-chan callOutcome, error) {
	c.pendingMu.Lock()
	defer c.pendingMu.Unlock()
	select {
	case <-c.closed:
		return nil, ErrNotConnected
	default:
	}
	if maxPending > 0 && len(c.pending) >= maxPending {
		return nil, ErrTooManyPendingCalls
	}
	if _, exists := c.pending[id]; exists {
		return nil, fmt.Errorf("%w %q", ErrDuplicateUniqueID, id)
	}
	response := make(chan callOutcome, 1)
	c.pending[id] = response
	return response, nil
}

func (c *stationConn) unregisterCall(id string) {
	c.pendingMu.Lock()
	if c.pending != nil {
		delete(c.pending, id)
	}
	c.pendingMu.Unlock()
}

// acquireCallSlot waits for this connection's turn to have a CALL in flight,
// mirroring csms.Session.acquireCallSlot.
func (c *stationConn) acquireCallSlot(ctx context.Context) (func(), error) {
	if c.callSlot == nil {
		return func() {}, nil
	}
	select {
	case c.callSlot <- struct{}{}:
		return func() { <-c.callSlot }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("station: waiting for the previous CALL: %w", ctx.Err())
	case <-c.closed:
		return nil, ErrNotConnected
	}
}

func (c *stationConn) resolve(message protocol.Message) {
	c.pendingMu.Lock()
	var response chan callOutcome
	var ok bool
	if c.pending != nil {
		response, ok = c.pending[message.UniqueID()]
		if ok {
			delete(c.pending, message.UniqueID())
		}
	}
	c.pendingMu.Unlock()
	if !ok {
		return
	}
	switch value := message.(type) {
	case protocol.CallResult:
		response <- callOutcome{payload: value.Payload}
	case protocol.CallError:
		response <- callOutcome{err: &RemoteCallError{Code: protocol.ErrorCode(value.Code), Description: value.Description, Details: value.Details}}
	default:
		response <- callOutcome{err: fmt.Errorf("station: unexpected response type %d", message.Type())}
	}
}

func (c *stationConn) observeFrame(direction protocol.FrameDirection, data []byte) {
	if c.onFrame != nil {
		c.onFrame(protocol.Frame{Direction: direction, Data: data})
	}
}

// send writes message to the wire, bounding the actual WriteMessage call
// via SetWriteDeadline (ctx's deadline if it has one and it's sooner, else
// c.writeTimeout) — matching csms.Session.send. A context deadline alone
// does nothing to bound a blocking WriteMessage call; this is the real
// socket-level deadline that does, so a stalled write (e.g. the CSMS not
// reading) can't block ctx's caller indefinitely regardless of what
// deadline ctx carries.
func (c *stationConn) send(ctx context.Context, message protocol.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := protocol.Encode(message)
	if err != nil {
		return err
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-c.closed:
		return ErrNotConnected
	default:
	}
	// Before the deadline is set, so a slow hook does not eat into it.
	c.observeFrame(protocol.FrameOutbound, data)
	deadline, hasDeadline := ctx.Deadline()
	// The hook may have used up the time ctx had left. Writing with a deadline
	// already past would time out, and a timed-out write is permanent.
	if hasDeadline && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	// Whether the deadline actually handed to the socket is ctx's own, which
	// decides how to report a timeout from it below.
	deadlineFromCtx := hasDeadline
	if c.writeTimeout > 0 {
		configured := time.Now().Add(c.writeTimeout)
		if !hasDeadline || configured.Before(deadline) {
			deadline, hasDeadline = configured, true
			deadlineFromCtx = false
		}
	}
	if hasDeadline {
		if err := c.conn.SetWriteDeadline(deadline); err != nil {
			return err
		}
	} else {
		_ = c.conn.SetWriteDeadline(time.Time{})
	}
	if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
		// Mirrors csms.Session.send: a deadline taken from ctx expiring
		// mid-write surfaces as a plain net timeout, so report the
		// context's own error and keep the transport detail in the message.
		// Without this, a caller's errors.Is(err, context.DeadlineExceeded)
		// is false for exactly their own deadline expiring.
		result := ctxWriteError(ctx, deadlineFromCtx, err)
		// gorilla/websocket fails every write after a failed one, so close the
		// connection and let ReconnectPolicy replace it.
		c.close(fmt.Errorf("%w: write failed: %v", ErrNotConnected, err))
		return result
	}
	return nil
}

// ctxWriteError maps a failed write back onto the caller's context when the
// context is what ended it.
//
// Checking ctx.Err() alone is not enough. When the socket deadline was taken
// from ctx, both it and ctx's own timer are armed for the same instant, and
// the socket routinely wins the race by microseconds — so ctx.Err() is still
// nil at the moment WriteMessage reports "i/o timeout", even though that
// timeout *is* the caller's deadline expiring. deadlineFromCtx records that
// the deadline in play came from ctx, which makes a timeout from it
// unambiguously attributable to the caller's deadline.
func ctxWriteError(ctx context.Context, deadlineFromCtx bool, err error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("%w: %v", ctxErr, err)
	}
	var netErr net.Error
	if deadlineFromCtx && errors.As(err, &netErr) && netErr.Timeout() {
		return fmt.Errorf("%w: %v", context.DeadlineExceeded, err)
	}
	return err
}

// Station is a long-lived, reconnecting OCPP-J Charging Station client.
// Construct with New, then drive its connect/reconnect loop with Run
// (typically in its own goroutine). Handlers registered via Handle survive
// reconnects and restarts; pending outbound Calls do not. The URL,
// credentials, TLS configuration and keepalive can be changed with the Set
// methods; everything else in Config is fixed.
type Station struct {
	config       Config
	uniqueIDGen  func() string
	writeTimeout time.Duration
	readLimit    int64
	settingsMu   sync.Mutex
	settings     dialSettings
	handlersMu   sync.RWMutex
	handlers     map[string]func(context.Context, json.RawMessage) (json.RawMessage, error)
	handlerSlots chan struct{}
	pendingSlots chan struct{}
	connMu       sync.RWMutex
	conn         *stationConn
	state        atomic.Uint32

	runMu  sync.Mutex
	stopCh chan struct{} // closed by Stop; replaced by Reset
	active *activeRun    // nil unless Run is in progress

	reconnectRequests atomic.Uint64
	wake              chan struct{} // ends a retry delay early
}

// New validates config and returns an unconnected Station. Call Run to
// start connecting.
func New(config Config) (*Station, error) {
	if err := config.validate(); err != nil {
		return nil, err
	}
	generator := config.UniqueIDGenerator
	if generator == nil {
		generator = uuid.NewString
	}
	maxConcurrentHandlers := config.MaxConcurrentHandlers
	if maxConcurrentHandlers == 0 {
		maxConcurrentHandlers = defaultMaxConcurrentHandlers
	}
	maxQueuedHandlers := config.MaxQueuedHandlers
	if maxQueuedHandlers == 0 {
		maxQueuedHandlers = 4 * maxConcurrentHandlers
	}
	writeTimeout := config.WriteTimeout
	if writeTimeout == 0 {
		writeTimeout = defaultWriteTimeout
	}
	readLimit := config.ReadLimit
	if readLimit == 0 {
		readLimit = defaultReadLimit
	}
	if config.CallTimeout == 0 {
		config.CallTimeout = defaultCallTimeout
	}
	if config.MaxPendingCalls == 0 {
		config.MaxPendingCalls = defaultMaxPendingCalls
	}
	if config.HandshakeTimeout == 0 {
		config.HandshakeTimeout = defaultHandshakeTimeout
	}
	if config.ReconnectPolicy != nil {
		// A copy, so the caller's struct is neither modified nor read later.
		policy := config.ReconnectPolicy.withDefaults()
		config.ReconnectPolicy = &policy
	}
	return &Station{
		config:       config,
		uniqueIDGen:  generator,
		writeTimeout: writeTimeout,
		readLimit:    readLimit,
		settings: dialSettings{
			url: config.URL, basicAuth: config.BasicAuth, tlsConfig: config.TLSConfig,
			pingInterval: config.PingInterval, pongTimeout: config.PongTimeout,
		},
		handlers:     make(map[string]func(context.Context, json.RawMessage) (json.RawMessage, error)),
		handlerSlots: make(chan struct{}, maxConcurrentHandlers),
		pendingSlots: make(chan struct{}, maxQueuedHandlers),
		stopCh:       make(chan struct{}),
		wake:         make(chan struct{}, 1),
	}, nil
}

func (s *Station) Identity() string          { return s.config.Identity }
func (s *Station) Version() protocol.Version { return s.config.Version }
func (s *Station) State() ConnectionState    { return ConnectionState(s.state.Load()) }

func (s *Station) setState(state ConnectionState) { s.state.Store(uint32(state)) }

func (s *Station) currentConn() (*stationConn, error) {
	s.connMu.RLock()
	conn := s.conn
	s.connMu.RUnlock()
	if conn == nil {
		return nil, ErrNotConnected
	}
	return conn, nil
}

func (s *Station) setConn(conn *stationConn) {
	s.connMu.Lock()
	s.conn = conn
	s.connMu.Unlock()
}

// callOnConnect isolates a panicking OnConnect from the rest of Run's loop.
// Without this, a panic here has nowhere to be recovered (Run is typically
// launched by the caller as `go st.Run(ctx)`, and recover only works within
// the panicking goroutine's own call stack) and crashes the whole process,
// not just this Station — worse than merely leaving state stuck at
// Connected, since setState(Connected) above has already run and nothing
// downstream would otherwise get a chance to correct it.
func (s *Station) callOnConnect() {
	if s.config.OnConnect == nil {
		return
	}
	defer func() { _ = recover() }()
	s.config.OnConnect(s)
}

// callOnDisconnect mirrors callOnConnect for the disconnect hook.
func (s *Station) callOnDisconnect(cause error) {
	if s.config.OnDisconnect == nil {
		return
	}
	defer func() { _ = recover() }()
	s.config.OnDisconnect(s, cause)
}

// Run dials and, if config.ReconnectPolicy is set, keeps reconnecting with
// backoff until ctx is canceled or Stop is called. It blocks; run it in its
// own goroutine, one at a time per Station. Returns ctx.Err(), ErrStopped,
// ErrAlreadyRunning, or the terminal dial/connection error (only when
// ReconnectPolicy is nil).
//
// A new Run may be started while the previous one is ending, for example from
// OnDisconnect with `go`; it waits for the previous one to return.
func (s *Station) Run(ctx context.Context) error {
	run, end, err := s.beginRun(ctx)
	if err != nil {
		return err
	}
	defer end()
	stop := run.stop
	for attempt := 0; ; {
		if stopped, err := stoppedOrDone(ctx, stop); stopped {
			return err
		}

		select {
		case <-s.wake:
		default:
		}
		// A Reconnect after this point wants a connection newer than the one
		// about to be made.
		requests := s.reconnectRequests.Load()
		s.setFinal(run, nil)
		reconnectRequested := func() bool { return s.reconnectRequests.Load() != requests }

		// attemptErr ends up holding whichever error this attempt
		// terminated with — the dial error if dial itself failed, or the
		// read-loop error if a connection was briefly established and then
		// dropped — so the shared "reconnect or return" logic below only
		// needs to look at one variable regardless of which happened.
		s.setState(Connecting)
		conn, attemptErr := s.dial(ctx, stop)
		if attemptErr == nil {
			attempt = 0
			s.setConn(conn)
			s.setState(Connected)
			if reconnectRequested() {
				go retire(conn)
			}
			// Start the read loop before OnConnect. A connection hook commonly
			// sends BootNotification synchronously; its CALLRESULT can only be
			// resolved while the read loop is running.
			connectionResult := make(chan error, 1)
			go func() { connectionResult <- s.runConnection(ctx, stop, conn) }()
			s.callOnConnect()

			attemptErr = <-connectionResult
			conn.close(attemptErr)
			// If the Station closed it itself, attemptErr is only the read
			// failing afterwards; report why it was closed.
			if errors.Is(conn.cause, ErrReconnectRequested) || errors.Is(conn.cause, ErrStopped) ||
				ctx.Err() != nil && errors.Is(conn.cause, ctx.Err()) {
				attemptErr = conn.cause
			}
			graceCtx, graceCancel := context.WithTimeout(context.Background(), disconnectHandlerGrace)
			_ = conn.waitHandlers(graceCtx)
			graceCancel()
			s.setConn(nil)
			s.setState(Disconnected)
			if s.config.ReconnectPolicy == nil {
				s.setFinal(run, &requests)
			}
			s.callOnDisconnect(attemptErr)
		} else {
			s.setState(Disconnected)
		}
		// Also after a failed dial: Stop or ctx interrupting it surfaces as a
		// network error, which is not what ended Run.
		if stopped, err := stoppedOrDone(ctx, stop); stopped {
			return err
		}

		if !reconnectRequested() {
			if s.config.ReconnectPolicy == nil {
				return attemptErr
			}
			if err := s.wait(ctx, stop, s.config.ReconnectPolicy.delay(attempt)); err != nil {
				return err
			}
		}
		if reconnectRequested() {
			attempt = 0
		} else {
			attempt++
		}
	}
}

func stoppedOrDone(ctx context.Context, stop <-chan struct{}) (bool, error) {
	select {
	case <-ctx.Done():
		return true, ctx.Err()
	case <-stop:
		return true, ErrStopped
	default:
		return false, nil
	}
}

// wait blocks for delay or until Reconnect is called, or returns early with
// the reason if ctx is canceled or Stop is called first. A nil return means
// the caller should proceed with another attempt.
func (s *Station) wait(ctx context.Context, stop <-chan struct{}, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-s.wake:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-stop:
		return ErrStopped
	}
}

// dial connects to the CSMS. Stop()/ctx cancellation must interrupt an
// in-flight handshake without waiting for Config.HandshakeTimeout — but gorilla/websocket's DialContext
// only converts ctx into a socket deadline when ctx.Deadline() is set; a
// plain context.WithCancel has no effect on an already-blocked handshake
// read. So dial captures the raw net.Conn as soon as the TCP connection is
// established (via Dialer.NetDialContext) and force-closes it directly if
// ctx/stop fires first, the same "close to unblock a blocked read"
// technique runConnection's watcher goroutine uses post-connection.
func (s *Station) dial(ctx context.Context, stop <-chan struct{}) (*stationConn, error) {
	settings := s.currentSettings()
	var mu sync.Mutex
	var rawConn net.Conn
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
		case <-stop:
		case <-done:
			return
		}
		mu.Lock()
		if rawConn != nil {
			_ = rawConn.Close()
		}
		mu.Unlock()
	}()

	dialer := websocket.Dialer{
		Subprotocols:     []string{string(s.config.Version)},
		HandshakeTimeout: s.config.HandshakeTimeout,
		TLSClientConfig:  settings.tlsConfig,
		NetDialContext: func(dialCtx context.Context, network, addr string) (net.Conn, error) {
			conn, err := (&net.Dialer{}).DialContext(dialCtx, network, addr)
			if err != nil {
				return nil, err
			}
			mu.Lock()
			rawConn = conn
			mu.Unlock()
			return conn, nil
		},
	}
	header := http.Header{}
	if settings.basicAuth != nil {
		request := &http.Request{Header: header}
		request.SetBasicAuth(settings.basicAuth.Username, settings.basicAuth.Password)
	}
	target := strings.TrimSuffix(settings.url, "/") + "/" + url.PathEscape(s.config.Identity)
	conn, _, err := dialer.DialContext(ctx, target, header)
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(s.readLimit)
	connection := newStationConn(ctx, conn, s.writeTimeout, settings.pongTimeout)
	connection.pingInterval = settings.pingInterval
	if onFrame := s.config.OnFrame; onFrame != nil {
		connection.onFrame = func(frame protocol.Frame) {
			defer func() { _ = recover() }()
			onFrame(s, frame)
		}
	}
	if !s.config.AllowConcurrentCalls {
		connection.callSlot = make(chan struct{}, 1)
	}
	return connection, nil
}

// runConnection runs the read loop until it exits on its own (connection
// error) or ctx/Stop fires, in which case it forces conn closed so the
// blocking ReadMessage call in readLoop unblocks. Returns the read loop's
// error; callers should still check ctx/stop afterward, since a forced
// close surfaces as a generic network error here, not ctx.Err().
func (s *Station) runConnection(ctx context.Context, stop <-chan struct{}, conn *stationConn) (err error) {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			conn.close(ctx.Err())
		case <-stop:
			conn.close(ErrStopped)
		case <-done:
		}
	}()
	defer close(done)
	// Tied to this connection, not to the Station: pingLoop exits when the
	// connection closes, and the next reconnect starts a fresh one.
	go conn.pingLoop(conn.pingInterval)
	// Run is typically launched by the caller as `go st.Run(ctx)`, with no
	// recover of its own anywhere up that goroutine's stack — an
	// unrecovered panic in readLoop (ReadMessage, Decode, ...) would crash
	// the whole process instead of just ending this one connection.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("station: read loop panicked: %v", r)
		}
	}()
	err = s.readLoop(conn)
	return
}

func (s *Station) readLoop(conn *stationConn) error {
	for {
		messageType, data, err := conn.conn.ReadMessage()
		if err != nil {
			// With PongTimeout enabled, an expired read deadline surfaces
			// here as an ordinary net timeout. Naming it ErrPongTimeout
			// (matching csms.Server.readLoop) lets OnDisconnect tell "the
			// CSMS went silent" apart from a socket the CSMS actively
			// closed, which are very different things to alert on.
			var netErr net.Error
			if conn.pongTimeout > 0 && errors.As(err, &netErr) && netErr.Timeout() {
				return fmt.Errorf("%w: %v", ErrPongTimeout, err)
			}
			return err
		}
		if err := conn.touchReadDeadline(); err != nil {
			return err
		}
		conn.observeFrame(protocol.FrameInbound, data)
		if messageType != websocket.TextMessage {
			return fmt.Errorf("OCPP only accepts WebSocket text messages")
		}
		message, err := protocol.DecodeVersion(s.config.Version, data)
		if err != nil {
			// OCPP-J requires ignoring a message type the receiver does not
			// know, mirroring csms.Server. OCPP 2.x can also say so with a
			// CALLERROR; 1.6 has no error code for it.
			var unsupported *protocol.UnsupportedMessageTypeError
			if errors.As(err, &unsupported) {
				if s.config.Version != protocol.OCPP16 {
					_ = conn.send(conn.ctx, protocol.CallError{
						ID: unsupported.ID, Code: "MessageTypeNotSupported",
						Description: "message type is not supported", Details: json.RawMessage(`{}`),
					})
				}
				continue
			}
			if s.config.IgnoreInvalidMessages {
				if reply, ok := rpcerror.ForInvalidMessage(s.config.Version, data); ok {
					_ = conn.send(conn.ctx, reply)
				}
				continue
			}
			// Anything else (malformed JSON, wrong array shape, invalid
			// UTF-8, ...) is a framing failure that closes the connection,
			// matching csms.Server's read loop.
			return err
		}
		switch value := message.(type) {
		case protocol.CallResult, protocol.CallError:
			conn.resolve(message)
		case protocol.Call:
			s.dispatch(conn, value)
		case protocol.CallResultError:
			s.dispatchCallResultError(conn, value)
		}
	}
}

// dispatchCallResultError runs Config.OnCallResultError off the read loop, so
// the callback may itself use Call. It is dropped if the handler queue is
// full.
func (s *Station) dispatchCallResultError(conn *stationConn, message protocol.CallResultError) {
	if s.config.OnCallResultError == nil {
		return
	}
	select {
	case s.pendingSlots <- struct{}{}:
	default:
		return
	}
	previous, finished := s.nextInOrder(conn)
	conn.handlerWG.Add(1)
	conn.inFlight.Add(1)
	go func() {
		defer conn.handlerWG.Done()
		defer conn.inFlight.Add(-1)
		defer func() { <-s.pendingSlots }()
		defer endTurn(finished)
		waitTurn(previous)
		select {
		case s.handlerSlots <- struct{}{}:
		case <-conn.closed:
			return
		}
		// A slot can free up and the connection end at the same moment, in
		// which case select picks either. A closed connection's messages are
		// dropped.
		if conn.ctx.Err() != nil {
			<-s.handlerSlots
			return
		}
		defer func() {
			_ = recover()
			<-s.handlerSlots
		}()
		s.config.OnCallResultError(s, message)
	}()
}

// nextInOrder, with a single handler slot, returns the channel the next
// handler must wait on (nil if none) and the one it must close when done, so
// messages are handled in arrival order, mirroring
// csms.Session.startHandler. Both are nil with more slots.
func (s *Station) nextInOrder(conn *stationConn) (previous, finished chan struct{}) {
	if cap(s.handlerSlots) != 1 {
		return nil, nil
	}
	previous, finished = conn.lastHandler, make(chan struct{})
	conn.lastHandler = finished
	return previous, finished
}

// waitTurn blocks until previous, if any, is closed.
func waitTurn(previous chan struct{}) {
	if previous != nil {
		<-previous
	}
}

// endTurn closes finished, if any.
func endTurn(finished chan struct{}) {
	if finished != nil {
		close(finished)
	}
}

// dispatch admits and runs a registered handler for an inbound CALL. Like
// csms.Session.startHandler, admission (the pendingSlots check just below)
// never blocks and only bounds how many CALLs may be running or waiting
// for a free Config.MaxConcurrentHandlers slot at once
// (Config.MaxQueuedHandlers) — dispatch itself must never block, since
// this is the Station's one and only connection, and its read loop also
// resolves this same connection's outbound Call responses (conn.resolve).
// Blocking here on handler-slot availability would let a burst of inbound
// CALLs starve/spuriously time out unrelated pending outbound Calls queued
// behind them in the same byte stream. A panicking handler is recovered
// and reported as an InternalError CALLERROR instead of crashing the
// Station, matching csms.Server's handleCall panic recovery.
func (s *Station) dispatch(conn *stationConn, call protocol.Call) {
	s.handlersMu.RLock()
	handler, ok := s.handlers[call.Action]
	s.handlersMu.RUnlock()
	if !ok {
		_ = conn.send(conn.ctx, protocol.CallError{
			ID: call.ID, Code: "NotImplemented",
			Description: "no station handler registered for " + call.Action, Details: json.RawMessage(`{}`),
		})
		return
	}
	select {
	case s.pendingSlots <- struct{}{}:
	default:
		// Every pendingSlots slot is already running or waiting for a free
		// handlerSlots slot: reject this one immediately instead of
		// piling up an unbounded number of goroutines (each holding its
		// own stack and the CALL's payload) waiting behind them.
		_ = conn.send(conn.ctx, protocol.CallError{
			ID: call.ID, Code: "GenericError",
			Description: "too many pending calls", Details: json.RawMessage(`{}`),
		})
		return
	}
	previous, finished := s.nextInOrder(conn)
	conn.handlerWG.Add(1)
	conn.inFlight.Add(1)
	go func() {
		defer conn.handlerWG.Done()
		defer conn.inFlight.Add(-1)
		defer func() { <-s.pendingSlots }()
		defer endTurn(finished)
		waitTurn(previous)
		select {
		case s.handlerSlots <- struct{}{}:
		case <-conn.closed:
			return
		}
		// A slot can free up and the connection end at the same moment, in
		// which case select picks either. A closed connection's messages are
		// dropped.
		if conn.ctx.Err() != nil {
			<-s.handlerSlots
			return
		}
		// A per-call bound, not just conn.ctx directly: conn.ctx only ends
		// when the whole connection does, so without this a handler that
		// never returns permanently occupies its handlerSlots slot,
		// matching why csms.Session.startHandler bounds its own handler
		// invocations by Config.CallTimeout instead of only the session's
		// ctx. This ctx also covers the response sends below (not just the
		// handler call), matching csms.Server.handleCall's own scoping.
		ctx := conn.ctx
		if s.config.CallTimeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(conn.ctx, s.config.CallTimeout)
			defer cancel()
		}
		// Recover before releasing the slot: a single closure makes that
		// order explicit in the code instead of relying on two separate
		// defers' LIFO registration order, which would silently keep
		// working even if someone later reordered the two statements.
		defer func() {
			if recover() != nil {
				_ = conn.send(ctx, protocol.CallError{ID: call.ID, Code: "InternalError", Description: "internal error", Details: json.RawMessage(`{}`)})
			}
			<-s.handlerSlots
		}()
		payload, err := handler(ctx, call.Payload)
		if err != nil {
			var callErr *CallError
			if errors.As(err, &callErr) {
				response := normalizeCallError(s.config.Version, callErr)
				response.ID = call.ID
				_ = conn.send(ctx, response)
				return
			}
			// A plain (non-*CallError) handler error is never sent as-is:
			// its Error() string is application-internal detail (DB
			// errors, file paths, internal hostnames, ...) with no reason
			// to cross the wire to the CSMS, matching how csms's handleCall
			// normalizes an unrecognized handler error to a fixed
			// "internal error" instead of relaying err.Error(). A handler
			// that wants to disclose a specific code/description to the
			// CSMS should return *CallError, not rely on this fallback.
			_ = conn.send(ctx, protocol.CallError{ID: call.ID, Code: "InternalError", Description: "internal error", Details: json.RawMessage(`{}`)})
			return
		}
		_ = conn.send(ctx, protocol.CallResult{ID: call.ID, Payload: payload})
	}()
}

func (s *Station) handle(action string, handler func(context.Context, json.RawMessage) (json.RawMessage, error)) error {
	s.handlersMu.Lock()
	defer s.handlersMu.Unlock()
	if _, exists := s.handlers[action]; exists {
		return fmt.Errorf("%w: %q", ErrHandlerAlreadyRegistered, action)
	}
	s.handlers[action] = handler
	return nil
}

// isNilType reports whether value is a nil interface or a nil pointer,
// mirroring csms's typed_handler.go isNilType — Handle's type parameters
// must be non-pointer generated payload types, not pointers to them.
func isNilType[T any](value T) bool {
	typeOf := reflect.TypeOf(value)
	return typeOf == nil || typeOf.Kind() == reflect.Pointer
}

// generateUniqueID recovers from a panicking generator and validates the
// resulting ID's length, mirroring csms/call.go's generateUniqueID.
func generateUniqueID(generator func() string) (id string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			id = ""
			err = fmt.Errorf("%w: generator panic: %v", ErrUniqueIDGeneration, recovered)
		}
	}()
	if generator == nil {
		return "", fmt.Errorf("%w: generator is nil", ErrUniqueIDGeneration)
	}
	id = generator()
	if length := utf8.RuneCountInString(id); length == 0 || length > protocol.MaxUniqueIDLength {
		return "", fmt.Errorf("%w: ID must contain 1 to %d characters", ErrUniqueIDGeneration, protocol.MaxUniqueIDLength)
	}
	return id, nil
}
