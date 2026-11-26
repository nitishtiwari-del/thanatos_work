package markdown2

// The link processor, a port of markdown2.LinkProcessor: inline and reference
// anchors and images.

import (
	"fmt"
	"strings"
)

var (
	inlineLinkTitleRe = mustCompileFlags(`
            (
              [ \t]+
              (['"])
              (?P<title>.*?)
              \2
            )?
          \)$
        `, pyX|pyS)
	tailOfReferenceLinkRe = mustCompileFlags(`
          [ ]?
          (?:\n[ ]*)?
          \[
            (?P<id>[^\[\]]*?)
          \]
        `, pyX|pyS)
	whitespaceRe         = mustCompile(`\s*`)
	stripAnglebracketsRe = mustCompile(`<(.*)>.*`)
)

// findNonWhitespace mirrors Markdown._find_non_whitespace.
func findNonWhitespace(text []rune, start int) int {
	m := whitespaceRe.match(text, start)
	if m == nil {
		return len(text)
	}
	return m.end
}

// findBalanced mirrors Markdown._find_balanced.
func findBalanced(text []rune, start int, openC, closeC rune) int {
	i := start
	count := 1
	for count > 0 && i < len(text) {
		if text[i] == openC {
			count++
		} else if text[i] == closeC {
			count--
		}
		i++
	}
	return i
}

// linkOpts are the LinkProcessor options.
type linkOpts struct {
	tags     []string
	inline   bool
	ref      bool
	linkDefs bool
}

func (o *linkOpts) hasTag(tag string) bool {
	if o.tags == nil {
		return true
	}
	for _, t := range o.tags {
		if t == tag {
			return true
		}
	}
	return false
}

// linkProcessor is a port of markdown2.LinkProcessor.
type linkProcessor struct {
	md      *converter
	options linkOpts
	// inlineAnchorHook lets an extra rewrite (or reject) an inline anchor or
	// image, mirroring subclasses overriding parse_inline_anchor_or_image.
	inlineAnchorHook func(text []rune, linkText string, startIdx int) (newText []rune, url string, title string, titleSet bool, endIdx int, ok bool)
}

func newLinkProcessor(md *converter, opts linkOpts) *linkProcessor {
	return &linkProcessor{md: md, options: opts}
}

// parseInlineAnchorOrImage mirrors LinkProcessor.parse_inline_anchor_or_image.
func (lp *linkProcessor) parseInlineAnchorOrImage(text []rune, linkText string, startIdx int) (newText []rune, url string, title string, titleSet bool, endIdx int, ok bool) {
	idx := findNonWhitespace(text, startIdx+1)
	if idx == len(text) {
		return nil, "", "", false, 0, false
	}
	endIdx = idx
	hasAnglebrackets := text[idx] == '<'
	if hasAnglebrackets {
		endIdx = findBalanced(text, endIdx+1, '<', '>')
	}
	endIdx = findBalanced(text, endIdx, '(', ')')
	m := inlineLinkTitleRe.searchFull(text, idx, endIdx)
	if m == nil {
		return nil, "", "", false, 0, false
	}
	url = string(text[idx:m.start])
	titleSet = m.groupIsSetByName("title")
	title = m.groupByNameStr("title")
	if hasAnglebrackets {
		url = string(stripAnglebracketsRe.subStr([]rune(url), `\1`))
	}
	return text, url, title, titleSet, endIdx, true
}

// processLinkShortrefs mirrors LinkProcessor.process_link_shortrefs.
func (lp *linkProcessor) processLinkShortrefs(text []rune, linkText string, startIdx int) (*pyMatch, []rune) {
	var match *pyMatch
	// check if there's no tailing id section
	if linkText != "" {
		if mustCompile(`[ ]?(?:\n[ ]*)?(?!\[)`).match(text[startIdx:], 0) != nil {
			// try a match with `[]` inserted into the text
			modified := make([]rune, 0, len(text)+2)
			modified = append(modified, text[:startIdx]...)
			modified = append(modified, '[', ']')
			modified = append(modified, text[startIdx:]...)
			match = tailOfReferenceLinkRe.match(modified, startIdx)
			if match != nil {
				// if we get a match, we'll have to modify the `text` variable
				// to insert the `[]` but we ONLY want to do that if the
				// link_id is valid.
				if lp.md.urls.has(pyLowerString(match.groupByNameStr("id"))) ||
					(match.groupByNameStr("id") == "" && lp.md.urls.has(pyLowerString(linkText))) {
					text = modified
				} else {
					match = nil
				}
			}
		}
	}
	return match, text
}

// parseRefAnchorOrRefImage mirrors LinkProcessor.parse_ref_anchor_or_ref_image.
func (lp *linkProcessor) parseRefAnchorOrRefImage(text []rune, linkText string, startIdx int) (newText []rune, url string, urlSet bool, title string, titleSet bool, urlEndIdx int, ok bool) {
	var match *pyMatch
	if hasKey(lp.md.extras, "link-shortrefs") {
		match, text = lp.processLinkShortrefs(text, linkText, startIdx)
	}
	if match == nil {
		match = tailOfReferenceLinkRe.match(text, startIdx)
	}
	if match == nil {
		// text isn't markup
		return nil, "", false, "", false, 0, false
	}

	linkID := pyLowerString(match.groupByNameStr("id"))
	if linkID == "" {
		linkID = pyLowerString(linkText) // for links like [this][]
	}

	var urlFound bool
	if lp.md.urls.has(linkID) {
		url = lp.md.urls.getMust(linkID)
		urlFound = true
	}
	if lp.md.titles.has(linkID) {
		title = lp.md.titles.getMust(linkID)
		titleSet = true
	}
	urlEndIdx = match.end

	return text, url, urlFound, title, titleSet, urlEndIdx, true
}

// processImage mirrors LinkProcessor.process_image.
func (lp *linkProcessor) processImage(url, titleAttr, linkText string) (string, int) {
	imgClassStr := lp.md.htmlClassStrFromTag("img")
	result := fmt.Sprintf(`<img src="%s" alt="%s"%s%s%s`,
		lp.md.protectURL(url),
		lp.md.hashSpan(xmlEscapeAttr(linkText), nil),
		titleAttr, imgClassStr, lp.md.emptyElementSuffix)
	return result, len(result)
}

// processAnchor mirrors LinkProcessor.process_anchor.
func (lp *linkProcessor) processAnchor(url, titleAttr, linkText string) (string, int) {
	var resultHead string
	if lp.md.safeMode != "" && safeHrefRe().match([]rune(url), 0) == nil {
		resultHead = fmt.Sprintf(`<a href="#"%s>`, titleAttr)
	} else {
		resultHead = fmt.Sprintf(`<a href="%s"%s>`, lp.md.protectURL(url), titleAttr)
	}
	return resultHead + linkText + "</a>", len(resultHead)
}

// run mirrors LinkProcessor.run.
func (lp *linkProcessor) run(text string) string {
	const maxLinkTextSentinel = 3000 // markdown2 issue 24

	// `anchor_allowed_pos` is used to support img links inside
	// anchors, but not anchors inside anchors.
	anchorAllowedPos := 0

	currPos := 0
	rs := []rune(text)

	for {
		startIdx := indexRuneFrom(rs, '[', currPos)
		if startIdx < 0 {
			break
		}

		// Find the matching closing ']'.
		// Markdown.pl allows *matching* brackets in link text so we
		// will here too.
		bracketDepth := 0
		p := startIdx + 1
		found := false
		for ; p < startIdx+maxLinkTextSentinel && p < len(rs); p++ {
			ch := rs[p]
			if ch == ']' {
				bracketDepth--
				if bracketDepth < 0 {
					found = true
					break
				}
			} else if ch == '[' {
				bracketDepth++
			}
		}
		if !found {
			// Closing bracket not found within sentinel length.
			// This isn't markup.
			currPos = startIdx + 1
			continue
		}
		linkText := string(rs[startIdx+1 : p])

		// Fix for issue 341 - Injecting XSS into link text
		if lp.md.safeMode != "" {
			linkText = lp.md.unhashHTMLSpans(lp.md.hashHTMLSpans(linkText), true, false)
		}

		// check that this link is not inside an autolink
		insideAutolink := false
		for _, autolink := range autoLinkRe.findAll(rs, 0) {
			if (autolink.start < startIdx && startIdx < autolink.end) ||
				(autolink.start < p && p < autolink.end) {
				insideAutolink = true
				break
			}
		}
		if insideAutolink {
			currPos = startIdx + 1
			continue
		}

		// Possibly a footnote ref?
		if hasKey(lp.md.extras, "footnotes") && strings.HasPrefix(linkText, "^") {
			normedID := string(nonWordRe.subStr([]rune(linkText[1:]), "-"))
			if lp.md.footnotes.has(normedID) {
				result := fmt.Sprintf(`<sup class="footnote-ref" id="fnref-%s"><a href="#fn-%s">%s-%s</a></sup>`,
					normedID, normedID, lp.md.footnoteMarker, normedID)
				rs = spliceRunes(rs, startIdx, p+1, []rune(result))
			} else {
				// This id isn't defined, leave the markup alone.
				currPos = p + 1
			}
			continue
		}

		// Now determine what this is by the remainder.
		p++

		// -- Extract the URL, title and end index from the link

		var url, title string
		var titleSet bool
		urlEndIdx := 0

		if p < len(rs) && rs[p] == '(' {
			if !lp.options.inline {
				currPos = startIdx + 1
				continue
			}
			parse := lp.parseInlineAnchorOrImage
			if lp.inlineAnchorHook != nil {
				parse = lp.inlineAnchorHook
			}
			newText, u, t, tSet, endIdx, ok := parse(rs, linkText, p)
			if !ok {
				// text isn't markup
				currPos = startIdx + 1
				continue
			}
			rs = newText
			url, title, titleSet, urlEndIdx = u, t, tSet, endIdx
		} else {
			if !lp.options.ref {
				currPos = startIdx + 1
				continue
			}
			newText, u, uSet, t, tSet, endIdx, ok := lp.parseRefAnchorOrRefImage(rs, linkText, p)
			if !ok {
				currPos = startIdx + 1
				continue
			}
			rs = newText
			url, title, titleSet, urlEndIdx = u, t, tSet, endIdx
			if !uSet {
				// This id isn't defined, leave the markup alone.
				// set current pos to end of link title and continue from there
				currPos = p
				continue
			}
		}

		titleStr := ""
		if titleSet {
			if lp.md.safeMode != "" {
				// expose span contents for escaping - fix #691, #703
				title = lp.md.unhashHTMLSpans(title, true, true)
			}
			title = strings.ReplaceAll(strings.ReplaceAll(xmlEscapeAttr(title), "*", lp.md.escapeTable.getMust("*")), "_", lp.md.escapeTable.getMust("_"))
			if lp.md.safeMode != "" {
				title = lp.md.hashSpan(title, nil)
			}
			titleStr = fmt.Sprintf(` title="%s"`, title)
		}

		// -- Process the anchor/image

		isImg := startIdx > 0 && rs[startIdx-1] == '!'
		var result string
		var skip int
		if isImg {
			if !lp.options.hasTag("img") {
				currPos = startIdx + 1
				continue
			}
			if linkText != "" && lp.md.safeMode != "" {
				// expose span contents for escaping - fix #699, #703
				linkText = lp.md.unhashHTMLSpans(linkText, true, true)
			}
			startIdx--
			result, skip = lp.processImage(url, titleStr, linkText)
		} else if startIdx >= anchorAllowedPos {
			if !lp.options.hasTag("a") {
				currPos = startIdx + 1
				continue
			}
			result, skip = lp.processAnchor(url, titleStr, linkText)
		} else {
			// anchor not allowed here/invalid markup
			currPos = startIdx + 1
			continue
		}

		if hasKey(lp.md.extras, "smarty-pants") {
			result = strings.ReplaceAll(result, `"`, lp.md.escapeTable.getMust(`"`))
		}

		// <img> allowed from curr_pos onwards, <a> allowed from anchor_allowed_pos onwards.
		// this means images can exist within `<a>` tags but anchors can only come after the
		// current anchor has been closed
		currPos = startIdx + skip
		anchorAllowedPos = startIdx + len(result)
		rs = spliceRunes(rs, startIdx, urlEndIdx, []rune(result))
	}

	return string(rs)
}

// spliceRunes replaces rs[from:to] with repl.
func spliceRunes(rs []rune, from, to int, repl []rune) []rune {
	out := make([]rune, 0, len(rs)-(to-from)+len(repl))
	out = append(out, rs[:from]...)
	out = append(out, repl...)
	out = append(out, rs[to:]...)
	return out
}

// indexRuneFrom finds the first instance of c in s at or after from.
func indexRuneFrom(s []rune, c rune, from int) int {
	for i := from; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

// test mirrors LinkProcessor.test.
func (lp *linkProcessor) test(text string) bool {
	return strings.Contains(text, "(") || strings.Contains(text, "[")
}

// doLinks mirrors Markdown._do_links.
func (c *converter) doLinks(text string) string {
	return c.markStage(stageLinks, func(s string) string {
		lp := newLinkProcessor(c, linkOpts{tags: []string{"img", "a"}, inline: true, ref: true})
		if lp.test(s) {
			s = lp.run(s)
		}
		return s
	}, text)
}
