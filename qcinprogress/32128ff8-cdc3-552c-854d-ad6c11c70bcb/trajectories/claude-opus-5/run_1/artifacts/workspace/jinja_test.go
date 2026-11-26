package jinja

import (
	"testing"
)

func mustEnv(t *testing.T, opts Options) *Environment {
	t.Helper()
	e, err := NewEnvironment(opts)
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	return e
}

func render(t *testing.T, e *Environment, source string, vars *Dict) (string, error) {
	t.Helper()
	tmpl, err := e.FromString(source, nil)
	if err != nil {
		return "", err
	}
	return tmpl.Render(vars)
}

type renderCase struct {
	source string
	want   string
}

func checkRenders(t *testing.T, e *Environment, cases []renderCase, vars *Dict) {
	t.Helper()
	for _, c := range cases {
		got, err := render(t, e, c.source, vars)
		if err != nil {
			t.Errorf("%q: unexpected error: %v", c.source, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.source, got, c.want)
		}
	}
}

func TestLexingAndWhitespace(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"hello", "hello"},
		{"{# comment #}x", "x"},
		{"{% raw %}{{ x }}{% endraw %}", "{{ x }}"},
		{"a\n{%- if true %}b{% endif %}", "ab"},
		{"{{ 1 }}  {{ 2 }}", "1  2"},
		{"a{{ 'b' }}c", "abc"},
		{"{{ '\\n' }}", "\n"},
		{"x\n", "x"},
	}, NewDict())

	trim := mustEnv(t, Options{TrimBlocks: true, LstripBlocks: true})
	checkRenders(t, trim, []renderCase{
		{"{% if true %}\nyes\n{% endif %}\n", "yes\n"},
		{"    {% if true %}\nx\n{% endif %}", "x\n"},
	}, NewDict())

	keep := mustEnv(t, Options{KeepTrailingNewline: true})
	checkRenders(t, keep, []renderCase{{"x\n", "x\n"}}, NewDict())

	line := mustEnv(t, Options{LineStatementPrefix: "#", LineCommentPrefix: "##"})
	checkRenders(t, line, []renderCase{
		{"# for i in [1, 2]\n{{ i }}\n# endfor\n", "1\n2\n"},
		{"a ## comment\nb", "a\nb"},
	}, NewDict())

	custom := mustEnv(t, Options{BlockStart: "<%", BlockEnd: "%>", VariableStart: "<<", VariableEnd: ">>"})
	checkRenders(t, custom, []renderCase{
		{"<% if true %><< 1 >><% endif %>", "1"},
	}, NewDict())
}

func TestArithmeticAndComparisons(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ 1 + 2 }}", "3"},
		{"{{ 2 ** 10 }}", "1024"},
		{"{{ 2 ** 100 }}", "1267650600228229401496703205376"},
		{"{{ 7 // 2 }}", "3"},
		{"{{ -7 // 2 }}", "-4"},
		{"{{ -7 % 3 }}", "2"},
		{"{{ 7 / 2 }}", "3.5"},
		{"{{ 1 / 3 }}", "0.3333333333333333"},
		{"{{ 1e16 }}", "1e+16"},
		{"{{ 1e15 }}", "1000000000000000.0"},
		{"{{ 0.1 + 0.2 }}", "0.30000000000000004"},
		{"{{ 'ab' * 3 }}", "ababab"},
		{"{{ [1] + [2] }}", "[1, 2]"},
		{"{{ (1, 2) + (3,) }}", "(1, 2, 3)"},
		{"{{ 'a' ~ 1 ~ none }}", "a1None"},
		{"{{ 1 < 2 < 3 }}", "True"},
		{"{{ 1 == 1.0 }}", "True"},
		{"{{ 'a' in 'abc' }}", "True"},
		{"{{ 2 not in [1, 3] }}", "True"},
		{"{{ 1 if false else 2 }}", "2"},
		{"{{ not 0 }}", "True"},
		{"{{ true and 'x' }}", "x"},
		{"{{ 0 or 'y' }}", "y"},
		// Jinja parses the unary minus before the power operator.
		{"{{ -2 ** 2 }}", "4"},
	}, NewDict())

	errCases := []struct {
		source string
		class  string
		msg    string
	}{
		{"{{ 1 / 0 }}", "ZeroDivisionError", "division by zero"},
		{"{{ 1 // 0 }}", "ZeroDivisionError", "integer division or modulo by zero"},
		{"{{ 1 % 0 }}", "ZeroDivisionError", "integer modulo by zero"},
		{"{{ 1 + 'a' }}", "TypeError", "unsupported operand type(s) for +: 'int' and 'str'"},
		{"{{ 'a' + 1 }}", "TypeError", `can only concatenate str (not "int") to str`},
		{"{{ 1 < 'a' }}", "TypeError", "'<' not supported between instances of 'int' and 'str'"},
		{"{{ 1 in 2 }}", "TypeError", "argument of type 'int' is not iterable"},
	}
	for _, c := range errCases {
		_, err := render(t, e, c.source, NewDict())
		if err == nil {
			t.Errorf("%q: expected error", c.source)
			continue
		}
		je, ok := err.(*Error)
		if !ok {
			t.Errorf("%q: error is not *Error: %v", c.source, err)
			continue
		}
		if je.Class != c.class || je.Message != c.msg {
			t.Errorf("%q: got %s: %s, want %s: %s", c.source, je.Class, je.Message, c.class, c.msg)
		}
	}
}

func TestLiteralsAndAccess(t *testing.T) {
	e := mustEnv(t, Options{})
	vars := NewDict()
	d := NewDict()
	_ = d.Set(Str("a"), Int(1))
	_ = vars.Set(Str("d"), d)
	_ = vars.Set(Str("l"), List(Int(1), Int(2), Int(3)))
	checkRenders(t, e, []renderCase{
		{"{{ {'a': 1} }}", "{'a': 1}"},
		{"{{ [1, 'x', none, true] }}", "[1, 'x', None, True]"},
		{"{{ d.a }}{{ d['a'] }}", "11"},
		{"{{ d.missing }}", ""},
		{"{{ l[0] }}{{ l[-1] }}", "13"},
		{"{{ l[1:] }}", "[2, 3]"},
		{"{{ l[::-1] }}", "[3, 2, 1]"},
		{"{{ 'hello'[1:3] }}", "el"},
		{"{{ (1, 2).0 }}", "1"},
	}, vars)
}

func TestStringMethods(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ 'aBc'.upper() }}", "ABC"},
		{"{{ 'aBc'.lower() }}", "abc"},
		{"{{ 'a,b'.split(',') }}", "['a', 'b']"},
		{"{{ ' x '.strip() }}", "x"},
		{"{{ 'abc'.startswith('a') }}", "True"},
		{"{{ 'a-b'.replace('-', '+') }}", "a+b"},
		{"{{ '{} {}'.format(1, 2) }}", "1 2"},
		{"{{ '%s-%d' % ('a', 3) }}", "a-3"},
		{"{{ 'abc'.find('c') }}", "2"},
		{"{{ ','.join(['a', 'b']) }}", "a,b"},
		{"{{ 'Hello World'.title() }}", "Hello World"},
		{"{{ 'abc'.center(7, '-') }}", "--abc--"},
		{"{{ '42'.zfill(5) }}", "00042"},
		{"{{ 'x'.isalpha() }}", "True"},
		{"{{ [3, 1, 2].count(1) }}", "1"},
		{"{{ (1).bit_length() }}", "1"},
		{"{{ 1.5.is_integer() }}", "False"},
	}, NewDict())

	lst := NewDict()
	_ = lst.Set(Str("l"), List(Int(3), Int(1)))
	got, err := render(t, e, "{% do l.append(2) %}{{ l }}{% do l.sort() %}{{ l }}",
		lst)
	if err == nil {
		t.Errorf("do without extension should fail, got %q", got)
	}
	doEnv := mustEnv(t, Options{Extensions: []string{"jinja2.ext.do"}})
	checkRenders(t, doEnv, []renderCase{
		{"{% set l = [3, 1] %}{% do l.append(2) %}{{ l }}{% do l.sort() %}{{ l }}", "[3, 1, 2][1, 2, 3]"},
	}, NewDict())
}

func TestTests(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ 1 is odd }}", "True"},
		{"{{ 2 is even }}", "True"},
		{"{{ 9 is divisibleby(3) }}", "True"},
		{"{{ x is defined }}", "False"},
		{"{{ x is undefined }}", "True"},
		{"{{ none is none }}", "True"},
		{"{{ true is boolean }}", "True"},
		{"{{ 1 is integer }}", "True"},
		{"{{ 1.0 is float }}", "True"},
		{"{{ 'a' is string }}", "True"},
		{"{{ {} is mapping }}", "True"},
		{"{{ [] is sequence }}", "True"},
		{"{{ 1 is not string }}", "True"},
		{"{{ 'upper' is filter }}", "True"},
		{"{{ 'odd' is test }}", "True"},
		{"{{ 1 is eq 1 }}", "True"},
		{"{{ [1, 2, 3]|select('odd')|list }}", "[1, 3]"},
		{"{{ [1, 2, 3]|reject('odd')|list }}", "[2]"},
	}, NewDict())
}

func TestFormattingFilters(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ '%s!'|format('hi') }}", "hi!"},
		{"{{ 42.55|round }}", "43.0"},
		{"{{ 42.55|round(1, 'floor') }}", "42.5"},
		{"{{ 42|round }}", "42"},
		{"{{ '42.23'|int }}", "42"},
		{"{{ 'x'|int }}", "0"},
		{"{{ 'x'|int(5) }}", "5"},
		{"{{ '1.5'|float }}", "1.5"},
		{"{{ 'x'|float }}", "0.0"},
		{"{{ 1000|filesizeformat }}", "1.0 kB"},
		{"{{ 1|filesizeformat }}", "1 Byte"},
		{"{{ 1000000|filesizeformat(true) }}", "976.6 KiB"},
		{"{{ -3|abs }}", "3"},
		{"{{ 1234567|filesizeformat }}", "1.2 MB"},
	}, NewDict())
}

func TestTextFilters(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ 'hello world'|capitalize }}", "Hello world"},
		{"{{ 'hello world'|title }}", "Hello World"},
		{"{{ 'a b'|upper }}", "A B"},
		{"{{ '  x '|trim }}", "x"},
		{"{{ 'abc'|center(7)|replace(' ', '.') }}", "..abc.."},
		{"{{ 'one two three'|wordcount }}", "3"},
		{"{{ 'foo bar baz qux'|truncate(9) }}", "foo..."},
		{"{{ 'foo bar baz qux'|truncate(9, true) }}", "foo ba..."},
		{"{{ 'a\\nb'|indent(2, true) }}", "  a\n  b"},
		{"{{ '<b>x</b>'|striptags }}", "x"},
		{"{{ '<b>'|escape }}", "&lt;b&gt;"},
		{"{{ 'a b'|urlencode }}", "a%20b"},
		{"{{ 'hello world how are you'|wordwrap(10) }}", "hello\nworld how\nare you"},
		{"{{ 'x'|replace('x', 'y') }}", "y"},
	}, NewDict())
}

func TestDataFilters(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ [3, 1, 2]|sort }}", "[1, 2, 3]"},
		{"{{ ['b', 'A']|sort }}", "['A', 'b']"},
		{"{{ [1, 1, 2]|unique|list }}", "[1, 2]"},
		{"{{ {'b': 1, 'a': 2}|dictsort }}", "[('a', 2), ('b', 1)]"},
		{"{{ [1, 2, 3]|map('string')|list }}", "['1', '2', '3']"},
		{"{{ [1, 2, 3]|sum }}", "6"},
		{"{{ [1, 2, 3]|min }}{{ [1, 2, 3]|max }}", "13"},
		{"{{ [1, 2, 3]|first }}{{ [1, 2, 3]|last }}", "13"},
		{"{{ [1, 2, 3]|join('-') }}", "1-2-3"},
		{"{{ [1, 2, 3, 4]|batch(2)|list }}", "[[1, 2], [3, 4]]"},
		{"{{ [1, 2, 3]|slice(2)|list }}", "[[1, 2], [3]]"},
		{"{{ {'a': 1}|items|list }}", "[('a', 1)]"},
		{"{{ [1, 2]|length }}", "2"},
		{"{{ {'a': 1}|tojson }}", `{"a": 1}`},
		{"{{ {'class': 'x'}|xmlattr }}", ` class="x"`},
		{"{{ [[1, 2], [3]]|map('length')|list }}", "[2, 1]"},
		{"{{ [{'a': 1}, {'a': 2}]|map(attribute='a')|list }}", "[1, 2]"},
		{"{{ [{'a': 1}, {'a': 2}]|selectattr('a', 'eq', 2)|list }}", "[{'a': 2}]"},
		{"{{ [1, 2]|pprint }}", "[1, 2]"},
		{"{{ [1, 2, 3]|reverse|list }}", "[3, 2, 1]"},
		{"{{ 'abc'|reverse }}", "cba"},
		{"{{ [1, 2]|attr('x') }}", ""},
	}, NewDict())

	groupBy := "{% for g, items in [{'k': 'a', 'v': 1}, {'k': 'b', 'v': 2}, {'k': 'a', 'v': 3}]|groupby('k') %}{{ g }}:{{ items|map(attribute='v')|join(',') }};{% endfor %}"
	checkRenders(t, e, []renderCase{{groupBy, "a:1,3;b:2;"}}, NewDict())
}

func TestAutoescape(t *testing.T) {
	e := mustEnv(t, Options{Autoescape: true})
	vars := NewDict()
	_ = vars.Set(Str("x"), Str("<b>"))
	_ = vars.Set(Str("m"), Markup("<i>"))
	checkRenders(t, e, []renderCase{
		{"{{ x }}", "&lt;b&gt;"},
		{"{{ m }}", "<i>"},
		{"{{ x|safe }}", "<b>"},
		{"{{ m|forceescape }}", "&lt;i&gt;"},
		{"{{ x ~ m }}", "&lt;b&gt;<i>"},
		{"{{ [x, m]|join('') }}", "&lt;b&gt;<i>"},
		{"{% autoescape false %}{{ x }}{% endautoescape %}", "<b>"},
		{"{% filter upper %}{{ x }}{% endfilter %}", "&LT;B&GT;"},
		{"{{ '%s' % x }}", "&lt;b&gt;"},
		{"{{ m + x }}", "<i>&lt;b&gt;"},
	}, vars)

	off := mustEnv(t, Options{})
	checkRenders(t, off, []renderCase{
		{"{{ x }}", "<b>"},
		{"{{ m }}", "<i>"},
	}, vars)

	sel := mustEnv(t, Options{AutoescapeSelect: &SelectAutoescape{DefaultForString: true}})
	checkRenders(t, sel, []renderCase{{"{{ x }}", "&lt;b&gt;"}}, vars)
}

func TestLoops(t *testing.T) {
	e := mustEnv(t, Options{Extensions: []string{"jinja2.ext.loopcontrols"}})
	checkRenders(t, e, []renderCase{
		{"{% for i in [1, 2, 3] %}{{ i }}{% endfor %}", "123"},
		{"{% for i in [] %}x{% else %}empty{% endfor %}", "empty"},
		{"{% for a, b in [(1, 2), (3, 4)] %}{{ a }}{{ b }}{% endfor %}", "1234"},
		{"{% for i in [1, 2, 3] if i > 1 %}{{ i }}{% endfor %}", "23"},
		{"{% for i in [1, 2] %}{{ loop.index }}{{ loop.first }}{{ loop.last }}{% endfor %}",
			"1TrueFalse2FalseTrue"},
		{"{% for i in [1, 2, 3] %}{% if i == 2 %}{% break %}{% endif %}{{ i }}{% endfor %}", "1"},
		{"{% for i in [1, 2, 3] %}{% if i == 2 %}{% continue %}{% endif %}{{ i }}{% endfor %}", "13"},
		{"{% for i in [1, 2] %}{{ loop.cycle('a', 'b') }}{% endfor %}", "ab"},
		{"{% for i in [1, 2] %}{{ loop.revindex }}{% endfor %}", "21"},
		{"{% for k, v in {'a': 1}.items() %}{{ k }}{{ v }}{% endfor %}", "a1"},
		{"{% for i in 'ab' %}{{ i }}{% endfor %}", "ab"},
		{"{% for item in [{'n': 1, 'c': [{'n': 2, 'c': []}]}] recursive %}{{ item.n }}{{ loop(item.c) }}{% endfor %}", "12"},
		{"{% for i in [1, 2] %}{{ loop.previtem|default('-') }}{% endfor %}", "-1"},
	}, NewDict())
}

func TestScopingAndMacros(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{% set x = 1 %}{{ x }}", "1"},
		{"{% set x %}body{% endset %}{{ x }}", "body"},
		{"{% with a = 1 %}{{ a }}{% endwith %}{{ a|default('-') }}", "1-"},
		{"{% set ns = namespace(a=1) %}{% for i in [2] %}{% set ns.a = i %}{% endfor %}{{ ns.a }}", "2"},
		{"{% for i in [1, 2] %}{% set y = i %}{{ y }}{% endfor %}", "12"},
		{"{% macro m(a, b=2) %}{{ a }}{{ b }}{% endmacro %}{{ m(1) }}{{ m(1, 3) }}", "1213"},
		{"{% macro m() %}{{ varargs }}{{ kwargs }}{% endmacro %}{{ m(1, x=2) }}", "(1,){'x': 2}"},
		{"{% macro m() %}{{ caller() }}{% endmacro %}{% call m() %}inner{% endcall %}", "inner"},
		{"{% macro m(x) %}{{ x }}{% endmacro %}{{ m() }}", ""},
		{"{% set x = 1 %}{% if true %}{% set x = 2 %}{% endif %}{{ x }}", "2"},
		{"{% filter upper %}x{% endfilter %}", "X"},
	}, NewDict())

	if _, err := render(t, e, "{% macro m(a) %}{% endmacro %}{{ m(1, 2) }}", NewDict()); err == nil {
		t.Error("expected macro arity error")
	} else if je := err.(*Error); je.Class != "TypeError" ||
		je.Message != "macro 'm' takes not more than 1 argument(s)" {
		t.Errorf("macro arity: got %s: %s", je.Class, je.Message)
	}
}

func TestIncludeImportInheritance(t *testing.T) {
	loader := DictLoader(map[string]string{
		"base.html":  "[{% block body %}base{% endblock %}]",
		"child.html": "{% extends 'base.html' %}{% block body %}child{{ super() }}{% endblock %}",
		"inc.html":   "inc:{{ x|default('-') }}",
		"macros.html": "{% macro hello(name) %}Hello {{ name }}{% endmacro %}" +
			"{% set greeting = 'hi' %}",
	})
	e := mustEnv(t, Options{Loader: loader})
	checkRenders(t, e, []renderCase{
		{"{% include 'inc.html' %}", "inc:-"},
		{"{% set x = 1 %}{% include 'inc.html' %}", "inc:1"},
		{"{% include 'inc.html' without context %}", "inc:-"},
		{"{% include 'missing.html' ignore missing %}ok", "ok"},
		{"{% import 'macros.html' as m %}{{ m.hello('x') }}{{ m.greeting }}", "Hello xhi"},
		{"{% from 'macros.html' import hello %}{{ hello('y') }}", "Hello y"},
		{"{% include ['missing.html', 'inc.html'] %}", "inc:-"},
	}, NewDict())

	tmpl, err := e.GetTemplate("child.html", nil)
	if err != nil {
		t.Fatalf("GetTemplate: %v", err)
	}
	out, err := tmpl.Render(NewDict())
	if err != nil {
		t.Fatalf("render child: %v", err)
	}
	if out != "[childbase]" {
		t.Errorf("inheritance: got %q", out)
	}

	if _, err := e.GetTemplate("nope.html", nil); err == nil {
		t.Error("expected TemplateNotFound")
	} else if je := err.(*Error); je.Class != "TemplateNotFound" || je.Message != "nope.html" {
		t.Errorf("not found: got %s: %s", je.Class, je.Message)
	}

	sel, err := e.SelectTemplate([]string{"missing.html", "inc.html"}, nil)
	if err != nil || sel.Name() != "inc.html" {
		t.Errorf("SelectTemplate: %v %v", sel, err)
	}

	mod, err := e.GetTemplate("macros.html", nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := mod.DefaultModule()
	if err != nil {
		t.Fatal(err)
	}
	fn, ok := m.Get("hello")
	if !ok {
		t.Fatal("macro not exported")
	}
	v, err := Call(fn, []Value{Str("go")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := ToString(v); s != "Hello go" {
		t.Errorf("macro call: got %q", s)
	}
}

func TestUndefinedClasses(t *testing.T) {
	for _, tc := range []struct {
		kind   UndefinedKind
		source string
		want   string
		errMsg string
	}{
		{DefaultUndefined, "{{ x }}", "", ""},
		{DefaultUndefined, "{{ x.y }}", "", "'x' is undefined"},
		{ChainableUndefined, "{{ x.y.z }}", "", ""},
		{DebugUndefined, "{{ x }}", "{{ x }}", ""},
		{StrictUndefined, "{{ x }}", "", "'x' is undefined"},
	} {
		e := mustEnv(t, Options{Undefined: tc.kind})
		got, err := render(t, e, tc.source, NewDict())
		if tc.errMsg != "" {
			if err == nil {
				t.Errorf("%v %q: expected error", tc.kind, tc.source)
				continue
			}
			je := err.(*Error)
			if je.Class != "UndefinedError" || je.Message != tc.errMsg {
				t.Errorf("%v %q: got %s: %s", tc.kind, tc.source, je.Class, je.Message)
			}
			continue
		}
		if err != nil {
			t.Errorf("%v %q: %v", tc.kind, tc.source, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%v %q: got %q want %q", tc.kind, tc.source, got, tc.want)
		}
	}
}

func TestSyntaxErrors(t *testing.T) {
	e := mustEnv(t, Options{})
	for _, tc := range []struct {
		source string
		class  string
		lineno int
		msg    string
	}{
		{"{% for %}", "TemplateSyntaxError", 1, "Expected an expression, got 'end of statement block'"},
		{"{{ 1 + }}", "TemplateSyntaxError", 1, "unexpected 'end of print statement'"},
		{"{% endif %}", "TemplateSyntaxError", 1, "Encountered unknown tag 'endif'."},
		{"{% if true %}", "TemplateSyntaxError", 1,
			"Unexpected end of template. Jinja was looking for the following tags: 'elif' or 'else' or 'endif'. The innermost block that needs to be closed is 'if'."},
		{"{{ x|nosuchfilter }}", "TemplateAssertionError", 1, "No filter named 'nosuchfilter'."},
		{"{{ x is nosuchtest }}", "TemplateAssertionError", 1, "No test named 'nosuchtest'."},
		{"{% block a %}{% endblock %}{% block a %}{% endblock %}", "TemplateAssertionError", 1,
			"block 'a' defined twice"},
	} {
		// Compiling runs both the parser and the code generator's checks;
		// Environment.parse only runs the parser.
		_, err := e.FromString(tc.source, nil)
		if err == nil {
			t.Errorf("%q: expected error", tc.source)
			continue
		}
		if tc.class == "TemplateSyntaxError" {
			if perr := e.Parse(tc.source); perr == nil {
				t.Errorf("%q: Parse should fail too", tc.source)
			}
		}
		je := err.(*Error)
		if je.Class != tc.class || je.Message != tc.msg || je.Lineno != tc.lineno {
			t.Errorf("%q: got %s/%d: %s", tc.source, je.Class, je.Lineno, je.Message)
		}
	}
}

func TestSandboxAndNative(t *testing.T) {
	sb, err := NewSandboxedEnvironment(Options{})
	if err != nil {
		t.Fatal(err)
	}
	vars := NewDict()
	_ = vars.Set(Str("l"), List(Int(1)))
	out, err := render(t, sb, "{{ l.append }}", vars)
	if err != nil {
		t.Fatalf("sandbox attr: %v", err)
	}
	if out == "" {
		t.Error("list.append should be accessible in the plain sandbox")
	}

	imm, err := NewImmutableSandboxedEnvironment(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := render(t, imm, "{{ l.append(2) }}", vars); err == nil {
		t.Error("expected SecurityError")
	} else if je := err.(*Error); je.Class != "SecurityError" {
		t.Errorf("immutable sandbox: got %s: %s", je.Class, je.Message)
	}

	nat, err := NewNativeEnvironment(Options{})
	if err != nil {
		t.Fatal(err)
	}
	tmpl, err := nat.FromString("{{ 1 + 2 }}", nil)
	if err != nil {
		t.Fatal(err)
	}
	v, err := tmpl.RenderValue(NewDict())
	if err != nil {
		t.Fatal(err)
	}
	if TypeName(v) != "int" || Repr(v) != "3" {
		t.Errorf("native: got %s %s", TypeName(v), Repr(v))
	}
	tmpl2, _ := nat.FromString("[1, 2]", nil)
	v2, err := tmpl2.RenderValue(NewDict())
	if err != nil {
		t.Fatal(err)
	}
	if TypeName(v2) != "list" {
		t.Errorf("native literal_eval: got %s %s", TypeName(v2), Repr(v2))
	}
}

func TestI18n(t *testing.T) {
	e := mustEnv(t, Options{Extensions: []string{"jinja2.ext.i18n"}})
	e.InstallNullTranslations(false)
	vars := NewDict()
	_ = vars.Set(Str("name"), Str("World"))
	_ = vars.Set(Str("count"), Int(2))
	checkRenders(t, e, []renderCase{
		{"{% trans %}Hello{% endtrans %}", "Hello"},
		{"{% trans %}Hello {{ name }}{% endtrans %}", "Hello World"},
		{"{% trans count=count %}{{ count }} item{% pluralize %}{{ count }} items{% endtrans %}", "2 items"},
		{"{{ _('Hi') }}", "Hi"},
		{"{{ gettext('Hi') }}", "Hi"},
		{"{{ ngettext('a', 'b', 2) }}", "b"},
	}, vars)

	ns := mustEnv(t, Options{Extensions: []string{"jinja2.ext.i18n"}})
	ns.InstallNullTranslations(true)
	checkRenders(t, ns, []renderCase{
		{"{{ gettext('Hello %(name)s', name='x') }}", "Hello x"},
		{"{% trans %}Hello {{ name }}{% endtrans %}", "Hello World"},
	}, vars)
}

func TestFinalizeAndCustomCallables(t *testing.T) {
	e := mustEnv(t, Options{Finalize: func(v Value) (Value, error) {
		if _, ok := v.(noneVal); ok {
			return Str(""), nil
		}
		return v, nil
	}})
	e.AddFilter("twice", func(args []Value, kwargs *Dict) (Value, error) {
		if len(args) != 1 {
			return nil, NewError("TypeError", "twice() takes exactly one argument")
		}
		return binMul(args[0], Int(2))
	})
	e.AddTest("big", func(args []Value, kwargs *Dict) (Value, error) {
		c, err := compareOp("gt", args[0], Int(10))
		return c, err
	})
	e.AddGlobal("answer", Int(42))
	checkRenders(t, e, []renderCase{
		{"{{ none }}", ""},
		{"{{ 3|twice }}", "6"},
		{"{{ 20 is big }}", "True"},
		{"{{ answer }}", "42"},
	}, NewDict())

	if _, err := render(t, e, "{{ 1|twice(2) }}", NewDict()); err == nil {
		t.Error("expected custom filter error")
	}
}
