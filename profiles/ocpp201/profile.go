// Package ocpp201 implements the server-side OCPP 2.0.1 Core registration flow.
package ocpp201

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v201"
)

// ErrNotBooted is returned by outbound calls on a session whose registration
// is Pending or Rejected.
var ErrNotBooted = errors.New("OCPP 2.0.1 session registration is not accepted")

type RegistrationState uint32

const (
	RegistrationUnknown RegistrationState = iota
	RegistrationAccepted
	RegistrationPending
	RegistrationRejected
)

// RegistrationRestorer returns the registration state of a session that has
// not sent a BootNotification. See Profile.SetRegistrationRestorer.
type RegistrationRestorer func(context.Context, *csms.Session) (RegistrationState, error)

type BootNotificationHandler func(context.Context, *csms.Session, v201.BootNotificationRequest) (v201.BootNotificationConfirmation, error)
type HeartbeatHandler func(context.Context, *csms.Session, v201.HeartbeatRequest) (v201.HeartbeatConfirmation, error)
type StatusNotificationHandler func(context.Context, *csms.Session, v201.StatusNotificationRequest) (v201.StatusNotificationConfirmation, error)
type AuthorizeHandler func(context.Context, *csms.Session, v201.AuthorizeRequest) (v201.AuthorizeConfirmation, error)
type TransactionEventHandler func(context.Context, *csms.Session, v201.TransactionEventRequest) (v201.TransactionEventConfirmation, error)
type MeterValuesHandler func(context.Context, *csms.Session, v201.MeterValuesRequest) (v201.MeterValuesConfirmation, error)
type NotifyReportHandler func(context.Context, *csms.Session, v201.NotifyReportRequest) (v201.NotifyReportConfirmation, error)

type sessionState struct {
	registration atomic.Uint32
	// restoreMu makes simultaneous messages wait for one restorer call.
	restoreMu sync.Mutex
	restored  bool // guarded by restoreMu
}

type Profile struct {
	router   *csms.Router
	states   sync.Map // map[*csms.Session]*sessionState
	restorer atomic.Pointer[RegistrationRestorer]
}

// SetRegistrationRestorer supplies the registration state of sessions that
// have not sent a BootNotification, typically from what the application
// stored when the Charging Station last booted.
//
// A Charging Station that reconnects does not send BootNotification again
// (OCPP-J "Reconnecting"), so by default the profile does not know its state
// and lets its messages through; it only blocks a session it has itself
// answered with Pending or Rejected. With a restorer, return
// RegistrationRejected for a Charging Station that must boot first, or
// RegistrationUnknown to let it through.
//
// restore is called at most once per session, unless it returns an error, in
// which case the message is refused and the next one asks again. It may be
// called concurrently for different sessions.
func (profile *Profile) SetRegistrationRestorer(restore RegistrationRestorer) {
	if restore == nil {
		profile.restorer.Store(nil)
		return
	}
	profile.restorer.Store(&restore)
}

func NewProfile(router *csms.Router) (*Profile, error) {
	if router == nil {
		return nil, errors.New("router is nil")
	}
	profile := &Profile{router: router}
	router.Use(profile.registrationMiddleware)
	return profile, nil
}

func (profile *Profile) HandleBootNotification(handler BootNotificationHandler) error {
	if handler == nil {
		return errors.New("BootNotification handler is nil")
	}
	return csms.Handle(profile.router, func(ctx context.Context, session *csms.Session, request v201.BootNotificationRequest) (v201.BootNotificationConfirmation, error) {
		confirmation, err := handler(ctx, session, request)
		if err != nil {
			return confirmation, err
		}
		if err := confirmation.Validate(); err != nil {
			return confirmation, err
		}
		state := profile.stateFor(session)
		switch confirmation.Status {
		case v201.BootNotificationConfirmationRegistrationStatusEnumAccepted:
			state.registration.Store(uint32(RegistrationAccepted))
		case v201.BootNotificationConfirmationRegistrationStatusEnumPending:
			state.registration.Store(uint32(RegistrationPending))
		case v201.BootNotificationConfirmationRegistrationStatusEnumRejected:
			state.registration.Store(uint32(RegistrationRejected))
		}
		return confirmation, nil
	})
}

func (profile *Profile) HandleHeartbeat(handler HeartbeatHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.HeartbeatRequest, v201.HeartbeatConfirmation](handler))
}
func (profile *Profile) HandleStatusNotification(handler StatusNotificationHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.StatusNotificationRequest, v201.StatusNotificationConfirmation](handler))
}
func (profile *Profile) HandleAuthorize(handler AuthorizeHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.AuthorizeRequest, v201.AuthorizeConfirmation](handler))
}
func (profile *Profile) HandleTransactionEvent(handler TransactionEventHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.TransactionEventRequest, v201.TransactionEventConfirmation](handler))
}
func (profile *Profile) HandleMeterValues(handler MeterValuesHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.MeterValuesRequest, v201.MeterValuesConfirmation](handler))
}
func (profile *Profile) HandleNotifyReport(handler NotifyReportHandler) error {
	return csms.Handle(profile.router, csms.TypedHandler[v201.NotifyReportRequest, v201.NotifyReportConfirmation](handler))
}

func (profile *Profile) CallGetVariables(ctx context.Context, session *csms.Session, request v201.GetVariablesRequest) (v201.GetVariablesConfirmation, error) {
	return callBooted[v201.GetVariablesRequest, v201.GetVariablesConfirmation](profile, ctx, session, request)
}
func (profile *Profile) CallSetVariables(ctx context.Context, session *csms.Session, request v201.SetVariablesRequest) (v201.SetVariablesConfirmation, error) {
	return callBooted[v201.SetVariablesRequest, v201.SetVariablesConfirmation](profile, ctx, session, request)
}
func (profile *Profile) CallGetBaseReport(ctx context.Context, session *csms.Session, request v201.GetBaseReportRequest) (v201.GetBaseReportConfirmation, error) {
	return callBooted[v201.GetBaseReportRequest, v201.GetBaseReportConfirmation](profile, ctx, session, request)
}
func (profile *Profile) CallRequestStartTransaction(ctx context.Context, session *csms.Session, request v201.RequestStartTransactionRequest) (v201.RequestStartTransactionConfirmation, error) {
	return callBooted[v201.RequestStartTransactionRequest, v201.RequestStartTransactionConfirmation](profile, ctx, session, request)
}
func (profile *Profile) CallRequestStopTransaction(ctx context.Context, session *csms.Session, request v201.RequestStopTransactionRequest) (v201.RequestStopTransactionConfirmation, error) {
	return callBooted[v201.RequestStopTransactionRequest, v201.RequestStopTransactionConfirmation](profile, ctx, session, request)
}
func (profile *Profile) CallReset(ctx context.Context, session *csms.Session, request v201.ResetRequest) (v201.ResetConfirmation, error) {
	return callBooted[v201.ResetRequest, v201.ResetConfirmation](profile, ctx, session, request)
}

// callBooted requires an accepted BootNotification before delegating to
// csms.Call, matching the requireBooted guard every Call<Action> method uses.
func callBooted[Req, Conf protocol.Payload](profile *Profile, ctx context.Context, session *csms.Session, request Req) (Conf, error) {
	var zero Conf
	if err := profile.requireBooted(ctx, session); err != nil {
		return zero, err
	}
	return csms.Call[Req, Conf](ctx, session, request)
}

// requireBooted refuses a session known to be Pending or Rejected.
func (profile *Profile) requireBooted(ctx context.Context, session *csms.Session) error {
	if session == nil {
		return ErrNotBooted
	}
	state, err := profile.registration(ctx, session)
	if err != nil {
		return fmt.Errorf("restore registration state: %w", err)
	}
	if blocked(state) {
		return ErrNotBooted
	}
	return nil
}

func blocked(state RegistrationState) bool {
	return state == RegistrationPending || state == RegistrationRejected
}

// registration returns session's state, asking the restorer the first time if
// the session has not booted.
func (profile *Profile) registration(ctx context.Context, session *csms.Session) (RegistrationState, error) {
	restore := profile.restorer.Load()
	if restore == nil {
		return profile.State(session), nil
	}
	state := profile.stateFor(session)
	state.restoreMu.Lock()
	defer state.restoreMu.Unlock()
	if !state.restored && state.registration.Load() == uint32(RegistrationUnknown) {
		restored, err := (*restore)(ctx, session)
		if err != nil {
			return RegistrationUnknown, err
		}
		// A BootNotification handled meanwhile is newer than what was restored.
		state.registration.CompareAndSwap(uint32(RegistrationUnknown), uint32(restored))
		state.restored = true
	}
	return RegistrationState(state.registration.Load()), nil
}

func (profile *Profile) State(session *csms.Session) RegistrationState {
	if session == nil {
		return RegistrationUnknown
	}
	value, ok := profile.states.Load(session)
	if !ok {
		return RegistrationUnknown
	}
	return RegistrationState(value.(*sessionState).registration.Load())
}
func (profile *Profile) IsBooted(session *csms.Session) bool {
	return profile.State(session) == RegistrationAccepted
}

func (profile *Profile) stateFor(session *csms.Session) *sessionState {
	state := &sessionState{}
	actual, loaded := profile.states.LoadOrStore(session, state)
	if loaded {
		return actual.(*sessionState)
	}
	go func() {
		<-session.Done()
		profile.states.Delete(session)
	}()
	return state
}

func (profile *Profile) registrationMiddleware(version protocol.Version, action string, next csms.Handler) csms.Handler {
	if version != protocol.OCPP201 || action == "BootNotification" {
		return next
	}
	return func(ctx context.Context, session *csms.Session, payload json.RawMessage) (any, error) {
		state, err := profile.registration(ctx, session)
		if err != nil {
			return nil, &csms.CallError{Code: csms.InternalError, Description: "registration state is unavailable", Details: map[string]any{}}
		}
		if blocked(state) {
			return nil, &csms.CallError{Code: csms.ProtocolError, Description: "charging station registration is not accepted", Details: map[string]any{}}
		}
		return next(ctx, session, payload)
	}
}
