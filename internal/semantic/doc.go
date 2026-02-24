// Package semantic performs validation on a parsed AST.
//
// It checks imports, function references, duplicate declarations,
// and structural completeness. It does NOT validate stdlib block
// fields; that is the compiler's responsibility when it lowers
// AST blocks to their concrete config types.
package semantic
