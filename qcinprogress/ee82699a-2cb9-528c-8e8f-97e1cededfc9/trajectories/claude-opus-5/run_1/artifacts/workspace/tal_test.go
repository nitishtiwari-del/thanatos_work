// Tests for the Go implementation of Chameleon. Written: 2026-11-01.

package chameleon_test

import (
	"strings"
	"testing"

	chameleon "github.com/malthe/chameleon"
)

func TestOnErrorInfo(t *testing.T) {
	cases := []struct{ body, want string }{
		{`<div tal:on-error="string:caught" tal:content="undefined"/>`,
			"<div>caught</div>"},
		{`<div tal:on-error="error.type.__name__" tal:content="undefined"/>`,
			"<div>NameError</div>"},
		{`<div tal:on-error="error.value" tal:content="undefined"/>`,
			"<div>undefined</div>"},
		{`<tal:block on-error="string:oops"><p tal:content="undefined"/></tal:block>`,
			"oops"},
		{`<div tal:on-error="structure string:<b>x</b>" tal:content="undefined"/>`,
			"<div><b>x</b></div>"},
	}
	for _, c := range cases {
		if got := render(t, c.body); got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestOnErrorHandler(t *testing.T) {
	var seen []string
	handler := chameleon.Func("handler",
		func(args []chameleon.Value, kwargs []chameleon.Keyword) (chameleon.Value, error) {
			seen = append(seen, chameleon.TypeName(args[0]))
			return chameleon.None(), nil
		})
	tpl, err := chameleon.NewPageTemplate(
		`<tal:block on-error="string:error">${test}</tal:block>`,
		chameleon.Options{OnErrorHandler: handler})
	if err != nil {
		t.Fatal(err)
	}
	out, err := tpl.Render()
	if err != nil {
		t.Fatal(err)
	}
	if out != "error" {
		t.Errorf("out = %q", out)
	}
	if len(seen) != 1 || seen[0] != "NameError" {
		t.Errorf("handler calls = %v", seen)
	}
}

func TestSwitchAndCase(t *testing.T) {
	cases := []struct{ body, want string }{
		{`<div tal:switch="2"><p tal:case="1">a</p><p tal:case="2">b</p></div>`,
			"<div><p>b</p></div>"},
		{`<div tal:switch="3"><p tal:case="1">a</p><p tal:case="default">d</p></div>`,
			"<div><p>d</p></div>"},
		{`<div tal:switch="1"><p tal:case="1">a</p><p tal:case="1">b</p></div>`,
			"<div><p>a</p></div>"},
		{`<div tal:switch="'x'"><p tal:case="'x'">a</p></div>`, "<div><p>a</p></div>"},
	}
	for _, c := range cases {
		if got := render(t, c.body); got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestDefineScopes(t *testing.T) {
	cases := []struct{ body, want string }{
		{`<div tal:define="(a, b) (1, 2)">${a}${b}</div>`, "<div>12</div>"},
		{`<div tal:define="a 1; b a + 1">${b}</div>`, "<div>2</div>"},
		{`<div><span tal:define="x 1">${x}</span><span tal:content="x|'gone'"/></div>`,
			"<div><span>1</span><span>gone</span></div>"},
		{`<div><span tal:define="global x 1">${x}</span><span tal:content="x"/></div>`,
			"<div><span>1</span><span>1</span></div>"},
		{`<div tal:define="x 1"><span tal:define="x 2">${x}</span>${x}</div>`,
			"<div><span>2</span>1</div>"},
		{`<div tal:define="attrs attrs"/>`, "<div/>"},
		{`<div class="c" tal:content="attrs['class']"/>`, `<div class="c">c</div>`},
	}
	for _, c := range cases {
		if got := render(t, c.body); got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestMacroNamesAndFallback(t *testing.T) {
	tpl, err := chameleon.NewPageTemplate(
		`<div metal:define-macro="one"/><div metal:define-macro="two-part"/>`,
		chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	names, err := tpl.MacroNames()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "one,two-part" {
		t.Errorf("names = %v", names)
	}
	// A macro is reachable by its original name through subscription.
	user, err := chameleon.NewPageTemplate(
		`<div metal:use-macro="main['two-part']"/>`, chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := user.Render(chameleon.Var{Name: "main", Value: tpl}); err != nil {
		t.Fatal(err)
	} else if got != "<div/>" {
		t.Errorf("got %q", got)
	}
	// A missing macro raises a KeyError.
	bad, err := chameleon.NewPageTemplate(
		`<div metal:use-macro="main.macros['missing']"/>`, chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = bad.Render(chameleon.Var{Name: "main", Value: tpl})
	if err == nil {
		t.Fatal("expected an error")
	}
	e := err.(*chameleon.Error)
	if e.Class != "KeyError" {
		t.Errorf("class = %s", e.Class)
	}
	// str() of a KeyError is the repr of its argument.
	if e.Message != `"Macro does not exist: 'missing'."` {
		t.Errorf("message = %q", e.Message)
	}
}

func TestOmitTagAndReplace(t *testing.T) {
	cases := []struct{ body, want string }{
		{`<div tal:replace="nothing"/>`, ""},
		{`<div tal:replace="default">d</div>`, "<div>d</div>"},
		{`<div tal:replace="structure 'x'"/>`, "x"},
		{`<div tal:omit-tag="" tal:content="'x'"/>`, "x"},
		{`<div tal:omit-tag="1"/>`, ""},
		{`<div tal:omit-tag="''">x</div>`, "<div>x</div>"},
	}
	for _, c := range cases {
		if got := render(t, c.body); got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestEntitiesInAttributes(t *testing.T) {
	cases := []struct{ body, want string }{
		{`<div tal:content="'&amp;'"/>`, "<div>&amp;</div>"},
		{`<div tal:define="x 'a&amp;b'">${x}</div>`, "<div>a&amp;b</div>"},
		{`<div title="&amp;"/>`, `<div title="&amp;"/>`},
		{`<div tal:attributes="title '&lt;'"/>`, `<div title="&lt;"/>`},
	}
	for _, c := range cases {
		if got := render(t, c.body); got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestRepeatOverIterables(t *testing.T) {
	cases := []struct{ body, want string }{
		{`<tal:b repeat="i []">x</tal:b>`, ""},
		{`<tal:b repeat="i nothing">x</tal:b>`, ""},
		{`<tal:b repeat="i 'ab'">${i}</tal:b>`, "ab"},
		{`<tal:b repeat="i (x for x in range(2))">${i}</tal:b>`, "01"},
		{`<tal:b repeat="i {'a': 1}">${i}</tal:b>`, "a"},
		{`<tal:b repeat="(k, v) {'a': 1}.items()">${k}${v}</tal:b>`, "a1"},
		{`<tal:b repeat="i range(2)"><tal:c repeat="j range(2)">${i}${j}</tal:c></tal:b>`,
			"00011011"},
	}
	for _, c := range cases {
		if got := render(t, c.body); got != c.want {
			t.Errorf("%q -> %q, want %q", c.body, got, c.want)
		}
	}
}

func TestOptions(t *testing.T) {
	tpl, err := chameleon.NewPageTemplate(`<div>${1}</div>`,
		chameleon.Options{Filename: "my.pt"})
	if err != nil {
		t.Fatal(err)
	}
	if tpl.Filename() != "my.pt" {
		t.Errorf("filename = %q", tpl.Filename())
	}
	// A default expression type of "string" changes bare expressions.
	tpl, err = chameleon.NewPageTemplate(`<div tal:content="a b"/>`,
		chameleon.Options{DefaultExpression: "string"})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := tpl.Render(); err != nil {
		t.Fatal(err)
	} else if got != "<div>a b</div>" {
		t.Errorf("got %q", got)
	}
	// Comment interpolation can be switched off.
	tpl, err = chameleon.NewPageTemplate(`<!-- ${"x"} -->`,
		chameleon.Options{DisableCommentInterpolation: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := tpl.Render(); err != nil {
		t.Fatal(err)
	} else if got != `<!-- ${"x"} -->` {
		t.Errorf("got %q", got)
	}
	// Boolean attributes are configurable.
	tpl, err = chameleon.NewPageTemplate(`<input tal:attributes="foo True"/>`,
		chameleon.Options{BooleanAttributes: []string{"foo"}})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := tpl.Render(); err != nil {
		t.Fatal(err)
	} else if got != `<input foo="foo"/>` {
		t.Errorf("got %q", got)
	}
	// Extra builtins are available to expressions.
	tpl, err = chameleon.NewPageTemplate(`<div>${extra}</div>`,
		chameleon.Options{ExtraBuiltins: []chameleon.Var{
			{Name: "extra", Value: chameleon.String("e")}}})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := tpl.Render(); err != nil {
		t.Fatal(err)
	} else if got != "<div>e</div>" {
		t.Errorf("got %q", got)
	}
	// Trimming attribute whitespace.
	doc := "<div\n  class=\"x\"\n  id=\"y\"\n/>"
	plain, err := chameleon.NewPageTemplate(doc, chameleon.Options{})
	if err != nil {
		t.Fatal(err)
	}
	trimmed, err := chameleon.NewPageTemplate(doc,
		chameleon.Options{TrimAttributeSpace: true})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := plain.Render()
	b, _ := trimmed.Render()
	if strings.Count(a, " ") <= strings.Count(b, " ") {
		t.Errorf("trimming did not reduce whitespace: %q vs %q", a, b)
	}
}

func TestUnrestrictedNamespace(t *testing.T) {
	body := `<div v-bind:id="x"/>`
	if _, err := chameleon.NewPageTemplate(body, chameleon.Options{}); err == nil {
		t.Error("expected an undefined namespace error")
	}
	tpl, err := chameleon.NewPageTemplate(body,
		chameleon.Options{UnrestrictedNamespace: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := tpl.Render(); err != nil {
		t.Fatal(err)
	} else if got != body {
		t.Errorf("got %q", got)
	}
}
