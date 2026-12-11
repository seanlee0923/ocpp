// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = InstallCertificateConfirmation{}

var schemaInstallCertificateConfirmation = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"Accepted", "Failed", "Rejected"}}}, Required: []string{"status"}}

type InstallCertificateConfirmation struct {
	Status InstallCertificateConfirmationStatus `json:"status"`
}

type InstallCertificateConfirmationStatus string

const (
	InstallCertificateConfirmationStatusAccepted InstallCertificateConfirmationStatus = "Accepted"
	InstallCertificateConfirmationStatusFailed   InstallCertificateConfirmationStatus = "Failed"
	InstallCertificateConfirmationStatusRejected InstallCertificateConfirmationStatus = "Rejected"
)

func (InstallCertificateConfirmation) ActionName() string { return "InstallCertificate" }

func (InstallCertificateConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (InstallCertificateConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (InstallCertificateConfirmation) SchemaName() string { return "InstallCertificateResponse.json" }

func (message InstallCertificateConfirmation) Validate() error {
	return validation.Validate("InstallCertificateResponse.json", schemaInstallCertificateConfirmation, message)
}

func (InstallCertificateConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("InstallCertificateResponse.json", schemaInstallCertificateConfirmation, data)
}
