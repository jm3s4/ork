package compiler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ju4n97/ork/internal/ir"
	"github.com/ju4n97/ork/internal/parser"
	"github.com/ju4n97/ork/stdlib/extract"
	orkhttp "github.com/ju4n97/ork/stdlib/http"
	"github.com/ju4n97/ork/stdlib/llm"
	"github.com/ju4n97/ork/stdlib/message"
	orktime "github.com/ju4n97/ork/stdlib/time"
)

// Compile transforms a validated AST into a Program.
//
// env is a map of environment variable values for const declarations
// using env("KEY"). Pass nil if no env vars are used.
func Compile(file *parser.File, env map[string]string) (ir.Program, error) {
	c := &state{
		constants: resolveConstants(file.Constants, env),
		funcNames: collectFuncNames(file.Functions),
	}

	main := findMain(file.Functions)
	if main == nil {
		return ir.Program{}, fmt.Errorf("missing function 'main'")
	}

	mainSteps, err := c.stmts(main.Body)
	if err != nil {
		return ir.Program{}, fmt.Errorf("fn main: %w", err)
	}

	functions := map[string][]ir.Step{}
	for _, fn := range file.Functions {
		if fn.Name == "main" {
			continue
		}
		steps, err := c.stmts(fn.Body)
		if err != nil {
			return ir.Program{}, fmt.Errorf("fn %s: %w", fn.Name, err)
		}
		functions[fn.Name] = steps
	}

	return ir.Program{Main: mainSteps, Functions: functions}, nil
}

type state struct {
	constants map[string]string
	funcNames map[string]bool
}

// resolve replaces constant references in a string.
func (c *state) resolve(s string) string {
	for name, value := range c.constants {
		s = strings.ReplaceAll(s, "{{"+name+"}}", value)
	}
	return s
}

func (c *state) stmts(stmts []parser.Stmt) ([]ir.Step, error) {
	var out []ir.Step
	for _, s := range stmts {
		steps, err := c.stmt(s)
		if err != nil {
			return nil, err
		}
		out = append(out, steps...)
	}
	return out, nil
}

func (c *state) stmt(s parser.Stmt) ([]ir.Step, error) {
	switch {
	case s.Let != nil:
		return c.compileLet(s.Let)
	case s.Call != nil:
		return c.compileCall(s.Call)
	case s.Exit != nil:
		return c.compileExit(s.Exit)
	case s.Branch != nil:
		return c.compileBranch(s.Branch)
	case s.Retry != nil:
		return c.compileRetry(s.Retry)
	case s.Block != nil:
		return c.compileBlock(s.Block)
	default:
		return nil, fmt.Errorf("%s: empty statement", s.Pos)
	}
}

func (c *state) compileLet(s *parser.LetStmt) ([]ir.Step, error) {
	return []ir.Step{{
		Kind: ir.KindAssign,
		Assign: &ir.Assign{Pairs: []ir.AssignPair{
			{Key: s.Name, Value: c.resolve(s.Value)},
		}},
	}}, nil
}

func (c *state) compileCall(s *parser.CallStmt) ([]ir.Step, error) {
	return []ir.Step{{Kind: ir.KindCall, Call: &ir.Call{Func: s.Function}}}, nil
}

func (c *state) compileExit(s *parser.ExitStmt) ([]ir.Step, error) {
	return []ir.Step{{Kind: ir.KindExit, Exit: &ir.Exit{Message: c.resolve(s.Message)}}}, nil
}

func (c *state) compileBranch(s *parser.BranchStmt) ([]ir.Step, error) {
	switch s.Mode {
	case parser.BranchExists:
		body, err := c.stmts(s.Body)
		if err != nil {
			return nil, err
		}
		return []ir.Step{{Kind: ir.KindBranch, Branch: &ir.Branch{
			Cond: ir.Condition{Var: s.Variable, Op: ir.OpExists},
			Then: body,
		}}}, nil

	case parser.BranchNotExists:
		body, err := c.stmts(s.Body)
		if err != nil {
			return nil, err
		}
		return []ir.Step{{Kind: ir.KindBranch, Branch: &ir.Branch{
			Cond: ir.Condition{Var: s.Variable, Op: ir.OpNotExists},
			Then: body,
		}}}, nil

	case parser.BranchMatch:
		cases := make([]ir.MatchCase, len(s.Cases))
		for i, cs := range s.Cases {
			body, err := c.stmts(cs.Body)
			if err != nil {
				return nil, err
			}
			cases[i] = ir.MatchCase{Value: c.resolve(cs.Value), Body: body}
		}
		var def []ir.Step
		if s.Default != nil {
			var err error
			def, err = c.stmts(s.Default.Body)
			if err != nil {
				return nil, err
			}
		}
		return []ir.Step{{Kind: ir.KindMatch, Match: &ir.Match{
			Var: s.Variable, Cases: cases, Default: def,
		}}}, nil
	}
	return nil, fmt.Errorf("unknown branch mode")
}

func (c *state) compileRetry(s *parser.RetryStmt) ([]ir.Step, error) {
	body, err := c.stmts(s.Body)
	if err != nil {
		return nil, err
	}
	op, ok := ir.ParseOp(s.Op)
	if !ok {
		return nil, fmt.Errorf("retry: unknown operator %q", s.Op)
	}
	return []ir.Step{{Kind: ir.KindRetry, Retry: &ir.Retry{
		Cond:        ir.Condition{Var: s.Left, Op: op, Value: c.resolve(s.Right)},
		Body:        body,
		MaxAttempts: s.MaxAttempts,
	}}}, nil
}

// compileBlock dispatches on the block kind to create the correct config type.
func (c *state) compileBlock(b *parser.BlockStmt) ([]ir.Step, error) {
	switch b.Kind {
	case "message.static":
		return c.compileMessageStatic(b)
	case "message.prompt":
		return c.compileMessagePrompt(b)
	case "extract":
		return c.compileExtract(b)
	case "llm.classify":
		return c.compileLLMClassify(b)
	case "llm.chat":
		return c.compileLLMChat(b)
	case "session.send":
		return c.compileSessionSend(b)
	case "http.GET", "http.POST", "http.PUT", "http.PATCH", "http.DELETE":
		return c.compileHTTP(b)
	case "time.now":
		return c.compileTimeNow(b)
	default:
		return nil, fmt.Errorf("unknown block kind %q", b.Kind)
	}
}

func (c *state) compileMessageStatic(b *parser.BlockStmt) ([]ir.Step, error) {
	wait := true
	if w, ok := b.Fields["wait"]; ok {
		wait = w == "true"
	}
	delayMs, _ := strconv.Atoi(b.Fields["delay_ms"])
	return []ir.Step{{Kind: "message.static", Block: &message.StaticConfig{
		Content: c.resolve(b.Fields["content"]),
		Wait:    wait,
		DelayMs: delayMs,
	}}}, nil
}

func (c *state) compileMessagePrompt(b *parser.BlockStmt) ([]ir.Step, error) {
	wait := true
	if w, ok := b.Fields["wait"]; ok {
		wait = w == "true"
	}
	delayMs, _ := strconv.Atoi(b.Fields["delay_ms"])
	return []ir.Step{{Kind: "message.prompt", Block: &message.PromptConfig{
		Content: c.resolve(b.Fields["content"]),
		Wait:    wait,
		DelayMs: delayMs,
	}}}, nil
}

func (c *state) compileExtract(b *parser.BlockStmt) ([]ir.Step, error) {
	fields := make([]extract.Field, len(b.Schema))
	for i, sf := range b.Schema {
		fields[i] = extract.Field{
			Name:     sf.Name,
			Type:     sf.Fields["type"],
			Desc:     c.resolve(sf.Fields["desc"]),
			Required: sf.Fields["required"] == "true",
		}
	}
	return []ir.Step{{Kind: "extract", Block: &extract.Config{
		Prefix:    b.Name,
		Fields:    fields,
		StatusKey: b.Fields["status_key"],
	}}}, nil
}

func (c *state) compileLLMClassify(b *parser.BlockStmt) ([]ir.Step, error) {
	return []ir.Step{{Kind: "llm.classify", Block: &llm.ClassifyConfig{
		Prefix: b.Name,
		Input:  c.resolve(b.Fields["input"]),
		Labels: b.Array["labels"],
		Desc:   c.resolve(b.Fields["desc"]),
	}}}, nil
}

func (c *state) compileLLMChat(b *parser.BlockStmt) ([]ir.Step, error) {
	maxTurns, _ := strconv.Atoi(b.Fields["max_turns"])
	return []ir.Step{{Kind: "llm.chat", Block: &llm.ChatConfig{
		Name:     b.Name,
		System:   c.resolve(b.Fields["system"]),
		MaxTurns: maxTurns,
	}}}, nil
}

func (c *state) compileSessionSend(b *parser.BlockStmt) ([]ir.Step, error) {
	return []ir.Step{{Kind: "session.send", Block: &llm.SendConfig{
		Session: b.Name,
		Content: c.resolve(b.Fields["content"]),
	}}}, nil
}

func (c *state) compileHTTP(b *parser.BlockStmt) ([]ir.Step, error) {
	headers := map[string]string{}
	if h, ok := b.Sub["headers"]; ok {
		for k, v := range h {
			headers[k] = c.resolve(v)
		}
	}
	timeout, _ := strconv.Atoi(b.Fields["timeout"])
	return []ir.Step{{Kind: b.Kind, Block: &orkhttp.RequestConfig{
		Method:    strings.TrimPrefix(b.Kind, "http."),
		Name:      b.Name,
		URL:       c.resolve(b.Fields["url"]),
		TimeoutMs: timeout,
		Headers:   headers,
		Body:      c.resolve(b.Fields["body"]),
	}}}, nil
}

func (c *state) compileTimeNow(b *parser.BlockStmt) ([]ir.Step, error) {
	return []ir.Step{{Kind: "time.now", Block: &orktime.NowConfig{
		Prefix: b.Name,
		Format: b.Fields["format"],
	}}}, nil
}

// --- Helpers ---

func resolveConstants(consts []parser.ConstDecl, env map[string]string) map[string]string {
	m := make(map[string]string, len(consts))
	for _, c := range consts {
		if c.IsEnv && env != nil {
			m[c.Name] = env[c.Value]
		} else if !c.IsEnv {
			m[c.Name] = c.Value
		}
	}
	return m
}

func collectFuncNames(fns []parser.FuncDecl) map[string]bool {
	m := make(map[string]bool, len(fns))
	for _, fn := range fns {
		m[fn.Name] = true
	}
	return m
}

func findMain(fns []parser.FuncDecl) *parser.FuncDecl {
	for i := range fns {
		if fns[i].Name == "main" {
			return &fns[i]
		}
	}
	return nil
}
