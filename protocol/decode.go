package protocol

import (
	"fmt"
	"reflect"

	"github.com/seanlee0923/ocpp/internal/jsonint"
)

// DecodePayload validates raw against the OCPP JSON schema of T and decodes
// it into T, the same way csms.Handle and station.Handle treat an inbound
// payload. Use it wherever the library hands over a raw payload, such as
// router middleware or a handler registered on csms.Router directly,
// instead of calling json.Unmarshal on a generated type.
//
// Unlike json.Unmarshal, it accepts integers written as numbers with a zero
// fractional part, which the draft-06 schemas allow, in integer fields.
//
// T must be a generated, non-pointer payload type such as
// v201.NotifyEVChargingNeedsRequest. A schema violation is returned as the
// error from T's ValidateJSON.
func DecodePayload[T Payload](raw []byte) (T, error) {
	var zero T
	if typeOf := reflect.TypeOf(zero); typeOf == nil || typeOf.Kind() == reflect.Pointer {
		return zero, fmt.Errorf("protocol: DecodePayload requires a non-pointer generated payload type, got %v", typeOf)
	}
	if err := zero.ValidateJSON(raw); err != nil {
		return zero, err
	}
	var decoded T
	if err := jsonint.Unmarshal(raw, &decoded); err != nil {
		return zero, fmt.Errorf("protocol: decode %s: %w", zero.SchemaName(), err)
	}
	return decoded, nil
}
