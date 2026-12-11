// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = GetInstalledCertificateIdsConfirmation{}

var schemaGetInstalledCertificateIdsConfirmation = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"certificateHashData": &validation.Schema{Type: "array", AllowAdditional: true, Items: &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"hashAlgorithm": &validation.Schema{Type: "string", Enum: []string{"SHA256", "SHA384", "SHA512"}}, "issuerNameHash": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 128, HasMaxLength: true}, "issuerKeyHash": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 128, HasMaxLength: true}, "serialNumber": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 40, HasMaxLength: true}}, Required: []string{"hashAlgorithm", "issuerNameHash", "issuerKeyHash", "serialNumber"}}, MinItems: 1, HasMinItems: true}, "status": &validation.Schema{Type: "string", Enum: []string{"Accepted", "NotFound"}}}, Required: []string{"status"}}

type GetInstalledCertificateIdsConfirmation struct {
	CertificateHashData []GetInstalledCertificateIdsConfirmationCertificateHashData `json:"certificateHashData,omitempty"`
	Status              GetInstalledCertificateIdsConfirmationStatus                `json:"status"`
}

type GetInstalledCertificateIdsConfirmationStatus string

const (
	GetInstalledCertificateIdsConfirmationStatusAccepted GetInstalledCertificateIdsConfirmationStatus = "Accepted"
	GetInstalledCertificateIdsConfirmationStatusNotFound GetInstalledCertificateIdsConfirmationStatus = "NotFound"
)

type GetInstalledCertificateIdsConfirmationCertificateHashData struct {
	HashAlgorithm  GetInstalledCertificateIdsConfirmationCertificateHashDataHashAlgorithm `json:"hashAlgorithm"`
	IssuerNameHash string                                                                 `json:"issuerNameHash"`
	IssuerKeyHash  string                                                                 `json:"issuerKeyHash"`
	SerialNumber   string                                                                 `json:"serialNumber"`
}

type GetInstalledCertificateIdsConfirmationCertificateHashDataHashAlgorithm string

const (
	GetInstalledCertificateIdsConfirmationCertificateHashDataHashAlgorithmSHA256 GetInstalledCertificateIdsConfirmationCertificateHashDataHashAlgorithm = "SHA256"
	GetInstalledCertificateIdsConfirmationCertificateHashDataHashAlgorithmSHA384 GetInstalledCertificateIdsConfirmationCertificateHashDataHashAlgorithm = "SHA384"
	GetInstalledCertificateIdsConfirmationCertificateHashDataHashAlgorithmSHA512 GetInstalledCertificateIdsConfirmationCertificateHashDataHashAlgorithm = "SHA512"
)

func (GetInstalledCertificateIdsConfirmation) ActionName() string {
	return "GetInstalledCertificateIds"
}

func (GetInstalledCertificateIdsConfirmation) Version() protocol.Version { return protocol.OCPP16 }

func (GetInstalledCertificateIdsConfirmation) Direction() protocol.PayloadDirection {
	return protocol.ConfirmationPayload
}

func (GetInstalledCertificateIdsConfirmation) SchemaName() string {
	return "GetInstalledCertificateIdsResponse.json"
}

func (message GetInstalledCertificateIdsConfirmation) Validate() error {
	return validation.Validate("GetInstalledCertificateIdsResponse.json", schemaGetInstalledCertificateIdsConfirmation, message)
}

func (GetInstalledCertificateIdsConfirmation) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("GetInstalledCertificateIdsResponse.json", schemaGetInstalledCertificateIdsConfirmation, data)
}
