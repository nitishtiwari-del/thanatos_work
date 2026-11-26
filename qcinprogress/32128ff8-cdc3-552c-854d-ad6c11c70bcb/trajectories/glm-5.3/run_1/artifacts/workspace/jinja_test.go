package jinja

import (
	"sort"
	"strings"
	"testing"
)

func renderT(t *testing.T, opts Options, src string, vars *Dict) (string, *Error) {
	t.Helper()
	env, err := NewEnvironment(opts)
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	tpl, err := env.FromString(src, nil)
	if err != nil {
		if e, ok := err.(*Error); ok {
			return "", e
		}
		t.Fatalf("FromString: %v", err)
	}
	out, err := tpl.Render(vars)
	if err != nil {
		if e, ok := err.(*Error); ok {
			return "", e
		}
		t.Fatalf("render error: %v", err)
	}
	return out, nil
}

func assertRender(t *testing.T, src, want string) {
	t.Helper()
	got, err := renderT(t, Options{}, src, nil)
	if err != nil {
		t.Errorf("%s => error %v", src, err)
		return
	}
	if got != want {
		t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
	}
}

// assertVars renders a template with a context built from pairs.
func assertVars(t *testing.T, src, want string, pairs ...interface{}) {
	t.Helper()
	env, err := NewEnvironment(Options{})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	tpl, err := env.FromString(src, nil)
	if err != nil {
		t.Errorf("%s => parse error %v", src, err)
		return
	}
	out, err := tpl.Render(testVars(t, pairs...))
	if err != nil {
		t.Errorf("%s => error %v", src, err)
		return
	}
	if out != want {
		t.Errorf("%s\n  got  %q\n  want %q", src, out, want)
	}
}

// testVars builds a context dict from string/Value pairs; Go slices,
// maps and plain strings are converted to template values.
func testVars(t *testing.T, pairs ...interface{}) *Dict {
	t.Helper()
	d := NewDict()
	for i := 0; i+1 < len(pairs); i += 2 {
		name, _ := pairs[i].(string)
		d.Set(Str(name), testValue(t, pairs[i+1]))
	}
	return d
}

func testValue(t *testing.T, v interface{}) Value {
	t.Helper()
	switch x := v.(type) {
	case Value:
		return x
	case nil:
		return None()
	case bool:
		return Bool(x)
	case string:
		return Str(x)
	case int:
		return Int(int64(x))
	case int64:
		return Int(x)
	case float64:
		return Float(x)
	case []interface{}:
		var items []Value
		for _, item := range x {
			items = append(items, testValue(t, item))
		}
		return List(items...)
	case map[string]interface{}:
		// Go map iteration is random, so the keys are visited in
		// sorted order to keep test values deterministic.
		d := NewDict()
		names := make([]string, 0, len(x))
		for k := range x {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			d.Set(Str(k), testValue(t, x[k]))
		}
		return d
	}
	t.Fatalf("testValue: unsupported %T", v)
	return nil
}

func assertError(t *testing.T, src, class, message string) {
	t.Helper()
	got, err := renderT(t, Options{}, src, nil)
	if err == nil {
		t.Errorf("%s => expected %s, got %q", src, class, got)
		return
	}
	if err.Class != class || err.Message != message {
		t.Errorf("%s\n  got  %s: %s\n  want %s: %s", src, err.Class, err.Message, class, message)
	}
}

// assertVarsError renders a template with a context built from pairs
// and expects the original's exception.
func assertVarsError(t *testing.T, src, class, message string, pairs ...interface{}) {
	t.Helper()
	env, err := NewEnvironment(Options{})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	tpl, err := env.FromString(src, nil)
	if err != nil {
		t.Errorf("%s => parse error %v", src, err)
		return
	}
	_, rerr := tpl.Render(testVars(t, pairs...))
	if rerr == nil {
		t.Errorf("%s => expected %s, rendered without error", src, class)
		return
	}
	e, ok := rerr.(*Error)
	if !ok {
		t.Errorf("%s => non-jinja error %v", src, rerr)
		return
	}
	if e.Class != class || e.Message != message {
		t.Errorf("%s\n  got  %s: %s\n  want %s: %s", src, e.Class, e.Message, class, message)
	}
}

func TestRenderBasics(t *testing.T) {
	cases := map[string]string{
		"{{ 1 + 2 }}":                 "3",
		"{{ [1, 2, 3] }}":             "[1, 2, 3]",
		"{{ (1, 2) }}":                "(1, 2)",
		"{{ {'a': 1} }}":              "{'a': 1}",
		"{{ 7 // 2 }}":                "3",
		"{{ 7 % 2 }}":                 "1",
		"{{ 2 ** 10 }}":               "1024",
		"{{ 2.0 }}":                   "2.0",
		"{{ 100000000000000000000 }}": "100000000000000000000",
		"{{ 'a' ~ 1 ~ [1,2] }}":       "a1[1, 2]",
		"{{ 'x' * 3 }}":               "xxx",
		"{{ none }}":                  "None",
		"{{ true }}":                  "True",
		"{{ 1 == 1.0 }}":              "True",
		"{{ 'a' < 'b' }}":             "True",
		"{{ 1 < 2 < 3 }}":             "True",
		"{{ 'a' in 'abc' }}":          "True",
		"{{ not 1 }}":                 "False",
		"{{ 1 if 2 > 1 else 'no' }}":  "1",
		"{{ -5 }}":                    "-5",
		"{{ x|default('d') }}":        "d",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}

func TestForLoop(t *testing.T) {
	assertRender(t, "{% for i in [1,2,3] %}{{ i }},{% endfor %}", "1,2,3,")
	assertRender(t, "{% for i in [1,2,3] %}{{ loop.index }}:{{ i }} {% endfor %}", "1:1 2:2 3:3 ")
	assertRender(t, "{% for i in [] %}x{% else %}empty{% endfor %}", "empty")
	assertRender(t, "{% for i in [1,2,3] if i != 2 %}{{ i }}{% endfor %}", "13")
	assertRender(t, "{% for k, v in {'a': 1}|dictsort %}{{ k }}{{ v }}{% endfor %}", "a1")
	assertRender(t, "{% for i in range(3) %}{{ i }}{% endfor %}", "012")
	assertRender(t, "{% for i in 'ab' %}{{ i }}{% endfor %}", "ab")
	assertRender(t, "{% for i in [1,2,3] %}{{ loop.cycle('a','b') }}{% endfor %}", "aba")
	assertRender(t, "{% for i in [1,2,3] %}{{ loop.length }}{{ loop.revindex }}{% endfor %}", "333231")
	assertRender(t, "{% for i in [1,2] %}{{ loop.changed(i) }},{% endfor %}", "True,True,")
}

func TestGeneratorFilters(t *testing.T) {
	assertRender(t, "{{ [1,2,3,4,5]|batch(2)|list }}", "[[1, 2], [3, 4], [5]]")
	assertRender(t, "{{ [1,2,3,4,5]|batch(2, 0)|list }}", "[[1, 2], [3, 4], [5, 0]]")
	assertRender(t, "{{ [1,2,3,4]|map('string')|join('-') }}", "1-2-3-4")
	assertRender(t, "{{ [1,2,3,4]|select('odd')|join(',') }}", "1,3")
	assertRender(t, "{{ [1,2,3,4]|reject('odd')|join(',') }}", "2,4")
	assertRender(t, "{{ [1,2,3,4,5]|slice(2)|list }}", "[[1, 2, 3], [4, 5]]")
	assertRender(t, "{{ [1,2,3,4,5]|slice(3)|list }}", "[[1, 2], [3, 4], [5]]")
}

func TestMacros(t *testing.T) {
	assertRender(t, "{% macro m(a, b=2) %}[{{ a }}{{ b }}]{% endmacro %}{{ m(1) }}", "[12]")
	assertRender(t, "{% macro m(a, b=2) %}[{{ a }}{{ b }}]{% endmacro %}{{ m(1, 3) }}", "[13]")
	assertRender(t, "{% macro m(a, b=2) %}[{{ a }}{{ b }}]{% endmacro %}{{ m(b=9, a=8) }}", "[89]")
	assertRender(t, "{% macro m() %}x{{ varargs }}{{ kwargs.k }}{% endmacro %}{{ m(1, 2, k=3) }}", "x(1, 2)3")
	assertRender(t, "{% macro m() %}a{% endmacro %}{{ m.name }}", "m")
}

func TestScoping(t *testing.T) {
	assertRender(t, "{% set x = 5 %}{{ x }}", "5")
	assertRender(t, "{% set x %}body{% endset %}{{ x }}", "body")
	assertRender(t, "{% with a = 1 %}{{ a }}{% endwith %}", "1")
	assertRender(t, "{% set ns = namespace(x=1) %}{% for i in [1,2] %}{% set ns.x = i %}{% endfor %}{{ ns.x }}", "2")
	assertRender(t, "{% for i in [1,2] %}{% set x = i %}{% endfor %}{{ x }}", "")
	assertRender(t, "{% if true %}{% set x = 1 %}{{ x }}{% endif %}", "1")
}

func TestFilters(t *testing.T) {
	assertRender(t, "{{ [3,1,2]|sort|join(',') }}", "1,2,3")
	assertRender(t, "{{ [3,1,2]|sort(reverse=true)|join(',') }}", "3,2,1")
	assertRender(t, "{{ 'hello'|upper }}", "HELLO")
	assertRender(t, "{{ 'HEllo'|title }}", "Hello")
	assertRender(t, "{{ 'a<b>'|escape }}", "a&lt;b&gt;")
	assertRender(t, "{{ [1,2,3]|sum }}", "6")
	assertRender(t, "{{ 'Hello World'|replace('o', '0') }}", "Hell0 W0rld")
	assertRender(t, "{{ 42.55|round }}", "43.0")
	assertRender(t, "{{ 42.55|round(1, 'floor') }}", "42.5")
	assertRender(t, "{{ 15|round(-1) }}", "20")
	assertRender(t, "{{ 12345678|filesizeformat }}", "12.3 MB")
	assertRender(t, "{{ 'a b c'|wordcount }}", "3")
	assertRender(t, "{{ 2000|filesizeformat(true) }}", "2.0 KiB")
	assertRender(t, "{{ 'foo bar baz qux'|truncate(9) }}", "foo...")
	assertRender(t, "{{ 'foo bar baz qux'|truncate(9, True) }}", "foo ba...")
	assertRender(t, "{{ 'foo bar baz qux'|truncate(11) }}", "foo bar baz qux")
	assertRender(t, "{{ 'foo bar baz qux'|truncate(11, False, '...', 0) }}", "foo bar...")
	assertRender(t, "{{ '  x  '|trim }}", "x")
	assertRender(t, "{{ [1,2,3,4]|batch(2)|list|length }}", "2")
}

func TestTestsAndErrors(t *testing.T) {
	assertRender(t, "{% if 1 is odd %}odd{% endif %}", "odd")
	assertRender(t, "{% if [1] is iterable %}y{% endif %}", "y")
	assertRender(t, "{% if none is none %}y{% endif %}", "y")
	assertError(t, "{{ 1/0 }}", "ZeroDivisionError", "division by zero")
	assertError(t, "{{ 'a' + 1 }}", "TypeError",
		`can only concatenate str (not "int") to str`)
	assertError(t, "{{ 1 < 'a' }}", "TypeError",
		`'<' not supported between instances of 'int' and 'str'`)
}

func TestWhitespaceControl(t *testing.T) {
	assertRender(t, "a\n  {%- if true %}\n  b\n  {%- endif %}\n  c", "a\n  b\n  c")
	assertRender(t, "a\n  {%- if true -%}\n  b\n  {%- endif -%}\n  c", "abc")
	opts := Options{TrimBlocks: true, LstripBlocks: true}
	got, err := renderT(t, opts, "{% if true %}\n  x\n{% endif %}\n", nil)
	if err != nil {
		t.Fatalf("trim_blocks error: %v", err)
	}
	want := "  x"
	if !strings.HasPrefix(got, want) {
		t.Errorf("trim_blocks/lstrip_blocks: got %q want prefix %q", got, want)
	}
}

func TestExtensions(t *testing.T) {
	env, err := NewEnvironment(Options{Extensions: []string{"jinja2.ext.loopcontrols", "jinja2.ext.do"}})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	tpl, err := env.FromString("{% for i in [1,2,3,4] %}{% if i == 3 %}{% break %}{% endif %}{{ i }}{% endfor %}", nil)
	if err != nil {
		t.Fatalf("FromString: %v", err)
	}
	out, err := tpl.Render(nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if out != "12" {
		t.Errorf("loopcontrols break: got %q", out)
	}
}

func TestUndefinedClasses(t *testing.T) {
	for _, kind := range []UndefinedKind{DefaultUndefined, StrictUndefined, ChainableUndefined, DebugUndefined} {
		env, err := NewEnvironment(Options{Undefined: kind})
		if err != nil {
			t.Fatalf("NewEnvironment: %v", err)
		}
		tpl, err := env.FromString("{{ missing }}", nil)
		if err != nil {
			t.Fatalf("FromString: %v", err)
		}
		out, err := tpl.Render(nil)
		switch kind {
		case StrictUndefined:
			if err == nil {
				t.Errorf("strict: expected error, got %q", out)
			}
		default:
			if err != nil {
				t.Errorf("kind %d: unexpected error %v", kind, err)
			}
		}
	}
}

func TestSandbox(t *testing.T) {
	env, err := NewSandboxedEnvironment(Options{})
	if err != nil {
		t.Fatalf("NewSandboxedEnvironment: %v", err)
	}
	// The unsafe attribute becomes an undefined that prints empty.
	tpl, err := env.FromString("{{ foo.__class__ }}", nil)
	if err != nil {
		t.Fatalf("FromString: %v", err)
	}
	out, err := tpl.Render(NewDictVars(t, "foo", Int(42)))
	if err != nil || out != "" {
		t.Errorf("sandbox __class__: got %q err %v", out, err)
	}
	// Using it raises the SecurityError.
	tpl2, err := env.FromString("{{ foo.__class__.__subclasses__() }}", nil)
	if err != nil {
		t.Fatalf("FromString: %v", err)
	}
	_, err = tpl2.Render(NewDictVars(t, "foo", Int(42)))
	if err == nil || err.(*Error).Class != "SecurityError" {
		t.Errorf("sandbox __class__ call: got %v", err)
	}
	env2, err := NewImmutableSandboxedEnvironment(Options{})
	if err != nil {
		t.Fatalf("NewImmutableSandboxedEnvironment: %v", err)
	}
	tpl3, err := env2.FromString("{{ [].append(23) }}", nil)
	if err != nil {
		t.Fatalf("FromString: %v", err)
	}
	_, err = tpl3.Render(nil)
	if err == nil || err.(*Error).Class != "SecurityError" {
		t.Errorf("immutable append: got %v", err)
	}
	env3, err := NewSandboxedEnvironment(Options{})
	if err != nil {
		t.Fatalf("NewSandboxedEnvironment: %v", err)
	}
	tpl4, err := env3.FromString("{{ range(5)|list }}", nil)
	if err != nil {
		t.Fatalf("FromString: %v", err)
	}
	out4, err := tpl4.Render(nil)
	if err != nil || out4 != "[0, 1, 2, 3, 4]" {
		t.Errorf("sandbox range: got %q err %v", out4, err)
	}
}

// NewDictVars builds a template context from name/value pairs.
func NewDictVars(t *testing.T, pairs ...interface{}) *Dict {
	t.Helper()
	d := NewDict()
	for i := 0; i+1 < len(pairs); i += 2 {
		name, _ := pairs[i].(string)
		v, ok := pairs[i+1].(Value)
		if !ok {
			t.Fatalf("NewDictVars: unsupported %T", pairs[i+1])
		}
		d.Set(Str(name), v)
	}
	return d
}

func TestNativeEnvironment(t *testing.T) {
	env, err := NewNativeEnvironment(Options{})
	if err != nil {
		t.Fatalf("NewNativeEnvironment: %v", err)
	}
	tpl, err := env.FromString("{{ 1 + 2 }}", nil)
	if err != nil {
		t.Fatalf("FromString: %v", err)
	}
	v, err := tpl.RenderValue(nil)
	if err != nil {
		t.Fatalf("RenderValue: %v", err)
	}
	if TypeName(v) != "int" || Repr(v) != "3" {
		t.Errorf("native int: got %s %s", TypeName(v), Repr(v))
	}
}

func TestModule(t *testing.T) {
	env, err := NewEnvironment(Options{})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	tpl, err := env.FromString("{% macro m(x) %}[{{ x }}]{% endmacro %}{% set v = 5 %}", nil)
	if err != nil {
		t.Fatalf("FromString: %v", err)
	}
	mod, err := tpl.MakeModule(nil)
	if err != nil {
		t.Fatalf("MakeModule: %v", err)
	}
	fn, ok := mod.Get("m")
	if !ok {
		t.Fatalf("module macro missing")
	}
	res, err := Call(fn, []Value{Int(3)}, nil)
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if got, _ := ToString(res); got != "[3]" {
		t.Errorf("macro call: got %s", Repr(res))
	}
}
