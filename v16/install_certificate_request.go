// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = InstallCertificateRequest{}

var schemaInstallCertificateRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"certificateType": &validation.Schema{Type: "string", Enum: []string{"CentralSystemRootCertificate", "ManufacturerRootCertificate"}}, "certificate": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 5500, HasMaxLength: true}}, Required: []string{"certificateType", "certificate"}}

type InstallCertificateRequest struct {
	CertificateType InstallCertificateRequestCertificateType `json:"certificateType"`
	Certificate     string                                   `json:"certificate"`
}

type InstallCertificateRequestCertificateType string

const (
	InstallCertificateRequestCertificateTypeCentralSystemRootCertificate InstallCertificateRequestCertificateType = "CentralSystemRootCertificate"
	InstallCertificateRequestCertificateTypeManufacturerRootCertificate  InstallCertificateRequestCertificateType = "ManufacturerRootCertificate"
)

func (InstallCertificateRequest) ActionName() string { return "InstallCertificate" }

func (InstallCertificateRequest) Version() protocol.Version { return protocol.OCPP16 }

func (InstallCertificateRequest) Direction() protocol.PayloadDirection {
	return protocol.RequestPayload
}

func (InstallCertificateRequest) SchemaName() string { return "InstallCertificate.json" }

func (message InstallCertificateRequest) Validate() error {
	return validation.Validate("InstallCertificate.json", schemaInstallCertificateRequest, message)
}

func (InstallCertificateRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("InstallCertificate.json", schemaInstallCertificateRequest, data)
}
