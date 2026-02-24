package runtime

// EventKind discriminates event types emitted during execution.
type EventKind int

const (
	// EventMessage is a complete message (static text, LLM response, exit).
	EventMessage EventKind = iota

	// EventDelta is a streaming token chunk from an LLM response.
	EventDelta
)

// Event is the output type emitted by block executors.
type Event struct {
	Kind    EventKind
	Content string
	Meta    map[string]string
}

// ChatMessage is a single message in a conversation history.
type ChatMessage struct {
	Role    string // "user" or "assistant"
	Content string
}
