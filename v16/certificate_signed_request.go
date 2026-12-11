// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = CertificateSignedRequest{}

var schemaCertificateSignedRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"certificateChain": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 10000, HasMaxLength: true}}, Required: []string{"certificateChain"}}

type CertificateSignedRequest struct {
	CertificateChain string `json:"certificateChain"`
}

func (CertificateSignedRequest) ActionName() string { return "CertificateSigned" }

func (CertificateSignedRequest) Version() protocol.Version { return protocol.OCPP16 }

func (CertificateSignedRequest) Direction() protocol.PayloadDirection { return protocol.RequestPayload }

func (CertificateSignedRequest) SchemaName() string { return "CertificateSigned.json" }

func (message CertificateSignedRequest) Validate() error {
	return validation.Validate("CertificateSigned.json", schemaCertificateSignedRequest, message)
}

func (CertificateSignedRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("CertificateSigned.json", schemaCertificateSignedRequest, data)
}
