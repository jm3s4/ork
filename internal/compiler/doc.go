// Package compiler lowers a parsed AST into the IR consumed by the runtime.
//
// The compiler is the only component that knows about both the AST and
// the concrete stdlib config types. It creates typed configs and wraps
// them in ir.Step{Block: any} for opaque dispatch by the runtime.
package compiler
