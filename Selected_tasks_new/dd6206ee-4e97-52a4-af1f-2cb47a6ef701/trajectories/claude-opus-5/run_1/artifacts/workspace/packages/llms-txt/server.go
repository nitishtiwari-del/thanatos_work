package llmstxt

import (
	"fmt"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "llms-txt"
	ServerVersion = "0.1.0"
)

const maxText = 2 * 1024 * 1024

var localRead = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}

func readBounded(path string) (string, error) {
	abs := nodefs.Resolve(path)
	info, err := nodefs.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("cannot read %s: %s", abs, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a file", abs)
	}
	if info.Size() > maxText {
		return "", fmt.Errorf("%s is %d bytes; the limit is %d", abs, info.Size(), maxText)
	}
	data, err := nodefs.ReadFile(abs)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// NewServer builds the llms-txt MCP server.
func NewServer() *mcp.Server {
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Builds and checks llms.txt files (https://llmstxt.org): an H1 title, a blockquote summary, optional paragraphs, then H2 sections of '- [name](url): notes' links, " +
			"with an Optional section for secondary material. generate_llms_txt scans a local directory of Markdown; generate_from_sitemap reads a local sitemap.xml; " +
			"check_llms_txt validates an existing file. Tools return the text; they never write files or fetch URLs.",
		Tools: []*mcp.Tool{
			{
				Name:  "generate_llms_txt",
				Title: "Generate llms.txt from Markdown",
				Description: "Scan a local directory (recursively, skipping node_modules, .git, build output and hidden directories, up to max_files files) for .md, .mdx and .markdown files and return an llms.txt. " +
					"Each file's title comes from frontmatter, its first H1 or the file name; its notes from frontmatter description or the first paragraph (trimmed to 200 characters). " +
					"Files are grouped into sections by top-level folder (root files under Docs). URLs are base_url plus the relative path, with .md stripped and README/index mapped to the folder " +
					"unless url_style is keep-extension. Sections named in optional_sections are moved under Optional. Returns the text, the entries, and anything skipped.",
				Params: []*mcp.Param{
					mcp.Str("directory").Len(1, 4096),
					mcp.Str("title").Len(1, 200).Desc("H1 title, usually the project name."),
					mcp.Str("description").MaxLen(500).Optional().Desc("One-sentence summary for the blockquote."),
					mcp.Str("details").MaxLen(4000).Optional().Desc("Optional paragraph(s) placed after the summary."),
					mcp.Str("base_url").MaxLen(500).Optional().Desc("Prefix for links, for example https://docs.example.com. Default: root-relative paths."),
					mcp.Enum("url_style", "strip-extension", "keep-extension").Optional(),
					mcp.Int("max_files").Range(1, MaxFiles).Optional().Desc(fmt.Sprintf("Default %d.", MaxFiles)),
					mcp.Array("include_dirs", mcp.Str("").Len(1, 200)).MaxItems(50).Optional().Desc("Only scan these top-level directories (use \".\" to keep root files)."),
					mcp.Array("optional_sections", mcp.Str("").Len(1, 200)).MaxItems(50).Optional(),
				},
				Annotations: localRead,
				Handler:     generateTool,
			},
			{
				Name:  "generate_from_sitemap",
				Title: "Generate llms.txt from a local sitemap.xml",
				Description: "Read a sitemap.xml from a local path (download it first; this tool does not fetch URLs) and return an llms.txt with one link per <url>, grouped into sections by the first path segment. " +
					"Titles are derived from the last path segment because page content is not fetched, so notes are empty; edit them afterwards. include_prefix and exclude_prefix filter by URL path. " +
					"Child sitemaps in a sitemap index are listed but not read.",
				Params: []*mcp.Param{
					mcp.Str("path").Len(1, 4096).Desc("Local path to sitemap.xml."),
					mcp.Str("title").Len(1, 200),
					mcp.Str("description").MaxLen(500).Optional(),
					mcp.Str("details").MaxLen(4000).Optional(),
					mcp.Array("include_prefix", mcp.Str("").Len(1, 500)).MaxItems(50).Optional(),
					mcp.Array("exclude_prefix", mcp.Str("").Len(1, 500)).MaxItems(50).Optional(),
					mcp.Array("optional_sections", mcp.Str("").Len(1, 200)).MaxItems(50).Optional(),
					mcp.Int("max_urls").Range(1, 5000).Optional().Desc("Default 1000."),
				},
				Annotations: localRead,
				Handler:     sitemapTool,
			},
			{
				Name:  "check_llms_txt",
				Title: "Check an llms.txt file",
				Description: "Validate llms.txt text (from a local path or inline content) against the convention: exactly one H1 first, an optional blockquote summary, H2 sections containing only " +
					"'- [name](url): notes' items, no deeper headings, no duplicate URLs or sections, a modest size. Returns errors (convention violations), warnings, info (such as links without notes " +
					"or relative URLs) with line numbers, and statistics.",
				Params: []*mcp.Param{
					mcp.Str("path").Len(1, 4096).Optional(),
					mcp.Str("content").Len(1, maxText).Optional(),
				},
				Annotations: localRead,
				Handler:     checkTool,
			},
		},
	}
}

func entryValue(e Entry) jsval.Value {
	return jsval.O(
		jsval.P("file", jsval.S(e.File)),
		jsval.P("url", jsval.S(e.URL)),
		jsval.P("title", jsval.S(e.Title)),
		jsval.P("description", jsval.S(e.Description)),
		jsval.P("section", jsval.S(e.Section)),
	)
}

func skippedValue(list []Skipped) jsval.Value {
	items := make([]jsval.Value, 0, len(list))
	for _, s := range list {
		items = append(items, jsval.O(
			jsval.P("file", jsval.S(s.File)),
			jsval.P("reason", jsval.S(s.Reason)),
		))
	}
	return jsval.A(items...)
}

func renderOptions(args mcp.Args) RenderOptions {
	return RenderOptions{
		Title:            args.Str("title"),
		Description:      args.Str("description"),
		Details:          args.Str("details"),
		OptionalSections: args.StrList("optional_sections"),
	}
}

func generateTool(args mcp.Args) mcp.Result {
	options := CollectOptions{
		MaxFiles:    args.Int("max_files", 0),
		BaseURL:     args.Str("base_url"),
		HasBaseURL:  args.Has("base_url"),
		URLStyle:    args.Str("url_style"),
		IncludeDirs: args.StrList("include_dirs"),
	}
	entries, skipped, scanned, err := CollectMarkdown(args.Str("directory"), options)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	if len(entries) == 0 {
		return mcp.Failf("No Markdown files found under %s.", nodefs.Resolve(args.Str("directory")))
	}
	content := Render(entries, renderOptions(args))
	details := make([]jsval.Value, 0, len(entries))
	for _, e := range entries {
		details = append(details, entryValue(e))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("files_scanned", jsval.I(scanned)),
		jsval.P("entries", jsval.I(len(entries))),
		jsval.P("skipped", skippedValue(skipped)),
		jsval.P("content", jsval.S(content)),
		jsval.P("entries_detail", jsval.A(details...)),
	))
}

func sitemapTool(args mcp.Args) mcp.Result {
	xml, err := readBounded(args.Str("path"))
	if err != nil {
		return mcp.Fail(err.Error())
	}
	urls, children := ParseSitemap(xml)
	if len(urls) == 0 && len(children) == 0 {
		return mcp.Fail("No <url> or <sitemap> entries found; is this a sitemap.xml?")
	}
	limit := args.Int("max_urls", 1000)
	kept := urls
	if len(kept) > limit {
		kept = kept[:limit]
	}
	entries := EntriesFromSitemap(kept, args.StrList("include_prefix"), args.StrList("exclude_prefix"))
	if len(entries) == 0 {
		suffix := ""
		if len(children) > 0 {
			suffix = fmt.Sprintf("; %d child sitemap(s) were not read", len(children))
		}
		return mcp.Failf("The sitemap lists %d URL(s) but none passed the filters%s.", len(urls), suffix)
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("urls_in_sitemap", jsval.I(len(urls))),
		jsval.P("truncated", jsval.B(len(urls) > limit)),
		jsval.P("entries", jsval.I(len(entries))),
		jsval.P("child_sitemaps", jsval.Strings(children)),
		jsval.P("content", jsval.S(Render(entries, renderOptions(args)))),
	))
}

func notesValue(notes []Note) jsval.Value {
	items := make([]jsval.Value, 0, len(notes))
	for _, n := range notes {
		items = append(items, jsval.O(
			jsval.P("line", jsval.I(n.Line)),
			jsval.P("message", jsval.S(n.Message)),
		))
	}
	return jsval.A(items...)
}

func checkTool(args mcp.Args) mcp.Result {
	hasPath := args.Str("path") != ""
	hasContent := args.Str("content") != ""
	if (hasPath && hasContent) || (!hasPath && !hasContent) {
		return mcp.Fail("Supply exactly one of path or content.")
	}
	text := args.Str("content")
	if !hasContent {
		read, err := readBounded(args.Str("path"))
		if err != nil {
			return mcp.Fail(err.Error())
		}
		text = read
	}
	result := Check(text)
	title := jsval.NullValue()
	if result.HasTitle {
		title = jsval.S(result.Title)
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("valid", jsval.B(result.Valid)),
		jsval.P("errors", notesValue(result.Errors)),
		jsval.P("warnings", notesValue(result.Warnings)),
		jsval.P("info", notesValue(result.Info)),
		jsval.P("stats", jsval.O(
			jsval.P("title", title),
			jsval.P("has_summary", jsval.B(result.HasSummary)),
			jsval.P("sections", jsval.Strings(result.Sections)),
			jsval.P("links", jsval.I(result.Links)),
			jsval.P("bytes", jsval.I(result.Bytes)),
		)),
	))
}
