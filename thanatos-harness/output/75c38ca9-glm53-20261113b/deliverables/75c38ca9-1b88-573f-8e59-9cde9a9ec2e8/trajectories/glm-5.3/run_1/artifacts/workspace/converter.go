package markdown2

// The core markdown converter, a port of markdown2.Markdown.

import (
	"fmt"
	"strings"
)

// DefaultTabWidth is markdown2.DEFAULT_TAB_WIDTH.
const DefaultTabWidth = 4

// stage mirrors markdown2.Stage.
type stage int

const (
	stagePreprocess stage = iota + 1
	stageHashHTML
	stageLinkDefs

	stageBlockGamut
	stageHeaders
	stageLists
	stageCodeBlocks
	stageBlockQuotes
	stageParagraphs

	stageSpanGamut
	stageCodeSpans
	stageEscapeSpecial
	stageLinks
	stageItalicAndBold

	stagePostprocess
	stageUnhashHTML
)

// raiseError carries a conversion error up to Convert, mirroring a Python
// exception. Only conversion errors travel this way.
type raiseError struct{ err error }

func raise(err error) {
	panic(&raiseError{err})
}

// mdErrorf raises a MarkdownError with the given (already formatted) text.
func mdRaise(msg string) {
	panic(&raiseError{err: &MarkdownError{msg: msg}})
}

// converter is the Go form of markdown2.Markdown: it holds the options for a
// series of conversions plus the state carried between them.
type converter struct {
	emptyElementSuffix string
	tabWidth           int
	tab                string
	safeMode           string

	extras         map[string]any // extra name -> argument
	instanceExtras map[string]any
	extraClasses   map[string]extra

	urls       *orderedStrMap
	titles     *orderedStrMap
	htmlBlocks *orderedStrMap
	htmlSpans  *orderedStrMap

	htmlRemovedText       string
	htmlRemovedTextCompat string

	escapeTable *orderedStrMap
	codeTable   *orderedStrMap

	linkPatterns         []linkPattern
	footnoteTitle        string
	footnoteReturnSymbol string
	footnotes            *orderedStrMap // footnote id -> text
	footnoteIDs          []string
	footnoteNumbers      map[string]int
	footnoteMarker       string
	useFileVars          bool
	cli                  bool

	toc               []tocEntry
	tocHTML           string
	tocDepth          int
	countFromHeaderID map[string]int
	headerIDsSeen     map[string]bool
	metadata          map[string]any
	metadataIsSet     bool

	listLevel             int
	lastLiEndswithTwoEols bool

	stage stage
	order float64

	iab            *gfmProcessor
	cfIabProcessor *gfmProcessor

	outdentRe *pyRegexp

	// options captured for repeated conversions
	html4tags bool
}

// linkPattern is one user-supplied link pattern: a Python regular expression
// plus a replacement (a template or a function).
type linkPattern struct {
	re   *pyRegexp
	repl func(*pyMatch) string
}

// ---------------------------------------------------------------- construction

// newConverter builds a converter, converting any raise inside into an error
// the way Python's constructor turns an exception into a traceback.
func newConverter(opts Options) (c *converter, err error) {
	defer func() {
		if r := recover(); r != nil {
			if re, ok := r.(*raiseError); ok {
				c = nil
				err = re.err
				return
			}
			panic(r)
		}
	}()
	return newConverterImpl(opts)
}

func newConverterImpl(opts Options) (*converter, error) {
	c := &converter{
		htmlRemovedText:       "{(#HTML#)}",
		htmlRemovedTextCompat: "[HTML_REMOVED]",
		urls:                  newOrderedStrMap(),
		titles:                newOrderedStrMap(),
		htmlBlocks:            newOrderedStrMap(),
		htmlSpans:             newOrderedStrMap(),
		escapeTable:           gEscapeTable.clone(),
		codeTable:             newOrderedStrMap(),
		extras:                map[string]any{},
		html4tags:             opts.HTML4Tags,
	}

	if opts.HTML4Tags {
		c.emptyElementSuffix = ">"
	} else {
		c.emptyElementSuffix = " />"
	}
	tabWidth := opts.TabWidth
	if tabWidth == 0 {
		tabWidth = DefaultTabWidth
	}
	c.tabWidth = tabWidth
	c.tab = strings.Repeat(" ", tabWidth)

	switch sm := opts.SafeMode; sm {
	case "":
		c.safeMode = ""
	case "true", "True":
		// For compatibility with earlier markdown2.py and with markdown.py's
		// safe_mode being a boolean, True means "replace".
		c.safeMode = "replace"
	case "replace", "escape":
		c.safeMode = sm
	default:
		// The original accepts any value and fails during conversion, when
		// sanitising. Python's repr of the string is used in the message.
		c.safeMode = sm
	}

	// Massage and build the "extras" info.
	for k, v := range opts.Extras {
		c.extras[k] = v
	}

	if err := c.setupTOC(); err != nil {
		return nil, err
	}
	if err := c.normalizeHeaderIDs(); err != nil {
		return nil, err
	}

	if _, ok := c.extras["break-on-newline"]; ok {
		// `break-on-newline` is an alias for the breaks extra's `on_newline`
		// option. Normalise to a dict before setting the option.
		br, isMap := asMap(c.extras["breaks"])
		if !isMap {
			br = map[string]any{}
		} else {
			br = copyMap(br)
		}
		br["on_newline"] = true
		c.extras["breaks"] = br
	}

	if _, ok := c.extras["link-patterns"]; ok {
		// allow link patterns via extras dict without kwarg explicitly set
		if opts.LinkPatterns != nil {
			c.linkPatterns = convertLinkPatterns(opts.LinkPatterns)
		} else if lp, ok2 := c.extras["link-patterns"]; ok2 && lp != nil {
			// already-converted link patterns can be passed via the extras
			// dict (Python allows the same).
			switch v := lp.(type) {
			case []linkPattern:
				c.linkPatterns = v
			}
		}
		if c.linkPatterns == nil {
			return nil, &MarkdownError{msg: "If the 'link-patterns' extra is used, an argument for 'link_patterns' is required"}
		}
	}

	c.instanceExtras = copyMap(c.extras)

	if len(opts.LinkPatterns) > 0 && c.linkPatterns == nil {
		c.linkPatterns = convertLinkPatterns(opts.LinkPatterns)
	}

	c.footnoteTitle = opts.FootnoteTitle
	c.footnoteReturnSymbol = opts.FootnoteReturnSymbol
	c.useFileVars = opts.UseFileVars
	c.outdentRe = mustCompileFlags(fmt.Sprintf(`^(\t|[ ]{1,%d})`, tabWidth), pyM)
	c.cli = opts.CLI

	if _, ok := c.extras["smarty-pants"]; ok {
		c.escapeTable.set(`"`, hashText(`"`))
		c.escapeTable.set("'", hashText("'"))
	}

	if err := c.setupExtras(); err != nil {
		return nil, err
	}
	return c, nil
}

// asMap returns v as a map if it is one.
func asMap(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

// extraOptsMap mirrors the original's attribute access on an extra's options:
// None becomes an empty dict, a dict is used as-is, and anything else would
// raise an AttributeError the moment the extra reads a setting.
func extraOptsMap(opts any) map[string]any {
	if opts == nil {
		return nil
	}
	if m, ok := asMap(opts); ok {
		return m
	}
	raise(fmt.Errorf("'%s' object has no attribute 'get'", pythonTypeName(opts)))
	return nil
}

// pythonTypeName returns the type name the original would print in an
// AttributeError message.
func pythonTypeName(v any) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case string:
		return "str"
	case float64, int, int64:
		return "int"
	case []any:
		return "list"
	case map[string]any:
		return "dict"
	}
	return fmt.Sprintf("%T", v)
}

func copyMap(m map[string]any) map[string]any {
	c := make(map[string]any, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

// convertLinkPatterns turns public LinkPattern values into the internal
// representation.
func convertLinkPatterns(pats []LinkPattern) []linkPattern {
	out := make([]linkPattern, 0, len(pats))
	for _, p := range pats {
		re, err := regexFromEncodedPattern(p.Pattern)
		if err != nil {
			// Python would have failed when compiling; the pattern string was
			// validated by the caller in the CLI case. Errors here surface at
			// conversion time.
			continue
		}
		tmpl := p.Href
		out = append(out, linkPattern{re: re, repl: func(m *pyMatch) string {
			return string(m.expand(tmpl))
		}})
	}
	return out
}

// setupTOC mirrors Markdown._setup_toc.
func (c *converter) setupTOC() error {
	if v, ok := c.extras["toc"]; ok {
		if _, ok := c.extras["header-ids"]; !ok {
			c.extras["header-ids"] = nil // "toc" implies "header-ids"
		}
		depth := 6
		if v != nil {
			// Python calls .get('depth', 6) on the value, which raises for
			// anything that is not None or a dict.
			m := extraOptsMap(v)
			if d, ok := numAsInt(m["depth"]); ok {
				depth = d
			}
		}
		c.tocDepth = depth
	}
	return nil
}

// normalizeHeaderIDs mirrors Markdown._normalize_header_ids.
func (c *converter) normalizeHeaderIDs() error {
	if v, ok := c.extras["header-ids"]; ok {
		if _, isMap := asMap(v); !isMap {
			c.extras["header-ids"] = map[string]any{
				"mixed":       false,
				"prefix":      v,
				"reset-count": true,
			}
		}
	}
	return nil
}

// numAsInt extracts an integer from a JSON-decoded number value.
func numAsInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	}
	return 0, false
}

// reset mirrors Markdown.reset.
func (c *converter) reset() {
	c.urls = newOrderedStrMap()
	c.titles = newOrderedStrMap()
	c.htmlBlocks = newOrderedStrMap()
	c.htmlSpans = newOrderedStrMap()
	c.listLevel = 0
	c.extras = copyMap(c.instanceExtras)
	c.setupExtras()
	c.toc = nil
}

// setupExtras mirrors Markdown._setup_extras.
func (c *converter) setupExtras() error {
	if err := c.setupTOC(); err != nil {
		return err
	}
	if err := c.normalizeHeaderIDs(); err != nil {
		return err
	}
	if _, ok := c.extras["footnotes"]; ok {
		c.footnotes = newOrderedStrMap()
		c.footnoteIDs = nil
		c.footnoteNumbers = map[string]int{}
		c.footnoteMarker = hashText("<<footnote>>")
	}
	if _, ok := c.extras["header-ids"]; ok {
		resetCount := false
		if m, ok := asMap(c.extras["header-ids"]); ok {
			if rc, ok := m["reset-count"]; ok {
				if b, ok := rc.(bool); ok {
					resetCount = b
				}
			}
		}
		if c.countFromHeaderID == nil || resetCount {
			c.countFromHeaderID = map[string]int{}
		}
		if c.headerIDsSeen == nil || resetCount {
			c.headerIDsSeen = map[string]bool{}
		}
	}
	if _, ok := c.extras["metadata"]; ok {
		c.metadata = map[string]any{}
		c.metadataIsSet = true
	} else {
		c.metadata = nil
		c.metadataIsSet = false
	}

	c.extraClasses = map[string]extra{}
	for _, e := range extraRegistry {
		if _, ok := c.extras[e.name]; !ok {
			continue
		}
		inst := e.newFn(c, c.extras[e.name])
		c.extraClasses[e.name] = inst
	}
	return nil
}

// ---------------------------------------------------------------- conversion

var wsOnlyLineRe = mustCompileFlags(`^[ \t]+$`, pyM)

// convert implements Markdown.convert.
func (c *converter) convert(text string) (result *Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			if re, ok := r.(*raiseError); ok {
				result = nil
				err = re.err
				return
			}
			panic(r)
		}
	}()

	// Clear the global hashes.
	c.reset()

	if c.useFileVars {
		// Look for emacs-style file variable hints.
		text = string(emacsOnelinerVarsPat.sub([]rune(text), func(m *pyMatch) []rune {
			return []rune(emacsVarsOnelinerSub(m))
		}))
		emacsVars := getEmacsVars(text)
		if ev, ok := emacsVars["markdown-extras"]; ok {
			for _, e := range pySplitRunes([]rune(ev), mustCompile(`[ ,]+`), -1) {
				if strings.Contains(string(e), "=") {
					parts := strings.SplitN(string(e), "=", 2)
					ename, earg := parts[0], any(parts[1])
					if n, err := parseInt(earg.(string)); err == nil {
						earg = n
					}
					c.extras[ename] = earg
				} else {
					c.extras[string(e)] = nil
				}
			}
		}
		c.setupExtras()
	}

	// Standardize line endings:
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	// Make sure $text ends with a couple of newlines:
	text += "\n\n"

	// Convert all tabs to spaces.
	text = c.detab(text)

	// Strip any lines consisting only of spaces and tabs.
	text = string(wsOnlyLineRe.subStr([]rune(text), ""))

	// strip metadata from head and extract
	if _, ok := c.extras["metadata"]; ok {
		text = c.extractMetadata(text)
	}

	text = c.markStage(stagePreprocess, func(s string) string { return s }, text)

	if c.safeMode != "" {
		text = c.hashHTMLSpans(text)
	}

	// Turn block-level HTML blocks into hash entries
	text = c.hashHTMLBlocks(text, true)

	// Strip link definitions, store in hashes.
	if _, ok := c.extras["footnotes"]; ok {
		// Must do footnotes first because an unlucky footnote defn
		// looks like a link defn:
		//   [^4]: this "looks like a link defn"
		text = c.stripFootnoteDefinitions(text)
	}
	text = c.stripLinkDefinitions(text)

	text = c.runBlockGamut(text)

	if _, ok := c.extras["footnotes"]; ok {
		text = c.doFootnoteMarker(text)
		text = c.addFootnotes(text)
	}

	text = c.markStage(stagePostprocess, func(s string) string { return s }, text)

	text = c.unescapeSpecialChars(text)

	text = c.unhashHTMLSpans(text, true, false)
	if c.safeMode != "" {
		// return the removed text warning to its markdown.py compatible form
		text = strings.ReplaceAll(text, c.htmlRemovedText, c.htmlRemovedTextCompat)
	}

	doTargetBlankLinks := hasKey(c.extras, "target-blank-links")
	doNofollowLinks := hasKey(c.extras, "nofollow")

	if doTargetBlankLinks && doNofollowLinks {
		text = string(anofollowOrBlankLinksRe.subStr([]rune(text), `<\1 rel="nofollow noopener" target="_blank"\2`))
	} else if doTargetBlankLinks {
		text = string(anofollowOrBlankLinksRe.subStr([]rune(text), `<\1 rel="noopener" target="_blank"\2`))
	} else if doNofollowLinks {
		text = string(anofollowOrBlankLinksRe.subStr([]rune(text), `<\1 rel="nofollow"\2`))
	}

	if _, ok := c.extras["toc"]; ok && len(c.toc) > 0 {
		if m, ok := asMap(c.extras["header-ids"]); ok && truthy(m["mixed"]) {
			// TOC will only be out of order if mixed headers is enabled
			c.sortTOCByText(text)
		}
		c.tocHTML = calculateTOCHTML(c.toc)

		// Prepend toc html to output
		prepend := c.cli
		if !c.cli {
			if m, ok := asMap(c.extras["toc"]); ok && m != nil {
				if p, ok := m["prepend"].(bool); ok {
					prepend = p
				}
			}
		}
		if prepend {
			text = c.tocHTML + "\n" + text
		}
	}

	text += "\n"

	rv := &Result{HTML: text}

	if _, ok := c.extras["toc"]; ok && len(c.toc) > 0 {
		toc := c.tocHTML
		rv.TOCHTML = &toc
	}

	if _, ok := c.extras["metadata"]; ok {
		rv.Metadata = c.metadata
	}
	return rv, nil
}

func hasKey(m map[string]any, k string) bool {
	_, ok := m[k]
	return ok
}

// truthy interprets an extras value as a Python truth value.
func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case float64:
		return t != 0
	case int:
		return t != 0
	case string:
		return t != ""
	case []any:
		return len(t) > 0
	case map[string]any:
		return len(t) > 0
	}
	return true
}

// sortTOCByText sorts the TOC by order of appearance in the output text.
func (c *converter) sortTOCByText(text string) {
	type entrySort struct {
		e   tocEntry
		pos int
	}
	rs := []rune(text)
	entries := make([]entrySort, len(c.toc))
	pats := make(map[int]*pyRegexp)
	for i, e := range c.toc {
		pat, err := pyCompile(fmt.Sprintf(`^<(h%d).*?id=(["\'])%s\2.*>%s</\1>$`,
			e.level, e.id, pyQuoteLiteral(e.name)), pyM)
		if err != nil {
			pats[i] = nil
		} else {
			pats[i] = pat
		}
		entries[i] = entrySort{e: e, pos: 0}
	}
	for i := range entries {
		if pats[i] == nil {
			continue
		}
		if m := pats[i].search(rs, 0); m != nil {
			entries[i].pos = m.start
		}
	}
	// stable sort by position
	for i := 1; i < len(entries); i++ {
		for j := i; j > 0 && entries[j].pos < entries[j-1].pos; j-- {
			entries[j], entries[j-1] = entries[j-1], entries[j]
		}
	}
	c.toc = make([]tocEntry, len(entries))
	for i := range entries {
		c.toc[i] = entries[i].e
	}
}

// markStage runs the extras scheduled before and after a stage, mirroring
// markdown2.mark_stage.
func (c *converter) markStage(st stage, fn func(string) string, text string) string {
	c.stage = st
	c.order = float64(st) - 0.5

	if eo, ok := execOrder[st]; ok {
		for _, k := range eo.before {
			if e, ok := c.extraClasses[k]; ok {
				if e.test(text) {
					text = e.run(text)
				}
			}
		}
	}

	c.order = float64(st)
	text = fn(text)
	c.order = float64(st) + 0.5

	if eo, ok := execOrder[st]; ok {
		for _, k := range eo.after {
			if e, ok := c.extraClasses[k]; ok {
				if e.test(text) {
					text = e.run(text)
				}
			}
		}
	}
	return text
}

// ---------------------------------------------------------------- metadata

var (
	metaDataPattern = mustCompileFlags(`^(?:---[\ \t]*\n)?(  # optional opening fence
            (?:
                [ \t]*[^\s:\r\n][^:\r\n]*:(?:\n+[ \t]+.*)+  # indented lists
            )|(?:
                [ \t]*[^\s:\r\n][^:\r\n]*:\s+>(?:\n+[ \t]+.*)+  # multiline long descriptions
            )|(?:
                [ \t]*[^\s:\r\n][^:\r\n]*:[^\n]*\n?  # simple key:value pair, leading spaces allowed
            )
        )(?:---[\ \t]*\n)?  # optional closing fence
        `, pyM|pyX)
	keyValListPat    = mustCompileFlags(`^-[ \t]*([^\n]*)(?:\n((?:[ \t]+[^\n]+\n?)+))?`, pyM)
	keyValDictPat    = mustCompileFlags(`^([^:\n]+)[ \t]*:[ \t]*([^\n]*)(?:((?:\n[ \t]+[^\n]+)+))?`, pyM)
	metaDataFencePat = mustCompileFlags(`^---[\ \t]*\n`, pyM)
	metaDataNewline  = mustCompileFlags(`^\n`, pyM)
)

// extractMetadata mirrors Markdown._extract_metadata.
func (c *converter) extractMetadata(text string) string {
	var metadataContent, tail string
	if strings.HasPrefix(text, "---") {
		fenceSplits := pySplitN(metaDataFencePat, text, 2)
		if len(fenceSplits) < 3 {
			// A leading '---' with no closing fence is a horizontal rule (or
			// unterminated front matter), not metadata.
			return text
		}
		metadataContent = string(fenceSplits[1])
		tail = string(fenceSplits[2])
	} else {
		metadataSplit := pySplitN(metaDataNewline, text, 1)
		metadataContent = string(metadataSplit[0])
		// There is no blank line to split on when the whole document is a
		// single block, so there is no document body after the metadata.
		if len(metadataSplit) > 1 {
			tail = string(metadataSplit[1])
		}
	}

	// _meta_data_pattern only has one capturing group
	matches := metaDataPattern.findAll([]rune(metadataContent), 0)
	if len(matches) == 0 {
		return text
	}
	var matchStrs []string
	for _, m := range matches {
		matchStrs = append(matchStrs, string(m.groupRunes(1)))
	}

	for _, item := range matchStrs {
		// item is like "key: value\n"
		parts := strings.SplitN(item, ":", 2)
		k := parts[0]
		v := parts[1]

		switch {
		case strings.HasPrefix(v, " >\n"):
			// Multiline value
			c.metadata[pyTrimSpace(k)] = pyTrimSpace(dedent(v[3:], 8, false))
		case v == "\n":
			// Empty value
			c.metadata[pyTrimSpace(k)] = ""
		case v == "":
			// Like the original, indexing into the empty value fails.
			raise(errPyIndex)
		case strings.HasPrefix(v, "\n"):
			// Structured value
			c.metadata[pyTrimSpace(k)] = parseStructuredValue(v, v)
		default:
			// Simple value
			c.metadata[pyTrimSpace(k)] = pyTrimSpace(v)
		}
	}
	return tail
}

// errPyIndex mirrors the IndexError the original raises for an empty metadata
// value.
var errPyIndex = fmt.Errorf("string index out of range")

// pyTrimSpace is Python's str.strip().
func pyTrimSpace(s string) string {
	return string(pyStrip([]rune(s), ""))
}

// pySplitN splits text on matches of re (like Python re.split with maxsplit).
func pySplitN(re *pyRegexp, text string, maxsplit int) [][]rune {
	return re.split([]rune(text), maxsplit)
}

// pySplitRunes splits runes on matches of re.
func pySplitRunes(rs []rune, re *pyRegexp, maxsplit int) [][]rune {
	return re.split(rs, maxsplit)
}

// parseInt parses a Python int literal (decimal, with optional sign).
func parseInt(s string) (float64, error) {
	rs := []rune(pyStrip([]rune(s), " \t\n\r\v\f"))
	if len(rs) == 0 {
		return 0, fmt.Errorf("invalid literal for int() with base 10")
	}
	start := 0
	if rs[0] == '+' || rs[0] == '-' {
		start = 1
	}
	if start >= len(rs) {
		return 0, fmt.Errorf("invalid literal for int() with base 10: %s", s)
	}
	v := 0.0
	for _, r := range rs[start:] {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid literal for int() with base 10: %s", s)
		}
		v = v*10 + float64(r-'0')
	}
	for i := 0; i < start; i++ {
		if rs[i] == '-' {
			v = -v
		}
	}
	return v, nil
}

// parseStructuredValue mirrors the nested parse_structured_value function.
// The original's inner function references the enclosing loop variable v for
// its "replace the leading whitespace" trick, so that value is threaded
// through the recursion here.
func parseStructuredValue(value, outerV string) any {
	valueRunes := []rune(value)
	vsL := pyLStrip(valueRunes, "")
	n := len(valueRunes) - len(vsL) // leading whitespace run of value
	vr := []rune(outerV)
	if n > len(vr) {
		n = len(vr)
	}
	old := string(vr[:n])
	var out []rune
	if old == "" {
		// str.replace with an empty pattern inserts between every character
		// (and at both ends), like Python.
		out = []rune("\n")
		for _, r := range valueRunes {
			out = append(out, r, '\n')
		}
	} else {
		out = replaceRunes(valueRunes, []rune(old), []rune("\n"))
	}
	vsRunes := out
	if len(vsRunes) > 0 {
		vsRunes = vsRunes[1:]
	}
	vs := string(vsRunes)

	// List
	if strings.HasPrefix(vs, "-") {
		r := []any{}
		for _, m := range keyValListPat.findAll([]rune(vs), 0) {
			val := m.groupStr(1)
			block := m.groupStr(2)
			if val != "" && block == "" {
				r = append(r, pyTrimSpace(val))
			} else if val == ">" && block != "" {
				r = append(r, pyTrimSpace(block))
			} else if val == "" && block != "" {
				r = append(r, parseStructuredValue(block, outerV))
			}
		}
		return r
	}

	// Dict
	outMap := map[string]any{}
	for _, m := range keyValDictPat.findAll([]rune(vs), 0) {
		key := pyTrimSpace(m.groupStr(1))
		val := m.groupStr(2)
		if val != "" {
			outMap[key] = pyTrimSpace(val)
		} else {
			outMap[key] = parseStructuredValue(m.groupStr(3), outerV)
		}
	}
	return outMap
}

// ---------------------------------------------------------------- emacs vars

var emacsOnelinerVarsPat = mustCompileFlags(`((?:<!--)?\s*-\*-)\s*(?:(\S[^\r\n]*?)([\r\n]\s*)?)?(-\*-\s*(?:-->)?)`, pyU)
var emacsLocalVarsPat = mustCompileFlags(`^
        (?P<prefix>(?:[^\r\n|\n|\r])*?)
        [\ \t]*Local\ Variables:[\ \t]*
        (?P<suffix>.*?)(?:\r\n|\n|\r)
        (?P<content>.*?\1End:)
        `, pyI|pyM|pyS|pyX)

// emacsVarsOnelinerSub mirrors Markdown._emacs_vars_oneliner_sub.
func emacsVarsOnelinerSub(m *pyMatch) string {
	g1 := m.groupStr(1)
	g4 := m.groupStr(4)
	if strings.TrimSpace(g1) == "-*-" && strings.TrimSpace(g4) == "-*-" {
		leadWS := findallFirst(`^\s*`, g1)
		tailWS := findallFirst(`\s*$`, g4)
		return fmt.Sprintf("%s<!-- %s %s %s -->%s", leadWS, "-*-", strings.TrimSpace(m.groupStr(2)), "-*-", tailWS)
	}
	return m.subtext()
}

func findallFirst(pat, s string) string {
	// Python's re.findall returns all non-overlapping matches; the callers
	// only use the first one, so a leftmost search is equivalent.
	re := mustCompile(pat)
	m := re.search([]rune(s), 0)
	if m == nil {
		return ""
	}
	return m.groupStr(0)
}

// getEmacsVars mirrors Markdown._get_emacs_vars.
func getEmacsVars(text string) map[string]string {
	emacsVars := map[string]string{}
	const SIZE = 1 << 13 // 8kB

	textRunes := []rune(text)

	// Search near the start for a '-*-'-style one-liner of variables.
	head := textRunes
	if len(head) > SIZE {
		head = head[:SIZE]
	}
	if strings.Contains(string(head), "-*-") {
		m := emacsOnelinerVarsPat.search(head, 0)
		if m != nil {
			emacsVarsStr := m.groupStr(2)
			var emacsVarStrs []string
			for _, s := range strings.Split(emacsVarsStr, ";") {
				s = pyTrimSpace(s)
				if s != "" {
					emacsVarStrs = append(emacsVarStrs, s)
				}
			}
			if len(emacsVarStrs) == 1 && !strings.Contains(emacsVarStrs[0], ":") {
				// While not in the spec, this form is allowed by emacs:
				//   -*- Tcl -*-
				emacsVars["mode"] = pyTrimSpace(emacsVarStrs[0])
			} else {
				for _, emacsVarStr := range emacsVarStrs {
					parts := strings.SplitN(emacsVarStr, ":", 2)
					if len(parts) != 2 {
						continue
					}
					variable := pyTrimSpace(parts[0])
					value := pyTrimSpace(parts[1])
					// Lowercase the variable name because Emacs allows "Mode"
					// or "mode" or "MoDe", etc.
					emacsVars[pyLowerString(variable)] = value
				}
			}
		}
	}

	tail := textRunes
	if len(tail) > SIZE {
		tail = tail[len(tail)-SIZE:]
	}
	if strings.Contains(string(tail), "Local Variables") {
		m := emacsLocalVarsPat.search(tail, 0)
		if m != nil {
			prefix := string(m.groupByName("prefix"))
			suffix := string(m.groupByName("suffix"))
			content := string(m.groupByName("content"))
			lines := pySplitLines([]rune(content), false)

			// Validate the Local Variables block: proper prefix and suffix
			// usage.
			valid := true
			for i, line := range lines {
				if !strings.HasPrefix(string(line), prefix) {
					valid = false
					break
				}
				// Don't validate suffix on last line. Emacs doesn't care,
				// neither should we.
				if i != len(lines)-1 && !strings.HasSuffix(string(line), suffix) {
					valid = false
					break
				}
			}
			if valid {
				// Parse out one emacs var per line.
				continuedFor := ""
				for _, lineR := range lines[:len(lines)-1] { // no var on the last line ("PREFIX End:")
					line := string(lineR)
					if prefix != "" {
						line = line[len(prefix):]
					}
					if suffix != "" {
						line = line[:len(line)-len(suffix)]
					}
					line = pyTrimSpace(line)
					if continuedFor != "" {
						variable := continuedFor
						if strings.HasSuffix(line, `\`) {
							line = pyRTrimSpace(line[:len(line)-1])
						} else {
							continuedFor = ""
						}
						emacsVars[variable] += " " + line
					} else {
						parts := strings.SplitN(line, ":", 2)
						if len(parts) != 2 {
							continue
						}
						variable := parts[0]
						value := pyTrimSpace(parts[1])
						if strings.HasSuffix(value, `\`) {
							value = pyRTrimSpace(value[:len(value)-1])
							continuedFor = variable
						} else {
							continuedFor = ""
						}
						emacsVars[variable] = value
					}
				}
			}
		}
	}

	// Unquote values.
	for k, val := range emacsVars {
		if len(val) > 1 && ((strings.HasPrefix(val, `"`) && strings.HasSuffix(val, `"`)) ||
			(strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'"))) {
			emacsVars[k] = val[1 : len(val)-1]
		}
	}
	return emacsVars
}

// pyRTrimSpace is Python's str.rstrip().
func pyRTrimSpace(s string) string {
	return string(pyRStrip([]rune(s), ""))
}

// ---------------------------------------------------------------- detab

// detabLine mirrors Markdown._detab_line.
func (c *converter) detabLine(line string) string {
	for strings.Contains(line, "\t") {
		i := strings.Index(line, "\t")
		chunk1 := line[:i]
		chunk2 := line[i+1:]
		chunk1 += strings.Repeat(" ", c.tabWidth-len(chunk1)%c.tabWidth)
		line = chunk1 + chunk2
	}
	return line
}

// detab mirrors Markdown._detab.
func (c *converter) detab(text string) string {
	if !strings.Contains(text, "\t") {
		return text
	}
	var out []string
	for _, line := range pySplitLines([]rune(text), false) {
		out = append(out, c.detabLine(string(line)))
	}
	return strings.Join(out, "\n")
}
