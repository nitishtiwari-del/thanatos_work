// Package llmstxt tests: ports of the upstream node:test cases, driven
// in-process or through MCP_SERVER_BIN.
package llmstxt_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
	"github.com/basitalisandhu/dev-mcp-servers/packages/llms-txt"
)

type session struct {
	conn *mcptest.Conn
	info map[string]any
}

// fixture builds the tree the upstream test's before() hook builds.
func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	w := func(rel, text string) {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	w("README.md", "# Demo Project\n\nA **small** project to [test](x) things.\nSecond line of the paragraph.\n\n## Install\n")
	w("guide/01-getting-started.md", "---\ntitle: \"Getting started\"\ndescription: 'Install and run in two minutes.'\n---\n\n# Ignored heading\n\nBody.\n")
	w("guide/faq.mdx", "import X from 'y'\n\n```js\nconst a = 1\n```\n\nQuestions people ask.\n")
	w("api/v2/index.md", "# API v2\n")
	w("node_modules/pkg/README.md", "# Not included\n")
	w(".hidden/secret.md", "# Not included\n")
	w("notes.txt", "not markdown")
	w("sitemap.xml", "<?xml version=\"1.0\"?><urlset><url><loc>https://ex.com/</loc><lastmod>2026-01-01</lastmod></url><url><loc>https://ex.com/docs/getting-started</loc></url><url><loc>https://ex.com/docs/api/auth.html</loc></url><url><loc>https://ex.com/blog/hello-world</loc></url><url><loc>https://ex.com/legal/terms&amp;conditions</loc></url></urlset>")
	w("index.xml", "<sitemapindex><sitemap><loc>https://ex.com/sitemap-1.xml</loc></sitemap></sitemapindex>")
	return dir
}

func connected(t *testing.T) (*session, func()) {
	t.Helper()
	c := mcptest.New(t, llmstxt.NewServer())
	info := c.Initialize()
	return &session{conn: c, info: info}, func() { c.Close() }
}

func parseResult(t *testing.T, r mcptest.CallResult) map[string]any {
	t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal([]byte(r.Text), &out); err != nil {
		t.Fatalf("parsing tool result %q: %v", r.Text, err)
	}
	return out
}

func stringAt(t *testing.T, m map[string]any, key string) string {
	t.Helper()
	v, _ := m[key].(string)
	return v
}

func arrayOf(t *testing.T, m map[string]any, key string) []any {
	t.Helper()
	raw, ok := m[key].([]any)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want array", key, m[key], m[key])
	}
	return raw
}

func objAt(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()
	raw, ok := m[key].(map[string]any)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want object", key, m[key], m[key])
	}
	return raw
}

func numberAt(t *testing.T, m map[string]any, key string) float64 {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want number", key, m[key], m[key])
	}
	return v
}

func requireMatches(t *testing.T, name, text, pattern string) {
	t.Helper()
	if !regexp.MustCompile(pattern).MatchString(text) {
		t.Fatalf("%s: result does not match %s:\n%s", name, pattern, text)
	}
}

// TestListsTheThreeTools ports "lists the three tools".
func TestListsTheThreeTools(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	tools := s.conn.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	want := []string{"check_llms_txt", "generate_from_sitemap", "generate_llms_txt"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("client.listTools: got %v, want %v", names, want)
	}
	if name := stringAt(t, s.info, "name"); name != llmstxt.ServerName {
		t.Fatalf("initialize serverInfo.name: got %q, want %q", name, llmstxt.ServerName)
	}
}

// TestGenerateLlmsTxtScansMarkdownExtractsTitlesAndNotesGroupsAndLinks ports
// "generate_llms_txt scans Markdown, extracts titles and notes, groups and links".
func TestGenerateLlmsTxtScansMarkdownExtractsTitlesAndNotesGroupsAndLinks(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	dir := fixture(t)
	r := parseResult(t, s.conn.CallTool("generate_llms_txt", map[string]any{
		"directory": dir, "title": "Demo", "description": "Docs for Demo.",
		"base_url": "https://docs.example.com/", "optional_sections": []string{"Api"},
	}))
	if got := numberAt(t, r, "entries"); got != 4 {
		t.Fatalf("generate_llms_txt entries: got %v, want 4", got)
	}
	if len(arrayOf(t, r, "skipped")) != 0 {
		t.Fatalf("generate_llms_txt skipped: got %v, want []", r["skipped"])
	}
	content := stringAt(t, r, "content")
	requireMatches(t, "generate_llms_txt", content, `^# Demo\n\n> Docs for Demo\.\n\n## Docs\n`)
	requireMatches(t, "generate_llms_txt", content,
		`- \[Demo Project\]\(https:\/\/docs\.example\.com\/\): A small project to test things\. Second line of the paragraph\.`)
	requireMatches(t, "generate_llms_txt", content,
		`## Guide\n\n- \[Getting started\]\(https:\/\/docs\.example\.com\/guide\/01-getting-started\/\): Install and run in two minutes\.\n- \[Faq\]\(https:\/\/docs\.example\.com\/guide\/faq\/\): Questions people ask\.`)
	requireMatches(t, "generate_llms_txt", content, `## Optional\n\n- \[API v2\]\(https:\/\/docs\.example\.com\/api\/v2\/\)\n$`)
	if strings.Contains(content, "Not included") {
		t.Fatalf("generate_llms_txt content mentions a skipped file:\n%s", content)
	}
	if valid, _ := parseResult(t, s.conn.CallTool("check_llms_txt", map[string]any{"content": content}))["valid"].(bool); !valid {
		t.Fatalf("generated content does not pass check_llms_txt:\n%s", content)
	}

	kept := parseResult(t, s.conn.CallTool("generate_llms_txt", map[string]any{
		"directory": dir, "title": "Demo", "url_style": "keep-extension", "include_dirs": []string{"guide"},
	}))
	if got := numberAt(t, kept, "entries"); got != 2 {
		t.Fatalf("generate_llms_txt keep-extension entries: got %v, want 2", got)
	}
	requireMatches(t, "generate_llms_txt kept", stringAt(t, kept, "content"), `\(\/guide\/faq\.mdx\)`)
	empty := t.TempDir()
	if r := s.conn.CallTool("generate_llms_txt", map[string]any{"directory": empty, "title": "x"}); !r.IsError {
		t.Fatalf("generate_llms_txt on an empty directory: got %v, want isError", r.Text)
	}
	if r := s.conn.CallTool("generate_llms_txt", map[string]any{"directory": filepath.Join(dir, "nope"), "title": "x"}); !r.IsError {
		t.Fatalf("generate_llms_txt on a missing directory: got %v, want isError", r.Text)
	}
}

// TestGenerateFromSitemapGroupsURLsAndHonoursFiltersAndSitemapIndexes ports
// "generate_from_sitemap groups URLs and honours filters and sitemap indexes".
func TestGenerateFromSitemapGroupsURLsAndHonoursFiltersAndSitemapIndexes(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	dir := fixture(t)
	r := parseResult(t, s.conn.CallTool("generate_from_sitemap", map[string]any{
		"path": filepath.Join(dir, "sitemap.xml"), "title": "Ex", "description": "Site.",
		"exclude_prefix": []string{"/legal"},
	}))
	if got := numberAt(t, r, "urls_in_sitemap"); got != 5 {
		t.Fatalf("generate_from_sitemap urls_in_sitemap: got %v, want 5", got)
	}
	if got := numberAt(t, r, "entries"); got != 4 {
		t.Fatalf("generate_from_sitemap entries: got %v, want 4", got)
	}
	requireMatches(t, "generate_from_sitemap", stringAt(t, r, "content"), `## Blog\n\n- \[Hello World\]\(https:\/\/ex\.com\/blog\/hello-world\)`)
	requireMatches(t, "generate_from_sitemap", stringAt(t, r, "content"),
		`## Docs\n\n- \[Getting Started\]\(https:\/\/ex\.com\/docs\/getting-started\)\n- \[Auth\]\(https:\/\/ex\.com\/docs\/api\/auth\.html\)`)
	requireMatches(t, "generate_from_sitemap", stringAt(t, r, "content"), `## Pages\n\n- \[Home\]\(https:\/\/ex\.com\/\)`)
	only := parseResult(t, s.conn.CallTool("generate_from_sitemap", map[string]any{
		"path": filepath.Join(dir, "sitemap.xml"), "title": "Ex", "include_prefix": []string{"/docs/"},
	}))
	if got := numberAt(t, only, "entries"); got != 2 {
		t.Fatalf("generate_from_sitemap include_prefix entries: got %v, want 2", got)
	}
	idx := s.conn.CallTool("generate_from_sitemap", map[string]any{"path": filepath.Join(dir, "index.xml"), "title": "Ex"})
	if !idx.IsError {
		t.Fatalf("generate_from_sitemap on a sitemap index: got %v, want isError", idx.Text)
	}
	if !strings.Contains(idx.Text, "1 child sitemap") {
		t.Fatalf("generate_from_sitemap sitemap index message: got %q, want it to mention 1 child sitemap", idx.Text)
	}
	notXml := s.conn.CallTool("generate_from_sitemap", map[string]any{"path": filepath.Join(dir, "notes.txt"), "title": "Ex"})
	if !notXml.IsError {
		t.Fatalf("generate_from_sitemap on a non-XML file: got %v, want isError", notXml.Text)
	}
	urls, _ := llmstxt.ParseSitemap("<urlset><url><loc> https://a/&amp;b </loc></url></urlset>")
	if len(urls) != 1 || urls[0].URL != "https://a/&b" {
		t.Fatalf("parseSitemap urls: got %+v, want [{url:https://a/&b}]", urls)
	}
}

// TestCheckLlmsTxtReportsConventionViolations ports
// "check_llms_txt reports convention violations".
func TestCheckLlmsTxtReportsConventionViolations(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	good := parseResult(t, s.conn.CallTool("check_llms_txt", map[string]any{
		"content": "# Title\n\n> Summary.\n\nSome details.\n\n## Docs\n\n- [A](https://x/a): notes\n- [B](https://x/b)\n\n## Optional\n\n- [C](/c): more\n",
	}))
	if valid := good["valid"]; valid != true {
		t.Fatalf("check_llms_txt good valid: got %v, want true", valid)
	}
	if len(arrayOf(t, good, "errors")) != 0 {
		t.Fatalf("check_llms_txt good errors: got %v, want []", good["errors"])
	}
	if len(arrayOf(t, good, "warnings")) != 0 {
		t.Fatalf("check_llms_txt good warnings: got %v, want []", good["warnings"])
	}
	stats := objAt(t, good, "stats")
	if got := numberAt(t, stats, "links"); got != 3 {
		t.Fatalf("check_llms_txt good links: got %v, want 3", got)
	}
	sections := []string{}
	for _, v := range arrayOf(t, stats, "sections") {
		sections = append(sections, v.(string))
	}
	if strings.Join(sections, ",") != "Docs,Optional" {
		t.Fatalf("check_llms_txt good sections: got %v, want [Docs Optional]", sections)
	}
	sawNoNotes := false
	for _, v := range arrayOf(t, good, "info") {
		if strings.Contains(v.(map[string]any)["message"].(string), "no notes") {
			sawNoNotes = true
		}
	}
	if !sawNoNotes {
		t.Fatalf("check_llms_txt good info: got %v, want a 'no notes' entry", good["info"])
	}

	bad := parseResult(t, s.conn.CallTool("check_llms_txt", map[string]any{
		"content": "Intro text\n# One\n# Two\n## Empty\n## Docs\n### Deep\n- plain bullet\n- [A](https://x/a): n\n- [A again](https://x/a)\nStray paragraph\n> late quote\n",
	}))
	if valid := bad["valid"]; valid != false {
		t.Fatalf("check_llms_txt bad valid: got %v, want false", valid)
	}
	var msgs []string
	for _, key := range []string{"errors", "warnings"} {
		for _, v := range arrayOf(t, bad, key) {
			msgs = append(msgs, v.(map[string]any)["message"].(string))
		}
	}
	joined := strings.Join(msgs, "\n")
	for _, want := range []string{
		"first line must be an H1", "only one H1", `"Empty" has no link items`,
		"H3 and deeper", "must be markdown links", "duplicate URL",
		"paragraph text inside a section", "blockquotes belong", "no blockquote summary",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("check_llms_txt bad messages: %q does not contain %q", joined, want)
		}
	}

	dir := fixture(t)
	path := filepath.Join(dir, "llms.txt")
	if err := os.WriteFile(path, []byte("# F\n\n> s\n\n## S\n\n- [x](https://x): y\n"), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	fromFile := parseResult(t, s.conn.CallTool("check_llms_txt", map[string]any{"path": path}))
	if valid := fromFile["valid"]; valid != true {
		t.Fatalf("check_llms_txt from file valid: got %v, want true", valid)
	}
	neither := s.conn.CallTool("check_llms_txt", map[string]any{})
	if !neither.IsError {
		t.Fatalf("check_llms_txt with no path or content: got %v, want isError", neither.Text)
	}
	if valid := llmstxt.Check("").Valid; valid {
		t.Fatalf("llmstxt.Check(\"\") valid: got %v, want false", valid)
	}
}

// TestMetaExtractionAndURLMapping ports "meta extraction and URL mapping".
func TestMetaExtractionAndURLMapping(t *testing.T) {
	title, description := llmstxt.ExtractMeta("---\ntitle: T\n---\n# H\n\nPara\n", "f.md")
	if title != "T" || description != "Para" {
		t.Fatalf("extractMeta frontmatter: got %q %q, want T Para", title, description)
	}
	title, description = llmstxt.ExtractMeta("# H #\n\n- list\n\nPara one.\n", "f.md")
	if title != "H" || description != "Para one." {
		t.Fatalf("extractMeta trailing hash: got %q %q, want H Para one.", title, description)
	}
	if title, _ := llmstxt.ExtractMeta("no heading\n", "my-page.md"); title != "My Page" {
		t.Fatalf("extractMeta humanise: got %q, want My Page", title)
	}
	if _, description := llmstxt.ExtractMeta("# T\n\n"+strings.Repeat("word ", 100), "f.md"); len([]rune(description)) > 200 {
		t.Fatalf("extractMeta long description: got %d runes, want at most 200", len([]rune(description)))
	}
	if got := llmstxt.ToUrl("README.md", "https://d.ex", "strip-extension"); got != "https://d.ex/" {
		t.Fatalf("toUrl README: got %q, want https://d.ex/", got)
	}
	if got := llmstxt.ToUrl("a/index.md", "", "strip-extension"); got != "/a/" {
		t.Fatalf("toUrl index: got %q, want /a/", got)
	}
	if got := llmstxt.ToUrl("a/b.md", "https://d.ex/base/", "keep-extension"); got != "https://d.ex/base/a/b.md" {
		t.Fatalf("toUrl keep-extension: got %q, want https://d.ex/base/a/b.md", got)
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "llms-txt")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name := info["name"].(string); name != llmstxt.ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, llmstxt.ServerName)
	}
}
