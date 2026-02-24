// Command ork provides CLI tools for the ork language.
//
// Usage:
//
//	ork check  <file.ork>    Validate an ork program
//	ork run    <file.ork>    Execute headless (no LLM)
//	ork dump   <file.ork>    Dump AST as JSON
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/ju4n97/ork"
	"github.com/ju4n97/ork/internal/version"
	"github.com/ju4n97/ork/runtime"
	"github.com/ju4n97/ork/stdlib"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "check":
		requireFile(3)
		cmdCheck(os.Args[2])
	case "run":
		requireFile(3)
		cmdRun(os.Args[2])
	case "dump":
		requireFile(3)
		cmdDump(os.Args[2])
	case "version":
		fmt.Printf("%s", version.String())
	case "help", "-h", "--help":
		usage()
	default:
		if strings.HasSuffix(os.Args[1], ".ork") {
			cmdCheck(os.Args[1])
		} else {
			fatal("unknown command: %s", os.Args[1])
		}
	}
}

func cmdCheck(filename string) {
	src, err := os.ReadFile(filename)
	if err != nil {
		fatal("read: %v", err)
	}

	file, err := ork.Parse(filename, src)
	if err != nil {
		fatal("parse: %v", err)
	}

	errs := ork.Validate(file)
	if len(errs) > 0 {
		fmt.Fprint(os.Stderr, ork.FormatErrors(errs))
		os.Exit(1)
	}

	fmt.Printf("✓ %s\n", filename)
	fmt.Printf("  functions: %d\n", len(file.Functions))
	fmt.Printf("  imports:   %d\n", len(file.Imports))
	fmt.Printf("  constants: %d\n", len(file.Constants))
}

func cmdRun(filename string) {
	src, err := os.ReadFile(filename)
	if err != nil {
		fatal("read: %v", err)
	}

	prog, err := ork.Build(filename, src, envMap())
	if err != nil {
		fatal("build: %v", err)
	}

	reg := runtime.NewRegistry()
	stdlib.Register(reg, stdlib.Deps{})

	rt := runtime.NewRuntime(prog, reg, nil)
	rt.SetEmit(func(ev runtime.Event) error {
		if ev.Kind == runtime.EventMessage {
			fmt.Println(ev.Content)
		}
		return nil
	})

	if err := rt.Run(context.Background()); err != nil {
		if err == runtime.ErrInputRequired {
			fmt.Println("[parked — needs user input]")
			return
		}
		fatal("run: %v", err)
	}
}

func cmdDump(filename string) {
	src, err := os.ReadFile(filename)
	if err != nil {
		fatal("read: %v", err)
	}

	file, err := ork.Parse(filename, src)
	if err != nil {
		fatal("parse: %v", err)
	}

	out, _ := json.MarshalIndent(file, "", "  ")
	fmt.Println(string(out))
}

func usage() {
	fmt.Println(`ork — deterministic AI orchestration language

Usage:
  ork check   <file.ork>   Validate program
  ork run     <file.ork>   Execute headless (no LLM)
  ork dump    <file.ork>   Dump AST as JSON
  ork version              Show version
  ork help                 Show this help`)
}

func requireFile(min int) {
	if len(os.Args) < min {
		fatal("usage: ork %s <file.ork>", os.Args[1])
	}
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ork: "+format+"\n", args...)
	os.Exit(1)
}

func envMap() map[string]string {
	m := map[string]string{}
	for _, e := range os.Environ() {
		if i := strings.IndexByte(e, '='); i >= 0 {
			m[e[:i]] = e[i+1:]
		}
	}
	return m
}
