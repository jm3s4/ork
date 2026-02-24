package runtime

import (
	"context"
	"fmt"

	"github.com/ju4n97/ork/internal/ir"
)

type frame struct {
	steps []ir.Step
	index int

	// retry-loop metadata
	repeatIf *ir.Condition
	iterN    int
	maxIter  int
}

// Runtime executes a compiled Program.
type Runtime struct {
	program  ir.Program
	registry *Registry
	vars     *Vars
	stack    []frame
	done     bool
	parked   bool

	safeguard *Safeguard
	budget    *Budget
	history   []ChatMessage
	state     map[string]any // shared state bag for stdlib blocks
	emit      func(Event) error
}

// NewRuntime creates a Runtime ready to execute the program.
func NewRuntime(prog ir.Program, reg *Registry, sg *Safeguard) *Runtime {
	if reg == nil {
		reg = NewRegistry()
	}
	if sg == nil {
		sg = DefaultSafeguard()
	}
	return &Runtime{
		program:   prog,
		registry:  reg,
		vars:      NewVars(),
		stack:     []frame{{steps: prog.Main}},
		safeguard: sg,
		budget:    NewBudget(sg),
		state:     make(map[string]any),
	}
}

// Vars returns the variable store.
func (r *Runtime) Vars() *Vars { return r.vars }

// Done returns true after the program has terminated.
func (r *Runtime) Done() bool { return r.done }

// History returns the conversation history.
func (r *Runtime) History() []ChatMessage { return r.history }

// Budget returns the current budget.
func (r *Runtime) Budget() *Budget { return r.budget }

// State returns the shared state bag (used by stdlib for sessions etc.).
func (r *Runtime) State() map[string]any { return r.state }

// SetEmit registers the event callback.
func (r *Runtime) SetEmit(fn func(Event) error) { r.emit = fn }

// Result signals engine state after an Advance call.
type Result struct {
	Done         bool
	WaitForInput bool
}

// Run executes until completion or until user input is needed.
func (r *Runtime) Run(ctx context.Context) error {
	for {
		res, err := r.Advance(ctx, "")
		if err != nil {
			return err
		}
		if res.Done {
			return nil
		}
		if res.WaitForInput {
			return ErrInputRequired
		}
	}
}

// Advance executes steps until the engine parks, exits, or errors.
// On the first call, pass input = "". After WaitForInput, pass user input.
func (r *Runtime) Advance(ctx context.Context, input string) (Result, error) {
	if r.done {
		return Result{Done: true}, nil
	}

	if r.parked {
		if input == "" {
			return Result{}, ErrInputRequired
		}
		r.history = append(r.history, ChatMessage{Role: "user", Content: input})
		r.parked = false
	}

	for len(r.stack) > 0 {
		top := &r.stack[len(r.stack)-1]
		if top.index >= len(top.steps) {
			r.pop()
			continue
		}

		step := top.steps[top.index]
		top.index++

		if err := r.exec(ctx, step); err != nil {
			return Result{}, err
		}

		if r.done {
			return Result{Done: true}, nil
		}
		if r.parked {
			return Result{WaitForInput: true}, nil
		}
	}

	r.done = true
	return Result{Done: true}, nil
}

func (r *Runtime) pop() {
	top := &r.stack[len(r.stack)-1]
	if top.repeatIf != nil {
		top.iterN++
		if top.iterN < top.maxIter && EvalCondition(*top.repeatIf, r.vars) {
			top.index = 0
			return
		}
	}
	r.stack = r.stack[:len(r.stack)-1]
}

func (r *Runtime) exec(ctx context.Context, step ir.Step) error {
	if err := r.budget.CheckStep(); err != nil {
		return err
	}

	switch step.Kind {
	case ir.KindAssign:
		return r.execAssign(step.Assign)
	case ir.KindExit:
		return r.execExit(step.Exit)
	case ir.KindBranch:
		return r.execBranch(step.Branch)
	case ir.KindMatch:
		return r.execMatch(step.Match)
	case ir.KindRetry:
		return r.execRetry(step.Retry)
	case ir.KindCall:
		return r.execCall(step.Call)
	default:
		return r.execBlock(ctx, step)
	}
}

func (r *Runtime) execAssign(a *ir.Assign) error {
	for _, p := range a.Pairs {
		r.vars.Set(p.Key, r.vars.Interpolate(p.Value))
	}
	return nil
}

func (r *Runtime) execExit(e *ir.Exit) error {
	if e.Message != "" {
		msg := r.vars.Interpolate(e.Message)
		r.emitEvent(Event{Kind: EventMessage, Content: msg})
	}
	r.done = true
	return nil
}

func (r *Runtime) execBranch(b *ir.Branch) error {
	if EvalCondition(b.Cond, r.vars) {
		if len(b.Then) > 0 {
			r.stack = append(r.stack, frame{steps: b.Then})
		}
	} else {
		if len(b.Else) > 0 {
			r.stack = append(r.stack, frame{steps: b.Else})
		}
	}
	return nil
}

func (r *Runtime) execMatch(m *ir.Match) error {
	actual := r.vars.Str(m.Var)
	for _, c := range m.Cases {
		if actual == c.Value {
			if len(c.Body) > 0 {
				r.stack = append(r.stack, frame{steps: c.Body})
			}
			return nil
		}
	}
	if len(m.Default) > 0 {
		r.stack = append(r.stack, frame{steps: m.Default})
	}
	return nil
}

func (r *Runtime) execRetry(rt *ir.Retry) error {
	r.stack = append(r.stack, frame{
		steps:    rt.Body,
		repeatIf: &rt.Cond,
		maxIter:  rt.MaxAttempts + 1, // 1 initial + N retries
	})
	return nil
}

func (r *Runtime) execCall(c *ir.Call) error {
	fn, ok := r.program.Functions[c.Func]
	if !ok {
		return fmt.Errorf("call: function %q not defined", c.Func)
	}
	r.stack = append(r.stack, frame{steps: fn})
	return nil
}

func (r *Runtime) execBlock(ctx context.Context, step ir.Step) error {
	fn, ok := r.registry.Lookup(step.Kind)
	if !ok {
		return fmt.Errorf("no executor registered for block kind %q", step.Kind)
	}

	env := &Env{
		Vars:    r.vars,
		Budget:  r.budget,
		History: &r.history,
		State:   r.state,
		Emit:    r.emit,
	}

	if err := fn(ctx, step.Block, env); err != nil {
		return err
	}

	if env.IsParked() {
		r.parked = true
	}
	return nil
}

func (r *Runtime) emitEvent(ev Event) {
	if r.emit != nil {
		_ = r.emit(ev)
	}
}
