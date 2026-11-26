package jinja

import "testing"

// select_autoescape and the native environment follow the original:
// the extension lists decide per template name, default_for_string
// governs from_string, and the native environment returns the values.

func TestSelectAutoescapeExtensions(t *testing.T) {
	env, err := NewEnvironment(Options{
		AutoescapeSelect: &SelectAutoescape{
			EnabledExtensions: []string{"html", "xml"},
			DefaultForString:  false,
			Default:           true,
		},
		Loader: DictLoader(map[string]string{
			"a.html": "{{ x }}", "a.txt": "{{ x }}", "a.xml": "{{ x }}", "a": "{{ x }}",
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	vars := NewDict()
	vars.Set(Str("x"), Str("<b>"))
	for _, name := range []string{"a.html", "a.txt", "a.xml", "a"} {
		tpl, perr := env.GetTemplate(name, nil)
		if perr != nil {
			t.Errorf("%s => %v", name, perr)
			continue
		}
		got, rerr := tpl.Render(vars)
		if rerr != nil {
			t.Errorf("%s => %v", name, rerr)
			continue
		}
		if got != "&lt;b&gt;" {
			t.Errorf("%s => %q, want escaped (default true)", name, got)
		}
	}
	// default_for_string is false: from_string does not escape
	fs, perr := env.FromString("{{ x }}", nil)
	if perr != nil {
		t.Fatal(perr)
	}
	if got, _ := fs.Render(vars); got != "<b>" {
		t.Errorf("from_string => %q, want unescaped", got)
	}
	// default false: other extensions stay plain
	env2, err := NewEnvironment(Options{
		AutoescapeSelect: &SelectAutoescape{
			EnabledExtensions: []string{"html"},
			DefaultForString:  true,
			Default:           false,
		},
		Loader: DictLoader(map[string]string{"a.txt": "{{ x }}"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	tpl, err := env2.GetTemplate("a.txt", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := tpl.Render(vars); got != "<b>" {
		t.Errorf("a.txt default false => %q, want unescaped", got)
	}
	if fs2, _ := env2.FromString("{{ x }}", nil); true {
		if got, _ := fs2.Render(vars); got != "&lt;b&gt;" {
			t.Errorf("from_string default_for_string => %q, want escaped", got)
		}
	}
}

func TestNativeEnvironmentValues(t *testing.T) {
	native, err := NewNativeEnvironment(Options{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		src  string
		typ  string
		repr string
	}{
		{"{{ 1 + 2 }}", "int", "3"},
		{"{{ [1, 'a'] }}", "list", "[1, 'a']"},
		{"{{ none }}", "NoneType", "None"},
		{"{{ {'a': 1} }}", "dict", "{'a': 1}"},
		{"{{ (1, 2) }}", "tuple", "(1, 2)"},
		{"{{ 1.5 }}", "float", "1.5"},
		{"{{ 'x' }}", "str", "'x'"},
		{"{{ true }}", "bool", "True"},
		// an empty output gives None, like native_concat
		{"{% if x %}{{ x }}{% endif %}", "NoneType", "None"},
		// a single value that is not a literal stays a string
		{"{{ 'a' ~ 'b' }}", "str", "'ab'"},
		{"{{ 'a b' }}", "str", "'a b'"},
		{"a{{ 1 }}b", "str", "'a1b'"},
		// joined values parse as literals when they can
		{"{{ 1 }}{{ 2 }}", "int", "12"},
	}
	for _, c := range cases {
		tpl, perr := native.FromString(c.src, nil)
		if perr != nil {
			t.Errorf("%s => parse %v", c.src, perr)
			continue
		}
		rv, rerr := tpl.RenderValue(nil)
		if rerr != nil {
			t.Errorf("%s => %v", c.src, rerr)
			continue
		}
		if TypeName(rv) != c.typ || Repr(rv) != c.repr {
			t.Errorf("%s => %s %s, want %s %s", c.src, TypeName(rv), Repr(rv), c.typ, c.repr)
		}
	}
	// Render still gives the string form
	if tpl, _ := native.FromString("{{ [1, 'a'] }}", nil); true {
		if got, err := tpl.Render(nil); err != nil || got != "[1, 'a']" {
			t.Errorf("native render => %q %v", got, err)
		}
	}
}
