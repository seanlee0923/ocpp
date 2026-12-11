// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = ExtendedTriggerMessageConfirmation{}

var schemaExtendedTriggerMessageConfirmation = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"Accepted", "Rejected", "NotImplemented"}}}, Required: []string{"status"}}

type ExtendedTriggerMessageConfirmation struct {
	Status ExtendedTriggerMessageConfirmationStatus `json:"status"`
}

type ExtendedTriggerMessageConfirmationStatus string

const (
	ExtendedTriggerMessageConfirmationStatusAccepted       ExtendedTriggerMessageConfirmationStatus = "Accepted"
	ExtendedTriggerMessageConfirmationStatusRejected       ExtendedTriggerMessageConfirmationStatus = "Rejected"
	ExtendedTriggerMessageConfirmationStatusNotImplemented ExtendedTriggerMessageConfirmationStatus = "NotImplemented"
)

func (ExtendedTriggerMessageConfirmation) ActionName() string { return "ExtendedTriggerMessage" }

func (ExtendedTriggerMessageConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (ExtendedTriggerMessageConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (ExtendedTriggerMessageConfirmation) SchemaName() string {
	return "ExtendedTriggerMessageResponse.json"
}

func (message ExtendedTriggerMessageConfirmation) Validate() error {
	return validation.Validate("ExtendedTriggerMessageResponse.json", schemaExtendedTriggerMessageConfirmation, message)
}

func (ExtendedTriggerMessageConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("ExtendedTriggerMessageResponse.json", schemaExtendedTriggerMessageConfirmation, data)
}
