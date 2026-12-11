// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = LogStatusNotificationRequest{}

var schemaLogStatusNotificationRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"status": &validation.Schema{Type: "string", Enum: []string{"BadMessage", "Idle", "NotSupportedOperation", "PermissionDenied", "Uploaded", "UploadFailure", "Uploading"}}, "requestId": &validation.Schema{Type: "integer", AllowAdditional: true}}, Required: []string{"status"}}

type LogStatusNotificationRequest struct {
	Status    LogStatusNotificationRequestStatus `json:"status"`
	RequestID *int                               `json:"requestId,omitempty"`
}

type LogStatusNotificationRequestStatus string

const (
	LogStatusNotificationRequestStatusBadMessage            LogStatusNotificationRequestStatus = "BadMessage"
	LogStatusNotificationRequestStatusIdle                  LogStatusNotificationRequestStatus = "Idle"
	LogStatusNotificationRequestStatusNotSupportedOperation LogStatusNotificationRequestStatus = "NotSupportedOperation"
	LogStatusNotificationRequestStatusPermissionDenied      LogStatusNotificationRequestStatus = "PermissionDenied"
	LogStatusNotificationRequestStatusUploaded              LogStatusNotificationRequestStatus = "Uploaded"
	LogStatusNotificationRequestStatusUploadFailure         LogStatusNotificationRequestStatus = "UploadFailure"
	LogStatusNotificationRequestStatusUploading             LogStatusNotificationRequestStatus = "Uploading"
)

func (LogStatusNotificationRequest) ActionName() string { return "LogStatusNotification" }

func (LogStatusNotificationRequest) Version() protocol.Version { return protocol.OCPP16 }

func (LogStatusNotificationRequest) Direction() protocol.PayloadDirection {
	return protocol.RequestPayload
}

func (LogStatusNotificationRequest) SchemaName() string { return "LogStatusNotification.json" }

func (message LogStatusNotificationRequest) Validate() error {
	return validation.Validate("LogStatusNotification.json", schemaLogStatusNotificationRequest, message)
}

func (LogStatusNotificationRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("LogStatusNotification.json", schemaLogStatusNotificationRequest, data)
}
