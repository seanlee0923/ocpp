// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = LogStatusNotificationConfirmation{}

var schemaLogStatusNotificationConfirmation = &validation.Schema{Type: "object"}

type LogStatusNotificationConfirmation struct {
}

func (LogStatusNotificationConfirmation) ActionName() string { return "LogStatusNotification" }

func (LogStatusNotificationConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (LogStatusNotificationConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (LogStatusNotificationConfirmation) SchemaName() string {
	return "LogStatusNotificationResponse.json"
}

func (message LogStatusNotificationConfirmation) Validate() error {
	return validation.Validate("LogStatusNotificationResponse.json", schemaLogStatusNotificationConfirmation, message)
}

func (LogStatusNotificationConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("LogStatusNotificationResponse.json", schemaLogStatusNotificationConfirmation, data)
}
