package markdown2

import (
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// hashHTMLBlocks mirrors _hash_html_blocks.
func (c *Converter) hashHTMLBlocks(text string, raw bool) (string, error) {
	if !strings.Contains(text, "<") {
		return text, nil
	}
	return c.runAroundStage(StageHashHTML, text, func(string) (string, error) {
		return c.hashHTMLBlocksInner(text, raw)
	})
}

// hashHTMLBlocksInner mirrors the body of _hash_html_blocks.
func (c *Converter) hashHTMLBlocksInner(text string, raw bool) (string, error) {
	if !strings.Contains(text, "<") {
		return text, nil
	}

	// First, look for nested blocks.
	text = c.strictTagBlockSub(text, blockTagsA, func(t string) string {
		return c.hashHTMLBlockStr(t, "", raw)
	}, false)
	// Now match more liberally, simply from `\n<tag>` to `</tag>\n`.
	text = liberalTagBlockRe.SubFunc(text, func(m *pyre.Match) string {
		return c.hashHTMLBlockMatch(m, raw)
	})
	// now do the same for spans that are acting like blocks
	text = c.strictTagBlockSub(text, spanTags, func(t string) string {
		g, err := c.runSpanGamut(t)
		if err != nil {
			return t
		}
		return c.hashHTMLBlockStr(g, "", raw)
	}, false)

	if strings.Contains(text, "<hr") {
		text = hrTagReFromTabWidth(c.tabWidth).SubFunc(text, func(m *pyre.Match) string {
			return c.hashHTMLBlockMatch(m, raw)
		})
	}

	if strings.Contains(text, "<!--") {
		start := 0
	commentSearch:
		for {
			if start > len(text) {
				break
			}
			rel := strings.Index(text[start:], "<!--")
			if rel < 0 {
				break
			}
			startIdx := start + rel
			rel = strings.Index(text[startIdx:], "-->")
			if rel < 0 {
				break
			}
			endIdx := startIdx + rel + 3

			// Start position for next comment block search.
			start = endIdx

			// Validate whitespace before comment.
			if startIdx > 0 {
				for i := 0; i < c.tabWidth-1; i++ {
					if text[startIdx-1] != ' ' {
						break
					}
					startIdx--
					if startIdx == 0 {
						break
					}
				}
				switch {
				case startIdx == 0:
				case startIdx == 1 && text[0] == '\n':
					startIdx = 0
				case startIdx >= 2 && text[startIdx-2:startIdx] == "\n\n":
				default:
					// Not a standalone comment: stop looking.
					break commentSearch
				}
			}

			// Validate whitespace after comment.
			for endIdx < len(text) {
				if text[endIdx] != ' ' && text[endIdx] != '\t' {
					break
				}
				endIdx++
			}
			// - Must be following by 2 newlines or hit end of text.
			tail := ""
			if endIdx+2 <= len(text) {
				tail = text[endIdx : endIdx+2]
			} else {
				tail = text[endIdx:]
			}
			if tail != "" && tail != "\n" && tail != "\n\n" {
				continue
			}

			// Escape and hash.
			html := text[startIdx:endIdx]
			if raw && c.safeMode != "" {
				html = c.sanitizeHTML(html)
			}
			key := hashText(html)
			c.htmlBlocks.Set(key, html)
			text = text[:startIdx] + "\n\n" + key + "\n\n" + text[endIdx:]
		}
	}

	if c.extras.Has("xml") {
		text = xmlOnelinerReFromTabWidth(c.tabWidth).SubFunc(text, func(m *pyre.Match) string {
			return c.hashHTMLBlockMatch(m, raw)
		})
	}

	return text, nil
}

// hashHTMLBlockMatch mirrors _hash_html_block_sub for a regex match.
func (c *Converter) hashHTMLBlockMatch(m *pyre.Match, raw bool) string {
	html := m.Group(1)
	tag := ""
	if m.NumGroups() >= 2 {
		tag = m.Group(2)
	}
	return c.hashHTMLBlockStr(html, tag, raw)
}

var tagStartRe = pyre.MustCompile(`.*?<(\S).*?\s*>`, pyre.DotAll)

// hashHTMLBlockStr mirrors _hash_html_block_sub for a plain string block.
func (c *Converter) hashHTMLBlockStr(html, tag string, raw bool) string {
	if tag == "" {
		if m := tagStartRe.MatchString(html); m != nil {
			tag = m.Group(1)
		}
	}

	if raw && c.safeMode != "" {
		html = c.sanitizeHTML(html)
	} else if c.extras.Has("markdown-in-html") && strings.Contains(html, "markdown") {
		firstLine := strings.SplitN(html, "\n", 2)[0]
		m := htmlMarkdownAttrRe.Search(firstLine, 0, -1)
		if m != nil {
			lines := strings.Split(html, "\n")
			// if MD is on same line as opening tag then split across two lines
			openSplit := pyre.MustCompile(`(.*?<`+tag+`.*markdown.*?>)`, 0)
			var first []string
			for _, part := range openSplit.Split(lines[0], 0) {
				if part != "" {
					first = append(first, part)
				}
			}
			lines = append(first, lines[1:]...)
			// if MD on same line as closing tag, split across two lines
			closeSplit := pyre.MustCompile(`(\s*?</`+tag+`>.*?$)`, 0)
			var last []string
			for _, part := range closeSplit.Split(lines[len(lines)-1], 0) {
				if part != "" {
					last = append(last, part)
				}
			}
			lines = append(lines[:len(lines)-1], last...)
			// extract key sections of the match
			firstLine = lines[0]
			middle := strings.Join(lines[1:len(lines)-1], "\n")
			lastLine := lines[len(lines)-1]
			// remove `markdown="1"` or `markdown` attr from tag
			firstLine = firstLine[:m.Start()] + firstLine[m.End():]
			// hash the HTML segments to protect them
			fKey := hashText(firstLine)
			c.htmlBlocks.Set(fKey, firstLine)
			lKey := hashText(lastLine)
			c.htmlBlocks.Set(lKey, lastLine)
			return "\n\n" + fKey + "\n\n" + middle + "\n\n" + lKey + "\n\n"
		}
	} else if argToBool(dictGet(c.extras.Get("header-ids"), "mixed")) &&
		hTagRe.MatchString(html) != nil {
		html = hTagRe.SubFunc(html, func(hm *pyre.Match) string {
			return c.hTagSub(hm, html)
		})
	}
	key := hashText(html)
	c.htmlBlocks.Set(key, html)
	return "\n\n" + key + "\n\n"
}

// strictTagBlockSub mirrors _strict_tag_block_sub.
func (c *Converter) strictTagBlockSub(text, htmlTagsRe string, callback func(string) string, allowIndent bool) string {
	tagCount := 0
	currentTag := htmlTagsRe
	block := ""
	result := ""

	indentRe := "0"
	if allowIndent {
		indentRe = ""
	}
	markupRe := func(tags string) *pyre.Regexp {
		key := indentRe + "\x00" + tags
		if re, ok := c.strictMarkupCache[key]; ok {
			return re
		}
		re := pyre.MustCompile(`^(\s{0,`+indentRe+`})(?:</code>(?=</pre>))?(</?(`+tags+`)\b>?)`, 0)
		c.strictMarkupCache[key] = re
		return re
	}

	for _, chunk := range pySplitLines(text, true) {
		isMarkup := markupRe(currentTag).MatchString(chunk)
		block += chunk

		if isMarkup != nil {
			if c.tagIsClosed(isMarkup.Group(3), chunk) ||
				(tagCount == 0 && strings.HasPrefix(isMarkup.Group(2), "</")) {
				isMarkup = nil
			} else {
				currentTag = isMarkup.Group(3)
				tagCount += c.tagImbalance(currentTag, chunk)
			}
		} else if currentTag != htmlTagsRe && strings.Contains(chunk, currentTag) {
			tagCount += c.tagImbalance(currentTag, chunk)
		}

		if tagCount == 0 {
			if isMarkup != nil {
				block = callback(strings.TrimRight(block, "\n"))
			}
			currentTag = htmlTagsRe
			result += block
			block = ""
		}
	}
	return result + block
}

// tagIsClosed mirrors _tag_is_closed.
func (c *Converter) tagIsClosed(tagName, text string) bool {
	if pyre.MustCompile(`^(`+voidTags+`)`, 0).MatchString(tagName) != nil {
		return true
	}
	// check if number of open tags == number of close tags
	openTag := "<" + tagName
	openCount := 0
	for _, line := range pySplitLines(text, false) {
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

// tagImbalance mirrors _tag_imbalance.
func (c *Converter) tagImbalance(tagName, text string) int {
	if pyre.MustCompile(`^(`+voidTags+`)`, 0).MatchString(tagName) != nil {
		return 0
	}
	count := 0
	re := pyre.MustCompile(`<(/)?`+tagName+`\b>?`, 0)
	for _, tag := range re.FindAll(text, 0, -1) {
		if tag.Group(1) != "" {
			count--
		} else {
			count++
		}
	}
	return count
}

// hrTagReFromTabWidth mirrors _hr_tag_re_from_tab_width.
func hrTagReFromTabWidth(tabWidth int) *pyre.Regexp {
	return pyre.MustCompile(`^([ ]{0,`+fmt.Sprint(tabWidth-1)+`}<[ ]*hr(?:\s+[^<>]*?)?/?>[ ]*)$`,
		pyre.IgnoreCase|pyre.MultiLine|pyre.Verbose)
}

// xmlOnelinerReFromTabWidth mirrors _xml_oneliner_re_from_tab_width.
func xmlOnelinerReFromTabWidth(tabWidth int) *pyre.Regexp {
	pat := `
        (?:
            (?<=\n\n)       # Starting after a blank line
            |               # or
            \A\n?           # the beginning of the doc
        )
        (                           # save in $1
            [ ]{0,` + fmt.Sprint(tabWidth-1) + `}
            (?:
                <\?\w+\b\s+.*?\?>   # XML processing instruction
                |
                <\w+:\w+\b\s+.*?/>  # namespaced single tag
            )
            [ \t]*
            (?=\n{2,}|\Z)       # followed by a blank line or end of document
        )
        `
	return pyre.MustCompile(pat, pyre.Verbose)
}
