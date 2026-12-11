// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = SignCertificateConfirmation{}

var schemaSignCertificateConfirmation = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"Accepted", "Rejected"}}}, Required: []string{"status"}}

type SignCertificateConfirmation struct {
	Status SignCertificateConfirmationStatus `json:"status"`
}

type SignCertificateConfirmationStatus string

const (
	SignCertificateConfirmationStatusAccepted SignCertificateConfirmationStatus = "Accepted"
	SignCertificateConfirmationStatusRejected SignCertificateConfirmationStatus = "Rejected"
)

func (SignCertificateConfirmation) ActionName() string { return "SignCertificate" }

func (SignCertificateConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (SignCertificateConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (SignCertificateConfirmation) SchemaName() string { return "SignCertificateResponse.json" }

func (message SignCertificateConfirmation) Validate() error {
	return validation.Validate("SignCertificateResponse.json", schemaSignCertificateConfirmation, message)
}

func (SignCertificateConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("SignCertificateResponse.json", schemaSignCertificateConfirmation, data)
}
