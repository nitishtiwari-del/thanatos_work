package twig

import (
	"os"
	"path/filepath"
	"testing"
)

// render compiles and renders a single template.
func render(t *testing.T, data, context string, opts Options) (string, error) {
	t.Helper()
	tpl, err := New().FromString("", data, opts)
	if err != nil {
		return "", err
	}
	return tpl.Render(context)
}

func mustRender(t *testing.T, data, context string, opts Options) string {
	t.Helper()
	out, err := render(t, data, context, opts)
	if err != nil {
		t.Fatalf("render(%q) failed: %v", data, err)
	}
	return out
}

func TestRenderOutput(t *testing.T) {
	cases := []struct {
		template string
		context  string
		want     string
	}{
		{"hello", "{}", "hello"},
		{"{{ name }}", `{"name":"ada"}`, "ada"},
		{"{{ name|title }} has {{ items|length }} items",
			`{"name":"ada lovelace","items":[1,2]}`, "Ada Lovelace has 2 items"},
		{"{{ 1 + 2 * 3 }}", "{}", "7"},
		{"{{ 0.1 + 0.2 }}", "{}", "0.30000000000000004"},
		{"{{ 1 / 3 }}", "{}", "0.3333333333333333"},
		{"{{ 7 // 2 }}{{ 7 % 2 }}{{ 2 ** 10 }}", "{}", "311024"},
		{"{{ 2 ** 2.5 }}", "{}", "5.656854249492381"},
		{"{{ 'a' ~ 1 ~ true }}", "{}", "a1true"},
		{"{{ [1,2] + [3] }}", "{}", "3"},
		{"{{ missing }}", "{}", ""},
		{"{{ missing.deeper }}", "{}", ""},
		{"{{ [1,2,3]|join('-') }}", "{}", "1-2-3"},
		{"{{ {b:1,a:2}|json_encode }}", "{}", `{"b":1,"a":2}`},
		{"{{ {b:1,a:2}|sort|json_encode }}", "{}", `{"b":1,"a":2}`},
		{"{{ 5 <=> '5' }}{{ 5 == '5' }}{{ 5 != 5 }}", "{}", "1truefalse"},
		{"{{ true ? 'a' : 'b' }}{{ false ? 'a' : 'b' }}", "{}", "ab"},
		{"{{ null ?? 'd' }}{{ 0 ?: 'e' }}", "{}", "de"},
		{"{{ (1..4)|join(',') }}", "{}", "1,2,3,4"},
		{"{{ 'a'..'d'|join }}", "{}", "a,b,c,d"},
		{"{{ 'hello'[1:3] }}", "{}", "ell"},
		{"{{ [1,2,3][1] }}", "{}", "2"},
		{"{{ _context.a }}", `{"a":7}`, "7"},
		{"{% if a %}y{% else %}n{% endif %}", `{"a":true}`, "y"},
		{"{% if a %}y{% elseif b %}m{% else %}n{% endif %}", `{"b":1}`, "m"},
		{"{% for i in items %}{{ loop.index }}:{{ i }};{% endfor %}",
			`{"items":["a","b"]}`, "1:a;2:b;"},
		{"{% for k, v in obj %}{{ k }}={{ v }},{% endfor %}",
			`{"obj":{"x":1,"y":2}}`, "x=1,y=2,"},
		{"{% for i in [] %}x{% else %}none{% endfor %}", "{}", "none"},
		{"{% for i in 1..4 if i is even %}{{ i }}{% endfor %}", "{}", "24"},
		{"{% set x = 2 %}{{ x * 3 }}", "{}", "6"},
		{"{% set x %}a{{ 1 }}{% endset %}{{ x }}", "{}", "a1"},
		{"{% with {y: 1} only %}{{ y }}{{ z|default('-') }}{% endwith %}", `{"z":9}`, "1-"},
		{"{% apply upper %}ab{% endapply %}", "{}", "AB"},
		{"{% filter lower %}AB{% endfilter %}", "{}", "ab"},
		{"{% spaceless %} <b> x </b> <i>y</i> {% endspaceless %}", "{}", "<b> x </b><i>y</i>"},
		{"{% verbatim %}{{ x }}{% endverbatim %}", "{}", "{{ x }}"},
		{"{% raw %}{{ x }}{% endraw %}", "{}", "{{ x }}"},
		{"{# comment #}after", "{}", "after"},
		{"{% do 1 + 1 %}ok", "{}", "ok"},
		{"{% deprecated 'old' %}x", "{}", "x"},
		{"a {{- 1 -}} b", "{}", "a1b"},
		{"a\n{%- if true %}x{% endif %}\nb", "{}", "axb"},
		{"{{ range(0, 6, 3)|join(',') }}", "{}", "0,3,6"},
		{"{{ cycle(['a','b'], 3) }}", "{}", "b"},
		{"{{ min(3, 1, 2) }}{{ max([3, 1]) }}", "{}", "13"},
		{"{{ attribute({'a': 1}, 'a') }}", "{}", "1"},
		{"{{ dump(1) }}", "{}", "number(1)\n"},
		{"{{ dump('ab') }}", "{}", "string(2) \"ab\"\n"},
		{"{{ source('nope') }}", "{}", `Template "nope" is not defined.`},
		{"{% include template_from_string('T{{ v }}') %}", `{"v":1}`, "T1"},
		{"{% block b %}in{% endblock %}|{{ block('b') }}", "{}", "in|in"},
		{"{% macro m(a, b = 'z') %}[{{ a }}{{ b }}]{% endmacro %}" +
			"{% import _self as s %}{{ s.m(1) }}{{ s.m(1, 2) }}", "{}", "[1z][12]"},
		{"{% macro m() %}x{% endmacro %}{% from _self import m as f %}{{ f() }}", "{}", "x"},
	}

	for _, c := range cases {
		got := mustRender(t, c.template, c.context, Options{})
		if got != c.want {
			t.Errorf("render(%q, %q) = %q, want %q", c.template, c.context, got, c.want)
		}
	}
}

func TestRenderErrors(t *testing.T) {
	cases := []struct {
		template string
		want     string
	}{
		{"{{ 1|nofilter }}", "TwigException: Unable to find filter nofilter"},
		{"{{ nofunc() }}", "TwigException: nofunc function does not exist and is not defined in the context"},
		{"{% bogus %}", "TwigException: Unable to parse 'bogus'"},
		{"{% if 1 %}", "Error: Unable to find an end tag for Twig.logic.type.if, expecting one of undefined"},
		{"{% endif %}", "TypeError: Cannot read properties of undefined (reading 'type')"},
		{"{% if 1 %}{% endfor %}", "Error: Twig.logic.type.endfor not expected after a Twig.logic.type.if"},
		{"{{ 'unclosed }}", "undefined"},
		{"{{ 1 is notatest }}", "TypeError: Cannot read properties of undefined (reading 'type')"},
		{"{{ 1|merge }}", "TypeError: params.forEach is not a function"},
		{"{{ 1|escape('bogus') }}", "TwigException: escape strategy unsupported"},
		{"{{ []|batch('x') }}", "TwigException: batch filter expects size to be a number"},
		{"{% extends 'nope' %}", "TwigException: Cannot extend an inline template."},
		{"{% include 'nope' %}", "TwigException: Cannot extend an inline template."},
		{"{{ 1 matches 'nope' }}", "TypeError: Cannot read properties of null (reading '1')"},
		{"{{ min() }}", "Error: Wrong parameter count for min()"},
		// Default values of macro arguments are evaluated without a parse
		// state, so anything that reads it fails.
		{"{% macro m(a = b) %}{{ a }}{% endmacro %}{% import _self as s %}{{ s.m() }}",
			"TypeError: Cannot read properties of undefined (reading 'template')"},
	}

	for _, c := range cases {
		_, err := render(t, c.template, "{}", Options{})
		if err == nil {
			t.Errorf("render(%q) did not fail", c.template)
			continue
		}
		if err.Error() != c.want {
			t.Errorf("render(%q) error = %q, want %q", c.template, err.Error(), c.want)
		}
	}
}

func TestErrorFields(t *testing.T) {
	env := New()
	if _, err := env.FromString("page", "{{ 1|nofilter }}", Options{}); err != nil {
		t.Fatalf("compiling failed: %v", err)
	}
	tpl, err := env.FromString("", "{% include 'page' %}", Options{AllowInlineIncludes: true})
	if err != nil {
		t.Fatal(err)
	}

	_, err = tpl.Render("{}")
	twigErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("error is %T, want *Error", err)
	}
	if twigErr.Name != "TwigException" {
		t.Errorf("Name = %q, want TwigException", twigErr.Name)
	}
	if twigErr.Message != "Unable to find filter nofilter" {
		t.Errorf("Message = %q", twigErr.Message)
	}
	if twigErr.File != "page" {
		t.Errorf("File = %q, want page", twigErr.File)
	}
}

func TestStrictVariables(t *testing.T) {
	cases := []struct {
		template string
		context  string
		want     string
	}{
		{"{{ missing }}", "{}", `TwigException: Variable "missing" does not exist.`},
		{"{{ obj.missing }}", `{"obj":{"a":1}}`,
			`TwigException: Key "missing" for object with keys "a" does not exist.`},
		{"{{ obj.missing }}", `{"obj":{}}`,
			`TwigException: Key "missing" does not exist as the object is empty.`},
		{"{{ arr['x'] }}", `{"arr":[1]}`,
			`TwigException: Key "x" for array with keys "0" does not exist.`},
	}

	for _, c := range cases {
		_, err := render(t, c.template, c.context, Options{StrictVariables: true})
		if err == nil || err.Error() != c.want {
			t.Errorf("render(%q) error = %v, want %q", c.template, err, c.want)
		}
	}

	if got := mustRender(t, "{{ a }}", `{"a":1}`, Options{StrictVariables: true}); got != "1" {
		t.Errorf("defined variable = %q", got)
	}
	if got := mustRender(t, "{{ a is defined }}", `{"a":1}`, Options{StrictVariables: true}); got != "true" {
		t.Errorf("defined test = %q", got)
	}
}

func TestAutoescape(t *testing.T) {
	const tpl = "{{ v }}"
	const ctx = `{"v":"<a href='x'>&</a>"}`

	cases := []struct {
		autoescape any
		want       string
	}{
		{nil, "<a href='x'>&</a>"},
		{false, "<a href='x'>&</a>"},
		{true, "&lt;a href=&#039;x&#039;&gt;&amp;&lt;/a&gt;"},
		{"html", "&lt;a href=&#039;x&#039;&gt;&amp;&lt;/a&gt;"},
		{"js", `\u003Ca\u0020href\u003D\u0027x\u0027\u003E\u0026\u003C\/a\u003E`},
	}

	for _, c := range cases {
		got := mustRender(t, tpl, ctx, Options{Autoescape: c.autoescape})
		if got != c.want {
			t.Errorf("autoescape %v = %q, want %q", c.autoescape, got, c.want)
		}
	}

	if got := mustRender(t, "{{ v|raw }}", ctx, Options{Autoescape: true}); got != "<a href='x'>&</a>" {
		t.Errorf("raw filter = %q", got)
	}
	if got := mustRender(t, "{{ v|escape }}", ctx, Options{Autoescape: true}); got !=
		"&lt;a href=&#039;x&#039;&gt;&amp;&lt;/a&gt;" {
		t.Errorf("escape filter escaped twice = %q", got)
	}
}

func TestInheritanceAndIncludes(t *testing.T) {
	env := New()
	opts := Options{AllowInlineIncludes: true}

	if _, err := env.FromString("base",
		"<b>{% block title %}base{% endblock %}|{% block body %}body{% endblock %}</b>",
		opts); err != nil {
		t.Fatal(err)
	}
	if _, err := env.FromString("mid",
		"{% extends 'base' %}{% block title %}mid{% endblock %}"+
			"{% block body %}{{ parent() }}+mid{% endblock %}", opts); err != nil {
		t.Fatal(err)
	}
	leaf, err := env.FromString("leaf",
		"{% extends 'mid' %}{% block title %}{{ parent() }}+leaf{% endblock %}", opts)
	if err != nil {
		t.Fatal(err)
	}

	got, err := leaf.Render("{}")
	if err != nil {
		t.Fatal(err)
	}
	if want := "<b>mid+leaf|body+mid</b>"; got != want {
		t.Errorf("inheritance = %q, want %q", got, want)
	}

	if _, err := env.FromString("part", "P[{{ x|default('-') }}]", opts); err != nil {
		t.Fatal(err)
	}
	inc, err := env.FromString("inc",
		"{% include 'part' %}{% include 'part' with {x: 1} %}"+
			"{% include 'part' with {x: 2} only %}{% include 'nope' ignore missing %}", opts)
	if err != nil {
		t.Fatal(err)
	}
	got, err = inc.Render(`{"x":"ctx"}`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "P[ctx]P[1]P[2]"; got != want {
		t.Errorf("includes = %q, want %q", got, want)
	}

	if _, err := env.FromString("widget", "<w>{% block in %}in{% endblock %}</w>", opts); err != nil {
		t.Fatal(err)
	}
	emb, err := env.FromString("emb",
		"{% embed 'widget' %}{% block in %}over{% endblock %}{% endembed %}", opts)
	if err != nil {
		t.Fatal(err)
	}
	got, err = emb.Render("{}")
	if err != nil {
		t.Fatal(err)
	}
	if want := "<w>over</w>"; got != want {
		t.Errorf("embed = %q, want %q", got, want)
	}
}

func TestRegistry(t *testing.T) {
	env := New()
	if _, err := env.FromString("dup", "a", Options{}); err != nil {
		t.Fatal(err)
	}
	_, err := env.FromString("dup", "b", Options{})
	if err == nil || err.Error() != "TwigException: There is already a template with the ID dup" {
		t.Errorf("duplicate id error = %v", err)
	}

	if _, err := env.FromString("prototype", "a", Options{}); err == nil ||
		err.Error() != "TwigException: prototype is not a valid twig identifier" {
		t.Errorf("prototype id error = %v", err)
	}

	// Environments share nothing.
	if _, err := New().FromString("dup", "c", Options{}); err != nil {
		t.Errorf("fresh environment rejected the id: %v", err)
	}
}

func TestFromFile(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("layout.twig", "<l>{% block body %}b{% endblock %}</l>")
	write("page.twig", "{% extends 'layout.twig' %}{% block body %}{{ name }}{% endblock %}")
	write("sub/part.twig", "part {{ name }}")
	write("host.twig", "{% include 'sub/part.twig' %}!")
	write("views/ns.twig", "ns {{ name }}")
	write("nsuser.twig", "{% include '@views/ns.twig' %}")

	t.Chdir(dir)
	env := New()

	tpl, err := env.FromFile("page.twig", Options{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := tpl.Render(`{"name":"ada"}`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "<l>ada</l>"; got != want {
		t.Errorf("file inheritance = %q, want %q", got, want)
	}

	tpl, err = New().FromFile("host.twig", Options{})
	if err != nil {
		t.Fatal(err)
	}
	got, err = tpl.Render(`{"name":"ada"}`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "part ada!"; got != want {
		t.Errorf("file include = %q, want %q", got, want)
	}

	tpl, err = New().FromFile("nsuser.twig", Options{Namespaces: map[string]string{"views": "views"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err = tpl.Render(`{"name":"ada"}`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "ns ada"; got != want {
		t.Errorf("namespaced include = %q, want %q", got, want)
	}

	_, err = New().FromFile("missing.twig", Options{})
	want := "TwigException: Unable to find template file missing.twig. " +
		"Error: ENOENT: no such file or directory, stat 'missing.twig'"
	if err == nil || err.Error() != want {
		t.Errorf("missing file error = %v, want %q", err, want)
	}
}

func TestRenderContextErrors(t *testing.T) {
	tpl, err := New().FromString("", "{{ a }}", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tpl.Render("not json"); err == nil {
		t.Error("invalid JSON context was accepted")
	}
}
