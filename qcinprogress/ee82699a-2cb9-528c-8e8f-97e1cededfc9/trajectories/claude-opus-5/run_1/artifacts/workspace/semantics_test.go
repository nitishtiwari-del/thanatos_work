// Tests for the Go implementation of Chameleon. Written: 2026-11-01.

package chameleon_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	chameleon "github.com/malthe/chameleon"
)

var reAddress = regexp.MustCompile(` at 0x[0-9a-fA-F]+`)

func normAddr(s string) string {
	return reAddress.ReplaceAllString(s, " at 0x?")
}

func TestRenderErrorText(t *testing.T) {
	tpl, err := chameleon.NewPageTemplate(
		`<div tal:define="dummy foo">${dummy}</div>`, chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = tpl.Render()
	e, ok := err.(*chameleon.Error)
	if !ok {
		t.Fatalf("unexpected error %v", err)
	}
	want := "foo\n" +
		"\n" +
		" - Expression: \"foo\"\n" +
		" - Filename:   <string>\n" +
		" - Location:   (line 1: col 23)\n" +
		" - Arguments:  target_language: <NoneType ('None',) at 0x?>\n" +
		"               repeat: <RepeatDict ('None',) at 0x?>"
	if got := normAddr(e.Text); got != want {
		t.Errorf("text =\n%q\nwant\n%q", got, want)
	}
	if e.Class != "NameError" || e.Message != "foo" {
		t.Errorf("class/message = %s/%q", e.Class, e.Message)
	}
}

func TestNestedRenderErrorText(t *testing.T) {
	inner, err := chameleon.NewPageTemplate(
		`<two tal:attributes="my_attr dict()['key-does-not-exist']" />`,
		chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	wrap, err := chameleon.NewPageTemplate(`<one tal:content="macro_inner()" />`,
		chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	tpl, err := chameleon.NewPageTemplate("\n"+
		"            <tal:defs define=\"translate string:\">\n"+
		"              <span i18n:translate=\"\">foo</span>\n"+
		"              <metal:macro use-macro=\"macro\" />\n"+
		"            </tal:defs>\n            ", chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = tpl.Render(
		chameleon.Var{Name: "macro", Value: wrap},
		chameleon.Var{Name: "macro_inner", Value: inner})
	if err == nil {
		t.Fatal("expected an error")
	}
	e := err.(*chameleon.Error)
	if e.Class != "KeyError" {
		t.Errorf("class = %s", e.Class)
	}
	want := "'key-does-not-exist'\n" +
		"\n" +
		" - Expression: \"dict()['key-does-not-exist']\"\n" +
		" - Filename:   <string>\n" +
		" - Location:   (line 1: col 29)\n" +
		" - Expression: \"macro_inner()\"\n" +
		" - Filename:   <string>\n" +
		" - Location:   (line 1: col 18)\n" +
		" - Expression: \"macro\"\n" +
		" - Filename:   <string>\n" +
		" - Location:   (line 4: col 38)\n"
	if !strings.Contains(e.Text, want) {
		t.Errorf("text =\n%s\nwant it to contain\n%s", e.Text, want)
	}
}

func TestCompileErrorText(t *testing.T) {
	_, err := chameleon.NewPageTemplate("<div tal:define=\"(a, b\"/>",
		chameleon.Options{})
	e, ok := err.(*chameleon.Error)
	if !ok {
		t.Fatalf("unexpected error %v", err)
	}
	if e.Class != "LanguageError" {
		t.Errorf("class = %s", e.Class)
	}
	if e.Message != "Invalid define syntax" {
		t.Errorf("message = %q", e.Message)
	}
	want := "Invalid define syntax\n" +
		"\n" +
		" - String:     \"(a, b\"\n" +
		" - Filename:   <string>\n" +
		" - Location:   (line 1: col 17)\n" +
		" - Source:     <div tal:define=\"(a, b\"/>\n" +
		"                                ^^^^^"
	if e.Text != want {
		t.Errorf("text =\n%q\nwant\n%q", e.Text, want)
	}

	// An invalid Python expression is an expression error.
	_, err = chameleon.NewPageTemplate("<div tal:content=\"a ///\"/>",
		chameleon.Options{})
	e = err.(*chameleon.Error)
	if e.Class != "ExpressionError" {
		t.Errorf("class = %s", e.Class)
	}
	if !strings.Contains(e.Text, " - String:     \"a ///\"") {
		t.Errorf("text = %q", e.Text)
	}
}

func TestCodeBlockScoping(t *testing.T) {
	cases := []struct{ body, want string }{
		{"<?python x = 1 ?>${x}", "1"},
		{"<?python\nitems = []\nfor i in range(3):\n    items.append(i)\n?>${items}${i}", "[0, 1, 2]2"},
		{"<?python\ndef f():\n    y = 5\n    return y\n?>${f()}${y}", "55"},
		{"<?python\ndef g(z):\n    return z\n?>${g(1)}", "1"},
		// A parameter name is a local of the generated function, so it is
		// not visible to other expressions.
		{"<?python\ndef g(z):\n    return z\n?>${g(1)}${z}",
			"!NameError: name 'z' is not defined"},
		// The name of an except clause is a real local, so expressions do
		// not see it either.
		{"<?python\ntry:\n    1 / 0\nexcept ZeroDivisionError as exc:\n    msg = 'caught'\n?>${msg}",
			"caught"},
		{"<?python\nn = 0\nwhile n < 3:\n    n += 1\n?>${n}", "3"},
		{"<?python\nif True:\n    a = 1\nelse:\n    a = 2\n?>${a}", "1"},
		{"<?python\nd = {}\nd['x'] = 1\ndel d['x']\n?>${d}", "{}"},
		{"<?python\nt = (1, 2)\na, b = t\n?>${a}${b}", "12"},
		{"<?python\nxs = [1, 2, 3]\nfirst, *rest = xs\n?>${first}${rest}", "1[2, 3]"},
		{"<?python\ndef fact(n):\n    return 1 if n < 2 else n * fact(n - 1)\n?>${fact(5)}", "120"},
		{"<?python\ndef outer():\n    def inner(v):\n        return v * 2\n    return inner(21)\n?>${outer()}", "42"},
		{"<?python\ntotal = 0\nfor i in range(5):\n    if i == 3:\n        break\n    total += i\n?>${total}", "3"},
		{"<?python assert True ?>ok", "ok"},
		{"<?python\ntry:\n    raise ValueError('x')\nexcept ValueError:\n    out = 'caught'\nfinally:\n    fin = 'done'\n?>${out}${fin}",
			"caughtdone"},
	}
	for _, c := range cases {
		// Code blocks are markup, so they need the XML mode; a text
		// template that starts with "<?python" loses everything after the
		// processing instruction.
		tpl, err := chameleon.NewPageTemplate(c.body, chameleon.Options{})
		if err != nil {
			e := err.(*chameleon.Error)
			if got := "!" + e.Class + ": " + e.Message; got != c.want {
				t.Errorf("%q -> %s, want %s", c.body, got, c.want)
			}
			continue
		}
		out, err := tpl.Render()
		if err != nil {
			e := err.(*chameleon.Error)
			out = "!" + e.Class + ": " + e.Message
		}
		if out != c.want {
			t.Errorf("%q -> %q, want %q", c.body, out, c.want)
		}
	}
}

func TestDeleteNameIsASyntaxError(t *testing.T) {
	_, err := chameleon.NewPageTextTemplate("<?python\nx = 1\ndel x\n?>",
		chameleon.Options{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if e := err.(*chameleon.Error); e.Class != "SyntaxError" {
		t.Errorf("class = %s", e.Class)
	}
}

func TestSetIterationOrder(t *testing.T) {
	// CPython's set table determines the iteration order.
	cases := [][2]string{
		{"repr({1, 2, 3})", "{1, 2, 3}"},
		{"repr({3, 2, 1})", "{1, 2, 3}"},
		{"repr({8, 16, 24})", "{8, 16, 24}"},
		{"repr({0, 8})", "{0, 8}"},
		{"repr({33, 1})", "{33, 1}"},
		{"repr({True, False})", "{False, True}"},
		{"repr(set([1, 2, 3, 4]))", "{1, 2, 3, 4}"},
	}
	checkAll(t, cases)
}

func TestEscapingAndStructure(t *testing.T) {
	html := &chameleon.Object{Class: "Literal", Attrs: map[string]chameleon.Value{}}
	html.Attrs["__html__"] = chameleon.Func("__html__",
		func(args []chameleon.Value, kwargs []chameleon.Keyword) (chameleon.Value, error) {
			return chameleon.String("<b>bold</b>"), nil
		})
	cases := []struct {
		body string
		want string
	}{
		{`<div>${v}</div>`, "<div><b>bold</b></div>"},
		{`<div tal:content="v"/>`, "<div><b>bold</b></div>"},
		{`<div class="${v}"/>`, `<div class="<b>bold</b>"/>`},
	}
	for _, c := range cases {
		got := render(t, c.body, chameleon.Var{Name: "v", Value: html})
		if got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
	// Bytes values are decoded.
	got := render(t, `<div>${v}</div>`,
		chameleon.Var{Name: "v", Value: chameleon.Bytes([]byte("a&b"))})
	if got != "<div>a&amp;b</div>" {
		t.Errorf("bytes -> %q", got)
	}
}

func TestAttributeHandling(t *testing.T) {
	d, err := chameleon.NewDict(
		[]chameleon.Value{chameleon.String("a"), chameleon.String("b")},
		[]chameleon.Value{chameleon.String("1"), chameleon.None()})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ body, want string }{
		{`<input type="input" tal:attributes="checked False"/>`, `<input type="input"/>`},
		{`<input type="input" tal:attributes="checked True"/>`,
			`<input type="input" checked="checked"/>`},
		{`<input checked="checked" tal:attributes="checked default"/>`,
			`<input checked="checked"/>`},
		{`<a tal:attributes="href 'x'; title 'y'"/>`, `<a href="x" title="y"/>`},
		{`<a title="t" tal:attributes="title nothing"/>`, `<a/>`},
		{`<a tal:attributes="d"/>`, `<a a="1"/>`},
		{`<a d="x" tal:attributes="d"/>`, `<a d="x" a="1"/>`},
		{`<a href="a${'&'}b"/>`, `<a href="a&amp;b"/>`},
		{`<a href='a${"<"}b'/>`, `<a href='a&lt;b'/>`},
	}
	for _, c := range cases {
		got := render(t, c.body, chameleon.Var{Name: "d", Value: d})
		if got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestInterpolationForms(t *testing.T) {
	cases := []struct{ body, want string }{
		{`<div>$name</div>`, "<div>$name</div>"},
		{`<div>${name}</div>`, "<div>x</div>"},
		{`<div>$${name}</div>`, "<div>${name}</div>"},
		{`<div>${name}${name}</div>`, "<div>xx</div>"},
		{`<div>a${name}b</div>`, "<div>axb</div>"},
		{`<div meta:interpolation="false">${name}</div>`, "<div>${name}</div>"},
		{`<div tal:content="string:$name"/>`, "<div>x</div>"},
		{`<div tal:content="string:$$name"/>`, "<div>$name</div>"},
		{`<div tal:content="string:${name}!"/>`, "<div>x!</div>"},
		{`<div tal:content="string:${'a' + 'b'}"/>`, "<div>ab</div>"},
	}
	for _, c := range cases {
		got := render(t, c.body, chameleon.Var{Name: "name",
			Value: chameleon.String("x")})
		if got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestFileTemplatesAndLoader(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	main := write("main.pt", `<div metal:use-macro="load: macro.pt"/>`)
	write("macro.pt", `<span metal:define-macro="x">macro</span>`)
	tpl := chameleon.NewPageTemplateFile(main, chameleon.Options{})
	if got, err := tpl.Render(); err != nil {
		t.Errorf("render: %v", err)
	} else if got != "<span>macro</span>" {
		t.Errorf("got %q", got)
	}
	if tpl.Filename() != main {
		t.Errorf("filename = %q", tpl.Filename())
	}
	ct, err := tpl.ContentType()
	if err != nil {
		t.Fatal(err)
	}
	if ct != "text/html" {
		t.Errorf("content type = %q", ct)
	}

	loader := chameleon.NewPageTemplateLoader([]string{dir}, "pt", chameleon.Options{})
	sub, err := loader.Load("macro", "")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := sub.Render(); err != nil {
		t.Fatal(err)
	} else if got != "<span>macro</span>" {
		t.Errorf("loader render = %q", got)
	}
	if _, err := loader.Load("missing", ""); err == nil {
		t.Error("expected an error for a missing template")
	} else if e := err.(*chameleon.Error); e.Class != "ValueError" {
		t.Errorf("class = %s", e.Class)
	}

	missing := chameleon.NewPageTemplateFile(filepath.Join(dir, "nope.pt"),
		chameleon.Options{})
	if _, err := missing.Render(); err == nil {
		t.Error("expected an error")
	} else if e := err.(*chameleon.Error); e.Class != "FileNotFoundError" {
		t.Errorf("class = %s, message = %q", e.Class, e.Message)
	}
}

func TestTextTemplateFileBytes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.txt")
	if err := os.WriteFile(path, []byte("Hello ${name}"), 0o600); err != nil {
		t.Fatal(err)
	}
	tpl := chameleon.NewPageTextTemplateFile(path, chameleon.Options{})
	b, err := tpl.RenderBytes(chameleon.Var{Name: "name",
		Value: chameleon.String("æ")})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "Hello æ" {
		t.Errorf("got %q", b)
	}
}

func TestBytesBodySniffing(t *testing.T) {
	tpl, err := chameleon.NewPageTemplateBytes(
		[]byte("<?xml version=\"1.0\" encoding=\"ascii\"?><a>x</a>"),
		chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ct, err := tpl.ContentType()
	if err != nil {
		t.Fatal(err)
	}
	if ct != "text/xml" {
		t.Errorf("content type = %q", ct)
	}
	enc, err := tpl.ContentEncoding()
	if err != nil {
		t.Fatal(err)
	}
	if enc != "ascii" {
		t.Errorf("content encoding = %q", enc)
	}
	// A body that cannot be decoded reports the codec error.
	_, err = chameleon.NewPageTemplateBytes([]byte("<a>\xff</a>"), chameleon.Options{})
	if err == nil {
		t.Fatal("expected a decoding error")
	}
	if e := err.(*chameleon.Error); e.Class != "UnicodeDecodeError" {
		t.Errorf("class = %s", e.Class)
	}
}

func TestI18NTranslation(t *testing.T) {
	var calls []string
	translate := chameleon.Func("translate",
		func(args []chameleon.Value, kwargs []chameleon.Keyword) (chameleon.Value, error) {
			msgid, _ := chameleon.Str(args[0])
			parts := []string{"msgid=" + msgid}
			for _, kw := range kwargs {
				if chameleon.TypeName(kw.Value) == "NoneType" {
					continue
				}
				r, err := chameleon.Repr(kw.Value)
				if err != nil {
					return nil, err
				}
				parts = append(parts, kw.Name+"="+r)
			}
			calls = append(calls, strings.Join(parts, " "))
			return chameleon.String("[" + msgid + "]"), nil
		})
	body := `<div i18n:domain="d"><p i18n:translate="">Hello</p>` +
		`<p i18n:translate="msg">Other</p>` +
		`<p i18n:translate="">Hi <span i18n:name="who">you</span>!</p>` +
		`<img i18n:attributes="alt" alt="text"/></div>`
	tpl, err := chameleon.NewPageTemplate(body, chameleon.Options{Translate: translate})
	if err != nil {
		t.Fatal(err)
	}
	got, err := tpl.Render()
	if err != nil {
		t.Fatal(err)
	}
	want := `<div><p>[Hello]</p><p>[msg]</p><p>[Hi ${who}!]</p><img alt="[text]"/></div>`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if len(calls) != 4 {
		t.Fatalf("calls = %v", calls)
	}
	if calls[0] != "msgid=Hello default='Hello' domain='d'" {
		t.Errorf("call 0 = %q", calls[0])
	}
	if !strings.Contains(calls[2], "mapping={'who': '<span>you</span>'}") {
		t.Errorf("call 2 = %q", calls[2])
	}
}
