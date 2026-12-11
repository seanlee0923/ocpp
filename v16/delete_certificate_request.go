// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = DeleteCertificateRequest{}

var schemaDeleteCertificateRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"certificateHashData": &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"hashAlgorithm": &validation.Schema{Type: "string", Enum: []string{"SHA256", "SHA384", "SHA512"}}, "issuerNameHash": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 128, HasMaxLength: true}, "issuerKeyHash": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 128, HasMaxLength: true}, "serialNumber": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 40, HasMaxLength: true}}, Required: []string{"hashAlgorithm", "issuerNameHash", "issuerKeyHash", "serialNumber"}}}, Required: []string{"certificateHashData"}}

type DeleteCertificateRequest struct {
	CertificateHashData DeleteCertificateRequestCertificateHashData `json:"certificateHashData"`
}

type DeleteCertificateRequestCertificateHashData struct {
	HashAlgorithm  DeleteCertificateRequestCertificateHashDataHashAlgorithm `json:"hashAlgorithm"`
	IssuerNameHash string                                                   `json:"issuerNameHash"`
	IssuerKeyHash  string                                                   `json:"issuerKeyHash"`
	SerialNumber   string                                                   `json:"serialNumber"`
}

type DeleteCertificateRequestCertificateHashDataHashAlgorithm string

const (
	DeleteCertificateRequestCertificateHashDataHashAlgorithmSHA256 DeleteCertificateRequestCertificateHashDataHashAlgorithm = "SHA256"
	DeleteCertificateRequestCertificateHashDataHashAlgorithmSHA384 DeleteCertificateRequestCertificateHashDataHashAlgorithm = "SHA384"
	DeleteCertificateRequestCertificateHashDataHashAlgorithmSHA512 DeleteCertificateRequestCertificateHashDataHashAlgorithm = "SHA512"
)

func (DeleteCertificateRequest) ActionName() string { return "DeleteCertificate" }

func (DeleteCertificateRequest) Version() protocol.Version { return protocol.OCPP16 }

func (DeleteCertificateRequest) Direction() protocol.PayloadDirection { return protocol.RequestPayload }

func (DeleteCertificateRequest) SchemaName() string { return "DeleteCertificate.json" }

func (message DeleteCertificateRequest) Validate() error {
	return validation.Validate("DeleteCertificate.json", schemaDeleteCertificateRequest, message)
}

func (DeleteCertificateRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("DeleteCertificate.json", schemaDeleteCertificateRequest, data)
}
