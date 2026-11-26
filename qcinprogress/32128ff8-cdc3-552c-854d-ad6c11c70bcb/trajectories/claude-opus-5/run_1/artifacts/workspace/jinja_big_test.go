package jinja

import "testing"

// bigTemplate combines many features; it is rendered against several contexts
// to shake out crashes and scoping mistakes.
const bigTemplate = `{% extends layout %}
{% block title %}{{ title|default('none')|upper }}{% endblock %}
{% block body %}
{{ super() }}
{%- set total = items|sum(attribute='price') %}
{% macro row(item, index) -%}
  <tr class="{{ loop_class }}"><td>{{ index }}</td><td>{{ item.name|title }}</td>
  <td>{{ '%.2f'|format(item.price) }}</td></tr>
{%- endmacro %}
<table{{ {'id': table_id, 'class': none}|xmlattr }}>
{% for item in items|sort(attribute='name') if item.price > 0 %}
  {%- set loop_class = loop.cycle('odd', 'even') %}
  {{ row(item, loop.index) }}
{%- else %}
  <tr><td>empty</td></tr>
{%- endfor %}
</table>
<p>total: {{ total|round(2) }} ({{ items|length }} items)</p>
{% filter trim %}
  {% if items %}{{ items|map(attribute='name')|join(', ') }}{% endif %}
{% endfilter %}
{% set ns = namespace(count=0) %}
{% for item in items %}{% set ns.count = ns.count + 1 %}{% endfor %}
<span>{{ ns.count }}</span>
{% with greeting = 'hi' %}{{ greeting }}{% endwith %}
{% include 'partial.html' ignore missing %}
{{ data|tojson }}
{% endblock %}`

func TestBigTemplate(t *testing.T) {
	loader := DictLoader(map[string]string{
		"layout.html":  "<html>{% block title %}t{% endblock %}|{% block body %}b{% endblock %}</html>",
		"partial.html": "[partial {{ title|default('-') }}]",
		"big.html":     bigTemplate,
	})
	for _, autoescape := range []bool{false, true} {
		e, err := NewEnvironment(Options{Loader: loader, Autoescape: autoescape, TrimBlocks: true})
		if err != nil {
			t.Fatal(err)
		}
		tmpl, err := e.GetTemplate("big.html", nil)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		contexts := []*Dict{emptyBigContext(), filledBigContext(), weirdBigContext()}
		for i, vars := range contexts {
			out, err := tmpl.Render(vars)
			if err != nil {
				if je, ok := err.(*Error); ok {
					t.Logf("autoescape=%v context=%d error %s: %s", autoescape, i, je.Class, je.Message)
				} else {
					t.Errorf("autoescape=%v context=%d non-jinja error: %v", autoescape, i, err)
				}
				continue
			}
			if out == "" {
				t.Errorf("autoescape=%v context=%d produced no output", autoescape, i)
			}

		}
	}
}

func emptyBigContext() *Dict {
	d := NewDict()
	d.setStr("layout", Str("layout.html"))
	d.setStr("items", List())
	d.setStr("data", NewDict())
	return d
}

func filledBigContext() *Dict {
	d := NewDict()
	d.setStr("layout", Str("layout.html"))
	item1 := NewDict()
	item1.setStr("name", Str("widget"))
	item1.setStr("price", Float(1.5))
	item2 := NewDict()
	item2.setStr("name", Str("anvil"))
	item2.setStr("price", Int(10))
	d.setStr("items", List(item1, item2))
	d.setStr("title", Str("report"))
	d.setStr("table_id", Str("t1"))
	data := NewDict()
	data.setStr("ok", Bool(true))
	data.setStr("n", Int(3))
	d.setStr("data", data)
	return d
}

func weirdBigContext() *Dict {
	d := NewDict()
	d.setStr("layout", Str("layout.html"))
	item := NewDict()
	item.setStr("name", Markup("<b>m</b>"))
	item.setStr("price", Int(-1))
	d.setStr("items", List(item, None()))
	d.setStr("title", None())
	d.setStr("data", List(Int(1), Str("x"), None()))
	return d
}

func TestErrorPathsDoNotPanic(t *testing.T) {
	e := mustEnv(t, Options{Loader: DictLoader(map[string]string{"x.html": "{{ broken"})})
	sources := []string{
		"{{ 1 + }}", "{% for %}{% endfor %}", "{% if %}{% endif %}", "{% block %}{% endblock %}",
		"{{ x|nofilter }}", "{{ x is notest }}", "{% extends %}", "{% include %}",
		"{% macro %}{% endmacro %}", "{% set %}", "{% endfor %}", "{{ ) }}", "{{ [1, }}",
		"{% raw %}", "{# unclosed", "{{ 'a'.nope() }}", "{{ 1(2) }}", "{{ {}|sort(1,2,3,4,5) }}",
		"{% for a, b in [1] %}{% endfor %}", "{% extends 'missing' %}", "{% include 'x.html' %}",
		"{{ undefined_thing.a.b.c }}", "{{ 1 ** 'a' }}", "{{ (1, 2) < (1, 'a') }}",
		"{% with a = b.c %}{% endwith %}", "{{ ''.format(x) }}", "{{ '%d' % 'a' }}",
		"{% trans %}{% endtrans %}",
	}
	for _, source := range sources {
		tmpl, err := e.FromString(source, nil)
		if err != nil {
			if _, ok := err.(*Error); !ok {
				t.Errorf("%q: non-jinja error %v", source, err)
			}
			continue
		}
		if _, err := tmpl.Render(NewDict()); err != nil {
			if _, ok := err.(*Error); !ok {
				t.Errorf("%q: non-jinja render error %v", source, err)
			}
		}
	}
}
