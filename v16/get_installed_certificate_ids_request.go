// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = GetInstalledCertificateIdsRequest{}

var schemaGetInstalledCertificateIdsRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"certificateType": &validation.Schema{Type: "string", Enum: []string{"CentralSystemRootCertificate", "ManufacturerRootCertificate"}}}, Required: []string{"certificateType"}}

type GetInstalledCertificateIdsRequest struct {
	CertificateType GetInstalledCertificateIdsRequestCertificateType `json:"certificateType"`
}

type GetInstalledCertificateIdsRequestCertificateType string

const (
	GetInstalledCertificateIdsRequestCertificateTypeCentralSystemRootCertificate GetInstalledCertificateIdsRequestCertificateType = "CentralSystemRootCertificate"
	GetInstalledCertificateIdsRequestCertificateTypeManufacturerRootCertificate  GetInstalledCertificateIdsRequestCertificateType = "ManufacturerRootCertificate"
)

func (GetInstalledCertificateIdsRequest) ActionName() string { return "GetInstalledCertificateIds" }

func (GetInstalledCertificateIdsRequest) Version() protocol.Version { return protocol.OCPP16 }

func (GetInstalledCertificateIdsRequest) Direction() protocol.PayloadDirection {
	return protocol.RequestPayload
}

func (GetInstalledCertificateIdsRequest) SchemaName() string {
	return "GetInstalledCertificateIds.json"
}

func (message GetInstalledCertificateIdsRequest) Validate() error {
	return validation.Validate("GetInstalledCertificateIds.json", schemaGetInstalledCertificateIdsRequest, message)
}

func (GetInstalledCertificateIdsRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("GetInstalledCertificateIds.json", schemaGetInstalledCertificateIdsRequest, data)
}
