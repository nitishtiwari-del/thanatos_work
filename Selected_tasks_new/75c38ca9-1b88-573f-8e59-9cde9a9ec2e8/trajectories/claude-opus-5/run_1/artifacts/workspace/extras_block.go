package markdown2

import (
	"errors"
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

// ---- admonitions

const admonitionNames = `admonition|attention|caution|danger|error|hint|important|note|tip|warning`

var admonitionsRe = pyre.MustCompile(`
        ^(\ *)\.\.\ (`+admonitionNames+`)::\ *                # $1 leading indent, $2 the admonition
        (.*)?                                # $3 admonition title
        ((?:\s*\n\1\ {3,}.*)+?)              # $4 admonition body (required)
        (?=\s*(?:\Z|\n{4,}|\n\1?\ {0,2}\S))  # until EOF, 3 blank lines or something less indented
        `, pyre.IgnoreCase|pyre.Multiline|pyre.Verbose)

type admonitions struct{ md *Converter }

var admonitionsDef = &extraDef{
	name:   "admonitions",
	before: []orderRef{atStage(stageBlockGamut), atStage(stageLinkDefs)},
	create: func(c *Converter, _ any) extra { return &admonitions{md: c} },
}

func (e *admonitions) test(text string) bool {
	return admonitionsRe.Find(text, 0) != nil
}

func (e *admonitions) run(text string) string {
	return admonitionsRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		leadIndent, name, title, body := m.Group(1), m.Group(2), m.Group(3), m.Group(4)

		admonitionType := "<strong>" + name + "</strong>"

		class := "admonition"
		if strings.ToLower(name) != "admonition" {
			class = "admonition " + strings.ToLower(name)
		}

		if title != "" {
			title = "<em>" + title + "</em>"
		}

		_, outdented := uniformOutdent(body, nil, nil)
		body = e.md.runBlockGamut("\n" + outdented + "\n")

		admonition := uniformIndent(
			fmt.Sprintf("%s\n%s\n\n%s\n", admonitionType, title, body), e.md.tab, false, false)
		admonition = fmt.Sprintf("<aside class=\"%s\">\n%s</aside>", class, admonition)
		return uniformIndent(admonition, leadIndent, false, false)
	})
}

// ---- alerts

var alertRe = pyre.MustCompile(`
        <blockquote>\s*
        <p>
        \[!(?P<type>NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]
        (?P<closing_tag></p>[ \t]*\n?)?
        (?P<contents>[\s\S]+?)
        </blockquote>
    `, pyre.Verbose)

type alerts struct{ md *Converter }

var alertsDef = &extraDef{
	name:   "alerts",
	after:  []orderRef{atStage(stageBlockQuotes)},
	create: func(c *Converter, _ any) extra { return &alerts{md: c} },
}

func (e *alerts) test(text string) bool { return strings.Contains(text, "<blockquote>") }

func (e *alerts) run(text string) string {
	return alertRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		typ := strings.ToLower(m.Named("type"))
		heading := "<em>" + pyTitle(m.Named("type")) + "</em>"
		contents := pyStrip(m.Named("contents"))
		if _, ok := m.NamedOK("closing_tag"); ok && m.Named("closing_tag") != "" {
			return fmt.Sprintf("<div class=\"alert %s\">\n%s\n%s\n</div>", typ, heading, contents)
		}
		return fmt.Sprintf("<div class=\"alert %s\">\n%s\n<p>%s\n</div>", typ, heading, contents)
	})
}

// ---- fenced-code-blocks

var fencedCodeBlockRe = pyre.MustCompile(`
        (?:\n+|\A\n?|(?<=\n))
        (^[ \t]*`+"`{3,}"+`)\s{0,99}?([\w+-]+)?\s{0,99}?\n  # $1 = opening fence (captured for back-referencing), $2 = optional lang
        (.*?)                             # $3 = code block content
        \1[ \t]*\n                      # closing fence
        `, pyre.Multiline|pyre.Verbose|pyre.DotAll)

var trailingNewlinesRe = pyre.MustCompile(`\n*$`, 0)

type fencedCodeBlocks struct {
	md   *Converter
	name string
	// tags returns the opening and closing tags wrapping the code block.
	tags func(lexerName string) (string, string)
}

var fencedCodeBlocksDef = &extraDef{
	name:   "fenced-code-blocks",
	before: []orderRef{atStage(stageLinkDefs), atStage(stageBlockGamut)},
	after:  []orderRef{atStage(stagePreprocess)},
	create: func(c *Converter, _ any) extra { return newFencedCodeBlocks(c, "fenced-code-blocks") },
}

func newFencedCodeBlocks(c *Converter, name string) *fencedCodeBlocks {
	e := &fencedCodeBlocks{md: c, name: name}
	e.tags = e.defaultTags
	return e
}

func (e *fencedCodeBlocks) test(text string) bool {
	if !strings.Contains(text, "```") {
		return false
	}
	if e.md.stage == stagePreprocess && e.md.safeMode == "" {
		// If safe mode is off then run before HASH_HTML and don't worry
		// about the tags getting messed up.
		return true
	}
	if e.md.stage == stageLinkDefs && e.md.safeMode != "" {
		// If safe mode is on then run after HASH_HTML is done.
		return true
	}
	return e.md.stage == stageBlockGamut
}

func (e *fencedCodeBlocks) defaultTags(lexerName string) (string, string) {
	preClass := e.md.htmlClassStrFromTag("pre")
	codeClass := ""
	if e.md.hasExtra("highlightjs-lang") && lexerName != "" {
		codeClass = fmt.Sprintf(` class="%s language-%s"`, lexerName, lexerName)
	} else {
		codeClass = e.md.htmlClassStrFromTag("code")
	}
	return fmt.Sprintf("<pre%s><code%s>", preClass, codeClass), "</code></pre>"
}

func (e *fencedCodeBlocks) sub(m *pyre.Match) string {
	lexerName := m.Group(2)
	codeblock := dropLastRune(m.Group(3)) // drop one trailing newline

	// Preserve the newlines that surrounded the code block.
	leadingNewlines := m.Str[m.Start():m.StartOf(1)]
	trailingNewlines := trailingNewlinesRe.Find(m.Group(0), 0).Group(0)

	// Fenced code blocks need to be outdented before encoding, then the
	// indent is reapplied.
	fence := m.Group(1)
	leadingIndent := strings.Repeat(" ", len(fence)-len(strings.TrimLeft(fence, " \t")))
	if codeblock != "" {
		// Only run the codeblock through the outdenter if not empty.
		leadingIndent, codeblock = uniformOutdent(codeblock, nil, &leadingIndent)
	}

	codeblock = e.md.encodeCode(codeblock)

	open, close := e.tags(lexerName)
	return leadingNewlines + leadingIndent + open + codeblock + "\n" + leadingIndent + close + trailingNewlines
}

func (e *fencedCodeBlocks) run(text string) string {
	return fencedCodeBlockRe.ReplaceFunc(text, -1, e.sub)
}

func dropLastRune(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return string(r[:len(r)-1])
}

// ---- mermaid

var mermaidDef = &extraDef{
	name:   "mermaid",
	before: []orderRef{atExtra("fenced-code-blocks")},
	create: func(c *Converter, _ any) extra {
		e := newFencedCodeBlocks(c, "mermaid")
		base := e.tags
		e.tags = func(lexerName string) (string, string) {
			if lexerName == "mermaid" {
				return `<pre class="mermaid-pre"><div class="mermaid">`, "</div></pre>"
			}
			return base(lexerName)
		}
		return e
	},
}

// ---- wavedrom

type wavedrom struct {
	md      *Converter
	options map[string]any
}

var wavedromDef = &extraDef{
	name:   "wavedrom",
	before: []orderRef{atStage(stageCodeBlocks), atExtra("fenced-code-blocks")},
	create: func(c *Converter, options any) extra {
		return &wavedrom{md: c, options: extraOptions(options)}
	},
}

func (e *wavedrom) test(text string) bool {
	m := fencedCodeBlockRe.Find(text, 0)
	return m == nil || m.Group(2) == "wavedrom"
}

func (e *wavedrom) run(text string) string {
	return fencedCodeBlockRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		// Dedent the block for processing.
		leadIndent, waves := uniformOutdent(m.Group(3), nil, nil)
		// The wavedrom library is not available, so the diagram is left for
		// the browser to render.
		openTag, closeTag := "<script type=\"WaveDrom\">\n", "</script>"

		// Hash the block to prevent <> chars being messed with.
		e.md.escapeTable.Set(waves, hashText(waves))
		hashed, _ := e.md.escapeTable.Get(waves)
		return uniformIndent(fmt.Sprintf("\n%s%s%s\n", openTag, hashed, closeTag), leadIndent, true, false)
	})
}

// ---- latex

type latex struct{ md *Converter }

var latexDef = &extraDef{
	name:   "latex",
	before: []orderRef{atStage(stageCodeBlocks), atExtra("fenced-code-blocks")},
	create: func(c *Converter, _ any) extra { return &latex{md: c} },
}

func (e *latex) test(string) bool { return true }

// errLatexPackage mirrors the ImportError the original raises when the
// optional latex2mathml package is missing.
var errLatexPackage = errors.New(`The "latex" extra requires the "latex2mathml" package to be installed.`)

func (e *latex) run(string) string {
	fail(errLatexPackage)
	return ""
}

// ---- pyshell

type pyShell struct{ md *Converter }

var pyShellDef = &extraDef{
	name:   "pyshell",
	after:  []orderRef{atStage(stageLists)},
	create: func(c *Converter, _ any) extra { return &pyShell{md: c} },
}

func (e *pyShell) test(text string) bool { return strings.Contains(text, ">>>") }

func (e *pyShell) sub(m *pyre.Match) string {
	if e.md.hasExtra("fenced-code-blocks") {
		dedented := dedent(m.Group(0), 8, false)
		return e.md.extraClasses["fenced-code-blocks"].run("```pycon\n" + dedented + "```\n")
	}

	lines := pySplitLines(m.Group(0), false)
	dedentLines(lines, 8, false)
	indent := strings.Repeat(" ", e.md.tabWidth)
	return "\n" + indent + strings.Join(lines, "\n"+indent) + "\n"
}

var memoPyShellBlock = map[int]*pyre.Regexp{}

func pyShellBlockRe(lessThanTab int) *pyre.Regexp {
	if re, ok := memoPyShellBlock[lessThanTab]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`
            ^([ ]{0,%d})>>>[ ].*\n  # first line
            ^(\1[^\S\n]*\S.*\n)*    # any number of subsequent lines with at least one character
            (?=^\1?\n|\Z)           # ends with a blank line or end of document
            `, lessThanTab), pyre.Multiline|pyre.Verbose)
	memoPyShellBlock[lessThanTab] = re
	return re
}

func (e *pyShell) run(text string) string {
	return pyShellBlockRe(e.md.tabWidth-1).ReplaceFunc(text, -1, e.sub)
}

// ---- markdown-in-html

type markdownInHTML struct{ md *Converter }

var markdownInHTMLDef = &extraDef{
	name:   "markdown-in-html",
	after:  []orderRef{atStage(stageHashHTML)},
	create: func(c *Converter, _ any) extra { return &markdownInHTML{md: c} },
}

func (e *markdownInHTML) test(string) bool { return true }

func (e *markdownInHTML) run(text string) string {
	return e.md.strictTagBlockSub(text, blockTagsA, func(block string) string {
		indent, outdented := uniformOutdent(block, nil, nil)
		hashed := e.md.hashHTMLBlockSub(outdented, "", false)
		return uniformIndent(hashed, indent, true, false)
	}, true)
}

// ---- numbering

var (
	numberingDefnsRe = pyre.MustCompile(`
            \[\#(\w+) # the counter.  Open square plus hash plus a word \1
            ([^@]*)   # Some optional characters, that aren't an @. \2
            @(\w+)       # the id.  Should this be normed? \3
            ([^\]]*)\]   # The rest of the text up to the terminating ] \4
            `, pyre.Verbose)
	numberingSubsRe = pyre.MustCompile(`\[@(\w+)\s*\]`, 0)
)

type numbering struct{ md *Converter }

var numberingDef = &extraDef{
	name:   "numbering",
	before: []orderRef{atStage(stageLinkDefs)},
	create: func(c *Converter, _ any) extra { return &numbering{md: c} },
}

func (e *numbering) test(string) bool { return true }

func (e *numbering) run(text string) string {
	const definitionHTML = `<figcaption class="%s" id="counter-ref-%s">%s%d%s</figcaption>`
	const referenceHTML = `<a class="%s" href="#counter-ref-%s">%s</a>`

	type replacement struct {
		start, end int
		html       string
	}
	counters := map[string]int{}
	type reference struct {
		number  int
		counter string
	}
	references := map[string]reference{}
	var replacements []replacement

	// First pass to define all the references.
	for _, m := range numberingDefnsRe.FindAll(text) {
		counter := m.Group(1)
		textBefore := pyStrip(m.Group(2))
		refID := m.Group(3)
		textAfter := m.Group(4)
		number, ok := counters[counter]
		if !ok {
			number = 1
		}
		references[refID] = reference{number, counter}
		replacements = append(replacements, replacement{
			m.Start(), m.End(),
			fmt.Sprintf(definitionHTML, counter, refID, textBefore, number, textAfter),
		})
		counters[counter] = number + 1
	}
	for i := len(replacements) - 1; i >= 0; i-- {
		r := replacements[i]
		text = text[:r.start] + r.html + text[r.end:]
	}

	// Second pass to replace the references with the counter value.
	matches := numberingSubsRe.FindAll(text)
	for i := len(matches) - 1; i >= 0; i-- {
		m := matches[i]
		var repl string
		if ref, ok := references[m.Group(1)]; ok {
			repl = fmt.Sprintf(referenceHTML, ref.counter, m.Group(1), fmt.Sprint(ref.number))
		} else {
			repl = fmt.Sprintf(referenceHTML, m.Group(1), "countererror", "?"+m.Group(1)+"?")
		}
		if e.md.hasExtra("smarty-pants") {
			repl = strings.ReplaceAll(repl, `"`, e.md.escapeTable.GetOr(`"`, ""))
		}
		text = text[:m.Start()] + repl + text[m.End():]
	}
	return text
}

// ---- tables

type tables struct{ md *Converter }

var tablesDef = &extraDef{
	name:   "tables",
	after:  []orderRef{atStage(stageLists)},
	create: func(c *Converter, _ any) extra { return &tables{md: c} },
}

func (e *tables) test(string) bool { return true }

var memoTable = map[int]*pyre.Regexp{}

func tableRe(lessThanTab int) *pyre.Regexp {
	if re, ok := memoTable[lessThanTab]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`
                (?:(?<=\n)|\A\n?)             # leading blank line

                ^[ ]{0,%d}                      # allowed whitespace
                (.*[|].*)[ ]*\n                   # $1: header row (at least one pipe)

                ^[ ]{0,%d}                      # allowed whitespace
                (                               # $2: underline row
                    # underline row with leading bar
                    (?:  \|\ *:?-+:?\ *  )+  \|? \s?[ ]*\n
                    |
                    # or, underline row without leading bar
                    (?:  \ *:?-+:?\ *\|  )+  (?:  \ *:?-+:?\ *  )? \s?[ ]*\n
                )

                (                               # $3: data rows
                    (?:
                        ^[ ]{0,%d}(?!\ )         # ensure line begins with 0 to less_than_tab spaces
                        .*\|.*[ ]*\n
                    )*
                )
            `, lessThanTab, lessThanTab, lessThanTab), pyre.Multiline|pyre.Verbose)
	memoTable[lessThanTab] = re
	return re
}

var (
	unescapedPipeRe = pyre.MustCompile(`(?<!\\)\|`, 0)
	escapedPipeRe   = pyre.MustCompile(`\\\|`, 0)
)

// splitRow splits a table row into cells, respecting code spans and escapes.
func splitRow(row string) []string {
	row = strings.TrimPrefix(pyStrip(row), "|")
	// An escaped final pipe belongs to the last cell, not the table border.
	if !strings.HasSuffix(row, `\|`) {
		row = strings.TrimSuffix(row, "|")
	}
	codeSpans := codeSpanRe.FindAll(row)
	codeStarts := map[int]bool{}
	codeEnds := map[int]bool{}
	for _, m := range codeSpans {
		codeStarts[m.StartOf(2)] = true
		codeEnds[m.End()] = true
	}
	var cells []string
	start := 0
	for _, m := range unescapedPipeRe.FindAll(row) {
		pos := m.Start()
		// A pipe after an opening backtick delimiter stays in the cell; a
		// pipe after the matching closing delimiter is a cell border.
		if pos > 0 && row[pos-1] == '`' {
			if codeStarts[pos] || (!codeEnds[pos] && strings.Count(row[:pos], "`")%2 == 1) {
				continue
			}
		}
		cells = append(cells, row[start:m.Start()])
		start = m.End()
	}
	cells = append(cells, row[start:])
	for i, cell := range cells {
		cells[i] = escapedPipeRe.Replace(pyStrip(cell), "|")
	}
	return cells
}

func (e *tables) run(text string) string {
	return tableRe(e.md.tabWidth-1).ReplaceFunc(text, -1, e.sub)
}

func (e *tables) sub(m *pyre.Match) string {
	head, underline, body := m.Group(1), m.Group(2), m.Group(3)

	// Determine the alignment of the columns.
	delimiterCols := splitRow(underline)
	alignFromColIdx := map[int]string{}
	for colIdx, col := range delimiterCols {
		if col == "" {
			continue
		}
		first, last := col[0], col[len(col)-1]
		switch {
		case first == ':' && last == ':':
			alignFromColIdx[colIdx] = ` style="text-align:center;"`
		case first == ':':
			alignFromColIdx[colIdx] = ` style="text-align:left;"`
		case last == ':':
			alignFromColIdx[colIdx] = ` style="text-align:right;"`
		}
	}

	hlines := []string{
		"<table" + e.md.htmlClassStrFromTag("table") + ">",
		"<thead" + e.md.htmlClassStrFromTag("thead") + ">",
		"<tr>",
	}
	headerCols := splitRow(head)
	if len(headerCols) != len(delimiterCols) {
		return m.Group(0)
	}
	columnCount := len(headerCols)
	for colIdx, col := range headerCols {
		hlines = append(hlines, fmt.Sprintf("  <th%s>%s</th>",
			alignFromColIdx[colIdx], e.md.runSpanGamut(col)))
	}
	hlines = append(hlines, "</tr>", "</thead>")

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
				hlines = append(hlines, fmt.Sprintf("  <td%s>%s</td>",
					alignFromColIdx[colIdx], e.md.runSpanGamut(col)))
			}
			hlines = append(hlines, "</tr>")
		}
		hlines = append(hlines, "</tbody>")
	}
	hlines = append(hlines, "</table>")

	return strings.Join(hlines, "\n") + "\n"
}

// ---- wiki-tables

type wikiTables struct{ md *Converter }

var wikiTablesDef = &extraDef{
	name:   "wiki-tables",
	before: []orderRef{atExtra("tables")},
	create: func(c *Converter, _ any) extra { return &wikiTables{md: c} },
}

func (e *wikiTables) test(text string) bool { return strings.Contains(text, "||") }

var (
	memoWikiTable   = map[int]*pyre.Regexp{}
	wikiCellSplitRe = pyre.MustCompile(`(?<!\\)\|\|`, 0)
	wikiHeaderRe    = pyre.MustCompile(`^\s*~`, 0)
)

func wikiTableRe(lessThanTab int) *pyre.Regexp {
	if re, ok := memoWikiTable[lessThanTab]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`
            (?:(?<=\n\n)|\A\n?)            # leading blank line
            ^([ ]{0,%d})\|\|.+?\|\|[ ]*\n  # first line
            (^\1\|\|.+?\|\|\n)*        # any number of subsequent lines
            `, lessThanTab), pyre.Multiline|pyre.Verbose)
	memoWikiTable[lessThanTab] = re
	return re
}

func (e *wikiTables) run(text string) string {
	return wikiTableRe(e.md.tabWidth-1).ReplaceFunc(text, -1, e.sub)
}

func (e *wikiTables) sub(m *pyre.Match) string {
	ttext := pyStrip(m.Group(0))
	var rows [][]string
	for _, line := range pySplitLines(ttext, false) {
		line = pyStrip(line)
		line = pyStrip(runeSlice(line, 2, runeLen(line)-2))
		var row []string
		for _, cell := range wikiCellSplitRe.Split(line, -1) {
			row = append(row, pyStrip(cell))
		}
		rows = append(rows, row)
	}

	var hlines []string
	addHline := func(line string, indents int) {
		hlines = append(hlines, strings.Repeat(e.md.tab, indents)+line)
	}
	formatCell := func(cell string) string {
		return e.md.runSpanGamut(strings.Trim(wikiHeaderRe.Replace(cell, ""), " "))
	}

	addHline("<table"+e.md.htmlClassStrFromTag("table")+">", 0)
	// If the first cell of the first row is a header cell, assume the whole
	// row is a header row.
	if len(rows) > 0 && len(rows[0]) > 0 && wikiHeaderRe.MatchAt(rows[0][0], 0) != nil {
		addHline("<thead"+e.md.htmlClassStrFromTag("thead")+">", 1)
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
