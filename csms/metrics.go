package csms

import (
	"context"
	"sync"
	"time"

	"github.com/seanlee0923/ocpp/protocol"
)

type MetricEventType uint8

const (
	// MetricSessionConnected is recorded as early as possible in the
	// connection lifecycle, before the read loop starts and before
	// Config.OnConnect runs. It is still not guaranteed to be the first
	// event Metrics.Record observes for a session: dispatch is async and
	// unordered (see the Metrics doc comment), so a Metrics implementation
	// must not assume Connected always precedes every other event for the
	// same identity.
	MetricSessionConnected MetricEventType = iota + 1
	// MetricSessionDisconnected carries Duration equal to the session's
	// total lifetime (time since connect).
	MetricSessionDisconnected
	MetricCallReceived
	// MetricCallCompleted carries Duration for validation, handler
	// execution, and the CALLRESULT write.
	MetricCallCompleted
	// MetricCallRejected carries Duration and ErrorCode.
	MetricCallRejected
	MetricSendReceived
	MetricSendCompleted
	MetricSendDropped
	// MetricOutboundCallRejected fires when Call is rejected before a CALL
	// frame is ever sent because MaxPendingCalls was reached. Duration is
	// always zero.
	MetricOutboundCallRejected
	// MetricOutboundCallSent fires once the CALL frame has been written.
	// Duration is always zero.
	MetricOutboundCallSent
	// MetricOutboundCallCompleted carries Duration measured from just after
	// the call was admitted into the pending-call table (i.e. it includes
	// waiting for earlier calls and CALL marshal/write time, not strictly the interval after
	// MetricOutboundCallSent) to a valid CALLRESULT.
	MetricOutboundCallCompleted
	// MetricOutboundCallFailed covers a remote CALLERROR, an undecodable or
	// invalid confirmation, a transport write failure unrelated to context
	// cancellation, and the session closing while the call was pending.
	// ErrorCode is set only for a remote CALLERROR. Note: this also fires
	// for every pending call during an ordinary graceful Server.Shutdown
	// (the session closes with ErrServerShutdown), which is expected and
	// not a regression.
	MetricOutboundCallFailed
	// MetricOutboundCallTimeout fires when the call's context deadline
	// expires, including when that deadline has already passed at the
	// moment the CALL frame is written. It cannot distinguish
	// Config.CallTimeout from a deadline the caller supplied on its own
	// context.
	MetricOutboundCallTimeout
	// MetricOutboundCallCanceled fires when the caller's context is canceled
	// while the call is pending. If that context is tied to Session.Context(),
	// the session closing is reported here too, not as
	// MetricOutboundCallFailed.
	MetricOutboundCallCanceled
)

// MetricEvent describes one measurable protocol event. Unlike LogRecord, it
// is not meant for human-readable diagnostics: it carries Duration for
// latency observation and has no free-form reason text, so implementations
// can use Type/Action/Version/ErrorCode directly as low-cardinality metric
// labels. Identity is deliberately not in that list — see its own comment.
type MetricEvent struct {
	Type MetricEventType
	// Identity is the charging station's identity. Avoid using it as a metric
	// label in a large deployment: every station creates its own time series.
	// See examples/prometheus-hook.
	Identity    string
	Version     protocol.Version
	MessageType protocol.MessageTypeID
	Action      string
	Duration    time.Duration
	ErrorCode   ErrorCode
}

// Metrics receives MetricEvent notifications for connection, CALL, and SEND
// lifecycle events.
//
// Record is called from a pool of workers, so it must be safe for concurrent
// use and events may arrive out of order. It never delays the protocol
// server: if the queue of pending events is full, further events are
// dropped. Record should only aggregate, without per-event I/O, and must
// return: one that blocks forever ties up its worker.
//
// The context is always context.Background(), because the contexts behind
// events such as a timeout or shutdown are already canceled.
type Metrics interface {
	Record(context.Context, MetricEvent)
}

type MetricsFunc func(context.Context, MetricEvent)

func (f MetricsFunc) Record(ctx context.Context, event MetricEvent) { f(ctx, event) }

// maxConcurrentMetricDispatch is the capacity of a Server's metric queue,
// shared by all its sessions. Events beyond it are dropped, which bounds
// memory if Record is slow or stuck.
const maxConcurrentMetricDispatch = 1024

// metricDispatchWorkers is how many goroutines drain a Server's metric queue.
const metricDispatchWorkers = 32

// startMetricDispatch starts the workers that pass queued events to
// metrics.Record until stop is closed, tracking them in wg. queue is never
// closed, because recordMetric may still be sending to it.
func startMetricDispatch(queue chan MetricEvent, stop <-chan struct{}, wg *sync.WaitGroup, metrics Metrics) {
	for range metricDispatchWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case event := <-queue:
					func() {
						// A diagnostic hook must not be able to take down
						// the protocol server.
						defer func() { _ = recover() }()
						metrics.Record(context.Background(), event)
					}()
				case <-stop:
					return
				}
			}
		}()
	}
}

// recordMetric queues event for the metric workers without blocking,
// dropping it if the queue is full. It is a method of Session because Call
// has no Server.
func (s *Session) recordMetric(event MetricEvent) {
	if s.metricQueue == nil {
		return
	}
	select {
	case s.metricQueue <- event:
	default:
		// The queue is full — every dispatch worker is busy long enough
		// that maxConcurrentMetricDispatch events are already pending;
		// drop this one rather than block or grow the queue unboundedly.
	}
}
