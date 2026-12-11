// Code generated from the official OCPP JSON Schema. DO NOT EDIT.

package v16

import (
	"github.com/seanlee0923/ocpp/internal/validation"
	"github.com/seanlee0923/ocpp/protocol"
)

var _ protocol.Payload = GetLogRequest{}

var schemaGetLogRequest = &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"log": &validation.Schema{Type: "object", Properties: map[string]*validation.Schema{"remoteLocation": &validation.Schema{Type: "string", AllowAdditional: true, MaxLength: 512, HasMaxLength: true}, "oldestTimestamp": &validation.Schema{Type: "string", AllowAdditional: true, Format: "date-time"}, "latestTimestamp": &validation.Schema{Type: "string", AllowAdditional: true, Format: "date-time"}}, Required: []string{"remoteLocation"}}, "logType": &validation.Schema{Type: "string", Enum: []string{"DiagnosticsLog", "SecurityLog"}}, "requestId": &validation.Schema{Type: "integer", AllowAdditional: true}, "retries": &validation.Schema{Type: "integer", AllowAdditional: true}, "retryInterval": &validation.Schema{Type: "integer", AllowAdditional: true}}, Required: []string{"logType", "requestId", "log"}}

type GetLogRequest struct {
	Log           GetLogRequestLog     `json:"log"`
	LogType       GetLogRequestLogType `json:"logType"`
	RequestID     int                  `json:"requestId"`
	Retries       *int                 `json:"retries,omitempty"`
	RetryInterval *int                 `json:"retryInterval,omitempty"`
}

type GetLogRequestLogType string

const (
	GetLogRequestLogTypeDiagnosticsLog GetLogRequestLogType = "DiagnosticsLog"
	GetLogRequestLogTypeSecurityLog    GetLogRequestLogType = "SecurityLog"
)

type GetLogRequestLog struct {
	RemoteLocation  string  `json:"remoteLocation"`
	OldestTimestamp *string `json:"oldestTimestamp,omitempty"`
	LatestTimestamp *string `json:"latestTimestamp,omitempty"`
}

func (GetLogRequest) ActionName() string { return "GetLog" }

func (GetLogRequest) Version() protocol.Version { return protocol.OCPP16 }

func (GetLogRequest) Direction() protocol.PayloadDirection { return protocol.RequestPayload }

func (GetLogRequest) SchemaName() string { return "GetLog.json" }

func (message GetLogRequest) Validate() error {
	return validation.Validate("GetLog.json", schemaGetLogRequest, message)
}

func (GetLogRequest) ValidateJSON(data []byte) error {
	return validation.ValidateJSON("GetLog.json", schemaGetLogRequest, data)
}
