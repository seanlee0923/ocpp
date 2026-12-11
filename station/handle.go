package station

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/seanlee0923/ocpp/internal/jsonint"
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

// Handle registers a typed handler for a CSMS-initiated CALL. It is the
// Station-side mirror of csms.Handle: the inbound payload is schema-
// validated before decode, and the handler's returned confirmation is
// schema-validated before it is sent back as a CALLRESULT. Handlers are
// registered on the Station and survive reconnects.
//
// A request that breaks the schema does not reach handler: it is answered with
// a CALLERROR whose code says how, such as TypeConstraintViolation.
func Handle[Request protocol.Payload, Confirmation protocol.Payload](
	s *Station,
	handler func(context.Context, Request) (Confirmation, error),
) error {
	if s == nil {
		return fmt.Errorf("station: Station is nil")
	}
	if handler == nil {
		return fmt.Errorf("%w: handler is nil", ErrInvalidHandlerRegistration)
	}
	var request Request
	var confirmation Confirmation
	if isNilType(request) || isNilType(confirmation) {
		return fmt.Errorf("%w: request and confirmation type parameters must be non-pointer generated payloads", ErrInvalidHandlerRegistration)
	}
	if request.Direction() != protocol.RequestPayload || confirmation.Direction() != protocol.ConfirmationPayload {
		return fmt.Errorf("station: Handle requires a request followed by a confirmation")
	}
	if request.Version() != s.config.Version {
		return fmt.Errorf("station: request version %s does not match station version %s", request.Version(), s.config.Version)
	}
	if request.Version() != confirmation.Version() {
		return fmt.Errorf("station: request version %s does not match confirmation version %s", request.Version(), confirmation.Version())
	}
	if request.ActionName() != confirmation.ActionName() {
		return fmt.Errorf("station: request action %s does not match confirmation action %s", request.ActionName(), confirmation.ActionName())
	}

	action := request.ActionName()
	return s.handle(action, func(ctx context.Context, raw json.RawMessage) (json.RawMessage, error) {
		if err := request.ValidateJSON(raw); err != nil {
			return nil, &CallError{
				Code:        validationErrorCode(request.Version(), err),
				Description: "request payload does not conform to the OCPP schema",
				Details:     map[string]any{"error": err.Error()},
			}
		}
		var decoded Request
		if err := jsonint.Unmarshal(raw, &decoded); err != nil {
			return nil, &CallError{
				Code:        formatViolationCode(request.Version()),
				Description: "request payload cannot be decoded",
				Details:     map[string]any{"error": err.Error()},
			}
		}
		response, err := handler(ctx, decoded)
		if err != nil {
			return nil, err
		}
		if err := response.Validate(); err != nil {
			return nil, fmt.Errorf("station: handler returned an invalid %s confirmation: %w", action, err)
		}
		return json.Marshal(response)
	})
}

// validationErrorCode mirrors csms's: the CALLERROR code for a request that
// fails schema validation with err.
func validationErrorCode(version protocol.Version, err error) protocol.ErrorCode {
	kind, _ := validation.KindOf(err)
	switch kind {
	case validation.PropertyConstraintError:
		return protocol.PropertyConstraintViolation
	case validation.OccurrenceConstraintError:
		// OCPP 1.6 spells this and FormatViolation differently.
		if version == protocol.OCPP16 {
			return protocol.OccurenceConstraintViolation
		}
		return protocol.OccurrenceConstraintViolation
	case validation.TypeConstraintError:
		return protocol.TypeConstraintViolation
	default:
		return formatViolationCode(version)
	}
}

func formatViolationCode(version protocol.Version) protocol.ErrorCode {
	if version == protocol.OCPP16 {
		return protocol.FormationViolation
	}
	return protocol.FormatViolation
}
