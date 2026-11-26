package jinja

import "testing"

// The sandboxed environments follow the original's sandbox module: unsafe
// attributes become undefined values whose failure raises SecurityError,
// and str.format is wrapped in a sandboxing function.

func TestSandboxUnsafe(t *testing.T) {
	sbox, err := NewSandboxedEnvironment(Options{Autoescape: true})
	if err != nil {
		t.Fatal(err)
	}
	immut, err := NewImmutableSandboxedEnvironment(Options{Autoescape: true})
	if err != nil {
		t.Fatal(err)
	}
	vars := NewDict()
	vars.Set(Str("l"), List(Int(1)))
	vars.Set(Str("s"), Str("abc"))
	renderSandbox := func(env *Environment, src string) (string, error) {
		tpl, perr := env.FromString(src, nil)
		if perr != nil {
			return "", perr
		}
		out, rerr := tpl.Render(vars)
		return out, rerr
	}
	errOfClass := func(e error) *Error {
		if pe, ok := e.(*Error); ok {
			return pe
		}
		return nil
	}
	// the regular sandbox reads safe methods and safe item access;
	// the environment autoescapes, so the function repr is escaped
	cases := map[string]string{
		`{{ s.upper() }}`:       "ABC",
		`{{ l.0 }}`:             "1",
		`{{ l.__class__ }}`:     "",
		`{{ l.__len__ }}`:       "",
		`{{ s.format }}`:        "&lt;function format at 0x0&gt;",
		`{{ 'x{}'.format(l) }}`: "x[1]",
	}
	for src, want := range cases {
		got, rerr := renderSandbox(sbox, src)
		if rerr != nil {
			t.Errorf("sandbox %s => %v", src, rerr)
			continue
		}
		if got != want {
			t.Errorf("sandbox %s\n  got  %q\n  want %q", src, got, want)
		}
	}
	// the append method is a safe attribute in the regular sandbox
	if got, e := renderSandbox(sbox, `{{ l.append is defined }}`); e != nil || got != "True" {
		t.Errorf("sandbox append defined => %q %v", got, e)
	}
	// calling an unsafe attribute raises SecurityError through the
	// undefined value the sandbox returns
	_, rerr := renderSandbox(immut, `{{ l.append(2) }}`)
	if pe := errOfClass(rerr); pe == nil || pe.Class != "SecurityError" ||
		pe.Message != "access to attribute 'append' of 'list' object is unsafe." {
		t.Errorf("immutable append => %v", rerr)
	}
	// the immutable sandbox blocks the mutating methods of list, dict
	// and set but not safe methods
	for _, src := range []string{`{{ l.pop() }}`, `{{ l.append(1) }}`} {
		_, e := renderSandbox(immut, src)
		if pe := errOfClass(e); pe == nil || pe.Class != "SecurityError" {
			t.Errorf("immutable %s => %v, want SecurityError", src, e)
		}
	}
	if got, e := renderSandbox(immut, `{{ s.upper() }}`); e != nil || got != "ABC" {
		t.Errorf("immutable upper => %q %v", got, e)
	}
	// a strict undefined sandbox raises on the unsafe undefined itself
	strict, err := NewSandboxedEnvironment(Options{Undefined: StrictUndefined})
	if err != nil {
		t.Fatal(err)
	}
	if _, e := renderSandbox(strict, `{{ l.__class__ }}`); errOfClass(e) == nil ||
		errOfClass(e).Class != "SecurityError" {
		t.Errorf("strict sandbox unsafe attr => %v", e)
	}
}
