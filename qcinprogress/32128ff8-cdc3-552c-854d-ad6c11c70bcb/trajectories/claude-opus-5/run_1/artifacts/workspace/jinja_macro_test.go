package jinja

import "testing"

func TestMacrosAndBlocks(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{% set x %}{{ 'a' }}b{% endset %}{{ x }}", "ab"},
		{"{% set x | upper %}ab{% endset %}{{ x }}", "AB"},
		{"{% filter replace('a', 'b') %}aa{% endfilter %}", "bb"},
		{"{% macro m() %}{{ caller('x') }}{% endmacro %}{% call(v) m() %}[{{ v }}]{% endcall %}", "[x]"},
		{"{% macro outer() %}{% macro inner() %}i{% endmacro %}{{ inner() }}{% endmacro %}{{ outer() }}", "i"},
		{"{% macro fact(n) %}{% if n > 1 %}{{ n * fact(n - 1)|int }}{% else %}1{% endif %}{% endmacro %}{{ fact(4) }}",
			"24"},
		{"{% macro m(a, b, c=3) %}{{ a }}{{ b }}{{ c }}{% endmacro %}{{ m(1, b=2) }}", "123"},
		{"{{ ['a', 'b']|map('replace', 'a', 'x')|list }}", "['x', 'b']"},
		{"{% for a in [1, 2] %}{% for b in [1] %}{{ loop.depth }}{{ loop.depth0 }}{% endfor %}{% endfor %}", "1010"},
		{"{% macro m() %}{{ varargs|length }}{% endmacro %}{{ m(1, 2, 3) }}", "3"},
		{"{% macro m(caller=none) %}{{ caller }}{% endmacro %}{{ m() }}", "None"},
	}, NewDict())

	// A macro that mentions caller in the arg list without a default is a
	// compile time error.
	_, err := e.FromString("{% macro m(caller) %}{{ caller() }}{% endmacro %}", nil)
	if err == nil {
		t.Error("expected caller assertion error")
	} else if je := err.(*Error); je.Class != "TemplateAssertionError" {
		t.Errorf("caller: got %s: %s", je.Class, je.Message)
	}
}

func TestCombinedFeatures(t *testing.T) {
	loader := DictLoader(map[string]string{
		"macros.html": "{% macro field(name, value='') %}<input name=\"{{ name }}\" value=\"{{ value }}\">{% endmacro %}",
		"form.html": `{% import 'macros.html' as f %}
{%- for name, value in fields|items %}
{{- f.field(name, value) }}
{%- endfor %}`,
	})
	e := mustEnv(t, Options{Loader: loader, Autoescape: true})
	tmpl, err := e.GetTemplate("form.html", nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := NewDict()
	fields.setStr("a", Str("<x>"))
	fields.setStr("b", Int(2))
	vars := NewDict()
	vars.setStr("fields", fields)
	out, err := tmpl.Render(vars)
	if err != nil {
		t.Fatal(err)
	}
	want := "<input name=\"a\" value=\"&lt;x&gt;\"><input name=\"b\" value=\"2\">"
	if out != want {
		t.Errorf("got %q want %q", out, want)
	}
}

func TestSandboxEscapes(t *testing.T) {
	sb, err := NewSandboxedEnvironment(Options{})
	if err != nil {
		t.Fatal(err)
	}
	vars := NewDict()
	vars.setStr("s", Str("x"))
	checkRenders(t, sb, []renderCase{
		{"{{ s.__class__ }}", ""},
		{"{{ s.upper() }}", "X"},
		{"{{ range(3)|list }}", "[0, 1, 2]"},
		{"{{ '{0.__class__}'.format(s) }}", ""},
	}, vars)

	if _, err := render(t, sb, "{{ s.__class__.__name__ }}", vars); err == nil {
		t.Error("expected SecurityError")
	} else if je := err.(*Error); je.Class != "SecurityError" {
		t.Errorf("sandbox escape: got %s: %s", je.Class, je.Message)
	}

	if _, err := render(t, sb, "{{ range(1000000) }}", vars); err == nil {
		t.Error("expected range overflow error")
	} else if je := err.(*Error); je.Class != "OverflowError" {
		t.Errorf("safe_range: got %s: %s", je.Class, je.Message)
	}
}
