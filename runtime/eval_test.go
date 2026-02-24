package runtime

import (
	"testing"

	"github.com/ju4n97/ork/internal/ir"
)

func TestEvalConditionEq(t *testing.T) {
	v := NewVars()
	v.Set("x", "hello")

	if !EvalCondition(ir.Condition{Var: "x", Op: ir.OpEq, Value: "hello"}, v) {
		t.Error("expected true for x == hello")
	}
	if EvalCondition(ir.Condition{Var: "x", Op: ir.OpEq, Value: "world"}, v) {
		t.Error("expected false for x == world")
	}
}

func TestEvalConditionExists(t *testing.T) {
	v := NewVars()
	v.Set("x", "1")

	if !EvalCondition(ir.Condition{Var: "x", Op: ir.OpExists}, v) {
		t.Error("expected true for x exists")
	}
	if EvalCondition(ir.Condition{Var: "y", Op: ir.OpExists}, v) {
		t.Error("expected false for y exists")
	}
	if !EvalCondition(ir.Condition{Var: "y", Op: ir.OpNotExists}, v) {
		t.Error("expected true for y not_exists")
	}
}

func TestEvalConditionNumeric(t *testing.T) {
	v := NewVars()
	v.Set("count", "5")

	if !EvalCondition(ir.Condition{Var: "count", Op: ir.OpGt, Value: "3"}, v) {
		t.Error("expected 5 > 3")
	}
	if EvalCondition(ir.Condition{Var: "count", Op: ir.OpLt, Value: "3"}, v) {
		t.Error("expected not 5 < 3")
	}
}
