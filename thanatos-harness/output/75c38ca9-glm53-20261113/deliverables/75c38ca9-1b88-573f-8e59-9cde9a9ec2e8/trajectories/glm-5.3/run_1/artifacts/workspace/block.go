package markdown2

import (
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// detab mirrors _detab: convert tabs to spaces.
func (c *Converter) detab(text string) string {
	if !strings.Contains(text, "\t") {
		return text
	}
	var out []string
	for _, line := range pySplitLines(text, false) {
		out = append(out, c.detabLine(line))
	}
	return strings.Join(out, "\n")
}

func (c *Converter) detabLine(line string) string {
	for strings.Contains(line, "\t") {
		i := strings.Index(line, "\t")
		chunk1 := line[:i]
		chunk2 := line[i+1:]
		pad := c.tabWidth - len(chunk1)%c.tabWidth
		line = chunk1 + strings.Repeat(" ", pad) + chunk2
	}
	return line
}

// outdent removes one level of line-leading tabs or spaces.
func (c *Converter) outdent(text string) string {
	out, err := c.outdentRe.Sub(text, "")
	if err != nil {
		return text
	}
	return out
}

// uniformIndent mirrors _uniform_indent: indent each line of a block of text.
func (c *Converter) uniformIndent(text, indent string, includeEmptyLines bool) string {
	return c.uniformIndentOpts(text, indent, includeEmptyLines, false)
}

// uniformIndentOpts mirrors _uniform_indent with the indent_empty_lines flag.
func (c *Converter) uniformIndentOpts(text, indent string, includeEmptyLines, indentEmptyLines bool) string {
	var blocks []string
	for _, line := range pySplitLines(text, true) {
		if pyStrip(line) != "" || indentEmptyLines {
			blocks = append(blocks, indent+line)
		} else if includeEmptyLines {
			blocks = append(blocks, line)
		} else {
			blocks = append(blocks, "")
		}
	}
	return strings.Join(blocks, "")
}

// uniformOutdent mirrors _uniform_outdent.
// strPtr is a convenience for the optional min/max outdent arguments.
func strPtr(s string) *string { return &s }

func uniformOutdent(text string, minOutdent, maxOutdent *string) (string, string) {
	// The original computes the per-line whitespace from text.splitlines(),
	// which strips the line endings, so a blank line is skipped. The outdenting
	// pass below walks text.splitlines(True), which keeps them.
	noEndLines := pySplitLines(text, false)
	lines := pySplitLines(text, true)
	whitespace := make([]string, len(noEndLines))
	for i, line := range noEndLines {
		if line == "" {
			continue
		}
		whitespace[i] = matchAtStart(leadingWSRe, line)
	}
	notEmpty := []string{}
	for i, line := range noEndLines {
		if line != "" {
			notEmpty = append(notEmpty, whitespace[i])
		}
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
		// min of the entries >= minOutdent, or minOutdent if none
		best := ""
		for _, ws := range notEmpty {
			if ws >= *minOutdent && (best == "" || ws < best) {
				best = ws
			}
		}
		if best == "" {
			best = *minOutdent
		}
		outdent = best
	}
	if maxOutdent != nil && outdent > *maxOutdent {
		outdent = *maxOutdent
	}
	var out []string
	for i, line := range lines {
		if strings.HasPrefix(line, outdent) {
			out = append(out, strings.Replace(line, outdent, "", 1))
		} else if line != "" && whitespace[i] < outdent {
			out = append(out, strings.Replace(line, whitespace[i], "", 1))
		} else {
			out = append(out, line)
		}
	}
	return outdent, strings.Join(out, "")
}

var leadingWSRe = pyre.MustCompile(`^[ \t]*`, 0)

// uniformIndent mirrors _uniform_indent.
func uniformIndent(text, indent string, includeEmptyLines, indentEmptyLines bool) string {
	var out []string
	for _, line := range pySplitLines(text, true) {
		if line == "" {
			continue
		}
		if pyStrip(line) != "" || indentEmptyLines {
			out = append(out, indent+line)
		} else if includeEmptyLines {
			out = append(out, line)
		} else {
			out = append(out, "")
		}
	}
	return strings.Join(out, "")
}

// runBlockGamut mirrors _run_block_gamut.
func (c *Converter) runBlockGamut(text string) (string, error) {
	var err error
	text, err = c.runAroundStage(StageBlockGamut, text, c.doHeaders)
	if err != nil {
		return "", err
	}
	hr := "\n<hr" + c.emptyElementSuffix + "\n"
	text = pyreSubAll(hrRe, text, hr)

	text, err = c.runAroundStage(StageLists, text, c.doLists)
	if err != nil {
		return "", err
	}
	text, err = c.runAroundStage(StageCodeBlocks, text, c.doCodeBlocks)
	if err != nil {
		return "", err
	}
	text, err = c.runAroundStage(StageBlockQuotes, text, c.doBlockQuotes)
	if err != nil {
		return "", err
	}
	text, err = c.hashHTMLBlocks(text, false)
	if err != nil {
		return "", err
	}
	text, err = c.runAroundStage(StageParagraphs, text, c.formParagraphs)
	if err != nil {
		return "", err
	}
	return text, nil
}

// runSpanGamut mirrors _run_span_gamut.
func (c *Converter) runSpanGamut(text string) (string, error) {
	return c.runAroundStage(StageSpanGamut, text, c.spanGamutStage)
}

// spanGamutStage is the body of _run_span_gamut, run inside the SPAN_GAMUT
// stage so the extras hooked around that stage see its input and output.
func (c *Converter) spanGamutStage(text string) (string, error) {
	var err error
	text, err = c.runAroundStage(StageCodeSpans, text, c.doCodeSpans)
	if err != nil {
		return "", err
	}
	text, err = c.runAroundStage(StageEscapeSpecial, text, c.escapeSpecialChars)
	if err != nil {
		return "", err
	}
	text, err = c.runAroundStage(StageLinks, text, c.doLinks)
	if err != nil {
		return "", err
	}
	text, aerr := c.doAutoLinks(text)
	if aerr != nil {
		return "", aerr
	}
	text = c.encodeAmpsAndAngles(text)
	text, err = c.runAroundStage(StageItalicAndBold, text, c.doItalicsAndBold)
	if err != nil {
		return "", err
	}
	text = pyreSubAll(hardBreakRe, text, "<br"+c.emptyElementSuffix+"\n")
	return text, nil
}

var hardBreakRe = pyre.MustCompile(` {2,}\n(?!\<(?:\/?(ul|ol|li))\>)`, 0)

// doHeaders mirrors _do_headers.
func (c *Converter) doHeaders(text string) (string, error) {
	re := hRe
	if c.extras.Has("tag-friendly") {
		re = hReTagFriendly
	}
	return pyreSubFunc(re, text, c.hSub)
}

func pyreSubFunc(re *pyre.Regexp, text string, fn func(*pyre.Match) string) (string, error) {
	return re.SubFunc(text, fn), nil
}

// runSpanGamutOr runs _run_span_gamut, returning the input on error.
func (c *Converter) runSpanGamutOr(text string) string {
	out, err := c.runSpanGamut(text)
	if err != nil {
		return text
	}
	return out
}
