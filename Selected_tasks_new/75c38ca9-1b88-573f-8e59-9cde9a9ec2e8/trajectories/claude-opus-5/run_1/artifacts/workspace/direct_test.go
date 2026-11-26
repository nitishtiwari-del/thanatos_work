package markdown2

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// convert is a helper that fails the test if conversion returns an error.
func convert(t *testing.T, c *Converter, text string) *Result {
	t.Helper()
	res, err := c.Convert(text)
	if err != nil {
		t.Fatalf("Convert(%q) returned error: %v", text, err)
	}
	return res
}

func markdownOrFatal(t *testing.T, text string, opts Options) *Result {
	t.Helper()
	res, err := Markdown(text, opts)
	if err != nil {
		t.Fatalf("Markdown(%q, %+v) returned error: %v", text, opts, err)
	}
	return res
}

func assertMarkdown(t *testing.T, text, want string, opts Options) {
	t.Helper()
	got := markdownOrFatal(t, text, opts).HTML
	if got != want {
		t.Errorf("Markdown(%q):\n got: %q\nwant: %q", text, got, want)
	}
}

func TestHeaderIDsFromFileVars(t *testing.T) {
	md, err := New(Options{UseFileVars: true})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, tc := range []struct{ option, headingID string }{
		{"", "heading"},
		{"=chapter", "chapter-heading"},
	} {
		modeline := fmt.Sprintf("<!-- -*- markdown-extras: header-ids%s -*- -->\n", tc.option)
		html := convert(t, md, modeline+"# Heading\n").HTML
		want := fmt.Sprintf(`<h1 id="%s">Heading</h1>`, tc.headingID)
		if !strings.Contains(html, want) {
			t.Errorf("Convert(%q) = %q, want it to contain %q", modeline, html, want)
		}
		if got := convert(t, md, "# Heading\n").HTML; got != "<h1>Heading</h1>\n" {
			t.Errorf("Convert(\"# Heading\\n\") = %q, want %q", got, "<h1>Heading</h1>\n")
		}
	}
}

func TestTOCFromFileVars(t *testing.T) {
	md, err := New(Options{UseFileVars: true})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, option := range []string{"toc", "header-ids, toc"} {
		modeline := fmt.Sprintf("<!-- -*- markdown-extras: %s -*- -->\n", option)
		res := convert(t, md, modeline+"# Heading\n")
		if !strings.Contains(res.HTML, `<h1 id="heading">Heading</h1>`) {
			t.Errorf("Convert(%q) = %q, want it to contain the heading id", option, res.HTML)
		}
		if res.TOCHTML == nil || !strings.Contains(*res.TOCHTML, `<a href="#heading">Heading</a>`) {
			t.Errorf("Convert(%q) toc_html = %v, want it to contain the heading link", option, res.TOCHTML)
		}
		if got := convert(t, md, "# Heading\n").HTML; got != "<h1>Heading</h1>\n" {
			t.Errorf("Convert(\"# Heading\\n\") = %q, want %q", got, "<h1>Heading</h1>\n")
		}
	}
}

func TestFootnoteNumbersResetBetweenConversions(t *testing.T) {
	md, err := New(Options{Extras: map[string]any{"footnotes": nil}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	convert(t, md, "First[^first], second[^second].\n\n[^first]: First note.\n[^second]: Second note.")
	html := convert(t, md, "Second[^second].\n\n[^second]: Second note.").HTML
	for _, want := range []string{`<a href="#fn-second">1</a>`, `<li id="fn-second">`} {
		if !strings.Contains(html, want) {
			t.Errorf("second conversion = %q, want it to contain %q", html, want)
		}
	}
}

func TestManyDistinctCodeSpans(t *testing.T) {
	var source, expected []string
	for i := 0; i < 1000; i++ {
		source = append(source, fmt.Sprintf("`value_%d`", i))
		expected = append(expected, fmt.Sprintf("<p><code>value_%d</code></p>", i))
	}
	want := strings.Join(expected, "\n\n") + "\n"
	assertMarkdown(t, strings.Join(source, "\n\n"), want, Options{})
}

func TestUnescapeNestedTokens(t *testing.T) {
	md, err := New(Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	md.reset()
	inner := `\1\g<0>\\ *`
	middle := "<code>" + hashText(inner) + "</code>"
	outer := "<div>" + hashText(middle) + "</div>"
	for _, entries := range [][]kv{
		{{inner, hashText(inner)}, {middle, hashText(middle)}},
		{{middle, hashText(middle)}, {inner, hashText(inner)}},
	} {
		md.codeTable = newOrdMap()
		for _, e := range entries {
			md.codeTable.Set(e.Key, e.Value)
		}
		md.htmlBlocks = newOrdMap()
		md.htmlBlocks.Set(hashText(outer), outer)
		want := "<div><code>" + inner + "</code></div>"
		if got := md.unescapeSpecialChars(hashText(outer)); got != want {
			t.Errorf("unescapeSpecialChars = %q, want %q", got, want)
		}
	}
}

func TestUnescapeSpecialCharsInsideHTML(t *testing.T) {
	md, err := New(Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	md.reset()
	html := fmt.Sprintf("<div>%s %s</div>", md.escapeTable.GetOr("*", ""), md.escapeTable.GetOr(`\`, ""))
	token := hashText(html)
	md.htmlBlocks.Set(token, html)
	if got, want := md.unescapeSpecialChars(token), `<div>* \</div>`; got != want {
		t.Errorf("unescapeSpecialChars(%q) = %q, want %q", token, got, want)
	}
}

func TestUnescapeLeavesUnknownTokensAndPlainText(t *testing.T) {
	md, err := New(Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	md.reset()
	text := `plain \ text <div>md5-` + strings.Repeat("0", 32) + "</div>"
	if got := md.unescapeSpecialChars(text); got != text {
		t.Errorf("unescapeSpecialChars(%q) = %q, want it unchanged", text, got)
	}
}

func TestUnescapeRepeatedTokens(t *testing.T) {
	md, err := New(Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	md.reset()
	value := `\g<0> * literal`
	token := hashText(value)
	md.codeTable.Set(value, token)
	want := value + " " + value
	if got := md.unescapeSpecialChars(token + " " + token); got != want {
		t.Errorf("unescapeSpecialChars = %q, want %q", got, want)
	}
}

func TestUnescapeDuplicateTokenPriority(t *testing.T) {
	md, err := New(Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	md.reset()
	token := md.escapeTable.GetOr("*", "")
	md.codeTable.Set("code value", token)
	md.htmlBlocks.Set(token, "<div>HTML value</div>")
	if got := md.unescapeSpecialChars(token); got != "*" {
		t.Errorf("unescapeSpecialChars(%q) = %q, want %q", token, got, "*")
	}
}

func TestSlowHR(t *testing.T) {
	text := "* * *\n\nThis on *almost* looks like an hr, except for the trailing '+'. In older\n" +
		"versions of markdown2.py this was pathologically slow:\n\n" +
		"- - - - - - - - - - - - - - - - - - - - - - - - - +\n"
	want := "<hr />\n\n<p>This on <em>almost</em> looks like an hr, except for the trailing '+'. In older\n" +
		"versions of markdown2.py this was pathologically slow:</p>\n\n" +
		"<p>- - - - - - - - - - - - - - - - - - - - - - - - - +</p>\n"
	start := time.Now()
	assertMarkdown(t, text, want, Options{})
	if delta := time.Since(start); delta > time.Second {
		t.Errorf("conversion took %v, want less than 1s", delta)
	}
}

func TestCodeInStrong(t *testing.T) {
	assertMarkdown(t, "**look at `this code` call**",
		"<p><strong>look at <code>this code</code> call</strong></p>\n", Options{})
}

func TestStarterPre(t *testing.T) {
	assertMarkdown(t, "    #!/usr/bin/python\n    print \"hi\"",
		"<pre><code>#!/usr/bin/python\nprint \"hi\"\n</code></pre>\n", Options{})
}

func TestPre(t *testing.T) {
	assertMarkdown(t, "some starter text\n\n    #!/usr/bin/python\n    print \"hi\"",
		"<p>some starter text</p>\n\n<pre><code>#!/usr/bin/python\nprint \"hi\"\n</code></pre>\n", Options{})
}

func TestRussian(t *testing.T) {
	ko := "\u043b\u0449" // 'ko' on a russian keyboard
	assertMarkdown(t, "## "+ko, "<h2>"+ko+"</h2>\n", Options{})
}

func TestHeadAndStyleBlockTags(t *testing.T) {
	assertMarkdown(t, "<style>body { margin-left: 1.25cm; }</style>",
		"<style>body { margin-left: 1.25cm; }</style>\n", Options{})
	assertMarkdown(t, `<head><meta charset="UTF-8"></head>`,
		"<head><meta charset=\"UTF-8\"></head>\n", Options{})
}

func TestBreaksAndBreakOnNewlineTogether(t *testing.T) {
	want := "<p>a<br />\nb</p>\n"
	assertMarkdown(t, "a\nb", want, Options{Extras: map[string]any{"breaks": nil, "break-on-newline": nil}})
	assertMarkdown(t, "a\nb", want, Options{Extras: map[string]any{"break-on-newline": nil, "breaks": nil}})
	assertMarkdown(t, "a\nb", want, Options{Extras: map[string]any{"break-on-newline": nil}})
	assertMarkdown(t, "a\nb", "<p>a\nb</p>\n", Options{Extras: map[string]any{"breaks": nil}})
	// A breaks dict with other options is preserved, not overwritten.
	assertMarkdown(t, "a\\\nb", want, Options{Extras: map[string]any{
		"breaks":           map[string]any{"on_backslash": true},
		"break-on-newline": nil,
	}})
}

func TestMetadataNoBlankLine(t *testing.T) {
	res := markdownOrFatal(t, "\tsome indented code", Options{Extras: map[string]any{"metadata": nil}})
	if want := "<pre><code>some indented code\n</code></pre>\n"; res.HTML != want {
		t.Errorf("HTML = %q, want %q", res.HTML, want)
	}
	if len(res.Metadata) != 0 {
		t.Errorf("metadata = %v, want empty", res.Metadata)
	}
}

func TestMetadataLeadingHRNoClosingFence(t *testing.T) {
	res := markdownOrFatal(t, "---\n# My Document\n", Options{Extras: map[string]any{"metadata": nil}})
	if want := "<hr />\n\n<h1>My Document</h1>\n"; res.HTML != want {
		t.Errorf("HTML = %q, want %q", res.HTML, want)
	}
	if len(res.Metadata) != 0 {
		t.Errorf("metadata = %v, want empty", res.Metadata)
	}
}

func TestMetadataFencedFrontMatterStillParsed(t *testing.T) {
	res := markdownOrFatal(t, "---\ntitle: Hi\n---\n# Body\n", Options{Extras: map[string]any{"metadata": nil}})
	if want := (map[string]any{"title": "Hi"}); !reflect.DeepEqual(res.Metadata, want) {
		t.Errorf("metadata = %v, want %v", res.Metadata, want)
	}
	if want := "<h1>Body</h1>\n"; res.HTML != want {
		t.Errorf("HTML = %q, want %q", res.HTML, want)
	}
}

func TestMetadataStillParsedWithoutFence(t *testing.T) {
	res := markdownOrFatal(t, "title: Hello\nauthor: Me\n\n# Body\n", Options{Extras: map[string]any{"metadata": nil}})
	want := map[string]any{"title": "Hello", "author": "Me"}
	if !reflect.DeepEqual(res.Metadata, want) {
		t.Errorf("metadata = %v, want %v", res.Metadata, want)
	}
	if want := "<h1>Body</h1>\n"; res.HTML != want {
		t.Errorf("HTML = %q, want %q", res.HTML, want)
	}
}

// TestRepeatedConversionsAreStable checks that a reused converter resets the
// state that must not leak between documents.
func TestRepeatedConversionsAreStable(t *testing.T) {
	md, err := New(Options{Extras: map[string]any{
		"footnotes": nil, "header-ids": nil, "toc": nil, "tables": nil,
		"fenced-code-blocks": nil, "metadata": nil,
	}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	source := `---
title: Doc
---

# Heading

Text with a [link][ref], an ![image](img.png "t") and a note[^1].

| a | b |
| - | - |
| 1 | 2 |

` + "```python\ncode = 1\n```" + `

[ref]: http://example.com/ "Title"
[^1]: The note.
`
	first := convert(t, md, source)
	second := convert(t, md, source)
	if first.HTML != second.HTML {
		t.Errorf("second conversion differs:\n first: %q\nsecond: %q", first.HTML, second.HTML)
	}
	if first.TOCHTML == nil || second.TOCHTML == nil || *first.TOCHTML != *second.TOCHTML {
		t.Errorf("second toc_html differs: %v vs %v", first.TOCHTML, second.TOCHTML)
	}
	if !reflect.DeepEqual(first.Metadata, second.Metadata) {
		t.Errorf("second metadata differs: %v vs %v", first.Metadata, second.Metadata)
	}
	if fresh := markdownOrFatal(t, source, Options{Extras: map[string]any{
		"footnotes": nil, "header-ids": nil, "toc": nil, "tables": nil,
		"fenced-code-blocks": nil, "metadata": nil,
	}}); fresh.HTML != first.HTML {
		t.Errorf("a fresh converter differs:\n fresh: %q\n reused: %q", fresh.HTML, first.HTML)
	}
}

// TestTOCWithPersistentObject checks that the toc is the same every time it
// is generated, even if the converter is reused.
func TestTOCWithPersistentObject(t *testing.T) {
	md, err := New(Options{Extras: map[string]any{"toc": nil}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	html := `
# Header 1
## Header 1.1
## Header 1.2
### Header 1.3
# Header 2
## Header 2.1
        `
	expected := `<ul>
  <li><a href="#header-1">Header 1</a>
  <ul>
    <li><a href="#header-11">Header 1.1</a></li>
    <li><a href="#header-12">Header 1.2</a>
    <ul>
      <li><a href="#header-13">Header 1.3</a></li>
    </ul></li>
  </ul></li>
  <li><a href="#header-2">Header 2</a>
  <ul>
    <li><a href="#header-21">Header 2.1</a></li>
  </ul></li>
</ul>
`
	for i := 0; i < 2; i++ {
		res := convert(t, md, html)
		if res.TOCHTML == nil || *res.TOCHTML != expected {
			t.Errorf("conversion %d: toc_html = %v, want %q", i+1, res.TOCHTML, expected)
		}
	}

	html = "\n# I'm new html\n## I don't have to be long, just different\n"
	expected = `<ul>
  <li><a href="#im-new-html">I'm new html</a>
  <ul>
    <li><a href="#i-dont-have-to-be-long-just-different">I don't have to be long, just different</a></li>
  </ul></li>
</ul>
`
	res := convert(t, md, html)
	if res.TOCHTML == nil || *res.TOCHTML != expected {
		t.Errorf("new html: toc_html = %v, want %q", res.TOCHTML, expected)
	}
}
