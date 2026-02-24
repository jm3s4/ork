package runtime

import "testing"

func TestVarsBasic(t *testing.T) {
	t.Parallel()

	v := NewVars()
	v.Set("x", "1")

	if got := v.Str("x"); got != "1" {
		t.Errorf("Str(x) = %q, want %q", got, "1")
	}
	if !v.Has("x") {
		t.Error("Has(x) = false")
	}
	if v.Has("y") {
		t.Error("Has(y) = true")
	}
}

func TestVarsInterpolate(t *testing.T) {
	t.Parallel()

	v := NewVars()
	v.Set("name", "Juan")
	v.Set("day", "Monday")

	got := v.Interpolate("Hello {{name}}, today is {{day}}.")
	want := "Hello Juan, today is Monday."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestVarsInterpolateUnknown(t *testing.T) {
	t.Parallel()

	v := NewVars()
	got := v.Interpolate("Hello {{unknown}}")
	want := "Hello {{unknown}}"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestVarsDotted(t *testing.T) {
	t.Parallel()

	v := NewVars()
	v.Set("patient.id", "123")
	v.Set("patient.name", "Ana")

	got := v.Interpolate("Patient: {{patient.name}} ({{patient.id}})")
	want := "Patient: Ana (123)"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
