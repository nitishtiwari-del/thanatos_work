package mcptest

import (
	"regexp"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Equal fails when got differs from want, naming the call that produced it.
func Equal[T comparable](t *testing.T, call string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", call, got, want)
	}
}

// EqualSlice fails when the slices differ, naming the call that produced them.
func EqualSlice[T comparable](t *testing.T, call string, got, want []T) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s = %v, want %v", call, got, want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s = %v, want %v", call, got, want)
			return
		}
	}
}

// True fails when got is false, naming the call and the expectation.
func True(t *testing.T, call string, got bool) {
	t.Helper()
	if !got {
		t.Errorf("%s = false, want true", call)
	}
}

// False fails when got is true, naming the call and the expectation.
func False(t *testing.T, call string, got bool) {
	t.Helper()
	if got {
		t.Errorf("%s = true, want false", call)
	}
}

// Match fails when got does not match the pattern, naming the call.
func Match(t *testing.T, call, got, pattern string) {
	t.Helper()
	re := regexp.MustCompile(pattern)
	if !re.MatchString(got) {
		t.Errorf("%s = %q, want a match of %q", call, got, pattern)
	}
}

// Contains fails when got does not contain want, naming the call.
func Contains(t *testing.T, call, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Errorf("%s = %q, want it to contain %q", call, got, want)
	}
}

// AnyMatch fails when no element of items matches the pattern, naming the call.
func AnyMatch(t *testing.T, call string, items []string, pattern string) {
	t.Helper()
	re := regexp.MustCompile(pattern)
	for _, item := range items {
		if re.MatchString(item) {
			return
		}
	}
	t.Errorf("%s = %v, want an element matching %q", call, items, pattern)
}

// NoneMatch fails when some element of items matches the pattern, naming the call.
func NoneMatch(t *testing.T, call string, items []string, pattern string) {
	t.Helper()
	re := regexp.MustCompile(pattern)
	for _, item := range items {
		if re.MatchString(item) {
			t.Errorf("%s = %v, want no element matching %q", call, items, pattern)
			return
		}
	}
}

// StringsOf collects the string elements of a JSON array value.
func StringsOf(v jsval.Value) []string {
	out := make([]string, 0, len(v.Items()))
	for _, item := range v.Items() {
		out = append(out, item.Str())
	}
	return out
}

// IntsOf collects the number elements of a JSON array value as ints.
func IntsOf(v jsval.Value) []int {
	out := make([]int, 0, len(v.Items()))
	for _, item := range v.Items() {
		out = append(out, int(item.Num()))
	}
	return out
}

// FieldOf collects one field of every object in a JSON array value as a string.
func FieldOf(v jsval.Value, key string) []string {
	out := make([]string, 0, len(v.Items()))
	for _, item := range v.Items() {
		out = append(out, item.Get(key).Str())
	}
	return out
}
