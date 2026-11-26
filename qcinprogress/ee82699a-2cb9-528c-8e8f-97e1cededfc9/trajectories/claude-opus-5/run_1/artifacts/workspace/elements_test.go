// Tests for the Go implementation of Chameleon. Written: 2026-11-01.

package chameleon

import (
	"strings"
	"testing"
)

// renderEvents re-renders parser events, as the original's parser test does.
func renderEvents(t *testing.T, events []*pevent) string {
	t.Helper()
	var out []string
	var render func(ev *pevent)
	render = func(ev *pevent) {
		switch ev.kind {
		case "element":
			tag := ev.start
			out = append(out, tag.prefix.String()+tag.name.String())
			for _, a := range tag.attrs {
				out = append(out, a.space.String()+a.name.String()+a.eq.String()+
					a.quote.String()+a.value.String()+a.quote.String())
			}
			out = append(out, tag.suffix.String())
			for _, child := range ev.children {
				render(child)
			}
			if ev.end != nil {
				out = append(out, ev.end.prefix.String()+ev.end.name.String()+
					ev.end.space.String()+ev.end.suffix.String())
			}
		case "text", "comment", "cdata", "default":
			out = append(out, ev.token.String())
		case "start_tag":
			node := ev.start
			out = append(out, node.prefix.String()+node.name.String()+
				node.space.String()+node.suffix.String())
		default:
			t.Fatalf("not implemented: %s", ev.kind)
		}
	}
	for _, ev := range events {
		render(ev)
	}
	return strings.Join(out, "")
}

// TestParserRoundTrip checks that parsing and re-rendering markup is lossless.
func TestParserRoundTrip(t *testing.T) {
	sources := []string{
		"<html>\n  <body py:with=\"text 'Hello world!'\">\n    ${text}\n" +
			"    $text\n  </body>\n  ${text | 'Goodbye world!'}\n</html>\n",
		"<html>\n  <body>\n    <h1><br><br>Hello world</h1>\n  </body>\n</html>\n",
		"<html>\n  <body>\n    <h1 class=title align=center>Hello world</h1>\n" +
			"  </body>\n</html>\n",
		"<html>\n  <body>\n    <select name=\"foo2\" multiple " +
			"style=\"visibility: hidden\">\n      <option value=\"1\">this " +
			"should</option>\n      <option value=\"2\">remain hidden right?" +
			"</option>\n    </select>\n  </body>\n</html>\n",
		"<!-- comment --><![CDATA[ data ]]><!DOCTYPE html>",
		"<?xml version=\"1.0\"?><a b='c' d/>",
		"text with < and & and ${'x'}",
	}
	for _, src := range sources {
		tokens := iterXML(src, "<string>")
		parser := newElementParser(tokens, map[string]string{
			"xmlns": nsXMLNS,
			"xml":   nsXML,
			"py":    "http://genshi.edgewall.org/",
		}, true)
		events, err := parser.parseAll()
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if got := renderEvents(t, events); got != src {
			t.Errorf("round trip of %q gave %q", src, got)
		}
	}
}

// TestTokenizerPartitions checks that the tokenizer covers the whole source.
func TestTokenizerPartitions(t *testing.T) {
	sources := []string{
		"<a>text</a>",
		"<a b=c d='e' f=\"g\" h>",
		"<!-- x -- y -->",
		"<![CDATA[x]]>",
		"<!DOCTYPE html PUBLIC \"-//W3C//DTD\" [ <!ENTITY x \"y\"> ]>",
		"<?php echo 1; ?>",
		"</a >",
		"<a/>",
		"a < b > c",
		"<a href=foo>",
	}
	for _, src := range sources {
		var b strings.Builder
		for _, tok := range iterXML(src, "") {
			b.WriteString(tok.String())
		}
		if b.String() != src {
			t.Errorf("tokens of %q join to %q", src, b.String())
		}
	}
}

func TestTokenLocation(t *testing.T) {
	tok := newToken("stuff", 5, "more\nstuff", true, "mystuff.txt")
	line, col := tok.Location()
	if line != 2 || col != 0 {
		t.Errorf("location = (%d, %d), want (2, 0)", line, col)
	}
}

func TestComputeSourceMarker(t *testing.T) {
	cases := []struct {
		line   string
		column int
		expr   string
		size   int
		want   string
	}{
		{"foo bar", 4, "bar", 7, "foo bar\n    ^^^"},
		{"foo ${bar}", 4, "bar", 10, "foo ${bar}\n      ^^^"},
		{"  foo bar", 6, "bar", 6, "... oo bar\n       ^^^"},
		{"  foo bar baz  ", 6, "bar", 6, "... o bar ...\n      ^^^"},
		{"  foo bar baz  ", 6, "bar baz", 10, "... oo bar baz\n       ^^^^^^^"},
		{"      foo bar", 10, "bar", 5, "... o bar\n      ^^^"},
		{"      foo bar", 10, "boo", 5, "... o bar\n      ^"},
	}
	for _, c := range cases {
		s, marker := computeSourceMarker(c.line, c.column, c.expr, c.size)
		got := s + "\n" + marker
		if got != c.want {
			t.Errorf("marker for %q:\n got %q\nwant %q", c.line, got, c.want)
		}
	}
}
