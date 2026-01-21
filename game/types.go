package game

// --- Protocol Messages ---
type MessageType string

const (
	MsgJoin    MessageType = "join"    // Client -> Server: "I am here"
	MsgInput   MessageType = "input"   // Client -> Server: "Moved to (x,y)"
	MsgState   MessageType = "state"   // Server -> Client: "Here is everyone"
	MsgCreate  MessageType = "create"  // Client -> Server: "Create Room"
	MsgShoot   MessageType = "shoot"   // Client -> Server: "I fired"
	MsgWelcome MessageType = "welcome" // Server -> Client: "Your ID is..."
)

// Main Message Wrapper
type WSMessage struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}

// Payloads
type JoinPayload struct {
	Name   string `json:"name"`
	RoomID string `json:"roomId"`
}

type InputPayload struct {
	Dx       float64  `json:"dx"`
	Dy       float64  `json:"dy"`
	Rotation float64  `json:"rotation"`
	Actions  []string `json:"actions"` // ["shoot", "dash"]
}

type ShootPayload struct {
	X        float64 `json:"x"` // Start position
	Y        float64 `json:"y"`
	Rotation float64 `json:"rotation"` // Direction
}

type StatePayload struct {
	Tick    uint64        `json:"tick"`
	Players []PlayerState `json:"players"`
	Bullets []BulletState `json:"bullets"`
}

type PlayerState struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Rotation float64 `json:"rotation"`
	Health   float64 `json:"health"`
}

type BulletState struct {
	ID       string  `json:"id"`
	OwnerID  string  `json:"ownerId"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Rotation float64 `json:"rotation"`
}
