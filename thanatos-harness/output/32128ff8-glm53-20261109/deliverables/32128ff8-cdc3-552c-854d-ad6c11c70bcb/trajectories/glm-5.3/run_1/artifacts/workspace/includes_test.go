package jinja

import "testing"

// Imports, includes and inheritance follow the original's loaders and
// scoping: included templates see the including context, imported
// templates do not, and extends ignores content outside blocks.

func TestImportsAndIncludes(t *testing.T) {
	env, err := NewEnvironment(Options{Loader: DictLoader(map[string]string{
		"macros.html": "{% macro hi(name) %}Hi {{ name }}{% endmacro %}{% set greeting = 'hello' %}",
		"inc.txt":     "included: {{ x }}",
		"parent.html": "{% block body %}P{% endblock %}-{{ a }}",
		"child.html":  "{% extends 'parent.html' %}{% block body %}C[{{ super() }}]{% endblock %}",
	})})
	if err != nil {
		t.Fatal(err)
	}
	vars := NewDict()
	vars.Set(Str("x"), Int(1))
	vars.Set(Str("a"), Int(2))
	cases := map[string]string{
		"{% import 'macros.html' as m %}{{ m.hi('x') }}|{{ m.greeting }}":          "Hi x|hello",
		"{% from 'macros.html' import hi, greeting %}{{ hi('y') }}|{{ greeting }}": "Hi y|hello",
		"{% from 'macros.html' import hi as h %}{{ h('z') }}":                      "Hi z",
		"{% include 'inc.txt' %}":                                                  "included: 1",
		"{% set x = 5 %}{% include 'inc.txt' %}":                                   "included: 5",
		"{% set x = 5 %}{% include 'inc.txt' without context %}":                   "included: ",
		"{% include 'nothere.txt' ignore missing %}|end":                           "|end",
		"{% include ['a.txt', 'inc.txt'] %}":                                       "included: 1",
		"{% include ['a.txt', 'b.txt'] ignore missing %}|end":                      "|end",
		"{% for x in [1, 2] %}{% include 'inc.txt' %}{% endfor %}":                 "included: 1included: 2",
		"{% extends 'child.html' %}{{ a }}":                                        "C[P]-2",
		"{% extends 'child.html' %}{% set a = 3 %}":                                "C[P]-3",
		"{% import 'macros.html' as m %}{{ m.nosuch }}|end":                        "|end",
	}
	for src, want := range cases {
		tpl, err := env.FromString(src, nil)
		if err != nil {
			t.Errorf("%s => parse error %v", src, err)
			continue
		}
		got, rerr := tpl.Render(vars)
		if rerr != nil {
			t.Errorf("%s => error %v", src, rerr)
			continue
		}
		if got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
	errCases := map[string]string{
		"{% import 'nothere.html' as m %}x":   "TemplateNotFound: nothere.html",
		"{% from 'nothere.html' import x %}x": "TemplateNotFound: nothere.html",
		"{% include 'nothere.txt' %}x":        "TemplateNotFound: nothere.txt",
		"{% extends 'nothere.html' %}x":       "TemplateNotFound: nothere.html",
		"{% import 'macros.html' %}x":         "TemplateSyntaxError: expected token 'as', got 'end of statement block'",
	}
	for src, want := range errCases {
		tpl, perr := env.FromString(src, nil)
		if perr == nil {
			_, rerr := tpl.Render(vars)
			if rerr != nil && rerr.Error() != want {
				t.Errorf("%s => error %q, want %q", src, rerr, want)
			} else if rerr == nil {
				t.Errorf("%s => expected error %q", src, want)
			}
			continue
		}
		if perr.Error() != want {
			t.Errorf("%s => parse error %q, want %q", src, perr, want)
		}
	}
}
