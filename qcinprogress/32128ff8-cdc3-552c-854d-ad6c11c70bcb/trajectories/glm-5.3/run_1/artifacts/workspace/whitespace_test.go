package jinja

import "testing"

func assertOptsRender(t *testing.T, opts Options, src, want string) {
	t.Helper()
	got, err := renderT(t, opts, src, nil)
	if err != nil {
		t.Errorf("%s (opts %+v) => error %v", src, opts, err)
		return
	}
	if got != want {
		t.Errorf("%s (opts %+v)\n  got  %q\n  want %q", src, opts, got, want)
	}
}

func TestLstripAndTrim(t *testing.T) {
	ls := Options{LstripBlocks: true}
	lt := Options{LstripBlocks: true, TrimBlocks: true}
	none := Options{}

	assertOptsRender(t, ls, "    {% if True %}\n    {% endif %}", "\n")
	assertOptsRender(t, lt, "    {% if True %}\n    {% endif %}", "")
	assertOptsRender(t, ls, "    {%+ if True %}\n    {%+ endif %}", "    \n    ")
	assertOptsRender(t, none, "    {% if True %}\n    {% endif %}", "    \n    ")
	assertOptsRender(t, none, "    {%+ if True %}\n    {%+ endif %}", "    \n    ")
	assertOptsRender(t, ls, "    hello{% if True %}\n    goodbye{% endif %}", "    hello\n    goodbye")
	assertOptsRender(t, ls, "    {% if True %}hello    {% endif %}", "hello    ")
	assertOptsRender(t, ls, "    {% if True %}a {% if True %}b {% endif %}c {% endif %}", "a b c ")
	assertOptsRender(t, ls, "    abc {% if True %}\n        hello{% endif %}", "    abc \n        hello")
	assertOptsRender(t, ls, "    {% set x = \" {% str %} \" %}{{ x }}", " {% str %} ")
	assertOptsRender(t, ls, "\n\n\n{% set hello = 1 %}", "\n\n\n")
	assertOptsRender(t, ls, "    {# if True #}\nhello\n    {#endif#}", "\nhello\n")
}

func TestStripMarkers(t *testing.T) {
	o := Options{}
	assertOptsRender(t, o, "{% for i in [1,2,3] %}{{ i }}{% endfor %}", "123")
	assertOptsRender(t, o, "  {%- if true %}x{% endif %}", "x")
	assertOptsRender(t, o, "  {#- c -#}  x", "x")
	assertOptsRender(t, o, "{% if true %}\n  x\n{% endif %}\n", "\n  x\n")
	assertOptsRender(t, Options{TrimBlocks: true}, "{% if true %}\n  x\n{% endif %}\n", "  x\n")
	assertOptsRender(t, o, "a\n  {%- if true %}\n  b\n  {%- endif %}\n  c", "a\n  b\n  c")
	assertOptsRender(t, o, "a\n  {%- if true -%}\n  b\n  {%- endif -%}\n  c", "abc")
}

func TestNewlineSequence(t *testing.T) {
	for _, seq := range []string{"\n", "\r", "\r\n"} {
		opts := Options{NewlineSequence: seq}
		got, err := renderT(t, opts, "1\n2\r\n3\n4\n", nil)
		if err != nil {
			t.Fatalf("newline_sequence %q: %v", seq, err)
		}
		want := "1" + seq + "2" + seq + "3" + seq + "4"
		if got != want {
			t.Errorf("newline_sequence %q: got %q want %q", seq, got, want)
		}
	}
}

func TestTrailingNewline(t *testing.T) {
	for _, keep := range []bool{false, true} {
		opts := Options{KeepTrailingNewline: keep}
		type c struct{ src, want string }
		for _, cs := range []c{
			{"", ""},
			{"no\nnewline", "no\nnewline"},
			{"with\nnewline\n", "with\nnewline"},
			{"with\nseveral\n\n\n", "with\nseveral\n\n"},
		} {
			got, err := renderT(t, opts, cs.src, nil)
			if err != nil {
				t.Fatalf("keep=%v %q: %v", keep, cs.src, err)
			}
			want := cs.src
			if !keep {
				want = cs.want
			}
			if got != want {
				t.Errorf("keep=%v %q: got %q want %q", keep, cs.src, got, want)
			}
		}
	}
}

func TestCustomDelimiters(t *testing.T) {
	opts := Options{
		BlockStart:    "<%",
		BlockEnd:      "%>",
		VariableStart: "${",
		VariableEnd:   "}",
		CommentStart:  "/*",
		CommentEnd:    "*/",
	}
	assertOptsRender(t, opts, "<% if true %>x<% endif %>", "x")
	assertOptsRender(t, opts, "${1 + 1}", "2")
	assertOptsRender(t, opts, "/* comment */x", "x")
}

func TestLineStatements(t *testing.T) {
	opts := Options{LineStatementPrefix: "#"}
	// A line statement consumes its whole line, like trim_blocks does.
	assertOptsRender(t, opts, "# for i in [1,2]\n{{ i }}\n# endfor", "1\n2\n")
	opts = Options{LineStatementPrefix: "#", LineCommentPrefix: "##"}
	assertOptsRender(t, opts, "# for i in [1,2]\n{{ i }}\n# endfor\n## a comment", "1\n2\n")
}

func TestRawBlockModifiers(t *testing.T) {
	cases := map[string]string{
		"a\n{% raw -%}\n r\n{% endraw +%}\nb": "a\nr\n\nb",
		"{% raw -%}x{% endraw -%}\ny":         "xy",
		"a\n{% raw %}\n r\n{% endraw %}\nb":   "a\n\n r\n\nb",
		"{% raw %}\nx\n{% endraw -%}\ny":      "\nx\ny",
		"{% raw %}x{% endraw %}y":             "xy",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
	// the plain raw begin takes no + sign; the parser then reports the
	// unknown tag like the original
	assertErrorStr(t, "{% raw +%}x{% endraw %}y",
		"TemplateSyntaxError: Encountered unknown tag 'raw'.")
}
