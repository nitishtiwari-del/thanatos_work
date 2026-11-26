package llmstxt

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

// fixture builds the Markdown tree, sitemaps and files the ported cases read.
func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	mkdir := func(parts ...string) {
		path := filepath.Join(append([]string{dir}, parts...)...)
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("MkdirAll(%s) failed: %v", path, err)
		}
	}
	write := func(name, content string) {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(%s) failed: %v", path, err)
		}
	}
	mkdir("guide")
	mkdir("api", "v2")
	mkdir("node_modules", "pkg")
	mkdir(".hidden")
	write("README.md", "# Demo Project\n\nA **small** project to [test](x) things.\nSecond line of the paragraph.\n\n## Install\n")
	write(filepath.Join("guide", "01-getting-started.md"), "---\ntitle: \"Getting started\"\ndescription: 'Install and run in two minutes.'\n---\n\n# Ignored heading\n\nBody.\n")
	write(filepath.Join("guide", "faq.mdx"), "import X from 'y'\n\n```js\nconst a = 1\n```\n\nQuestions people ask.\n")
	write(filepath.Join("api", "v2", "index.md"), "# API v2\n")
	write(filepath.Join("node_modules", "pkg", "README.md"), "# Not included\n")
	write(filepath.Join(".hidden", "secret.md"), "# Not included\n")
	write("notes.txt", "not markdown")
	write("sitemap.xml", `<?xml version="1.0"?><urlset><url><loc>https://ex.com/</loc><lastmod>2026-01-01</lastmod></url><url><loc>https://ex.com/docs/getting-started</loc></url><url><loc>https://ex.com/docs/api/auth.html</loc></url><url><loc>https://ex.com/blog/hello-world</loc></url><url><loc>https://ex.com/legal/terms&amp;conditions</loc></url></urlset>`)
	write("index.xml", "<sitemapindex><sitemap><loc>https://ex.com/sitemap-1.xml</loc></sitemap></sitemapindex>")
	return dir
}

func TestListsTheThreeTools(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	names := c.ToolNames()
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	mcptest.EqualSlice(t, "tools/list names sorted", sorted, []string{"check_llms_txt", "generate_from_sitemap", "generate_llms_txt"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestGenerateLlmsTxtScansMarkdownExtractsTitlesAndNotesGroupsAndLinks(t *testing.T) {
	dir := fixture(t)
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("generate_llms_txt", args(
		jsval.P("directory", jsval.S(dir)),
		jsval.P("title", jsval.S("Demo")),
		jsval.P("description", jsval.S("Docs for Demo.")),
		jsval.P("base_url", jsval.S("https://docs.example.com/")),
		jsval.P("optional_sections", jsval.Strings([]string{"Api"})),
	))
	mcptest.Equal(t, "generate_llms_txt entries", int(r.Get("entries").Num()), 4)
	mcptest.Equal(t, "generate_llms_txt skipped", len(r.Get("skipped").Items()), 0)
	content := r.Get("content").Str()
	mcptest.True(t, "generate_llms_txt content starts with the title and summary",
		strings.HasPrefix(content, "# Demo\n\n> Docs for Demo.\n\n## Docs\n"))
	mcptest.Match(t, "generate_llms_txt content README entry", content,
		`- \[Demo Project\]\(https://docs\.example\.com/\): A small project to test things\. Second line of the paragraph\.`)
	mcptest.Match(t, "generate_llms_txt content Guide section", content,
		`## Guide\n\n- \[Getting started\]\(https://docs\.example\.com/guide/01-getting-started/\): Install and run in two minutes\.\n- \[Faq\]\(https://docs\.example\.com/guide/faq/\): Questions people ask\.`)
	mcptest.Match(t, "generate_llms_txt content Optional section", content,
		`## Optional\n\n- \[API v2\]\(https://docs\.example\.com/api/v2/\)\n$`)
	mcptest.False(t, "generate_llms_txt content mentions skipped trees", strings.Contains(content, "Not included"))
	mcptest.True(t, "Check(generated content).Valid", Check(content).Valid)

	kept := c.CallJSON("generate_llms_txt", args(
		jsval.P("directory", jsval.S(dir)),
		jsval.P("title", jsval.S("Demo")),
		jsval.P("url_style", jsval.S("keep-extension")),
		jsval.P("include_dirs", jsval.Strings([]string{"guide"})),
	))
	mcptest.Equal(t, "generate_llms_txt entries with include_dirs", int(kept.Get("entries").Num()), 2)
	mcptest.Match(t, "generate_llms_txt keep-extension URL", kept.Get("content").Str(), `\(/guide/faq\.mdx\)`)

	if err := os.MkdirAll(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatalf("MkdirAll(empty) failed: %v", err)
	}
	empty := c.Call("generate_llms_txt", args(
		jsval.P("directory", jsval.S(filepath.Join(dir, "empty"))),
		jsval.P("title", jsval.S("x")),
	))
	mcptest.True(t, "generate_llms_txt on an empty directory isError", empty.IsError)
	missing := c.Call("generate_llms_txt", args(
		jsval.P("directory", jsval.S(filepath.Join(dir, "nope"))),
		jsval.P("title", jsval.S("x")),
	))
	mcptest.True(t, "generate_llms_txt on a missing directory isError", missing.IsError)
}

func TestGenerateFromSitemapGroupsURLsAndHonoursFiltersAndSitemapIndexes(t *testing.T) {
	dir := fixture(t)
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("generate_from_sitemap", args(
		jsval.P("path", jsval.S(filepath.Join(dir, "sitemap.xml"))),
		jsval.P("title", jsval.S("Ex")),
		jsval.P("description", jsval.S("Site.")),
		jsval.P("exclude_prefix", jsval.Strings([]string{"/legal"})),
	))
	mcptest.Equal(t, "generate_from_sitemap urls_in_sitemap", int(r.Get("urls_in_sitemap").Num()), 5)
	mcptest.Equal(t, "generate_from_sitemap entries", int(r.Get("entries").Num()), 4)
	content := r.Get("content").Str()
	mcptest.Match(t, "generate_from_sitemap Blog section", content, `## Blog\n\n- \[Hello World\]\(https://ex\.com/blog/hello-world\)`)
	mcptest.Match(t, "generate_from_sitemap Docs section", content,
		`## Docs\n\n- \[Getting Started\]\(https://ex\.com/docs/getting-started\)\n- \[Auth\]\(https://ex\.com/docs/api/auth\.html\)`)
	mcptest.Match(t, "generate_from_sitemap Pages section", content, `## Pages\n\n- \[Home\]\(https://ex\.com/\)`)

	only := c.CallJSON("generate_from_sitemap", args(
		jsval.P("path", jsval.S(filepath.Join(dir, "sitemap.xml"))),
		jsval.P("title", jsval.S("Ex")),
		jsval.P("include_prefix", jsval.Strings([]string{"/docs/"})),
	))
	mcptest.Equal(t, "generate_from_sitemap entries with include_prefix", int(only.Get("entries").Num()), 2)

	idx := c.Call("generate_from_sitemap", args(
		jsval.P("path", jsval.S(filepath.Join(dir, "index.xml"))),
		jsval.P("title", jsval.S("Ex")),
	))
	mcptest.True(t, "generate_from_sitemap on a sitemap index isError", idx.IsError)
	mcptest.Match(t, "generate_from_sitemap sitemap index message", idx.Text, "1 child sitemap")

	notXML := c.Call("generate_from_sitemap", args(
		jsval.P("path", jsval.S(filepath.Join(dir, "notes.txt"))),
		jsval.P("title", jsval.S("Ex")),
	))
	mcptest.True(t, "generate_from_sitemap on a text file isError", notXML.IsError)

	urls, _ := ParseSitemap("<urlset><url><loc> https://a/&amp;b </loc></url></urlset>")
	mcptest.Equal(t, "ParseSitemap url count", len(urls), 1)
	mcptest.Equal(t, "ParseSitemap urls[0].URL", urls[0].URL, "https://a/&b")
	mcptest.Equal(t, "ParseSitemap urls[0].Lastmod", urls[0].Lastmod, "")
}

func TestCheckLlmsTxtReportsConventionViolations(t *testing.T) {
	dir := fixture(t)
	c := mcptest.Connect(t, NewServer())
	good := c.CallJSON("check_llms_txt", args(jsval.P("content",
		jsval.S("# Title\n\n> Summary.\n\nSome details.\n\n## Docs\n\n- [A](https://x/a): notes\n- [B](https://x/b)\n\n## Optional\n\n- [C](/c): more\n"))))
	mcptest.Equal(t, "check_llms_txt valid", good.Get("valid").Bool(), true)
	mcptest.Equal(t, "check_llms_txt errors", len(good.Get("errors").Items()), 0)
	mcptest.Equal(t, "check_llms_txt warnings", len(good.Get("warnings").Items()), 0)
	mcptest.Equal(t, "check_llms_txt stats.links", int(good.Get("stats").Get("links").Num()), 3)
	mcptest.EqualSlice(t, "check_llms_txt stats.sections", mcptest.StringsOf(good.Get("stats").Get("sections")), []string{"Docs", "Optional"})
	mcptest.AnyMatch(t, "check_llms_txt info messages", mcptest.FieldOf(good.Get("info"), "message"), "no notes")

	bad := c.CallJSON("check_llms_txt", args(jsval.P("content",
		jsval.S("Intro text\n# One\n# Two\n## Empty\n## Docs\n### Deep\n- plain bullet\n- [A](https://x/a): n\n- [A again](https://x/a)\nStray paragraph\n> late quote\n"))))
	mcptest.Equal(t, "check_llms_txt valid for a broken file", bad.Get("valid").Bool(), false)
	messages := strings.Join(append(mcptest.FieldOf(bad.Get("errors"), "message"), mcptest.FieldOf(bad.Get("warnings"), "message")...), "\n")
	for _, pattern := range []string{"first line must be an H1", "only one H1", `"Empty" has no link items`, "H3 and deeper",
		"must be markdown links", "duplicate URL", "paragraph text inside a section", "blockquotes belong", "no blockquote summary"} {
		mcptest.Contains(t, "check_llms_txt messages", messages, pattern)
	}

	file := filepath.Join(dir, "llms.txt")
	if err := os.WriteFile(file, []byte("# F\n\n> s\n\n## S\n\n- [x](https://x): y\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) failed: %v", file, err)
	}
	fromFile := c.CallJSON("check_llms_txt", args(jsval.P("path", jsval.S(file))))
	mcptest.Equal(t, "check_llms_txt valid from a path", fromFile.Get("valid").Bool(), true)

	neither := c.Call("check_llms_txt", args())
	mcptest.True(t, "check_llms_txt without path or content isError", neither.IsError)
	mcptest.False(t, `Check("").Valid`, Check("").Valid)
}

func TestMetaExtractionAndURLMapping(t *testing.T) {
	title, description := ExtractMeta("---\ntitle: T\n---\n# H\n\nPara\n", "f.md")
	mcptest.Equal(t, "ExtractMeta frontmatter title", title, "T")
	mcptest.Equal(t, "ExtractMeta frontmatter description", description, "Para")
	title, description = ExtractMeta("# H #\n\n- list\n\nPara one.\n", "f.md")
	mcptest.Equal(t, "ExtractMeta closed-ATX title", title, "H")
	mcptest.Equal(t, "ExtractMeta paragraph after a list", description, "Para one.")
	title, _ = ExtractMeta("no heading\n", "my-page.md")
	mcptest.Equal(t, "ExtractMeta fallback title", title, "My Page")
	_, long := ExtractMeta("# T\n\n"+strings.Repeat("word ", 100), "f.md")
	mcptest.True(t, "ExtractMeta truncates long notes", len([]rune(long)) <= 200)
	mcptest.Equal(t, `ToURL("README.md", "https://d.ex", strip-extension)`, ToURL("README.md", "https://d.ex", true, "strip-extension"), "https://d.ex/")
	mcptest.Equal(t, `ToURL("a/index.md", undefined, strip-extension)`, ToURL("a/index.md", "", false, "strip-extension"), "/a/")
	mcptest.Equal(t, `ToURL("a/b.md", "https://d.ex/base/", keep-extension)`, ToURL("a/b.md", "https://d.ex/base/", true, "keep-extension"), "https://d.ex/base/a/b.md")
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-llms-txt"))
	if err != nil {
		t.Fatalf("resolving the server binary path failed: %v", err)
	}
	link := filepath.Join(t.TempDir(), "server-bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatalf("symlinking %s to %s failed: %v", bin, link, err)
	}
	c := mcptest.ConnectVia(t, link)
	mcptest.Equal(t, "initialize serverInfo.name through a symlink", c.ServerName(), ServerName)
	mcptest.True(t, "tools/list through a symlink returns tools", len(c.ListTools()) > 0)
}
