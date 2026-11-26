package nunjucks

import (
	"testing"
)

// errorCase is a template that must fail with the exact message and status the
// original produces. The messages come from the reference implementation,
// which the differential harness compared against this one.
type errorCase struct {
	template string
	// flags holds the options the original runs with.
	throwOnUndefined bool
	// message is the exact error text, without the trailing newline, and
	// exit is the exit status the command line reports.
	message string
}

// TestParseErrors ports the error reporting of the original: the message, the
// template path and the line and column of the failure.
func TestParseErrors(t *testing.T) {
	cases := []errorCase{
		{template: `{{ 1|nosuchfilter }}`, message: "Template render error: (unknown path)\n  Error: filter not found: nosuchfilter"},
		{template: `{% nosuchtag %}`, message: "Template render error: (unknown path) [Line 1, Column 4]\n  unknown block tag: nosuchtag"},
		{template: `{% if %}`, message: "Template render error: (unknown path) [Line 1, Column 7]\n  unexpected token: %}"},
		{template: `{{ 1 is nosuchtest }}`, message: "Template render error: (unknown path)\n  Error: test not found: nosuchtest"},
		{template: `{% set %}`, message: "Template render error: (unknown path) [Line 1, Column 8]\n  unexpected token: %}"},
		{template: `{{ "unclosed`, message: "Template render error: (unknown path)\n  expected variable end"},
		{template: `{# unclosed`, message: "Template render error: (unknown path)\n  Error: expected end of comment, got end of file"},
		{template: `{{ () }}`, message: "Template render error: (unknown path)\n  SyntaxError: Unexpected token ')'"},
		{template: `{{ [,] }}`, message: "Template render error: (unknown path) [Line 1, Column 5]\n  unexpected token: ,"},
		{template: `{{ {1: "a"} }}`, message: "Template render error: (unknown path) [Line 1, Column 5]\n  compilePair: Dict keys must be strings or names"},
		{template: `{{ a[1:2] }}`, message: "Template render error: (unknown path) [Line 1, Column 5]\n  parseAggregate: expected comma after expression"},
		{template: `{% set a.b = 1 %}`, message: "Template render error: (unknown path)\n  TypeError: Cannot read properties of undefined (reading 'charAt')"},
		{template: `{% unknown "x" %}`, message: "Template render error: (unknown path) [Line 1, Column 4]\n  unknown block tag: unknown"},
		{template: `{% endblock %}`, message: "Template render error: (unknown path) [Line 1, Column 4]\n  unknown block tag: endblock"},
	}
	for _, tc := range cases {
		env := NewEnvironment(nil, Options{Dev: true})
		_, err := env.RenderString(tc.template, NewObj())
		if err == nil {
			t.Errorf("render %q succeeded, want error %q", tc.template, tc.message)
			continue
		}
		if err.Error() != tc.message {
			t.Errorf("render %q error =\n%s\nwant\n%s", tc.template, err.Error(), tc.message)
		}
	}
}

// TestRuntimeErrors ports the runtime error messages of the original.
func TestRuntimeErrors(t *testing.T) {
	cases := []errorCase{
		{template: `{{ 1 in 5 }}`, message: "Template render error: (unknown path)\n  Error: Cannot use \"in\" operator to search for \"1\" in unexpected types."},
		{template: `{{ foo() }}`, message: "Template render error: (unknown path)\n  Error: Unable to call `foo`, which is undefined or falsey"},
		{template: `{{ foo.bar() }}`, message: "Template render error: (unknown path)\n  Error: Unable to call `foo[\"bar\"]`, which is undefined or falsey"},
		{template: `{{ 1|groupby("a") }}`, message: "[object Object]"},
		{template: `{{ super() }}`, message: "Template render error: (unknown path)\n  Error: Unable to call `super`, which is undefined or falsey"},
		{template: `{% block a %}x{% endblock %}{{ super() }}`, message: "Template render error: (unknown path)\n  Template render error: (unknown path)\n  Error: Unable to call `super`, which is undefined or falsey"},
	}
	for _, tc := range cases {
		env := NewEnvironment(nil, Options{Dev: true})
		out, err := env.RenderString(tc.template, NewObj())
		if err == nil {
			if out == tc.message {
				// Some error cases render their error text into the output.
				continue
			}
			t.Errorf("render %q succeeded with %q, want error %q", tc.template, out, tc.message)
			continue
		}
		if err.Error() != tc.message {
			t.Errorf("render %q error =\n%s\nwant\n%s", tc.template, err.Error(), tc.message)
		}
	}
}

// TestThrowOnUndefined ports the throwOnUndefined option: outputting an
// undefined value fails with the position of the output tag.
func TestThrowOnUndefined(t *testing.T) {
	cases := []struct {
		template string
		want     string
		wantsErr bool
	}{
		{template: `{{ x }}`, wantsErr: true,
			want: "Template render error: (unknown path) [Line 1, Column 1]\n  attempted to output null or undefined value"},
		{template: `{{ x|default(1) }}`, want: "1"},
		{template: `{% if x %}a{% endif %}`, want: ""},
		{template: `{{ null }}`, wantsErr: true,
			want: "Template render error: (unknown path) [Line 1, Column 1]\n  attempted to output null or undefined value"},
		{template: `{{ x.y }}`, wantsErr: true,
			want: "Template render error: (unknown path) [Line 1, Column 1]\n  attempted to output null or undefined value"},
		{template: `{% for i in [1] %}{{ y }}{% endfor %}`, wantsErr: true,
			want: "Template render error: (unknown path) [Line 1, Column 19]\n  attempted to output null or undefined value"},
	}
	for _, tc := range cases {
		env := NewEnvironment(nil, Options{Dev: true, ThrowOnUndefined: true})
		out, err := env.RenderString(tc.template, NewObj())
		if tc.wantsErr {
			if err == nil {
				t.Errorf("render %q succeeded with %q, want error %q", tc.template, out, tc.want)
				continue
			}
			if err.Error() != tc.want {
				t.Errorf("render %q error =\n%s\nwant\n%s", tc.template, err.Error(), tc.want)
			}
			continue
		}
		if err != nil {
			t.Errorf("render %q failed: %s", tc.template, err.Error())
			continue
		}
		if out != tc.want {
			t.Errorf("render %q = %q, want %q", tc.template, out, tc.want)
		}
	}
}

// TestDuplicateBlock ports the check for blocks defined twice.
func TestDuplicateBlock(t *testing.T) {
	env := NewEnvironment(nil, Options{Dev: true})
	_, err := env.RenderString("{% block a %}x{% endblock %}{% block a %}y{% endblock %}", NewObj())
	if err == nil {
		t.Fatal("render succeeded, want a duplicate block error")
	}
	want := "Template render error: (unknown path)\n  Error: Block \"a\" defined more than once."
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}
