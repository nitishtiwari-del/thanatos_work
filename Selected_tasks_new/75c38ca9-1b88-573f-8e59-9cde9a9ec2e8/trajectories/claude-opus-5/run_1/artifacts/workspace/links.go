package markdown2

import (
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

var (
	inlineLinkTitleRe = pyre.MustCompile(`
            (                   # \1
              [ \t]+
              (['"])            # quote char = \2
              (?P<title>.*?)
              \2
            )?                  # title is optional
          \)$
        `, pyre.Verbose|pyre.DotAll)

	tailOfReferenceLinkRe = pyre.MustCompile(`
          # Match tail of: [text][id]
          [ ]?          # one optional space
          (?:\n[ ]*)?   # one optional newline followed by spaces
          \[
            (?P<id>[^\[\]]*?)
          \]
        `, pyre.Verbose|pyre.DotAll)

	stripAnglebracketsRe = pyre.MustCompile(`<(.*)>.*`, 0)

	shortrefTailRe = pyre.MustCompile(`[ ]?(?:\n[ ]*)?(?!\[)`, 0)
)

// linkProcessor turns Markdown link shortcuts into <a> and <img> tags.
type linkProcessor struct {
	md      *Converter
	options map[string]any

	// parseInline parses an inline anchor or image. Subclasses override it.
	parseInline func(text, linkText string, startIdx int) (newText, url, title string, hasTitle bool, endIdx int, ok bool)
}

func newLinkProcessor(md *Converter, options any) *linkProcessor {
	p := &linkProcessor{md: md, options: extraOptions(options)}
	p.parseInline = p.parseInlineAnchorOrImage
	return p
}

func (p *linkProcessor) test(text string) bool {
	return strings.Contains(text, "(") || strings.Contains(text, "[")
}

// parseInlineAnchorOrImage extracts an inline anchor or image from text.
func (p *linkProcessor) parseInlineAnchorOrImage(text, _ string, startIdx int) (string, string, string, bool, int, bool) {
	idx := findNonWhitespace(text, startIdx+1)
	if idx == len(text) {
		return "", "", "", false, 0, false
	}
	endIdx := idx
	hasAngleBrackets := text[idx] == '<'
	if hasAngleBrackets {
		endIdx = findBalanced(text, endIdx+1, '<', '>')
	}
	endIdx = findBalanced(text, endIdx, '(', ')')
	m := inlineLinkTitleRe.Find(text[:endIdx], idx)
	if m == nil {
		return "", "", "", false, 0, false
	}
	url := text[idx:m.Start()]
	title, hasTitle := m.NamedOK("title")
	if hasAngleBrackets {
		url = stripAnglebracketsRe.Replace(url, `\1`)
	}
	return text, url, title, hasTitle, endIdx, true
}

// processLinkShortrefs converts shortcut reference links to normal ones.
func (p *linkProcessor) processLinkShortrefs(text, linkText string, startIdx int) (*pyre.Match, string) {
	var m *pyre.Match
	// Check if there's no trailing id section.
	if linkText != "" && shortrefTailRe.MatchAt(text[startIdx:], 0) != nil {
		// Try a match with "[]" inserted into the text.
		candidate := text[:startIdx] + "[]" + text[startIdx:]
		m = tailOfReferenceLinkRe.MatchAt(candidate, startIdx)
		if m != nil {
			// Only modify `text` if the link id is valid, so that `[abc]`
			// doesn't come out as `[abc][]`.
			id := strings.ToLower(m.Named("id"))
			if id == "" {
				id = strings.ToLower(linkText)
			}
			if p.md.urls.Has(id) {
				text = candidate
			} else {
				m = nil
			}
		}
	}
	return m, text
}

// parseRefAnchorOrRefImage extracts a reference anchor or image from text.
func (p *linkProcessor) parseRefAnchorOrRefImage(text, linkText string, startIdx int) (string, string, bool, string, bool, int, bool) {
	var m *pyre.Match
	if p.md.hasExtra("link-shortrefs") {
		m, text = p.processLinkShortrefs(text, linkText, startIdx)
	}
	if m == nil {
		m = tailOfReferenceLinkRe.MatchAt(text, startIdx)
	}
	if m == nil {
		// Text isn't markup.
		return "", "", false, "", false, 0, false
	}

	linkID := strings.ToLower(m.Named("id"))
	if linkID == "" {
		linkID = strings.ToLower(linkText) // for links like [this][]
	}

	url, hasURL := p.md.urls.Get(linkID)
	title, hasTitle := p.md.titles.Get(linkID)
	return text, url, hasURL, title, hasTitle, m.End(), true
}

// processImage renders an <img> tag and the length of the part of the result
// the link processor should skip.
func (p *linkProcessor) processImage(url, titleAttr, linkText string) (string, int) {
	imgClassStr := p.md.htmlClassStrFromTag("img")
	result := fmt.Sprintf(`<img src="%s" alt="%s"%s%s%s`,
		p.md.protectURL(url),
		p.md.hashSpan(xmlEscapeAttr(linkText, true), nil),
		titleAttr, imgClassStr, p.md.emptyElementSuffix)
	return result, len(result)
}

// processAnchor renders an <a> tag and the length of its opening tag.
func (p *linkProcessor) processAnchor(url, titleAttr, linkText string) (string, int) {
	var resultHead string
	if p.md.safeMode != "" && p.md.safeHref().MatchAt(url, 0) == nil {
		resultHead = fmt.Sprintf(`<a href="#"%s>`, titleAttr)
	} else {
		resultHead = fmt.Sprintf(`<a href="%s"%s>`, p.md.protectURL(url), titleAttr)
	}
	return resultHead + linkText + "</a>", len(resultHead)
}

func (p *linkProcessor) optTags() []string {
	v, ok := p.options["tags"]
	if !ok {
		return nil
	}
	switch list := v.(type) {
	case []string:
		return list
	case []any:
		out := make([]string, 0, len(list))
		for _, item := range list {
			s, _ := item.(string)
			out = append(out, s)
		}
		return out
	}
	return nil
}

func (p *linkProcessor) tagAllowed(tag string) bool {
	tags := p.optTags()
	if tags == nil {
		return true // defaults to the tag being processed
	}
	for _, t := range tags {
		if t == tag {
			return true
		}
	}
	return false
}

func (p *linkProcessor) run(text string) string {
	const maxLinkTextSentinel = 3000 // markdown2 issue 24

	// anchorAllowedPos supports img links inside anchors, but not anchors
	// inside anchors.
	anchorAllowedPos := 0
	currPos := 0

	for {
		// The next '[' is the start of an inline or reference anchor or
		// image, a footnote ref, or not markup at all.
		rel := strings.Index(text[currPos:], "[")
		if rel < 0 {
			break
		}
		startIdx := currPos + rel

		// Find the matching closing ']'. Markdown.pl allows matching
		// brackets in link text so we do too.
		bracketDepth := 0
		p2 := -1
		limit := startIdx + maxLinkTextSentinel
		if limit > len(text) {
			limit = len(text)
		}
		for i := startIdx + 1; i < limit; i++ {
			ch := text[i]
			if ch == ']' {
				bracketDepth--
				if bracketDepth < 0 {
					p2 = i
					break
				}
			} else if ch == '[' {
				bracketDepth++
			}
		}
		if p2 < 0 {
			// Closing bracket not found within the sentinel length.
			currPos = startIdx + 1
			continue
		}
		linkText := text[startIdx+1 : p2]

		// Fix for issue 341 - injecting XSS into link text.
		if p.md.safeMode != "" {
			linkText = p.md.hashHTMLSpans(linkText)
			linkText = p.md.unhashHTMLSpans(linkText, true, false)
		}

		// Check that this link is not inside an autolink.
		insideAutolink := false
		for _, autolink := range autoLinkRe.FindAll(text) {
			if (autolink.Start() < startIdx && startIdx < autolink.End()) ||
				(autolink.Start() < p2 && p2 < autolink.End()) {
				insideAutolink = true
				break
			}
		}
		if insideAutolink {
			currPos = startIdx + 1
			continue
		}

		// Possibly a footnote ref?
		if p.md.hasExtra("footnotes") && strings.HasPrefix(linkText, "^") {
			normedID := nonWordRe.Replace(linkText[1:], "-")
			if p.md.footnotes.Has(normedID) {
				result := fmt.Sprintf(
					`<sup class="footnote-ref" id="fnref-%s"><a href="#fn-%s">%s-%s</a></sup>`,
					normedID, normedID, p.md.footnoteMarker, normedID)
				text = text[:startIdx] + result + text[p2+1:]
			} else {
				// This id isn't defined, leave the markup alone.
				currPos = p2 + 1
			}
			continue
		}

		// Now determine what this is by the remainder.
		pos := p2 + 1

		var url, title string
		var hasTitle bool
		var urlEndIdx int

		if pos < len(text) && text[pos] == '(' {
			// Inline anchor or inline img.
			if !optBool(p.options, "inline", true) {
				currPos = startIdx + 1
				continue
			}
			newText, u, t, ht, end, ok := p.parseInline(text, linkText, pos)
			if !ok {
				currPos = startIdx + 1
				continue
			}
			text, url, title, hasTitle, urlEndIdx = newText, u, t, ht, end
		} else {
			// Reference anchor or reference img.
			if !optBool(p.options, "ref", true) {
				currPos = startIdx + 1
				continue
			}
			newText, u, hasURL, t, ht, end, ok := p.parseRefAnchorOrRefImage(text, linkText, pos)
			if !ok {
				currPos = startIdx + 1
				continue
			}
			text, url, title, hasTitle, urlEndIdx = newText, u, t, ht, end
			if !hasURL {
				// This id isn't defined, leave the markup alone and continue
				// from the end of the link title.
				currPos = pos
				continue
			}
		}

		titleStr := ""
		if hasTitle && title != "" {
			if p.md.safeMode != "" {
				// Expose span contents for escaping.
				title = p.md.unhashHTMLSpans(title, true, true)
			}
			title = xmlEscapeAttr(title, true)
			title = strings.ReplaceAll(title, "*", p.md.escapeTable.GetOr("*", ""))
			title = strings.ReplaceAll(title, "_", p.md.escapeTable.GetOr("_", ""))
			if p.md.safeMode != "" {
				title = p.md.hashSpan(title, nil)
			}
			titleStr = fmt.Sprintf(` title="%s"`, title)
		}

		var result string
		var skip int
		isImg := startIdx > 0 && text[startIdx-1] == '!'
		switch {
		case isImg:
			if !p.tagAllowed("img") {
				currPos = startIdx + 1
				continue
			}
			if linkText != "" && p.md.safeMode != "" {
				// Expose span contents for escaping.
				linkText = p.md.unhashHTMLSpans(linkText, true, true)
			}
			startIdx--
			result, skip = p.processImage(url, titleStr, linkText)
		case startIdx >= anchorAllowedPos:
			if !p.tagAllowed("a") {
				currPos = startIdx + 1
				continue
			}
			result, skip = p.processAnchor(url, titleStr, linkText)
		default:
			// Anchor not allowed here/invalid markup.
			currPos = startIdx + 1
			continue
		}

		if p.md.hasExtra("smarty-pants") {
			result = strings.ReplaceAll(result, `"`, p.md.escapeTable.GetOr(`"`, ""))
		}

		// Images can exist within <a> tags but anchors can only come after
		// the current anchor has been closed.
		currPos = startIdx + skip
		anchorAllowedPos = startIdx + len(result)
		text = text[:startIdx] + result + text[urlEndIdx:]
	}

	return text
}

// doLinks turns Markdown link shortcuts into XHTML <a> and <img> tags.
func (c *Converter) doLinks(text string) string {
	return c.markStage(stageLinks, text, func(text string) string {
		lp := newLinkProcessor(c, nil)
		if lp.test(text) {
			text = lp.run(text)
		}
		return text
	})
}
