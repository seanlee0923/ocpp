// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = SignedUpdateFirmwareRequest{}

var schemaSignedUpdateFirmwareRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"retries": &validation.Schema{Type: "integer", AllowAdditional: true}, "retryInterval": &validation.Schema{Type: "integer", AllowAdditional: true}, "requestId": &validation.Schema{Type: "integer", AllowAdditional: true}, "firmware": &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"location": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 512, HasMaxLength: true}, "retrieveDateTime": &validation.Schema{Type: "string", AllowAdditional: true, Format: "date-time"}, "installDateTime": &validation.Schema{Type: "string", AllowAdditional: true, Format: "date-time"}, "signingCertificate": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 5500, HasMaxLength: true}, "signature": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 800, HasMaxLength: true}}, Required: []string{"location", "retrieveDateTime", "signingCertificate", "signature"}}}, Required: []string{"requestId", "firmware"}}

type SignedUpdateFirmwareRequest struct {
	Retries       *int                                `json:"retries,omitempty"`
	RetryInterval *int                                `json:"retryInterval,omitempty"`
	RequestID     int                                 `json:"requestId"`
	Firmware      SignedUpdateFirmwareRequestFirmware `json:"firmware"`
}

type SignedUpdateFirmwareRequestFirmware struct {
	Location           string  `json:"location"`
	RetrieveDateTime   string  `json:"retrieveDateTime"`
	InstallDateTime    *string `json:"installDateTime,omitempty"`
	SigningCertificate string  `json:"signingCertificate"`
	Signature          string  `json:"signature"`
}

func (SignedUpdateFirmwareRequest) ActionName() string { return "SignedUpdateFirmware" }

func (SignedUpdateFirmwareRequest) Version() protocol.Version { return protocol.OCPP16 }

func (SignedUpdateFirmwareRequest) Direction() protocol.PayloadDirection {
	return protocol.RequestPayload
}

func (SignedUpdateFirmwareRequest) SchemaName() string { return "SignedUpdateFirmware.json" }

func (message SignedUpdateFirmwareRequest) Validate() error {
	return validation.Validate("SignedUpdateFirmware.json", schemaSignedUpdateFirmwareRequest, message)
}

func (SignedUpdateFirmwareRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("SignedUpdateFirmware.json", schemaSignedUpdateFirmwareRequest, data)
}
