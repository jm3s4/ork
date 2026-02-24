package runtime

import "errors"

var (
	// ErrDone signals normal program completion.
	ErrDone = errors.New("ork: execution complete")

	// ErrInputRequired signals the engine is parked waiting for user input.
	ErrInputRequired = errors.New("ork: input required")

	// ErrBudgetExhausted signals a hard resource limit was reached.
	ErrBudgetExhausted = errors.New("ork: budget exhausted")
)
