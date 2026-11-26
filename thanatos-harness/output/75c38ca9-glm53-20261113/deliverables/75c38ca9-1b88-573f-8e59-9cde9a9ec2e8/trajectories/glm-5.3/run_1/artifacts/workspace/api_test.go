package markdown2

import (
	"strings"
	"testing"
	"time"
)

// assertMarkdown converts text and compares the result with the expected
// HTML, using the same normalisation as the corpus tests.
func assertMarkdown(t *testing.T, name, text, want string) {
	t.Helper()
	got, err := Markdown(text, Options{})
	if err != nil {
		t.Fatalf("%s: Markdown(%q) error: %v", name, text, err)
	}
	if normHTMLFromHTML(got.HTML) != normHTMLFromHTML(want) {
		t.Errorf("%s: Markdown(%q)\n--- got ---\n%s\n--- want ---\n%s",
			name, text, displayString(got.HTML), displayString(want))
	}
}

// TestAPIVersion mirrors the api.doctests checks on the module attributes.
func TestAPIVersion(t *testing.T) {
	if Version == "" {
		t.Error("Version is empty; want a semantic version like the original's __version__")
	}
	if len(VersionInfo) == 0 {
		t.Error("VersionInfo is empty; want the version triple like the original's __version_info__")
	}
}

// TestAPIMarkdownAndConverter mirrors the api.doctests calls.
func TestAPIMarkdownAndConverter(t *testing.T) {
	got, err := Markdown("*boo*", Options{})
	if err != nil {
		t.Fatalf("Markdown(\"*boo*\"): %v", err)
	}
	if got.HTML != "<p><em>boo</em></p>\n" {
		t.Errorf("Markdown(\"*boo*\") = %q, want %q", got.HTML, "<p><em>boo</em></p>\n")
	}
	m, err := New(Options{})
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	r, err := m.Convert("*boo*")
	if err != nil {
		t.Fatalf("Convert(\"*boo*\"): %v", err)
	}
	if r.HTML != "<p><em>boo</em></p>\n" {
		t.Errorf("Convert(\"*boo*\") = %q, want %q", r.HTML, "<p><em>boo</em></p>\n")
	}
}

// TestMarkdownWithExtras mirrors MarkdownWithExtras: footnotes and
// fenced-code-blocks on by default.
func TestMarkdownWithExtras(t *testing.T) {
	m, err := New(Options{Extras: map[string]any{"footnotes": nil, "fenced-code-blocks": nil}})
	if err != nil {
		t.Fatalf("New(extras): %v", err)
	}
	r, err := m.Convert("*boo*")
	if err != nil {
		t.Fatalf("Convert(\"*boo*\"): %v", err)
	}
	if r.HTML != "<p><em>boo</em></p>\n" {
		t.Errorf("Convert(\"*boo*\") = %q, want %q", r.HTML, "<p><em>boo</em></p>\n")
	}
}

// TestHeaderIDsFromFileVars mirrors test_header_ids_from_file_vars.
func TestHeaderIDsFromFileVars(t *testing.T) {
	m, err := New(Options{UseFileVars: true})
	if err != nil {
		t.Fatalf("New(use_file_vars): %v", err)
	}
	for _, c := range []struct{ option, wantID string }{
		{"", "heading"},
		{"=chapter", "chapter-heading"},
	} {
		modeline := "<!-- -*- markdown-extras: header-ids" + c.option + " -*- -->\n"
		html, err := m.Convert(modeline + "# Heading\n")
		if err != nil {
			t.Fatalf("Convert(modeline %q): %v", c.option, err)
		}
		want := `<h1 id="` + c.wantID + `">Heading</h1>`
		if !strings.Contains(html.HTML, want) {
			t.Errorf("header id from file vars %q: got %q, want it to contain %q",
				c.option, html.HTML, want)
		}
		plain, err := m.Convert("# Heading\n")
		if err != nil {
			t.Fatalf("Convert(\"# Heading\"): %v", err)
		}
		if plain.HTML != "<h1>Heading</h1>\n" {
			t.Errorf("plain conversion after file vars: got %q, want %q",
				plain.HTML, "<h1>Heading</h1>\n")
		}
	}
}

// TestTOCFromFileVars mirrors test_toc_from_file_vars.
func TestTOCFromFileVars(t *testing.T) {
	for _, option := range []string{"toc", "header-ids, toc"} {
		m, err := New(Options{UseFileVars: true})
		if err != nil {
			t.Fatalf("New(use_file_vars): %v", err)
		}
		modeline := "<!-- -*- markdown-extras: " + option + " -*- -->\n"
		html, err := m.Convert(modeline + "# Heading\n")
		if err != nil {
			t.Fatalf("Convert(modeline %q): %v", option, err)
		}
		if !strings.Contains(html.HTML, `<h1 id="heading">Heading</h1>`) {
			t.Errorf("toc from file vars %q: got %q, want a header id", option, html.HTML)
		}
		if html.TOCHTML == nil || !strings.Contains(*html.TOCHTML, `<a href="#heading">Heading</a>`) {
			t.Errorf("toc from file vars %q: toc_html = %v, want a link to #heading",
				option, html.TOCHTML)
		}
		plain, err := m.Convert("# Heading\n")
		if err != nil {
			t.Fatalf("Convert(\"# Heading\"): %v", err)
		}
		if plain.HTML != "<h1>Heading</h1>\n" {
			t.Errorf("plain conversion after toc file vars: got %q, want %q",
				plain.HTML, "<h1>Heading</h1>\n")
		}
	}
}

// TestFootnoteNumbersResetBetweenConversions mirrors the same-named test.
func TestFootnoteNumbersResetBetweenConversions(t *testing.T) {
	m, err := New(Options{Extras: map[string]any{"footnotes": nil}})
	if err != nil {
		t.Fatalf("New(footnotes): %v", err)
	}
	_, err = m.Convert("First[^first], second[^second].\n\n[^first]: First note.\n[^second]: Second note.")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	html, err := m.Convert("Second[^second].\n\n[^second]: Second note.")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if !strings.Contains(html.HTML, `<a href="#fn-second">1</a>`) {
		t.Errorf("footnote number after reset: got %q, want a footnote marker 1", html.HTML)
	}
	if !strings.Contains(html.HTML, `<li id="fn-second">`) {
		t.Errorf("footnote list after reset: got %q, want a fn-second item", html.HTML)
	}
}

// TestManyDistinctCodeSpans mirrors test_many_distinct_code_spans.
func TestManyDistinctCodeSpans(t *testing.T) {
	var in strings.Builder
	var want strings.Builder
	for i := 0; i < 1000; i++ {
		if i > 0 {
			in.WriteString("\n\n")
			want.WriteString("\n\n")
		}
		in.WriteString("`value_" + itoa(i) + "`")
		want.WriteString("<p><code>value_" + itoa(i) + "</code></p>")
	}
	want.WriteString("\n")
	got, err := Markdown(in.String(), Options{})
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if got.HTML != want.String() {
		t.Errorf("many distinct code spans: got %d bytes, want %d bytes (first difference at %d)",
			len(got.HTML), want.Len(), firstDiff(got.HTML, want.String()))
	}
}

// TestUnescapeNestedTokens mirrors test_unescape_nested_tokens.
func TestUnescapeNestedTokens(t *testing.T) {
	m, err := New(Options{})
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	if err := m.reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	inner := `\1\g<0>\\ *`
	middle := "<code>" + hashText(inner) + "</code>"
	outer := "<div>" + hashText(middle) + "</div>"
	for _, entries := range [][2][2]string{
		{{inner, hashText(inner)}, {middle, hashText(middle)}},
		{{middle, hashText(middle)}, {inner, hashText(inner)}},
	} {
		m.codeTable = newOrderedMap()
		for _, e := range entries {
			m.codeTable.Set(e[0], e[1])
		}
		m.htmlBlocks = newOrderedMap()
		m.htmlBlocks.Set(hashText(outer), outer)
		if got := m.unescapeSpecialChars(hashText(outer)); got != "<div><code>"+inner+"</code></div>" {
			t.Errorf("unescape nested tokens: got %q, want %q", got, "<div><code>"+inner+"</code></div>")
		}
	}
}

// TestUnescapeSpecialCharsInsideHTML mirrors the same-named test.
func TestUnescapeSpecialCharsInsideHTML(t *testing.T) {
	m, err := New(Options{})
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	if err := m.reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	html := "<div>" + m.escapeTable.GetOr("*", "") + " " + m.escapeTable.GetOr(`\`, "") + "</div>"
	token := hashText(html)
	m.htmlBlocks.Set(token, html)
	if got := m.unescapeSpecialChars(token); got != "<div>* \\</div>" {
		t.Errorf("unescape special chars inside html: got %q, want %q", got, "<div>* \\</div>")
	}
}

// TestUnescapeLeavesUnknownTokensAndPlainText mirrors the same-named test.
func TestUnescapeLeavesUnknownTokensAndPlainText(t *testing.T) {
	m, err := New(Options{})
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	if err := m.reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	text := "plain \\ text <div>md5-" + strings.Repeat("0", 32) + "</div>"
	if got := m.unescapeSpecialChars(text); got != text {
		t.Errorf("unescape of unknown tokens: got %q, want %q", got, text)
	}
}

// TestUnescapeRepeatedTokens mirrors test_unescape_repeated_tokens.
func TestUnescapeRepeatedTokens(t *testing.T) {
	m, err := New(Options{})
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	if err := m.reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	value := `\\g<0> * literal`
	token := hashText(value)
	m.codeTable.Set(value, token)
	if got := m.unescapeSpecialChars(token + " " + token); got != value+" "+value {
		t.Errorf("unescape repeated tokens: got %q, want %q", got, value+" "+value)
	}
}

// TestUnescapeDuplicateTokenPriority mirrors test_unescape_duplicate_token_priority.
func TestUnescapeDuplicateTokenPriority(t *testing.T) {
	m, err := New(Options{})
	if err != nil {
		t.Fatalf("New(): %v", err)
	}
	if err := m.reset(); err != nil {
		t.Fatalf("reset: %v", err)
	}
	token := m.escapeTable.GetOr("*", "")
	m.codeTable.Set("code value", token)
	m.htmlBlocks.Set(token, "<div>HTML value</div>")
	if got := m.unescapeSpecialChars(token); got != "*" {
		t.Errorf("unescape duplicate token priority: got %q, want %q", got, "*")
	}
}

// TestSlowHR mirrors test_slow_hr: this input used to be pathologically slow.
func TestSlowHR(t *testing.T) {
	text := "* * *\n\nThis on *almost* looks like an hr, except for the trailing '+'. In older\nversions of markdown2.py this was pathologically slow:\n\n- - - - - - - - - - - - - - - - - - - - - - - - - +\n"
	want := "<hr />\n\n<p>This on <em>almost</em> looks like an hr, except for the trailing '+'. In older\nversions of markdown2.py this was pathologically slow:</p>\n\n<p>- - - - - - - - - - - - - - - - - - - - - - - - - +</p>\n"
	start := time.Now()
	assertMarkdown(t, "slow_hr", text, want)
	if d := time.Since(start); d > time.Second {
		t.Errorf("slow_hr took %v; too slow", d)
	}
}

// TestCodeInStrong mirrors test_code_in_strong.
func TestCodeInStrong(t *testing.T) {
	assertMarkdown(t, "code_in_strong", "**look at `this code` call**",
		"<p><strong>look at <code>this code</code> call</strong></p>\n")
}

// TestStarterPre mirrors test_starter_pre.
func TestStarterPre(t *testing.T) {
	assertMarkdown(t, "starter_pre", "    #!/usr/bin/python\n    print \"hi\"",
		"<pre><code>#!/usr/bin/python\nprint \"hi\"\n</code></pre>\n")
}

// TestPre mirrors test_pre.
func TestPre(t *testing.T) {
	assertMarkdown(t, "pre", "some starter text\n\n    #!/usr/bin/python\n    print \"hi\"",
		"<p>some starter text</p>\n\n<pre><code>#!/usr/bin/python\nprint \"hi\"\n</code></pre>\n")
}

// TestRussian mirrors test_russian.
func TestRussian(t *testing.T) {
	assertMarkdown(t, "russian", "## \u043b\u0449", "<h2>\u043b\u0449</h2>\n")
}

// TestHeadAndStyleBlockTags mirrors test_head_and_style_block_tags.
func TestHeadAndStyleBlockTags(t *testing.T) {
	assertMarkdown(t, "style_block", "<style>body { margin-left: 1.25cm; }</style>",
		"<style>body { margin-left: 1.25cm; }</style>\n")
	assertMarkdown(t, "head_block", "<head><meta charset=\"UTF-8\"></head>",
		"<head><meta charset=\"UTF-8\"></head>\n")
}

// TestBreaksAndBreakOnNewlineTogether mirrors the same-named test.
func TestBreaksAndBreakOnNewlineTogether(t *testing.T) {
	expected := "<p>a<br />\nb</p>\n"
	cases := []struct {
		name   string
		extras map[string]any
		want   string
	}{
		{"both, breaks first", map[string]any{"breaks": nil, "break-on-newline": nil}, expected},
		{"both, break-on-newline first", map[string]any{"break-on-newline": nil, "breaks": nil}, expected},
		{"break-on-newline alone", map[string]any{"break-on-newline": nil}, expected},
		{"breaks alone", map[string]any{"breaks": nil}, "<p>a\nb</p>\n"},
		{"breaks dict preserved", map[string]any{
			"breaks":           map[string]any{"on_backslash": true},
			"break-on-newline": nil,
		}, "<p>a<br />\nb</p>\n"},
	}
	for _, c := range cases {
		got, err := Markdown("a\nb", Options{Extras: c.extras})
		if err != nil {
			t.Fatalf("%s: Markdown: %v", c.name, err)
		}
		if got.HTML != c.want {
			t.Errorf("%s: Markdown(\"a\\nb\", %v)\n--- got ---\n%s\n--- want ---\n%s",
				c.name, c.extras, displayString(got.HTML), displayString(c.want))
		}
	}
}

// TestMetadataNoBlankLine mirrors test_metadata_no_blank_line.
func TestMetadataNoBlankLine(t *testing.T) {
	got, err := Markdown("\tsome indented code", Options{Extras: map[string]any{"metadata": nil}})
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if got.HTML != "<pre><code>some indented code\n</code></pre>\n" {
		t.Errorf("metadata with no blank line: got %q, want %q",
			got.HTML, "<pre><code>some indented code\n</code></pre>\n")
	}
	if len(got.Metadata) != 0 {
		t.Errorf("metadata with no blank line: got metadata %v, want none", got.Metadata)
	}
}

// TestMetadataLeadingHRNoClosingFence mirrors the same-named test.
func TestMetadataLeadingHRNoClosingFence(t *testing.T) {
	got, err := Markdown("---\n# My Document\n", Options{Extras: map[string]any{"metadata": nil}})
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if got.HTML != "<hr />\n\n<h1>My Document</h1>\n" {
		t.Errorf("leading hr without closing fence: got %q, want %q",
			got.HTML, "<hr />\\n\\n<h1>My Document</h1>\\n")
	}
	if len(got.Metadata) != 0 {
		t.Errorf("leading hr without closing fence: got metadata %v, want none", got.Metadata)
	}
}

// TestMetadataFencedFrontMatterStillParsed mirrors the same-named test.
func TestMetadataFencedFrontMatterStillParsed(t *testing.T) {
	got, err := Markdown("---\ntitle: Hi\n---\n# Body\n", Options{Extras: map[string]any{"metadata": nil}})
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if got.Metadata["title"] != "Hi" {
		t.Errorf("fenced front matter: got metadata %v, want title Hi", got.Metadata)
	}
	if got.HTML != "<h1>Body</h1>\n" {
		t.Errorf("fenced front matter: got %q, want %q", got.HTML, "<h1>Body</h1>\\n")
	}
}

// TestMetadataStillParsedWithoutFence mirrors the same-named test.
func TestMetadataStillParsedWithoutFence(t *testing.T) {
	got, err := Markdown("title: Hello\nauthor: Me\n\n# Body\n", Options{Extras: map[string]any{"metadata": nil}})
	if err != nil {
		t.Fatalf("Markdown: %v", err)
	}
	if got.Metadata["title"] != "Hello" || got.Metadata["author"] != "Me" {
		t.Errorf("leading metadata: got metadata %v, want title Hello and author Me", got.Metadata)
	}
	if got.HTML != "<h1>Body</h1>\n" {
		t.Errorf("leading metadata: got %q, want %q", got.HTML, "<h1>Body</h1>\\n")
	}
}

// TestTOCWithPersistentObject mirrors test_toc_with_persistent_object.
func TestTOCWithPersistentObject(t *testing.T) {
	m, err := New(Options{Extras: map[string]any{"toc": nil}})
	if err != nil {
		t.Fatalf("New(toc): %v", err)
	}
	text := "\n# Header 1\n## Header 1.1\n## Header 1.2\n### Header 1.3\n# Header 2\n## Header 2.1\n"
	expectedTOC := `<ul>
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
	r, err := m.Convert(text)
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if r.TOCHTML == nil || *r.TOCHTML != expectedTOC {
		t.Errorf("toc with persistent object: got %v, want %s", r.TOCHTML, expectedTOC)
	}
	r, err = m.Convert(text)
	if err != nil {
		t.Fatalf("Convert again: %v", err)
	}
	if r.TOCHTML == nil || *r.TOCHTML != expectedTOC {
		t.Errorf("toc with persistent object, second run: got %v, want %s", r.TOCHTML, expectedTOC)
	}
	text2 := "\n# I'm new html\n## I don't have to be long, just different\n"
	expectedTOC2 := `<ul>
  <li><a href="#im-new-html">I'm new html</a>
  <ul>
    <li><a href="#i-dont-have-to-be-long-just-different">I don't have to be long, just different</a></li>
  </ul></li>
</ul>
`
	r, err = m.Convert(text2)
	if err != nil {
		t.Fatalf("Convert different: %v", err)
	}
	if r.TOCHTML == nil || *r.TOCHTML != expectedTOC2 {
		t.Errorf("toc replaced after different conversion: got %v, want %s", r.TOCHTML, expectedTOC2)
	}
}

// TestMarkdownErrorLinkPatterns mirrors the MarkdownError raised when the
// link-patterns extra has no patterns.
func TestMarkdownErrorLinkPatterns(t *testing.T) {
	_, err := New(Options{Extras: map[string]any{"link-patterns": nil}})
	if err == nil {
		t.Fatal("New(link-patterns without patterns) = nil error, want a MarkdownError")
	}
	want := "If the 'link-patterns' extra is used, an argument for 'link_patterns' is required"
	if _, ok := err.(*MarkdownError); !ok {
		t.Errorf("New(link-patterns) error type = %T, want *MarkdownError", err)
	}
	if err.Error() != want {
		t.Errorf("New(link-patterns) error = %q, want %q", err.Error(), want)
	}
}

// TestMarkdownErrorSafeMode mirrors the MarkdownError raised for an unknown
// safe mode, which the original raises from _sanitize_html.
func TestMarkdownErrorSafeMode(t *testing.T) {
	got, err := Markdown("<b>x</b>", Options{SafeMode: "bogus"})
	if err == nil {
		t.Fatal("Markdown(safe_mode=\"bogus\") = nil error, want a MarkdownError")
	}
	want := "invalid value for 'safe_mode': 'bogus' (must be 'escape' or 'replace')"
	if _, ok := err.(*MarkdownError); !ok {
		t.Errorf("safe mode error type = %T, want *MarkdownError", err)
	}
	if err.Error() != want {
		t.Errorf("safe mode error = %q, want %q", err.Error(), want)
	}
	_ = got
}

// itoa is a small helper to avoid importing strconv just for this.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// firstDiff returns the index of the first differing byte, or the length of
// the shorter string.
func firstDiff(a, b string) int {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	return i
}
