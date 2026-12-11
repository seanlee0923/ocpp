// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = CertificateSignedConfirmation{}

var schemaCertificateSignedConfirmation = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"Accepted", "Rejected"}}}, Required: []string{"status"}}

type CertificateSignedConfirmation struct {
	Status CertificateSignedConfirmationStatus `json:"status"`
}

type CertificateSignedConfirmationStatus string

const (
	CertificateSignedConfirmationStatusAccepted CertificateSignedConfirmationStatus = "Accepted"
	CertificateSignedConfirmationStatusRejected CertificateSignedConfirmationStatus = "Rejected"
)

func (CertificateSignedConfirmation) ActionName() string { return "CertificateSigned" }

func (CertificateSignedConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (CertificateSignedConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (CertificateSignedConfirmation) SchemaName() string { return "CertificateSignedResponse.json" }

func (message CertificateSignedConfirmation) Validate() error {
	return validation.Validate("CertificateSignedResponse.json", schemaCertificateSignedConfirmation, message)
}

func (CertificateSignedConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("CertificateSignedResponse.json", schemaCertificateSignedConfirmation, data)
}
