package nunjucks

import (
	"regexp"
	"strings"
	"testing"
)

// TestErrorMessages checks the errors the test suite of the original expects,
// with the full trace the dev option asks for.
func TestErrorMessages(t *testing.T) {
	cases := []struct {
		tmpl  string
		ctx   string
		match string
	}{
		{tmpl: `{% if "a" in 1 %}yes{% endif %}`,
			match: `Cannot use "in" operator to search for "a" in unexpected types\.`},
		{tmpl: `{% if "a" in obj %}yes{% endif %}`,
			match: `Cannot use "in" operator to search for "a" in unexpected types\.`},
		{tmpl: ` {{ 2 + 2- }}`, match: `unexpected token: }}`},
		{tmpl: `{% from "doesnotexist" import foo %}`, match: `template not found: doesnotexist`},
		{tmpl: `{% include "broken-import.njk" %}`, ctx: `{"str": "abc"}`,
			match: `template not found: doesnotexist`},
		{tmpl: `{% include "missing.njk" %}`, match: `template not found: missing.njk`},
		{tmpl: `{% from "import.njk" import boozle %}`, match: `cannot import 'boozle'`},
		{tmpl: `{{ foo() }}`, match: "Unable to call `foo`, which is undefined or falsey"},
		{tmpl: `{{ foo.bar() }}`, match: "Unable to call `foo\\[\"bar\"\\]`, which is undefined or falsey"},
		{tmpl: `{{ foo() }}`, ctx: `{"foo": "notafunction"}`,
			match: "Unable to call `foo`, which is not a function"},
		{tmpl: `{% extends "simple-base.njk" %}{% block test %}{% endblock %}{% block test %}{% endblock %}`,
			match: `Block "test" defined more than once\.`},
		{tmpl: `{{ obj|groupby("a.b.c") }}`, ctx: `{"obj": [{"a": {}}]}`,
			match: `groupby: attribute "a\.b\.c" resolved to undefined`},
	}

	for _, c := range cases {
		rc := renderCase{tmpl: c.tmpl, ctx: c.ctx, throwOnUndefined: strings.Contains(c.match, "resolved to undefined")}
		opts := rc.options()
		env := New(opts, NewFileSystemLoader(templatesPath))
		out, err := env.RenderString(c.tmpl, rc.context(t))
		if err == nil {
			t.Errorf("render %q: expected an error, got %q", c.tmpl, out)
			continue
		}
		if !regexp.MustCompile(c.match).MatchString(err.Error()) {
			t.Errorf("render %q:\n got %q\nwant a match of %q", c.tmpl, err, c.match)
		}
	}
}

// TestErrorPosition checks that the line and the column of a parse error and
// of a failing call appear in the message, with the path of the template.
func TestErrorPosition(t *testing.T) {
	opts := DefaultOptions()
	opts.Dev = true
	env := New(opts, NewFileSystemLoader(templatesPath))

	src := "{% set items = [\"a\", \"b\",, \"c\"] %}\n{{ items | join(\",\") }}"
	_, err := env.renderStringAtPath(src, "parse-error.njk", NewContext())
	if err == nil {
		t.Fatal("expected an error")
	}
	want := "Template render error: (parse-error.njk) [Line 1, Column 26]\n  unexpected token: ,"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err, want)
	}

	// An error raised while a block runs is reported at the position of the
	// call, and travels out through the block and then the template, which
	// adds the path of the template once per step.
	src = "{% block content %}\n<div>{{ foo() }}</div>\n{% endblock %}"
	plain := New(DefaultOptions(), NewFileSystemLoader(templatesPath))
	_, err = plain.renderStringAtPath(src, "user-error.njk", NewContext())
	if err == nil {
		t.Fatal("expected an error")
	}
	want = "Template render error: (user-error.njk)\n  " +
		"Template render error: (user-error.njk) [Line 1, Column 11]\n  " +
		"Error: Unable to call `foo`, which is undefined or falsey"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err, want)
	}

	// With the dev option the error keeps travelling instead of being
	// wrapped again.
	_, err = env.renderStringAtPath(src, "user-error.njk", NewContext())
	if err == nil {
		t.Fatal("expected an error")
	}
	want = "Template render error: (user-error.njk)\n " +
		"(user-error.njk) [Line 1, Column 11]\n  " +
		"Error: Unable to call `foo`, which is undefined or falsey"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err, want)
	}
}

// TestErrorWrappingWithoutDev checks that an error travelling out of an
// included template is wrapped again for every template it passes.
func TestErrorWrappingWithoutDev(t *testing.T) {
	env := New(DefaultOptions(), NewFileSystemLoader(templatesPath))
	_, err := env.RenderString(`{% include "nope.njk" %}`, NewContext())
	if err == nil {
		t.Fatal("expected an error")
	}
	want := "Template render error: (unknown path)\n  " +
		"Template render error: (unknown path)\n  " +
		"Error: template not found: nope.njk"
	if err.Error() != want {
		t.Errorf("got %q, want %q", err, want)
	}
}

// TestThrowOnUndefined checks the option that refuses to write empty values.
func TestThrowOnUndefined(t *testing.T) {
	opts := DefaultOptions()
	opts.ThrowOnUndefined = true
	env := New(opts, NewFileSystemLoader(templatesPath))

	for _, tmpl := range []string{"{{ nope }}", "{{ null }}", "{{ obj.nope }}"} {
		if _, err := env.RenderString(tmpl, NewContext()); err == nil {
			t.Errorf("render %q: expected an error", tmpl)
		} else if !strings.Contains(err.Error(), "attempted to output null or undefined value") {
			t.Errorf("render %q: got %q", tmpl, err)
		}
	}
	if out, err := env.RenderString("{{ nope|default('x') }}", NewContext()); err != nil || out != "x" {
		t.Errorf("a default value is not undefined: %q, %v", out, err)
	}
}
