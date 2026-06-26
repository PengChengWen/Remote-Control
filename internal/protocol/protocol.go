package protocol

const (
	TypeAgentHello = "agent_hello"
	TypeStatus     = "status"
	TypeInputEvent = "input_event"
	TypeScreenInfo = "screen_info"
	TypeStart      = "start"
	TypeStop       = "stop"
)

type Message struct {
	Type      string      `json:"type"`
	AgentID   string      `json:"agent_id,omitempty"`
	SessionID string      `json:"session_id,omitempty"`
	Payload   interface{} `json:"payload,omitempty"`
}

type AgentHello struct {
	AgentID string     `json:"agent_id"`
	Name    string     `json:"name"`
	Screen  ScreenInfo `json:"screen"`
}

type ScreenInfo struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type InputEvent struct {
	Event        string   `json:"event"`
	X            int      `json:"x,omitempty"`
	Y            int      `json:"y,omitempty"`
	Button       string   `json:"button,omitempty"`
	DeltaX       int      `json:"delta_x,omitempty"`
	DeltaY       int      `json:"delta_y,omitempty"`
	Key          string   `json:"key,omitempty"`
	Code         string   `json:"code,omitempty"`
	Modifiers    []string `json:"modifiers,omitempty"`
	ScreenWidth  int      `json:"screen_width,omitempty"`
	ScreenHeight int      `json:"screen_height,omitempty"`
}
