// Package markdown2 is a fast and complete implementation of Markdown.
//
// It converts Markdown text to HTML and supports a number of extras such as
// footnotes, tables, fenced code blocks and tables of contents.
//
//	html, err := markdown2.Markdown("*boo!*", markdown2.Options{})
//
// See <https://github.com/trentm/python-markdown2/wiki/Extras> for the list
// of extras.
package markdown2

import (
	"fmt"
	"sort"
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

// Version is the version of this implementation.
const Version = "2.5.6"

// VersionInfo is Version split into its numeric parts.
var VersionInfo = [3]int{2, 5, 6}

const defaultTabWidth = 4

// MarkdownError is returned for errors in the Markdown input or options.
type MarkdownError struct {
	Message string
}

func (e *MarkdownError) Error() string { return e.Message }

// LinkPattern is one entry of the "link-patterns" extra: a pattern in the
// "/regex/flags" form (or a literal string) and the href template it expands
// to.
type LinkPattern struct {
	Pattern, Href string
}

// Options configures a Converter.
type Options struct {
	// HTML4Tags uses HTML 4 style for empty element tags, e.g. "<br>".
	HTML4Tags bool
	// TabWidth is the number of spaces a tab is worth; 0 means the default, 4.
	TabWidth int
	// SafeMode sanitizes literal HTML: "escape" escapes HTML meta
	// characters, "replace" replaces it with an "[HTML_REMOVED]" note, and
	// "" (the default) leaves it alone.
	SafeMode string
	// Extras enables extra syntax features, mapping an extra's name to its
	// argument. The argument is the JSON form of the value the original
	// takes: nil, a bool, a float64, a string, a []any or a map[string]any.
	Extras map[string]any
	// LinkPatterns are the patterns of the "link-patterns" extra, which the
	// extra requires.
	LinkPatterns []LinkPattern
	// FootnoteTitle is the title attribute of footnote back links. It must
	// contain one format placeholder for the footnote number; the default is
	// "Jump back to footnote %d in the text.".
	FootnoteTitle string
	// FootnoteReturnSymbol is the text of footnote back links, "&#8617;" by
	// default.
	FootnoteReturnSymbol string
	// UseFileVars enables extras declared in Emacs-style file variables,
	// e.g. "<!-- -*- markdown-extras: toc -*- -->".
	UseFileVars bool
	// CLI reproduces the behaviour of the command line tool, which prepends
	// the table of contents to the output.
	CLI bool
}

// Result is the outcome of a conversion.
type Result struct {
	// HTML is the converted document.
	HTML string
	// TOCHTML is the table of contents of the "toc" extra, nil when there
	// is none.
	TOCHTML *string
	// Metadata is the front matter extracted by the "metadata" extra, nil
	// when the extra is not enabled.
	Metadata map[string]any
}

type tocEntry struct {
	level int
	id    string
	name  string
}

type linkPattern struct {
	re   *pyre.Regexp
	href string
	fn   func(*pyre.Match) string
}

// convertPanic carries an error out of the deeply nested conversion helpers;
// Convert recovers it and returns it to the caller.
type convertPanic struct{ err error }

func fail(err error) { panic(convertPanic{err}) }

func failMarkdown(format string, args ...any) {
	fail(&MarkdownError{Message: fmt.Sprintf(format, args...)})
}

// Converter converts Markdown to HTML. It is not safe for concurrent use;
// state such as header id counters is carried between conversions.
type Converter struct {
	emptyElementSuffix   string
	tabWidth             int
	tab                  string
	safeMode             string
	extras               map[string]any
	instanceExtras       map[string]any
	extraClasses         map[string]extra
	linkPatterns         []linkPattern
	footnoteTitle        string
	footnoteReturnSymbol string
	useFileVars          bool
	cli                  bool
	outdentRe            *pyre.Regexp

	escapeTable *ordMap
	codeTable   *ordMap
	urls        *ordMap
	titles      *ordMap
	htmlBlocks  *ordMap
	htmlSpans   *ordMap

	listLevel int
	stage     stage
	order     float64

	toc      []tocEntry
	tocDepth int
	tocHTML  string

	metadata map[string]any

	footnotes       *ordMap
	footnoteIDs     []string
	footnoteNumbers map[string]int
	footnoteMarker  string

	countFromHeaderID map[string]int
	headerIDsSeen     map[string]bool

	lastLiEndsWithTwoEols bool
	iabProcessor          *gfmItalicAndBoldProcessor
}

const (
	htmlRemovedText       = "{(#HTML#)}"
	htmlRemovedTextCompat = "[HTML_REMOVED]"
)

var (
	wsOnlyLineRe = pyre.MustCompile(`^[ \t]+$`, pyre.Multiline)
	ampersandRe  = pyre.MustCompile(`&(?!`+ampersandBody+`)`, 0)
	escapedAmpRe = pyre.MustCompile(`(?:\\\\)*\\&(`+ampersandBody+`)`, 0)
)

const ampersandBody = `#?[xX]?(?:[0-9a-fA-F]+|\w+);`

// escapeChars are the characters hidden behind hashes during conversion.
const escapeChars = "\\`*_{}[]()>#+-.!"

// New creates a Converter with the given options.
func New(opts Options) (*Converter, error) {
	c := &Converter{
		tabWidth:             opts.TabWidth,
		safeMode:             opts.SafeMode,
		footnoteTitle:        opts.FootnoteTitle,
		footnoteReturnSymbol: opts.FootnoteReturnSymbol,
		useFileVars:          opts.UseFileVars,
		cli:                  opts.CLI,
	}
	if opts.HTML4Tags {
		c.emptyElementSuffix = ">"
	} else {
		c.emptyElementSuffix = " />"
	}
	if c.tabWidth == 0 {
		c.tabWidth = defaultTabWidth
	}
	c.tab = strings.Repeat(" ", c.tabWidth)

	c.extras = map[string]any{}
	for k, v := range opts.Extras {
		c.extras[k] = v
	}

	c.setupTOC()
	c.normalizeHeaderIDs()

	if _, ok := c.extras["break-on-newline"]; ok {
		breaks, _ := c.extras["breaks"].(map[string]any)
		if breaks == nil {
			breaks = map[string]any{}
			c.extras["breaks"] = breaks
		}
		breaks["on_newline"] = true
	}

	linkPatterns := opts.LinkPatterns
	if _, ok := c.extras["link-patterns"]; ok {
		if len(linkPatterns) == 0 {
			return nil, &MarkdownError{
				Message: "If the 'link-patterns' extra is used, an argument for 'link_patterns' is required",
			}
		}
	}
	for _, lp := range linkPatterns {
		re, err := pyre.FromEncodedPattern(lp.Pattern)
		if err != nil {
			return nil, err
		}
		c.linkPatterns = append(c.linkPatterns, linkPattern{re: re, href: lp.Href})
	}
	if _, ok := c.extras["link-patterns"]; ok {
		c.extras["link-patterns"] = linkPatterns
	}

	c.instanceExtras = copyExtras(c.extras)
	c.outdentRe = pyre.MustCompile(fmt.Sprintf(`^(\t|[ ]{1,%d})`, c.tabWidth), pyre.Multiline)

	c.escapeTable = newOrdMap()
	for _, ch := range escapeChars {
		c.escapeTable.Set(string(ch), hashText(string(ch)))
	}
	c.codeTable = newOrdMap()
	if _, ok := c.extras["smarty-pants"]; ok {
		c.escapeTable.Set(`"`, hashText(`"`))
		c.escapeTable.Set("'", hashText("'"))
	}
	return c, nil
}

// Markdown converts text with the given options.
func Markdown(text string, opts Options) (*Result, error) {
	c, err := New(opts)
	if err != nil {
		return nil, err
	}
	return c.Convert(text)
}

func copyExtras(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (c *Converter) hasExtra(name string) bool {
	_, ok := c.extras[name]
	return ok
}

// extraOpts returns the options dict of an extra, or nil.
func (c *Converter) extraOpts(name string) map[string]any {
	v, ok := c.extras[name]
	if !ok {
		return nil
	}
	d, _ := v.(map[string]any)
	return d
}

func optBool(m map[string]any, key string, def bool) bool {
	v, ok := m[key]
	if !ok {
		return def
	}
	return truthy(v)
}

func optString(m map[string]any, key string) (string, bool) {
	v, ok := m[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func optInt(m map[string]any, key string, def int) int {
	v, ok := m[key]
	if !ok {
		return def
	}
	if n, ok := toInt(v); ok {
		return n
	}
	return def
}

func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case float64:
		return int(n), true
	case bool:
		if n {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

// truthy mirrors Python's notion of truth for extra option values.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	case int:
		return x != 0
	case []any:
		return len(x) > 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

func (c *Converter) reset() {
	c.urls = newOrdMap()
	c.titles = newOrdMap()
	c.htmlBlocks = newOrdMap()
	c.htmlSpans = newOrdMap()
	c.listLevel = 0
	c.extras = copyExtras(c.instanceExtras)
	c.setupExtras()
	c.toc = nil
}

func (c *Converter) setupTOC() {
	if !c.hasExtra("toc") {
		return
	}
	if !c.hasExtra("header-ids") {
		c.extras["header-ids"] = nil // "toc" implies "header-ids"
	}
	if c.extras["toc"] == nil {
		c.tocDepth = 6
	} else {
		c.tocDepth = optInt(c.extraOpts("toc"), "depth", 6)
	}
}

func (c *Converter) normalizeHeaderIDs() {
	v, ok := c.extras["header-ids"]
	if !ok {
		return
	}
	if _, isDict := v.(map[string]any); isDict {
		return
	}
	c.extras["header-ids"] = map[string]any{
		"mixed":       false,
		"prefix":      v,
		"reset-count": true,
	}
}

func (c *Converter) setupExtras() {
	c.setupTOC()
	c.normalizeHeaderIDs()
	if c.hasExtra("footnotes") {
		c.footnotes = newOrdMap()
		c.footnoteIDs = nil
		c.footnoteNumbers = map[string]int{}
		c.footnoteMarker = hashText("<<footnote>>")
	}
	if c.hasExtra("header-ids") {
		opts := c.extraOpts("header-ids")
		if c.countFromHeaderID == nil || optBool(opts, "reset-count", false) {
			c.countFromHeaderID = map[string]int{}
		}
		if c.headerIDsSeen == nil || optBool(opts, "reset-count", false) {
			c.headerIDsSeen = map[string]bool{}
		}
	}
	if c.hasExtra("metadata") {
		c.metadata = map[string]any{}
	}

	c.extraClasses = map[string]extra{}
	for _, def := range extraRegistry {
		if !c.hasExtra(def.name) {
			continue
		}
		c.extraClasses[def.name] = def.create(c, c.extras[def.name])
	}
}

var aNofollowOrBlankLinks = pyre.MustCompile(`
        <(a)
        (
            [^>]*
            href=   # href is required
            ['"]?   # HTML5 attribute values do not have to be quoted
            [^#'"]  # We don't want to match href values that start with # (like footnotes)
        )
        `, pyre.IgnoreCase|pyre.Verbose)

// Convert converts the given Markdown text to HTML.
func (c *Converter) Convert(text string) (res *Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			cp, ok := r.(convertPanic)
			if !ok {
				panic(r)
			}
			res, err = nil, cp.err
		}
	}()

	c.reset()

	if c.useFileVars {
		text = emacsOnelinerVarsPat.ReplaceFunc(text, -1, c.emacsVarsOnelinerSub)
		emacsVars := c.getEmacsVars(text)
		if v, ok := emacsVars["markdown-extras"]; ok {
			for _, e := range pyre.MustCompile(`[ ,]+`, 0).Split(v, -1) {
				name, arg := parseExtraSpec(e)
				c.extras[name] = arg
			}
		}
		c.setupExtras()
	}

	// Standardize line endings.
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	// Make sure the text ends with a couple of newlines.
	text += "\n\n"

	text = c.detab(text)

	// Strip any lines consisting only of spaces and tabs.
	text = wsOnlyLineRe.Replace(text, "")

	if c.hasExtra("metadata") {
		text = c.extractMetadata(text)
	}

	text = c.preprocess(text)

	if c.safeMode != "" {
		text = c.hashHTMLSpans(text)
	}

	text = c.hashHTMLBlocks(text, true)

	if c.hasExtra("footnotes") {
		// Must do footnotes first because an unlucky footnote defn looks
		// like a link defn.
		text = c.stripFootnoteDefinitions(text)
	}
	text = c.stripLinkDefinitions(text)

	text = c.runBlockGamut(text)

	if c.hasExtra("footnotes") {
		text = c.doFootnoteMarker(text)
		text = c.addFootnotes(text)
	}

	text = c.postprocess(text)

	text = c.unescapeSpecialChars(text)

	text = c.unhashHTMLSpans(text, true, false)
	if c.safeMode != "" {
		text = strings.ReplaceAll(text, htmlRemovedText, htmlRemovedTextCompat)
	}

	doTargetBlank := c.hasExtra("target-blank-links")
	doNofollow := c.hasExtra("nofollow")
	switch {
	case doTargetBlank && doNofollow:
		text = aNofollowOrBlankLinks.Replace(text, `<\1 rel="nofollow noopener" target="_blank"\2`)
	case doTargetBlank:
		text = aNofollowOrBlankLinks.Replace(text, `<\1 rel="noopener" target="_blank"\2`)
	case doNofollow:
		text = aNofollowOrBlankLinks.Replace(text, `<\1 rel="nofollow"\2`)
	}

	if c.hasExtra("toc") && len(c.toc) > 0 {
		if optBool(c.extraOpts("header-ids"), "mixed", false) {
			// The TOC can only be out of order if mixed headers are enabled.
			final := text
			sort.SliceStable(c.toc, func(i, j int) bool {
				return c.tocSortKey(final, c.toc[i]) < c.tocSortKey(final, c.toc[j])
			})
		}
		c.tocHTML = calculateTOCHTML(c.toc)

		if c.cli || (c.extras["toc"] != nil && optBool(c.extraOpts("toc"), "prepend", false)) {
			text = c.tocHTML + "\n" + text
		}
	}

	text += "\n"

	res = &Result{HTML: text}
	if c.hasExtra("toc") && len(c.toc) > 0 {
		toc := c.tocHTML
		res.TOCHTML = &toc
	}
	if c.hasExtra("metadata") {
		res.Metadata = c.metadata
	}
	return res, nil
}

// tocSortKey finds where a TOC entry's header appears in the output.
func (c *Converter) tocSortKey(text string, e tocEntry) int {
	re, err := pyre.Compile(fmt.Sprintf(`^<(h%d).*?id=(["'])%s\2.*>%s</\1>$`,
		e.level, e.id, pyre.QuoteMeta(e.name)), pyre.Multiline)
	if err != nil {
		return 0
	}
	if m := re.Find(text, 0); m != nil {
		return m.Start()
	}
	return 0
}

// parseExtraSpec splits an extra specification such as "header-ids=chapter".
func parseExtraSpec(e string) (string, any) {
	name, arg, found := strings.Cut(e, "=")
	if !found {
		return e, nil
	}
	if n, err := parsePyInt(arg); err == nil {
		return name, n
	}
	return name, arg
}

func (c *Converter) doFootnoteMarker(text string) string {
	re := pyre.MustCompile(pyre.QuoteMeta(c.footnoteMarker)+`-(.*?)(?=</a></sup>)`, 0)
	return re.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		normedID := m.Group(1)
		if _, ok := c.footnoteNumbers[normedID]; !ok {
			c.footnoteIDs = append(c.footnoteIDs, normedID)
			c.footnoteNumbers[normedID] = len(c.footnoteNumbers) + 1
		}
		return fmt.Sprint(c.footnoteNumbers[normedID])
	})
}

// postprocess is a hook called before unescaping special characters and
// unhashing raw HTML spans.
func (c *Converter) postprocess(text string) string {
	return c.markStage(stagePostprocess, text, func(t string) string { return t })
}

// preprocess is a hook called after basic formatting of the Markdown but
// before extras, safe mode and the rest of the conversion.
func (c *Converter) preprocess(text string) string {
	return c.markStage(stagePreprocess, text, func(t string) string { return t })
}

func (c *Converter) detabLine(line string) string {
	if !strings.Contains(line, "\t") {
		return line
	}
	chunk1, chunk2, _ := strings.Cut(line, "\t")
	chunk1 += strings.Repeat(" ", c.tabWidth-runeLen(chunk1)%c.tabWidth)
	return c.detabLine(chunk1 + chunk2)
}

// detab converts tabs to spaces line by line.
func (c *Converter) detab(text string) string {
	if !strings.Contains(text, "\t") {
		return text
	}
	lines := pySplitLines(text, false)
	for i, line := range lines {
		lines[i] = c.detabLine(line)
	}
	return strings.Join(lines, "\n")
}

func (c *Converter) outdent(text string) string {
	return c.outdentRe.Replace(text, "")
}

// hashSpan hashes text and remembers it so it is restored at the end of the
// conversion. When table is non-nil the hash is stored there instead.
func (c *Converter) hashSpan(text string, table *ordMap) string {
	key := hashText(text)
	if table != nil {
		table.Set(key, text)
	} else {
		c.htmlSpans.Set(key, text)
	}
	return key
}

// uniformOutdent removes the smallest common leading indentation from each
// non-empty line and returns that indent along with the outdented text.
func uniformOutdent(text string, minOutdent, maxOutdent *string) (string, string) {
	lines := pySplitLines(text, false)
	withEnds := pySplitLines(text, true)
	whitespace := make([]string, len(lines))
	hasWS := make([]bool, len(lines))
	var notEmpty []string
	for i, line := range lines {
		if line == "" {
			continue
		}
		ws := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		whitespace[i] = ws
		hasWS[i] = true
		notEmpty = append(notEmpty, ws)
	}
	if len(notEmpty) == 0 {
		return "", text
	}
	outdent := notEmpty[0]
	for _, ws := range notEmpty[1:] {
		if ws < outdent {
			outdent = ws
		}
	}
	if minOutdent != nil {
		found := false
		var best string
		for _, ws := range notEmpty {
			if ws >= *minOutdent && (!found || ws < best) {
				best, found = ws, true
			}
		}
		if found {
			outdent = best
		} else {
			outdent = *minOutdent
		}
	}
	if maxOutdent != nil && *maxOutdent < outdent {
		outdent = *maxOutdent
	}

	var sb strings.Builder
	for i, line := range withEnds {
		switch {
		case strings.HasPrefix(line, outdent):
			sb.WriteString(strings.Replace(line, outdent, "", 1))
		case i < len(hasWS) && hasWS[i] && whitespace[i] < outdent:
			sb.WriteString(strings.Replace(line, whitespace[i], "", 1))
		default:
			sb.WriteString(line)
		}
	}
	return outdent, sb.String()
}

// uniformIndent indents every line of text by a fixed amount.
func uniformIndent(text, indent string, includeEmptyLines, indentEmptyLines bool) string {
	var sb strings.Builder
	for _, line := range pySplitLines(text, true) {
		switch {
		case pyStrip(line) != "" || indentEmptyLines:
			sb.WriteString(indent + line)
		case includeEmptyLines:
			sb.WriteString(line)
		}
	}
	return sb.String()
}

// matchOverlapsSubstr reports whether a match overlaps an instance of substr.
func matchOverlapsSubstr(text string, start, end int, substr string) bool {
	re := pyre.MustCompile(pyre.QuoteMeta(substr), 0)
	for _, inst := range re.FindAll(text) {
		if inst.Start() <= start && start <= inst.End() {
			return true
		}
		if inst.Start() <= end && end <= inst.End() {
			return true
		}
	}
	return false
}
