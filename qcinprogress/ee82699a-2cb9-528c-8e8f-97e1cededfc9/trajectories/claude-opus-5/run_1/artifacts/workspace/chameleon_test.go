// Tests for the Go implementation of Chameleon. Written: 2026-11-01.

package chameleon_test

import (
	"strings"
	"testing"

	chameleon "github.com/malthe/chameleon"
)

func render(t *testing.T, body string, vars ...chameleon.Var) string {
	t.Helper()
	tpl, err := chameleon.NewPageTemplate(body, chameleon.Options{})
	if err != nil {
		return "!" + err.(*chameleon.Error).Class + ": " + err.(*chameleon.Error).Message
	}
	out, err := tpl.Render(vars...)
	if err != nil {
		e := err.(*chameleon.Error)
		return "!" + e.Class + ": " + e.Message
	}
	return out
}

func TestStaticMarkup(t *testing.T) {
	cases := []struct{ body, want string }{
		{"<div>Hello</div>", "<div>Hello</div>"},
		{"<div class='x'>Hello</div>", "<div class='x'>Hello</div>"},
		{"<br/>", "<br/>"},
		{"<!-- comment -->", "<!-- comment -->"},
		{"<!--! dropped -->", ""},
		{"<![CDATA[ x ]]>", "<![CDATA[ x ]]>"},
		{"<?xml version=\"1.0\"?>\n<a/>", "<?xml version=\"1.0\"?>\n<a/>"},
		{"a < b", "a < b"},
		{"<div a=1 b>x</div>", "<div a=1 b>x</div>"},
		{"<unclosed", "<unclosed"},
	}
	for _, c := range cases {
		if got := render(t, c.body); got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

// TestStaticMarkupIsPreserved renders markup without any template statement,
// which must come out unchanged.
func TestStaticMarkupIsPreserved(t *testing.T) {
	bodies := []string{
		`<a b = "c">x</a>`,
		`<a b='c d'/>`,
		`<a b>x</a>`,
		`<a b=c>x</a>`,
		`<A B="C"/>`,
		"<a\n  b=\"c\"\n>x</a>",
		`<a b="&amp;"/>`,
		`<a b="x" b="y"/>`,
		`<!-- a ? b -->`,
		`<!--? keep -->`,
		`<![CDATA[ <b> ]]>`,
		`<!DOCTYPE html>`,
		`<?php echo 1; ?>`,
		`a &amp; b < c`,
		`<a><b></a>`,
		`<p>1</p><p>2</p>`,
		"<div>\u00e6\u00f8\u00e5</div>",
		`<input type=checkbox checked>`,
		`<a href="?a=1&b=2"/>`,
		`<tal:x>y</tal:x>`,
	}
	for _, body := range bodies {
		want := body
		if body == `<tal:x>y</tal:x>` {
			want = "y"
		}
		if body == `<!--? keep -->` {
			want = `<!-- keep -->`
		}
		if got := render(t, body); got != want {
			t.Errorf("%q -> %q, want %q", body, got, want)
		}
	}
}

func TestStrayEndTag(t *testing.T) {
	_, err := chameleon.NewPageTemplate("</a>", chameleon.Options{})
	if err == nil {
		t.Fatal("expected an error")
	}
	e := err.(*chameleon.Error)
	if e.Class != "ParseError" || e.Message != "Unexpected end tag." {
		t.Errorf("class/message = %s/%q", e.Class, e.Message)
	}
}

func TestWindowsLineEndings(t *testing.T) {
	body := "<span id=\"span_id\"\r\n      class=\"foo\"\r\n      tal:content=\"string:bar\"/>"
	want := "<span id=\"span_id\"\n      class=\"foo\">bar</span>"
	if got := render(t, body); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTALStatements(t *testing.T) {
	cases := []struct{ body, want string }{
		{`<div tal:content="1 + 1"/>`, "<div>2</div>"},
		{`<div tal:replace="'x'"/>`, "x"},
		{`<div tal:content="string:a${1}b"/>`, "<div>a1b</div>"},
		{`<div tal:define="x 5">${x}</div>`, "<div>5</div>"},
		{`<div tal:condition="True">y</div>`, "<div>y</div>"},
		{`<div tal:condition="False">y</div>`, ""},
		{`<div tal:omit-tag="">y</div>`, "y"},
		{`<div tal:omit-tag="True">y</div>`, "y"},
		{`<div tal:omit-tag="False">y</div>`, "<div>y</div>"},
		{`<ul><li tal:repeat="i range(3)">${i}</li></ul>`,
			"<ul><li>0</li>\n<li>1</li>\n<li>2</li></ul>"},
		{`<div tal:attributes="class 'x'"/>`, `<div class="x"/>`},
		{`<div class="y" tal:attributes="class 'x'"/>`, `<div class="x"/>`},
		{`<div class="y" tal:attributes="class None"/>`, `<div/>`},
		{`<div class="y" tal:attributes="class default"/>`, `<div class="y"/>`},
		{`<tal:block replace="'a'"/>`, "a"},
		{`<div tal:switch="1"><p tal:case="1">one</p><p tal:case="2">two</p></div>`,
			"<div><p>one</p></div>"},
		{`<div>${'a' if True else 'b'}</div>`, "<div>a</div>"},
		{`<div>${None}</div>`, "<div></div>"},
		{`<div>${1}${2}</div>`, "<div>12</div>"},
		{`<div>$$x</div>`, "<div>$x</div>"},
		// The tokenizer splits markup first, so the "<b>" of this expression
		// is a tag and the text is left alone.
		{`<div>${'<b>'}</div>`, `<div>${'<b>'}</div>`},
		{`<div>${'&'}</div>`, "<div>&amp;</div>"},
		{`<div tal:content="'<b>'"/>`, "<div>&lt;b&gt;</div>"},
		{`<div tal:content="structure '<b>'"/>`, "<div><b></div>"},
		{`<div tal:content="structure: '<b>'"/>`, "<div><b></div>"},
		{`<div tal:content="nothing"/>`, "<div></div>"},
		{`<div tal:content="default">d</div>`, "<div>d</div>"},
		{`<div tal:on-error="string:oops" tal:content="undefined"/>`, "<div>oops</div>"},
		{`<div tal:define="global g 1"><span tal:replace="g"/></div>`, "<div>1</div>"},
		{`<div tal:repeat="i range(3)">${repeat.i.number}</div>`,
			"<div>1</div>\n<div>2</div>\n<div>3</div>"},
	}
	for _, c := range cases {
		if got := render(t, c.body); got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestVariables(t *testing.T) {
	got := render(t, `<div>${name}</div>`, chameleon.Var{Name: "name",
		Value: chameleon.String("world")})
	if got != "<div>world</div>" {
		t.Errorf("got %q", got)
	}
	got = render(t, `<div>${items[1]}</div>`, chameleon.Var{Name: "items",
		Value: chameleon.List(chameleon.Int(1), chameleon.Int(2))})
	if got != "<div>2</div>" {
		t.Errorf("got %q", got)
	}
}

func TestCodeBlocks(t *testing.T) {
	body := "<?python\n" +
		"    items = [1, 2, 3]\n" +
		"    def total(xs):\n" +
		"        return sum(xs)\n" +
		"?>\n<div>${total(items)}</div>"
	got := render(t, body)
	if !strings.Contains(got, "<div>6</div>") {
		t.Errorf("got %q", got)
	}
}

func TestMacros(t *testing.T) {
	main, err := chameleon.NewPageTemplate(
		`<div metal:define-macro="greet">Hello <span metal:define-slot="who">x</span></div>`,
		chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	names, err := main.MacroNames()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "greet" {
		t.Errorf("names = %v", names)
	}
	user, err := chameleon.NewPageTemplate(
		`<div metal:use-macro="main.macros['greet']"><b metal:fill-slot="who">you</b></div>`,
		chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := user.Render(chameleon.Var{Name: "main", Value: main})
	if err != nil {
		t.Fatal(err)
	}
	if got != "<div>Hello <b>you</b></div>" {
		t.Errorf("got %q", got)
	}
}

func TestErrors(t *testing.T) {
	_, err := chameleon.NewPageTemplate(`<div tal:content="bad ///"/>`, chameleon.Options{})
	if err == nil {
		t.Fatal("expected error")
	}
	e := err.(*chameleon.Error)
	if e.Class != "ExpressionError" {
		t.Errorf("class = %s", e.Class)
	}

	tpl, err := chameleon.NewPageTemplate(`<div tal:define="dummy foo">${dummy}</div>`,
		chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = tpl.Render()
	if err == nil {
		t.Fatal("expected render error")
	}
	e = err.(*chameleon.Error)
	if e.Class != "NameError" || e.Message != "foo" {
		t.Errorf("class = %s, message = %q", e.Class, e.Message)
	}
	if !e.IsRenderError {
		t.Error("expected a render error")
	}
	if !strings.Contains(e.Text, "(line 1: col 23)") {
		t.Errorf("text = %q", e.Text)
	}
}

func TestTextTemplate(t *testing.T) {
	tpl, err := chameleon.NewPageTextTemplate("Hello, ${name}.", chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := tpl.Render(chameleon.Var{Name: "name", Value: chameleon.String("<world>")})
	if err != nil {
		t.Fatal(err)
	}
	if got != "Hello, <world>." {
		t.Errorf("got %q", got)
	}
}
