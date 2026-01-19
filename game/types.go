package game

// --- Protocol Messages ---
type MessageType string

const (
	MsgJoin   MessageType = "join"   // Client -> Server: "I am here"
	MsgInput  MessageType = "input"  // Client -> Server: "Moved to (x,y)"
	MsgState  MessageType = "state"  // Server -> Client: "Here is everyone"
	MsgCreate MessageType = "create" // Client -> Server: "Create Room"
)

// Main Message Wrapper
type WSMessage struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}

// Payloads
type JoinPayload struct {
	Name   string `json:"name"`
	RoomID string `json:"roomId"` // If empty, auto-match or error
}

type InputPayload struct {
	Dx       float64  `json:"dx"`
	Dy       float64  `json:"dy"`
	Rotation float64  `json:"rotation"`
	Actions  []string `json:"actions"` // ["shoot", "dash"]
}

type StatePayload struct {
	Tick    uint64        `json:"tick"`
	Players []PlayerState `json:"players"`
}

type PlayerState struct {
	ID       string  `json:"id"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Rotation float64 `json:"r"`
}
