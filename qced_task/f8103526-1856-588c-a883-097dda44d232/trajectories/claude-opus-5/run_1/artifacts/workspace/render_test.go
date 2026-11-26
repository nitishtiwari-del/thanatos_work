package nunjucks

import (
	"strings"
	"testing"
)

// templatesPath is the directory holding the templates the tests load, the
// one the test suite of the original uses too.
const templatesPath = "tests/templates"

// renderCase is one rendering the test suite checks: a template, the values it
// reads, the options of the environment and the expected output.
type renderCase struct {
	tmpl string
	// ctx holds the values of the render context as a JSON object.
	ctx  string
	want string

	noAutoescape     bool
	throwOnUndefined bool
	trimBlocks       bool
	lstripBlocks     bool
	jinjaCompat      bool
	tags             *Tags
}

// options returns the environment options of the case. Like the test suite of
// the original, the tests ask for the full error trace.
func (c renderCase) options() Options {
	opts := DefaultOptions()
	opts.Dev = true
	opts.Autoescape = !c.noAutoescape
	opts.ThrowOnUndefined = c.throwOnUndefined
	opts.TrimBlocks = c.trimBlocks
	opts.LstripBlocks = c.lstripBlocks
	opts.JinjaCompat = c.jinjaCompat
	if c.tags != nil {
		opts.Tags = *c.tags
	}
	return opts
}

// context returns the render context of the case.
func (c renderCase) context(t *testing.T) *Context {
	t.Helper()
	if c.ctx == "" {
		return NewContext()
	}
	ctx, err := ContextFromJSON([]byte(c.ctx))
	if err != nil {
		t.Fatalf("context %s: %v", c.ctx, err)
	}
	return ctx
}

// env returns an environment that loads the templates of the test suite.
func (c renderCase) env(t *testing.T) *Env {
	t.Helper()
	return New(c.options(), NewFileSystemLoader(templatesPath))
}

// run renders the case and compares the output.
func (c renderCase) run(t *testing.T) {
	t.Helper()
	got, err := c.env(t).RenderString(c.tmpl, c.context(t))
	if err != nil {
		t.Fatalf("render %q: %v", c.tmpl, err)
	}
	if got != c.want {
		t.Errorf("render %q:\n got %q\nwant %q", c.tmpl, got, c.want)
	}
}

// runCases renders every case of a table.
func runCases(t *testing.T, cases []renderCase) {
	t.Helper()
	for _, c := range cases {
		c.run(t)
	}
}

// render renders a template with a JSON context and the default options.
func render(t *testing.T, tmpl, ctx string) string {
	t.Helper()
	c := renderCase{tmpl: tmpl, ctx: ctx}
	got, err := c.env(t).RenderString(tmpl, c.context(t))
	if err != nil {
		t.Fatalf("render %q: %v", tmpl, err)
	}
	return got
}

// renderError renders a template that is expected to fail and returns the text
// of the error.
func renderError(t *testing.T, tmpl, ctx string) string {
	t.Helper()
	c := renderCase{tmpl: tmpl, ctx: ctx}
	out, err := c.env(t).RenderString(tmpl, c.context(t))
	if err == nil {
		t.Fatalf("render %q: expected an error, got %q", tmpl, out)
	}
	return err.Error()
}

func TestCompiler(t *testing.T) {
	runCases(t, compilerCases)
}

func TestFilters(t *testing.T) {
	runCases(t, filterCases)
}

func TestTests(t *testing.T) {
	runCases(t, testCases)
}

func TestGlobals(t *testing.T) {
	runCases(t, globalCases)
}

func TestJinjaCompat(t *testing.T) {
	runCases(t, jinjaCases)
}

// TestValueMembers checks the properties and methods the values of a template
// carry, including the ones every value inherits.
func TestValueMembers(t *testing.T) {
	ctx := `{"s": "Hello World", "arr": [3, 1, 2], "num": 5, "obj": {"a": 1}}`
	cases := []struct {
		tmpl string
		want string
	}{
		{tmpl: `{{ num.hasOwnProperty('a') }}`, want: "false"},
		{tmpl: `{{ obj.hasOwnProperty('a') }}{{ obj.hasOwnProperty('b') }}`, want: "truefalse"},
		{tmpl: `{{ arr.hasOwnProperty('length') }}{{ arr.hasOwnProperty('0') }}{{ arr.hasOwnProperty('9') }}`,
			want: "truetruefalse"},
		{tmpl: `{{ s.hasOwnProperty('length') }}{{ s.hasOwnProperty(0) }}`, want: "truetrue"},
		{tmpl: `{{ arr.valueOf() }}|{{ num.valueOf() }}|{{ obj.valueOf() }}`,
			want: "3,1,2|5|[object Object]"},
		{tmpl: `{{ arr.at(-1) }}{{ s.at(-1) }}`, want: "2d"},
		{tmpl: `{{ [[1,[2]],3]|dump }}`, want: `[[1,[2]],3]`},
		{tmpl: `{{ s|slice(2)|dump }}`, want: `[&quot;Hello &quot;,&quot;World&quot;]`},
		{tmpl: `{{ arr|slice(2)|dump }}`, want: `[[3,1],[2]]`},
	}
	for _, c := range cases {
		if got := render(t, c.tmpl, ctx); got != c.want {
			t.Errorf("render %q: got %q, want %q", c.tmpl, got, c.want)
		}
	}
}

// TestRenderTemplateFile renders the templates of the test suite from the file
// system.
func TestRenderTemplateFile(t *testing.T) {
	cases := []struct {
		name string
		ctx  string
		want string
	}{
		{name: "item.njk", ctx: `{"item": "thing"}`, want: "showing thing"},
		{name: "base.njk", want: "FooBarBazFizzle"},
		{name: "base-inherit.njk", want: "Foo*Bar*BazFizzle"},
		{name: "relative/test1.njk", want: "FooTest1BazFizzle"},
		{name: "relative/test2.njk", want: "FooTest2BazFizzle"},
		{name: "relative/test-cache.njk", want: "Test1\nTest2"},
	}
	env := New(DefaultOptions(), NewFileSystemLoader(templatesPath))
	for _, c := range cases {
		ctx := NewContext()
		if c.ctx != "" {
			parsed, err := ContextFromJSON([]byte(c.ctx))
			if err != nil {
				t.Fatalf("context: %v", err)
			}
			ctx = parsed
		}
		got, err := env.Render(c.name, ctx)
		if err != nil {
			t.Fatalf("render %s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("render %s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// TestRenderStringRelativePath checks that a template given as source can
// extend a template with a relative name when it knows its own path.
func TestRenderStringRelativePath(t *testing.T) {
	env := New(DefaultOptions(), NewFileSystemLoader(templatesPath))
	got, err := env.renderStringAtPath(
		`{% extends "./relative/test1.njk" %}{% block block1 %}Test3{% endblock %}`,
		templatesPath+"/string.njk", NewContext())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if want := "FooTest3BazFizzle"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestTemplateNotFound checks the error of a template that is not there.
func TestTemplateNotFound(t *testing.T) {
	env := New(DefaultOptions(), NewFileSystemLoader(templatesPath))
	_, err := env.Render("nope.njk", NewContext())
	if err == nil {
		t.Fatal("expected an error")
	}
	if want := "Error: template not found: nope.njk"; !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not mention %q", err, want)
	}
}

// TestCachesTemplates checks that a template is read once and kept, and that
// a template can be rendered on its own.
func TestCachesTemplates(t *testing.T) {
	env := New(DefaultOptions(), NewFileSystemLoader(templatesPath))
	first, err := env.GetTemplate("item.njk")
	if err != nil {
		t.Fatalf("GetTemplate: %v", err)
	}
	second, err := env.GetTemplate("item.njk")
	if err != nil {
		t.Fatalf("GetTemplate: %v", err)
	}
	if first != second {
		t.Error("the template was read twice")
	}

	ctx := NewContext()
	ctx.Set("item", "thing")
	got, err := first.Render(ctx)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if want := "showing thing"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if first.Path() == "" {
		t.Error("the template does not know where it came from")
	}
}
