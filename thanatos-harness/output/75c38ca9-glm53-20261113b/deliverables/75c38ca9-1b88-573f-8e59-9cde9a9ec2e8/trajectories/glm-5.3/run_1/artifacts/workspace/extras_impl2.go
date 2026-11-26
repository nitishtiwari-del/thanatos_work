package markdown2

// Implementations of the extras (part 2): numbering, pyshell, smarty-pants,
// strike, tables, tg-spoiler, underline, wavedrom, wiki-links, wiki-tables.

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------- numbering

type numberingExtra struct{ md *converter }

func (e *numberingExtra) name() string { return "numbering" }

func (e *numberingExtra) test(text string) bool { return true }

func (e *numberingExtra) run(text string) string {
	// First pass to define all the references
	regexDefns := mustCompileFlags(`
            \[\#(\w+)
            ([^@]*)
            @(\w+)
            ([^\]]*)\]
            `, pyX)
	regexSubs := mustCompile(`\[@(\w+)\s*\]`) // [@ref_id]
	counters := map[string]int{}
	references := map[string][2]any{}
	type repl struct {
		start, end int
		html       string
	}
	var replacements []repl
	for _, m := range regexDefns.findAll([]rune(text), 0) {
		counter := m.groupStr(1)
		textBefore := pyTrimSpace(m.groupStr(2))
		refID := m.groupStr(3)
		textAfter := m.groupStr(4)
		number := counters[counter]
		if number == 0 {
			number = 1
		}
		references[refID] = [2]any{number, counter}
		replacements = append(replacements, repl{m.start, m.end,
			fmt.Sprintf(`<figcaption class="%s" id="counter-ref-%s">%s%d%s</figcaption>`, counter, refID, textBefore, number, textAfter)})
		counters[counter] = number + 1
	}
	rs := []rune(text)
	for i := len(replacements) - 1; i >= 0; i-- {
		r := replacements[i]
		rs = spliceRunes(rs, r.start, r.end, []rune(r.html))
	}
	text = string(rs)

	// Second pass to replace the references with the right value of the
	// counter
	matches := regexSubs.findAll([]rune(text), 0)
	for i := len(matches) - 1; i >= 0; i-- {
		m := matches[i]
		var replStr string
		if ref, ok := references[m.groupStr(1)]; ok {
			replStr = fmt.Sprintf(`<a class="%s" href="#counter-ref-%s">%d</a>`, ref[1], m.groupStr(1), ref[0])
		} else {
			replStr = fmt.Sprintf(`<a class="%s" href="#counter-ref-%s">%s</a>`, m.groupStr(1), "countererror", "?"+m.groupStr(1)+"?")
		}
		if hasKey(e.md.extras, "smarty-pants") {
			replStr = strings.ReplaceAll(replStr, `"`, e.md.escapeTable.getMust(`"`))
		}
		rs := []rune(text)
		rs = spliceRunes(rs, m.start, m.end, []rune(replStr))
		text = string(rs)
	}
	return text
}

// ---------------------------------------------------------------- pyshell

type pyshellExtra struct{ md *converter }

func (e *pyshellExtra) name() string { return "pyshell" }

func (e *pyshellExtra) test(text string) bool { return strings.Contains(text, ">>>") }

func (e *pyshellExtra) run(text string) string {
	lessThanTab := e.md.tabWidth - 1
	pyshellBlockRe := mustCompileFlags(fmt.Sprintf(`
            ^([ ]{0,%d})>>>[ ].*\n
            ^(\1[^\S\n]*\S.*\n)*
            (?=^\1?\n|\Z)
            `, lessThanTab), pyM|pyX)
	return string(pyshellBlockRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(e.sub(m))
	}))
}

func (e *pyshellExtra) sub(m *pyMatch) string {
	if hasKey(e.md.extras, "fenced-code-blocks") {
		dedented := dedent(m.subtext(), 8, false)
		return e.md.extraClasses["fenced-code-blocks"].run("```pycon\n" + dedented + "```\n")
	}

	lines := pySplitLines([]rune(m.subtext()), false)
	lines = dedentLines(lines, 8, false)
	indent := strings.Repeat(" ", e.md.tabWidth)
	joined := indent + strings.Join(runesStrings(lines), "\n"+indent)
	return "\n" + joined + "\n"
}

func runesStrings(lines [][]rune) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = string(l)
	}
	return out
}

// ---------------------------------------------------------------- smarty pants

var (
	openingSingleQuoteRe = mustCompile(`(?<!\S)'(?=\S)`)
	openingDoubleQuoteRe = mustCompile(`(?<!\S)"(?=\S)`)
	closingSingleQuoteRe = mustCompile(`(?<=\S)'`)
	closingDoubleQuoteRe = mustCompile(`(?<=\S)"(?=(\s|,|;|\.|\?|!|$))`)
	apostropheYearRe     = mustCompile(`'(\d\d)(?=(\s|,|;|\.|\?|!|$))`)
)

var smartyContractions = []string{"tis", "twas", "twer", "neath", "o", "n",
	"round", "bout", "twixt", "nuff", "fraid", "sup"}

type smartyPantsExtra struct{ md *converter }

func newSmartyPantsExtra(md *converter, opts any) extra {
	return &smartyPantsExtra{md: md}
}

func (e *smartyPantsExtra) name() string { return "smarty-pants" }

func (e *smartyPantsExtra) test(text string) bool {
	for _, s := range []string{"'", `"`, "--", "...", ". . ."} {
		if strings.Contains(text, s) {
			return true
		}
	}
	return false
}

func (e *smartyPantsExtra) contractions(text string) string {
	text = string(apostropheYearRe.subStr([]rune(text), `&#8217;\1`))
	for _, c := range smartyContractions {
		text = strings.ReplaceAll(text, "'"+c, "&#8217;"+c)
		text = strings.ReplaceAll(text, "'"+pyCapitalize(c), "&#8217;"+pyCapitalize(c))
	}
	return text
}

func (e *smartyPantsExtra) run(text string) string {
	// Swap out inline HTML tags and comments so their attribute quotes
	// and `--` are left alone (#150). The placeholders are non-space, so
	// the quote rules see the same context around them as before.
	tags := newOrderedStrMap()
	text = string(sortaHTMLTokenizeRe.sub([]rune(text), func(m *pyMatch) []rune {
		key := hashText(m.subtext())
		tags.set(key, m.subtext())
		return []rune(key)
	}))

	if strings.Contains(text, "'") { // guard for perf
		text = e.contractions(text)
		text = string(openingSingleQuoteRe.subStr([]rune(text), "&#8216;"))
		text = string(closingSingleQuoteRe.subStr([]rune(text), "&#8217;"))
	}

	if strings.Contains(text, `"`) { // guard for perf
		text = string(openingDoubleQuoteRe.subStr([]rune(text), "&#8220;"))
		text = string(closingDoubleQuoteRe.subStr([]rune(text), "&#8221;"))
	}

	text = strings.ReplaceAll(text, "---", "&#8212;")
	text = strings.ReplaceAll(text, "--", "&#8211;")
	text = strings.ReplaceAll(text, "...", "&#8230;")
	text = strings.ReplaceAll(text, " . . . ", "&#8230;")
	text = strings.ReplaceAll(text, ". . .", "&#8230;")

	for _, kv := range tags.items() {
		text = strings.ReplaceAll(text, kv[0], kv[1])
	}
	return text
}

// ---------------------------------------------------------------- strike / underline / tg-spoiler

type strikeExtra struct{ md *converter }

func (e *strikeExtra) name() string { return "strike" }

func (e *strikeExtra) test(text string) bool { return strings.Contains(text, "~~") }

var strikeRe = mustCompileFlags(`~~(?=\S)(.+?)(?<=\S)~~`, pyS)

func (e *strikeExtra) run(text string) string {
	return string(strikeRe.subStr([]rune(text), `<s>\1</s>`))
}

type underlineExtra struct{ md *converter }

func (e *underlineExtra) name() string { return "underline" }

func (e *underlineExtra) test(text string) bool { return strings.Contains(text, "--") }

var underlineRe = mustCompileFlags(`(?<!<!)--(?!>)(?=\S)(.+?)(?<=\S)(?<!<!)--(?!>)`, pyS)

func (e *underlineExtra) run(text string) string {
	return string(underlineRe.subStr([]rune(text), `<u>\1</u>`))
}

type tgSpoilerExtra struct{ md *converter }

func (e *tgSpoilerExtra) name() string { return "tg-spoiler" }

func (e *tgSpoilerExtra) test(text string) bool { return strings.Contains(text, "||") }

var tgSpoilerRe = mustCompileFlags(`\|\|\s?(.+?)\s?\|\|`, pyS)

func (e *tgSpoilerExtra) run(text string) string {
	return string(tgSpoilerRe.subStr([]rune(text), `<tg-spoiler>\1</tg-spoiler>`))
}

// ---------------------------------------------------------------- tables

type tablesExtra struct{ md *converter }

func (e *tablesExtra) name() string { return "tables" }

func (e *tablesExtra) test(text string) bool { return true }

func (e *tablesExtra) run(text string) string {
	lessThanTab := e.md.tabWidth - 1
	tableRe := mustCompileFlags(fmt.Sprintf(`
                (?:(?<=\n)|\A\n?)

                ^[ ]{0,%d}
                (.*[|].*)[ ]*\n

                ^[ ]{0,%d}
                (
                    (?:  \|\ *:?-+:?\ *  )+  \|? \s?[ ]*\n
                    |
                    (?:  \ *:?-+:?\ *\|  )+  (?:  \ *:?-+:?\ *  )? \s?[ ]*\n
                )

                (
                    (?:
                        ^[ ]{0,%d}(?!\ )
                        .*\|.*[ ]*\n
                    )*
                )
            `, lessThanTab, lessThanTab, lessThanTab), pyM|pyX)
	return string(tableRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(e.sub(m))
	}))
}

// splitRow mirrors Tables._split_row.
func splitRow(row string) []string {
	row = pyTrimSpace(row)
	row = strings.TrimPrefix(row, "|")
	// An escaped final pipe belongs to the last cell, not the table border.
	if !strings.HasSuffix(row, `\|`) {
		row = strings.TrimSuffix(row, "|")
	}
	rowRunes := []rune(row)
	codeSpans := codeSpanRe.findAll(rowRunes, 0)
	codeStarts := map[int]bool{}
	codeEnds := map[int]bool{}
	for _, m := range codeSpans {
		codeStarts[m.groupStart(2)] = true
		codeEnds[m.end] = true
	}
	var cells []string
	start := 0
	for _, m := range pipeRe.findAll(rowRunes, 0) {
		pos := m.start
		if pos > 0 && rowRunes[pos-1] == '`' {
			// A pipe after an opening backtick delimiter stays in the cell.
			// A pipe after the matching closing delimiter is a cell border.
			if codeStarts[pos] || (!codeEnds[pos] && countRuneRange(rowRunes, 0, pos, '`')%2 == 1) {
				continue
			}
		}
		cells = append(cells, string(rowRunes[start:m.start]))
		start = m.end
	}
	cells = append(cells, string(rowRunes[start:]))
	out := make([]string, len(cells))
	for i, cell := range cells {
		out[i] = string(escapedPipeRe.subStr([]rune(pyTrimSpace(cell)), "|"))
	}
	return out
}

var pipeRe = mustCompile(`(?<!\\)\|`)
var escapedPipeRe = mustCompile(`\\\|`)

func countRuneRange(rs []rune, start, end int, c rune) int {
	n := 0
	for i := start; i < end; i++ {
		if rs[i] == c {
			n++
		}
	}
	return n
}

func (e *tablesExtra) sub(m *pyMatch) string {
	head, underline, body := m.groupStr(1), m.groupStr(2), m.groupStr(3)

	// Determine aligns for columns.
	delimiterCols := splitRow(underline)
	alignFromColIdx := map[int]string{}
	for colIdx, col := range delimiterCols {
		if col == "" {
			continue
		}
		if col[0] == ':' && col[len(col)-1] == ':' {
			alignFromColIdx[colIdx] = ` style="text-align:center;"`
		} else if col[0] == ':' {
			alignFromColIdx[colIdx] = ` style="text-align:left;"`
		} else if col[len(col)-1] == ':' {
			alignFromColIdx[colIdx] = ` style="text-align:right;"`
		}
	}

	// thead
	hlines := []string{
		"<table" + e.md.htmlClassStrFromTag("table") + ">",
		"<thead" + e.md.htmlClassStrFromTag("thead") + ">",
		"<tr>",
	}
	headerCols := splitRow(head)
	if len(headerCols) != len(delimiterCols) {
		return m.subtext()
	}
	columnCount := len(headerCols)
	for colIdx, col := range headerCols {
		align := ""
		if a, ok := alignFromColIdx[colIdx]; ok {
			align = a
		}
		hlines = append(hlines, fmt.Sprintf("  <th%s>%s</th>", align, e.md.runSpanGamut(col)))
	}
	hlines = append(hlines, "</tr>")
	hlines = append(hlines, "</thead>")

	// tbody
	body = strings.Trim(body, "\n")
	if body != "" {
		hlines = append(hlines, "<tbody>")
		for _, line := range strings.Split(body, "\n") {
			hlines = append(hlines, "<tr>")
			cols := splitRow(line)
			for len(cols) < columnCount {
				cols = append(cols, "")
			}
			cols = cols[:columnCount]
			for colIdx, col := range cols {
				align := ""
				if a, ok := alignFromColIdx[colIdx]; ok {
					align = a
				}
				hlines = append(hlines, fmt.Sprintf("  <td%s>%s</td>", align, e.md.runSpanGamut(col)))
			}
			hlines = append(hlines, "</tr>")
		}
		hlines = append(hlines, "</tbody>")
	}
	hlines = append(hlines, "</table>")

	return strings.Join(hlines, "\n") + "\n"
}

// ---------------------------------------------------------------- wiki tables

type wikiTablesExtra struct{ md *converter }

func (e *wikiTablesExtra) name() string { return "wiki-tables" }

func (e *wikiTablesExtra) test(text string) bool { return strings.Contains(text, "||") }

func (e *wikiTablesExtra) run(text string) string {
	lessThanTab := e.md.tabWidth - 1
	wikiTableRe := mustCompileFlags(fmt.Sprintf(`
            (?:(?<=\n\n)|\A\n?)
            ^([ ]{0,%d})\|\|.+?\|\|[ ]*\n
            (^\1\|\|.+?\|\|\n)*
            `, lessThanTab), pyM|pyX)
	return string(wikiTableRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(e.sub(m))
	}))
}

func (e *wikiTablesExtra) sub(m *pyMatch) string {
	ttext := pyTrimSpace(m.subtext())
	var rows [][]string
	for _, lineR := range pySplitLines([]rune(ttext), false) {
		line := pyTrimSpace(string(lineR))
		if len(line) >= 4 {
			line = pyTrimSpace(line[2 : len(line)-2])
		}
		var row []string
		for _, c := range wikiCellRe.split([]rune(line), -1) {
			row = append(row, pyTrimSpace(string(c)))
		}
		rows = append(rows, row)
	}

	var hlines []string
	addHline := func(line string, indents int) {
		hlines = append(hlines, strings.Repeat(e.md.tab, indents)+line)
	}
	// format_cell: `re.sub(r"^\s*~", "", cell).strip(" ")`
	formatCell := func(cell string) string {
		return e.md.runSpanGamut(pyStripChars(string(tildePrefixRe.subStr([]rune(cell), "")), " "))
	}

	addHline("<table"+e.md.htmlClassStrFromTag("table")+">", 0)
	// Check if first cell of first row is a header cell. If so, assume the
	// whole row is a header row.
	if len(rows) > 0 && len(rows[0]) > 0 && tildePrefixRe.match([]rune(rows[0][0]), 0) != nil {
		addHline("<thead"+e.md.htmlClassStrFromTag("thead")+">", 1)
		addHline("<tr>", 2)
		for _, cell := range rows[0] {
			addHline(fmt.Sprintf("<th>%s</th>", formatCell(cell)), 3)
		}
		addHline("</tr>", 2)
		addHline("</thead>", 1)
		// Only one header row allowed.
		rows = rows[1:]
	}
	// If no more rows, don't create a tbody.
	if len(rows) > 0 {
		addHline("<tbody>", 1)
		for _, row := range rows {
			addHline("<tr>", 2)
			for _, cell := range row {
				addHline(fmt.Sprintf("<td>%s</td>", formatCell(cell)), 3)
			}
			addHline("</tr>", 2)
		}
		addHline("</tbody>", 1)
	}
	addHline("</table>", 0)
	return strings.Join(hlines, "\n") + "\n"
}

var wikiCellRe = mustCompile(`(?<!\\)\|\|`)
var tildePrefixRe = mustCompile(`^\s*~`)

// ---------------------------------------------------------------- wiki links

var wikiLinkRe = mustCompileFlags(`\[\[([\w0-9_ -]+)\]\]`, pyU)

type wikiLinksExtra struct{ md *converter }

func (e *wikiLinksExtra) name() string { return "wiki-links" }

func (e *wikiLinksExtra) test(text string) bool { return strings.Contains(text, "[[") }

func (e *wikiLinksExtra) run(text string) string {
	return string(wikiLinkRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(e.sub(m))
	}))
}

func (e *wikiLinksExtra) buildURL(label string) string {
	baseURL := "/"
	endURL := "/"
	if o, ok := e.md.extras["wiki-links"]; ok {
		if m, ok := asMap(o); ok {
			if v, ok := m["base_url"]; ok {
				if s, ok := v.(string); ok {
					baseURL = s
				}
			}
			if v, ok := m["end_url"]; ok {
				if s, ok := v.(string); ok {
					endURL = s
				}
			}
		}
	}
	return baseURL + strings.ReplaceAll(label, " ", "_") + endURL
}

func (e *wikiLinksExtra) sub(m *pyMatch) string {
	label := pyTrimSpace(m.groupStr(1))
	if label == "" {
		// Nothing but whitespace between the brackets; leave it alone.
		return m.subtext()
	}
	url := strings.ReplaceAll(e.buildURL(label), `"`, "&quot;")
	htmlClass := "wikilink"
	if o, ok := e.md.extras["wiki-links"]; ok {
		if m, ok := asMap(o); ok {
			if v, ok := m["html_class"]; ok {
				if s, ok := v.(string); ok {
					htmlClass = s
				}
			}
		}
	}
	classStr := ""
	if htmlClass != "" {
		classStr = fmt.Sprintf(` class="%s"`, htmlClass)
	}
	link := fmt.Sprintf(`<a href="%s"%s>%s</a>`, url, classStr, label)
	// Hash the finished anchor so later stages (emphasis, escaping, ...)
	// don't mangle labels or URLs that contain "_" and friends.
	return e.md.hashSpan(link, nil)
}

// ---------------------------------------------------------------- wavedrom

type wavedromExtra struct{ md *converter }

func (e *wavedromExtra) name() string { return "wavedrom" }

func (e *wavedromExtra) test(text string) bool {
	m := fencedCodeBlockRe.search([]rune(text), 0)
	return m == nil || m.groupStr(2) == "wavedrom"
}

func (e *wavedromExtra) run(text string) string {
	return string(fencedCodeBlockRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(e.sub(m))
	}))
}

func (e *wavedromExtra) sub(m *pyMatch) string {
	// dedent the block for processing
	leadIndent, waves := e.md.uniformOutdent(m.groupStr(3), "", "")
	// default tags to wrap the wavedrom block in
	openTag, closeTag := "<script type=\"WaveDrom\">\n", "</script>"

	// The original would embed the SVG via the optional wavedrom package
	// here when prefer_embed_svg is set; without it the script tags are kept.

	// hash SVG to prevent <> chars being messed with
	e.md.escapeTable.set(waves, hashText(waves))

	return e.md.uniformIndent(
		fmt.Sprintf("\n%s%s%s\n", openTag, e.md.escapeTable.getMust(waves), closeTag),
		leadIndent, true, false)
}
