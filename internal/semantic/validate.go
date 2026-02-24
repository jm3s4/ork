package semantic

import (
	"fmt"

	"github.com/ju4n97/ork/internal/lexer"
	"github.com/ju4n97/ork/internal/parser"
)

// Known modules for import validation.
var knownModules = map[string]bool{
	"message": true,
	"extract": true,
	"llm":     true,
	"http":    true,
	"time":    true,
	"log":     true,
	"json":    true,
	"string":  true,
	"crypto":  true,
}

// MaxRetryAttempts is the compile-time hard ceiling.
const MaxRetryAttempts = 20

// Validate performs semantic checks on the AST.
func Validate(file *parser.File) []error {
	v := &validator{
		file:      file,
		imports:   make(map[string]bool),
		functions: make(map[string]lexer.Pos),
	}
	v.run()
	return v.errs
}

type validator struct {
	file      *parser.File
	imports   map[string]bool
	functions map[string]lexer.Pos
	errs      []error
}

func (v *validator) errorf(pos lexer.Pos, format string, args ...any) {
	v.errs = append(v.errs, fmt.Errorf("%s: %s", pos, fmt.Sprintf(format, args...)))
}

func (v *validator) err(msg string) {
	v.errs = append(v.errs, fmt.Errorf("%s", msg))
}

func (v *validator) run() {
	v.collectImports()
	v.collectFunctions()
	v.checkMain()
	v.checkConstants()
	for _, fn := range v.file.Functions {
		v.checkStatements(fn.Body)
	}
}

func (v *validator) collectImports() {
	seen := make(map[string]bool)
	for _, imp := range v.file.Imports {
		if !knownModules[imp.Module] {
			v.errorf(imp.Pos, "unknown module %q", imp.Module)
		}
		if seen[imp.Module] {
			v.errorf(imp.Pos, "duplicate import %q", imp.Module)
		}
		seen[imp.Module] = true
		v.imports[imp.Module] = true
	}
}

func (v *validator) collectFunctions() {
	for _, fn := range v.file.Functions {
		if _, exists := v.functions[fn.Name]; exists {
			v.errorf(fn.Pos, "duplicate function %q", fn.Name)
		}
		v.functions[fn.Name] = fn.Pos
	}
}

func (v *validator) checkMain() {
	if _, ok := v.functions["main"]; !ok {
		v.err("missing required function 'main'")
	}
}

func (v *validator) checkConstants() {
	seen := make(map[string]bool)
	for _, c := range v.file.Constants {
		if seen[c.Name] {
			v.errorf(c.Pos, "duplicate constant %q", c.Name)
		}
		seen[c.Name] = true
	}
}

func (v *validator) checkStatements(stmts []parser.Stmt) {
	for _, s := range stmts {
		v.checkStmt(s)
	}
}

func (v *validator) checkStmt(s parser.Stmt) {
	switch {
	case s.Call != nil:
		if _, ok := v.functions[s.Call.Function]; !ok {
			v.errorf(s.Pos, "call to undefined function %q", s.Call.Function)
		}

	case s.Branch != nil:
		b := s.Branch
		switch b.Mode {
		case parser.BranchMatch:
			if len(b.Cases) == 0 && b.Default == nil {
				v.errorf(s.Pos, "branch: at least one case or default required")
			}
			for _, c := range b.Cases {
				v.checkStatements(c.Body)
			}
			if b.Default != nil {
				v.checkStatements(b.Default.Body)
			}
		case parser.BranchExists, parser.BranchNotExists:
			v.checkStatements(b.Body)
		}

	case s.Retry != nil:
		if s.Retry.MaxAttempts < 1 {
			v.errorf(s.Pos, "retry: max attempts must be >= 1")
		}
		if s.Retry.MaxAttempts > MaxRetryAttempts {
			v.errorf(s.Pos, "retry: %d exceeds maximum (%d)", s.Retry.MaxAttempts, MaxRetryAttempts)
		}
		v.checkStatements(s.Retry.Body)

	case s.Block != nil:
		v.checkBlock(s)
	}
}

func (v *validator) checkBlock(s parser.Stmt) {
	b := s.Block
	// Derive the module from the block kind.
	module := blockModule(b.Kind)
	if module != "" && !v.imports[module] {
		v.errorf(s.Pos, "%s: module %q not imported (add: import %s;)", b.Kind, module, module)
	}
}

// blockModule returns the module name for a block kind.
func blockModule(kind string) string {
	switch {
	case kind == "extract":
		return "extract"
	case kind == "session.send":
		return "llm"
	case len(kind) > 0:
		// "message.static" → "message", "http.GET" → "http", "llm.classify" → "llm"
		for i, c := range kind {
			if c == '.' {
				return kind[:i]
			}
		}
	}
	return ""
}
