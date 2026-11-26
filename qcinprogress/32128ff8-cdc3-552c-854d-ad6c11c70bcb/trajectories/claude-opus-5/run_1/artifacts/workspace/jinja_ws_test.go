package jinja

import "testing"

func TestWhitespaceControl(t *testing.T) {
	plain := mustEnv(t, Options{})
	checkRenders(t, plain, []renderCase{
		{"a\n  {% if true %}\nx\n  {% endif %}\nb", "a\n  \nx\n  \nb"},
		{"a\n  {%- if true -%}\nx\n{%- endif -%}\nb", "axb"},
		{"{# c #}\nx", "\nx"},
		{"{#- c -#}\nx", "x"},
		{"{% raw %}\n{{ x }}{% endraw %}", "\n{{ x }}"},
		{"{{- 1 -}}  ", "1"},
	}, NewDict())

	trim := mustEnv(t, Options{TrimBlocks: true})
	checkRenders(t, trim, []renderCase{
		{"{% if true %}\nx{% endif %}\n", "x"},
		{"{# c #}\nx", "x"},
		{"{% if true %}\nx\n{% endif %}\n", "x\n"},
	}, NewDict())

	lstrip := mustEnv(t, Options{LstripBlocks: true})
	checkRenders(t, lstrip, []renderCase{
		{"  {% if true %}x{% endif %}", "x"},
		{"  {%+ if true %}x{% endif %}", "  x"},
		{"  {{ 1 }}", "  1"},
		{"a  {% if true %}x{% endif %}", "a  x"},
	}, NewDict())

	crlf := mustEnv(t, Options{NewlineSequence: "\r\n"})
	checkRenders(t, crlf, []renderCase{
		{"a\nb", "a\r\nb"},
		{"{{ 'a\nb' }}", "a\r\nb"},
	}, NewDict())

	if _, err := NewEnvironment(Options{NewlineSequence: "x"}); err == nil {
		t.Error("expected invalid newline_sequence error")
	}
	if _, err := NewEnvironment(Options{BlockStart: "{{"}); err == nil {
		t.Error("expected duplicate delimiter error")
	}
}

func TestNativeEnvironment(t *testing.T) {
	nat, err := NewNativeEnvironment(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		source   string
		typeName string
		repr     string
	}{
		{"{{ 1 }}{{ 2 }}", "int", "12"},
		{"{{ [1, 2] }}", "list", "[1, 2]"},
		{"{{ 'a' }}", "str", "'a'"},
		{"{{ '1' }}", "int", "1"},
		{"x{{ 1 }}", "str", "'x1'"},
		{"{{ none }}", "NoneType", "None"},
		{"{{ 1 }} {{ 2 }}", "str", "'1 2'"},
		{"{{ 1.5 }}", "float", "1.5"},
		{"{{ {'a': 1} }}", "dict", "{'a': 1}"},
		{"", "NoneType", "None"},
		{"{% for i in [1, 2] %}{{ i }}{% endfor %}", "int", "12"},
	} {
		tmpl, err := nat.FromString(tc.source, nil)
		if err != nil {
			t.Errorf("%q: %v", tc.source, err)
			continue
		}
		v, err := tmpl.RenderValue(NewDict())
		if err != nil {
			t.Errorf("%q: %v", tc.source, err)
			continue
		}
		if TypeName(v) != tc.typeName || Repr(v) != tc.repr {
			t.Errorf("%q: got %s %s, want %s %s", tc.source, TypeName(v), Repr(v), tc.typeName, tc.repr)
		}
	}
}

func TestRuntimeObjectPrinting(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ self }}", "<TemplateReference None>"},
		{"{% macro m() %}{% endmacro %}{{ m }}", "<Macro 'm'>"},
		{"{{ namespace(a=1) }}", "<Namespace {'a': 1}>"},
		{"{{ range(3) }}", "range(0, 3)"},
		{"{{ range(0, 6, 2)|list }}", "[0, 2, 4]"},
		{"{{ dict }}", "<class 'dict'>"},
		{"{% for i in [1, 2] %}{{ loop }}{% endfor %}", "<LoopContext 1/2><LoopContext 2/2>"},
		{"{{ {'a': 1}.keys() }}", "dict_keys(['a'])"},
		{"{{ {'a': 1}.items() }}", "dict_items([('a', 1)])"},
		{"{{ 1 is undefined }}{{ x }}", "False"},
	}, NewDict())
}

func TestI18nNewstyleAndTrimmed(t *testing.T) {
	e := mustEnv(t, Options{Extensions: []string{"jinja2.ext.i18n"}})
	e.InstallGettextCallables(
		func(args []Value, kwargs *Dict) (Value, error) {
			s, _ := asString(args[0])
			if s == "Hello" {
				return Str("Hallo"), nil
			}
			return args[0], nil
		},
		func(args []Value, kwargs *Dict) (Value, error) {
			n, _ := pyIndex(args[2], "int")
			if n == 1 {
				return Str("ein %(num)s"), nil
			}
			return Str("viele %(num)s"), nil
		}, true)
	vars := NewDict()
	_ = vars.Set(Str("name"), Str("Welt"))
	checkRenders(t, e, []renderCase{
		{"{% trans %}Hello{% endtrans %}", "Hallo"},
		{"{{ gettext('Hello') }}", "Hallo"},
		{"{% trans count=1 %}{{ count }} x{% pluralize %}{{ count }} xs{% endtrans %}", "ein 1"},
		{"{% trans count=3 %}{{ count }} x{% pluralize %}{{ count }} xs{% endtrans %}", "viele 3"},
	}, vars)

	trimEnv := mustEnv(t, Options{Extensions: []string{"jinja2.ext.i18n"}})
	trimEnv.InstallNullTranslations(false)
	checkRenders(t, trimEnv, []renderCase{
		{"{% trans trimmed %}\n  Hello\n  World\n{% endtrans %}", "Hello World"},
		{"{% trans %}\n  Hello\n{% endtrans %}", "\n  Hello\n"},
		{"{% trans %}100%{% endtrans %}", "100%"},
	}, vars)
}
