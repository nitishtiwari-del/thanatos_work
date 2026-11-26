package markdown2

import (
	"strings"
	"testing"
	"time"
)

// Ports of DirectTestCase from test/test_markdown2.py: specific conversions
// found broken in the original Markdown, plus state carried between
// conversions on one Markdown instance.

func TestHeaderIDsFromFileVars(t *testing.T) {
	md, err := New(Options{UseFileVars: true})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		option    string
		headingID string
	}{
		{"", "heading"},
		{"=chapter", "chapter-heading"},
	}
	for _, c := range cases {
		modeline := "<!-- -*- markdown-extras: header-ids" + c.option + " -*- -->\n"
		res, err := md.Convert(modeline + "# Heading\n")
		if err != nil {
			t.Fatalf("option %q: %v", c.option, err)
		}
		want := "<h1 id=\"" + c.headingID + "\">Heading</h1>"
		if !strings.Contains(res.HTML, want) {
			t.Errorf("modeline %q:\n got %q\nwant to contain %q", modeline, res.HTML, want)
		}
		res, err = md.Convert("# Heading\n")
		if err != nil {
			t.Fatalf("option %q: %v", c.option, err)
		}
		if res.HTML != "<h1>Heading</h1>\n" {
			t.Errorf("after modeline %q: got %q, want %q", modeline, res.HTML, "<h1>Heading</h1>\n")
		}
	}
}

func TestTOCFromFileVars(t *testing.T) {
	md, err := New(Options{UseFileVars: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, option := range []string{"toc", "header-ids, toc"} {
		modeline := "<!-- -*- markdown-extras: " + option + " -*- -->\n"
		res, err := md.Convert(modeline + "# Heading\n")
		if err != nil {
			t.Fatalf("option %q: %v", option, err)
		}
		if want := `<h1 id="heading">Heading</h1>`; !strings.Contains(res.HTML, want) {
			t.Errorf("option %q: got %q, want to contain %q", option, res.HTML, want)
		}
		if res.TOCHTML == nil || !strings.Contains(*res.TOCHTML, `<a href="#heading">Heading</a>`) {
			t.Errorf("option %q: toc_html is %v, want to contain the heading anchor", option, res.TOCHTML)
		}
		res, err = md.Convert("# Heading\n")
		if err != nil {
			t.Fatalf("option %q: %v", option, err)
		}
		if res.HTML != "<h1>Heading</h1>\n" {
			t.Errorf("after option %q: got %q, want %q", option, res.HTML, "<h1>Heading</h1>\n")
		}
	}
}

func TestFootnoteNumbersResetBetweenConversions(t *testing.T) {
	md, err := MarkdownWithExtras("footnotes")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := md.Convert("First[^first], second[^second].\n\n[^first]: First note.\n[^second]: Second note."); err != nil {
		t.Fatal(err)
	}
	res, err := md.Convert("Second[^second].\n\n[^second]: Second note.")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.HTML, `<a href="#fn-second">1</a>`) {
		t.Errorf("got %q, want footnote numbered 1", res.HTML)
	}
	if !strings.Contains(res.HTML, `<li id="fn-second">`) {
		t.Errorf("got %q, want a footnote list item", res.HTML)
	}
}

func TestManyDistinctCodeSpans(t *testing.T) {
	var srcParts, wantParts []string
	for i := 0; i < 1000; i++ {
		srcParts = append(srcParts, "`value_"+itoa(i)+"`")
		wantParts = append(wantParts, "<p><code>value_"+itoa(i)+"</code></p>")
	}
	res, err := Markdown(strings.Join(srcParts, "\n\n"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join(wantParts, "\n\n") + "\n"
	if res.HTML != want {
		t.Errorf("1000 code spans: got %d bytes, want %d bytes", len(res.HTML), len(want))
	}
}

func TestUnescapeNestedTokens(t *testing.T) {
	md, _ := New(Options{})
	m := md.c
	inner := `\1\g<0>\\ *`
	middle := "<code>" + hashText(inner) + "</code>"
	outer := "<div>" + hashText(middle) + "</div>"
	entrySets := [][]struct{ key, val string }{
		{{inner, hashText(inner)}, {middle, hashText(middle)}},
		{{middle, hashText(middle)}, {inner, hashText(inner)}},
	}
	for _, entries := range entrySets {
		m.codeTable = newOrderedStrMap()
		for _, e := range entries {
			m.codeTable.set(e.key, e.val)
		}
		m.htmlBlocks = newOrderedStrMap()
		m.htmlBlocks.set(hashText(outer), outer)
		want := "<div><code>" + inner + "</code></div>"
		if got := m.unescapeSpecialChars(hashText(outer)); got != want {
			t.Errorf("entries %v: got %q, want %q", entries, got, want)
		}
	}
}

func TestUnescapeSpecialCharsInsideHTML(t *testing.T) {
	md, _ := New(Options{})
	m := md.c
	star, _ := m.escapeTable.get("*")
	backslash, _ := m.escapeTable.get(`\`)
	html := "<div>" + star + " " + backslash + "</div>"
	token := hashText(html)
	m.htmlBlocks = newOrderedStrMap()
	m.htmlBlocks.set(token, html)
	want := `<div>* \</div>`
	if got := m.unescapeSpecialChars(token); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnescapeLeavesUnknownTokensAndPlainText(t *testing.T) {
	md, _ := New(Options{})
	text := "plain \\ text <div>md5-" + strings.Repeat("0", 32) + "</div>"
	if got := md.c.unescapeSpecialChars(text); got != text {
		t.Errorf("got %q, want %q", got, text)
	}
}

func TestUnescapeRepeatedTokens(t *testing.T) {
	md, _ := New(Options{})
	m := md.c
	value := `\g<0> * literal`
	token := hashText(value)
	m.codeTable.set(value, token)
	want := value + " " + value
	if got := m.unescapeSpecialChars(token + " " + token); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnescapeDuplicateTokenPriority(t *testing.T) {
	md, _ := New(Options{})
	m := md.c
	token, _ := m.escapeTable.get("*")
	m.codeTable.set("code value", token)
	m.htmlBlocks.set(token, "<div>HTML value</div>")
	if got := m.unescapeSpecialChars(token); got != "*" {
		t.Errorf("got %q, want the escape table value %q", got, "*")
	}
}

func TestSlowHR(t *testing.T) {
	text := "* * *\n\nThis on *almost* looks like an hr, except for the trailing '+'. In older\nversions of markdown2.py this was pathologically slow:\n\n- - - - - - - - - - - - - - - - - - - - - - - - - +\n"
	want := "<hr />\n\n<p>This on <em>almost</em> looks like an hr, except for the trailing '+'. In older\nversions of markdown2.py this was pathologically slow:</p>\n\n<p>- - - - - - - - - - - - - - - - - - - - - - - - - +</p>\n"
	start := time.Now()
	res, err := Markdown(text, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.HTML != want {
		t.Errorf("got %q, want %q", res.HTML, want)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("slow-hr took %.2fs: too slow", d.Seconds())
	}
}

func TestCodeInStrong(t *testing.T) {
	checkMarkdown(t, "**look at `this code` call**", "<p><strong>look at <code>this code</code> call</strong></p>\n")
}

func TestStarterPre(t *testing.T) {
	// The Python test indents each line by 4 spaces (testlib._indent).
	checkMarkdown(t, "    #!/usr/bin/python\n    print \"hi\"\n", "<pre><code>#!/usr/bin/python\nprint \"hi\"\n</code></pre>\n")
}

func TestPre(t *testing.T) {
	checkMarkdown(t, "some starter text\n\n    #!/usr/bin/python\n    print \"hi\"\n",
		"<p>some starter text</p>\n\n<pre><code>#!/usr/bin/python\nprint \"hi\"\n</code></pre>\n")
}

func TestRussian(t *testing.T) {
	ko := "\u043b\u0449"
	checkMarkdown(t, "## "+ko, "<h2>"+ko+"</h2>\n")
}

func TestHeadAndStyleBlockTags(t *testing.T) {
	checkMarkdown(t, "<style>body { margin-left: 1.25cm; }</style>", "<style>body { margin-left: 1.25cm; }</style>\n")
	checkMarkdown(t, "<head><meta charset=\"UTF-8\"></head>", "<head><meta charset=\"UTF-8\"></head>\n")
}

func TestBreaksAndBreakOnNewlineTogether(t *testing.T) {
	expected := "<p>a<br />\nb</p>\n"
	breaks := map[string]any{"breaks": nil, "break-on-newline": nil}
	res, err := Markdown("a\nb", Options{Extras: breaks})
	if err != nil {
		t.Fatal(err)
	}
	if res.HTML != expected {
		t.Errorf("breaks + break-on-newline: got %q, want %q", res.HTML, expected)
	}
	reversed := map[string]any{"break-on-newline": nil, "breaks": nil}
	res, err = Markdown("a\nb", Options{Extras: reversed})
	if err != nil {
		t.Fatal(err)
	}
	if res.HTML != expected {
		t.Errorf("break-on-newline + breaks: got %q, want %q", res.HTML, expected)
	}
	onlyAlias, err := Markdown("a\nb", Options{Extras: map[string]any{"break-on-newline": nil}})
	if err != nil {
		t.Fatal(err)
	}
	if onlyAlias.HTML != expected {
		t.Errorf("break-on-newline alone: got %q, want %q", onlyAlias.HTML, expected)
	}
	onlyBreaks, err := Markdown("a\nb", Options{Extras: map[string]any{"breaks": nil}})
	if err != nil {
		t.Fatal(err)
	}
	if onlyBreaks.HTML != "<p>a\nb</p>\n" {
		t.Errorf("breaks alone: got %q, want %q", onlyBreaks.HTML, "<p>a\nb</p>\n")
	}
	dict, err := Markdown("a\\\nb", Options{Extras: map[string]any{
		"breaks":           map[string]any{"on_backslash": true},
		"break-on-newline": nil,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if dict.HTML != expected {
		t.Errorf("breaks dict + alias: got %q, want %q", dict.HTML, expected)
	}
}

func TestMetadataNoBlankLine(t *testing.T) {
	res, err := Markdown("\tsome indented code", Options{Extras: map[string]any{"metadata": nil}})
	if err != nil {
		t.Fatal(err)
	}
	if res.HTML != "<pre><code>some indented code\n</code></pre>\n" {
		t.Errorf("got %q", res.HTML)
	}
	if len(res.Metadata) != 0 {
		t.Errorf("metadata is %v, want none", res.Metadata)
	}
}

func TestMetadataLeadingHRNoClosingFence(t *testing.T) {
	res, err := Markdown("---\n# My Document\n", Options{Extras: map[string]any{"metadata": nil}})
	if err != nil {
		t.Fatal(err)
	}
	if res.HTML != "<hr />\n\n<h1>My Document</h1>\n" {
		t.Errorf("got %q", res.HTML)
	}
	if len(res.Metadata) != 0 {
		t.Errorf("metadata is %v, want none", res.Metadata)
	}
}

func TestMetadataFencedFrontMatterStillParsed(t *testing.T) {
	res, err := Markdown("---\ntitle: Hi\n---\n# Body\n", Options{Extras: map[string]any{"metadata": nil}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Metadata["title"] != "Hi" {
		t.Errorf("metadata is %v, want title Hi", res.Metadata)
	}
	if res.HTML != "<h1>Body</h1>\n" {
		t.Errorf("got %q", res.HTML)
	}
}

func TestMetadataStillParsedWithoutFence(t *testing.T) {
	res, err := Markdown("title: Hello\nauthor: Me\n\n# Body\n", Options{Extras: map[string]any{"metadata": nil}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Metadata["title"] != "Hello" || res.Metadata["author"] != "Me" {
		t.Errorf("metadata is %v, want title Hello and author Me", res.Metadata)
	}
	if res.HTML != "<h1>Body</h1>\n" {
		t.Errorf("got %q", res.HTML)
	}
}

func TestTOCWithPersistentObject(t *testing.T) {
	md, err := MarkdownWithExtras("toc")
	if err != nil {
		t.Fatal(err)
	}
	html := "\n# Header 1\n## Header 1.1\n## Header 1.2\n### Header 1.3\n# Header 2\n## Header 2.1\n"
	expectedTOCHTML := `<ul>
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
	res, err := md.Convert(html)
	if err != nil {
		t.Fatal(err)
	}
	if res.TOCHTML == nil || *res.TOCHTML != expectedTOCHTML {
		t.Errorf("first toc_html:\n got %q\nwant %q", strPtrOrEmpty(res.TOCHTML), expectedTOCHTML)
	}
	// Run again to check the toc_html is replaced, not appended.
	res, err = md.Convert(html)
	if err != nil {
		t.Fatal(err)
	}
	if res.TOCHTML == nil || *res.TOCHTML != expectedTOCHTML {
		t.Errorf("second toc_html:\n got %q\nwant %q", strPtrOrEmpty(res.TOCHTML), expectedTOCHTML)
	}
	// Different html: the toc_html is replaced.
	html = "\n# I'm new html\n## I don't have to be long, just different\n"
	expectedTOCHTML = `<ul>
  <li><a href="#im-new-html">I'm new html</a>
  <ul>
    <li><a href="#i-dont-have-to-be-long-just-different">I don't have to be long, just different</a></li>
  </ul></li>
</ul>
`
	res, err = md.Convert(html)
	if err != nil {
		t.Fatal(err)
	}
	if res.TOCHTML == nil || *res.TOCHTML != expectedTOCHTML {
		t.Errorf("third toc_html:\n got %q\nwant %q", strPtrOrEmpty(res.TOCHTML), expectedTOCHTML)
	}
}

func checkMarkdown(t *testing.T, text, want string) {
	t.Helper()
	res, err := Markdown(text, Options{})
	if err != nil {
		t.Fatalf("input %q: %v", text, err)
	}
	if res.HTML != want {
		t.Errorf("input %q:\n got %q\nwant %q", text, res.HTML, want)
	}
}

func strPtrOrEmpty(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}
