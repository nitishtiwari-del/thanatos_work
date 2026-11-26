// Package llmstxt generates llms.txt files from local Markdown or a local sitemap.xml and
// checks existing files against the convention at https://llmstxt.org: an H1 title, an
// optional blockquote summary, free paragraphs, then H2 sections whose items are
// "- [name](url): notes", with an "Optional" section for secondary material.
package llmstxt

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jstext"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// Limits on what a scan will read.
const (
	MaxFiles     = 1000
	MaxFileBytes = 1024 * 1024
	MaxDepth     = 12
)

var skipDirs = map[string]bool{
	"node_modules": true, ".git": true, "dist": true, "build": true, ".next": true, ".nuxt": true,
	"vendor": true, "coverage": true, "target": true, "out": true, ".cache": true, "__pycache__": true,
}

var (
	markdownName    = regexp.MustCompile(`(?i)\.(md|mdx|markdown)$`)
	markdownSuffix  = regexp.MustCompile(`(?i)\.(md|mdx|markdown)$`)
	numberPrefix    = regexp.MustCompile(`^\d+[-_.]\s*`)
	wordSeparators  = regexp.MustCompile(`[-_]+`)
	wordStart       = regexp.MustCompile(`\b\w`)
	imageLink       = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	inlineLink      = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	emphasis        = regexp.MustCompile("[*_`~]+")
	htmlTag         = regexp.MustCompile(`<[^>]+>`)
	whitespaceRun   = regexp.MustCompile(`\s+`)
	frontmatter     = regexp.MustCompile(`(?s)^---\r?\n(.*?)\r?\n---\r?\n?`)
	frontmatterMeta = regexp.MustCompile(`(?i)^(title|description)\s*:\s*(.+)$`)
	newlines        = regexp.MustCompile(`\r?\n`)
	fenceStart      = regexp.MustCompile("^(```|~~~)")
	h1Heading       = regexp.MustCompile(`^#\s+(.+?)\s*#*\s*$`)
	structural      = regexp.MustCompile(`^(#{1,6}\s|[-*+]\s|\d+\.\s|>|\||<|\s*$|---|===|import |export )`)
	trailingWord    = regexp.MustCompile(`\s+\S*$`)
	readmeOrIndex   = regexp.MustCompile(`(?i)(^|/)(README|index)\.(md|mdx|markdown)$`)
	trailingSlashes = regexp.MustCompile(`/+$`)
	leadingSlashes  = regexp.MustCompile(`^/+`)
	htmlSuffix      = regexp.MustCompile(`(?i)\.html?$`)
	urlBlock        = regexp.MustCompile(`(?is)<url>(.*?)</url>`)
	sitemapBlock    = regexp.MustCompile(`(?is)<sitemap>(.*?)</sitemap>`)
	locElement      = regexp.MustCompile(`(?is)<loc>(.*?)</loc>`)
	lastmodElement  = regexp.MustCompile(`(?is)<lastmod>(.*?)</lastmod>`)
	blankRuns       = regexp.MustCompile(`\n{3,}`)
	h1Line          = regexp.MustCompile(`^#\s+(.+)$`)
	h2Line          = regexp.MustCompile(`^##\s+(.+)$`)
	deepHeading     = regexp.MustCompile(`^#{3,6}\s`)
	quoteLine       = regexp.MustCompile(`^>\s?`)
	listItem        = regexp.MustCompile(`^\s*[-*+]\s+(.*)$`)
	linkItem        = regexp.MustCompile(`^\[([^\]]+)\]\(([^)\s]+)\)(?::\s*(.*))?$`)
	absoluteURL     = regexp.MustCompile(`(?i)^https?://`)
	firstH1Check    = regexp.MustCompile(`^#\s+\S`)
)

// Entry is one link of a generated llms.txt.
type Entry struct {
	File        string
	URL         string
	Title       string
	Description string
	Section     string
}

// Skipped records a file or directory a scan did not use.
type Skipped struct {
	File   string
	Reason string
}

// CollectOptions configures a Markdown scan.
type CollectOptions struct {
	MaxFiles    int
	BaseURL     string
	HasBaseURL  bool
	URLStyle    string
	IncludeDirs []string
}

// Humanise turns a file or path segment into a title.
func Humanise(name string) string {
	s := markdownSuffix.ReplaceAllString(name, "")
	s = numberPrefix.ReplaceAllString(s, "")
	s = wordSeparators.ReplaceAllString(s, " ")
	s = wordStart.ReplaceAllStringFunc(s, strings.ToUpper)
	return strings.TrimSpace(s)
}

func stripMarkdown(s string) string {
	s = imageLink.ReplaceAllString(s, "")
	s = inlineLink.ReplaceAllString(s, "$1")
	s = emphasis.ReplaceAllString(s, "")
	s = htmlTag.ReplaceAllString(s, "")
	s = whitespaceRun.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func unquote(value string) string {
	if len(value) >= 2 {
		first := value[0]
		if (first == '\'' || first == '"') && value[len(value)-1] == first {
			return value[1 : len(value)-1]
		}
	}
	return value
}

// ExtractMeta reads a Markdown file's title and notes.
func ExtractMeta(text, fallbackTitle string) (string, string) {
	body := text
	title := ""
	description := ""
	if fm := frontmatter.FindStringSubmatch(text); fm != nil {
		body = text[len(fm[0]):]
		for _, line := range newlines.Split(fm[1], -1) {
			m := frontmatterMeta.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			value := unquote(strings.TrimSpace(m[2]))
			if strings.ToLower(m[1]) == "title" {
				title = value
			} else {
				description = value
			}
		}
	}
	inCode := false
	paragraph := []string{}
	for _, raw := range newlines.Split(body, -1) {
		line := jstext.TrimEnd(raw)
		if fenceStart.MatchString(strings.TrimSpace(line)) {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if title == "" {
			if h1 := h1Heading.FindStringSubmatch(line); h1 != nil {
				title = stripMarkdown(h1[1])
				continue
			}
		}
		if description != "" {
			break
		}
		if structural.MatchString(line) {
			if len(paragraph) > 0 {
				break
			}
			continue
		}
		paragraph = append(paragraph, strings.TrimSpace(line))
		if len(strings.Join(paragraph, " ")) > 400 {
			break
		}
	}
	if description == "" && len(paragraph) > 0 {
		description = stripMarkdown(strings.Join(paragraph, " "))
	}
	if len([]rune(description)) > 200 {
		runes := []rune(description)
		description = trailingWord.ReplaceAllString(string(runes[:197]), "") + "..."
	}
	if title == "" {
		title = Humanise(fallbackTitle)
	}
	return title, description
}

// ToURL maps a relative file path to a link target.
func ToURL(relPath string, baseURL string, hasBaseURL bool, style string) string {
	p := filepath.ToSlash(relPath)
	if style == "strip-extension" {
		p = readmeOrIndex.ReplaceAllString(p, "$1")
		p = markdownSuffix.ReplaceAllString(p, "/")
		if p == "" {
			p = "/"
		}
	}
	if !hasBaseURL || baseURL == "" {
		if strings.HasPrefix(p, "/") {
			return p
		}
		return "/" + p
	}
	base := trailingSlashes.ReplaceAllString(baseURL, "")
	joined := base + "/" + leadingSlashes.ReplaceAllString(p, "")
	replacement := ""
	if strings.HasSuffix(p, "/") {
		replacement = "/"
	}
	return trailingSlashes.ReplaceAllString(joined, replacement)
}

// CollectMarkdown walks a directory and builds one entry per Markdown file.
func CollectMarkdown(dir string, options CollectOptions) ([]Entry, []Skipped, int, error) {
	root := nodefs.Resolve(dir)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return nil, nil, 0, fmt.Errorf("%s is not a directory", root)
	}
	maxFiles := MaxFiles
	if options.MaxFiles > 0 && options.MaxFiles < MaxFiles {
		maxFiles = options.MaxFiles
	}
	files := []string{}
	skipped := []Skipped{}
	includeDir := func(name string) bool {
		if len(options.IncludeDirs) == 0 {
			return true
		}
		for _, d := range options.IncludeDirs {
			if d == name {
				return true
			}
		}
		return false
	}
	var walk func(current string, depth int)
	walk = func(current string, depth int) {
		if depth > MaxDepth || len(files) >= maxFiles {
			return
		}
		items, err := nodefs.ReadDir(current)
		if err != nil {
			rel, relErr := filepath.Rel(root, current)
			if relErr != nil || rel == "." {
				rel = "."
			}
			skipped = append(skipped, Skipped{File: rel, Reason: fmt.Sprintf("cannot read directory: %s", err)})
			return
		}
		sort.SliceStable(items, func(i, j int) bool {
			return jstext.LocaleCompare(items[i].Name(), items[j].Name()) < 0
		})
		for _, item := range items {
			if len(files) >= maxFiles {
				rel, _ := filepath.Rel(root, filepath.Join(current, item.Name()))
				skipped = append(skipped, Skipped{File: filepath.ToSlash(rel), Reason: fmt.Sprintf("beyond the %d file limit", maxFiles)})
				continue
			}
			if strings.HasPrefix(item.Name(), ".") || skipDirs[item.Name()] {
				continue
			}
			full := filepath.Join(current, item.Name())
			switch {
			case item.IsDir():
				if depth == 0 && len(options.IncludeDirs) > 0 && !includeDir(item.Name()) {
					continue
				}
				walk(full, depth+1)
			case item.Type().IsRegular() && markdownName.MatchString(item.Name()):
				if depth == 0 && len(options.IncludeDirs) > 0 && !includeDir(".") {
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
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return nil, nil, scanned, err
		}
		info, err := nodefs.Stat(file)
		if err != nil {
			return nil, nil, scanned, err
		}
		if info.Size() > MaxFileBytes {
			skipped = append(skipped, Skipped{File: filepath.ToSlash(rel), Reason: fmt.Sprintf("larger than %d bytes", MaxFileBytes)})
			continue
		}
		data, err := nodefs.ReadFile(file)
		if err != nil {
			return nil, nil, scanned, err
		}
		segments := strings.Split(rel, string(filepath.Separator))
		title, description := ExtractMeta(string(data), segments[len(segments)-1])
		section := "Docs"
		if len(segments) > 1 {
			section = Humanise(segments[0])
		}
		style := options.URLStyle
		if style == "" {
			style = "strip-extension"
		}
		entries = append(entries, Entry{
			File:        filepath.ToSlash(rel),
			URL:         ToURL(rel, options.BaseURL, options.HasBaseURL, style),
			Title:       title,
			Description: description,
			Section:     section,
		})
	}
	return entries, skipped, scanned, nil
}

// SitemapEntry is one <url> of a sitemap.
type SitemapEntry struct {
	URL     string
	Lastmod string
}

func decodeEntities(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	s = strings.ReplaceAll(s, "&#39;", "'")
	return strings.TrimSpace(s)
}

// ParseSitemap reads the URLs and child sitemaps of a sitemap.xml.
func ParseSitemap(xml string) ([]SitemapEntry, []string) {
	urls := []SitemapEntry{}
	child := []string{}
	for _, m := range urlBlock.FindAllStringSubmatch(xml, -1) {
		loc := locElement.FindStringSubmatch(m[1])
		if loc == nil {
			continue
		}
		entry := SitemapEntry{URL: decodeEntities(loc[1])}
		if lastmod := lastmodElement.FindStringSubmatch(m[1]); lastmod != nil {
			entry.Lastmod = strings.TrimSpace(lastmod[1])
		}
		urls = append(urls, entry)
	}
	for _, m := range sitemapBlock.FindAllStringSubmatch(xml, -1) {
		if loc := locElement.FindStringSubmatch(m[1]); loc != nil {
			child = append(child, decodeEntities(loc[1]))
		}
	}
	return urls, child
}

// EntriesFromSitemap turns sitemap URLs into entries, applying the prefix filters.
func EntriesFromSitemap(urls []SitemapEntry, includePrefix, excludePrefix []string) []Entry {
	out := []Entry{}
	for _, entry := range urls {
		path, ok := urlPath(entry.URL)
		if !ok {
			continue
		}
		if len(includePrefix) > 0 && !hasAnyPrefix(path, includePrefix) {
			continue
		}
		if hasAnyPrefix(path, excludePrefix) {
			continue
		}
		segments := []string{}
		for _, seg := range strings.Split(path, "/") {
			if seg != "" {
				segments = append(segments, seg)
			}
		}
		last := ""
		if len(segments) > 0 {
			last = segments[len(segments)-1]
		}
		title := "Home"
		if last != "" {
			title = Humanise(htmlSuffix.ReplaceAllString(last, ""))
		}
		section := "Pages"
		if len(segments) > 1 {
			section = Humanise(segments[0])
		}
		out = append(out, Entry{File: entry.URL, URL: entry.URL, Title: title, Description: "", Section: section})
	}
	return out
}

// specialScheme lists the schemes the URL standard requires a host for.
var specialScheme = map[string]bool{"http": true, "https": true, "ws": true, "wss": true, "ftp": true}

// urlPath returns the pathname of an absolute URL, the way the URL constructor does.
// The second result is false for strings the constructor rejects.
func urlPath(raw string) (string, bool) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" {
		return "", false
	}
	if parsed.Opaque != "" {
		if specialScheme[parsed.Scheme] {
			return "", false
		}
		return parsed.Opaque, true
	}
	if specialScheme[parsed.Scheme] && parsed.Host == "" {
		return "", false
	}
	path := parsed.EscapedPath()
	if path == "" {
		path = "/"
	}
	return path, true
}

func hasAnyPrefix(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// RenderOptions configures Render.
type RenderOptions struct {
	Title            string
	Description      string
	Details          string
	OptionalSections []string
}

// Render writes the llms.txt text for a set of entries.
func Render(entries []Entry, options RenderOptions) string {
	optional := map[string]bool{}
	for _, s := range options.OptionalSections {
		optional[strings.ToLower(s)] = true
	}
	order := []string{}
	sections := map[string][]Entry{}
	for _, e := range entries {
		if _, ok := sections[e.Section]; !ok {
			order = append(order, e.Section)
		}
		sections[e.Section] = append(sections[e.Section], e)
	}
	lines := []string{"# " + strings.TrimSpace(options.Title), ""}
	if options.Description != "" {
		lines = append(lines, "> "+whitespaceRun.ReplaceAllString(strings.TrimSpace(options.Description), " "), "")
	}
	if options.Details != "" {
		lines = append(lines, strings.TrimSpace(options.Details), "")
	}
	names := append([]string(nil), order...)
	sort.SliceStable(names, func(i, j int) bool {
		a, b := names[i], names[j]
		if a == "Docs" {
			return true
		}
		if b == "Docs" {
			return false
		}
		return jstext.LocaleCompare(a, b) < 0
	})
	optionalEntries := []Entry{}
	for _, name := range names {
		list := sections[name]
		if optional[strings.ToLower(name)] {
			optionalEntries = append(optionalEntries, list...)
			continue
		}
		lines = append(lines, "## "+name, "")
		for _, e := range list {
			lines = append(lines, renderEntry(e))
		}
		lines = append(lines, "")
	}
	if len(optionalEntries) > 0 {
		lines = append(lines, "## Optional", "")
		for _, e := range optionalEntries {
			lines = append(lines, renderEntry(e))
		}
		lines = append(lines, "")
	}
	text := strings.Join(lines, "\n")
	text = blankRuns.ReplaceAllString(text, "\n\n")
	return jstext.TrimEnd(text) + "\n"
}

func renderEntry(e Entry) string {
	if e.Description != "" {
		return fmt.Sprintf("- [%s](%s): %s", e.Title, e.URL, e.Description)
	}
	return fmt.Sprintf("- [%s](%s)", e.Title, e.URL)
}

// Note is one check result with its line number.
type Note struct {
	Line    int
	Message string
}

// CheckResult is the outcome of checking an llms.txt file.
type CheckResult struct {
	Valid      bool
	Errors     []Note
	Warnings   []Note
	Info       []Note
	Title      string
	HasTitle   bool
	HasSummary bool
	Sections   []string
	Links      int
	Bytes      int
}

// Check validates llms.txt text against the convention.
func Check(text string) CheckResult {
	errors := []Note{}
	warnings := []Note{}
	info := []Note{}
	lines := newlines.Split(text, -1)
	title := ""
	hasTitle := false
	hasSummary := false
	sections := []string{}
	urls := map[string]int{}
	links := 0
	currentSection := ""
	hasSection := false
	sectionItems := 0
	sawH1 := false
	inCode := false

	firstContent := -1
	for i, l := range lines {
		if strings.TrimSpace(l) != "" {
			firstContent = i
			break
		}
	}
	if firstContent == -1 {
		errors = append(errors, Note{Line: 1, Message: "the file is empty"})
	} else if !firstH1Check.MatchString(lines[firstContent]) {
		errors = append(errors, Note{Line: firstContent + 1, Message: "the first line must be an H1 title (# Project name)"})
	}
	closeSection := func(lineNo int) {
		if hasSection && sectionItems == 0 {
			warnings = append(warnings, Note{Line: lineNo, Message: `section "` + currentSection + `" has no link items`})
		}
	}
	for idx, raw := range lines {
		n := idx + 1
		line := jstext.TrimEnd(raw)
		if fenceStart.MatchString(strings.TrimSpace(line)) {
			inCode = !inCode
			if inCode {
				info = append(info, Note{Line: n, Message: "code blocks are unusual in llms.txt; the file is meant to be a short index"})
			}
			continue
		}
		if inCode {
			continue
		}
		if h1 := h1Line.FindStringSubmatch(line); h1 != nil {
			if sawH1 {
				errors = append(errors, Note{Line: n, Message: "only one H1 is allowed; use ## for sections"})
			} else {
				sawH1 = true
				title = strings.TrimSpace(h1[1])
				hasTitle = true
			}
			continue
		}
		if h2 := h2Line.FindStringSubmatch(line); h2 != nil {
			closeSection(n)
			currentSection = strings.TrimSpace(h2[1])
			hasSection = true
			sectionItems = 0
			for _, s := range sections {
				if strings.EqualFold(s, currentSection) {
					warnings = append(warnings, Note{Line: n, Message: `duplicate section "` + currentSection + `"`})
					break
				}
			}
			sections = append(sections, currentSection)
			if strings.ToLower(currentSection) == "optional" {
				info = append(info, Note{Line: n, Message: "the Optional section marks links that can be skipped when context is short"})
			}
			continue
		}
		if deepHeading.MatchString(line) {
			warnings = append(warnings, Note{Line: n, Message: "H3 and deeper headings are not part of the convention; use H2 sections with link lists"})
			continue
		}
		if quoteLine.MatchString(line) {
			if !hasSection && !hasSummary {
				hasSummary = true
			} else if hasSection {
				warnings = append(warnings, Note{Line: n, Message: "blockquotes belong in the summary before the first section"})
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if item := listItem.FindStringSubmatch(line); item != nil {
			if !hasSection {
				warnings = append(warnings, Note{Line: n, Message: "list items before the first ## section are not part of a file list"})
				continue
			}
			sectionItems++
			link := linkItem.FindStringSubmatchIndex(strings.TrimSpace(item[1]))
			if link == nil {
				errors = append(errors, Note{Line: n, Message: "section items must be markdown links: - [name](url): optional notes"})
				continue
			}
			trimmedItem := strings.TrimSpace(item[1])
			name := trimmedItem[link[2]:link[3]]
			itemURL := trimmedItem[link[4]:link[5]]
			links++
			if first, ok := urls[itemURL]; ok {
				warnings = append(warnings, Note{Line: n, Message: fmt.Sprintf("duplicate URL %s (first on line %d)", itemURL, first)})
			} else {
				urls[itemURL] = n
			}
			if !absoluteURL.MatchString(itemURL) && !strings.HasPrefix(itemURL, "/") {
				info = append(info, Note{Line: n, Message: fmt.Sprintf("relative URL %s; absolute URLs resolve from anywhere", itemURL)})
			}
			if link[6] < 0 || strings.TrimSpace(trimmedItem[link[6]:link[7]]) == "" {
				info = append(info, Note{Line: n, Message: `link "` + name + `" has no notes after the colon`})
			}
			continue
		}
		if hasSection {
			warnings = append(warnings, Note{Line: n, Message: "paragraph text inside a section; sections should contain only link items"})
		}
	}
	closeSection(len(lines))
	if sawH1 && !hasSummary {
		warnings = append(warnings, Note{Line: 1, Message: "no blockquote summary after the title (recommended: > one-sentence description)"})
	}
	bytes := len(text)
	if bytes > 100000 {
		warnings = append(warnings, Note{Line: 1, Message: fmt.Sprintf("the file is %d bytes; keep llms.txt small and put full content in llms-full.txt", bytes)})
	}
	if sawH1 && len(sections) == 0 {
		info = append(info, Note{Line: 1, Message: "no ## sections; the file carries no links"})
	}
	return CheckResult{
		Valid: len(errors) == 0, Errors: errors, Warnings: warnings, Info: info,
		Title: title, HasTitle: hasTitle, HasSummary: hasSummary, Sections: sections, Links: links, Bytes: bytes,
	}
}
