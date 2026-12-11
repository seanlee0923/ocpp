// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = SecurityEventNotificationRequest{}

var schemaSecurityEventNotificationRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"type": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 50, HasMaxLength: true}, "timestamp": &validation.Schema{Type: "string", AllowAdditional: true, Format: "date-time"}, "techInfo": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 255, HasMaxLength: true}}, Required: []string{"type", "timestamp"}}

type SecurityEventNotificationRequest struct {
	Type      string  `json:"type"`
	Timestamp string  `json:"timestamp"`
	TechInfo  *string `json:"techInfo,omitempty"`
}

func (SecurityEventNotificationRequest) ActionName() string { return "SecurityEventNotification" }

func (SecurityEventNotificationRequest) Version() protocol.Version { return protocol.OCPP16 }

func (SecurityEventNotificationRequest) Direction() protocol.PayloadDirection {
	return protocol.RequestPayload
}

func (SecurityEventNotificationRequest) SchemaName() string { return "SecurityEventNotification.json" }

func (message SecurityEventNotificationRequest) Validate() error {
	return validation.Validate("SecurityEventNotification.json", schemaSecurityEventNotificationRequest, message)
}

func (SecurityEventNotificationRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("SecurityEventNotification.json", schemaSecurityEventNotificationRequest, data)
}
