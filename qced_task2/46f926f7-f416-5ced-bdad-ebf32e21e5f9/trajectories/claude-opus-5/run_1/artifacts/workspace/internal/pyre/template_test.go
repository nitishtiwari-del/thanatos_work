package pyre

import (
	"errors"
	"regexp"
	"testing"

	"github.com/phfaist/pylatexenc"
)

func expand(t *testing.T, pattern, template, input string) (string, error) {
	t.Helper()
	re := regexp.MustCompile(pattern)
	loc := re.FindStringSubmatchIndex(input)
	if loc == nil {
		t.Fatalf("pattern %q does not match %q", pattern, input)
	}
	n := len(loc) / 2
	groups := make([]string, n)
	present := make([]bool, n)
	for i := 0; i < n; i++ {
		if loc[2*i] >= 0 {
			groups[i] = input[loc[2*i]:loc[2*i+1]]
			present[i] = true
		}
	}
	idx := map[string]int{}
	for i, name := range re.SubexpNames() {
		if name != "" {
			idx[name] = i
		}
	}
	items, err := ParseTemplate(template, re.NumSubexp(), idx)
	if err != nil {
		return "", err
	}
	return Expand(items, groups, present)
}

func TestExpandTemplate(t *testing.T) {
	cases := []struct {
		pattern, template, input, want string
	}{
		{`([a-z])([0-9])`, `\2\1`, "x1", "1x"},
		{`([a-z])([0-9])`, `\g<2>-\g<1>`, "x1", "1-x"},
		{`[A-Z]+`, `{\g<0>}`, "AB", "{AB}"},
		{`(?P<a>[a-z])`, `[\g<a>]`, "q", "[q]"},
		{`x`, `\\ldots`, "x", `\ldots`},
		{`x`, `a\nb\tc`, "x", "a\nb\tc"},
		{`x`, `\-`, "x", `\-`},
		{`x`, `\101`, "x", "A"},
		{`x`, `no escapes`, "x", "no escapes"},
	}
	for _, c := range cases {
		got, err := expand(t, c.pattern, c.template, c.input)
		if err != nil {
			t.Errorf("template %q: %v", c.template, err)
			continue
		}
		if got != c.want {
			t.Errorf("template %q: got %q, want %q", c.template, got, c.want)
		}
	}
}

func TestTemplateErrors(t *testing.T) {
	cases := []struct {
		template string
		class    string
		message  string
	}{
		{`\1`, "error", "invalid group reference 1 at position 1"},
		{`\q`, "error", `bad escape \q at position 0`},
		{`\g`, "error", "missing < at position 2"},
		{`\g<x>`, "IndexError", "unknown group name 'x'"},
		{`\g<`, "error", "missing group name at position 3"},
	}
	for _, c := range cases {
		_, err := expand(t, `x`, c.template, "x")
		var be *pylatexenc.BuiltinError
		if !errors.As(err, &be) {
			t.Errorf("template %q: expected a BuiltinError, got %v", c.template, err)
			continue
		}
		if be.Class != c.class || be.Message != c.message {
			t.Errorf("template %q: got %s: %s, want %s: %s", c.template, be.Class,
				be.Message, c.class, c.message)
		}
	}
}

func TestUnmatchedGroup(t *testing.T) {
	_, err := expand(t, `(a)|(b)`, `\2`, "a")
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "error" || be.Message != "unmatched group" {
		t.Errorf("unexpected error %+v", be)
	}
}
