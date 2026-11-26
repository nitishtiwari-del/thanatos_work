// Package llmstxt generates and checks llms.txt files: Markdown collection,
// sitemap parsing and the convention check, a port of the original llms.ts.
package llmstxt

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jscollate"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsregex"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsstr"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsurl"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

const (
	MaxFiles     = 1000
	MaxFileBytes = 1024 * 1024
	MaxDepth     = 12
)

var skipDirs = map[string]bool{
	"node_modules": true, ".git": true, "dist": true, "build": true, ".next": true,
	".nuxt": true, "vendor": true, "coverage": true, "target": true, "out": true,
	".cache": true, "__pycache__": true,
}

// Entry is one page in the index.
type Entry struct {
	File        string
	URL         string
	Title       string
	Description string
	Section     string
}

// CollectOptions configures CollectMarkdown.
type CollectOptions struct {
	MaxFiles    int
	BaseURL     string
	URLStyle    string // "strip-extension" or "keep-extension"
	IncludeDirs []string
}

// mustCompile compiles one of the package's literal patterns.
func mustCompile(pattern string, flags jsregex.Flags) *jsregex.Regexp {
	re, err := jsregex.Compile(pattern, flags)
	if err != nil {
		panic("llmstxt: " + err.Error())
	}
	return re
}

var (
	reExtension    = mustCompile(`\.(md|mdx|markdown)$`, jsregex.Flags{IgnoreCase: true})
	reLeadingIndex = mustCompile(`^\d+[-_.]\s*`, jsregex.Flags{})
	reDashes       = mustCompile(`[-_]+`, jsregex.Flags{Global: true})
	reWordStart    = mustCompile(`\b\w`, jsregex.Flags{})
	reImage        = mustCompile(`!\[[^\]]*\]\([^)]*\)`, jsregex.Flags{Global: true})
	reLink         = mustCompile(`\[([^\]]+)\]\([^)]*\)`, jsregex.Flags{Global: true})
	reEmphasis     = mustCompile(`[*_`+"`"+`~]+`, jsregex.Flags{Global: true})
	reTag          = mustCompile(`<[^>]+>`, jsregex.Flags{Global: true})
	reWhitespace   = mustCompile(`\s+`, jsregex.Flags{Global: true})
)

// humanise turns a file name into a title.
func humanise(name string) string {
	s := reExtension.Replace(name, "")
	s = reLeadingIndex.Replace(s, "")
	s = reDashes.ReplaceAll(s, " ")
	s = capitaliseWords(reWordStart, s)
	return strings.TrimSpace(s)
}

// capitaliseWords uppercases every match, the replace callback the original uses.
func capitaliseWords(re *jsregex.Regexp, s string) string {
	var out strings.Builder
	pos := 0
	for {
		m := re.Exec(s, pos)
		if m == nil {
			out.WriteString(s[pos:])
			break
		}
		out.WriteString(s[pos:m.Start])
		out.WriteString(strings.ToUpper(s[m.Start:m.End]))
		pos = m.End
	}
	return out.String()
}

// stripMarkdown removes the markup the original strips from titles and notes.
func stripMarkdown(s string) string {
	s = reImage.ReplaceAll(s, "")
	s = reLink.ReplaceAllString(s, "$1")
	s = reEmphasis.ReplaceAll(s, "")
	s = reTag.ReplaceAll(s, "")
	s = reWhitespace.ReplaceAll(s, " ")
	return strings.TrimSpace(s)
}

var (
	reFrontmatter = mustCompile(`^---\r?\n([\s\S]*?)\r?\n---\r?\n?`, jsregex.Flags{})
	reMetaLine    = mustCompile(`^(title|description)\s*:\s*(.+)$`, jsregex.Flags{IgnoreCase: true})
	reTailWord    = mustCompile(`\s+\S*$`, jsregex.Flags{})
	reCodeFence   = mustCompile("^(```|~~~)", jsregex.Flags{})
	reH1          = mustCompile(`^#\s+(.+?)\s*#*\s*$`, jsregex.Flags{})
)

// ExtractMeta reads a page's title and description the way the original's
// extractMeta does: frontmatter first, then the first H1, then the first
// paragraph.
func ExtractMeta(text, fallbackTitle string) (title, description string) {
	body := text
	fmTitle, fmDescription := "", ""
	if m := reFrontmatter.Exec(text, 0); m != nil {
		body = text[m.End:]
		for _, line := range strings.Split(m.Groups[0], "\n") {
			line = strings.TrimSuffix(line, "\r")
			lm := reMetaLine.Exec(line, 0)
			if lm == nil {
				continue
			}
			value := trimQuoted(jsstr.Trim(lm.Groups[1]))
			if strings.EqualFold(lm.Groups[0], "title") {
				fmTitle = value
			} else {
				fmDescription = value
			}
		}
	}
	// The original keeps the frontmatter values in plain variables, so an
	// empty one stays falsy and the body is still searched.
	title, description = fmTitle, fmDescription
	hasTitle, hasDescription := fmTitle != "", fmDescription != ""
	lines := jsstr.SplitLines(body)
	inCode := false
	paragraph := []string{}
	for _, raw := range lines {
		line := jsstr.TrimEnd(raw)
		if reCodeFence.Test(jsstr.Trim(line)) {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if !hasTitle {
			if m := reH1.Exec(line, 0); m != nil {
				title = stripMarkdown(m.Groups[0])
				hasTitle = true
				continue
			}
		}
		if hasDescription {
			break
		}
		if isStructural(line) {
			if len(paragraph) > 0 {
				break
			}
			continue
		}
		paragraph = append(paragraph, jsstr.Trim(line))
		if jsstr.Len(strings.Join(paragraph, " ")) > 400 {
			break
		}
	}
	if !hasDescription && len(paragraph) > 0 {
		description = stripMarkdown(strings.Join(paragraph, " "))
		hasDescription = true
	}
	if hasDescription && jsstr.Len(description) > 200 {
		description = reTailWord.Replace(jsstr.Slice(description, 0, 197), "") + "..."
	}
	if !hasTitle {
		title = humanise(fallbackTitle)
	}
	if !hasDescription {
		description = ""
	}
	return title, description
}

// trimQuoted removes matching quotes around a frontmatter value.
func trimQuoted(v string) string {
	if len(v) >= 2 && (v[0] == '\'' || v[0] == '"') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}

var reStructural = mustCompile(`^(#{1,6}\s|[-*+]\s|\d+\.\s|>|\||<|\s*$|---|===|import |export )`, jsregex.Flags{})

func isStructural(line string) bool {
	return reStructural.Test(line)
}

// shorten cuts s to at most n bytes, dropping the last partial word the way
// the original's replace does.
func shorten(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := s[:n]
	if i := strings.LastIndexAny(cut, " \t\n"); i >= 0 {
		cut = cut[:i]
	}
	return cut
}

// ToUrl maps a relative path to its link target.
func ToUrl(relPath, baseURL, style string) string {
	p := strings.ReplaceAll(relPath, string(filepath.Separator), "/")
	if style == "strip-extension" {
		p = stripIndex(p)
		p = reExtension.Replace(p, "/")
		if p == "" {
			p = "/"
		}
	}
	if baseURL == "" {
		if strings.HasPrefix(p, "/") {
			return p
		}
		return "/" + p
	}
	base := strings.TrimRight(baseURL, "/")
	suffix := ""
	if strings.HasSuffix(p, "/") {
		suffix = "/"
	}
	return strings.TrimRight(base+"/"+strings.TrimLeft(p, "/"), "/") + suffix
}

var reReadmeIndex = mustCompile(`(^|/)(README|index)\.(md|mdx|markdown)$`, jsregex.Flags{IgnoreCase: true})

func stripIndex(p string) string {
	if m := reReadmeIndex.Exec(p, 0); m != nil {
		return p[:m.Start] + m.Groups[0]
	}
	return p
}

// Scan reports what a directory walk found.
type Scan struct {
	Entries []Entry
	Skipped []Skipped
	Scanned int
}

// Skipped is a path the walk passed over, with why.
type Skipped struct {
	File   string
	Reason string
}

// isMarkdown reports whether a file name has a Markdown extension.
func isMarkdown(name string) bool {
	return reExtension.Test(name)
}

// CollectMarkdown walks a directory for Markdown files and reads each one.
func CollectMarkdown(dir string, options CollectOptions) (Scan, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		root = dir
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return Scan{}, &PathError{Path: root}
	}
	maxFiles := options.MaxFiles
	if maxFiles == 0 {
		maxFiles = MaxFiles
	}
	if maxFiles > MaxFiles {
		maxFiles = MaxFiles
	}
	files := []string{}
	skipped := []Skipped{}
	var walk func(current string, depth int)
	walk = func(current string, depth int) {
		if depth > MaxDepth || len(files) >= maxFiles {
			return
		}
		items, err := os.ReadDir(current)
		if err != nil {
			skipped = append(skipped, Skipped{File: relName(root, current), Reason: "cannot read directory: " + readErrText(err)})
			return
		}
		sort.SliceStable(items, func(i, j int) bool { return jscollate.Compare(items[i].Name(), items[j].Name()) < 0 })
		for _, item := range items {
			if len(files) >= maxFiles {
				skipped = append(skipped, Skipped{File: relName(root, filepath.Join(current, item.Name())), Reason: "beyond the " + itoa(maxFiles) + " file limit"})
				continue
			}
			name := item.Name()
			if strings.HasPrefix(name, ".") || skipDirs[name] {
				continue
			}
			full := filepath.Join(current, name)
			if item.IsDir() {
				if depth == 0 && len(options.IncludeDirs) > 0 && !containsString(options.IncludeDirs, name) {
					continue
				}
				walk(full, depth+1)
			} else if item.Type().IsRegular() && isMarkdown(name) {
				if depth == 0 && len(options.IncludeDirs) > 0 && !containsString(options.IncludeDirs, ".") {
					continue
				}
				files = append(files, full)
			}
		}
	}
	walk(root, 0)
	entries := []Entry{}
	scanned := 0
	for _, file := range files {
		scanned++
		rel := relName(root, file)
		st, err := os.Stat(file)
		if err == nil && st.Size() > MaxFileBytes {
			skipped = append(skipped, Skipped{File: rel, Reason: "larger than " + itoa(MaxFileBytes) + " bytes"})
			continue
		}
		if err != nil {
			skipped = append(skipped, Skipped{File: rel, Reason: "cannot read file: " + readErrText(err)})
			continue
		}
		text, err := os.ReadFile(file)
		if err != nil {
			skipped = append(skipped, Skipped{File: rel, Reason: "cannot read file: " + readErrText(err)})
			continue
		}
		base := rel
		if i := strings.LastIndex(base, string(filepath.Separator)); i >= 0 {
			base = base[i+1:]
		}
		title, description := ExtractMeta(string(text), base)
		top := ""
		if i := strings.Index(rel, string(filepath.Separator)); i >= 0 {
			top = rel[:i]
		}
		section := "Docs"
		if top != "" {
			section = humanise(top)
		}
		style := options.URLStyle
		if style == "" {
			style = "strip-extension"
		}
		entries = append(entries, Entry{
			File:        strings.ReplaceAll(rel, string(filepath.Separator), "/"),
			URL:         ToUrl(rel, options.BaseURL, style),
			Title:       title,
			Description: description,
			Section:     section,
		})
	}
	return Scan{Entries: entries, Skipped: skipped, Scanned: scanned}, nil
}

// PathError reports a directory that is not one.
type PathError struct{ Path string }

func (e *PathError) Error() string { return e.Path + " is not a directory" }

func relName(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

// readErrText renders a directory read failure the way Node does.
func readErrText(err error) string {
	return nodefs.ReadDirErrorText(err, "")
}

// SitemapEntry is one <url> from a sitemap.
type SitemapEntry struct {
	URL     string
	Lastmod string
}

var (
	reUrlBlock     = mustCompile(`<url>([\s\S]*?)</url>`, jsregex.Flags{IgnoreCase: true, Global: true})
	reSitemapBlock = mustCompile(`<sitemap>([\s\S]*?)</sitemap>`, jsregex.Flags{IgnoreCase: true, Global: true})
	reLoc          = mustCompile(`<loc>([\s\S]*?)</loc>`, jsregex.Flags{IgnoreCase: true})
	reLastmod      = mustCompile(`<lastmod>([\s\S]*?)</lastmod>`, jsregex.Flags{IgnoreCase: true})
)

// ParseSitemap reads the <url> and <sitemap> entries of a sitemap.xml.
func ParseSitemap(xml string) (urls []SitemapEntry, childSitemaps []string) {
	for _, m := range reUrlBlock.ExecAll(xml) {
		loc := ""
		if lm := reLoc.Exec(m.Groups[0], 0); lm != nil {
			loc = lm.Groups[0]
		}
		if loc == "" {
			continue
		}
		entry := SitemapEntry{URL: decodeEntities(loc)}
		if lm := reLastmod.Exec(m.Groups[0], 0); lm != nil && lm.Groups[0] != "" {
			entry.Lastmod = jsstr.Trim(lm.Groups[0])
		}
		urls = append(urls, entry)
	}
	for _, m := range reSitemapBlock.ExecAll(xml) {
		if lm := reLoc.Exec(m.Groups[0], 0); lm != nil {
			childSitemaps = append(childSitemaps, decodeEntities(lm.Groups[0]))
		}
	}
	return urls, childSitemaps
}

// decodeEntities unescapes the handful of entities the original handles.
func decodeEntities(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	s = strings.ReplaceAll(s, "&#39;", "'")
	return jsstr.Trim(s)
}

// PrefixFilter selects sitemap URLs by path prefix.
type PrefixFilter struct {
	IncludePrefix []string
	ExcludePrefix []string
}

// EntriesFromSitemap turns sitemap URLs into index entries.
func EntriesFromSitemap(urls []SitemapEntry, options PrefixFilter) []Entry {
	out := []Entry{}
	for _, u := range urls {
		parsed, err := jsurl.ParseURL(u.URL)
		if err != nil {
			continue
		}
		path := parsed.Path
		if len(options.IncludePrefix) > 0 && !hasPrefix(path, options.IncludePrefix) {
			continue
		}
		if hasPrefix(path, options.ExcludePrefix) {
			continue
		}
		segments := nonEmpty(strings.Split(path, "/"))
		last := ""
		if len(segments) > 0 {
			last = segments[len(segments)-1]
		}
		title := "Home"
		if last != "" {
			title = humanise(reHtmlExt.Replace(last, ""))
		}
		section := "Pages"
		if len(segments) > 1 {
			section = humanise(segments[0])
		}
		out = append(out, Entry{File: u.URL, URL: u.URL, Title: title, Description: "", Section: section})
	}
	return out
}

var reHtmlExt = mustCompile(`\.html?$`, jsregex.Flags{IgnoreCase: true})

func hasPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func nonEmpty(parts []string) []string {
	out := parts[:0]
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// RenderOptions configure the generated llms.txt.
type RenderOptions struct {
	Title            string
	Description      string
	Details          string
	OptionalSections []string
}

// Render writes the llms.txt for the collected entries.
func Render(entries []Entry, options RenderOptions) string {
	optional := map[string]bool{}
	for _, s := range options.OptionalSections {
		optional[strings.ToLower(s)] = true
	}
	sections := []string{}
	bySection := map[string][]Entry{}
	for _, e := range entries {
		if _, ok := bySection[e.Section]; !ok {
			sections = append(sections, e.Section)
		}
		bySection[e.Section] = append(bySection[e.Section], e)
	}
	lines := []string{"# " + jsstr.Trim(options.Title), ""}
	if options.Description != "" {
		lines = append(lines, "> "+reWhitespace.Replace(jsstr.Trim(options.Description), " "), "")
	}
	if options.Details != "" {
		lines = append(lines, jsstr.Trim(options.Details), "")
	}
	names := make([]string, len(sections))
	copy(names, sections)
	sort.SliceStable(names, func(i, j int) bool {
		if names[i] == "Docs" {
			return true
		}
		if names[j] == "Docs" {
			return false
		}
		return jscollate.Compare(names[i], names[j]) < 0
	})
	optionalEntries := []Entry{}
	for _, name := range names {
		list := bySection[name]
		if optional[strings.ToLower(name)] {
			optionalEntries = append(optionalEntries, list...)
			continue
		}
		lines = append(lines, "## "+name, "")
		for _, e := range list {
			lines = append(lines, itemLine(e))
		}
		lines = append(lines, "")
	}
	if len(optionalEntries) > 0 {
		lines = append(lines, "## Optional", "")
		for _, e := range optionalEntries {
			lines = append(lines, itemLine(e))
		}
		lines = append(lines, "")
	}
	return jsstr.TrimEnd(reBlankRuns.Replace(strings.Join(lines, "\n"), "\n\n")) + "\n"
}

var reBlankRuns = mustCompile(`\n{3,}`, jsregex.Flags{Global: true})

func itemLine(e Entry) string {
	if e.Description != "" {
		return "- [" + e.Title + "](" + e.URL + "): " + e.Description
	}
	return "- [" + e.Title + "](" + e.URL + ")"
}

// Message is one finding about a line of the file.
type Message struct {
	Line    int
	Message string
}

// CheckResult is what Check reports about an llms.txt.
type CheckResult struct {
	Valid    bool
	Errors   []Message
	Warnings []Message
	Info     []Message
	Stats    CheckStats
}

// CheckStats counts the file's structure.
type CheckStats struct {
	Title      *string
	HasSummary bool
	Sections   []string
	Links      int
	Bytes      int
}

var (
	reCheckH1      = mustCompile(`^#\s+(.+)$`, jsregex.Flags{})
	reCheckH2      = mustCompile(`^##\s+(.+)$`, jsregex.Flags{})
	reCheckH3      = mustCompile(`^#{3,6}\s`, jsregex.Flags{})
	reBlockquote   = mustCompile(`^>\s?`, jsregex.Flags{})
	reListItem     = mustCompile(`^\s*[-*+]\s+(.*)$`, jsregex.Flags{})
	reLinkItem     = mustCompile(`^\[([^\]]+)\]\(([^)\s]+)\)(?::\s*(.*))?$`, jsregex.Flags{})
	reAbsoluteURL  = mustCompile(`^https?://`, jsregex.Flags{IgnoreCase: true})
	reFirstContent = mustCompile(`^#\s+\S`, jsregex.Flags{})
)

// Check validates llms.txt text against the convention.
func Check(text string) CheckResult {
	result := CheckResult{Errors: []Message{}, Warnings: []Message{}, Info: []Message{}, Stats: CheckStats{Sections: []string{}}}
	lines := jsstr.SplitLines(text)
	titleSet := false
	var title string
	hasSummary := false
	sections := []string{}
	urls := map[string]int{}
	links := 0
	currentSection := ""
	inSection := false
	sectionItems := 0
	sawH1 := false
	inCode := false
	firstContent := -1
	for i, l := range lines {
		if jsstr.Trim(l) != "" {
			firstContent = i
			break
		}
	}
	if firstContent == -1 {
		result.Errors = append(result.Errors, Message{Line: 1, Message: "the file is empty"})
	} else if !reFirstContent.Test(lines[firstContent]) {
		result.Errors = append(result.Errors, Message{Line: firstContent + 1, Message: "the first line must be an H1 title (# Project name)"})
	}
	closeSection := func(lineNo int) {
		if inSection && sectionItems == 0 {
			result.Warnings = append(result.Warnings, Message{Line: lineNo, Message: `section "` + currentSection + `" has no link items`})
		}
	}
	for idx, raw := range lines {
		n := idx + 1
		line := jsstr.TrimEnd(raw)
		if reCodeFence.Test(jsstr.Trim(line)) {
			inCode = !inCode
			if inCode {
				result.Info = append(result.Info, Message{Line: n, Message: "code blocks are unusual in llms.txt; the file is meant to be a short index"})
			}
			continue
		}
		if inCode {
			continue
		}
		if m := reCheckH1.Exec(line, 0); m != nil {
			if sawH1 {
				result.Errors = append(result.Errors, Message{Line: n, Message: "only one H1 is allowed; use ## for sections"})
			} else {
				sawH1 = true
				title = jsstr.Trim(m.Groups[0])
				titleSet = true
			}
			continue
		}
		if m := reCheckH2.Exec(line, 0); m != nil {
			closeSection(n)
			currentSection = jsstr.Trim(m.Groups[0])
			inSection = true
			sectionItems = 0
			for _, s := range sections {
				if strings.EqualFold(s, currentSection) {
					result.Warnings = append(result.Warnings, Message{Line: n, Message: `duplicate section "` + currentSection + `"`})
					break
				}
			}
			sections = append(sections, currentSection)
			if strings.EqualFold(currentSection, "optional") {
				result.Info = append(result.Info, Message{Line: n, Message: "the Optional section marks links that can be skipped when context is short"})
			}
			continue
		}
		if reCheckH3.Test(line) {
			result.Warnings = append(result.Warnings, Message{Line: n, Message: "H3 and deeper headings are not part of the convention; use H2 sections with link lists"})
			continue
		}
		if reBlockquote.Test(line) {
			if !inSection && !hasSummary {
				hasSummary = true
			} else if inSection {
				result.Warnings = append(result.Warnings, Message{Line: n, Message: "blockquotes belong in the summary before the first section"})
			}
			continue
		}
		if jsstr.Trim(line) == "" {
			continue
		}
		if m := reListItem.Exec(line, 0); m != nil {
			if !inSection {
				result.Warnings = append(result.Warnings, Message{Line: n, Message: "list items before the first ## section are not part of a file list"})
				continue
			}
			sectionItems++
			link := reLinkItem.Exec(jsstr.Trim(m.Groups[0]), 0)
			if link == nil {
				result.Errors = append(result.Errors, Message{Line: n, Message: "section items must be markdown links: - [name](url): optional notes"})
				continue
			}
			links++
			url := link.Groups[1]
			if first, dup := urls[url]; dup {
				result.Warnings = append(result.Warnings, Message{Line: n, Message: "duplicate URL " + url + " (first on line " + itoa(first) + ")"})
			} else {
				urls[url] = n
			}
			if !reAbsoluteURL.Test(url) && !strings.HasPrefix(url, "/") {
				result.Info = append(result.Info, Message{Line: n, Message: "relative URL " + url + "; absolute URLs resolve from anywhere"})
			}
			if len(link.Groups) < 3 || link.GroupStart[2] < 0 || jsstr.Trim(link.Groups[2]) == "" {
				result.Info = append(result.Info, Message{Line: n, Message: `link "` + link.Groups[0] + `" has no notes after the colon`})
			}
			continue
		}
		if inSection {
			result.Warnings = append(result.Warnings, Message{Line: n, Message: "paragraph text inside a section; sections should contain only link items"})
		}
	}
	closeSection(len(lines))
	if sawH1 && !hasSummary {
		result.Warnings = append(result.Warnings, Message{Line: 1, Message: "no blockquote summary after the title (recommended: > one-sentence description)"})
	}
	bytes := len(text)
	if bytes > 100000 {
		result.Warnings = append(result.Warnings, Message{Line: 1, Message: "the file is " + itoa(bytes) + " bytes; keep llms.txt small and put full content in llms-full.txt"})
	}
	if sawH1 && len(sections) == 0 {
		result.Info = append(result.Info, Message{Line: 1, Message: "no ## sections; the file carries no links"})
	}
	result.Valid = len(result.Errors) == 0
	if titleSet {
		t := title
		result.Stats.Title = &t
	}
	result.Stats.HasSummary = hasSummary
	result.Stats.Sections = sections
	result.Stats.Links = links
	result.Stats.Bytes = bytes
	return result
}
