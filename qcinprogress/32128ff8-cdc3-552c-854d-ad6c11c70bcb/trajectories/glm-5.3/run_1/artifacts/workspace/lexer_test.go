package jinja

import "testing"

func TestLexStrip(t *testing.T) {
	env, err := NewEnvironment(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, src := range []string{
		"a\n  {%- if true %}\n  b\n  {%- endif %}\n  c",
		"X{%- if true %}Y{%- endif %}Z",
		"a  {%- if true %}b{%- endif %}",
	} {
		toks, lerr := newLexer(env).tokenize(src, "")
		if lerr != nil {
			t.Fatalf("lex error: %v", lerr)
		}
		t.Logf("=== %q", src)
		for _, tok := range toks {
			t.Logf("%d %s %q", tok.lineno, tok.typ, tok.val)
		}
	}
}
