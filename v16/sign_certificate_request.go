// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = SignCertificateRequest{}

var schemaSignCertificateRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"csr": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 5500, HasMaxLength: true}}, Required: []string{"csr"}}

type SignCertificateRequest struct {
	Csr string `json:"csr"`
}

func (SignCertificateRequest) ActionName() string { return "SignCertificate" }

func (SignCertificateRequest) Version() protocol.Version { return protocol.OCPP16 }

func (SignCertificateRequest) Direction() protocol.PayloadDirection { return protocol.RequestPayload }

func (SignCertificateRequest) SchemaName() string { return "SignCertificate.json" }

func (message SignCertificateRequest) Validate() error {
	return validation.Validate("SignCertificate.json", schemaSignCertificateRequest, message)
}

func (SignCertificateRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("SignCertificate.json", schemaSignCertificateRequest, data)
}
