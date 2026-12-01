package markdown2

import (
	"fmt"
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

// https://developer.mozilla.org/en-US/docs/Glossary/Void_element
const voidTags = `area|base|br|col|embed|hr|img|input|link|meta|param|source|track|wbr`

const html5Tags = `|address|article|aside|canvas|figcaption|figure|footer|header|main|nav|section|video`

const blockTagsA = `blockquote|body|dd|del|div|dl|dt|fieldset|form|h[1-6]|head|hr|html|iframe|ins|li|math|noscript|ol|p|pre|script|style|table|tfoot|ul` + html5Tags

const blockTagsB = `blockquote|div|dl|fieldset|form|h[1-6]|head|iframe|math|noscript|ol|p|pre|script|style|table|ul` + html5Tags

const spanTags = `a|abbr|acronym|b|bdo|big|br|button|cite|code|dfn|em|i|img|input|kbd|label|map|object|output|q` +
	`|samp|script|select|small|span|strong|sub|sup|textarea|time|tt|var`

var (
	voidTagsRe = pyre.MustCompile(voidTags, 0)

	liberalTagBlockRe = pyre.MustCompile(`
        (                       # save in \1
            ^                   # start of line  (with re.M)
            <(`+blockTagsB+`)   # start tag = \2
            \b                  # word break
            (.*\n)*?            # any number of lines, minimally matching
            .*</\2>             # the matching end tag
            [ \t]*              # trailing spaces/tabs
            (?=\n+|\Z)          # followed by a newline or end of document
        )
        `, pyre.Verbose|pyre.Multiline)

	htmlMarkdownAttrRe = pyre.MustCompile(`\s+markdown(?:="1"|='1'|=1)?(?![^\s/>\b])`, 0)

	firstTagCharRe = pyre.MustCompile(`.*?<(\S).*?\s*>`, pyre.DotAll)

	codeSpanHashRe = pyre.MustCompile(`<code>md5-[A-Fa-f0-9]{32}</code>`, 0)

	commentSplitRe = pyre.MustCompile(`(<!--)(.*)(-->)`, 0)
)

// hashHTMLBlockSub hashes a block of raw HTML, handling safe mode, the
// markdown-in-html extra and mixed header ids.
func (c *Converter) hashHTMLBlockSub(html string, tag string, raw bool) string {
	if tag == "" {
		m := firstTagCharRe.MatchAt(html, 0)
		if m == nil {
			fail(fmt.Errorf("markdown2: no tag found in HTML block %q", html))
		}
		tag = m.Group(1)
	}

	switch {
	case raw && c.safeMode != "":
		html = c.sanitizeHTML(html)
	case c.hasExtra("markdown-in-html") && strings.Contains(html, "markdown"):
		firstLine, _, _ := strings.Cut(html, "\n")
		if m := htmlMarkdownAttrRe.Find(firstLine, 0); m != nil {
			lines := strings.Split(html, "\n")
			// If markdown is on the same line as the opening tag then split
			// it across two lines.
			head := filterEmpty(pyre.MustCompile(`(.*?<`+tag+`.*markdown.*?>)`, 0).Split(lines[0], -1))
			lines = append(head, lines[1:]...)
			// Same for the closing tag.
			tail := filterEmpty(pyre.MustCompile(`(\s*?</`+tag+`>.*?$)`, 0).Split(lines[len(lines)-1], -1))
			lines = append(pySliceList(lines, 0, len(lines)-1), tail...)
			if len(lines) == 0 {
				fail(fmt.Errorf("markdown2: empty markdown-in-html block %q", html))
			}

			firstLine = lines[0]
			middle := strings.Join(pySliceList(lines, 1, len(lines)-1), "\n")
			lastLine := lines[len(lines)-1]
			firstLine = pySliceStr(firstLine, 0, m.Start()) + pySliceStr(firstLine, m.End(), len(firstLine))
			fKey := hashText(firstLine)
			c.htmlBlocks.Set(fKey, firstLine)
			lKey := hashText(lastLine)
			c.htmlBlocks.Set(lKey, lastLine)
			return "\n\n" + fKey + "\n\n" + middle + "\n\n" + lKey + "\n\n"
		}
	case optBool(c.extraOpts("header-ids"), "mixed", false) && hTagRe.MatchAt(html, 0) != nil:
		html = hTagRe.ReplaceFunc(html, -1, c.hTagSub)
	}
	key := hashText(html)
	c.htmlBlocks.Set(key, html)
	return "\n\n" + key + "\n\n"
}

func filterEmpty(items []string) []string {
	out := items[:0:0]
	for _, i := range items {
		if i != "" {
			out = append(out, i)
		}
	}
	return out
}

// hashHTMLBlocks turns block-level HTML into hash placeholders. raw indicates
// that the HTML comes from the original source, which matters in safe mode.
func (c *Converter) hashHTMLBlocks(text string, raw bool) string {
	return c.markStage(stageHashHTML, text, func(text string) string {
		return c.hashHTMLBlocksInner(text, raw)
	})
}

func (c *Converter) hashHTMLBlocksInner(text string, raw bool) string {
	if !strings.Contains(text, "<") {
		return text
	}

	sub := func(block string) string { return c.hashHTMLBlockSub(block, "", raw) }

	// First, look for nested blocks: the outermost tags must start at the
	// left margin and inner blocks must be indented.
	text = c.strictTagBlockSub(text, blockTagsA, sub, false)

	// Now match more liberally, simply from "\n<tag>" to "</tag>\n".
	text = liberalTagBlockRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		return c.hashHTMLBlockSub(m.Group(1), m.Group(2), raw)
	})

	// Now the same for spans that are acting like blocks, e.g. an anchor
	// split over multiple lines for readability. Inline elements can't
	// contain block level elements, so only the span gamut is required.
	text = c.strictTagBlockSub(text, spanTags, func(t string) string {
		return c.hashHTMLBlockSub(c.runSpanGamut(t), "", raw)
	}, false)

	// Special case just for <hr />.
	if strings.Contains(text, "<hr") {
		text = hrTagRe(c.tabWidth).ReplaceFunc(text, -1, func(m *pyre.Match) string {
			return c.hashHTMLBlockSub(m.Group(1), m.Group(2), raw)
		})
	}

	// Special case for standalone HTML comments.
	if strings.Contains(text, "<!--") {
		start := 0
		for {
			if start > len(text) {
				break
			}
			startIdx := strings.Index(text[start:], "<!--")
			if startIdx < 0 {
				break
			}
			startIdx += start
			endIdx := strings.Index(text[startIdx:], "-->")
			if endIdx < 0 {
				break
			}
			endIdx += startIdx + 3

			// Start position for the next comment block search.
			start = endIdx

			// Validate whitespace before the comment.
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
				if startIdx == 0 { //nolint:revive // mirrors the original's cases
					// start of document
				} else if startIdx == 1 && text[0] == '\n' {
					startIdx = 0 // to match minute detail of Markdown.pl regex
				} else if startIdx >= 2 && text[startIdx-2:startIdx] == "\n\n" {
					// preceded by a blank line
				} else {
					break
				}
			}

			// Validate whitespace after the comment.
			for endIdx < len(text) {
				if text[endIdx] != ' ' && text[endIdx] != '\t' {
					break
				}
				endIdx++
			}
			switch tail := text[endIdx:min(endIdx+2, len(text))]; tail {
			case "", "\n", "\n\n":
			default:
				continue
			}

			html := text[startIdx:endIdx]
			if raw && c.safeMode != "" {
				html = c.sanitizeHTML(html)
			}
			key := hashText(html)
			c.htmlBlocks.Set(key, html)
			text = text[:startIdx] + "\n\n" + key + "\n\n" + text[endIdx:]
		}
	}

	if c.hasExtra("xml") {
		// Treat XML processing instructions and namespaced one-liner tags as
		// if they were block HTML tags.
		text = xmlOnelinerRe(c.tabWidth).ReplaceFunc(text, -1, func(m *pyre.Match) string {
			return c.hashHTMLBlockSub(m.Group(1), "", raw)
		})
	}

	return text
}

var strictTagBlockCache = map[string]*pyre.Regexp{}

func strictTagBlockRe(allowIndent bool, currentTag string) *pyre.Regexp {
	limit := "0"
	if allowIndent {
		limit = ""
	}
	key := limit + "\x00" + currentTag
	if re, ok := strictTagBlockCache[key]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`^(\s{0,%s})(?:</code>(?=</pre>))?(</?(%s)\b>?)`, limit, currentTag), 0)
	strictTagBlockCache[key] = re
	return re
}

// strictTagBlockSub finds and substitutes HTML blocks within blocks of text.
func (c *Converter) strictTagBlockSub(text, htmlTagsRe string, callback func(string) string, allowIndent bool) string {
	tagCount := 0
	currentTag := htmlTagsRe
	block := ""
	var result strings.Builder

	for _, chunk := range pySplitLines(text, true) {
		isMarkup := strictTagBlockRe(allowIndent, currentTag).MatchAt(chunk, 0)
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
			result.WriteString(block)
			block = ""
		}
	}
	result.WriteString(block)
	return result.String()
}

func (c *Converter) tagIsClosed(tagName, text string) bool {
	if voidTagsRe.MatchAt(tagName, 0) != nil {
		return true
	}

	// Count open tags per line; tags split over multiple lines are ignored.
	openTag := "<" + tagName
	openCount := 0
	for _, line := range pySplitLines(text, false) {
		pos := strings.Index(line, openTag)
		for pos != -1 {
			end := strings.Index(line[pos:], ">")
			if end == -1 {
				break
			}
			openCount++
			next := strings.Index(line[pos+end+1:], openTag)
			if next == -1 {
				pos = -1
			} else {
				pos = pos + end + 1 + next
			}
		}
	}
	if openCount != strings.Count(text, "</"+tagName+">") {
		return false
	}

	closeIndex := strings.Index(text, "</"+tagName)
	openIndex := strings.Index(text, "<"+tagName)
	return openIndex != -1 && closeIndex != -1 && openIndex < closeIndex
}

// tagImbalance returns the difference between opening and closing tags.
func (c *Converter) tagImbalance(tagName, text string) int {
	if voidTagsRe.MatchAt(tagName, 0) != nil {
		return 0
	}
	count := 0
	for _, tag := range pyre.MustCompile(`<(/)?`+tagName+`\b>?`, 0).FindAll(text) {
		if tag.Has(1) {
			count--
		} else {
			count++
		}
	}
	return count
}

// sortaHTMLTokenizeRe splits text into HTML markup and non-markup tokens.
// Auto-links are identified as "tag" tokens.
var sortaHTMLTokenizeRe = pyre.MustCompile(`
        (
            \\*  # escapes
            (?:
                # tag
                </?
                (?:\w+)         # tag name
                (?:             # attributes
                    \s+                           # whitespace after tag
                    [^\s<>"'=/][^<>"'=/]*=        # attr name, can't start with whitespace
                    (?:"[^"]*?"|'[^']*?'|[^<>"'=/\s]+)  # value, quoted or unquoted. If unquoted, no spaces allowed
                )*
                \s*/?>
                |
                # auto-link (e.g., <http://www.activestate.com/>)
                <[\w~:/?#\[\]@!$&'\(\)*+,;%=\.\\-]+>
                |
                <!--.*?-->      # comment
                |
                <\?.*?\?>       # processing instruction
            )
        )
        `, pyre.Verbose)

// isUnescapedRe matches pairs of backslashes not followed by another one.
var isUnescapedRe = pyre.MustCompile(`^((?:\\\\)*(?!\\))`, 0)

// escapeSpecialChars hides Markdown metacharacters inside HTML markup.
func (c *Converter) escapeSpecialChars(text string) string {
	return c.markStage(stageEscapeSpecial, text, c.escapeSpecialCharsInner)
}

func (c *Converter) escapeSpecialCharsInner(text string) string {
	var escaped strings.Builder
	isHTMLMarkup := false
	for _, token := range sortaHTMLTokenizeRe.Split(text, -1) {
		if isHTMLMarkup && isUnescapedRe.MatchAt(token, 0) != nil {
			// Within tags, HTML comments and auto-links, encode * and _ so
			// they don't conflict with their use in Markdown.
			parts := isUnescapedRe.Split(token, -1)
			escapeSeq, rest := "", token
			if len(parts) > 1 {
				escapeSeq, rest = parts[1], parts[2]
			}
			escaped.WriteString(strings.ReplaceAll(escapeSeq, `\\`, c.escapeTable.GetOr(`\`, "")))
			rest = strings.ReplaceAll(rest, "*", c.escapeTable.GetOr("*", ""))
			rest = strings.ReplaceAll(rest, "_", c.escapeTable.GetOr("_", ""))
			escaped.WriteString(rest)
		} else {
			token = strings.ReplaceAll(token, `\<`, "&lt;")
			token = strings.ReplaceAll(token, `\>`, "&gt;")
			escaped.WriteString(c.encodeBackslashEscapes(token))
		}
		isHTMLMarkup = !isHTMLMarkup
	}
	return escaped.String()
}

func (c *Converter) isAutoLink(text string) bool {
	if strings.Contains(text, ":") {
		if m := autoLinkRe.MatchAt(text, 0); m != nil {
			return c.safeMode == "" || c.safeHref().MatchAt(m.Group(1), 0) != nil
		}
	}
	if strings.Contains(text, "@") && autoEmailLinkRe.MatchAt(text, 0) != nil {
		return true
	}
	return false
}

// hashHTMLSpans hides inline HTML during safe mode processing.
func (c *Converter) hashHTMLSpans(text string) string {
	return c.markStage(stageHashHTML, text, c.hashHTMLSpansInner)
}

func (c *Converter) hashHTMLSpansInner(text string) string {
	var splitTokens []string

	isCodeSpan := func(index int, token string) bool {
		var peek []string
		switch token {
		case "<code>":
			peek = pySliceList(splitTokens, index, index+3)
		case "</code>":
			peek = pySliceList(splitTokens, index-2, index+1)
		default:
			return false
		}
		return codeSpanHashRe.MatchAt(strings.Join(peek, ""), 0) != nil
	}

	isComment := func(token string) *pyre.Match {
		if c.safeMode == "replace" {
			// Don't bother processing each section of the comment in replace
			// mode: the whole thing is replaced anyway.
			return nil
		}
		return commentSplitRe.MatchAt(token, 0)
	}

	// Protect raw code spans from processing: they often contain anything
	// that looks like HTML. Swapping "<" for a hash that unescapes to "&lt;"
	// means nothing in here can come out as raw HTML.
	codeHashes := newOrdMap()
	ltHash := hashText("&lt;")
	c.codeTable.Set("&lt;", ltHash)
	text = codeSpanRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		return c.hashSpan(strings.ReplaceAll(m.Group(0), "<", ltHash), codeHashes)
	})

	var tokens []string
	splitTokens = sortaHTMLTokenizeRe.Split(text, -1)
	for index := 0; index < len(splitTokens); {
		isHTMLMarkup := index%2 != 0
		token := splitTokens[index]
		isCode := isCodeSpan(index, token)

		switch {
		case isHTMLMarkup && !c.isAutoLink(token) && !isCode:
			if m := isComment(token); m != nil {
				tokens = append(tokens, c.hashSpan(c.sanitizeHTML(m.Group(1)), nil))
				// Sanitise but leave the comment body intact for further
				// markdown processing.
				tokens = append(tokens, c.sanitizeHTML(m.Group(2)))
				tokens = append(tokens, c.hashSpan(c.sanitizeHTML(m.Group(3)), nil))
			} else if isUnescapedRe.MatchAt(token, 0) == nil {
				// Escaped HTML: escape any special chars and add it as-is.
				tokens = append(tokens, c.sanitizeHTML(c.escapeSpecialChars(token)))
			} else {
				tokens = append(tokens, c.hashSpan(c.sanitizeHTML(token), nil))
			}
		case isHTMLMarkup && isCode:
			// Code span contents are hashed, so this is safe to add directly.
			tokens = append(tokens, pySliceList(splitTokens, index, index+3)...)
			index += 3
			continue
		default:
			tokens = append(tokens, c.encodeIncompleteTags(token))
		}
		index++
	}

	text = strings.Join(tokens, "")
	// Put markdown code spans back into the text for processing.
	for _, item := range codeHashes.Items() {
		text = strings.ReplaceAll(text, item.Key, item.Value)
	}
	return text
}

// pySliceList slices a list using Python's semantics, including negative
// indices and out of range bounds.
func pySliceList(list []string, i, j int) []string {
	n := len(list)
	if i < 0 {
		i += n
		if i < 0 {
			i = 0
		}
	}
	if j < 0 {
		j += n
		if j < 0 {
			j = 0
		}
	}
	if i > n {
		i = n
	}
	if j > n {
		j = n
	}
	if i > j {
		return nil
	}
	return list[i:j]
}

// unhashHTMLSpans recursively restores hashed spans and, optionally, code.
func (c *Converter) unhashHTMLSpans(text string, spans, code bool) string {
	orig := ""
	for text != orig {
		orig = text
		if spans {
			for _, item := range c.htmlSpans.Items() {
				text = strings.ReplaceAll(text, item.Key, item.Value)
			}
		}
		if code {
			for _, item := range c.codeTable.Items() {
				text = strings.ReplaceAll(text, item.Value, item.Key)
			}
		}
	}
	return text
}

func (c *Converter) sanitizeHTML(s string) string {
	switch c.safeMode {
	case "replace":
		return htmlRemovedText
	case "escape":
		// Use a smart ampersand sub to avoid re-sanitizing stuff like "&lt;".
		s = ampersandRe.Replace(s, "&amp;")
		s = strings.ReplaceAll(s, "<", "&lt;")
		s = strings.ReplaceAll(s, ">", "&gt;")
		return s
	default:
		failMarkdown("invalid value for 'safe_mode': %s (must be 'escape' or 'replace')", pyRepr(c.safeMode))
		return ""
	}
}

// pyRepr renders a string the way Python's %r does for plain strings.
func pyRepr(s string) string {
	quote := "'"
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		quote = `"`
	}
	var sb strings.Builder
	sb.WriteString(quote)
	for _, r := range s {
		switch r {
		case '\\':
			sb.WriteString(`\\`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if string(r) == quote {
				sb.WriteString(`\` + quote)
			} else {
				sb.WriteRune(r)
			}
		}
	}
	sb.WriteString(quote)
	return sb.String()
}

var incompleteTagsRe = pyre.MustCompile(`\\*<(!--|/?\w+?(?!\w)\s*?.*?(?:[\s/]+?|$))`, 0)

func (c *Converter) encodeIncompleteTags(text string) string {
	if c.safeMode != "replace" && c.safeMode != "escape" {
		return text
	}
	if c.isAutoLink(text) {
		// Not an incomplete tag: a link in the form <http://x.y.z>.
		return text
	}
	return incompleteTagsRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		t := m.Group(0)
		// Handle escaped incomplete tags by consuming and replacing escapes.
		if isUnescapedRe.MatchAt(t, 0) == nil {
			t = strings.ReplaceAll(t, `\<`, "&lt;")
		}
		return strings.ReplaceAll(t, "<", "&lt;")
	})
}

func (c *Converter) encodeBackslashEscapes(text string) string {
	for _, item := range c.escapeTable.Items() {
		text = strings.ReplaceAll(text, `\`+item.Key, item.Value)
	}
	return text
}

var (
	nakedLtRe = pyre.MustCompile(`<(?![a-z/?\$!])`, pyre.IgnoreCase)
	nakedGtRe = pyre.MustCompile(`(?<![a-z0-9?!/'"-])>`, pyre.IgnoreCase)
)

// encodeAmpsAndAngles encodes ampersands and angle brackets that need it.
func (c *Converter) encodeAmpsAndAngles(text string) string {
	text = ampersandRe.Replace(text, "&amp;")
	text = escapedAmpRe.Replace(text, `&amp;\1`)
	text = nakedLtRe.Replace(text, "&lt;")
	text = nakedGtRe.Replace(text, "&gt;")
	return text
}

var memoXMLOneliner = map[int]*pyre.Regexp{}

// xmlOnelinerRe matches a standalone XML processing instruction.
func xmlOnelinerRe(tabWidth int) *pyre.Regexp {
	if re, ok := memoXMLOneliner[tabWidth]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`
        (?:
            (?<=\n\n)       # Starting after a blank line
            |               # or
            \A\n?           # the beginning of the doc
        )
        (                           # save in $1
            [ ]{0,%d}
            (?:
                <\?\w+\b\s+.*?\?>   # XML processing instruction
                |
                <\w+:\w+\b\s+.*?/>  # namespaced single tag
            )
            [ \t]*
            (?=\n{2,}|\Z)       # followed by a blank line or end of document
        )
        `, tabWidth-1), pyre.Verbose)
	memoXMLOneliner[tabWidth] = re
	return re
}

var memoHrTag = map[int]*pyre.Regexp{}

func hrTagRe(tabWidth int) *pyre.Regexp {
	if re, ok := memoHrTag[tabWidth]; ok {
		return re
	}
	re := pyre.MustCompile(fmt.Sprintf(`
        (?:
            (?<=\n\n)       # Starting after a blank line
            |               # or
            \A\n?           # the beginning of the doc
        )
        (                       # save in \1
            [ ]{0,%d}
            <(hr)               # start tag = \2
            \b                  # word break
            ([^<>])*?           #
            /?>                 # the matching end tag
            [ \t]*
            (?=\n{2,}|\Z)       # followed by a blank line or end of document
        )
        `, tabWidth-1), pyre.Verbose)
	memoHrTag[tabWidth] = re
	return re
}
