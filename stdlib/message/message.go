// Package message provides user-facing output blocks for ork.
//
// Blocks:
//   - message.static: interpolated text output
//   - message.prompt: LLM-generated response
package message

import (
	"context"
	"fmt"
	"time"

	"github.com/ju4n97/ork/runtime"
	"github.com/ju4n97/ork/stdlib/llm"
)

// Register registers message blocks with the runtime registry.
func Register(reg *runtime.Registry, provider llm.LLM) {
	reg.Register("message.static", func(ctx context.Context, block any, env *runtime.Env) error {
		return execStatic(ctx, block.(*StaticConfig), env)
	})
	reg.Register("message.prompt", func(ctx context.Context, block any, env *runtime.Env) error {
		return execPrompt(ctx, block.(*PromptConfig), env, provider)
	})
}

// StaticConfig is the compiled config for message.static.
type StaticConfig struct {
	Content string
	Wait    bool
	DelayMs int
}

// PromptConfig is the compiled config for message.prompt.
type PromptConfig struct {
	Content string
	Wait    bool
	DelayMs int
}

func execStatic(ctx context.Context, cfg *StaticConfig, env *runtime.Env) error {
	content := env.Vars.Interpolate(cfg.Content)

	if cfg.DelayMs > 0 {
		select {
		case <-time.After(time.Duration(cfg.DelayMs) * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	if err := env.EmitEvent(runtime.Event{Kind: runtime.EventMessage, Content: content}); err != nil {
		return err
	}
	env.AppendHistory(runtime.ChatMessage{Role: "assistant", Content: content})

	if cfg.Wait {
		env.Park()
	}
	return nil
}

func execPrompt(ctx context.Context, cfg *PromptConfig, env *runtime.Env, provider llm.LLM) error {
	if provider == nil {
		return fmt.Errorf("message.prompt: no LLM provider configured")
	}
	if err := env.Budget.CheckLLMCall(); err != nil {
		return err
	}

	if cfg.DelayMs > 0 {
		select {
		case <-time.After(time.Duration(cfg.DelayMs) * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	history := env.GetHistory()
	if len(history) == 0 {
		history = append(history, runtime.ChatMessage{Role: "user", Content: "Begin."})
	} else if history[len(history)-1].Role == "assistant" {
		history = append(history, runtime.ChatMessage{Role: "user", Content: "Continue."})
	}

	prompt := env.Vars.Interpolate(cfg.Content)
	prompt = env.Budget.ClampPrompt(prompt)

	onToken := func(chunk string) error {
		return env.EmitEvent(runtime.Event{Kind: runtime.EventDelta, Content: chunk})
	}

	response, err := provider.Complete(ctx, prompt, history, onToken)
	if err != nil {
		return fmt.Errorf("message.prompt: %w", err)
	}

	if response != "" {
		if err := env.EmitEvent(runtime.Event{Kind: runtime.EventMessage, Content: response}); err != nil {
			return err
		}
		env.AppendHistory(runtime.ChatMessage{Role: "assistant", Content: response})
	}

	if cfg.Wait {
		env.Park()
	}
	return nil
}
