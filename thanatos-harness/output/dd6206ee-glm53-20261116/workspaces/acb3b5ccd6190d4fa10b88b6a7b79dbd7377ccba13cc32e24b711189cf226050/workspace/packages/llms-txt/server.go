// Package llmstxt serves the llms.txt tools: generation from Markdown, from a
// sitemap and the convention check.
package llmstxt

import (
	"os"
	"strconv"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "llms-txt"
	ServerVersion = "0.1.0"
)

const maxText = 2 * 1024 * 1024

func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: jsval.MustStringify(value, 1)}
}

func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

// localRead is the annotations the original marks its read-only tools with.
func localRead() *jsval.Obj {
	annotations := jsval.NewObj()
	annotations.Set("readOnlyHint", true)
	annotations.Set("destructiveHint", false)
	annotations.Set("idempotentHint", true)
	annotations.Set("openWorldHint", false)
	return annotations
}

// readBounded reads a file with the original's size limit and error wording.
func readBounded(path string) (string, error) {
	abs := nodefs.Resolve(path)
	st, err := os.Stat(abs)
	if err != nil {
		return "", &ToolError{Message: "cannot read " + abs + ": " + nodefs.StatErrorText(err, abs)}
	}
	if st.IsDir() {
		return "", &ToolError{Message: abs + " is not a file"}
	}
	if st.Size() > maxText {
		return "", &ToolError{Message: abs + " is " + strconv.FormatInt(st.Size(), 10) + " bytes; the limit is " + strconv.Itoa(maxText)}
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", &ToolError{Message: "cannot read " + abs + ": " + nodefs.ReadFileErrorText(err, abs)}
	}
	return string(data), nil
}

// ToolError carries a message the original words itself.
type ToolError struct{ Message string }

func (e *ToolError) Error() string { return e.Message }

// guarded turns a tool's failures into error results the way the original's
// catch does.
func guarded(fn func() (mcpserver.CallToolResult, error)) mcpserver.CallToolResult {
	out, err := fn()
	if err != nil {
		if te, ok := err.(*ToolError); ok {
			return failResult(te.Message)
		}
		if pe, ok := err.(*PathError); ok {
			return failResult(pe.Error())
		}
		return failResult(err.Error())
	}
	return out
}

// NewServer wires the three tools in the original's order.
func NewServer() *mcpserver.Server {
	server := mcpserver.New(ServerName, ServerVersion,
		"Builds and checks llms.txt files (https://llmstxt.org): an H1 title, a blockquote summary, optional paragraphs, then H2 sections of '- [name](url): notes' links, "+
			"with an Optional section for secondary material. generate_llms_txt scans a local directory of Markdown; generate_from_sitemap reads a local sitemap.xml; "+
			"check_llms_txt validates an existing file. Tools return the text; they never write files or fetch URLs.")

	str := func(min, max int) *mcpserver.Z { return mcpserver.String().Min(min).Max(max) }

	server.RegisterTool(&mcpserver.Tool{
		Name:  "generate_llms_txt",
		Title: "Generate llms.txt from Markdown",
		Description: "Scan a local directory (recursively, skipping node_modules, .git, build output and hidden directories, up to max_files files) for .md, .mdx and .markdown files and return an llms.txt. " +
			"Each file's title comes from frontmatter, its first H1 or the file name; its notes from frontmatter description or the first paragraph (trimmed to 200 characters). " +
			"Files are grouped into sections by top-level folder (root files under Docs). URLs are base_url plus the relative path, with .md stripped and README/index mapped to the folder " +
			"unless url_style is keep-extension. Sections named in optional_sections are moved under Optional. Returns the text, the entries, and anything skipped.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "directory", Schema: str(1, 4096)},
			mcpserver.Field{Name: "title", Schema: str(1, 200).Describe("H1 title, usually the project name.")},
			mcpserver.Field{Name: "description", Schema: str(0, 500).Optional().Describe("One-sentence summary for the blockquote.")},
			mcpserver.Field{Name: "details", Schema: str(0, 4000).Optional().Describe("Optional paragraph(s) placed after the summary.")},
			mcpserver.Field{Name: "base_url", Schema: str(0, 500).Optional().Describe("Prefix for links, for example https://docs.example.com. Default: root-relative paths.")},
			mcpserver.Field{Name: "url_style", Schema: mcpserver.Enum("strip-extension", "keep-extension").Optional()},
			mcpserver.Field{Name: "max_files", Schema: mcpserver.Number().Int().Min(1).Max(MaxFiles).Optional().Describe("Default 1000.")},
			mcpserver.Field{Name: "include_dirs", Schema: mcpserver.Array(str(1, 200)).Max(50).Optional().Describe(`Only scan these top-level directories (use "." to keep root files).`)},
			mcpserver.Field{Name: "optional_sections", Schema: mcpserver.Array(str(1, 200)).Max(50).Optional()},
		),
		Annotations: localRead(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			return guarded(func() (mcpserver.CallToolResult, error) {
				options := CollectOptions{}
				if v, ok := args.Get("base_url"); ok {
					options.BaseURL, _ = v.(string)
				}
				if v, ok := args.Get("url_style"); ok {
					options.URLStyle, _ = v.(string)
				}
				if v, ok := args.Get("max_files"); ok {
					f, _ := v.(float64)
					options.MaxFiles = int(f)
				}
				if v, ok := args.Get("include_dirs"); ok {
					if arr, isArr := v.(*jsval.Arr); isArr {
						for _, item := range arr.Items {
							if s, isStr := item.(string); isStr {
								options.IncludeDirs = append(options.IncludeDirs, s)
							}
						}
					}
				}
				directory, _ := args.GetString("directory")
				scan, err := CollectMarkdown(directory, options)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				if len(scan.Entries) == 0 {
					return failResult("No Markdown files found under " + nodefs.Resolve(directory) + "."), nil
				}
				title, _ := args.GetString("title")
				renderOptions := RenderOptions{Title: title}
				if v, ok := args.Get("description"); ok {
					renderOptions.Description, _ = v.(string)
				}
				if v, ok := args.Get("details"); ok {
					renderOptions.Details, _ = v.(string)
				}
				if v, ok := args.Get("optional_sections"); ok {
					if arr, isArr := v.(*jsval.Arr); isArr {
						for _, item := range arr.Items {
							if s, isStr := item.(string); isStr {
								renderOptions.OptionalSections = append(renderOptions.OptionalSections, s)
							}
						}
					}
				}
				out := jsval.NewObj()
				out.Set("files_scanned", float64(scan.Scanned))
				out.Set("entries", float64(len(scan.Entries)))
				out.Set("skipped", skippedJSON(scan.Skipped))
				out.Set("content", Render(scan.Entries, renderOptions))
				out.Set("entries_detail", entriesJSON(scan.Entries))
				return jsonResult(out), nil
			}), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "generate_from_sitemap",
		Title: "Generate llms.txt from a local sitemap.xml",
		Description: "Read a sitemap.xml from a local path (download it first; this tool does not fetch URLs) and return an llms.txt with one link per <url>, grouped into sections by the first path segment. " +
			"Titles are derived from the last path segment because page content is not fetched, so notes are empty; edit them afterwards. include_prefix and exclude_prefix filter by URL path. " +
			"Child sitemaps in a sitemap index are listed but not read.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "path", Schema: str(1, 4096).Describe("Local path to sitemap.xml.")},
			mcpserver.Field{Name: "title", Schema: str(1, 200)},
			mcpserver.Field{Name: "description", Schema: str(0, 500).Optional()},
			mcpserver.Field{Name: "details", Schema: str(0, 4000).Optional()},
			mcpserver.Field{Name: "include_prefix", Schema: mcpserver.Array(str(1, 500)).Max(50).Optional()},
			mcpserver.Field{Name: "exclude_prefix", Schema: mcpserver.Array(str(1, 500)).Max(50).Optional()},
			mcpserver.Field{Name: "optional_sections", Schema: mcpserver.Array(str(1, 200)).Max(50).Optional()},
			mcpserver.Field{Name: "max_urls", Schema: mcpserver.Number().Int().Min(1).Max(5000).Optional().Describe("Default 1000.")},
		),
		Annotations: localRead(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			return guarded(func() (mcpserver.CallToolResult, error) {
				path, _ := args.GetString("path")
				xml, err := readBounded(path)
				if err != nil {
					return mcpserver.CallToolResult{}, err
				}
				urls, childSitemaps := ParseSitemap(xml)
				if len(urls) == 0 && len(childSitemaps) == 0 {
					return failResult("No <url> or <sitemap> entries found; is this a sitemap.xml?"), nil
				}
				limit := 1000
				if v, ok := args.Get("max_urls"); ok {
					f, _ := v.(float64)
					limit = int(f)
				}
				if limit > len(urls) {
					limit = len(urls)
				}
				filter := PrefixFilter{}
				if v, ok := args.Get("include_prefix"); ok {
					filter.IncludePrefix = stringSlice(v)
				}
				if v, ok := args.Get("exclude_prefix"); ok {
					filter.ExcludePrefix = stringSlice(v)
				}
				entries := EntriesFromSitemap(urls[:limit], filter)
				if len(entries) == 0 {
					message := "The sitemap lists " + strconv.Itoa(len(urls)) + " URL(s) but none passed the filters"
					if len(childSitemaps) > 0 {
						message += "; " + strconv.Itoa(len(childSitemaps)) + " child sitemap(s) were not read"
					}
					return failResult(message + "."), nil
				}
				title, _ := args.GetString("title")
				renderOptions := RenderOptions{Title: title}
				if v, ok := args.Get("description"); ok {
					renderOptions.Description, _ = v.(string)
				}
				if v, ok := args.Get("details"); ok {
					renderOptions.Details, _ = v.(string)
				}
				if v, ok := args.Get("optional_sections"); ok {
					if arr, isArr := v.(*jsval.Arr); isArr {
						for _, item := range arr.Items {
							if s, isStr := item.(string); isStr {
								renderOptions.OptionalSections = append(renderOptions.OptionalSections, s)
							}
						}
					}
				}
				out := jsval.NewObj()
				out.Set("urls_in_sitemap", float64(len(urls)))
				out.Set("truncated", len(urls) > limit)
				out.Set("entries", float64(len(entries)))
				out.Set("child_sitemaps", stringsArr(childSitemaps))
				out.Set("content", Render(entries, renderOptions))
				return jsonResult(out), nil
			}), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "check_llms_txt",
		Title: "Check an llms.txt file",
		Description: "Validate llms.txt text (from a local path or inline content) against the convention: exactly one H1 first, an optional blockquote summary, H2 sections containing only " +
			"'- [name](url): notes' items, no deeper headings, no duplicate URLs or sections, a modest size. Returns errors (convention violations), warnings, info (such as links without notes " +
			"or relative URLs) with line numbers, and statistics.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "path", Schema: str(1, 4096).Optional()},
			mcpserver.Field{Name: "content", Schema: str(1, maxText).Optional()},
		),
		Annotations: localRead(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			_, hasPath := args.Get("path")
			_, hasContent := args.Get("content")
			if hasPath == hasContent {
				return mcpserver.CallToolResult{Text: "Supply exactly one of path or content.", IsError: true}, nil
			}
			return guarded(func() (mcpserver.CallToolResult, error) {
				text := ""
				if hasPath {
					path, _ := args.GetString("path")
					var err error
					text, err = readBounded(path)
					if err != nil {
						return mcpserver.CallToolResult{}, err
					}
				} else {
					text, _ = args.GetString("content")
				}
				return jsonResult(checkJSON(Check(text))), nil
			}), nil
		},
	})

	return server
}

// stringsArr builds a JSON array of strings.
func stringsArr(values []string) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, v := range values {
		arr.Append(v)
	}
	return arr
}

func stringSlice(v jsval.Value) []string {
	arr, _ := v.(*jsval.Arr)
	out := []string{}
	for _, item := range arr.Items {
		if s, isStr := item.(string); isStr {
			out = append(out, s)
		}
	}
	return out
}

func entriesJSON(entries []Entry) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, e := range entries {
		o := jsval.NewObj()
		o.Set("file", e.File)
		o.Set("url", e.URL)
		o.Set("title", e.Title)
		o.Set("description", e.Description)
		o.Set("section", e.Section)
		arr.Append(o)
	}
	return arr
}

func skippedJSON(skipped []Skipped) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, s := range skipped {
		o := jsval.NewObj()
		o.Set("file", s.File)
		o.Set("reason", s.Reason)
		arr.Append(o)
	}
	return arr
}

func checkJSON(r CheckResult) *jsval.Obj {
	o := jsval.NewObj()
	o.Set("valid", r.Valid)
	o.Set("errors", messagesJSON(r.Errors))
	o.Set("warnings", messagesJSON(r.Warnings))
	o.Set("info", messagesJSON(r.Info))
	stats := jsval.NewObj()
	if r.Stats.Title != nil {
		stats.Set("title", *r.Stats.Title)
	} else {
		stats.Set("title", nil)
	}
	stats.Set("has_summary", r.Stats.HasSummary)
	stats.Set("sections", stringsArr(r.Stats.Sections))
	stats.Set("links", float64(r.Stats.Links))
	stats.Set("bytes", float64(r.Stats.Bytes))
	o.Set("stats", stats)
	return o
}

func messagesJSON(messages []Message) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, m := range messages {
		o := jsval.NewObj()
		o.Set("line", float64(m.Line))
		o.Set("message", m.Message)
		arr.Append(o)
	}
	return arr
}
