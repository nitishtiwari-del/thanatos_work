package parser

import (
	"strings"
	"testing"

	"github.com/mozilla/nunjucks/internal/ast"
)

// parse parses a template, failing the test when it cannot be parsed.
func parse(t *testing.T, src string) ast.Node {
	t.Helper()
	root, err := Parse(src, Options{})
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	return root
}

// dumpEqual checks the shape of the tree a template parses to.
func dumpEqual(t *testing.T, src, want string) {
	t.Helper()
	got := strings.Trim(ast.Dump(parse(t, src)), "\n")
	want = strings.Trim(want, "\n")
	if got != want {
		t.Errorf("parse %q:\ngot:\n%s\nwant:\n%s", src, got, want)
	}
}

func TestParseTemplateData(t *testing.T) {
	dumpEqual(t, "3", `
Root
  Output
    TemplateData "3"`)

	dumpEqual(t, "hello {{ world }}", `
Root
  Output
    TemplateData "hello "
  Output
    Symbol world`)
}

func TestParseExpressions(t *testing.T) {
	dumpEqual(t, "{{ 1 + 2 }}", `
Root
  Output
    Add
      [left]
        Literal "1"
      [right]
        Literal "2"`)

	dumpEqual(t, "{{ 1 ~ 2 }}", `
Root
  Output
    Concat
      [left]
        Literal "1"
      [right]
        Literal "2"`)

	dumpEqual(t, "{{ not x }}", `
Root
  Output
    Not
      [target]
        Symbol x`)

	dumpEqual(t, "{{ -1 }}", `
Root
  Output
    Neg
      [target]
        Literal "1"`)

	dumpEqual(t, "{{ 1 < 2 }}", `
Root
  Output
    Compare
      [expr]
        Literal "1"
      CompareOperand <
        [expr]
          Literal "2"`)

	dumpEqual(t, "{{ x in y }}", `
Root
  Output
    In
      [left]
        Symbol x
      [right]
        Symbol y`)

	dumpEqual(t, "{{ x is odd }}", `
Root
  Output
    Is
      [left]
        Symbol x
      [right]
        Symbol odd`)

	dumpEqual(t, "{{ x if y else z }}", `
Root
  Output
    InlineIf
      [cond]
        Symbol y
      [body]
        Symbol x
      [else]
        Symbol z`)
}

func TestParseAggregates(t *testing.T) {
	dumpEqual(t, "{{ [1, 2] }}", `
Root
  Output
    Array
      Literal "1"
      Literal "2"`)

	dumpEqual(t, "{{ {a: 1} }}", `
Root
  Output
    Dict
      Pair
        [key]
          Symbol a
        [value]
          Literal "1"`)

	dumpEqual(t, "{{ (1, 2) }}", `
Root
  Output
    Group
      Literal "1"
      Literal "2"`)
}

func TestParseLookupsAndCalls(t *testing.T) {
	dumpEqual(t, "{{ foo.bar }}", `
Root
  Output
    LookupVal
      [target]
        Symbol foo
      [val]
        Literal "bar"`)

	dumpEqual(t, "{{ foo[1] }}", `
Root
  Output
    LookupVal
      [target]
        Symbol foo
      [val]
        Literal "1"`)

	dumpEqual(t, "{{ foo(1, x=2) }}", `
Root
  Output
    FunCall
      [name]
        Symbol foo
      [args]
        NodeList
          Literal "1"
          KeywordArgs
            Pair
              [key]
                Symbol x
              [value]
                Literal "2"`)

	dumpEqual(t, "{{ x|upper }}", `
Root
  Output
    Filter
      [name]
        Symbol upper
      [args]
        NodeList
          Symbol x`)

	dumpEqual(t, "{{ x|replace('a', 'b') }}", `
Root
  Output
    Filter
      [name]
        Symbol replace
      [args]
        NodeList
          Symbol x
          Literal "a"
          Literal "b"`)
}

func TestParseStatements(t *testing.T) {
	dumpEqual(t, "{% if x %}a{% endif %}", `
Root
  If
    [cond]
      Symbol x
    [body]
      NodeList
        Output
          TemplateData "a"`)

	dumpEqual(t, "{% if x %}a{% else %}b{% endif %}", `
Root
  If
    [cond]
      Symbol x
    [body]
      NodeList
        Output
          TemplateData "a"
    [else]
      NodeList
        Output
          TemplateData "b"`)

	dumpEqual(t, "{% if x %}a{% elif y %}b{% endif %}", `
Root
  If
    [cond]
      Symbol x
    [body]
      NodeList
        Output
          TemplateData "a"
    [else]
      If
        [cond]
          Symbol y
        [body]
          NodeList
            Output
              TemplateData "b"`)

	dumpEqual(t, "{% for x in y %}a{% endfor %}", `
Root
  For
    [arr]
      Symbol y
    [name]
      Symbol x
    [body]
      NodeList
        Output
          TemplateData "a"`)

	dumpEqual(t, "{% for a, b in y %}{% endfor %}", `
Root
  For
    [arr]
      Symbol y
    [name]
      Array
        Symbol a
        Symbol b
    [body]
      NodeList`)

	dumpEqual(t, "{% asyncEach x in y %}{% endeach %}", `
Root
  AsyncEach
    [arr]
      Symbol y
    [name]
      Symbol x
    [body]
      NodeList`)

	dumpEqual(t, "{% set x = 1 %}", `
Root
  Set
    Symbol x
    [value]
      Literal "1"`)

	dumpEqual(t, "{% macro m(a) %}b{% endmacro %}", `
Root
  Macro
    [name]
      Symbol m
    [args]
      NodeList
        Symbol a
    [body]
      NodeList
        Output
          TemplateData "b"`)

	dumpEqual(t, "{% block b %}x{% endblock %}", `
Root
  Block
    [name]
      Symbol b
    [body]
      NodeList
        Output
          TemplateData "x"`)

	dumpEqual(t, `{% extends "base" %}`, `
Root
  Extends
    [template]
      Literal "base"`)

	dumpEqual(t, `{% include "x" ignore missing %}`, `
Root
  Include ignoreMissing=true
    [template]
      Literal "x"`)

	dumpEqual(t, `{% import "x" as y %}`, `
Root
  Import withContext=null
    [template]
      Literal "x"
    [target]
      Symbol y`)

	dumpEqual(t, `{% from "x" import a as b with context %}`, `
Root
  FromImport withContext=true
    [template]
      Literal "x"
    [names]
      NodeList
        Pair
          [key]
            Symbol a
          [value]
            Symbol b`)

	dumpEqual(t, "{% raw %}{{ x }}{% endraw %}", `
Root
  Output
    TemplateData "{{ x }}"`)

	dumpEqual(t, "{% filter upper %}x{% endfilter %}", `
Root
  Output
    Filter
      [name]
        Symbol upper
      [args]
        NodeList
          Capture
            [body]
              NodeList
                Output
                  TemplateData "x"`)
}

// TestParseWhitespaceControl checks that the dashes of the delimiters trim the
// data around them.
func TestParseWhitespaceControl(t *testing.T) {
	dumpEqual(t, "  {%- if x -%}  a  {%- endif -%}  ", `
Root
  Output
    TemplateData ""
  If
    [cond]
      Symbol x
    [body]
      NodeList
        Output
          TemplateData "a"
  Output
    TemplateData ""`)
}

// TestParseComments checks that comments produce no node.
func TestParseComments(t *testing.T) {
	dumpEqual(t, "a{# c #}b", `
Root
  Output
    TemplateData "a"
  Output
    TemplateData "b"`)
}

// TestParseErrors checks the messages and the positions of parse errors.
func TestParseErrors(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{src: "{% if %}{% endif %}", want: "unexpected token: %}"},
		{src: "{{ }}", want: "unexpected token: }}"},
		{src: "{% unknown %}", want: "unknown block tag: unknown"},
		{src: "{% if x %}", want: "parseIf: expected elif, else, or endif, got end of file"},
		{src: "{% for x in y %}", want: "unexpected end of file"},
		{src: "{% set %}", want: "unexpected token: %}"},
		{src: "{{ 1 ", want: "expected variable end"},
		{src: "{{ x| }}", want: "expected symbol, got variable-end"},
		{src: "{% block 1 %}{% endblock %}", want: "parseBlock: variable name expected"},
		{src: "{% from 'x' import _y %}",
			want: "parseFrom: names starting with an underscore cannot be imported"},
		{src: "{% from 'x' import %}", want: "parseFrom: Expected at least one import name"},
		{src: "{{ [1,2 }}", want: "parseAggregate: expected comma after expression"},
		{src: "{{ {a 1} }}", want: "parseAggregate: expected colon after dict key"},
		{src: "{% macro %}", want: "unexpected token: %}"},
	}

	for _, c := range cases {
		_, err := Parse(c.src, Options{})
		if err == nil {
			t.Errorf("parse %q: expected an error", c.src)
			continue
		}
		if !strings.Contains(err.Message, c.want) {
			t.Errorf("parse %q: got %q, want a message holding %q", c.src, err.Message, c.want)
		}
	}
}

// TestParseErrorPosition checks that an error knows where it happened, one
// based as the original reports it.
func TestParseErrorPosition(t *testing.T) {
	_, err := Parse("hello\n{{ foo bar }}", Options{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if err.Lineno != 2 || err.Colno != 8 {
		t.Errorf("got line %d, column %d", err.Lineno, err.Colno)
	}
}

// TestParseSlices checks the slice syntax the Jinja compatibility layer adds.
func TestParseSlices(t *testing.T) {
	root, err := Parse("{{ x[1:2] }}", Options{JinjaCompat: true})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got := ast.Dump(root)
	if !strings.Contains(got, "Slice") {
		t.Errorf("the slice was not parsed:\n%s", got)
	}

	// Without the compatibility layer the same source is an error.
	if _, err := Parse("{{ x[1:2] }}", Options{}); err == nil {
		t.Error("expected an error without the compatibility layer")
	}
}
