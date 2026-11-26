package markdown2

import (
	"fmt"
	"sort"
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

var memoLinkDef = map[int]*pyre.Regexp{}

// linkDefRe matches "[id]: url "optional title"" definitions.
func linkDefRe(tabWidth int) *pyre.Regexp {
	if re, ok := memoLinkDef[tabWidth]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`
            ^[ ]{0,%d}\[(.+)\]: # id = \1
              [ \t]*
              \n?               # maybe *one* newline
              [ \t]*
            <?(.+?)>?           # url = \2
              [ \t]*
            (?:
                \n?             # maybe one newline
                [ \t]*
                (?<=\s)         # lookbehind for whitespace
                ['"(]
                ([^\n]*)        # title = \3
                ['")]
                [ \t]*
            )?  # title is optional
            (?:\n+|\Z)
            `, tabWidth-1), pyre.Verbose|pyre.Multiline|pyre.Unicode)
	memoLinkDef[tabWidth] = re
	return re
}

// stripLinkDefinitions removes link definitions, storing them for later.
func (c *Converter) stripLinkDefinitions(text string) string {
	return c.markStage(stageLinkDefs, text, func(text string) string {
		return linkDefRe(c.tabWidth).ReplaceFunc(text, -1, func(m *pyre.Match) string {
			id, url, title := m.Group(1), m.Group(2), m.Group(3)
			key := strings.ToLower(id) // Link IDs are case-insensitive
			c.urls.Set(key, c.encodeAmpsAndAngles(url))
			if title != "" {
				c.titles.Set(key, title)
			}
			return ""
		})
	})
}

var nonWordRe = pyre.MustCompile(`\W`, 0)

var memoFootnoteDef = map[int]*pyre.Regexp{}

func footnoteDefRe(tabWidth int) *pyre.Regexp {
	if re, ok := memoFootnoteDef[tabWidth]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`
            ^[ ]{0,%d}\[\^(.+)\]:   # id = \1
            [ \t]*
            (                       # footnote text = \2
              # First line need not start with the spaces.
              (?:\s*.*\n+)
              (?:
                (?:[ ]{%d} | \t)  # Subsequent lines must be indented.
                .*\n+
              )*
            )
            # Lookahead for non-space at line-start, or end of doc.
            (?:(?=^[ ]{0,%d}\S)|\Z)
            `, tabWidth-1, tabWidth, tabWidth), pyre.Verbose|pyre.Multiline)
	memoFootnoteDef[tabWidth] = re
	return re
}

// stripFootnoteDefinitions removes footnote definitions, storing them for the
// footnotes section.
func (c *Converter) stripFootnoteDefinitions(text string) string {
	return footnoteDefRe(c.tabWidth).ReplaceFunc(text, -1, func(m *pyre.Match) string {
		id, body := m.Group(1), m.Group(2)
		body = pyStrip(dedent(body, 8, !strings.HasPrefix(body, "\n")))
		normedID := nonWordRe.Replace(id, "-")
		// Ensure footnote text ends with a couple newlines (for some block
		// gamut matches).
		c.footnotes.Set(normedID, body+"\n\n")
		return ""
	})
}

var hrRe = pyre.MustCompile(`^[ ]{0,3}([-_*])[ ]{0,2}(\1[ ]{0,2}){2,}$`, pyre.Multiline)

// runBlockGamut applies all the block-level transformations.
func (c *Converter) runBlockGamut(text string) string {
	return c.markStage(stageBlockGamut, text, func(text string) string {
		text = c.doHeaders(text)

		// Do horizontal rules. Markdown.pl 1.0.1's hr regexes limit the
		// number of spaces between the hr chars to one or two.
		text = hrRe.Replace(text, "\n<hr"+c.emptyElementSuffix+"\n")

		text = c.doLists(text)
		text = c.doCodeBlocks(text)
		text = c.doBlockQuotes(text)

		// We already ran hashHTMLBlocks before, but that was to escape raw
		// HTML in the original Markdown source. This time we're escaping the
		// markup we've just created, so that we don't wrap <p> tags around
		// block-level tags.
		text = c.hashHTMLBlocks(text, false)

		text = c.formParagraphs(text)
		return text
	})
}

var hardBreakRe = pyre.MustCompile(` {2,}\n(?!\<(?:\/?(ul|ol|li))\>)`, 0)

// runSpanGamut applies all the transformations that occur within block-level
// tags like paragraphs, headers and list items.
func (c *Converter) runSpanGamut(text string) string {
	return c.markStage(stageSpanGamut, text, func(text string) string {
		text = c.doCodeSpans(text)
		text = c.escapeSpecialChars(text)

		// Process anchor and image tags.
		text = c.doLinks(text)

		// Make links out of things like <http://example.com/>. Must come
		// after doLinks, because you can use < and > delimiters in inline
		// links like [this](<url>).
		text = c.doAutoLinks(text)

		text = c.encodeAmpsAndAngles(text)
		text = c.doItalicsAndBold(text)

		// Do hard breaks.
		text = hardBreakRe.Replace(text, "<br"+c.emptyElementSuffix+"\n")
		return text
	})
}

// headerIDFromText generates a header id attribute value from header content.
func (c *Converter) headerIDFromText(text, prefix string) string {
	headerID := slugify(htmlUnescape(text))
	if prefix != "" {
		headerID = prefix + "-" + headerID
	}

	baseID := headerID
	c.countFromHeaderID[baseID]++
	if len(baseID) == 0 || c.countFromHeaderID[baseID] > 1 {
		headerID = fmt.Sprintf("%s-%d", baseID, c.countFromHeaderID[baseID])
	}
	// A suffixed id may still collide with a differently-named header, so
	// keep bumping until the id is genuinely unique.
	for c.headerIDsSeen[headerID] {
		c.countFromHeaderID[baseID]++
		headerID = fmt.Sprintf("%s-%d", baseID, c.countFromHeaderID[baseID])
	}
	c.headerIDsSeen[headerID] = true
	return headerID
}

func (c *Converter) headerIDExists(text string) bool {
	headerID := slugify(text)
	if prefix, ok := optString(c.extraOpts("header-ids"), "prefix"); ok && prefix != "" {
		headerID = prefix + "-" + headerID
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

func (c *Converter) tocAddEntry(level int, id, name string) {
	if level > c.tocDepth {
		return
	}
	c.toc = append(c.toc, tocEntry{level, id, c.unescapeSpecialChars(name)})
}

const hReBase = `
        (^(.+)[ \t]{0,99}\n(=+|-+)[ \t]*\n+)
        |
        (^(\#{1,6})  # \1 = string of #'s
        [ \t]%s
        (.+?)       # \2 = Header text
        [ \t]{0,99}
        (?<!\\)     # ensure not an escaped trailing '#'
        \#*         # optional closing #'s (not counted)
        \n+
        )
        `

var (
	hRe            = pyre.MustCompile(fmt.Sprintf(hReBase, "*"), pyre.Verbose|pyre.Multiline)
	hReTagFriendly = pyre.MustCompile(fmt.Sprintf(hReBase, "+"), pyre.Verbose|pyre.Multiline)

	hTagRe = pyre.MustCompile(`
        ^<h([1-6])(.*)>  # \1 tag num, \2 attrs
        (.*)  # \3 text
        </h\1>
    `, pyre.Verbose|pyre.Multiline)

	hTagIDAttrRe = pyre.MustCompile(`.*?id="(\S+)?".*`, 0)
)

// hSub renders a Markdown header.
func (c *Converter) hSub(m *pyre.Match) string {
	var n int
	var headerGroup string
	if m.Has(1) && m.Group(3) == "-" {
		return m.Group(1)
	} else if m.Has(1) {
		// Setext header
		if m.Group(3)[0] == '=' {
			n = 1
		} else {
			n = 2
		}
		headerGroup = m.Group(2)
	} else {
		// atx header
		n = len(m.Group(5))
		headerGroup = m.Group(6)
	}

	if demote, ok := toInt(c.extras["demote-headers"]); ok && demote != 0 {
		n = min(n+demote, 6)
	}
	headerIDAttr := ""
	headerID := ""
	if c.hasExtra("header-ids") {
		// In safe mode inline HTML is hashed by now; unhash it so the
		// sanitized HTML doesn't get swapped back into the id attribute.
		headerText := c.unhashHTMLSpans(headerGroup, true, false)
		prefix, _ := optString(c.extraOpts("header-ids"), "prefix")
		headerID = c.headerIDFromText(c.unescapeSpecialChars(headerText), prefix)
		if headerID != "" {
			headerIDAttr = fmt.Sprintf(` id="%s"`, headerID)
		}
	}
	html := c.runSpanGamut(headerGroup)
	if c.hasExtra("toc") && headerID != "" {
		c.tocAddEntry(n, headerID, html)
	}
	return fmt.Sprintf("<h%d%s>%s</h%d>\n\n", n, headerIDAttr, html, n)
}

// hTagSub handles headers that are already HTML.
func (c *Converter) hTagSub(m *pyre.Match) string {
	text := m.Group(0)
	hLevel := int(m.Group(1)[0] - '0')
	idAttr := ""
	if am := hTagIDAttrRe.MatchAt(m.Group(2), 0); am != nil {
		idAttr = am.Group(1)
	}
	idAttr = strings.Trim(idAttr, `'" `)
	hText := m.Group(3)

	// Check if the header was already processed (ie: was a markdown header
	// rather than HTML).
	if idAttr != "" && c.headerIDExists(idAttr) {
		return text
	}

	headerID := idAttr
	if headerID == "" {
		prefix, _ := optString(c.extraOpts("header-ids"), "prefix")
		headerID = c.headerIDFromText(hText, prefix)
	}
	if c.hasExtra("toc") {
		c.tocAddEntry(hLevel, headerID, hText)
	}
	if headerID != "" && idAttr == "" {
		return text[:3] + fmt.Sprintf(` id="%s"`, headerID) + text[3:]
	}
	return text
}

// doHeaders converts setext and atx style headers.
func (c *Converter) doHeaders(text string) string {
	return c.markStage(stageHeaders, text, func(text string) string {
		if c.hasExtra("tag-friendly") {
			return hReTagFriendly.ReplaceFunc(text, -1, c.hSub)
		}
		return hRe.ReplaceFunc(text, -1, c.hSub)
	})
}

const (
	markerULChars = "*+-"
	markerAny     = `(?:[` + markerULChars + `]|\d+\.)`
	markerUL      = `(?:[` + markerULChars + `])`
	markerOL      = `(?:\d+\.)`
)

func (c *Converter) listSub(m *pyre.Match) string {
	lst := m.Group(1)
	marker := m.Group(4)
	lstType := "ol"
	if strings.Contains(markerULChars, marker) {
		lstType = "ul"
	}

	lstOpts := ""
	if lstType == "ol" && marker != "1." {
		// If the list doesn't start at 1 then set the ol start attribute.
		lstOpts = fmt.Sprintf(` start="%s"`, marker[:len(marker)-1])
	}
	lstOpts += c.htmlClassStrFromTag(lstType)

	result := c.processListItems(lst)
	if c.listLevel != 0 {
		return fmt.Sprintf("<%s%s>\n%s</%s>\n", lstType, lstOpts, result, lstType)
	}
	return fmt.Sprintf("<%s%s>\n%s</%s>\n\n", lstType, lstOpts, result, lstType)
}

var memoWholeList = map[string]*pyre.Regexp{}

func wholeListRe(tabWidth int, markerPat, otherMarkerPat string, subList bool) *pyre.Regexp {
	key := fmt.Sprintf("%d\x00%s\x00%v", tabWidth, markerPat, subList)
	if re, ok := memoWholeList[key]; ok {
		return re
	}
	whole := fmt.Sprintf(`
                    (                   # \1 = whole list
                      (                 # \2
                        ([ ]{0,%d})     # \3 = the indentation level of the list item marker
                        (%s)            # \4 = first list item marker
                        [ \t]+
                        (?!\ *\4\ )     # '- - - ...' isn't a list. See 'not_quite_a_list' test case.
                      )
                      (?:.+?)
                      (                 # \5
                          \Z
                        |
                          \n{2,}
                          (?=\S)
                          (?!           # Negative lookahead for another list item marker
                            [ \t]*
                            %s[ \t]+
                          )
                        |
                          \n+
                          (?=
                            \3          # lookahead for a different style of list item marker
                            %s[ \t]+
                          )
                      )
                    )
                `, tabWidth-1, markerPat, markerPat, otherMarkerPat)
	var re *pyre.Regexp
	if subList {
		re = pyre.MustCompile("^"+whole, pyre.Verbose|pyre.Multiline|pyre.DotAll)
	} else {
		re = pyre.MustCompile(`(?:(?<=\n\n)|\A\n?)`+whole, pyre.Verbose|pyre.Multiline|pyre.DotAll)
	}
	memoWholeList[key] = re
	return re
}

// doLists forms HTML ordered and unordered lists.
func (c *Converter) doLists(text string) string {
	return c.markStage(stageLists, text, c.doListsInner)
}

func (c *Converter) doListsInner(text string) string {
	pos := 0
	for {
		// Find the first hit for either list style. We match ul and ol
		// separately to avoid adjacent lists of different types running into
		// each other (see issue #16).
		var hits []*pyre.Match
		for _, markerPat := range []string{markerUL, markerOL} {
			otherMarkerPat := markerOL
			if markerPat == markerOL {
				otherMarkerPat = markerUL
			}
			re := wholeListRe(c.tabWidth, markerPat, otherMarkerPat, c.listLevel != 0)
			if m := re.Find(text, pos); m != nil {
				hits = append(hits, m)
			}
		}
		if len(hits) == 0 {
			break
		}
		sort.SliceStable(hits, func(i, j int) bool { return hits[i].Start() < hits[j].Start() })
		m := hits[0]
		start, end := m.Start(), m.End()
		middle := c.listSub(m)
		text = text[:start] + middle + text[end:]
		pos = start + len(middle) // start pos for the next attempted match
	}
	return text
}

var (
	listItemRe = pyre.MustCompile(fmt.Sprintf(`
        (\n)?                   # leading line = \1
        (^[ \t]*)               # leading whitespace = \2
        (?P<marker>%s) [ \t]+   # list marker = \3
        ((?:.*?)                # list item text = \4 (may be empty)
        (\n{1,2}))              # eols = \5
        (?= \n* (\Z | \2 (?P<next_marker>%s) [ \t]+))
        `, markerAny, markerAny), pyre.Multiline|pyre.Verbose|pyre.DotAll)

	taskListItemRe = pyre.MustCompile(`
        (\[[\ xX]\])[ \t]+       # tasklist marker = \1
        (.*)                   # list item text = \2
    `, pyre.Multiline|pyre.Verbose|pyre.DotAll)
)

const taskListWrapperStr = `<input type="checkbox" class="task-list-item-checkbox" %sdisabled> %s`

func taskListItemSub(m *pyre.Match) string {
	marker := m.Group(1)
	itemText := m.Group(2)
	switch marker {
	case "[x]", "[X]":
		return fmt.Sprintf(taskListWrapperStr, "checked ", itemText)
	case "[ ]":
		return fmt.Sprintf(taskListWrapperStr, "", itemText)
	}
	return ""
}

func (c *Converter) listItemSub(m *pyre.Match) string {
	item := m.Group(4)
	leadingLine := m.Group(1)
	if leadingLine != "" || strings.Contains(item, "\n\n") || c.lastLiEndsWithTwoEols {
		minOutdent := " "
		maxOutdent := c.tab
		_, item = uniformOutdent(item, &minOutdent, &maxOutdent)
		item = c.runBlockGamut(item)
	} else {
		// Recursion for sub-lists.
		minOutdent := " "
		_, outdented := uniformOutdent(item, &minOutdent, nil)
		item = c.doLists(outdented)
		item = strings.TrimSuffix(item, "\n")
		item = c.runSpanGamut(item)
	}
	c.lastLiEndsWithTwoEols = len(m.Group(5)) == 2

	if c.hasExtra("task_list") {
		item = taskListItemRe.ReplaceFunc(item, -1, taskListItemSub)
	}

	return "<li>" + item + "</li>\n"
}

// processListItems splits a list into individual list items.
func (c *Converter) processListItems(listStr string) string {
	// The list level keeps track of when we're inside a list, so that a line
	// starting with a digit-period-space sequence is only treated as a
	// sub-list when we are already inside one.
	c.listLevel++
	c.lastLiEndsWithTwoEols = false
	listStr = strings.TrimRight(listStr, "\n") + "\n"
	listStr = listItemRe.ReplaceFunc(listStr, -1, c.listItemSub)
	c.listLevel--
	return listStr
}

func (c *Converter) codeBlockSub(m *pyre.Match) string {
	codeblock := m.Group(1)
	codeblock = c.outdent(codeblock)
	codeblock = c.detab(codeblock)
	codeblock = strings.TrimLeft(codeblock, "\n")
	codeblock = pyRStrip(codeblock)

	preClassStr := c.htmlClassStrFromTag("pre")
	codeClassStr := c.htmlClassStrFromTag("code")

	codeblock = c.encodeCode(codeblock)

	return fmt.Sprintf("\n<pre%s><code%s>%s\n</code></pre>\n", preClassStr, codeClassStr, codeblock)
}

// htmlClassStrFromTag returns the ' class="..."' string, if any, for a tag.
func (c *Converter) htmlClassStrFromTag(tag string) string {
	if !c.hasExtra("html-classes") {
		return ""
	}
	classes := c.extraOpts("html-classes")
	if classes == nil {
		return ""
	}
	if v, ok := classes[tag]; ok {
		return fmt.Sprintf(` class="%v"`, v)
	}
	return ""
}

var memoCodeBlock = map[int]*pyre.Regexp{}

func codeBlockRe(tabWidth int) *pyre.Regexp {
	if re, ok := memoCodeBlock[tabWidth]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`
            (?:\n\n|\A\n?)
            (               # $1 = the code block -- one or more lines, starting with a space/tab
              (?:
                (?:[ ]{%d} | \t)  # Lines must start with a tab or a tab-width of spaces
                .*\n+
              )+
            )
            ((?=^[ ]{0,%d}\S)|\Z)   # Lookahead for non-space at line-start, or end of doc
            # Lookahead to make sure this block isn't already in a code block.
            # Needed when syntax highlighting is being used.
            (?!([^<]|<(/?)span)*\</code\>)
            `, tabWidth, tabWidth), pyre.Multiline|pyre.Verbose)
	memoCodeBlock[tabWidth] = re
	return re
}

// doCodeBlocks processes Markdown <pre><code> blocks.
func (c *Converter) doCodeBlocks(text string) string {
	return c.markStage(stageCodeBlocks, text, func(text string) string {
		return codeBlockRe(c.tabWidth).ReplaceFunc(text, -1, c.codeBlockSub)
	})
}

// codeSpanRe matches a run of backticks delimiting a code span.
var codeSpanRe = pyre.MustCompile(`
            (?<!\\)
            (`+"`"+`+)        # \1 = Opening run of `+"`"+`
            (?!`+"`"+`)       # See Note A test/tm-cases/escapes.text
            (.+?)       # \2 = The code block
            (?<!`+"`"+`)
            \1          # Matching closer
            (?!`+"`"+`)
        `, pyre.Verbose)

func (c *Converter) codeSpanSub(m *pyre.Match) string {
	code := strings.Trim(m.Group(2), " \t")
	code = c.encodeCode(code)
	return fmt.Sprintf("<code%s>%s</code>", c.htmlClassStrFromTag("code"), code)
}

// doCodeSpans converts backtick quoted spans to <code> elements.
func (c *Converter) doCodeSpans(text string) string {
	return c.markStage(stageCodeSpans, text, func(text string) string {
		return codeSpanRe.ReplaceFunc(text, -1, c.codeSpanSub)
	})
}

// encodeCode escapes characters inside Markdown code runs and hides the
// result behind a hash.
func (c *Converter) encodeCode(text string) string {
	text = strings.ReplaceAll(text, "&", "&amp;")
	text = strings.ReplaceAll(text, "<", "&lt;")
	text = strings.ReplaceAll(text, ">", "&gt;")
	hashed := hashText(text)
	c.codeTable.Set(text, hashed)
	return hashed
}

const blockQuoteBase = `
        (                           # Wrap whole match in \1
          (
            ^[ \t]*>%s[ \t]?        # '>' at the start of a line
              .+\n                  # rest of the first line
            (.+\n)*                 # subsequent consecutive lines
          )+
        )
    `

var (
	blockQuoteRe        = pyre.MustCompile(fmt.Sprintf(blockQuoteBase, ""), pyre.Multiline|pyre.Verbose)
	blockQuoteReSpoiler = pyre.MustCompile(fmt.Sprintf(blockQuoteBase, `[ \t]*?!?`), pyre.Multiline|pyre.Verbose)
	bqOneLevelRe        = pyre.MustCompile(`^[ \t]*>[ \t]?`, pyre.Multiline)
	bqOneLevelReSpoiler = pyre.MustCompile(`^[ \t]*>[ \t]*?![ \t]?`, pyre.Multiline)
	bqAllLinesSpoilers  = pyre.MustCompile(`\A(?:^[ \t]*>[ \t]*?!.*[\n\r]*)+\Z`, pyre.Multiline)
	htmlPreBlockRe      = pyre.MustCompile(`(\s*<pre>.+?</pre>)`, pyre.DotAll)
	leadingTwoSpacesRe  = pyre.MustCompile(`^  `, pyre.Multiline)
	startOfLineRe       = pyre.MustCompile(`^`, pyre.Multiline)
	paragraphSplitRe    = pyre.MustCompile(`\n{2,}`, 0)
)

func (c *Converter) blockQuoteSub(m *pyre.Match) string {
	bq := m.Group(1)
	isSpoiler := c.hasExtra("spoiler") && bqAllLinesSpoilers.MatchAt(bq, 0) != nil
	// Trim one level of quoting.
	if isSpoiler {
		bq = bqOneLevelReSpoiler.Replace(bq, "")
	} else {
		bq = bqOneLevelRe.Replace(bq, "")
	}
	// Trim whitespace-only lines.
	bq = wsOnlyLineRe.Replace(bq, "")
	bq = c.runBlockGamut(bq) // recurse

	bq = startOfLineRe.Replace(bq, "  ")
	// These leading spaces screw with <pre> content, so fix that.
	bq = htmlPreBlockRe.ReplaceFunc(bq, -1, func(m *pyre.Match) string {
		return leadingTwoSpacesRe.Replace(m.Group(1), "")
	})

	if isSpoiler {
		return fmt.Sprintf("<blockquote class=\"spoiler\">\n%s\n</blockquote>\n\n", bq)
	}
	return fmt.Sprintf("<blockquote>\n%s\n</blockquote>\n\n", bq)
}

func (c *Converter) doBlockQuotes(text string) string {
	return c.markStage(stageBlockQuotes, text, func(text string) string {
		if !strings.Contains(text, ">") {
			return text
		}
		if c.hasExtra("spoiler") {
			return blockQuoteReSpoiler.ReplaceFunc(text, -1, c.blockQuoteSub)
		}
		return blockQuoteRe.ReplaceFunc(text, -1, c.blockQuoteSub)
	})
}

var listStartRe = pyre.MustCompile(`^<(?:ul|ol).*?>`, 0)

// formParagraphs wraps paragraphs in <p> tags.
func (c *Converter) formParagraphs(text string) string {
	return c.markStage(stageParagraphs, text, func(text string) string {
		text = strings.Trim(text, "\n")

		var grafs []string
		for _, graf := range paragraphSplitRe.Split(text, -1) {
			if block, ok := c.htmlBlocks.Get(graf); ok {
				grafs = append(grafs, block)
				continue
			}
			cuddledList := ""
			if c.hasExtra("cuddled-lists") {
				// Need to put back the trailing '\n' for the list item regex
				// match at the end of the paragraph.
				li := listItemRe.Find(graf+"\n", 0)
				// Two of the same list marker in this paragraph: a likely
				// candidate for a list cuddled to preceding paragraph text.
				if li != nil && len(li.Group(2)) <= 3 {
					nextMarker, hasNext := li.NamedOK("next_marker")
					marker := li.Named("marker")
					if (hasNext && nextMarker != "" && marker[len(marker)-1] == nextMarker[len(nextMarker)-1]) ||
						!hasNext {
						start := li.Start()
						cuddledList = strings.TrimRight(c.doLists(graf[start:]), "\n")
						if listStartRe.MatchAt(cuddledList, 0) != nil {
							graf = graf[:start]
						} else {
							// Not quite a cuddled list: store as a simple
							// paragraph.
							graf = cuddledList
							cuddledList = ""
						}
					}
				}
			}

			graf = c.runSpanGamut(graf)
			grafs = append(grafs, "<p"+c.htmlClassStrFromTag("p")+">"+strings.TrimLeft(graf, " \t")+"</p>")

			if cuddledList != "" {
				grafs = append(grafs, cuddledList)
			}
		}

		return strings.Join(grafs, "\n\n")
	})
}

func (c *Converter) addFootnotes(text string) string {
	if c.footnotes.Len() == 0 {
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

	// The footnotes map is populated in document order, so sort the
	// referenced ids by that same order.
	order := map[string]int{}
	for i, k := range c.footnotes.Keys() {
		order[k] = i
	}
	sort.SliceStable(c.footnoteIDs, func(i, j int) bool {
		return order[c.footnoteIDs[i]] < order[c.footnoteIDs[j]]
	})

	// Nested footnote references append to footnoteIDs while this loop runs,
	// and those footnotes are rendered too.
	for i := 0; i < len(c.footnoteIDs); i++ {
		id := c.footnoteIDs[i]
		if i != 0 {
			footer = append(footer, "")
		}
		footer = append(footer, fmt.Sprintf(`<li id="fn-%s">`, id))
		body, _ := c.footnotes.Get(id)
		footer = append(footer, c.doFootnoteMarker(c.runBlockGamut(body)))

		template := `<a href="#fnref-%s" class="footnoteBackLink" title="` +
			c.footnoteTitle + `">` + c.footnoteReturnSymbol + `</a>`
		backlink, err := pyPercentFormat(template, id, i+1)
		if err != nil {
			if _, isValue := err.(*formatValueError); isValue {
				fail(err)
			}
			// The footnote title must include a parameter; use the defaults.
			backlink = fmt.Sprintf(`<a href="#fnref-%s" class="footnoteBackLink" `+
				`title="Jump back to footnote %d in the text.">&#8617;</a>`, id, i+1)
		}

		last := len(footer) - 1
		if strings.HasSuffix(footer[last], "</p>") {
			footer[last] = strings.TrimSuffix(footer[last], "</p>") + "&#160;" + backlink + "</p>"
		} else {
			footer = append(footer, "\n<p>"+backlink+"</p>")
		}
		footer = append(footer, "</li>")
	}
	footer = append(footer, "</ol>", "</div>")
	return text + "\n\n" + strings.Join(footer, "\n")
}
