package jinja

import "testing"

// The undefined classes compare like the original: Undefined.__eq__
// compares types, so two undefined values of one class are equal, an
// undefined never equals a defined value, and StrictUndefined raises
// on every comparison.

func TestUndefinedComparisons(t *testing.T) {
	for _, kind := range []UndefinedKind{DefaultUndefined, ChainableUndefined, DebugUndefined} {
		assertKind(t, kind, `{{ x == x }}`, "True")
		assertKind(t, kind, `{{ x != x }}`, "False")
		assertKind(t, kind, `{{ x == 1 }}|{{ 1 == x }}`, "False|False")
		assertKind(t, kind, `{{ x in [1] }}`, "False")
		assertKind(t, kind, `{{ [x] == [x] }}`, "True")
		assertKind(t, kind, `{{ x < 1 }}`, "UndefinedError: 'x' is undefined")
		assertKind(t, kind, `{{ x in [1, x] }}`, "True")
	}
	assertKind(t, StrictUndefined, `{{ x == x }}`, "UndefinedError: 'x' is undefined")
	assertKind(t, StrictUndefined, `{{ x in [1] }}`, "UndefinedError: 'x' is undefined")
	assertKind(t, StrictUndefined, `{{ x < 1 }}`, "UndefinedError: 'x' is undefined")
	assertKind(t, StrictUndefined, `{{ x is defined }}`, "False")
}

// assertKind renders with the given undefined class and compares the
// result or "Class: message" with the expected text.
func assertKind(t *testing.T, kind UndefinedKind, src, want string) {
	t.Helper()
	env, err := NewEnvironment(Options{Undefined: kind})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	tpl, err := env.FromString(src, nil)
	if err != nil {
		t.Errorf("%s => parse error %v", src, err)
		return
	}
	out, rerr := tpl.Render(nil)
	if rerr != nil {
		e := rerr.(*Error)
		got := e.Class + ": " + e.Message
		if got != want {
			t.Errorf("%s (%s)\n  got  %q\n  want %q", src, kindName(kind), got, want)
		}
		return
	}
	if out != want {
		t.Errorf("%s (%s)\n  got  %q\n  want %q", src, kindName(kind), out, want)
	}
}

func kindName(kind UndefinedKind) string {
	switch kind {
	case StrictUndefined:
		return "StrictUndefined"
	case ChainableUndefined:
		return "ChainableUndefined"
	case DebugUndefined:
		return "DebugUndefined"
	}
	return "Undefined"
}
