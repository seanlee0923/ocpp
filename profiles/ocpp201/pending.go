package ocpp201

// What the OCPP 2.0.1 specification permits before a Charging Station is
// Accepted.

import (
	"context"
	"fmt"
	"strings"

	"github.com/seanlee0923/ocpp/csms"
	"github.com/seanlee0923/ocpp/protocol"
	"github.com/seanlee0923/ocpp/v201"
)

// AllowAllWhilePending accepts every inbound message from a Pending Charging
// Station. By default only BootNotification, and messages the CSMS asked for
// through this profile, are accepted. Use it if you ask with csms.Call, which
// the profile cannot see, or apply your own rule using State.
func (profile *Profile) AllowAllWhilePending(allow bool) {
	profile.allowAllPending.Store(allow)
}

// requireCallable refuses CSMS-initiated calls the session's registration does
// not permit: any call when Rejected, and remote start or stop when Pending.
func (profile *Profile) requireCallable(ctx context.Context, session *csms.Session, action string) error {
	if session == nil {
		return ErrNotBooted
	}
	state, err := profile.registration(ctx, session)
	if err != nil {
		return fmt.Errorf("restore registration state: %w", err)
	}
	if state == RegistrationRejected ||
		state == RegistrationPending && (action == "RequestStartTransaction" || action == "RequestStopTransaction") {
		return ErrNotBooted
	}
	return nil
}

// admits reports whether an inbound action is permitted in state.
func (profile *Profile) admits(session *csms.Session, state RegistrationState, action string) bool {
	switch state {
	case RegistrationRejected:
		return false
	case RegistrationPending:
		return profile.allowAllPending.Load() || profile.wasRequested(session, action)
	default:
		return true
	}
}

func (profile *Profile) wasRequested(session *csms.Session, action string) bool {
	value, ok := profile.states.Load(session)
	if !ok {
		return false
	}
	state := value.(*sessionState)
	state.requestedMu.Lock()
	defer state.requestedMu.Unlock()
	return state.requested[action] > 0
}

// expect admits action from session while it is Pending. The returned function
// withdraws that.
func (profile *Profile) expect(session *csms.Session, action string) func() {
	state := profile.stateFor(session)
	state.requestedMu.Lock()
	defer state.requestedMu.Unlock()
	if state.requested == nil {
		state.requested = make(map[string]int)
	}
	requested := state.requested
	requested[action]++
	return func() {
		state.requestedMu.Lock()
		defer state.requestedMu.Unlock()
		// If a BootNotification has cleared them since, this is a map
		// nothing reads any more.
		requested[action]--
	}
}

// forgetRequests drops what was requested before a BootNotification.
func (state *sessionState) forgetRequests() {
	state.requestedMu.Lock()
	defer state.requestedMu.Unlock()
	state.requested = nil
}

// callRequesting is callBooted for a request that makes the Charging Station
// send action. It is expected from before the request is written, since it can
// arrive before the confirmation is processed, and no longer if the station
// does not accept the request.
func callRequesting[Req, Conf protocol.Payload](profile *Profile, ctx context.Context, session *csms.Session, request Req, action string, accepted func(Conf) bool) (Conf, error) {
	var zero Conf
	if err := profile.requireCallable(ctx, session, request.ActionName()); err != nil {
		return zero, err
	}
	if action == "" {
		return csms.Call[Req, Conf](ctx, session, request)
	}
	withdraw := profile.expect(session, action)
	confirmation, err := csms.Call[Req, Conf](ctx, session, request)
	if err != nil || !accepted(confirmation) {
		withdraw()
	}
	return confirmation, err
}

// CallGetBaseReport asks for a report. While the Charging Station is Pending,
// the NotifyReport messages it then sends are accepted.
func (profile *Profile) CallGetBaseReport(ctx context.Context, session *csms.Session, request v201.GetBaseReportRequest) (v201.GetBaseReportConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "NotifyReport", func(confirmation v201.GetBaseReportConfirmation) bool {
		return confirmation.Status == v201.GetBaseReportConfirmationGenericDeviceModelStatusEnumAccepted
	})
}

// CallGetReport asks for a report. While the Charging Station is Pending, the
// NotifyReport messages it then sends are accepted.
func (profile *Profile) CallGetReport(ctx context.Context, session *csms.Session, request v201.GetReportRequest) (v201.GetReportConfirmation, error) {
	return callRequesting(profile, ctx, session, request, "NotifyReport", func(confirmation v201.GetReportConfirmation) bool {
		return confirmation.Status == v201.GetReportConfirmationGenericDeviceModelStatusEnumAccepted
	})
}

// CallTriggerMessage asks the Charging Station to send a message. While it is
// Pending, that message is accepted. A CustomTrigger names no known message;
// use AllowAllWhilePending if you need one.
func (profile *Profile) CallTriggerMessage(ctx context.Context, session *csms.Session, request v201.TriggerMessageRequest) (v201.TriggerMessageConfirmation, error) {
	return callRequesting(profile, ctx, session, request, triggeredAction(string(request.RequestedMessage)), func(confirmation v201.TriggerMessageConfirmation) bool {
		return confirmation.Status == v201.TriggerMessageConfirmationTriggerMessageStatusEnumAccepted
	})
}

// triggeredAction maps a TriggerMessage value to the action it makes the
// Charging Station send, or "" if there is none.
func triggeredAction(requested string) string {
	switch {
	case requested == "CustomTrigger":
		return ""
	case strings.HasPrefix(requested, "Sign"):
		return "SignCertificate"
	default:
		return requested
	}
}
