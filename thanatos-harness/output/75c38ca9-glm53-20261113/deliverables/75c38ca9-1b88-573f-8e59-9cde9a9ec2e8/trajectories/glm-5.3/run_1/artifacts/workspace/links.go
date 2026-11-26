package markdown2

import (
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// linkProcessor mirrors the LinkProcessor extra of the original.
type linkProcessor struct {
	md      *Converter
	options map[string]any
	nm      string
	// inlineHook, when set, replaces parseInlineAnchorOrImage (the
	// markdown-file-links extra overrides it).
	inlineHook func(p *linkProcessor, text, linkText string, startIdx int) (string, string, string, int, bool)
}

func newLinkProcessor(md *Converter, options map[string]any) *linkProcessor {
	if options == nil {
		options = map[string]any{}
	}
	return &linkProcessor{md: md, options: options, nm: "link-processor"}
}

func (p *linkProcessor) name() string { return p.nm }

func (p *linkProcessor) tags() []string {
	if v, ok := p.options["tags"].([]any); ok {
		var out []string
		for _, t := range v {
			out = append(out, anyToString(t))
		}
		return out
	}
	return nil
}

func (p *linkProcessor) hasTag(tag string) bool {
	tags := p.tags()
	if tags == nil {
		return true
	}
	for _, t := range tags {
		if t == tag {
			return true
		}
	}
	return false
}

func (p *linkProcessor) inlineEnabled() bool {
	v, ok := p.options["inline"]
	return !ok || argToBool(v)
}

func (p *linkProcessor) refEnabled() bool {
	v, ok := p.options["ref"]
	return !ok || argToBool(v)
}

// findNonWhitespace mirrors _find_non_whitespace.
func (c *Converter) findNonWhitespace(text string, start int) int {
	m := whitespaceMatchRe.MatchAt(text, start, -1)
	if m != nil {
		return m.End()
	}
	return len(text)
}

// findBalanced mirrors _find_balanced.
func (c *Converter) findBalanced(text string, start int, openC, closeC byte) int {
	i := start
	l := len(text)
	count := 1
	for count > 0 && i < l {
		if text[i] == openC {
			count++
		} else if text[i] == closeC {
			count--
		}
		i++
	}
	return i
}

// parseInlineAnchorOrImage mirrors parse_inline_anchor_or_image. On failure
// it returns ok=false with the text unchanged, like the original returning
// None.
func (p *linkProcessor) parseInlineAnchorOrImage(text, linkText string, startIdx int) (string, string, string, int, bool) {
	c := p.md
	idx := c.findNonWhitespace(text, startIdx+1)
	if idx == len(text) {
		return text, "", "", 0, false
	}
	endIdx := idx
	hasAnglebrackets := text[idx] == '<'
	if hasAnglebrackets {
		endIdx = c.findBalanced(text, endIdx+1, '<', '>')
	}
	endIdx = c.findBalanced(text, endIdx, '(', ')')
	m := inlineLinkTitle.Search(text, idx, endIdx)
	if m == nil {
		return text, "", "", 0, false
	}
	url := text[idx:m.Start()]
	title, _ := m.NamedGroup("title")
	if hasAnglebrackets {
		url = pyreSubAll(stripAnglebrackets, url, `\1`)
	}
	return text, url, title, endIdx, true
}

// processLinkShortrefs mirrors process_link_shortrefs.
func (p *linkProcessor) processLinkShortrefs(text, linkText string, startIdx int) (*pyre.Match, string) {
	c := p.md
	var match *pyre.Match
	// check if there's no tailing id section
	if linkText != "" && shortrefGuardRe.MatchString(text[startIdx:]) != nil {
		// try a match with `[]` inserted into the text
		probe := text[:startIdx] + "[]" + text[startIdx:]
		m := tailOfReferenceLinkRe.MatchAt(probe, startIdx, -1)
		if m != nil {
			// if we get a match, we'll have to modify the `text` variable to insert the `[]`
			// but we ONLY want to do that if the link_id is valid. This makes sure that we
			// don't get stuck in any loops and also that when a user inputs `[abc]` we don't
			// output `[abc][]` in the final HTML
			id, _ := m.NamedGroup("id")
			linkID := pyLower(id)
			if linkID == "" {
				linkID = pyLower(linkText)
			}
			if _, ok := c.urls.Get(linkID); ok {
				match = m
				text = probe
			}
		}
	}
	return match, text
}

var shortrefGuardRe = pyre.MustCompile(`[ ]?(?:\n[ ]*)?(?!\[)`, 0)

// parseRefAnchorOrRefImage mirrors parse_ref_anchor_or_ref_image.
func (p *linkProcessor) parseRefAnchorOrImage(text, linkText string, startIdx int) (string, string, string, int, bool, bool) {
	c := p.md
	var match *pyre.Match
	if c.extras.Has("link-shortrefs") {
		match, text = p.processLinkShortrefs(text, linkText, startIdx)
	}
	if match == nil {
		match = tailOfReferenceLinkRe.MatchAt(text, startIdx, -1)
	}
	if match == nil {
		// text isn't markup
		return text, "", "", 0, false, false
	}
	normedID, _ := match.NamedGroup("id")
	linkID := pyLower(normedID)
	if linkID == "" {
		linkID = pyLower(linkText)
	}
	url, hasURL := c.urls.Get(linkID)
	title, hasTitle := c.titles.Get(linkID)
	if !hasTitle {
		title = ""
	}
	urlEndIdx := match.End()
	return text, url, title, urlEndIdx, true, hasURL
}

// processImage mirrors process_image.
func (p *linkProcessor) processImage(url, titleAttr, linkText string) string {
	c := p.md
	imgClassStr := c.htmlClassStrFromTag("img")
	return fmt.Sprintf(`<img src="%s" alt="%s"%s%s%s`,
		c.protectURL(url), c.hashSpan(xmlEscapeAttr(linkText), nil), titleAttr, imgClassStr, c.emptyElementSuffix)
}

// processAnchor mirrors process_anchor.
func (p *linkProcessor) processAnchor(url, titleAttr, linkText string) (string, int) {
	c := p.md
	var resultHead string
	if c.safeMode != "" && c.safeHrefRe().MatchString(url) == nil {
		resultHead = fmt.Sprintf(`<a href="#"%s>`, titleAttr)
	} else {
		resultHead = fmt.Sprintf(`<a href="%s"%s>`, c.protectURL(url), titleAttr)
	}
	return resultHead + linkText + "</a>", len(resultHead)
}

// run mirrors LinkProcessor.run.
func (p *linkProcessor) run(text string) (string, error) {
	c := p.md
	const maxLinkTextSentinel = 3000
	anchorAllowedPos := 0
	currPos := 0
	for {
		if currPos > len(text) {
			break
		}
		rel := strings.Index(text[currPos:], "[")
		if rel < 0 {
			break
		}
		startIdx := currPos + rel

		// Find the matching closing ']'
		bracketDepth := 0
		endP := -1
		for q := startIdx + 1; q < min(startIdx+maxLinkTextSentinel, len(text)); q++ {
			ch := text[q]
			if ch == ']' {
				bracketDepth--
				if bracketDepth < 0 {
					endP = q
					break
				}
			} else if ch == '[' {
				bracketDepth++
			}
		}
		if endP < 0 {
			currPos = startIdx + 1
			continue
		}
		linkText := text[startIdx+1 : endP]

		if c.safeMode != "" {
			hashed, _ := c.hashHTMLSpans(linkText)
			linkText = c.unhashHTMLSpans(hashed)
		}

		// check that this link is not inside an autolink
		insideAutolink := false
		for _, autolink := range autoLinkRe.FindAll(text, 0, -1) {
			if (autolink.Start() < startIdx && startIdx < autolink.End()) ||
				(autolink.Start() < endP && endP < autolink.End()) {
				insideAutolink = true
				break
			}
		}
		if insideAutolink {
			currPos = startIdx + 1
			continue
		}

		// Possibly a footnote ref?
		if c.extras.Has("footnotes") && strings.HasPrefix(linkText, "^") {
			normedID := pyreSubAll(nonWordRe, linkText[1:], "-")
			if _, ok := c.footnotes.Get(normedID); ok {
				result := fmt.Sprintf(`<sup class="footnote-ref" id="fnref-%s"><a href="#fn-%s">%s-%s</a></sup>`,
					normedID, normedID, c.footnoteMarker, normedID)
				text = text[:startIdx] + result + text[endP+1:]
			} else {
				currPos = endP + 1
			}
			continue
		}

		p2 := endP + 1

		var url, title string
		var urlEndIdx int
		if p2 < len(text) && text[p2:p2+1] == "(" {
			if !p.inlineEnabled() {
				currPos = startIdx + 1
				continue
			}
			var ok bool
			if p.inlineHook != nil {
				text, url, title, urlEndIdx, ok = p.inlineHook(p, text, linkText, p2)
			} else {
				text, url, title, urlEndIdx, ok = p.parseInlineAnchorOrImage(text, linkText, p2)
			}
			if !ok {
				currPos = startIdx + 1
				continue
			}
		} else {
			if !p.refEnabled() {
				currPos = startIdx + 1
				continue
			}
			var ok, hasURL bool
			text, url, title, urlEndIdx, ok, hasURL = p.parseRefAnchorOrImage(text, linkText, p2)
			if !ok {
				currPos = startIdx + 1
				continue
			}
			if !hasURL {
				// This id isn't defined, leave the markup alone.
				currPos = p2
				continue
			}
		}

		titleStr := ""
		if title != "" {
			if c.safeMode != "" {
				title = c.unhashHTMLSpansOpts(title, true, true)
			}
			title = xmlEscapeAttr(title)
			title = strings.ReplaceAll(strings.ReplaceAll(title,
				"*", c.escapeTable.GetOr("*", "")), "_", c.escapeTable.GetOr("_", ""))
			if c.safeMode != "" {
				title = c.hashSpan(title, nil)
			}
			titleStr = fmt.Sprintf(` title="%s"`, title)
		}

		isImg := startIdx > 0 && text[startIdx-1] == '!'
		var result string
		var skip int
		if isImg {
			if !p.hasTag("img") {
				currPos = startIdx + 1
				continue
			}
			if linkText != "" && c.safeMode != "" {
				linkText = c.unhashHTMLSpansOpts(linkText, true, true)
			}
			startIdx--
			result = p.processImage(url, titleStr, linkText)
			skip = len(result)
		} else if startIdx >= anchorAllowedPos {
			if !p.hasTag("a") {
				currPos = startIdx + 1
				continue
			}
			result, skip = p.processAnchor(url, titleStr, linkText)
		} else {
			// anchor not allowed here/invalid markup
			currPos = startIdx + 1
			continue
		}
		if c.extras.Has("smarty-pants") {
			result = strings.ReplaceAll(result, `"`, c.escapeTable.GetOr(`"`, ""))
		}
		// <img> is allowed from currPos onwards, <a> only from anchorAllowedPos
		// onwards, so images may live inside <a> tags but anchors cannot nest.
		currPos = startIdx + skip
		anchorAllowedPos = startIdx + len(result)
		text = text[:startIdx] + result + text[urlEndIdx:]
	}
	return text, nil
}

// test mirrors LinkProcessor.test.
func (p *linkProcessor) test(text string) bool {
	return strings.Contains(text, "(") || strings.Contains(text, "[")
}

// doLinks mirrors _do_links: the Stage.LINKS implementation.
func (c *Converter) doLinks(text string) (string, error) {
	lp := newLinkProcessor(c, nil)
	if lp.test(text) {
		return lp.run(text)
	}
	return text, nil
}

// doAutoLinks mirrors _do_auto_links.
func (c *Converter) doAutoLinks(text string) (string, error) {
	text = autoLinkRe.SubFunc(text, c.autoLinkSub)
	text = autoEmailLinkRe.SubFunc(text, c.autoEmailLinkSub)
	return text, nil
}
