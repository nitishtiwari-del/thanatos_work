package jinja

import "testing"

// Expectations below are taken from the original suite in
// src/jinja2/tests/test_tests.py and the test implementations in
// src/jinja2/tests.py.

func TestBuiltinTests(t *testing.T) {
	cases := map[string]string{
		`{{ missing is defined }}|{{ true is defined }}`:      "False|True",
		`{{ 1 is even }}|{{ 2 is even }}`:                     "False|True",
		`{{ 1 is odd }}|{{ 2 is odd }}`:                       "True|False",
		`{{ "foo" is lower }}|{{ "FOO" is lower }}`:           "True|False",
		`{{ "FOO" is upper }}|{{ "foo" is upper }}`:           "True|False",
		`{{ none is none }}|{{ false is none }}`:              "True|False",
		`{{ true is none }}|{{ 42 is none }}`:                 "False|False",
		`{{ none is true }}|{{ false is true }}`:              "False|False",
		`{{ true is true }}|{{ 0 is true }}`:                  "True|False",
		`{{ 1 is true }}|{{ 42 is true }}`:                    "False|False",
		`{{ none is false }}|{{ false is false }}`:            "False|True",
		`{{ true is false }}|{{ 0 is false }}`:                "False|False",
		`{{ 1 is false }}|{{ 42 is false }}`:                  "False|False",
		`{{ none is boolean }}|{{ false is boolean }}`:        "False|True",
		`{{ true is boolean }}|{{ 0 is boolean }}`:            "True|False",
		`{{ 1 is boolean }}|{{ 42 is boolean }}`:              "False|False",
		`{{ 0.0 is boolean }}|{{ 1.0 is boolean }}`:           "False|False",
		`{{ 3.14159 is boolean }}`:                            "False",
		`{{ none is integer }}|{{ false is integer }}`:        "False|False",
		`{{ true is integer }}|{{ 42 is integer }}`:           "False|True",
		`{{ 3.14159 is integer }}`:                            "False",
		`{{ (10 ** 100) is integer }}`:                        "True",
		`{{ none is float }}|{{ false is float }}`:            "False|False",
		`{{ true is float }}|{{ 42 is float }}`:               "False|False",
		`{{ 4.2 is float }}`:                                  "True",
		`{{ (10 ** 100) is float }}`:                          "False",
		`{{ none is number }}|{{ false is number }}`:          "False|True",
		`{{ true is number }}|{{ 42 is number }}`:             "True|True",
		`{{ 3.14159 is number }}`:                             "True",
		`{{ (10 ** 100) is number }}`:                         "True",
		`{{ none is string }}|{{ false is string }}`:          "False|False",
		`{{ true is string }}|{{ 42 is string }}`:             "False|False",
		`{{ "foo" is string }}`:                               "True",
		`{{ none is sequence }}|{{ false is sequence }}`:      "False|False",
		`{{ 42 is sequence }}|{{ "foo" is sequence }}`:        "False|True",
		`{{ [] is sequence }}|{{ [1, 2, 3] is sequence }}`:    "True|True",
		`{{ {} is sequence }}`:                                "True",
		`{{ none is mapping }}|{{ false is mapping }}`:        "False|False",
		`{{ 42 is mapping }}|{{ "foo" is mapping }}`:          "False|False",
		`{{ [] is mapping }}|{{ {} is mapping }}`:             "False|True",
		`{{ mydict is mapping }}`:                             "True",
		`{{ none is iterable }}|{{ false is iterable }}`:      "False|False",
		`{{ 42 is iterable }}|{{ "foo" is iterable }}`:        "False|True",
		`{{ [] is iterable }}|{{ {} is iterable }}`:           "True|True",
		`{{ range(5) is iterable }}`:                          "True",
		`{{ none is callable }}|{{ false is callable }}`:      "False|False",
		`{{ 42 is callable }}|{{ "foo" is callable }}`:        "False|False",
		`{{ [] is callable }}|{{ {} is callable }}`:           "False|False",
		`{{ range is callable }}`:                             "True",
		`{{ 1 is greaterthan 0 }}|{{ 0 is greaterthan 1 }}`:   "True|False",
		`{{ 0 is lessthan 1 }}|{{ 1 is lessthan 0 }}`:         "True|False",
		`{{ 2 is eq 2 }}|{{ 2 is eq 3 }}`:                     "True|False",
		`{{ 2 is ne 3 }}|{{ 2 is ne 2 }}`:                     "True|False",
		`{{ 2 is lt 3 }}|{{ 2 is lt 2 }}`:                     "True|False",
		`{{ 2 is le 2 }}|{{ 2 is le 1 }}`:                     "True|False",
		`{{ 2 is gt 1 }}|{{ 2 is gt 2 }}`:                     "True|False",
		`{{ 2 is ge 2 }}|{{ 2 is ge 3 }}`:                     "True|False",
		`{{ 1 is divisibleby(2) }}|{{ 4 is divisibleby(2) }}`: "False|True",
	}
	for src, want := range cases {
		assertVars(t, src, want, "mydict", map[string]interface{}{"a": 1})
	}
}

func TestBuiltinTestsEqualto(t *testing.T) {
	assertVars(t,
		"{{ foo is eq 12 }}|{{ foo is eq 0 }}|{{ foo is eq (3 * 4) }}|"+
			"{{ bar is eq 'baz' }}|{{ bar is eq 'zab' }}|{{ bar is eq ('ba' + 'z') }}|"+
			"{{ bar is eq bar }}|{{ bar is eq foo }}",
		"True|False|True|True|False|True|True|False",
		"foo", 12, "bar", "baz")
}

func TestBuiltinTestsSameas(t *testing.T) {
	assertVars(t, "{{ foo is sameas false }}|{{ 0 is sameas false }}",
		"True|False", "foo", false)
	assertVars(t, "{{ foo is sameas none }}", "True", "foo", nil)
}

func TestBuiltinTestsEscaped(t *testing.T) {
	assertVarsT(t, Options{Autoescape: true},
		"{{ x is escaped }}|{{ y is escaped }}", "False|True",
		"x", "foo", "y", Markup("foo"))
}

func TestBuiltinTestsIn(t *testing.T) {
	assertVars(t, `{{ "o" is in "foo" }}|{{ "foo" is in "foo" }}|{{ "b" is in "foo" }}|`+
		`{{ 1 is in ((1, 2)) }}|{{ 3 is in ((1, 2)) }}|`+
		`{{ 1 is in [1, 2] }}|{{ 3 is in [1, 2] }}|`+
		`{{ "foo" is in {"foo": 1} }}|{{ "baz" is in {"bar": 1} }}`,
		"True|True|False|True|False|True|False|True|False")
}

func TestUndefinedIsTests(t *testing.T) {
	// Undefined implements __len__ (0) and __iter__, and defines
	// __getitem__, so it counts as a sequence and as iterable; the
	// strict undefined fails both.
	assertRender(t, `{{ missing is sequence }}|{{ missing is iterable }}`, "True|True")
	assertRender(t, `{{ missing is defined }}|{{ missing is undefined }}`, "False|True")
	assertRenderT(t, Options{Undefined: StrictUndefined},
		`{{ missing is sequence }}`, "False")
	assertVarsErrorT(t, Options{Undefined: StrictUndefined},
		`{{ missing is iterable }}`, "UndefinedError", "'missing' is undefined")
}

func TestUnknownTestNames(t *testing.T) {
	assertParseError(t, `{{ x is f }}`, "TemplateAssertionError",
		"No test named 'f'.")
	assertRender(t, `{% if x is defined %}{{ x is f }}{% endif %}`, "")
	assertVarsError(t, `{% if x is defined %}{{ x is f }}{% endif %}`,
		"TemplateRuntimeError", "No test named 'f' found.", "x", 1)
}
