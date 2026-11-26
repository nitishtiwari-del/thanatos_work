package jinja

import "testing"

// HTML character references decode to UTF-8, the way html.unescape does
// in the original, including the Windows-1252 replacements for
// &128;-&159; style references.

func TestHTMLEntities(t *testing.T) {
	cases := map[string]string{
		`{{ 'Main &raquo;\t<em>About</em>'|striptags }}`: "Main » About",
		`{{ '&eacute;'|striptags }}`:                     "é",
		`{{ '&nbsp;|&copy;&reg;'|striptags }}`:           "\u00a0|©®",
		`{{ '&#65;'|striptags }}`:                        "A",
		`{{ '&#x41;'|striptags }}`:                       "A",
		`{{ '&#128;'|striptags }}`:                       "€",
		`{{ '&#129;'|striptags }}`:                       "\u0081",
		`{{ '&#0;'|striptags }}`:                         "\ufffd",
		`{{ '&notanentity;'|striptags }}`:                "¬anentity;",
		`{{ '&amp&lt;'|striptags }}`:                     "&<",
		`{{ m.unescape() }}`:                             "<p>a & b</p>",
		`{{ '&lt;b&gt;x&lt;/b&gt;'|striptags }}`:         "<b>x</b>",
		`{{ mk|striptags }}`:                             "a & b",
	}
	vars := NewDict()
	vars.Set(Str("m"), Markup("<p>a &amp; b</p>"))
	vars.Set(Str("mk"), Markup("<p>a &amp; b</p>"))
	for src, want := range cases {
		got, err := renderT(t, Options{}, src, vars)
		if err != nil {
			t.Errorf("%s => error %v", src, err)
			continue
		}
		if got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
}
