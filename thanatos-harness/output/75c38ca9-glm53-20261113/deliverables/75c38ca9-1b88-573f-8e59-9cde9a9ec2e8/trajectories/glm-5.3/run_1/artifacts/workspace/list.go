package markdown2

import (
	"fmt"
	"sort"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

const (
	markerULChars = `*+-`
	markerUL      = `(?:[` + markerULChars + `])`
	markerOL      = `(?:\d+\.)`
)

var (
	listItemRe = pyre.MustCompile(`
        (\n)?                   # leading line = \1
        (^[ \t]*)               # leading whitespace = \2
        (?P<marker>(?:[`+markerULChars+`]|\d+\.))[ \t]+   # list marker = \3
        ((?:.*?)                # list item text = \4 (may be empty)
        (\n{1,2}))              # eols = \5
        (?= \n* (\Z | \2 (?P<next_marker>(?:[`+markerULChars+`]|\d+\.)) [ \t]+))
        `, pyre.MultiLine|pyre.Verbose|pyre.DotAll)

	taskListItemRe = pyre.MustCompile(`
        (\[[\ xX]\])[ \t]+       # tasklist marker = \1
        (.*)                   # list item text = \2
    `, pyre.MultiLine|pyre.Verbose|pyre.DotAll)
)

// lastLiEndsWithTwoEols tracks the state between list item substitutions.
// It is a field on the converter.

// doLists mirrors _do_lists.
func (c *Converter) doLists(text string) (string, error) {
	pos := 0
	for {
		var bestStart = -1
		var bestMatch *pyre.Match
		for _, mk := range []string{markerUL, markerOL} {
			other := markerUL
			if mk == markerUL {
				other = markerOL
			}
			listRe := c.listRe(mk, other)
			m := listRe.Search(text, pos, -1)
			if m != nil && (bestStart < 0 || m.Start() < bestStart) {
				bestStart = m.Start()
				bestMatch = m
			}
		}
		if bestMatch == nil {
			break
		}
		middle, err := c.listSub(bestMatch)
		if err != nil {
			return "", err
		}
		start, end := bestMatch.Start(), bestMatch.End()
		text = text[:start] + middle + text[end:]
		pos = start + len(middle)
	}
	return text, nil
}

// listRe builds the list matcher for the given marker.
func (c *Converter) listRe(markerPat, otherMarkerPat string) *pyre.Regexp {
	lessThanTab := c.tabWidth - 1
	prefix := ""
	if c.listLevel != 0 {
		prefix = "^"
	} else {
		prefix = `(?:(?<=\n\n)|\A\n?)`
	}
	wholeList := `
                    (                   # \1 = whole list
                      (                 # \2
                        ([ ]{0,` + fmt.Sprint(lessThanTab) + `})     # \3 = the indentation level of the list item marker
                        (` + markerPat + `)            # \4 = first list item marker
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
                            ` + markerPat + `[ \t]+
                          )
                        |
                          \n+
                          (?=
                            \3          # lookahead for a different style of list item marker
                            ` + otherMarkerPat + `[ \t]+
                          )
                      )
                    )
                `
	return pyre.MustCompile(prefix+wholeList, pyre.Verbose|pyre.MultiLine|pyre.DotAll)
}

// listSub mirrors _list_sub.
func (c *Converter) listSub(m *pyre.Match) (string, error) {
	lst := m.Group(1)
	lstType := "ol"
	if strings.ContainsRune(markerULChars, []rune(m.Group(4))[0]) {
		lstType = "ul"
	}
	lstOpts := ""
	if lstType == "ol" && m.Group(4) != "1." {
		lstOpts = fmt.Sprintf(` start="%s"`, strings.TrimSuffix(m.Group(4), "."))
	}
	lstOpts += c.htmlClassStrFromTag(lstType)
	result, err := c.processListItems(lst)
	if err != nil {
		return "", err
	}
	if c.listLevel != 0 {
		return fmt.Sprintf("<%s%s>\n%s</%s>\n", lstType, lstOpts, result, lstType), nil
	}
	return fmt.Sprintf("<%s%s>\n%s</%s>\n\n", lstType, lstOpts, result, lstType), nil
}

// processListItems mirrors _process_list_items.
func (c *Converter) processListItems(listStr string) (string, error) {
	// The listLevel field keeps track of when we're inside a list. Each time
	// we enter a list we increment it; when we leave we decrement.
	c.listLevel++
	c.lastLiEndsWithTwoEols = false
	listStr = strings.TrimRight(listStr, "\n") + "\n"
	listStr = listItemRe.SubFunc(listStr, c.listItemSub)
	c.listLevel--
	return listStr, nil
}

// listItemSub mirrors _list_item_sub.
func (c *Converter) listItemSub(m *pyre.Match) string {
	item := m.Group(4)
	leadingLine := m.Group(1)
	var err error
	if leadingLine != "" || strings.Contains(item, "\n\n") || c.lastLiEndsWithTwoEols {
		var outdented string
		_, outdented = uniformOutdent(item, strPtr(" "), &c.tab)
		item, err = c.runBlockGamut(outdented)
	} else {
		// Recursion for sub-lists:
		_, outdented := uniformOutdent(item, strPtr(" "), nil)
		item, err = c.doLists(outdented)
		if err == nil {
			if strings.HasSuffix(item, "\n") {
				item = item[:len(item)-1]
			}
			item, err = c.runSpanGamut(item)
		}
	}
	if err != nil {
		return m.Text()
	}
	c.lastLiEndsWithTwoEols = len(m.Group(5)) == 2

	if c.extras.Has("task_list") {
		item = taskListItemRe.SubFunc(item, c.taskListItemSub)
	}
	return "<li>" + item + "</li>\n"
}

// taskListItemSub mirrors _task_list_item_sub.
func (c *Converter) taskListItemSub(m *pyre.Match) string {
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

const taskListWrapperStr = `<input type="checkbox" class="task-list-item-checkbox" %sdisabled> %s`

// htmlClassStrFromTag mirrors _html_class_str_from_tag.
func (c *Converter) htmlClassStrFromTag(tag string) string {
	if !c.extras.Has("html-classes") {
		return ""
	}
	classes, ok := c.extras.Get("html-classes").(map[string]any)
	if !ok {
		return ""
	}
	if v, ok := classes[tag]; ok {
		if s, ok := v.(string); ok && s != "" {
			return fmt.Sprintf(` class="%s"`, s)
		}
	}
	return ""
}

// doCodeBlocks mirrors _do_code_blocks.
func (c *Converter) doCodeBlocks(text string) (string, error) {
	re := c.codeBlockRe()
	return re.SubFunc(text, c.codeBlockSub), nil
}

func (c *Converter) codeBlockRe() *pyre.Regexp {
	return pyre.MustCompile(`
            (?:\n\n|\A\n?)
            (
              (?:
                (?:[ ]{`+fmt.Sprint(c.tabWidth)+`} | \t)
                .*\n+
              )+
            )
            ((?=^[ ]{0,`+fmt.Sprint(c.tabWidth-1)+`}\S)|\Z)
            (?!([^<]|<(/?)span)*\</code\>)
            `, pyre.MultiLine|pyre.Verbose)
}

// codeBlockSub mirrors _code_block_sub.
func (c *Converter) codeBlockSub(m *pyre.Match) string {
	codeblock := m.Group(1)
	codeblock = c.outdent(codeblock)
	codeblock = c.detab(codeblock)
	codeblock = strings.TrimLeft(codeblock, "\n")
	codeblock = strings.TrimRightFunc(codeblock, func(r rune) bool { return pyIsSpace(r) })
	preClassStr := c.htmlClassStrFromTag("pre")
	codeClassStr := c.htmlClassStrFromTag("code")
	codeblock = c.encodeCode(codeblock)
	return fmt.Sprintf("\n<pre%s><code%s>%s\n</code></pre>\n", preClassStr, codeClassStr, codeblock)
}

// encodeCode mirrors _encode_code.
func (c *Converter) encodeCode(text string) string {
	text = strings.ReplaceAll(text, "&", "&amp;")
	text = strings.ReplaceAll(text, "<", "&lt;")
	text = strings.ReplaceAll(text, ">", "&gt;")
	hashed := hashText(text)
	c.codeTable.Set(text, hashed)
	return hashed
}

// doBlockQuotes mirrors _do_block_quotes.
func (c *Converter) doBlockQuotes(text string) (string, error) {
	if !strings.Contains(text, ">") {
		return text, nil
	}
	re := blockQuoteRe
	if c.extras.Has("spoiler") {
		re = blockQuoteReSpoiler
	}
	return re.SubFunc(text, c.blockQuoteSub), nil
}

var (
	blockQuoteBase = `
        (                           # Wrap whole match in \1
          (
            ^[ \t]*>%s[ \t]?        # '>' at the start of a line
              .+\n                  # rest of the first line
            (.+\n)*                 # subsequent consecutive lines
          )+
        )
    `
	blockQuoteRe        = pyre.MustCompile(fmt.Sprintf(blockQuoteBase, ``), pyre.MultiLine|pyre.Verbose)
	blockQuoteReSpoiler = pyre.MustCompile(fmt.Sprintf(blockQuoteBase, `[ \t]*?!?`), pyre.MultiLine|pyre.Verbose)
	bqOneLevelRe        = pyre.MustCompile(`^[ \t]*>[ \t]?`, pyre.MultiLine)
	bqOneLevelReSpoiler = pyre.MustCompile(`^[ \t]*>[ \t]*?![ \t]?`, pyre.MultiLine)
	bqAllLinesSpoilers  = pyre.MustCompile(`\A(?:^[ \t]*>[ \t]*?!.*[\n\r]*)+\Z`, pyre.MultiLine)
	htmlPreBlockRe      = pyre.MustCompile(`(\s*<pre>.+?</pre>)`, pyre.DotAll)
	dedentTwoSpacesRe   = pyre.MustCompile(`^  `, pyre.MultiLine)
)

// blockQuoteSub mirrors _block_quote_sub.
func (c *Converter) blockQuoteSub(m *pyre.Match) string {
	bq := m.Group(1)
	isSpoiler := c.extras.Has("spoiler") && bqAllLinesSpoilers.MatchString(bq) != nil
	if isSpoiler {
		bq = bqOneLevelReSpoiler.SubFunc(bq, func(*pyre.Match) string { return "" })
	} else {
		bq = bqOneLevelRe.SubFunc(bq, func(*pyre.Match) string { return "" })
	}
	bq = pyreSubAll(wsOnlyLineRe, bq, "")
	bq, err := c.runBlockGamut(bq)
	if err != nil {
		return m.Group(1)
	}
	bq = pyreSubAll(prefixTwoSpacesRe, bq, "  ")
	bq = htmlPreBlockRe.SubFunc(bq, func(pm *pyre.Match) string {
		return dedentTwoSpacesRe.SubFunc(pm.Group(1), func(*pyre.Match) string { return "" })
	})
	if isSpoiler {
		return fmt.Sprintf(`<blockquote class="spoiler">`+"\n%s\n</blockquote>\n\n", bq)
	}
	return fmt.Sprintf("<blockquote>\n%s\n</blockquote>\n\n", bq)
}

var prefixTwoSpacesRe = pyre.MustCompile(`^`, pyre.MultiLine)

// formParagraphs mirrors _form_paragraphs.
func (c *Converter) formParagraphs(text string) (string, error) {
	text = strings.Trim(text, "\n")
	var grafs []string
	parts := splitOn2PlusNewlines(text)
	for _, graf := range parts {
		if v, ok := c.htmlBlocks.Get(graf); ok {
			grafs = append(grafs, v)
			continue
		}
		var cuddledList string
		hasCuddled := false
		if c.extras.Has("cuddled-lists") {
			li := listItemRe.Search(graf+"\n", 0, -1)
			if li != nil {
				marker, _ := li.NamedGroup("marker")
				nextMarker, hasNext := li.NamedGroup("next_marker")
				markerOK := hasNext && marker != "" &&
					marker[len(marker)-1] == nextMarker[len(nextMarker)-1]
				if (markerOK || nextMarker == "") && len(li.Group(2)) <= 3 {
					start := li.Start()
					lst, err := c.doLists(graf[start:])
					if err != nil {
						return "", err
					}
					cuddledList = strings.TrimRight(lst, "\n")
					hasCuddled = true
					if cuddledListMatchRe.MatchString(cuddledList) != nil {
						graf = graf[:start]
					} else {
						graf = cuddledList
						cuddledList = ""
					}
				}
			}
		}
		g, err := c.runSpanGamut(graf)
		if err != nil {
			return "", err
		}
		graf = fmt.Sprintf("<p%s>%s</p>", c.htmlClassStrFromTag("p"), strings.TrimLeft(g, " \t"))
		grafs = append(grafs, graf)
		if hasCuddled && cuddledList != "" {
			grafs = append(grafs, cuddledList)
		}
	}
	return strings.Join(grafs, "\n\n"), nil
}

var cuddledListMatchRe = pyre.MustCompile(`^<(?:ul|ol).*?>`, 0)

func splitOn2PlusNewlines(text string) []string {
	return pyre.MustCompile(`\n{2,}`, 0).Split(text, 0)
}

// stripLinkDefinitions mirrors _strip_link_definitions.
func (c *Converter) stripLinkDefinitions(text string) (string, error) {
	lessThanTab := c.tabWidth - 1
	re := pyre.MustCompile(`
            ^[ ]{0,`+fmt.Sprint(lessThanTab)+`}\[(.+)\]:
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
            `, pyre.Verbose|pyre.MultiLine)
	return re.SubFunc(text, func(m *pyre.Match) string {
		id, url, title := m.Group(1), m.Group(2), m.Group(3)
		key := pyLower(id)
		encoded, _ := c.encodeAmpsAndAnglesErr(url)
		c.urls.Set(key, encoded)
		if title != "" {
			c.titles.Set(key, title)
		}
		return ""
	}), nil
}

// stripFootnoteDefinitions mirrors _strip_footnote_definitions.
func (c *Converter) stripFootnoteDefinitions(text string) (string, error) {
	lessThanTab := c.tabWidth - 1
	re := pyre.MustCompile(`
            ^[ ]{0,`+fmt.Sprint(lessThanTab)+`}\[\^(.+)\]:
            [ \t]*
            (
              (?:\s*.*\n+)
              (?:
                (?:[ ]{`+fmt.Sprint(c.tabWidth)+`} | \t)
                .*\n+
              )*
            )
            (?:(?=^[ ]{0,`+fmt.Sprint(c.tabWidth)+`}\S)|\Z)
            `, pyre.Verbose|pyre.MultiLine)
	return re.SubFunc(text, func(m *pyre.Match) string {
		id, txt := m.Group(1), m.Group(2)
		skipFirst := !strings.HasPrefix(txt, "\n")
		txt = dedent(txt, skipFirst)
		txt = pyStrip(txt)
		normedID := pyreSubAll(nonWordRe, id, "-")
		c.footnotes.Set(normedID, txt+"\n\n")
		return ""
	}), nil
}

var nonWordRe = pyre.MustCompile(`\W`, 0)

// addFootnotes mirrors _add_footnotes.
func (c *Converter) addFootnotes(text string) (string, error) {
	if c.footnotes.Len() == 0 {
		return text, nil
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
	// Sort the footnote ids by order of appearance in the footnotes dict.
	// The loop iterates the live slice: footnote markers found inside a
	// footnote body append to it, and the original sees those too.
	fnKeys := c.footnotes.Keys()
	sort.SliceStable(c.footnoteIDs, func(i, j int) bool {
		return indexOf(fnKeys, c.footnoteIDs[i]) < indexOf(fnKeys, c.footnoteIDs[j])
	})
	for i := 0; i < len(c.footnoteIDs); i++ {
		id := c.footnoteIDs[i]
		if i != 0 {
			footer = append(footer, "")
		}
		footer = append(footer, fmt.Sprintf(`<li id="fn-%s">`, id))
		fn, _ := c.footnotes.Get(id)
		block, err := c.runBlockGamut(fn)
		if err != nil {
			return "", err
		}
		marked, err := c.doFootnoteMarker(block)
		if err != nil {
			return "", err
		}
		footer = append(footer, marked)
		title, err := pyFormatPercent(c.footnoteTitle, i+1)
		if err != nil {
			// footnote_title must include the %d parameter
			title, _ = pyFormatPercent("Jump back to footnote %d in the text.", i+1)
		}
		backlink := fmt.Sprintf(`<a href="#fnref-%s" class="footnoteBackLink" title="%s">%s</a>`,
			id, title, c.footnoteReturnSymbol)
		last := footer[len(footer)-1]
		if strings.HasSuffix(last, "</p>") {
			footer[len(footer)-1] = strings.TrimSuffix(last, "</p>") + "&#160;" + backlink + "</p>"
		} else {
			footer = append(footer, fmt.Sprintf("\n<p>%s</p>", backlink))
		}
		footer = append(footer, "</li>")
	}
	footer = append(footer, "</ol>", "</div>")
	return text + "\n\n" + strings.Join(footer, "\n"), nil
}

func indexOf(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

// doFootnoteMarker mirrors _do_footnote_marker.
func (c *Converter) doFootnoteMarker(text string) (string, error) {
	re := pyre.MustCompile(`%s-(.*?)(?=</a></sup>)`, 0)
	re = re2(fmt.Sprintf(`%s-(.*?)(?=</a></sup>)`, c.footnoteMarker))
	return re.SubFunc(text, func(m *pyre.Match) string {
		normedID := m.Group(1)
		if _, ok := c.footnoteNums[normedID]; !ok {
			c.footnoteIDs = append(c.footnoteIDs, normedID)
			c.footnoteNums[normedID] = len(c.footnoteNums) + 1
		}
		return anyToString(c.footnoteNums[normedID])
	}), nil
}

func re2(pat string) *pyre.Regexp { return pyre.MustCompile(pat, 0) }
