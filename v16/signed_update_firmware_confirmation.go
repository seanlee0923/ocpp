// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = SignedUpdateFirmwareConfirmation{}

var schemaSignedUpdateFirmwareConfirmation = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"Accepted", "Rejected", "AcceptedCanceled", "InvalidCertificate", "RevokedCertificate"}}}, Required: []string{"status"}}

type SignedUpdateFirmwareConfirmation struct {
	Status SignedUpdateFirmwareConfirmationStatus `json:"status"`
}

type SignedUpdateFirmwareConfirmationStatus string

const (
	SignedUpdateFirmwareConfirmationStatusAccepted           SignedUpdateFirmwareConfirmationStatus = "Accepted"
	SignedUpdateFirmwareConfirmationStatusRejected           SignedUpdateFirmwareConfirmationStatus = "Rejected"
	SignedUpdateFirmwareConfirmationStatusAcceptedCanceled   SignedUpdateFirmwareConfirmationStatus = "AcceptedCanceled"
	SignedUpdateFirmwareConfirmationStatusInvalidCertificate SignedUpdateFirmwareConfirmationStatus = "InvalidCertificate"
	SignedUpdateFirmwareConfirmationStatusRevokedCertificate SignedUpdateFirmwareConfirmationStatus = "RevokedCertificate"
)

func (SignedUpdateFirmwareConfirmation) ActionName() string { return "SignedUpdateFirmware" }

func (SignedUpdateFirmwareConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (SignedUpdateFirmwareConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (SignedUpdateFirmwareConfirmation) SchemaName() string {
	return "SignedUpdateFirmwareResponse.json"
}

func (message SignedUpdateFirmwareConfirmation) Validate() error {
	return validation.Validate("SignedUpdateFirmwareResponse.json", schemaSignedUpdateFirmwareConfirmation, message)
}

func (SignedUpdateFirmwareConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("SignedUpdateFirmwareResponse.json", schemaSignedUpdateFirmwareConfirmation, data)
}
