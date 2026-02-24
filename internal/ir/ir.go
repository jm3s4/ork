package ir

// Program is the compiled, immutable output of the compiler.
type Program struct {
	Main      []Step
	Functions map[string][]Step
}

// Step is the atomic unit of execution.
type Step struct {
	Kind string

	// Built-in control flow. Exactly one is set for built-in kinds.
	Assign *Assign
	Exit   *Exit
	Branch *Branch
	Match  *Match
	Retry  *Retry
	Call   *Call

	// Stdlib blocks. Set when Kind is not a built-in.
	// The concrete type is owned by the stdlib package that registered it.
	// The runtime never inspects this; it passes it opaquely to the executor.
	Block any
}

// Built-in step kinds. These are handled directly by the runtime engine.
const (
	KindAssign = "assign"
	KindExit   = "exit"
	KindBranch = "branch"
	KindMatch  = "match"
	KindRetry  = "retry"
	KindCall   = "call"
)

// IsBuiltinKind reports whether kind is handled by the runtime engine.
func IsBuiltinKind(kind string) bool {
	switch kind {
	case KindAssign, KindExit, KindBranch, KindMatch, KindRetry, KindCall:
		return true
	}
	return false
}

// Assign writes one or more variables.
type Assign struct {
	Pairs []AssignPair
}

// AssignPair is a single key = value write. Value supports {{interpolation}}.
type AssignPair struct {
	Key   string
	Value string
}

// Exit terminates the program with an optional farewell message.
type Exit struct {
	Message string // supports {{interpolation}}
}

// Branch evaluates a binary condition and executes one of two paths.
type Branch struct {
	Cond Condition
	Then []Step
	Else []Step
}

// Match evaluates a variable against literal cases.
// At most one case fires. If none match, Default runs.
type Match struct {
	Var     string
	Cases   []MatchCase
	Default []Step
}

// MatchCase is a single arm in a Match.
type MatchCase struct {
	Value string
	Body  []Step
}

// Retry executes Body, then re-executes while Cond holds and
// attempts < MaxAttempts. Total executions = 1 + up to MaxAttempts.
type Retry struct {
	Cond        Condition
	Body        []Step
	MaxAttempts int // mandatory, enforced at compile time
}

// Call invokes a named function.
type Call struct {
	Func string
}

// --- Conditions ---

// Op is a comparison operator.
type Op int

// Predefined comparison operators.
const (
	OpEq        Op = iota + 1 // ==
	OpNeq                     // !=
	OpGt                      // >
	OpLt                      // <
	OpGte                     // >=
	OpLte                     // <=
	OpExists                  // set and non-empty
	OpNotExists               // unset or empty
)

// Condition is a deterministic variable test.
type Condition struct {
	Var   string
	Op    Op
	Value string // ignored for Exists/NotExists
}

// ParseOp converts a string operator to Op.
func ParseOp(s string) (Op, bool) {
	switch s {
	case "==", "eq":
		return OpEq, true
	case "!=", "neq":
		return OpNeq, true
	case ">", "gt":
		return OpGt, true
	case "<", "lt":
		return OpLt, true
	case ">=", "gte":
		return OpGte, true
	case "<=", "lte":
		return OpLte, true
	case "exists":
		return OpExists, true
	case "not_exists":
		return OpNotExists, true
	default:
		return 0, false
	}
}
