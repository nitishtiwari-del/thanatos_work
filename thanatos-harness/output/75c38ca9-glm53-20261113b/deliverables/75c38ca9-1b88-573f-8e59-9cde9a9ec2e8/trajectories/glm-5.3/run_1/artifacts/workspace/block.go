package markdown2

// Block-level processing: HTML block hashing, the block gamut (headers,
// rules, lists, code blocks, block quotes, paragraphs) and link/footnote
// definition stripping.

import (
	"fmt"
	"strings"
)

var (
	voidTags   = `area|base|br|col|embed|hr|img|input|link|meta|param|source|track|wbr`
	html5Tags  = `|address|article|aside|canvas|figcaption|figure|footer|header|main|nav|section|video`
	blockTagsA = `blockquote|body|dd|del|div|dl|dt|fieldset|form|h[1-6]|head|hr|html|iframe|ins|li|math|noscript|ol|p|pre|script|style|table|tfoot|ul` + html5Tags
	blockTagsB = `blockquote|div|dl|fieldset|form|h[1-6]|head|iframe|math|noscript|ol|p|pre|script|style|table|ul` + html5Tags
	spanTags   = `a|abbr|acronym|b|bdo|big|br|button|cite|code|dfn|em|i|img|input|kbd|label|map|object|output|q` +
		`|samp|script|select|small|span|strong|sub|sup|textarea|time|tt|var`
)

var (
	strictTagBlockReA = mustCompileFlags(fmt.Sprintf(`(
            ^
            <(%s)
            \b
            (.*\n)*?
            </\2>
            [ \t]*
            (?=\n+|\Z)
        )`, blockTagsA), pyX|pyM)
	liberalTagBlockRe = mustCompileFlags(fmt.Sprintf(`(
            ^
            <(%s)
            \b
            (.*\n)*?
            .*</\2>
            [ \t]*
            (?=\n+|\Z)
        )`, blockTagsB), pyX|pyM)
	htmlMarkdownAttrRe = mustCompile(`\s+markdown(?:="1"|='1'|=1)?(?![^\s/>\b])`)
	hrRe               = mustCompileFlags(`^[ ]{0,3}([-_*])[ ]{0,2}(\1[ ]{0,2}){2,}$`, pyM)
)

var voidTagsRe = mustCompile(voidTags)
var tagImbalanceRe = func(tag string) *pyRegexp {
	return mustCompile(fmt.Sprintf(`<(/)?%s\b>?`, tag))
}

var anofollowOrBlankLinksRe = mustCompileFlags(`
        <(a)
        (
            [^>]*
            href=
            ['"]?
            [^#'"]
        )
        `, pyI|pyX)

// hashHTMLBlocks mirrors Markdown._hash_html_blocks.
func (c *converter) hashHTMLBlocks(text string, raw bool) string {
	return c.markStage(stageHashHTML, func(s string) string { return c.hashHTMLBlocksInner(s, raw) }, text)
}

func (c *converter) hashHTMLBlocksInner(text string, raw bool) string {
	if !strings.Contains(text, "<") {
		return text
	}

	// First, look for nested blocks.
	text = c.strictTagBlockSub(text, blockTagsA, func(t string) string {
		return c.hashHTMLBlockSubStr(t, raw, false)
	}, false)

	// Now match more liberally, simply from `\n<tag>` to `</tag>\n`.
	text = string(liberalTagBlockRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(c.hashHTMLBlockSub(m, raw))
	}))

	// now do the same for spans that are acting like blocks
	text = c.strictTagBlockSub(text, spanTags, func(t string) string {
		return c.hashHTMLBlockSubStr(c.runSpanGamut(t), raw, false)
	}, false)

	// Special case just for <hr />.
	if strings.Contains(text, "<hr") {
		hrTagRe := hrTagReFromTabWidth(c.tabWidth)
		text = string(hrTagRe.sub([]rune(text), func(m *pyMatch) []rune {
			return []rune(c.hashHTMLBlockSub(m, raw))
		}))
	}

	// Special case for standalone HTML comments:
	if strings.Contains(text, "<!--") {
		text = c.hashHTMLComments(text, raw)
	}

	if _, ok := c.extras["xml"]; ok {
		// Treat XML processing instructions and namespaced one-liner
		// tags as if they were block HTML tags.
		xmlOnelinerRe := xmlOnelinerReFromTabWidth(c.tabWidth)
		text = string(xmlOnelinerRe.sub([]rune(text), func(m *pyMatch) []rune {
			return []rune(c.hashHTMLBlockSub(m, raw))
		}))
	}

	return text
}

// hashHTMLComments implements the standalone HTML comment special case.
func (c *converter) hashHTMLComments(text string, raw bool) string {
	start := 0
	for {
		// Delimiters for next comment block.
		startIdx := strings.Index(text[start:], "<!--")
		if startIdx < 0 {
			break
		}
		startIdx += start
		endRel := strings.Index(text[startIdx:], "-->")
		if endRel < 0 {
			break
		}
		endIdx := endRel + startIdx + 3

		// Start position for next comment block search.
		start = endIdx

		// Validate whitespace before comment.
		if startIdx != 0 {
			// - Up to `tab_width - 1` spaces before start_idx.
			for i := 0; i < c.tabWidth-1; i++ {
				if text[startIdx-1] != ' ' {
					break
				}
				startIdx--
				if startIdx == 0 {
					break
				}
			}
			// - Must be preceded by 2 newlines or hit the start of the
			//   the document.
			if startIdx == 0 {
				// pass
			} else if startIdx == 1 && text[0] == '\n' {
				startIdx = 0 // to match minute detail of Markdown.pl regex
			} else if text[startIdx-2:startIdx] == "\n\n" {
				// pass
			} else {
				return text
			}
		}

		// Validate whitespace after comment.
		// - Any number of spaces and tabs.
		for endIdx < len(text) {
			if text[endIdx] != ' ' && text[endIdx] != '\t' {
				break
			}
			endIdx++
		}
		// - Must be following by 2 newlines or hit end of text.
		if text[endIdx:minInt(endIdx+2, len(text))] != "" &&
			text[endIdx:minInt(endIdx+2, len(text))] != "\n" &&
			text[endIdx:minInt(endIdx+2, len(text))] != "\n\n" {
			continue
		}

		// Escape and hash (must match `_hash_html_block_sub`).
		html := text[startIdx:endIdx]
		if raw && c.safeMode != "" {
			html = c.sanitizeHTML(html)
		}
		key := hashText(html)
		c.htmlBlocks.set(key, html)
		text = text[:startIdx] + "\n\n" + key + "\n\n" + text[endIdx:]
		start = startIdx + len("\n\n"+key+"\n\n")
	}
	return text
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// hashHTMLBlockSubStr runs the hash block sub on a plain HTML string (used by
// markdown-in-html, which passes the block text directly).
func (c *converter) hashHTMLBlockSubStr(html string, raw bool, fromSub bool) string {
	return c.hashHTMLBlockSubImpl(html, "", raw)
}

// hashHTMLBlockSub mirrors Markdown._hash_html_block_sub.
func (c *converter) hashHTMLBlockSub(m *pyMatch, raw bool) string {
	html := m.groupStr(1)
	tag := ""
	if m.groupIsSet(2) {
		tag = m.groupStr(2)
	}
	return c.hashHTMLBlockSubImpl(html, tag, raw)
}

func (c *converter) hashHTMLBlockSubImpl(html, tag string, raw bool) string {
	if tag == "" {
		m := mustCompileFlags(`.*?<(\S).*?\s*>`, pyS).match([]rune(html), 0)
		if m != nil {
			tag = m.groupStr(1)
		}
	}

	if raw && c.safeMode != "" {
		html = c.sanitizeHTML(html)
	} else if hasKey(c.extras, "markdown-in-html") && strings.Contains(html, "markdown") {
		firstLine := html
		if i := strings.Index(html, "\n"); i >= 0 {
			firstLine = html[:i]
		}
		m := htmlMarkdownAttrRe.search([]rune(firstLine), 0)
		if m != nil {
			lines := strings.Split(html, "\n")
			// if MD is on same line as opening tag then split across two lines
			splitRe := mustCompile(fmt.Sprintf(`(.*?<%s.*markdown.*?>)`, tag))
			heads := nonEmpty(reSplitStr(splitRe, lines[0]))
			lines = append(heads, lines[1:]...)
			// if MD on same line as closing tag, split across two lines
			splitRe2 := mustCompile(fmt.Sprintf(`(\s*?</%s>.*?$)`, tag))
			last := nonEmpty(reSplitStr(splitRe2, lines[len(lines)-1]))
			lines = append(lines[:len(lines)-1], last...)
			// extract key sections of the match
			firstLine = lines[0]
			middle := strings.Join(lines[1:len(lines)-1], "\n")
			lastLine := lines[len(lines)-1]
			// remove `markdown="1"` or `markdown` attr from tag
			firstLine = firstLine[:m.start] + firstLine[m.end:]
			// hash the HTML segments to protect them
			fKey := hashText(firstLine)
			c.htmlBlocks.set(fKey, firstLine)
			lKey := hashText(lastLine)
			c.htmlBlocks.set(lKey, lastLine)
			return "\n\n" + fKey + "\n\n" + middle + "\n\n" + lKey + "\n\n"
		}
	} else if m, ok := asMap(c.extras["header-ids"]); ok && truthy(m["mixed"]) && hTagRe.match([]rune(html), 0) != nil {
		html = string(hTagRe.sub([]rune(html), func(mm *pyMatch) []rune {
			return []rune(c.hTagSub(mm))
		}))
	}
	key := hashText(html)
	c.htmlBlocks.set(key, html)
	return "\n\n" + key + "\n\n"
}

func nonEmpty(parts []string) []string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// reSplitStr splits a string on a regex, returning string parts.
func reSplitStr(re *pyRegexp, s string) []string {
	parts := re.split([]rune(s), -1)
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = string(p)
	}
	return out
}

// strictTagBlockSub mirrors Markdown._strict_tag_block_sub.
func (c *converter) strictTagBlockSub(text, htmlTagsRe string, callback func(string) string, allowIndent bool) string {
	tagCount := 0
	currentTag := htmlTagsRe
	var block []string
	var result strings.Builder

	indentArg := "0"
	if allowIndent {
		indentArg = ""
	}
	// The original rebuilds (and caches) the markup regex on every line with
	// the current tag, so a narrowed tag only ever matches that tag.
	var markupRe *pyRegexp
	markupReFor := func(tags string) *pyRegexp {
		return mustCompile(fmt.Sprintf(`^(\s{0,%s})(?:</code>(?=</pre>))?(</?(%s)\b>?)`, indentArg, tags))
	}
	markupRe = markupReFor(currentTag)

	for _, chunkRunes := range pySplitLines([]rune(text), true) {
		chunk := string(chunkRunes)
		isMarkup := markupRe.match([]rune(chunk), 0)
		block = append(block, chunk)

		if isMarkup != nil {
			g2 := isMarkup.groupStr(2)
			g3 := isMarkup.groupStr(3)
			if c.tagIsClosed(g3, chunk) || (tagCount == 0 && strings.HasPrefix(g2, "</")) {
				isMarkup = nil
			} else {
				// add up all the open/close tags possibly in the same line
				currentTag = g3
				markupRe = markupReFor(currentTag)
				tagCount += c.tagImbalance(currentTag, chunk)
			}
		} else if currentTag != htmlTagsRe && strings.Contains(chunk, currentTag) {
			// if we are looking for a specific tag then check for any opens/closes later on in the
			// line that may throw off our count
			tagCount += c.tagImbalance(currentTag, chunk)
		}

		if tagCount == 0 {
			if isMarkup != nil {
				blockStr := strings.Join(block, "")
				blockStr = pyRTrimSpace(blockStr)
				block = []string{callback(blockStr)}
			}
			currentTag = htmlTagsRe
			markupRe = markupReFor(currentTag)
			for _, b := range block {
				result.WriteString(b)
			}
			block = nil
		}
	}
	for _, b := range block {
		result.WriteString(b)
	}
	return result.String()
}

// tagIsClosed mirrors Markdown._tag_is_closed.
func (c *converter) tagIsClosed(tagName, text string) bool {
	if voidTagsRe.match([]rune(tagName), 0) != nil {
		return true
	}

	// check if number of open tags == number of close tags
	openTag := "<" + tagName
	openCount := 0
	for _, lineR := range pySplitLines([]rune(text), false) {
		line := string(lineR)
		pos := strings.Index(line, openTag)
		for pos != -1 {
			end := strings.Index(line[pos:], ">")
			if end == -1 {
				break
			}
			end += pos
			openCount++
			pos = strings.Index(line[end+1:], openTag)
			if pos != -1 {
				pos += end + 1
			}
		}
	}
	if openCount != strings.Count(text, "</"+tagName+">") {
		return false
	}

	// check that close tag position is AFTER open tag
	closeIndex := strings.Index(text, "</"+tagName)
	openIndex := strings.Index(text, "<"+tagName)
	return openIndex != -1 && closeIndex != -1 && openIndex < closeIndex
}

// tagImbalance mirrors Markdown._tag_imbalance.
func (c *converter) tagImbalance(tagName, text string) int {
	if voidTagsRe.match([]rune(tagName), 0) != nil {
		return 0
	}

	count := 0
	for _, tag := range tagImbalanceRe(tagName).findAll([]rune(text), 0) {
		if tag.groupIsSet(1) {
			count--
		} else {
			count++
		}
	}
	return count
}

// ---------------------------------------------------------------- link defs

var linkDefRe = func() *pyRegexp {
	// The tab width is fixed at compile time for the common case; the
	// converter rebuilds it when tab_width differs (see stripLinkDefinitions).
	return mustCompileFlags(`
            ^[ ]{0,3}\[(.+)\]:
              [ \t]*
              \n?
              [ \t]*
            <?(.+?)>?
              [ \t]*
            (?:
                \n?
                [ \t]*
                (?<=\s)
                ['"(]
                ([^\n]*)
                ['")]
                [ \t]*
            )?
            (?:\n+|\Z)
            `, pyX|pyM|pyU)
}()

// stripLinkDefinitions mirrors Markdown._strip_link_definitions.
func (c *converter) stripLinkDefinitions(text string) string {
	return c.markStage(stageLinkDefs, func(s string) string {
		lessThanTab := c.tabWidth - 1
		re := mustCompileFlags(fmt.Sprintf(`
            ^[ ]{0,%d}\[(.+)\]:
              [ \t]*
              \n?
              [ \t]*
            <?(.+?)>?
              [ \t]*
            (?:
                \n?
                [ \t]*
                (?<=\s)
                ['"(]
                ([^\n]*)
                ['")]
                [ \t]*
            )?
            (?:\n+|\Z)
            `, lessThanTab), pyX|pyM|pyU)
		return string(re.sub([]rune(s), func(m *pyMatch) []rune {
			id := m.groupStr(1)
			url := m.groupStr(2)
			title := m.groupStr(3)
			key := pyLowerString(id) // Link IDs are case-insensitive
			c.urls.set(key, c.encodeAmpsAndAngles(url))
			if title != "" {
				c.titles.set(key, title)
			}
			return nil
		}))
	}, text)
}

// stripFootnoteDefinitions mirrors Markdown._strip_footnote_definitions.
func (c *converter) stripFootnoteDefinitions(text string) string {
	lessThanTab := c.tabWidth - 1
	footnoteDefRe := mustCompileFlags(fmt.Sprintf(`
            ^[ ]{0,%d}\[\^(.+)\]:
            [ \t]*
            (
              (?:\s*.*\n+)
              (?:
                (?:[ ]{%d} | \t)
                .*\n+
              )*
            )
            (?:(?=^[ ]{0,%d}\S)|\Z)
            `, lessThanTab, c.tabWidth, c.tabWidth), pyX|pyM)
	return string(footnoteDefRe.sub([]rune(text), func(m *pyMatch) []rune {
		id := m.groupStr(1)
		text := m.groupStr(2)
		text = dedent(text, 8, !strings.HasPrefix(text, "\n"))
		text = pyTrimSpace(text)
		normedID := string(nonWordRe.subStr([]rune(id), "-"))
		// Ensure footnote text ends with a couple newlines.
		c.footnotes.set(normedID, text+"\n\n")
		return nil
	}))
}

var nonWordRe = mustCompile(`\W`)

// ---------------------------------------------------------------- block gamut

// runBlockGamut mirrors Markdown._run_block_gamut.
func (c *converter) runBlockGamut(text string) string {
	return c.markStage(stageBlockGamut, c.runBlockGamutInner, text)
}

func (c *converter) runBlockGamutInner(text string) string {
	// These are all the transformations that form block-level tags.
	text = c.doHeaders(text)

	// Do Horizontal Rules.
	hr := "\n<hr" + c.emptyElementSuffix + "\n"
	text = string(hrRe.subStr([]rune(text), hr))

	text = c.doLists(text)

	text = c.doCodeBlocks(text)

	text = c.doBlockQuotes(text)

	// We already ran _HashHTMLBlocks() before, but that was to escape raw
	// HTML in the original Markdown source. This time, we're escaping the
	// markup we've just created, so that we don't wrap <p> tags around
	// block-level tags.
	text = c.hashHTMLBlocks(text, false)

	text = c.formParagraphs(text)

	return text
}

// ---------------------------------------------------------------- headers

var (
	hReBase = `
        (^(.+)[ \t]{0,99}\n(=+|-+)[ \t]*\n+)
        |
        (^(\#{1,6})
        [ \t]%s
        (.+?)
        [ \t]{0,99}
        (?<!\\)
        \#*
        \n+
        )
        `
	hRe            = mustCompileFlags(fmt.Sprintf(hReBase, `*`), pyX|pyM)
	hReTagFriendly = mustCompileFlags(fmt.Sprintf(hReBase, `+`), pyX|pyM)
	hTagRe         = mustCompileFlags(`
        ^<h([1-6])(.*)>
        (.*)
        </h\1>
    `, pyX|pyM)
)

// doHeaders mirrors Markdown._do_headers.
func (c *converter) doHeaders(text string) string {
	return c.markStage(stageHeaders, func(s string) string {
		if hasKey(c.extras, "tag-friendly") {
			return string(hReTagFriendly.sub([]rune(s), func(m *pyMatch) []rune {
				return []rune(c.hSub(m))
			}))
		}
		return string(hRe.sub([]rune(s), func(m *pyMatch) []rune {
			return []rune(c.hSub(m))
		}))
	}, text)
}

// headerIDFromText mirrors Markdown.header_id_from_text.
func (c *converter) headerIDFromText(text string, prefix string, n int) string {
	headerID := slugify(htmlUnescape(text))
	if prefix != "" {
		if _, ok := asString(prefix); ok {
			headerID = prefix + "-" + headerID
		}
	}

	baseID := headerID
	c.countFromHeaderID[baseID]++
	if len(baseID) == 0 || c.countFromHeaderID[baseID] > 1 {
		headerID = fmt.Sprintf("%s-%d", baseID, c.countFromHeaderID[baseID])
	}
	// A suffixed id may still collide with a differently-named header
	// (e.g. "# Chapter" twice yields "chapter-2", which clashes with
	// "# Chapter 2"). Keep bumping until the id is genuinely unique.
	for c.headerIDsSeen[headerID] {
		c.countFromHeaderID[baseID]++
		headerID = fmt.Sprintf("%s-%d", baseID, c.countFromHeaderID[baseID])
	}
	c.headerIDsSeen[headerID] = true

	return headerID
}

func asString(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

// headerIDExists mirrors Markdown._header_id_exists.
func (c *converter) headerIDExists(text string) bool {
	headerID := slugify(text)
	if m, ok := asMap(c.extras["header-ids"]); ok {
		if prefix, ok := asString(m["prefix"]); ok && prefix != "" {
			headerID = prefix + "-" + headerID
		}
	}
	if _, ok := c.countFromHeaderID[headerID]; ok {
		return true
	}
	for _, e := range c.toc {
		if e.id == headerID {
			return true
		}
	}
	return false
}

// tocAddEntry mirrors Markdown._toc_add_entry.
func (c *converter) tocAddEntry(level int, id, name string) {
	if level > c.tocDepth {
		return
	}
	c.toc = append(c.toc, tocEntry{level: level, id: id, name: c.unescapeSpecialChars(name)})
}

// hSub mirrors Markdown._h_sub.
func (c *converter) hSub(m *pyMatch) string {
	var n int
	var headerGroup string
	if m.groupIsSet(1) && m.groupStr(3) == "-" {
		return m.groupStr(1)
	} else if m.groupIsSet(1) {
		// Setext header
		n = map[string]int{"=": 1, "-": 2}[string([]rune(m.groupStr(3))[0])]
		headerGroup = m.groupStr(2)
	} else {
		// atx header
		n = len(m.groupStr(5))
		headerGroup = m.groupStr(6)
	}

	if v, ok := c.extras["demote-headers"]; ok && truthy(v) {
		if dh, ok := numAsInt(v); ok {
			nn := n + dh
			if nn > 6 {
				nn = 6
			}
			n = nn
		}
	}
	headerIDAttr := ""
	headerID := ""
	if _, ok := c.extras["header-ids"]; ok {
		// in safe mode, inline HTML is hashed by now. Unhash it so the
		// sanitized HTML doesn't get swapped back into the id attribute
		headerText := c.unhashHTMLSpans(headerGroup, true, false)
		var prefix string
		if mm, ok := asMap(c.extras["header-ids"]); ok {
			if p, ok := mm["prefix"]; ok {
				if ps, ok := asString(p); ok {
					prefix = ps
				}
			}
		}
		headerID = c.headerIDFromText(c.unescapeSpecialChars(headerText), prefix, n)
		if headerID != "" {
			headerIDAttr = fmt.Sprintf(` id="%s"`, headerID)
		}
	}
	html := c.runSpanGamut(headerGroup)
	if _, ok := c.extras["toc"]; ok && headerID != "" {
		c.tocAddEntry(n, headerID, html)
	}
	return fmt.Sprintf("<h%d%s>%s</h%d>\n\n", n, headerIDAttr, html, n)
}

// hTagSub mirrors Markdown._h_tag_sub.
func (c *converter) hTagSub(m *pyMatch) string {
	text := m.subtext()
	hLevel := 0
	for _, r := range m.groupStr(1) {
		if r >= '0' && r <= '9' {
			hLevel = hLevel*10 + int(r-'0')
		}
	}
	// extract id= attr from tag, trying to account for regex "misses"
	idAttr := ""
	g2 := m.groupStr(2)
	if idm := mustCompile(`.*?id="(\S+)?".*`).match([]rune(g2), 0); idm != nil {
		idAttr = idm.groupStr(1)
	}
	idAttr = pyStripChars(idAttr, "'\" ")
	hText := m.groupStr(3)

	// check if header was already processed (ie: was a markdown header rather than HTML)
	if idAttr != "" && c.headerIDExists(idAttr) {
		return text
	}

	// generate new header id if none existed
	headerID := idAttr
	if headerID == "" {
		var prefix string
		if mm, ok := asMap(c.extras["header-ids"]); ok {
			if p, ok := mm["prefix"]; ok {
				if ps, ok := asString(p); ok {
					prefix = ps
				}
			}
		}
		headerID = c.headerIDFromText(hText, prefix, hLevel)
	}
	if _, ok := c.extras["toc"]; ok {
		c.tocAddEntry(hLevel, headerID, hText)
	}
	if headerID != "" && idAttr == "" {
		// '<h[digit]' + new ID + '...'
		return text[:3] + fmt.Sprintf(` id="%s"`, headerID) + text[3:]
	}
	return text
}

func pyStripChars(s, cutset string) string {
	return string(pyStrip([]rune(s), cutset))
}

// ---------------------------------------------------------------- lists

const markerULChars = `*+-`

var (
	markerAny = `(?:[*+-]|\d+\.)`
	markerUL  = `(?:[*+-])`
	markerOL  = `(?:\d+\.)`
)

var listItemRe = func() *pyRegexp {
	return mustCompileFlags(fmt.Sprintf(`
        (\n)?
        (^[ \t]*)
        (?P<marker>%s) [ \t]+
        ((?:.*?)
        (\n{1,2}))
        (?= \n* (\Z | \2 (?P<next_marker>%s) [ \t]+))
        `, markerAny, markerAny), pyM|pyX|pyS)
}()

var taskListItemRe = mustCompileFlags(`
        (\[[\ xX]\])[ \t]+
        (.*)
    `, pyM|pyX|pyS)

// listSub mirrors Markdown._list_sub.
func (c *converter) listSub(m *pyMatch) string {
	lst := m.groupStr(1)
	lstType := "ol"
	if strings.ContainsRune(markerULChars, []rune(m.groupStr(4))[0]) {
		lstType = "ul"
	}

	lstOpts := ""
	if lstType == "ol" && m.groupStr(4) != "1." {
		// if list doesn't start at 1 then set the ol start attribute
		marker := m.groupStr(4)
		lstOpts = fmt.Sprintf(` start="%s"`, pySliceEnd(marker, -1))
	}

	lstOpts += c.htmlClassStrFromTag(lstType)

	result := c.processListItems(lst)
	if c.listLevel != 0 {
		return fmt.Sprintf("<%s%s>\n%s</%s>\n", lstType, lstOpts, result, lstType)
	}
	return fmt.Sprintf("<%s%s>\n%s</%s>\n\n", lstType, lstOpts, result, lstType)
}

// doLists mirrors Markdown._do_lists.
func (c *converter) doLists(text string) string {
	return c.markStage(stageLists, c.doListsInner, text)
}

func (c *converter) doListsInner(text string) string {
	// Form HTML ordered (numbered) and unordered (bulleted) lists.

	// Iterate over each *non-overlapping* list match.
	pos := 0
	for {
		// Find the *first* hit for either list style (ul or ol).
		type hit struct {
			start int
			m     *pyMatch
		}
		var hits []hit
		for _, markerPat := range []string{markerUL, markerOL} {
			lessThanTab := c.tabWidth - 1
			otherMarkerPat := markerUL
			if markerPat == markerUL {
				otherMarkerPat = markerOL
			}
			wholeList := fmt.Sprintf(`
                      (
                        (
                            ([ ]{0,%d})
                            (%s)
                            [ \t]+
                            (?!\ *\4\ )
                          )
                          (?:.+?)
                          (
                              \Z
                              |
                              \n{2,}
                              (?=\S)
                              (?!
                                  [ \t]*
                                  %s[ \t]+
                              )
                              |
                              \n+
                              (?=
                                  \3
                                  %s[ \t]+
                              )
                          )
                      )
                    `, lessThanTab, markerPat, markerPat, otherMarkerPat)
			var listRe *pyRegexp
			if c.listLevel != 0 { // sub-list
				listRe = mustCompileFlags("^"+wholeList, pyX|pyM|pyS)
			} else {
				listRe = mustCompileFlags(`(?:(?<=\n\n)|\A\n?)`+wholeList, pyX|pyM|pyS)
			}
			if m := listRe.search([]rune(text), pos); m != nil {
				hits = append(hits, hit{start: m.start, m: m})
			}
		}
		if len(hits) == 0 {
			break
		}
		// hits.sort()
		var chosen hit
		for i, h := range hits {
			if i == 0 || h.start < chosen.start {
				chosen = h
			}
		}
		m := chosen.m
		start, end := m.start, m.end
		rs := []rune(text)
		middle := c.listSub(m)
		text = string(rs[:start]) + middle + string(rs[end:])
		pos = start + len(middle) // start pos for next attempted match
	}
	return text
}

var lastLiEndswithTwoEols bool

// listItemSub mirrors Markdown._list_item_sub.
func (c *converter) listItemSub(m *pyMatch) string {
	item := m.groupStr(4)
	leadingLine := m.groupRunes(1)
	if leadingLine != nil || strings.Contains(item, "\n\n") || c.lastLiEndswithTwoEols {
		var outdented string
		outdented, item = c.uniformOutdent(item, " ", c.tab)
		_ = outdented
		item = c.runBlockGamut(item)
	} else {
		// Recursion for sub-lists:
		var outdented string
		outdented, item = c.uniformOutdent(item, " ", "")
		_ = outdented
		item = c.doLists(item)
		if strings.HasSuffix(item, "\n") {
			item = item[:len(item)-1]
		}
		item = c.runSpanGamut(item)
	}
	c.lastLiEndswithTwoEols = len(m.groupStr(5)) == 2

	if hasKey(c.extras, "task_list") {
		item = string(taskListItemRe.sub([]rune(item), func(mm *pyMatch) []rune {
			return []rune(c.taskListItemSub(mm))
		}))
	}

	return fmt.Sprintf("<li>%s</li>\n", item)
}

// taskListItemSub mirrors Markdown._task_list_item_sub.
func (c *converter) taskListItemSub(m *pyMatch) string {
	marker := m.groupStr(1)
	itemText := m.groupStr(2)
	if marker == "[x]" || marker == "[X]" {
		return fmt.Sprintf(`<input type="checkbox" class="task-list-item-checkbox" %sdisabled> %s`, "checked ", itemText)
	} else if marker == "[ ]" {
		return fmt.Sprintf(`<input type="checkbox" class="task-list-item-checkbox" %sdisabled> %s`, "", itemText)
	}
	return ""
}

// processListItems mirrors Markdown._process_list_items.
func (c *converter) processListItems(listStr string) string {
	// The $g_list_level global keeps track of when we're inside a list.
	c.listLevel++
	c.lastLiEndswithTwoEols = false
	// Python's rstrip('\n') keeps any trailing spaces, which the item regex
	// needs after the last marker.
	listStr = strings.TrimRight(listStr, "\n") + "\n"
	listStr = string(listItemRe.sub([]rune(listStr), func(m *pyMatch) []rune {
		return []rune(c.listItemSub(m))
	}))
	c.listLevel--
	return listStr
}

// ---------------------------------------------------------------- code blocks

// doCodeBlocks mirrors Markdown._do_code_blocks.
func (c *converter) doCodeBlocks(text string) string {
	return c.markStage(stageCodeBlocks, func(s string) string {
		codeBlockRe := mustCompileFlags(fmt.Sprintf(`
            (?:\n\n|\A\n?)
            (
              (?:
                (?:[ ]{%d} | \t)
                .*\n+
              )+
            )
            ((?=^[ ]{0,%d}\S)|\Z)
            (?!([^<]|<(/?)span)*\</code\>)
            `, c.tabWidth, c.tabWidth), pyM|pyX)
		return string(codeBlockRe.sub([]rune(s), func(m *pyMatch) []rune {
			return []rune(c.codeBlockSub(m))
		}))
	}, text)
}

// codeBlockSub mirrors Markdown._code_block_sub.
func (c *converter) codeBlockSub(m *pyMatch) string {
	codeblock := m.groupStr(1)
	codeblock = c.outdent(codeblock)
	codeblock = c.detab(codeblock)
	codeblock = pyTrimLeadingNewlines(codeblock) // trim leading newlines
	codeblock = pyRTrimSpace(codeblock)          // trim trailing whitespace (rstrip)

	preClassStr := c.htmlClassStrFromTag("pre")
	codeClassStr := c.htmlClassStrFromTag("code")

	codeblock = c.encodeCode(codeblock)

	return fmt.Sprintf("\n<pre%s><code%s>%s\n</code></pre>\n", preClassStr, codeClassStr, codeblock)
}

func pyTrimLeadingNewlines(s string) string {
	return strings.TrimLeft(s, "\n")
}

// htmlClassStrFromTag mirrors Markdown._html_class_str_from_tag.
func (c *converter) htmlClassStrFromTag(tag string) string {
	if _, ok := c.extras["html-classes"]; !ok {
		return ""
	}
	htmlClassesFromTag, isMap := asMap(c.extras["html-classes"])
	if !isMap {
		return ""
	}
	if v, ok := htmlClassesFromTag[tag]; ok {
		if cls, ok := v.(string); ok {
			return fmt.Sprintf(` class="%s"`, cls)
		}
	}
	return ""
}

// ---------------------------------------------------------------- block quotes

var (
	blockQuoteBase = `
        (
          (
            ^[ \t]*>%s[ \t]?
              .+\n
            (.+\n)*
          )+
        )
    `
	blockQuoteRe        = mustCompileFlags(fmt.Sprintf(blockQuoteBase, ``), pyM|pyX)
	blockQuoteReSpoiler = mustCompileFlags(fmt.Sprintf(blockQuoteBase, `[ \t]*?!?`), pyM|pyX)
	bqOneLevelRe        = mustCompileFlags(`^[ \t]*>[ \t]?`, pyM)
	bqOneLevelReSpoiler = mustCompileFlags(`^[ \t]*>[ \t]*?![ \t]?`, pyM)
	bqAllLinesSpoilers  = mustCompileFlags(`\A(?:^[ \t]*>[ \t]*?!.*[\n\r]*)+\Z`, pyM)
	htmlPreBlockRe      = mustCompileFlags(`(\s*<pre>.+?</pre>)`, pyS)
)

// doBlockQuotes mirrors Markdown._do_block_quotes.
func (c *converter) doBlockQuotes(text string) string {
	return c.markStage(stageBlockQuotes, func(s string) string {
		if !strings.Contains(s, ">") {
			return s
		}
		re := blockQuoteRe
		if hasKey(c.extras, "spoiler") {
			re = blockQuoteReSpoiler
		}
		return string(re.sub([]rune(s), func(m *pyMatch) []rune {
			return []rune(c.blockQuoteSub(m))
		}))
	}, text)
}

var caretSubRe = mustCompileFlags(`(?m)^  `, 0)

// blockQuoteSub mirrors Markdown._block_quote_sub.
func (c *converter) blockQuoteSub(m *pyMatch) string {
	bq := m.groupStr(1)
	isSpoiler := hasKey(c.extras, "spoiler") && bqAllLinesSpoilers.match([]rune(bq), 0) != nil
	// trim one level of quoting
	if isSpoiler {
		bq = string(bqOneLevelReSpoiler.subStr([]rune(bq), ""))
	} else {
		bq = string(bqOneLevelRe.subStr([]rune(bq), ""))
	}
	// trim whitespace-only lines
	bq = string(wsOnlyLineRe.subStr([]rune(bq), ""))
	bq = c.runBlockGamut(bq) // recurse

	// bq = re.sub('(?m)^', '  ', bq)
	bq = string(mustCompileFlags(`(?m)^`, 0).subStr([]rune(bq), "  "))
	// These leading spaces screw with <pre> content, so we need to fix that:
	bq = string(htmlPreBlockRe.sub([]rune(bq), func(mm *pyMatch) []rune {
		return caretSubRe.subStr(mm.groupRunes(1), "")
	}))

	if isSpoiler {
		return fmt.Sprintf("<blockquote class=\"spoiler\">\n%s\n</blockquote>\n\n", bq)
	}
	return fmt.Sprintf("<blockquote>\n%s\n</blockquote>\n\n", bq)
}

// ---------------------------------------------------------------- paragraphs

var (
	listItemSearchRe   = listItemRe
	cuddledListMatchRe = mustCompile(`^<(?:ul|ol).*?>`)
)

// formParagraphs mirrors Markdown._form_paragraphs.
func (c *converter) formParagraphs(text string) string {
	return c.markStage(stageParagraphs, c.formParagraphsInner, text)
}

func (c *converter) formParagraphsInner(text string) string {
	// Strip leading and trailing lines:
	text = pyTrimEdges(text, "\n")

	// Wrap <p> tags.
	var grafs []string
	for _, grafRunes := range pySplitN(mustCompile(`\n{2,}`), text, -1) {
		graf := string(grafRunes)
		if c.htmlBlocks.has(graf) {
			// Unhashify HTML blocks
			grafs = append(grafs, c.htmlBlocks.getMust(graf))
		} else {
			cuddledList := ""
			var cuddledListOutput string
			if hasKey(c.extras, "cuddled-lists") {
				// Need to put back trailing '\n' for `_list_item_re`
				// match at the end of the paragraph.
				li := listItemSearchRe.search(append(append([]rune(nil), grafRunes...), '\n'), 0)
				// Two of the same list marker in this paragraph: a likely
				// candidate for a list cuddled to preceding paragraph
				// text (issue 33). Note the `[-1]` is a quick way to
				// consider numeric bullets (e.g. "1." and "2.") to be
				// equal.
				if li != nil && len(li.groupStr(2)) <= 3 &&
					((li.groupIsSetByName("next_marker") && lastChar(li.groupByNameStr("marker")) == lastChar(li.groupByNameStr("next_marker"))) ||
						!li.groupIsSetByName("next_marker")) {
					start := li.start
					cuddledListOutput = c.doLists(string(grafRunes[start:]))
					cuddledListOutput = pyRTrimSpace(cuddledListOutput)
					if cuddledListMatchRe.match([]rune(cuddledListOutput), 0) != nil {
						graf = string(grafRunes[:start])
						cuddledList = cuddledListOutput
					} else {
						// Not quite a cuddled list. Store as a simple paragraph.
						graf = cuddledListOutput
						cuddledListOutput = ""
					}
				}
			}

			// Wrap <p> tags.
			grafStr := c.runSpanGamut(graf)
			grafStr = "<p" + c.htmlClassStrFromTag("p") + ">" + pyLStripChars(grafStr, " \t") + "</p>"
			grafs = append(grafs, grafStr)

			if cuddledList != "" {
				grafs = append(grafs, cuddledList)
			}
		}
	}
	return strings.Join(grafs, "\n\n")
}

func lastChar(s string) string {
	if s == "" {
		return ""
	}
	return string(s[len(s)-1])
}

// pyTrimEdges strips the given characters from both ends.
func pyTrimEdges(s, cutset string) string {
	return string(pyStrip([]rune(s), cutset))
}

func pyLStripChars(s, cutset string) string {
	return string(pyLStrip([]rune(s), cutset))
}

// ---------------------------------------------------------------- footnotes

// doFootnoteMarker mirrors Markdown._do_footnote_marker.
func (c *converter) doFootnoteMarker(text string) string {
	return string(mustCompile(fmt.Sprintf(`%s-(.*?)(?=</a></sup>)`, pyQuoteLiteral(c.footnoteMarker))).
		sub([]rune(text), func(m *pyMatch) []rune {
			normedID := m.groupStr(1)
			if _, ok := c.footnoteNumbers[normedID]; !ok {
				c.footnoteIDs = append(c.footnoteIDs, normedID)
				c.footnoteNumbers[normedID] = len(c.footnoteNumbers) + 1
			}
			return []rune(fmt.Sprintf("%d", c.footnoteNumbers[normedID]))
		}))
}

// addFootnotes mirrors Markdown._add_footnotes.
func (c *converter) addFootnotes(text string) string {
	if c.footnotes.keys == nil {
		return text
	}
	if len(c.footnotes.keys) == 0 {
		return text
	}
	footer := []string{
		`<div class="footnotes">`,
		"<hr" + c.emptyElementSuffix,
		"<ol>",
	}

	if c.footnoteTitle == "" {
		c.footnoteTitle = "Jump back to footnote %d in the text."
	}
	if c.footnoteReturnSymbol == "" {
		c.footnoteReturnSymbol = "&#8617;"
	}

	// self.footnotes is generated in _strip_footnote_definitions, which runs
	// re.sub on the whole text. This means that the dict keys are inserted in
	// order of appearance. Use the dict to sort footnote ids by that same
	// order.
	c.footnoteIDs = sortByKeysOrder(c.footnoteIDs, c.footnotes.keys)
	// Python iterates the live footnote_ids list, so ids appended by nested
	// footnote markers (inside footnote bodies) are picked up too.
	for i := 0; i < len(c.footnoteIDs); i++ {
		id := c.footnoteIDs[i]
		if i != 0 {
			footer = append(footer, "")
		}
		footer = append(footer, fmt.Sprintf(`<li id="fn-%s">`, id))
		// handle any nested footnote markers
		footer = append(footer, c.doFootnoteMarker(c.runBlockGamut(c.footnotes.getMust(id))))

		backlink, err := fmtBacklink(c.footnoteTitle, id, i+1, c.footnoteReturnSymbol)
		if err != nil {
			// Footnote error. `footnote_title` must include parameter.
			// Using defaults.
			backlink = fmt.Sprintf(`<a href="#fnref-%s" class="footnoteBackLink" title="Jump back to footnote %d in the text.">&#8617;</a>`, id, i+1)
		}

		if strings.HasSuffix(footer[len(footer)-1], "</p>") {
			last := footer[len(footer)-1]
			footer[len(footer)-1] = last[:len(last)-len("</p>")] + "&#160;" + backlink + "</p>"
		} else {
			footer = append(footer, fmt.Sprintf("\n<p>%s</p>", backlink))
		}
		footer = append(footer, "</li>")
	}
	footer = append(footer, "</ol>")
	footer = append(footer, "</div>")
	return text + "\n\n" + strings.Join(footer, "\n")
}

// fmtBacklink formats the footnote backlink, mirroring Python's %-formatting
// which raises TypeError when the title has no %d.
func fmtBacklink(title, id string, num int, symbol string) (string, error) {
	rs := []rune(title)
	var out []rune
	used := false
	for i := 0; i < len(rs); i++ {
		if rs[i] == '%' {
			if i+1 < len(rs) && rs[i+1] == '%' {
				out = append(out, '%')
				i++
				continue
			}
			if i+1 < len(rs) && rs[i+1] == 'd' {
				out = append(out, []rune(fmt.Sprintf("%d", num))...)
				used = true
				i++
				continue
			}
			// unsupported conversion -> TypeError
			return "", fmt.Errorf("not enough arguments for format string")
		}
		out = append(out, rs[i])
	}
	if !used {
		return "", fmt.Errorf("not all arguments converted during string formatting")
	}
	return fmt.Sprintf(`<a href="#fnref-%s" class="footnoteBackLink" title="%s">%s</a>`, id, string(out), symbol), nil
}

// sortByKeysOrder sorts ids by their index in keys (unknown ids go last, in
// their original relative order), mirroring `list.sort(key=lambda a:
// list(keys).index(a))`.
func sortByKeysOrder(ids, keys []string) []string {
	index := map[string]int{}
	for i, k := range keys {
		if _, ok := index[k]; !ok {
			index[k] = i
		}
	}
	out := make([]string, len(ids))
	copy(out, ids)
	// stable insertion sort by index (missing keys sort last)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && orderKey(out[j], index) < orderKey(out[j-1], index); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func orderKey(s string, index map[string]int) int {
	if i, ok := index[s]; ok {
		return i
	}
	return len(index) + 1
}

// xmlOnelinerReFromTabWidth mirrors _xml_oneliner_re_from_tab_width.
func xmlOnelinerReFromTabWidth(tabWidth int) *pyRegexp {
	return mustCompileFlags(fmt.Sprintf(`
        (?:
            (?<=\n\n)
            |
            \A\n?
        )
        (
            [ ]{0,%d}
            (?:
                <\?\w+\b\s+.*?\?>
                |
                <\w+:\w+\b\s+.*?/>
            )
            [ \t]*
            (?=\n{2,}|\Z)
        )
        `, tabWidth-1), pyX)
}

// hrTagReFromTabWidth mirrors _hr_tag_re_from_tab_width.
func hrTagReFromTabWidth(tabWidth int) *pyRegexp {
	return mustCompileFlags(fmt.Sprintf(`
        (?:
            (?<=\n\n)
            |
            \A\n?
        )
        (
            [ ]{0,%d}
            <(hr)
            \b
            ([^<>])*?
            /?>
            [ \t]*
            (?=\n{2,}|\Z)
        )
        `, tabWidth-1), pyX)
}

// outdent mirrors Markdown._outdent.
func (c *converter) outdent(text string) string {
	return string(c.outdentRe.subStr([]rune(text), ""))
}
