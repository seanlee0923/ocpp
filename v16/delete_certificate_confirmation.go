// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = DeleteCertificateConfirmation{}

var schemaDeleteCertificateConfirmation = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"Accepted", "Failed", "NotFound"}}}, Required: []string{"status"}}

type DeleteCertificateConfirmation struct {
	Status DeleteCertificateConfirmationStatus `json:"status"`
}

type DeleteCertificateConfirmationStatus string

const (
	DeleteCertificateConfirmationStatusAccepted DeleteCertificateConfirmationStatus = "Accepted"
	DeleteCertificateConfirmationStatusFailed   DeleteCertificateConfirmationStatus = "Failed"
	DeleteCertificateConfirmationStatusNotFound DeleteCertificateConfirmationStatus = "NotFound"
)

func (DeleteCertificateConfirmation) ActionName() string { return "DeleteCertificate" }

func (DeleteCertificateConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (DeleteCertificateConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (DeleteCertificateConfirmation) SchemaName() string { return "DeleteCertificateResponse.json" }

func (message DeleteCertificateConfirmation) Validate() error {
	return validation.Validate("DeleteCertificateResponse.json", schemaDeleteCertificateConfirmation, message)
}

func (DeleteCertificateConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("DeleteCertificateResponse.json", schemaDeleteCertificateConfirmation, data)
}
