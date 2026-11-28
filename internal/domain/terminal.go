package domain

// Includes connecting streams and closed tails awaiting renderer cleanup.
const MaxTerminalSessions = 8

func ValidTerminalSize(cols, rows int) bool {
	return cols >= 2 && cols <= 500 && rows >= 1 && rows <= 200
}

// TerminalOutput contains raw bytes for a terminal renderer, never HTML or a job result.
type TerminalOutput struct {
	Data   []byte `json:"data"`
	Cursor uint64 `json:"cursor"`
	Closed bool   `json:"closed"`
	Reason string `json:"reason"`
}

type TerminalInfo struct {
	ID         string `json:"id"`
	DeviceID   string `json:"deviceId"`
	EndpointID string `json:"endpointId"`
}

// A fresh frontend must attach before I/O. Epoch fences late requests from its
// predecessor; cursor/sequence describe only acknowledged output/sent input.
type TerminalAttachment struct {
	Epoch    uint64 `json:"epoch"`
	Cursor   uint64 `json:"cursor"`
	Sequence uint64 `json:"sequence"`
}
