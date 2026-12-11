// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = ExtendedTriggerMessageRequest{}

var schemaExtendedTriggerMessageRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"requestedMessage": &validation.Schema{Type: "string", Enum: []string{"BootNotification", "LogStatusNotification", "FirmwareStatusNotification", "Heartbeat", "MeterValues", "SignChargePointCertificate", "StatusNotification"}}, "connectorId": &validation.Schema{Type: "integer", AllowAdditional: true}}, Required: []string{"requestedMessage"}}

type ExtendedTriggerMessageRequest struct {
	RequestedMessage ExtendedTriggerMessageRequestRequestedMessage `json:"requestedMessage"`
	ConnectorID      *int                                          `json:"connectorId,omitempty"`
}

type ExtendedTriggerMessageRequestRequestedMessage string

const (
	ExtendedTriggerMessageRequestRequestedMessageBootNotification           ExtendedTriggerMessageRequestRequestedMessage = "BootNotification"
	ExtendedTriggerMessageRequestRequestedMessageLogStatusNotification      ExtendedTriggerMessageRequestRequestedMessage = "LogStatusNotification"
	ExtendedTriggerMessageRequestRequestedMessageFirmwareStatusNotification ExtendedTriggerMessageRequestRequestedMessage = "FirmwareStatusNotification"
	ExtendedTriggerMessageRequestRequestedMessageHeartbeat                  ExtendedTriggerMessageRequestRequestedMessage = "Heartbeat"
	ExtendedTriggerMessageRequestRequestedMessageMeterValues                ExtendedTriggerMessageRequestRequestedMessage = "MeterValues"
	ExtendedTriggerMessageRequestRequestedMessageSignChargePointCertificate ExtendedTriggerMessageRequestRequestedMessage = "SignChargePointCertificate"
	ExtendedTriggerMessageRequestRequestedMessageStatusNotification         ExtendedTriggerMessageRequestRequestedMessage = "StatusNotification"
)

func (ExtendedTriggerMessageRequest) ActionName() string { return "ExtendedTriggerMessage" }

func (ExtendedTriggerMessageRequest) Version() protocol.Version { return protocol.OCPP16 }

func (ExtendedTriggerMessageRequest) Direction() protocol.PayloadDirection {
	return protocol.RequestPayload
}

func (ExtendedTriggerMessageRequest) SchemaName() string { return "ExtendedTriggerMessage.json" }

func (message ExtendedTriggerMessageRequest) Validate() error {
	return validation.Validate("ExtendedTriggerMessage.json", schemaExtendedTriggerMessageRequest, message)
}

func (ExtendedTriggerMessageRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("ExtendedTriggerMessage.json", schemaExtendedTriggerMessageRequest, data)
}
