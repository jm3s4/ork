// Package extract provides structured data extraction from conversation.
package extract

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ju4n97/ork/runtime"
	"github.com/ju4n97/ork/stdlib/llm"
)

// Register registers the extract block with the runtime registry.
func Register(reg *runtime.Registry, provider llm.LLM) {
	reg.Register("extract", func(ctx context.Context, block any, env *runtime.Env) error {
		return exec(ctx, block.(*Config), env, provider)
	})
}

// Config is the compiled config for extract blocks.
type Config struct {
	Prefix    string
	Fields    []Field
	StatusKey string
}

// Field defines a single variable to extract.
type Field struct {
	Name     string
	Type     string // "string", "number", "boolean"
	Desc     string
	Required bool
}

func exec(ctx context.Context, cfg *Config, env *runtime.Env, provider llm.LLM) error {
	if provider == nil {
		return fmt.Errorf("extract: no LLM provider configured")
	}
	if err := env.Budget.CheckLLMCall(); err != nil {
		return err
	}

	prompt := buildPrompt(cfg.Fields)
	prompt = env.Budget.ClampPrompt(prompt)

	response, err := provider.Complete(ctx, prompt, env.GetHistory(), nil)
	if err != nil {
		return fmt.Errorf("extract: %w", err)
	}

	status := parseResponse(response, cfg.Prefix, cfg.Fields, env.Vars)
	env.Vars.Set(cfg.StatusKey, status)
	return nil
}

func buildPrompt(fields []Field) string {
	var b strings.Builder
	b.WriteString("Extract the following variables from the conversation.\n")
	b.WriteString("Respond ONLY with a JSON object. No markdown, no explanation.\n\n")
	for _, f := range fields {
		fmt.Fprintf(&b, "- %q (%s): %s", f.Name, f.Type, f.Desc)
		if f.Required {
			b.WriteString(" [REQUIRED]")
		}
		b.WriteByte('\n')
	}
	b.WriteString("\nAll values MUST be strings. Omit any that cannot be determined.\n")
	return b.String()
}

func parseResponse(response, prefix string, fields []Field, vars *runtime.Vars) string {
	cleaned := cleanJSON(response)

	var parsed map[string]any
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return "incomplete"
	}

	allRequired := true
	for _, f := range fields {
		raw, ok := parsed[f.Name]
		if !ok || raw == nil {
			if f.Required {
				allRequired = false
			}
			continue
		}
		vars.Set(prefix+"."+f.Name, fmt.Sprintf("%v", raw))
	}

	if allRequired {
		return "complete"
	}
	return "incomplete"
}

func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = s[7:]
	} else if strings.HasPrefix(s, "```") {
		s = s[3:]
	}
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)

	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		s = s[start : end+1]
	}
	return s
}
