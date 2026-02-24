package runtime

import (
	"strconv"

	"github.com/ju4n97/ork/internal/ir"
)

// EvalCondition evaluates a Condition against the variable store.
func EvalCondition(c ir.Condition, vars *Vars) bool {
	switch c.Op {
	case ir.OpExists:
		return vars.Has(c.Var)
	case ir.OpNotExists:
		return !vars.Has(c.Var)
	case ir.OpEq:
		return vars.Str(c.Var) == c.Value
	case ir.OpNeq:
		return vars.Str(c.Var) != c.Value
	case ir.OpGt, ir.OpLt, ir.OpGte, ir.OpLte:
		lhs, err1 := strconv.ParseFloat(vars.Str(c.Var), 64)
		rhs, err2 := strconv.ParseFloat(c.Value, 64)
		if err1 != nil || err2 != nil {
			return false
		}
		switch c.Op {
		case ir.OpGt:
			return lhs > rhs
		case ir.OpLt:
			return lhs < rhs
		case ir.OpGte:
			return lhs >= rhs
		case ir.OpLte:
			return lhs <= rhs
		}
	}
	return false
}
