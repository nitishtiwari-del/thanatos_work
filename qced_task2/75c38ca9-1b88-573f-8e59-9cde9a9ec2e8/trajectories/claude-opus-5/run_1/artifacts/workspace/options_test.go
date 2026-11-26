package markdown2

import (
	"strings"
	"testing"
)

// These cover the constructor options that the case files do not exercise.

func TestHTML4Tags(t *testing.T) {
	assertMarkdown(t, "---", "<hr>\n", Options{HTML4Tags: true})
	assertMarkdown(t, "---", "<hr />\n", Options{})
	assertMarkdown(t, "a  \nb", "<p>a<br>\nb</p>\n", Options{HTML4Tags: true})
	assertMarkdown(t, "a  \nb", "<p>a<br />\nb</p>\n", Options{})
}

func TestTabWidth(t *testing.T) {
	// With a tab width of 8 a line needs eight leading spaces to be a code
	// block, so four spaces is still a paragraph.
	assertMarkdown(t, "        eight", "<pre><code>eight\n</code></pre>\n", Options{TabWidth: 8})
	assertMarkdown(t, "    four", "<p>four</p>\n", Options{TabWidth: 8})
	assertMarkdown(t, "    four", "<pre><code>four\n</code></pre>\n", Options{})
	// A zero tab width means the default of four.
	assertMarkdown(t, "    four", "<pre><code>four\n</code></pre>\n", Options{TabWidth: 0})
}

func TestFootnoteTitleAndSymbol(t *testing.T) {
	const source = "foo[^1]\n\n[^1]: note"
	footnotes := map[string]any{"footnotes": nil}

	html := markdownOrFatal(t, source, Options{
		Extras:               footnotes,
		FootnoteTitle:        "Back to %d",
		FootnoteReturnSymbol: "&#8593;",
	}).HTML
	for _, want := range []string{`title="Back to 1"`, ">&#8593;</a>"} {
		if !strings.Contains(html, want) {
			t.Errorf("footnote html = %q, want it to contain %q", html, want)
		}
	}

	// A title without a parameter cannot be formatted, so the original falls
	// back to the default title and symbol.
	html = markdownOrFatal(t, source, Options{
		Extras:        footnotes,
		FootnoteTitle: "No parameter here",
	}).HTML
	want := `title="Jump back to footnote 1 in the text.">&#8617;</a>`
	if !strings.Contains(html, want) {
		t.Errorf("footnote html = %q, want it to contain %q", html, want)
	}
}

func TestSafeModeReplaceAndEscape(t *testing.T) {
	assertMarkdown(t, "<div>hi</div>", "<p>[HTML_REMOVED]hi[HTML_REMOVED]</p>\n",
		Options{SafeMode: "replace"})
	assertMarkdown(t, "<div>hi</div>", "<p>&lt;div&gt;hi&lt;/div&gt;</p>\n",
		Options{SafeMode: "escape"})
}

func TestExtrasValueFromJSONShapes(t *testing.T) {
	// Extras values are the JSON decoding of the original's extra argument,
	// so numbers arrive as float64.
	assertMarkdown(t, "# h", "<h3>h</h3>\n", Options{Extras: map[string]any{"demote-headers": 2.0}})
	assertMarkdown(t, "# h", "<h1 id=\"pre-h\">h</h1>\n",
		Options{Extras: map[string]any{"header-ids": "pre"}})
}

func TestConverterKeepsHeaderIDCountsBetweenConversions(t *testing.T) {
	// "header-ids" given as a bare name resets its counters for every
	// conversion, but an explicit dict without "reset-count" does not.
	md, err := New(Options{Extras: map[string]any{"header-ids": map[string]any{}}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := convert(t, md, "# h").HTML; got != "<h1 id=\"h\">h</h1>\n" {
		t.Errorf("first conversion = %q", got)
	}
	if got, want := convert(t, md, "# h").HTML, "<h1 id=\"h-2\">h</h1>\n"; got != want {
		t.Errorf("second conversion = %q, want %q", got, want)
	}

	md, err = New(Options{Extras: map[string]any{"header-ids": nil}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for i := 0; i < 2; i++ {
		if got, want := convert(t, md, "# h").HTML, "<h1 id=\"h\">h</h1>\n"; got != want {
			t.Errorf("conversion %d = %q, want %q", i+1, got, want)
		}
	}
}

func TestLinkPatterns(t *testing.T) {
	res := markdownOrFatal(t, "See bug 42.", Options{
		Extras:       map[string]any{"link-patterns": nil},
		LinkPatterns: []LinkPattern{{Pattern: `/bug\s+(\d+)/i`, Href: `http://example.com/bug/\1`}},
	})
	want := `<p>See <a href="http://example.com/bug/42">bug 42</a>.</p>` + "\n"
	if res.HTML != want {
		t.Errorf("HTML = %q, want %q", res.HTML, want)
	}

	// A pattern that is not in "/regex/flags" form is a literal string.
	res = markdownOrFatal(t, "a.c and abc", Options{
		Extras:       map[string]any{"link-patterns": nil},
		LinkPatterns: []LinkPattern{{Pattern: "a.c", Href: "http://example.com/"}},
	})
	want = `<p><a href="http://example.com/">a.c</a> and abc</p>` + "\n"
	if res.HTML != want {
		t.Errorf("HTML = %q, want %q", res.HTML, want)
	}
}

func TestInvalidLinkPatternIsAnError(t *testing.T) {
	_, err := New(Options{
		Extras:       map[string]any{"link-patterns": nil},
		LinkPatterns: []LinkPattern{{Pattern: "/foo/z", Href: "x"}},
	})
	if err == nil {
		t.Fatal("New with an unsupported regex flag = nil error, want an error")
	}
	want := "unsupported regex flag: 'z' in '/foo/z' (must be one of 'ilsmu')"
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
}
