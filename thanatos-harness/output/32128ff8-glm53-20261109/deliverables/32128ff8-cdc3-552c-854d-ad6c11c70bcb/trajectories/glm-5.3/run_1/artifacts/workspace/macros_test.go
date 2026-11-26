package jinja

import "testing"

// Macros follow the original's runtime.Macro: the signature errors name
// the macro, the call block's macro has no name (None), and varargs and
// kwargs come from the special names.

func TestMacroSignatures(t *testing.T) {
	cases := map[string]string{
		"{% macro m(a, b=2) %}{{ a }}|{{ b }}{% endmacro %}{{ m(1) }}|{{ m(1, 3) }}":                      "1|2|1|3",
		"{% macro m(a, b=2) %}{{ a }}|{{ b }}{% endmacro %}{{ m(b=3, a=4) }}":                             "4|3",
		"{% macro m() %}x{% endmacro %}{{ m() }}|{{ m }}|{{ m.name }}":                                    "x|<Macro 'm'>|m",
		"{% macro m() %}{{ varargs|length }}|{{ kwargs|list }}{% endmacro %}{{ m(1, 2, x=3) }}":           "2|['x']",
		"{% macro m() %}{{ caller is defined }}{% endmacro %}{{ m() }}":                                   "False",
		"{% set x = 5 %}{% macro m() %}{{ x }}{% endmacro %}{{ m() }}":                                    "5",
		"{% macro m(x) %}{{ x }}{% endmacro %}{% set x = 9 %}{{ m(x) }}":                                  "9",
		"{% macro outer(a) %}[{{ caller() }}]{% endmacro %}{% call (b) outer(1) %}v={{ b }}{% endcall %}": "[v=]",
		"{% macro m(a) %}{{ caller(a) }}{% endmacro %}{% call (x) m(5) %}{{ x }}{% endcall %}":            "5",
		"{% macro m() %}{% for i in [1, 2] %}{{ i }}{% endfor %}{% endmacro %}{{ m() }}{{ m() }}":         "1212",
		"{% macro m(a, b=2, c=3) %}{{ a }},{{ b }},{{ c }}{% endmacro %}{{ m() }}":                        ",2,3",
		// a missing argument without a default is undefined
		"{% macro m(a, b) %}{{ a }}{{ b }}{% endmacro %}{{ m(1) }}":     "1",
		"{% macro m(a, b) %}{{ b is defined }}{% endmacro %}{{ m(1) }}": "False",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
	errCases := map[string]string{
		"{% macro m(a) %}{{ a }}{% endmacro %}{{ m(1, 2) }}":                           "TypeError: macro 'm' takes not more than 1 argument(s)",
		"{% macro m(a) %}{{ a }}{% endmacro %}{{ m(b=1) }}":                            "TypeError: macro 'm' takes no keyword argument 'b'",
		"{% macro m(a) %}[{{ caller(1) }}]{% endmacro %}{% call m(2) %}x{% endcall %}": "TypeError: macro None takes not more than 0 argument(s)",
		"{% macro m() %}{{ caller() }}{% endmacro %}{{ m() }}":                         "UndefinedError: No caller defined",
	}
	for src, want := range errCases {
		assertErrorStr(t, src, want)
	}
	// a strict environment raises with the parameter hint
	assertVarsErrorT(t, Options{Undefined: StrictUndefined},
		"{% macro m(a, b) %}{{ a }}{{ b }}{% endmacro %}{{ m(1) }}",
		"UndefinedError", "parameter 'b' was not provided")
	// *args syntax is not part of the macro signature
	assertErrorStr(t, "{% macro m(a, *args) %}x{% endmacro %}",
		"TemplateSyntaxError: expected token 'name', got '*'")
}
