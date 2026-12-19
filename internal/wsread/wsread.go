// Package wsread reads WebSocket messages with a limit on their size once
// decompressed.
package wsread

import (
	"io"

	"github.com/gorilla/websocket"
)

// Message reads the next message from conn. conn.SetReadLimit bounds what is
// on the wire, which for a compressed message is much less than what it
// expands to, so the message itself is bounded by limit here: websocket.ErrReadLimit
// is returned for one longer than that. A limit of zero or less means no limit.
func Message(conn *websocket.Conn, limit int64) (messageType int, data []byte, err error) {
	messageType, reader, err := conn.NextReader()
	if err != nil {
		return 0, nil, err
	}
	if limit <= 0 {
		data, err = io.ReadAll(reader)
		return messageType, data, err
	}
	data, err = io.ReadAll(io.LimitReader(reader, limit+1))
	if err == nil && int64(len(data)) > limit {
		return messageType, nil, websocket.ErrReadLimit
	}
	return messageType, data, err
}
