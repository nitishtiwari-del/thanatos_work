// Tests for template rendering and error reporting.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import "testing"

func render(t *testing.T, body string, opts Options, vars ...Var) string {
	t.Helper()
	tmpl, err := NewPageTemplate(body, opts)
	if err != nil {
		t.Fatalf("compile %q: %v", body, err)
	}
	out, err := tmpl.Render(vars...)
	if err != nil {
		t.Fatalf("render %q: %v", body, err)
	}
	return out
}

func TestRenderStaticMarkup(t *testing.T) {
	cases := []struct{ in, want string }{
		{"<div>Hello</div>", "<div>Hello</div>"},
		{"<br/>", "<br/>"},
		{"<img src='x' />", "<img src='x' />"},
		{"text only", "text only"},
		{"<!-- comment -->", "<!-- comment -->"},
		{"<a href=\"x\">y</a>", "<a href=\"x\">y</a>"},
	}
	for _, c := range cases {
		if got := render(t, c.in, Options{}); got != c.want {
			t.Errorf("render(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseErrorText(t *testing.T) {
	_, err := NewPageTemplate("<div>Hello</div></div>", Options{})
	if err == nil {
		t.Fatal("expected an error")
	}
	e, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	if e.Class != "ParseError" {
		t.Errorf("Class = %q, want ParseError", e.Class)
	}
	if e.Message != "Unexpected end tag." {
		t.Errorf("Message = %q", e.Message)
	}
	// Token.location is pos - rfind("\n") - 1: the offending
	// </div> at source offset 16 is on line 1, column 16. The
	// source marker keeps a window of markerLength columns around
	// the expression: here offset equals the column, so the marker
	// line shows the expression shifted to column 4.
	want := "Unexpected end tag.\n\n" +
		" - String:     \"</div>\"\n" +
		" - Filename:   <string>\n" +
		" - Location:   (line 1: col 16)\n" +
		" - Source:     ... </div>\n" +
		"                   ^^^^^^"
	if e.Text != want {
		t.Errorf("Text = %q, want %q", e.Text, want)
	}
}

func TestMacroNames(t *testing.T) {
	tmpl, err := NewPageTemplate(
		"<div metal:define-macro=\"master\">x</div>", Options{})
	if err != nil {
		t.Fatal(err)
	}
	names, err := tmpl.MacroNames()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "master" {
		t.Errorf("MacroNames() = %v, want [master]", names)
	}
}

func TestTextTemplate(t *testing.T) {
	tmpl, err := NewPageTextTemplate("Hello", Options{})
	if err != nil {
		t.Fatal(err)
	}
	out, err := tmpl.Render()
	if err != nil {
		t.Fatal(err)
	}
	if out != "Hello" {
		t.Errorf("out = %q", out)
	}
	b, err := tmpl.RenderBytes()
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "Hello" {
		t.Errorf("bytes = %q", b)
	}
}

func TestFileTemplateMissing(t *testing.T) {
	tmpl := NewPageTemplateFile("/nonexistent/nope.pt", Options{})
	_, err := tmpl.Render()
	if err == nil {
		t.Fatal("expected an error")
	}
	e, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	if e.Class != "OSError" {
		t.Errorf("Class = %q, want OSError", e.Class)
	}
}

func TestTemplateValueRepr(t *testing.T) {
	if got := TypeName(String("x")); got != "str" {
		t.Errorf("TypeName = %q", got)
	}
	r, err := Repr(List(Int(1), Int(2)))
	if err != nil {
		t.Fatal(err)
	}
	if r != "[1, 2]" {
		t.Errorf("Repr = %q", r)
	}
	s, err := Str(Tuple(Int(1), None(), Bool(true)))
	if err != nil {
		t.Fatal(err)
	}
	if s != "(1, None, True)" {
		t.Errorf("Str = %q", s)
	}
}
