package runtime

import "strings"

// Vars is the runtime variable store. All values are strings.
// Keys use dot notation for namespacing (e.g. "appointment.date").
type Vars struct {
	m map[string]string
}

// NewVars returns an empty variable store.
func NewVars() *Vars {
	return &Vars{m: map[string]string{}}
}

// Set writes a variable.
func (v *Vars) Set(key, value string) { v.m[key] = value }

// Get returns the value and whether it exists.
func (v *Vars) Get(key string) (string, bool) {
	val, ok := v.m[key]
	return val, ok
}

// Str returns the value or "" if unset.
func (v *Vars) Str(key string) string { return v.m[key] }

// Has returns true if the key is set and non-empty.
func (v *Vars) Has(key string) bool {
	val, ok := v.m[key]
	return ok && val != ""
}

// Delete removes a variable.
func (v *Vars) Delete(key string) { delete(v.m, key) }

// All returns a snapshot.
func (v *Vars) All() map[string]string {
	out := make(map[string]string, len(v.m))
	for k, val := range v.m {
		out[k] = val
	}
	return out
}

// TotalBytes returns the aggregate byte size of all stored values.
func (v *Vars) TotalBytes() int {
	n := 0
	for _, val := range v.m {
		n += len(val)
	}
	return n
}

// Interpolate replaces all {{key}} occurrences with their values.
// Unknown keys are left as-is.
func (v *Vars) Interpolate(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	for {
		start := strings.Index(s, "{{")
		if start == -1 {
			b.WriteString(s)
			break
		}
		end := strings.Index(s[start:], "}}")
		if end == -1 {
			b.WriteString(s)
			break
		}
		end += start

		b.WriteString(s[:start])
		key := strings.TrimSpace(s[start+2 : end])
		if val, ok := v.m[key]; ok {
			b.WriteString(val)
		} else {
			b.WriteString(s[start : end+2])
		}
		s = s[end+2:]
	}
	return b.String()
}
