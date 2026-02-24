// Package llm provides the LLM integration blocks for ork.
//
// Blocks:
//   - llm.classify: deterministic single-label classification
//   - llm.chat:     bounded conversational session declaration
//   - session.send: send a message to a declared session
package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/ju4n97/ork/runtime"
)

// LLM is the interface for language model interaction.
// Implementations must handle streaming (onToken != nil) and
// non-streaming (onToken == nil) calls.
type LLM interface {
	Complete(ctx context.Context, system string, history []runtime.ChatMessage, onToken func(string) error) (string, error)
}

// Register registers all LLM blocks with the runtime registry.
func Register(reg *runtime.Registry, provider LLM) {
	reg.Register("llm.classify", func(ctx context.Context, block any, env *runtime.Env) error {
		return execClassify(ctx, block.(*ClassifyConfig), env, provider)
	})
	reg.Register("llm.chat", func(_ context.Context, block any, env *runtime.Env) error {
		return execChat(block.(*ChatConfig), env)
	})
	reg.Register("session.send", func(ctx context.Context, block any, env *runtime.Env) error {
		return execSend(ctx, block.(*SendConfig), env, provider)
	})
}

// --- Config types (owned by this package, opaque to runtime) ---

// ClassifyConfig is the compiled config for llm.classify.
type ClassifyConfig struct {
	Prefix string
	Input  string // variable reference or interpolation
	Labels []string
	Desc   string
}

// ChatConfig is the compiled config for llm.chat (session declaration).
type ChatConfig struct {
	Name     string
	System   string
	MaxTurns int
}

// SendConfig is the compiled config for session.send.
type SendConfig struct {
	Session string
	Content string // variable reference for user content
}

// --- Session state (private to this package) ---

const stateKey = "llm.sessions"

type session struct {
	system   string
	history  []runtime.ChatMessage
	turns    int
	maxTurns int
}

func getSessions(env *runtime.Env) map[string]*session {
	if v, ok := env.State[stateKey]; ok {
		if sessions, ok := v.(map[string]*session); ok {
			return sessions
		}
	}
	m := map[string]*session{}
	env.State[stateKey] = m
	return m
}

// --- Executors ---

func execClassify(ctx context.Context, cfg *ClassifyConfig, env *runtime.Env, provider LLM) error {
	if provider == nil {
		return fmt.Errorf("llm.classify: no LLM provider configured")
	}
	if err := env.Budget.CheckLLMCall(); err != nil {
		return err
	}

	input := env.Vars.Interpolate(cfg.Input)
	prompt := buildClassifyPrompt(cfg.Labels, cfg.Desc, input)
	prompt = env.Budget.ClampPrompt(prompt)

	response, err := provider.Complete(ctx, prompt, nil, nil)
	if err != nil {
		return fmt.Errorf("llm.classify: %w", err)
	}

	env.Vars.Set(cfg.Prefix+".value", matchLabel(response, cfg.Labels))
	return nil
}

func execChat(cfg *ChatConfig, env *runtime.Env) error {
	sessions := getSessions(env)
	if _, exists := sessions[cfg.Name]; exists {
		return fmt.Errorf("llm.chat: session %q already declared", cfg.Name)
	}
	sessions[cfg.Name] = &session{
		system:   env.Vars.Interpolate(cfg.System),
		maxTurns: cfg.MaxTurns,
	}
	return nil
}

func execSend(ctx context.Context, cfg *SendConfig, env *runtime.Env, provider LLM) error {
	if provider == nil {
		return fmt.Errorf("session.send: no LLM provider configured")
	}

	sessions := getSessions(env)
	sess, ok := sessions[cfg.Session]
	if !ok {
		return fmt.Errorf("session.send: session %q not declared", cfg.Session)
	}

	if sess.turns >= sess.maxTurns {
		env.Vars.Set(cfg.Session+".status", "exhausted")
		return nil
	}

	if err := env.Budget.CheckLLMCall(); err != nil {
		return err
	}

	content := env.Vars.Interpolate(cfg.Content)
	sess.history = append(sess.history, runtime.ChatMessage{Role: "user", Content: content})

	system := env.Budget.ClampPrompt(sess.system)

	onToken := func(chunk string) error {
		return env.EmitEvent(runtime.Event{Kind: runtime.EventDelta, Content: chunk})
	}

	response, err := provider.Complete(ctx, system, sess.history, onToken)
	if err != nil {
		return fmt.Errorf("session.send: %w", err)
	}

	sess.history = append(sess.history, runtime.ChatMessage{Role: "assistant", Content: response})
	sess.turns++

	if response != "" {
		if err := env.EmitEvent(runtime.Event{Kind: runtime.EventMessage, Content: response}); err != nil {
			return err
		}
	}

	env.Vars.Set(cfg.Session+".response", response)
	env.Vars.Set(cfg.Session+".turns", fmt.Sprintf("%d", sess.turns))
	if sess.turns >= sess.maxTurns {
		env.Vars.Set(cfg.Session+".status", "exhausted")
	} else {
		env.Vars.Set(cfg.Session+".status", "active")
	}
	return nil
}

func buildClassifyPrompt(labels []string, desc, input string) string {
	var b strings.Builder
	b.WriteString("Classify the following input into exactly one of these categories:\n")
	for _, l := range labels {
		fmt.Fprintf(&b, "- %s\n", l)
	}
	b.WriteString("\nRespond with ONLY the category label. No explanation.\n")
	if desc != "" {
		fmt.Fprintf(&b, "\nContext: %s\n", desc)
	}
	fmt.Fprintf(&b, "\nInput: %s\n", input)
	return b.String()
}

func matchLabel(response string, labels []string) string {
	cleaned := strings.TrimSpace(response)
	for _, l := range labels {
		if cleaned == l {
			return l
		}
	}
	lower := strings.ToLower(cleaned)
	for _, l := range labels {
		if strings.ToLower(l) == lower {
			return l
		}
	}
	for _, l := range labels {
		if strings.Contains(lower, strings.ToLower(l)) {
			return l
		}
	}
	if len(labels) > 0 {
		return labels[len(labels)-1]
	}
	return ""
}
