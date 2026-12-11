// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = SignedFirmwareStatusNotificationConfirmation{}

var schemaSignedFirmwareStatusNotificationConfirmation = &validation.Schema{Type: "object"}

type SignedFirmwareStatusNotificationConfirmation struct {
}

func (SignedFirmwareStatusNotificationConfirmation) ActionName() string {
	return "SignedFirmwareStatusNotification"
}

func (SignedFirmwareStatusNotificationConfirmation) Version() protocol.Version {
	return protocol.OCPP16
}

func (SignedFirmwareStatusNotificationConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (SignedFirmwareStatusNotificationConfirmation) SchemaName() string {
	return "SignedFirmwareStatusNotificationResponse.json"
}

func (message SignedFirmwareStatusNotificationConfirmation) Validate() error {
	return validation.Validate("SignedFirmwareStatusNotificationResponse.json", schemaSignedFirmwareStatusNotificationConfirmation, message)
}

func (SignedFirmwareStatusNotificationConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("SignedFirmwareStatusNotificationResponse.json", schemaSignedFirmwareStatusNotificationConfirmation, data)
}
