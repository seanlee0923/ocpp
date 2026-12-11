// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = SignedFirmwareStatusNotificationRequest{}

var schemaSignedFirmwareStatusNotificationRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"Downloaded", "DownloadFailed", "Downloading", "DownloadScheduled", "DownloadPaused", "Idle", "InstallationFailed", "Installing", "Installed", "InstallRebooting", "InstallScheduled", "InstallVerificationFailed", "InvalidSignature", "SignatureVerified"}}, "requestId": &validation.Schema{Type: "integer", AllowAdditional: true}}, Required: []string{"status"}}

type SignedFirmwareStatusNotificationRequest struct {
	Status    SignedFirmwareStatusNotificationRequestStatus `json:"status"`
	RequestID *int                                          `json:"requestId,omitempty"`
}

type SignedFirmwareStatusNotificationRequestStatus string

const (
	SignedFirmwareStatusNotificationRequestStatusDownloaded                SignedFirmwareStatusNotificationRequestStatus = "Downloaded"
	SignedFirmwareStatusNotificationRequestStatusDownloadFailed            SignedFirmwareStatusNotificationRequestStatus = "DownloadFailed"
	SignedFirmwareStatusNotificationRequestStatusDownloading               SignedFirmwareStatusNotificationRequestStatus = "Downloading"
	SignedFirmwareStatusNotificationRequestStatusDownloadScheduled         SignedFirmwareStatusNotificationRequestStatus = "DownloadScheduled"
	SignedFirmwareStatusNotificationRequestStatusDownloadPaused            SignedFirmwareStatusNotificationRequestStatus = "DownloadPaused"
	SignedFirmwareStatusNotificationRequestStatusIdle                      SignedFirmwareStatusNotificationRequestStatus = "Idle"
	SignedFirmwareStatusNotificationRequestStatusInstallationFailed        SignedFirmwareStatusNotificationRequestStatus = "InstallationFailed"
	SignedFirmwareStatusNotificationRequestStatusInstalling                SignedFirmwareStatusNotificationRequestStatus = "Installing"
	SignedFirmwareStatusNotificationRequestStatusInstalled                 SignedFirmwareStatusNotificationRequestStatus = "Installed"
	SignedFirmwareStatusNotificationRequestStatusInstallRebooting          SignedFirmwareStatusNotificationRequestStatus = "InstallRebooting"
	SignedFirmwareStatusNotificationRequestStatusInstallScheduled          SignedFirmwareStatusNotificationRequestStatus = "InstallScheduled"
	SignedFirmwareStatusNotificationRequestStatusInstallVerificationFailed SignedFirmwareStatusNotificationRequestStatus = "InstallVerificationFailed"
	SignedFirmwareStatusNotificationRequestStatusInvalidSignature          SignedFirmwareStatusNotificationRequestStatus = "InvalidSignature"
	SignedFirmwareStatusNotificationRequestStatusSignatureVerified         SignedFirmwareStatusNotificationRequestStatus = "SignatureVerified"
)

func (SignedFirmwareStatusNotificationRequest) ActionName() string {
	return "SignedFirmwareStatusNotification"
}

func (SignedFirmwareStatusNotificationRequest) Version() protocol.Version { return protocol.OCPP16 }

func (SignedFirmwareStatusNotificationRequest) Direction() protocol.PayloadDirection {
	return protocol.RequestPayload
}

func (SignedFirmwareStatusNotificationRequest) SchemaName() string {
	return "SignedFirmwareStatusNotification.json"
}

func (message SignedFirmwareStatusNotificationRequest) Validate() error {
	return validation.Validate("SignedFirmwareStatusNotification.json", schemaSignedFirmwareStatusNotificationRequest, message)
}

func (SignedFirmwareStatusNotificationRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("SignedFirmwareStatusNotification.json", schemaSignedFirmwareStatusNotificationRequest, data)
}
