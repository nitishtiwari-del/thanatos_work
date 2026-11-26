package jinja

import "testing"

func TestScopingQuirks(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		// Assignments inside a loop do not leak out and restart each iteration.
		{"{% set x = 1 %}{% for i in [1, 2] %}{{ x }}{% set x = x + 1 %}{% endfor %}{{ x }}", "111"},
		{"{% for i in [1, 2] %}{% set x = (x|default(0)) + 1 %}{{ x }}{% endfor %}", "11"},
		// Namespaces work around that.
		{"{% set ns = namespace(n=0) %}{% for i in [1, 2] %}{% set ns.n = ns.n + i %}{% endfor %}{{ ns.n }}", "3"},
		// Blocks have their own scope but see context variables.
		{"{% set a = 'A' %}{% block b %}{{ a }}{% endblock %}", "A"},
		{"{% with x = 1, y = x %}{{ x }}{{ y|default('-') }}{% endwith %}", "1-"},
		{"{% macro m() %}{% set z = 1 %}{{ z }}{% endmacro %}{{ m() }}{{ z|default('-') }}", "1-"},
	}, NewDict())
}

func TestInheritanceDetails(t *testing.T) {
	loader := DictLoader(map[string]string{
		"a.html":      "A[{% block x %}a{% endblock %}][{% block y %}y{% endblock %}]",
		"b.html":      "{% extends 'a.html' %}{% block x %}b{% endblock %}",
		"c.html":      "{% extends 'b.html' %}{% block x %}c<{{ super() }}>{% endblock %}",
		"self.html":   "{% block head %}H{% endblock %}{{ self.head() }}",
		"req.html":    "{% block need required %}{% endblock %}",
		"req2.html":   "{% extends 'req.html' %}{% block need %}ok{% endblock %}",
		"scoped.html": "{% for i in [1, 2] %}{% block item scoped %}{{ i }}{% endblock %}{% endfor %}",
		"dyn.html":    "{% extends parent %}{% block x %}dyn{% endblock %}",
	})
	e := mustEnv(t, Options{Loader: loader})
	for _, tc := range []struct{ name, want string }{
		{"c.html", "A[c<b>][y]"},
		{"self.html", "HH"},
		{"req2.html", "ok"},
		{"scoped.html", "12"},
	} {
		tmpl, err := e.GetTemplate(tc.name, nil)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got, err := tmpl.Render(NewDict())
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}

	tmpl, err := e.GetTemplate("req.html", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tmpl.Render(NewDict()); err == nil {
		t.Error("expected required block error")
	} else if je := err.(*Error); je.Class != "TemplateRuntimeError" ||
		je.Message != "Required block 'need' not found" {
		t.Errorf("required: got %s: %s", je.Class, je.Message)
	}

	dyn, err := e.GetTemplate("dyn.html", nil)
	if err != nil {
		t.Fatal(err)
	}
	vars := NewDict()
	_ = vars.Set(Str("parent"), Str("a.html"))
	got, err := dyn.Render(vars)
	if err != nil {
		t.Fatal(err)
	}
	if got != "A[dyn][y]" {
		t.Errorf("dynamic extends: got %q", got)
	}
}

func TestModules(t *testing.T) {
	e := mustEnv(t, Options{})
	tmpl, err := e.FromString("body{% macro m(x) %}M{{ x }}{% endmacro %}{% set v = 7 %}", nil)
	if err != nil {
		t.Fatal(err)
	}
	mod, err := tmpl.MakeModule(NewDict())
	if err != nil {
		t.Fatal(err)
	}
	if mod.String() != "body" {
		t.Errorf("module str: %q", mod.String())
	}
	if v, ok := mod.Get("v"); !ok || Repr(v) != "7" {
		t.Errorf("module export: %v %v", v, ok)
	}
	m, _ := mod.Get("m")
	out, err := Call(m, []Value{Int(3)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := ToString(out); s != "M3" {
		t.Errorf("macro from module: %q", s)
	}
	if TypeName(mod.Value()) != "TemplateModule" {
		t.Errorf("module value type: %s", TypeName(mod.Value()))
	}
}

func TestMoreFilters(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ {'b': 2, 'a': 1}|dictsort(by='value', reverse=true) }}", "[('b', 2), ('a', 1)]"},
		{"{{ {'a': 1, 'b': [1, 2]}|pprint }}", "{'a': 1, 'b': [1, 2]}"},
		{"{{ {'b': 1, 'a': 2}|pprint }}", "{'a': 2, 'b': 1}"},
		{"{{ [1, 2]|tojson }}", "[1, 2]"},
		{"{{ {'a': '<x>'}|tojson }}", `{"a": "\u003cx\u003e"}`},
		{"{{ 'x'|tojson }}", `"x"`},
		{"{{ 'http://example.com'|urlize }}",
			`<a href="http://example.com" rel="noopener">http://example.com</a>`},
		{"{{ 'a@b.com'|urlize }}", `<a href="mailto:a@b.com">a@b.com</a>`},
		{"{{ 'averyveryverylongword'|wordwrap(5) }}", "avery\nveryv\neryло"[:0] + "avery\nveryv\nerylo\nngwor\nd"},
		{"{{ 'a\\n\\nb'|indent(2, blank=true) }}", "a\n  \n  b"},
		{"{{ range(3)|list }}", "[0, 1, 2]"},
		{"{{ dict(a=1) }}", "{'a': 1}"},
		{"{{ cycler('a', 'b').next() }}", "a"},
		{"{{ joiner('-')() }}", ""},
		{"{{ [1, 2, 3]|sum(start=10) }}", "16"},
		{"{{ []|first }}", ""},
		{"{{ []|min }}", ""},
		{"{{ 'abc'|list }}", "['a', 'b', 'c']"},
		{"{{ 2.675|round(2) }}", "2.67"},
		{"{{ '%.2f'|format(1.005) }}", "1.00"},
		{"{{ '{:>5}'.format('x') }}", "    x"},
		{"{{ '{:05.2f}'.format(1.5) }}", "01.50"},
		{"{{ '{0}{1}{0}'.format('a', 'b') }}", "aba"},
		{"{{ '%05.1f' % 3.14159 }}", "003.1"},
		{"{{ '%x' % 255 }}", "ff"},
		{"{{ '%r' % 'a' }}", "'a'"},
	}, NewDict())
}

func TestRuntimeErrors(t *testing.T) {
	e := mustEnv(t, Options{})
	for _, tc := range []struct {
		source string
		class  string
		msg    string
	}{
		{"{{ undefined_name.attr }}", "UndefinedError", "'undefined_name' is undefined"},
		{"{{ [1][5] + 1 }}", "UndefinedError", "list object has no element 5"},
		{"{{ {'a': 1}['b'] + 1 }}", "UndefinedError", "'dict object' has no attribute 'b'"},
		{"{{ {}|length(1) }}", "TypeError", "len() takes exactly one argument (2 given)"},
		{"{{ 'a'|center('x') }}", "TypeError", "'str' object cannot be interpreted as an integer"},
		{"{{ [1]|join(1, 2, 3) }}", "TypeError",
			"sync_do_join() takes from 2 to 4 positional arguments but 5 were given"},
		{"{{ 1|sort }}", "TypeError", "'int' object is not iterable"},
		{"{{ [1, 'a']|sort }}", "TypeError", "'<' not supported between instances of 'str' and 'int'"},
		{"{{ {}|dictsort(by='x') }}", "FilterArgumentError", `You can only sort by either "key" or "value"`},
		{"{{ [1]|map }}", "FilterArgumentError", "map requires a filter argument"},
		{"{{ 'x'|round }}", "TypeError", "type str doesn't define __round__ method"},
		{"{{ range('a') }}", "TypeError", "'str' object cannot be interpreted as an integer"},
		{"{{ range() }}", "TypeError", "range expected at least 1 argument, got 0"},
		{"{{ cycler() }}", "RuntimeError", "at least one item has to be provided"},
		{"{{ none() }}", "TypeError", "'NoneType' object is not callable"},

		{"{{ {}|xmlattr(1, 2) }}", "TypeError",
			"do_xmlattr() takes from 2 to 3 positional arguments but 4 were given"},
	} {
		_, err := render(t, e, tc.source, NewDict())
		if err == nil {
			t.Errorf("%q: expected error", tc.source)
			continue
		}
		je, ok := err.(*Error)
		if !ok {
			t.Errorf("%q: not a jinja error: %v", tc.source, err)
			continue
		}
		if je.Class != tc.class {
			t.Errorf("%q: got class %s (%s), want %s", tc.source, je.Class, je.Message, tc.class)
			continue
		}
		if tc.msg != "" && je.Message != tc.msg {
			t.Errorf("%q: got %q, want %q", tc.source, je.Message, tc.msg)
		}
	}
}

func TestValuesAPI(t *testing.T) {
	if Repr(Float(0.1)) != "0.1" {
		t.Errorf("float repr: %s", Repr(Float(0.1)))
	}
	if Repr(Str("a'b")) != `"a'b"` {
		t.Errorf("str repr: %s", Repr(Str("a'b")))
	}
	if Repr(Markup("<b>")) != "Markup('<b>')" {
		t.Errorf("markup repr: %s", Repr(Markup("<b>")))
	}
	if Repr(Tuple(Int(1))) != "(1,)" {
		t.Errorf("tuple repr: %s", Repr(Tuple(Int(1))))
	}
	d := NewDict()
	if err := d.Set(List(), Int(1)); err == nil {
		t.Error("expected unhashable error")
	}
	_ = d.Set(Int(1), Str("a"))
	if v, ok := d.Get(Float(1.0)); !ok || Repr(v) != "'a'" {
		t.Errorf("numeric dict key: %v %v", v, ok)
	}
	if TypeName(None()) != "NoneType" || TypeName(Bool(true)) != "bool" {
		t.Error("type names")
	}
	b, err := Truthy(List())
	if err != nil || b {
		t.Error("empty list is falsey")
	}
}
