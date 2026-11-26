package nunjucks

import (
	"strings"
	"testing"
)

// testEnv builds an environment that renders template source, with the search
// path of the original test suite so that its templates resolve.
func testEnv(t *testing.T) *Environment {
	t.Helper()
	loader := NewFileSystemLoader([]string{testTemplatesPath})
	return NewEnvironment([]Loader{loader}, Options{Dev: true})
}

// testTemplatesPath is where the templates of the ported test suite live.
const testTemplatesPath = "testdata/templates"

// render renders template source with a context, mirroring the render helper
// of the original test suite: dev mode on, and the test loader.
func render(t *testing.T, src string, vars map[string]interface{}) string {
	t.Helper()
	env := testEnv(t)
	out, err := env.RenderString(src, objFromMap(vars))
	if err != nil {
		t.Fatalf("render %q: %s", src, err.Error())
	}
	return out
}

// renderEnv renders template source with a specific environment.
func renderEnv(t *testing.T, env *Environment, src string, vars map[string]interface{}) string {
	t.Helper()
	out, err := env.RenderString(src, objFromMap(vars))
	if err != nil {
		t.Fatalf("render %q: %s", src, err.Error())
	}
	return out
}

// renderName renders a template by name.
func renderName(t *testing.T, env *Environment, name string, vars map[string]interface{}) string {
	t.Helper()
	out, err := env.Render(name, objFromMap(vars))
	if err != nil {
		t.Fatalf("render %q: %s", name, err.Error())
	}
	return out
}

// equal asserts that a template renders to the expected text. The extra
// boolean is a convenience for tests that have no context.
func equal(t *testing.T, src string, vars map[string]interface{}, expected string) {
	t.Helper()
	if out := render(t, src, vars); out != expected {
		t.Errorf("render %q = %q, want %q", src, out, expected)
	}
}

// equalEnv asserts a template renders to the expected text in an environment.
func equalEnv(t *testing.T, env *Environment, src string, vars map[string]interface{}, expected string) {
	t.Helper()
	if out := renderEnv(t, env, src, vars); out != expected {
		t.Errorf("render %q = %q, want %q", src, out, expected)
	}
}

// jinjaEqual asserts a template renders as expected with the jinja
// compatibility layer installed.
func jinjaEqual(t *testing.T, src string, vars map[string]interface{}, expected string) {
	t.Helper()
	uninstall := installJinjaCompat()
	defer uninstall()
	equal(t, src, vars, expected)
}

// errorEqual asserts that a template fails with the exact message of the
// original.
func errorEqual(t *testing.T, src string, vars map[string]interface{}, expected string) {
	t.Helper()
	env := testEnv(t)
	_, err := env.RenderString(src, objFromMap(vars))
	if err == nil {
		t.Errorf("render %q succeeded, want error %q", src, expected)
		return
	}
	if err.Error() != expected {
		t.Errorf("render %q error = %q, want %q", src, err.Error(), expected)
	}
}

// objFromMap builds a context object from a Go map. It supports the values
// the templates of the test suite use: nil, bool, numbers, strings, slices
// and maps.
func objFromMap(m map[string]interface{}) *Obj {
	obj := NewObj()
	for k, v := range m {
		obj.Set(k, valueFrom(v))
	}
	return obj
}

// valueFrom converts a Go value to a template value.
func valueFrom(v interface{}) Value {
	switch t := v.(type) {
	case nil:
		return Null{}
	case bool:
		return Bool(t)
	case int:
		return Num(float64(t))
	case float64:
		return Num(t)
	case string:
		return Str(t)
	case []interface{}:
		arr := &Arr{}
		for _, item := range t {
			arr.Items = append(arr.Items, valueFrom(item))
		}
		return arr
	case map[string]interface{}:
		obj := NewObj()
		for k, val := range t {
			obj.Set(k, valueFrom(val))
		}
		return obj
	}
	return Str(strings.TrimSpace(""))
}
