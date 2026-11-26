package markdown2

import (
	"fmt"
	"sort"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// ---- link-patterns ----

type linkPatternsExtra struct{ extrasCommon }

var basicLinkRe = pyre.MustCompile(`!?\[.*?\]\(.*?\)`, 0)

func (e *linkPatternsExtra) run(text string) (string, error) {
	c := e.md
	linkFromHash := newOrderedMap()
	for i, regex := range c.compiledPatterns {
		lp := c.linkPatterns[i]
		var replacements [][2]any // (span, href)
		for _, match := range regex.FindAll(text, 0, -1) {
			overlaps := false
			for _, item := range linkFromHash.Items() {
				if matchOverlapsSubstr(text, match, item.Key) {
					overlaps = true
					break
				}
			}
			if overlaps {
				continue
			}

			var href string
			if lp.expand != nil {
				href = lp.expand(match)
			} else {
				var err error
				href, err = match.Expand(lp.Href)
				if err != nil {
					return "", err
				}
			}
			replacements = append(replacements, [2]any{[2]int{match.Start(), match.End()}, href})
		}
		for j := len(replacements) - 1; j >= 0; j-- {
			span := replacements[j][0].([2]int)
			start, end := span[0], span[1]
			href := replacements[j][1].(string)

			// Do not match against links inside brackets.
			if pySubstr(text, start-1, start) == "[" && pySubstr(text, end, end+1) == "]" {
				continue
			}

			// Do not match against links in the standard markdown syntax.
			if pySubstr(text, start-2, start) == "](" || pySubstr(text, end, end+2) == `")` {
				continue
			}

			// Do not match against links which are escaped.
			if pySubstr(text, start-3, start) == `"""` && pySubstr(text, end, end+3) == `"""` {
				text = text[:start-3] + text[start:end] + text[end+3:]
				continue
			}

			// search the text for anything that looks like a link
			isInsideLink := false
			for _, linkRe := range []*pyre.Regexp{autoLinkRe, basicLinkRe} {
				for _, linkMatch := range linkRe.FindAll(text, 0, -1) {
					for g := 0; g <= linkMatch.NumGroups(); g++ {
						gStart, gEnd := linkMatch.Span(g)
						if gStart >= 0 && gEnd >= 0 && gStart <= start && end <= gEnd {
							isInsideLink = true
							break
						}
					}
					if isInsideLink {
						break
					}
				}
				if isInsideLink {
					break
				}
			}
			if isInsideLink {
				continue
			}

			escapedHref := strings.ReplaceAll(href, `"`, "&quot;")
			escapedHref = strings.ReplaceAll(escapedHref, "*", c.escapeTable.GetOr("*", ""))
			escapedHref = strings.ReplaceAll(escapedHref, "_", c.escapeTable.GetOr("_", ""))
			link := fmt.Sprintf(`<a href="%s">%s</a>`, escapedHref, pySubstr(text, start, end))
			hash := c.hashSpan(link, linkFromHash)
			text = text[:start] + hash + text[end:]
		}
	}
	for _, item := range linkFromHash.Items() {
		text = strings.ReplaceAll(text, item.Key, item.Val)
	}
	return text, nil
}

func (e *linkPatternsExtra) test(text string) bool { return true }

// matchOverlapsSubstr mirrors _match_overlaps_substr.
func matchOverlapsSubstr(text string, m *pyre.Match, substr string) bool {
	for _, span := range findSubstringSpans(substr, text) {
		start, end := span[0], span[1]
		if start <= m.Start() && m.Start() <= end {
			return true
		}
		if start <= m.End() && m.End() <= end {
			return true
		}
	}
	return false
}

// findSubstringSpans returns the spans of all (possibly overlapping is
// impossible for finditer) occurrences of substr in text, mirroring
// re.finditer(re.escape(substr), text).
func findSubstringSpans(substr, text string) [][2]int {
	if substr == "" {
		return [][2]int{{0, 0}}
	}
	var spans [][2]int
	start := 0
	for {
		idx := strings.Index(text[start:], substr)
		if idx < 0 {
			return spans
		}
		pos := start + idx
		spans = append(spans, [2]int{pos, pos + len(substr)})
		start = pos + 1
	}
}

// ---- markdown-in-html ----

type markdownInHTMLExtra struct{ extrasCommon }

func (e *markdownInHTMLExtra) run(text string) (string, error) {
	callback := func(block string) string {
		c := e.md
		indent, outdented := uniformOutdent(block, nil, nil)
		hashed := c.hashHTMLBlockStr(outdented, "", false)
		return c.uniformIndent(hashed, indent, true)
	}
	return c_strictTagBlockSub(e.md, text, blockTagsA, callback, true), nil
}

func c_strictTagBlockSub(c *Converter, text, tags string, cb func(string) string, allowIndent bool) string {
	return c.strictTagBlockSub(text, tags, cb, allowIndent)
}

func (e *markdownInHTMLExtra) test(text string) bool { return true }

// ---- markdown-file-links ----

type markdownFileLinksExtra struct{ linkProcessor }

func (e *markdownFileLinksExtra) test(text string) bool {
	return e.linkProcessor.test(text) && strings.Contains(text, ".md")
}

func (e *markdownFileLinksExtra) run(text string) (string, error) {
	c := e.md
	if float64(StageLinks) > c.order && c.order > float64(StageLinkDefs) &&
		dictBoolDefault(e.options, "link_defs") {
		for _, item := range c.urls.Items() {
			if strings.HasSuffix(item.Val, ".md") {
				c.urls.Set(item.Key, strings.TrimSuffix(item.Val, ".md")+".html")
			}
		}
	}
	return e.linkProcessor.run(text)
}

func (e *markdownFileLinksExtra) parseInlineAnchorOrImageHook(p *linkProcessor, text, linkText string, startIdx int) (string, string, string, int, bool) {
	t, url, title, endIdx, ok := p.parseInlineAnchorOrImage(text, linkText, startIdx)
	if !ok || url == "" || !strings.HasSuffix(url, ".md") {
		// return None for invalid markup, or links that don't end with '.md'
		// so that we don't touch them, and other extras can process them freely
		return "", "", "", 0, false
	}
	url = strings.TrimSuffix(url, ".md") + ".html"
	return t, url, title, endIdx, true
}

// ---- middle-word-em ----

type middleWordEmExtra struct {
	extrasCommon
	middleWordEmRe *pyre.Regexp
	underscoreHash string
	starHash       string
}

func (e *middleWordEmExtra) init() {
	c := e.md
	escapedHashes := make([]string, 0)
	for _, item := range c.escapeTable.Items() {
		escapedHashes = append(escapedHashes, escapeReForAlter(item.Val))
	}
	escaped := strings.Join(escapedHashes, "|")
	pat := fmt.Sprintf(`
            (?<!^)         # To be middle of a word, it cannot be at the start of the input
            (?<![*_\W])    # cannot be preceeded by em char or non word char (must be in middle of word)
            (?<!%s)        # cannot be preceeded by a hashed escape char either
            ([*_])         # em char
            (?=\S)         # must be followed by non-whitespace char
            (?!
                [*_]|$|\W  # cannot be followed by another em char, EOF or a non-word char
                |%s        # Also cannot be followed by any of the escaped non-word chars
            )
            `, escaped, escaped)
	e.middleWordEmRe = pyre.MustCompile(pat, pyre.Verbose|pyre.MultiLine)
	e.underscoreHash = hashText("middle-word-em_")
	e.starHash = hashText("middle-word-em*")
}

// escapeReForAlter escapes a string for use inside an alternation.
func escapeReForAlter(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '.', '+', '*', '?', '(', ')', '[', ']', '{', '}', '^', '$', '|', '\\':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (e *middleWordEmExtra) run(text string) (string, error) {
	if e.optBool("allowed", true) {
		// if middle word em is allowed, do nothing
		return text, nil
	}
	c := e.md
	if c.order < float64(c.stage) {
		text = e.middleWordEmRe.SubFunc(text, e.sub)
	}
	if c.order > float64(c.stage) {
		text = strings.ReplaceAll(text, e.underscoreHash, "_")
		text = strings.ReplaceAll(text, e.starHash, "*")
	}
	return text, nil
}

func (e *middleWordEmExtra) sub(m *pyre.Match) string {
	syntax := m.Group(1)
	if syntax == "_" {
		return e.underscoreHash
	}
	return e.starHash
}

func (e *middleWordEmExtra) test(text string) bool {
	if strings.Count(text, "*") > 1 || strings.Count(text, "_") > 1 {
		return true
	}
	return md5LowerRe.Search(text, 0, -1) != nil
}

// ---- numbering ----

type numberingExtra struct{ extrasCommon }

var (
	numberingDefnsRe = pyre.MustCompile(`
            \[\#(\w+) # the counter.  Open square plus hash plus a word \1
            ([^@]*)   # Some optional characters, that aren't an @. \2
            @(\w+)       # the id.  Should this be normed? \3
            ([^\]]*)\]   # The rest of the text up to the terminating ] \4
            `, pyre.Verbose)
	numberingSubsRe = pyre.MustCompile(`\[@(\w+)\s*\]`, 0)
)

func (e *numberingExtra) run(text string) (string, error) {
	c := e.md
	counters := map[string]int{}
	references := map[string][2]any{}
	type repl struct {
		start int
		html  string
		end   int
	}
	var replacements []repl
	for _, match := range numberingDefnsRe.FindAll(text, 0, -1) {
		if match.NumGroups() != 4 {
			continue
		}
		counter := match.Group(1)
		textBefore := pyStrip(match.Group(2))
		refID := match.Group(3)
		textAfter := match.Group(4)
		number := 1
		if n, ok := counters[counter]; ok {
			number = n
		}
		references[refID] = [2]any{number, counter}
		definitionHTML := fmt.Sprintf(`<figcaption class="%s" id="counter-ref-%s">%s%s%s</figcaption>`,
			counter, refID, textBefore, anyToString(number), textAfter)
		replacements = append(replacements, repl{match.Start(), definitionHTML, match.End()})
		counters[counter] = number + 1
	}
	for i := len(replacements) - 1; i >= 0; i-- {
		r := replacements[i]
		text = text[:r.start] + r.html + text[r.end:]
	}

	// Second pass to replace the references with the right value of the counter
	var subs []*pyre.Match
	for _, match := range numberingSubsRe.FindAll(text, 0, -1) {
		subs = append(subs, match)
	}
	for i := len(subs) - 1; i >= 0; i-- {
		match := subs[i]
		var replHTML string
		if ref, ok := references[match.Group(1)]; ok {
			number, _ := ref[0].(int)
			counter, _ := ref[1].(string)
			replHTML = fmt.Sprintf(`<a class="%s" href="#counter-ref-%s">%s</a>`,
				counter, match.Group(1), anyToString(number))
		} else {
			replHTML = fmt.Sprintf(`<a class="%s" href="#counter-ref-%s">%s</a>`,
				match.Group(1), "countererror", "?"+match.Group(1)+"?")
		}
		if c.extras.Has("smarty-pants") {
			replHTML = strings.ReplaceAll(replHTML, `"`, c.escapeTable.GetOr(`"`, ""))
		}
		text = text[:match.Start()] + replHTML + text[match.End():]
	}
	return text, nil
}

func (e *numberingExtra) test(text string) bool { return true }

// ---- pyshell ----

type pyshellExtra struct{ extrasCommon }

func (e *pyshellExtra) test(text string) bool {
	return strings.Contains(text, ">>>")
}

func (e *pyshellExtra) run(text string) (string, error) {
	c := e.md
	lessThanTab := c.tabWidth - 1
	re := pyre.MustCompile(`
            ^([ ]{0,`+fmt.Sprint(lessThanTab)+`})>>>[ ].*\n  # first line
            ^(\1[^\S\n]*\S.*\n)*    # any number of subsequent lines with at least one character
            (?=^\1?\n|\Z)           # ends with a blank line or end of document
            `, pyre.MultiLine|pyre.Verbose)
	return re.SubFunc(text, e.sub), nil
}

func (e *pyshellExtra) sub(m *pyre.Match) string {
	c := e.md
	if c.extras.Has("fenced-code-blocks") {
		dedented := dedent(m.Text(), false)
		fcb, ok := c.extraClasses["fenced-code-blocks"]
		if !ok {
			return m.Text()
		}
		out, err := fcb.run("```pycon\n" + dedented + "```\n")
		if err != nil {
			return m.Text()
		}
		return out
	}
	lines := pySplitLines(m.Text(), false)
	lines = dedentLines(lines)
	indent := strings.Repeat(" ", c.tabWidth)
	return "\n" + indent + strings.Join(lines, "\n"+indent) + "\n"
}

// ---- smarty-pants ----

type smartyPantsExtra struct{ extrasCommon }

var (
	openingSingleQuoteRe = pyre.MustCompile(`(?<!\S)'(?=\S)`, 0)
	openingDoubleQuoteRe = pyre.MustCompile(`(?<!\S)"(?=\S)`, 0)
	closingSingleQuoteRe = pyre.MustCompile(`(?<=\S)'`, 0)
	closingDoubleQuoteRe = pyre.MustCompile(`(?<=\S)"(?=(\s|,|;|\.|\?|!|$))`, 0)
	apostropheYearRe     = pyre.MustCompile(`'(\d\d)(?=(\s|,|;|\.|\?|!|$))`, 0)
)

var smartyContractions = []string{"tis", "twas", "twer", "neath", "o", "n",
	"round", "bout", "twixt", "nuff", "fraid", "sup"}

func (e *smartyPantsExtra) contractions(text string) string {
	text = apostropheYearRe.SubFunc(text, func(m *pyre.Match) string {
		return "&#8217;" + m.Group(1)
	})
	for _, c := range smartyContractions {
		text = strings.ReplaceAll(text, "'"+c, "&#8217;"+c)
		text = strings.ReplaceAll(text, "'"+titleCase(c), "&#8217;"+titleCase(c))
	}
	return text
}

func (e *smartyPantsExtra) run(text string) (string, error) {
	// Swap out inline HTML tags and comments so their attribute quotes
	// and `--` are left alone (#150).
	tags := newOrderedMap()
	text = sortaHTMLTokenizeRe.SubFunc(text, func(m *pyre.Match) string {
		key := hashText(m.Group(0))
		tags.Set(key, m.Group(0))
		return key
	})

	if strings.Contains(text, "'") { // guard for perf
		text = e.contractions(text)
		text = openingSingleQuoteRe.SubFunc(text, func(*pyre.Match) string { return "&#8216;" })
		text = closingSingleQuoteRe.SubFunc(text, func(*pyre.Match) string { return "&#8217;" })
	}

	if strings.Contains(text, `"`) { // guard for perf
		text = openingDoubleQuoteRe.SubFunc(text, func(*pyre.Match) string { return "&#8220;" })
		text = closingDoubleQuoteRe.SubFunc(text, func(*pyre.Match) string { return "&#8221;" })
	}

	text = strings.ReplaceAll(text, "---", "&#8212;")
	text = strings.ReplaceAll(text, "--", "&#8211;")
	text = strings.ReplaceAll(text, "...", "&#8230;")
	text = strings.ReplaceAll(text, " . . . ", "&#8230;")
	text = strings.ReplaceAll(text, ". . .", "&#8230;")

	for _, item := range tags.Items() {
		text = strings.ReplaceAll(text, item.Key, item.Val)
	}
	return text, nil
}

func (e *smartyPantsExtra) test(text string) bool {
	for _, i := range []string{"'", `"`, "--", "...", ". . ."} {
		if strings.Contains(text, i) {
			return true
		}
	}
	return false
}

// ---- strike ----

type strikeExtra struct{ extrasCommon }

var strikeRe = pyre.MustCompile(`~~(?=\S)(.+?)(?<=\S)~~`, pyre.DotAll)

func (e *strikeExtra) run(text string) (string, error) {
	return strikeRe.Sub(text, `<s>\1</s>`)
}

func (e *strikeExtra) test(text string) bool { return strings.Contains(text, "~~") }

// ---- underline ----

type underlineExtra struct{ extrasCommon }

var underlineRe = pyre.MustCompile(`(?<!<!)--(?!>)(?=\S)(.+?)(?<=\S)(?<!<!)--(?!>)`, pyre.DotAll)

func (e *underlineExtra) run(text string) (string, error) {
	return underlineRe.Sub(text, `<u>\1</u>`)
}

func (e *underlineExtra) test(text string) bool { return strings.Contains(text, "--") }

// ---- tg-spoiler ----

type tgSpoilerExtra struct{ extrasCommon }

var tgSpoilerRe = pyre.MustCompile(`\|\|\s?(.+?)\s?\|\|`, pyre.DotAll)

func (e *tgSpoilerExtra) run(text string) (string, error) {
	return tgSpoilerRe.Sub(text, `<tg-spoiler>\1</tg-spoiler>`)
}

func (e *tgSpoilerExtra) test(text string) bool { return strings.Contains(text, "||") }

// ---- tables ----

type tablesExtra struct{ extrasCommon }

func (e *tablesExtra) run(text string) (string, error) {
	c := e.md
	lessThanTab := c.tabWidth - 1
	tableRe := pyre.MustCompile(`
                (?:(?<=\n)|\A\n?)             # leading blank line

                ^[ ]{0,`+fmt.Sprint(lessThanTab)+`}                      # allowed whitespace
                (.*[|].*)[ ]*\n                   # $1: header row (at least one pipe)

                ^[ ]{0,`+fmt.Sprint(lessThanTab)+`}                      # allowed whitespace
                (                               # $2: underline row
                    (?:  \|\ *:?-+:?\ *  )+  \|? \s?[ ]*\n
                    |
                    (?:  \ *:?-+:?\ *\|  )+  (?:  \ *:?-+:?\ *  )? \s?[ ]*\n
                )

                (                               # $3: data rows
                    (?:
                        ^[ ]{0,`+fmt.Sprint(lessThanTab)+`}(?!\ )         # ensure line begins with 0 to less_than_tab spaces
                        .*\|.*[ ]*\n
                    )*
                )
            `, pyre.MultiLine|pyre.Verbose)
	return tableRe.SubFunc(text, e.sub), nil
}

func (e *tablesExtra) test(text string) bool { return strings.Contains(text, "|") }

var tablePipeRe = pyre.MustCompile(`(?<!\\)\|`, 0)
var tableEscapedPipeRe = pyre.MustCompile(`\\\|`, 0)
var tableLeadingTildeRe = pyre.MustCompile(`^\s*~`, 0)

// splitRow mirrors Tables._split_row.
func (e *tablesExtra) splitRow(row string) []string {
	c := e.md
	row = pyStrip(row)
	row = pyRemovePrefix(row, "|")
	// An escaped final pipe belongs to the last cell, not the table border.
	if !strings.HasSuffix(row, `\|`) {
		row = pyRemoveSuffix(row, "|")
	}
	var codeSpans []*pyre.Match
	for _, m := range codeSpanRe.FindAll(row, 0, -1) {
		codeSpans = append(codeSpans, m)
	}
	codeStarts := map[int]bool{}
	codeEnds := map[int]bool{}
	for _, m := range codeSpans {
		codeStarts[m.StartOf(2)] = true
		codeEnds[m.End()] = true
	}
	cells := []string{}
	start := 0
	for _, m := range tablePipeRe.FindAll(row, 0, -1) {
		pos := m.Start()
		if pos > 0 && row[pos-1] == '`' {
			if codeStarts[pos] || (!codeEnds[pos] && strings.Count(row[:pos], "`")%2 == 1) {
				continue
			}
		}
		cells = append(cells, row[start:m.Start()])
		start = m.End()
	}
	cells = append(cells, row[start:])
	out := make([]string, len(cells))
	for i, cell := range cells {
		out[i] = tableEscapedPipeRe.SubFunc(pyStrip(cell), func(mm *pyre.Match) string { return "|" })
	}
	_ = c
	return out
}

func (e *tablesExtra) sub(m *pyre.Match) string {
	c := e.md
	head, underline, body := m.Group(1), m.Group(2), m.Group(3)

	// Determine aligns for columns.
	delimiterCols := e.splitRow(underline)
	alignFromColIdx := map[int]string{}
	for colIdx, col := range delimiterCols {
		switch {
		case len(col) > 0 && col[0] == ':' && col[len(col)-1] == ':':
			alignFromColIdx[colIdx] = ` style="text-align:center;"`
		case len(col) > 0 && col[0] == ':':
			alignFromColIdx[colIdx] = ` style="text-align:left;"`
		case len(col) > 0 && col[len(col)-1] == ':':
			alignFromColIdx[colIdx] = ` style="text-align:right;"`
		}
	}

	hlines := []string{
		"<table" + c.htmlClassStrFromTag("table") + ">",
		"<thead" + c.htmlClassStrFromTag("thead") + ">",
		"<tr>",
	}
	headerCols := e.splitRow(head)
	if len(headerCols) != len(delimiterCols) {
		return m.Text()
	}
	columnCount := len(headerCols)
	for colIdx, col := range headerCols {
		align, _ := alignFromColIdx[colIdx]
		hlines = append(hlines, fmt.Sprintf("  <th%s>%s</th>", align, c.runSpanGamutOr(col)))
	}
	hlines = append(hlines, "</tr>", "</thead>")

	body = strings.Trim(body, "\n")
	if body != "" {
		hlines = append(hlines, "<tbody>")
		for _, line := range strings.Split(body, "\n") {
			hlines = append(hlines, "<tr>")
			cols := e.splitRow(line)
			for len(cols) < columnCount {
				cols = append(cols, "")
			}
			cols = cols[:columnCount]
			for colIdx, col := range cols {
				align, _ := alignFromColIdx[colIdx]
				hlines = append(hlines, fmt.Sprintf("  <td%s>%s</td>", align, c.runSpanGamutOr(col)))
			}
			hlines = append(hlines, "</tr>")
		}
		hlines = append(hlines, "</tbody>")
	}
	hlines = append(hlines, "</table>")

	return strings.Join(hlines, "\n") + "\n"
}

// ---- wiki-links ----

type wikiLinksExtra struct{ extrasCommon }

var wikiLinkRe = pyre.MustCompile(`\[\[([\w0-9_ -]+)\]\]`, pyre.Unicode)

func (e *wikiLinksExtra) run(text string) (string, error) {
	if _, err := e.dictOptions(); err != nil {
		return "", err
	}
	return wikiLinkRe.SubFunc(text, e.sub), nil
}

func (e *wikiLinksExtra) sub(m *pyre.Match) string {
	c := e.md
	label := pyStrip(m.Group(1))
	if label == "" {
		// Nothing but whitespace between the brackets; leave it alone.
		return m.Group(0)
	}
	url := strings.ReplaceAll(e.buildURL(label), `"`, "&quot;")
	htmlClass := e.optString("html_class", "wikilink")
	classStr := ""
	if htmlClass != "" {
		classStr = fmt.Sprintf(` class="%s"`, htmlClass)
	}
	link := fmt.Sprintf(`<a href="%s"%s>%s</a>`, url, classStr, label)
	// Hash the finished anchor so later stages don't mangle it.
	return c.hashSpan(link, nil)
}

func (e *wikiLinksExtra) buildURL(label string) string {
	baseURL := e.optString("base_url", "/")
	endURL := e.optString("end_url", "/")
	return baseURL + strings.ReplaceAll(label, " ", "_") + endURL
}

func (e *wikiLinksExtra) test(text string) bool { return strings.Contains(text, "[[") }

// ---- wiki-tables ----

type wikiTablesExtra struct{ extrasCommon }

func (e *wikiTablesExtra) run(text string) (string, error) {
	c := e.md
	lessThanTab := c.tabWidth - 1
	re := pyre.MustCompile(`
            (?:(?<=\n\n)|\A\n?)            # leading blank line
            ^([ ]{0,`+fmt.Sprint(lessThanTab)+`})\|\|.+?\|\|[ ]*\n  # first line
            (^\1\|\|.+?\|\|\n)*        # any number of subsequent lines
            `, pyre.MultiLine|pyre.Verbose)
	return re.SubFunc(text, e.sub), nil
}

var wikiCellSplitRe = pyre.MustCompile(`(?<!\\)\|\|`, 0)

func (e *wikiTablesExtra) sub(m *pyre.Match) string {
	c := e.md
	ttext := pyStrip(m.Text())
	var rows [][]string
	for _, line := range pySplitLines(ttext, false) {
		line = pyStrip(pySubstr(pyStrip(line), 2, len(pyStrip(line))-2))
		var row []string
		for _, cellStr := range wikiCellSplitRe.Split(line, 0) {
			row = append(row, pyStrip(cellStr))
		}
		rows = append(rows, row)
	}

	hlines := []string{}
	addHline := func(line string, indents int) {
		hlines = append(hlines, strings.Repeat(c.tab, indents)+line)
	}
	formatCell := func(text string) string {
		return c.runSpanGamutOr(pyStrip(tableLeadingTildeRe.SubFunc(pyStripChars(text, " "), func(*pyre.Match) string { return "" })))
	}

	addHline("<table"+c.htmlClassStrFromTag("table")+">", 0)
	// Check if first cell of first row is a header cell. If so, assume the whole row is a header row.
	if len(rows) > 0 && len(rows[0]) > 0 && tableLeadingTildeRe.MatchString(rows[0][0]) != nil {
		addHline("<thead"+c.htmlClassStrFromTag("thead")+">", 1)
		addHline("<tr>", 2)
		for _, cell := range rows[0] {
			addHline("<th>"+formatCell(cell)+"</th>", 3)
		}
		addHline("</tr>", 2)
		addHline("</thead>", 1)
		// Only one header row allowed.
		rows = rows[1:]
	}
	if len(rows) > 0 {
		addHline("<tbody>", 1)
		for _, row := range rows {
			addHline("<tr>", 2)
			for _, cell := range row {
				addHline("<td>"+formatCell(cell)+"</td>", 3)
			}
			addHline("</tr>", 2)
		}
		addHline("</tbody>", 1)
	}
	addHline("</table>", 0)
	return strings.Join(hlines, "\n") + "\n"
}

func (e *wikiTablesExtra) test(text string) bool { return strings.Contains(text, "||") }

// keep sort imported for future use in this file
var _ = sort.Strings
