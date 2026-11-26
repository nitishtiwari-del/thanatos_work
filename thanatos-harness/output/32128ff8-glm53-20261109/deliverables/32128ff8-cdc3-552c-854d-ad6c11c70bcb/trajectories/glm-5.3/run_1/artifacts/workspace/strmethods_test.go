package jinja

import "testing"

// Python's str.splitlines does not produce a trailing empty element,
// and the indent filter relies on the same quirk the original uses.

func TestSplitLines(t *testing.T) {
	cases := map[string]string{
		`{{ ''.splitlines()|list }}`:           "[]",
		`{{ 'a'.splitlines()|list }}`:          "['a']",
		`{{ 'a\n'.splitlines()|list }}`:        "['a']",
		`{{ 'a\nb'.splitlines()|list }}`:       "['a', 'b']",
		`{{ 'a\nb\n'.splitlines()|list }}`:     "['a', 'b']",
		`{{ '\n'.splitlines()|list }}`:         "['']",
		`{{ 'a\r\nb'.splitlines()|list }}`:     "['a', 'b']",
		`{{ 'a\rb'.splitlines()|list }}`:       "['a', 'b']",
		`{{ 'a\vb'.splitlines()|list }}`:       "['a', 'b']",
		`{{ 'a\x85b'.splitlines()|list }}`:     "['a', 'b']",
		`{{ 'a b'.splitlines()|list }}`:        "['a', 'b']",
		`{{ 'a\nb'.splitlines(true)|list }}`:   "['a\\n', 'b']",
		`{{ 'a\rb'.splitlines(true)|list }}`:   "['a\\r', 'b']",
		`{{ 'a\r\nb'.splitlines(true)|list }}`: "['a\\r\\n', 'b']",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}

func TestIndentFilter(t *testing.T) {
	cases := map[string]string{
		`{{ 'a\nb'|indent(2) }}`:                "a\n  b",
		`{{ 'a\nb'|indent(2, true) }}`:          "  a\n  b",
		`{{ 'a\nb'|indent('>>') }}`:             "a\n>>b",
		`{{ 'a\n\nb'|indent(2) }}`:              "a\n\n  b",
		`{{ 'a\n\nb'|indent(2, false, true) }}`: "a\n  \n  b",
		`{{ 'a'|indent(2) }}`:                   "a",
		`{{ 'a\nb'|indent }}`:                   "a\n    b",
		`{{ 'a\n\n\nb'|indent(1) }}`:            "a\n\n\n b",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}
