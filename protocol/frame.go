package protocol

// FrameDirection says which way a Frame travelled, from the point of view of
// the side observing it.
type FrameDirection uint8

const (
	FrameInbound FrameDirection = iota + 1
	FrameOutbound
)

func (d FrameDirection) String() string {
	switch d {
	case FrameInbound:
		return "IN"
	case FrameOutbound:
		return "OUT"
	default:
		return "UNKNOWN"
	}
}

// Frame is the raw content of one WebSocket data message, as observed by
// csms.Config.OnFrame and station.Config.OnFrame. Data is exactly what was on
// the wire, which for an inbound frame need not be a valid OCPP-J message.
// It may be retained but must not be modified.
type Frame struct {
	Direction FrameDirection
	Data      []byte
}
