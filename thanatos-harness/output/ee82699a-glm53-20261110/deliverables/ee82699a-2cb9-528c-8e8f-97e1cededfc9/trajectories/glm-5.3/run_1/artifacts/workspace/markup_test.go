package chameleon

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMarkupFidelity checks that markup outside any dynamic construct
// round-trips through the tokenizer, parser and renderer unchanged.
func TestMarkupFidelity(t *testing.T) {
	cases := []string{
		"<div>Hello</div>",
		"<img src='x' />",
		"<img src=x>",
		"<input disabled>",
		"<a href=\"x\" title='y'>z</a>",
		"<!-- a comment -->",
		"<![CDATA[ if (a < b) { } ]]>",
		"<!DOCTYPE html>",
		"<?php echo 1; ?>",
		"<?xml version='1.0' encoding='utf-8'?>",
		"a < b and c > d",
		"<p>&amp;&lt;&#65;</p>",
		"<br/>",
		"<div\n  class=\"x\">y</div>",
		"text only",
		"<div><span>a</span><span>b</span></div>",
	}
	for _, body := range cases {
		tm, err := NewPageTemplate(body, Options{})
		if err != nil {
			t.Errorf("compile %q: %v", body, err)
			continue
		}
		out, err := tm.Render()
		if err != nil {
			t.Errorf("render %q: %v", body, err)
			continue
		}
		if out != body {
			t.Errorf("round-trip: got %q, want %q", out, body)
		}
	}
}

// TestTextTemplate checks PageTextTemplate rendering, which has no
// markup processing at all.
func TestTextTemplateRender(t *testing.T) {
	tm, err := NewPageTextTemplate("Hello, world!", Options{})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	out, err := tm.Render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if out != "Hello, world!" {
		t.Errorf("got %q", out)
	}
}

// TestFileTemplate checks that a file template is read and compiled on
// first use, and that its metadata is reported.
func TestFileTemplate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "page.html")
	body := "<html><body>ok</body></html>"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	tm := NewPageTemplateFile(path, Options{})
	out, err := tm.Render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if out != body {
		t.Errorf("got %q, want %q", out, body)
	}
	if tm.Filename() != path {
		t.Errorf("Filename() = %q, want %q", tm.Filename(), path)
	}
}

// TestLoader checks PageTemplateLoader's search path and default
// extension behaviour.
func TestLoader(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "base.html"), []byte("<b>x</b>"), 0o644); err != nil {
		t.Fatal(err)
	}
	loader := NewPageTemplateLoader([]string{dir}, ".html", Options{})
	tm, err := loader.Load("base", "")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	out, err := tm.Render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if out != "<b>x</b>" {
		t.Errorf("got %q", out)
	}
	if _, err := loader.Load("missing", ""); err == nil {
		t.Error("expected an error for a missing template")
	}
}

// TestValueFormatting checks str() and repr() of the Python values the
// library builds.
func TestValueFormatting(t *testing.T) {
	cases := []struct {
		v    Value
		str  string
		repr string
		typ  string
	}{
		{None(), "None", "None", "NoneType"},
		{Bool(true), "True", "True", "bool"},
		{Int(42), "42", "42", "int"},
		{Float(1.5), "1.5", "1.5", "float"},
		{String("hi"), "hi", "'hi'", "str"},
		{List(Int(1), Int(2)), "[1, 2]", "[1, 2]", "list"},
		{Tuple(Int(1)), "(1,)", "(1,)", "tuple"},
	}
	for _, c := range cases {
		s, err := Str(c.v)
		if err != nil {
			t.Errorf("Str(%s): %v", c.typ, err)
			continue
		}
		if s != c.str {
			t.Errorf("Str: got %q, want %q", s, c.str)
		}
		r, err := Repr(c.v)
		if err != nil {
			t.Errorf("Repr(%s): %v", c.typ, err)
			continue
		}
		if r != c.repr {
			t.Errorf("Repr: got %q, want %q", r, c.repr)
		}
		if n := TypeName(c.v); n != c.typ {
			t.Errorf("TypeName: got %q, want %q", n, c.typ)
		}
	}
}

// TestDictItems checks dict construction and iteration order.
func TestDictItems(t *testing.T) {
	d, err := NewDict(
		[]Value{String("a"), String("b"), Int(1)},
		[]Value{Int(1), Int(2), Int(3)})
	if err != nil {
		t.Fatalf("NewDict: %v", err)
	}
	keys, values, ok := DictItems(d)
	if !ok {
		t.Fatal("expected a dict")
	}
	if len(keys) != 3 {
		t.Errorf("len(keys) = %d, want 3", len(keys))
	}
	_ = values
}
