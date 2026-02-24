// Package ork is a deterministic orchestration language for AI agents.
//
// An ork program (.ork file) describes a conversational workflow using a
// minimal DSL. Programs are parsed, validated, compiled to an IR, and
// executed by a bounded runtime.
//
// Quick start:
//
//	src, _ := os.ReadFile("workflow.ork")
//	prog, _ := ork.Build("workflow.ork", src, nil)
//	reg := runtime.NewRegistry()
//	stdlib.Register(reg, stdlib.Deps{LLM: myLLM})
//	rt := runtime.NewRuntime(prog, reg, nil)
//	rt.Run(ctx)
package ork

import (
	"fmt"

	"github.com/ju4n97/ork/internal/compiler"
	"github.com/ju4n97/ork/internal/ir"
	"github.com/ju4n97/ork/internal/parser"
	"github.com/ju4n97/ork/internal/semantic"
)

// Build is the full pipeline: parse -> validate -> compile.
// Returns the compiled Program or the first error encountered.
//
// env is a map of environment variable values for const env("KEY") decls.
func Build(filename string, src []byte, env map[string]string) (ir.Program, error) {
	file, err := parser.Parse(filename, src)
	if err != nil {
		return ir.Program{}, err
	}

	if errs := semantic.Validate(file); len(errs) > 0 {
		return ir.Program{}, errs[0]
	}

	return compiler.Compile(file, env)
}

// Parse parses an .ork source file into an AST.
func Parse(filename string, src []byte) (*parser.File, error) {
	return parser.Parse(filename, src)
}

// Validate performs semantic validation on a parsed AST.
func Validate(file *parser.File) []error {
	return semantic.Validate(file)
}

// Compile transforms a validated AST into the IR.
func Compile(file *parser.File, env map[string]string) (ir.Program, error) {
	return compiler.Compile(file, env)
}

// FormatErrors formats a list of errors as a single string.
func FormatErrors(errs []error) string {
	if len(errs) == 0 {
		return ""
	}
	if len(errs) == 1 {
		return errs[0].Error()
	}
	msg := fmt.Sprintf("%d errors:\n", len(errs))
	for _, e := range errs {
		msg += "  - " + e.Error() + "\n"
	}
	return msg
}
