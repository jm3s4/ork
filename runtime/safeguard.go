package runtime

import "fmt"

// Default resource limits.
const (
	DefaultMaxSteps         = 500
	DefaultMaxLLMCalls      = 20
	DefaultMaxHTTPCalls     = 25
	DefaultMaxVarBytes      = 4 * 1024
	DefaultMaxTotalVarBytes = 64 * 1024
	DefaultMaxPromptBytes   = 12 * 1024
)

// Safeguard holds configurable resource limits for a program execution.
type Safeguard struct {
	MaxSteps         int
	MaxLLMCalls      int
	MaxHTTPCalls     int
	MaxVarBytes      int
	MaxTotalVarBytes int
	MaxPromptBytes   int
}

// DefaultSafeguard returns a Safeguard with package defaults.
func DefaultSafeguard() *Safeguard {
	return &Safeguard{
		MaxSteps:         DefaultMaxSteps,
		MaxLLMCalls:      DefaultMaxLLMCalls,
		MaxHTTPCalls:     DefaultMaxHTTPCalls,
		MaxVarBytes:      DefaultMaxVarBytes,
		MaxTotalVarBytes: DefaultMaxTotalVarBytes,
		MaxPromptBytes:   DefaultMaxPromptBytes,
	}
}

func (s *Safeguard) maxSteps() int     { return orDefault(s.MaxSteps, DefaultMaxSteps) }
func (s *Safeguard) maxLLMCalls() int  { return orDefault(s.MaxLLMCalls, DefaultMaxLLMCalls) }
func (s *Safeguard) maxHTTPCalls() int { return orDefault(s.MaxHTTPCalls, DefaultMaxHTTPCalls) }
func (s *Safeguard) maxVarBytes() int  { return orDefault(s.MaxVarBytes, DefaultMaxVarBytes) }
func (s *Safeguard) maxTotalVarBytes() int {
	return orDefault(s.MaxTotalVarBytes, DefaultMaxTotalVarBytes)
}
func (s *Safeguard) maxPromptBytes() int { return orDefault(s.MaxPromptBytes, DefaultMaxPromptBytes) }

// Budget tracks cumulative resource consumption for a single execution.
type Budget struct {
	sg        *Safeguard
	steps     int
	llmCalls  int
	httpCalls int
}

// NewBudget creates a budget from safeguard limits.
func NewBudget(sg *Safeguard) *Budget {
	return &Budget{sg: sg}
}

// CheckStep increments and checks.
func (b *Budget) CheckStep() error {
	b.steps++
	if limit := b.sg.maxSteps(); b.steps > limit {
		return fmt.Errorf("%w: steps (%d/%d)", ErrBudgetExhausted, b.steps, limit)
	}
	return nil
}

// CheckLLMCall increments and checks.
func (b *Budget) CheckLLMCall() error {
	b.llmCalls++
	if limit := b.sg.maxLLMCalls(); b.llmCalls > limit {
		return fmt.Errorf("%w: llm calls (%d/%d)", ErrBudgetExhausted, b.llmCalls, limit)
	}
	return nil
}

// CheckHTTPCall increments and checks.
func (b *Budget) CheckHTTPCall() error {
	b.httpCalls++
	if limit := b.sg.maxHTTPCalls(); b.httpCalls > limit {
		return fmt.Errorf("%w: http calls (%d/%d)", ErrBudgetExhausted, b.httpCalls, limit)
	}
	return nil
}

// CheckTotalVarBytes checks aggregate store size.
func (b *Budget) CheckTotalVarBytes(v *Vars) error {
	total := v.TotalBytes()
	if limit := b.sg.maxTotalVarBytes(); total > limit {
		return fmt.Errorf("%w: variable store (%d/%d bytes)", ErrBudgetExhausted, total, limit)
	}
	return nil
}

// ClampVarValue truncates a value to the per-variable limit.
func (b *Budget) ClampVarValue(val string) string {
	limit := b.sg.maxVarBytes()
	if len(val) <= limit {
		return val
	}
	return val[:limit]
}

// ClampPrompt truncates a prompt to the prompt limit.
func (b *Budget) ClampPrompt(prompt string) string {
	limit := b.sg.maxPromptBytes()
	if len(prompt) <= limit {
		return prompt
	}
	return prompt[:limit]
}

// Safeguard returns the underlying safeguard config.
func (b *Budget) Safeguard() *Safeguard { return b.sg }

// Stats returns a snapshot of current consumption.
func (b *Budget) Stats() BudgetStats {
	return BudgetStats{Steps: b.steps, LLMCalls: b.llmCalls, HTTPCalls: b.httpCalls}
}

// BudgetStats is a snapshot.
type BudgetStats struct {
	Steps     int
	LLMCalls  int
	HTTPCalls int
}

func orDefault(v, d int) int {
	if v > 0 {
		return v
	}
	return d
}
