// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = GetLogConfirmation{}

var schemaGetLogConfirmation = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"Accepted", "Rejected", "AcceptedCanceled"}}, "filename": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 255, HasMaxLength: true}}, Required: []string{"status"}}

type GetLogConfirmation struct {
	Status   GetLogConfirmationStatus `json:"status"`
	Filename *string                  `json:"filename,omitempty"`
}

type GetLogConfirmationStatus string

const (
	GetLogConfirmationStatusAccepted         GetLogConfirmationStatus = "Accepted"
	GetLogConfirmationStatusRejected         GetLogConfirmationStatus = "Rejected"
	GetLogConfirmationStatusAcceptedCanceled GetLogConfirmationStatus = "AcceptedCanceled"
)

func (GetLogConfirmation) ActionName() string { return "GetLog" }

func (GetLogConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (GetLogConfirmation) Direction() protocol.PayloadDirection { return protocol.ConfirmationPayload }

func (GetLogConfirmation) SchemaName() string { return "GetLogResponse.json" }

func (message GetLogConfirmation) Validate() error {
	return validation.Validate("GetLogResponse.json", schemaGetLogConfirmation, message)
}

func (GetLogConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("GetLogResponse.json", schemaGetLogConfirmation, data)
}
