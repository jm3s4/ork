package runtime

import (
	"context"
	"fmt"
	"sync"

	"github.com/ju4n97/ork/internal/ir"
)

// BlockFunc executes a compiled block. It receives:
//   - ctx: cancellation context
//   - block: the opaque config (concrete type owned by the stdlib package)
//   - env: the execution sandbox
//
// The runtime never inspects `block`. It passes it through unchanged.
type BlockFunc func(ctx context.Context, block any, env *Env) error

// Registry maps block kinds to their executors.
type Registry struct {
	mu     sync.RWMutex
	blocks map[string]BlockFunc
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{blocks: map[string]BlockFunc{}}
}

// Register adds a block executor. Panics on collision with a built-in kind.
func (r *Registry) Register(kind string, fn BlockFunc) {
	if ir.IsBuiltinKind(kind) {
		panic(fmt.Sprintf("ork: cannot register %q: reserved built-in", kind))
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.blocks[kind]; exists {
		panic(fmt.Sprintf("ork: block kind %q already registered", kind))
	}
	r.blocks[kind] = fn
}

// Lookup returns the executor for a kind, or false.
func (r *Registry) Lookup(kind string) (BlockFunc, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	fn, ok := r.blocks[kind]
	return fn, ok
}

// Env is the sandbox provided to block executors. It exposes what a
// block needs without giving access to the execution stack or PC.
type Env struct {
	Vars    *Vars
	Budget  *Budget
	History *[]ChatMessage
	State   map[string]any // per-execution state (sessions, etc.) keyed by block kind
	Emit    func(Event) error
	parked  bool
}

// AppendHistory adds a message to the conversation history.
func (e *Env) AppendHistory(msg ChatMessage) {
	*e.History = append(*e.History, msg)
}

// GetHistory returns a copy of the conversation history.
func (e *Env) GetHistory() []ChatMessage {
	return *e.History
}

// EmitEvent sends an event to the host.
func (e *Env) EmitEvent(ev Event) error {
	if e.Emit == nil {
		return nil
	}
	return e.Emit(ev)
}

// Park signals that the block needs user input before continuing.
func (e *Env) Park() { e.parked = true }

// IsParked returns whether the block called Park.
func (e *Env) IsParked() bool { return e.parked }
