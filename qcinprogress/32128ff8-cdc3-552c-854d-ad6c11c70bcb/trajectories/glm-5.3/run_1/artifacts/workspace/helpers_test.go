package jinja

import "testing"

// Helpers for tests that need custom environment options or that check
// parse-time failures.

// assertParseError checks that from_string raises while compiling.
func assertParseError(t *testing.T, src, class, message string) {
	t.Helper()
	env, err := NewEnvironment(Options{})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	_, perr := env.FromString(src, nil)
	if perr == nil {
		t.Errorf("%s => expected %s while parsing", src, class)
		return
	}
	e, ok := perr.(*Error)
	if !ok {
		t.Errorf("%s => non-jinja error %v", src, perr)
		return
	}
	if e.Class != class || e.Message != message {
		t.Errorf("%s\n  got  %s: %s\n  want %s: %s", src, e.Class, e.Message, class, message)
	}
}

// assertRenderT renders with the given options.
func assertRenderT(t *testing.T, opts Options, src, want string) {
	t.Helper()
	got, err := renderT(t, opts, src, nil)
	if err != nil {
		t.Errorf("%s => error %v", src, err)
		return
	}
	if got != want {
		t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
	}
}

// assertVarsT renders with the given options and a context.
func assertVarsT(t *testing.T, opts Options, src, want string, pairs ...interface{}) {
	t.Helper()
	env, err := NewEnvironment(opts)
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	tpl, err := env.FromString(src, nil)
	if err != nil {
		t.Errorf("%s => parse error %v", src, err)
		return
	}
	out, rerr := tpl.Render(testVars(t, pairs...))
	if rerr != nil {
		t.Errorf("%s => error %v", src, rerr)
		return
	}
	if out != want {
		t.Errorf("%s\n  got  %q\n  want %q", src, out, want)
	}
}

// assertVarsErrorT renders with the given options and expects the
// original's exception.
func assertVarsErrorT(t *testing.T, opts Options, src, class, message string, pairs ...interface{}) {
	t.Helper()
	env, err := NewEnvironment(opts)
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	tpl, err := env.FromString(src, nil)
	if err != nil {
		t.Errorf("%s => parse error %v", src, err)
		return
	}
	_, rerr := tpl.Render(testVars(t, pairs...))
	if rerr == nil {
		t.Errorf("%s => expected %s, rendered without error", src, class)
		return
	}
	e, ok := rerr.(*Error)
	if !ok {
		t.Errorf("%s => non-jinja error %v", src, rerr)
		return
	}
	if e.Class != class || e.Message != message {
		t.Errorf("%s\n  got  %s: %s\n  want %s: %s", src, e.Class, e.Message, class, message)
	}
}
