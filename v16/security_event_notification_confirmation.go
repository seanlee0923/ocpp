// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = SecurityEventNotificationConfirmation{}

var schemaSecurityEventNotificationConfirmation = &validation.Schema{Type: "object"}

type SecurityEventNotificationConfirmation struct {
}

func (SecurityEventNotificationConfirmation) ActionName() string { return "SecurityEventNotification" }

func (SecurityEventNotificationConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (SecurityEventNotificationConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (SecurityEventNotificationConfirmation) SchemaName() string {
	return "SecurityEventNotificationResponse.json"
}

func (message SecurityEventNotificationConfirmation) Validate() error {
	return validation.Validate("SecurityEventNotificationResponse.json", schemaSecurityEventNotificationConfirmation, message)
}

func (SecurityEventNotificationConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("SecurityEventNotificationResponse.json", schemaSecurityEventNotificationConfirmation, data)
}
