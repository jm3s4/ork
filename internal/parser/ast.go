package parser

import "github.com/ju4n97/ork/internal/lexer"

// File is the root AST node.
type File struct {
	Imports   []ImportDecl
	Constants []ConstDecl
	Functions []FuncDecl
}

// ImportDecl: import message;
type ImportDecl struct {
	Module string
	Pos    lexer.Pos
}

// ConstDecl: const KEY = "value"; | const KEY = env("VAR");
type ConstDecl struct {
	Name  string
	Value string
	IsEnv bool
	Pos   lexer.Pos
}

// FuncDecl: fn main() { ... }
type FuncDecl struct {
	Name string
	Body []Stmt
	Pos  lexer.Pos
}

// Stmt is the union type for all executable statements.
// Exactly one field is non-nil.
type Stmt struct {
	Pos lexer.Pos

	Let    *LetStmt
	Call   *CallStmt
	Exit   *ExitStmt
	Branch *BranchStmt
	Retry  *RetryStmt
	Block  *BlockStmt // all stdlib block invocations
}

// --- Control flow ---

// LetStmt: let name = "value";
type LetStmt struct {
	Name  string
	Value string
}

// CallStmt: call function();
type CallStmt struct {
	Function string
}

// ExitStmt: exit("message");
type ExitStmt struct {
	Message string
}

// BranchStmt covers three modes:
//   - Match:     branch x { case "a" { ... } default { ... } }
//   - Exists:    branch x exists { ... }
//   - NotExists: branch x not_exists { ... }
type BranchStmt struct {
	Variable string
	Mode     BranchMode
	Cases    []CaseClause   // Match mode
	Default  *DefaultClause // Match mode
	Body     []Stmt         // Exists/NotExists mode
}

type BranchMode int

const (
	BranchMatch BranchMode = iota
	BranchExists
	BranchNotExists
)

type CaseClause struct {
	Value string
	Body  []Stmt
	Pos   lexer.Pos
}

type DefaultClause struct {
	Body []Stmt
	Pos  lexer.Pos
}

// RetryStmt: retry 3 when x == "y" { ... }
type RetryStmt struct {
	MaxAttempts int
	Left        string // dotted identifier
	Op          string // ==, !=, etc.
	Right       string // string literal
	Body        []Stmt
}

// --- Stdlib blocks (generic representation) ---

// BlockStmt is the universal representation for all stdlib block invocations.
// The parser does not know what blocks exist; it parses the syntactic form
// and the compiler + semantic pass interpret the meaning.
//
// Syntactic forms covered:
//
//	module.method name? { fields... }    → Kind="module.method", Name=name
//	name.send { fields... }             → Kind="send", Name=name (session.send)
type BlockStmt struct {
	Kind   string                       // e.g. "message.static", "http.get", "llm.classify"
	Name   string                       // optional block name (e.g. "intent", "professionals")
	Fields map[string]string            // simple key=value fields
	Schema []SchemaField                // for extract blocks
	Array  map[string][]string          // array fields (e.g. labels)
	Sub    map[string]map[string]string // nested blocks (e.g. headers)
}

// SchemaField is a field within an extract schema block.
type SchemaField struct {
	Name   string
	Fields map[string]string
	Pos    lexer.Pos
}
