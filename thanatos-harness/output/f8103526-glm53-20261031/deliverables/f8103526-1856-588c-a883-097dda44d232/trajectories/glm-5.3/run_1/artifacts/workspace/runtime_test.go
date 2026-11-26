package nunjucks

import (
	"strings"
	"testing"
)

// TestRuntimeReportsFailedCalls ports the runtime suite of the original: the
// error messages of failed function calls.
func TestRuntimeReportsFailedCalls(t *testing.T) {
	cases := []struct {
		template string
		wants    string
	}{
		{`{{ foo("cvan") }}`, "Unable to call `foo`, which is undefined"},
		{`{{ foo["bar"]("cvan") }}`, `foo["bar"]`},
		{`{{ foo.bar("second call") }}`, `foo["bar"]`},
		{`{{ foo.barThatIsLongerThanTen() }}`, `foo["barThatIsLongerThanTen"]`},
		{`{{ foo.bar("multiple", "args") }}`, `foo["bar"]`},
		{`{{ foo["bar"]["zip"]("multiple", "args") }}`, `foo["bar"]["zip"]`},
	}
	for _, tc := range cases {
		env := testEnv(t)
		_, err := env.RenderString(tc.template, NewObj())
		if err == nil {
			t.Errorf("render %q succeeded, want an error containing %q", tc.template, tc.wants)
			continue
		}
		if !strings.Contains(err.Error(), tc.wants) {
			t.Errorf("render %q error = %q, want it to contain %q", tc.template, err.Error(), tc.wants)
		}
	}
}

// TestRuntimeAllowsUndefinedMacroArgs ports the test that undefined macro
// arguments in the last position are allowed.
func TestRuntimeAllowsUndefinedMacroArgs(t *testing.T) {
	out := render(t, `{% macro foo(bar, baz) %}{{ bar }} {{ baz }}{% endmacro %}`+
		`{{ foo("hello", nosuchvar) }}`, nil)
	if want := "hello "; out != want {
		t.Errorf("render = %q, want %q", out, want)
	}
}

// TestRuntimeDoesNotReadObjectPrototype ports the test that a variable only
// found on Object.prototype is not picked up by a context lookup. The original
// reads payload because it extends the context object, but the lookup of the
// original only consults the copy of the context.
func TestRuntimeDoesNotReadObjectPrototype(t *testing.T) {
	out := render(t, `{{ payload }}`, map[string]interface{}{})
	if out != "" {
		t.Errorf("render = %q, want %q", out, "")
	}
}

// TestAPIForcesParentCompilation ports the api test that an extends
// compiles the parent template.
func TestAPIForcesParentCompilation(t *testing.T) {
	env := testEnv(t)
	tmpl, err := env.GetTemplate("base-inherit.njk")
	if err != nil {
		t.Fatalf("getTemplate: %s", err.Error())
	}
	out, err := tmpl.render(NewObj(), nil)
	if err != nil {
		t.Fatalf("render: %s", err.Error())
	}
	if want := "Foo*Bar*BazFizzle"; out != want {
		t.Errorf("render = %q, want %q", out, want)
	}
}

// TestAPIHandlesRelativePaths ports the api test for relative template names.
func TestAPIHandlesRelativePaths(t *testing.T) {
	env := testEnv(t)
	for name, want := range map[string]string{
		"relative/test1.njk": "FooTest1BazFizzle",
		"relative/test2.njk": "FooTest2BazFizzle",
	} {
		tmpl, err := env.GetTemplate(name)
		if err != nil {
			t.Fatalf("getTemplate %q: %s", name, err.Error())
		}
		out, err := tmpl.render(NewObj(), nil)
		if err != nil {
			t.Fatalf("render %q: %s", name, err.Error())
		}
		if out != want {
			t.Errorf("render %q = %q, want %q", name, out, want)
		}
	}
}

// TestAPIHandlesCacheForRelativePaths ports the api test that a template
// included twice through relative paths renders both.
func TestAPIHandlesCacheForRelativePaths(t *testing.T) {
	env := testEnv(t)
	tmpl, err := env.GetTemplate("relative/test-cache.njk")
	if err != nil {
		t.Fatalf("getTemplate: %s", err.Error())
	}
	out, err := tmpl.render(NewObj(), nil)
	if err != nil {
		t.Fatalf("render: %s", err.Error())
	}
	if want := "Test1\nTest2"; out != want {
		t.Errorf("render = %q, want %q", out, want)
	}
}

// TestLoaderRejectsOutsidePaths ports the loader tests: templates outside the
// search paths are not found.
func TestLoaderRejectsOutsidePaths(t *testing.T) {
	env := NewEnvironment([]Loader{NewFileSystemLoader([]string{"testdata/templates"})},
		Options{Dev: true})
	if _, err := env.GetTemplate("../cmd/nunjucks-render/main.go"); err == nil {
		t.Error("getTemplate outside the search path succeeded, want an error")
	}
	if _, err := env.GetTemplate("nosuch.njk"); err == nil {
		t.Error("getTemplate of a missing template succeeded, want an error")
	}
}

// TestCoreRendersString ports the core test that a template source renders.
func TestCoreRendersString(t *testing.T) {
	env := testEnv(t)
	out, err := env.RenderString("Hello {{ name }}", objFromMap(map[string]interface{}{"name": "world"}))
	if err != nil {
		t.Fatalf("renderString: %s", err.Error())
	}
	if want := "Hello world"; out != want {
		t.Errorf("renderString = %q, want %q", out, want)
	}
}
