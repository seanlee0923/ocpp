package csms

import "encoding/json"

// errorDetails encodes CALLERROR details, which must be a JSON object:
// anything else would make the frame unencodable and leave the CALL
// unanswered.
func errorDetails(value any) json.RawMessage {
	raw, err := json.Marshal(value)
	var object map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &object) != nil || object == nil {
		return json.RawMessage(`{}`)
	}
	return raw
}
