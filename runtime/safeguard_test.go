package runtime

import (
	"errors"
	"testing"
)

func TestBudgetStepLimit(t *testing.T) {
	sg := &Safeguard{MaxSteps: 3}
	b := NewBudget(sg)

	for i := 0; i < 3; i++ {
		if err := b.CheckStep(); err != nil {
			t.Fatalf("step %d: unexpected error: %v", i+1, err)
		}
	}

	if err := b.CheckStep(); !errors.Is(err, ErrBudgetExhausted) {
		t.Errorf("step 4: got %v, want ErrBudgetExhausted", err)
	}
}

func TestBudgetLLMLimit(t *testing.T) {
	sg := &Safeguard{MaxLLMCalls: 2}
	b := NewBudget(sg)

	_ = b.CheckLLMCall()
	_ = b.CheckLLMCall()

	if err := b.CheckLLMCall(); !errors.Is(err, ErrBudgetExhausted) {
		t.Errorf("got %v, want ErrBudgetExhausted", err)
	}
}

func TestClampVarValue(t *testing.T) {
	sg := &Safeguard{MaxVarBytes: 10}
	b := NewBudget(sg)

	got := b.ClampVarValue("hello world!!")
	if len(got) != 10 {
		t.Errorf("got len %d, want 10", len(got))
	}
}
