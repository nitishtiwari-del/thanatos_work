package markdown2

import (
	"strconv"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

var (
	strongRe = pyre.MustCompile(`(\*\*|__)(?=\S)(.+?[*_]?)(?<=\S)\1`, pyre.DotAll)
	emRe     = pyre.MustCompile(`(\*|_)(?=\S)(.*?\S)\1`, pyre.DotAll)
)

// doCodeSpans mirrors _do_code_spans.
func (c *Converter) doCodeSpans(text string) (string, error) {
	return codeSpanRe.SubFunc(text, c.codeSpanSub), nil
}

// codeSpanSub mirrors _code_span_sub.
func (c *Converter) codeSpanSub(m *pyre.Match) string {
	ch := pyStripChars(m.Group(2), " \t")
	ch = c.encodeCode(ch)
	return "<code" + c.htmlClassStrFromTag("code") + ">" + ch + "</code>"
}

// escapeSpecialChars mirrors _escape_special_chars.
func (c *Converter) escapeSpecialChars(text string) (string, error) {
	var escaped strings.Builder
	isHTMLMarkup := false
	for _, token := range sortaHTMLTokenizeRe.Split(text, 0) {
		if isHTMLMarkup && isUnescapedRe.MatchString(token) != nil {
			// Within tags/HTML-comments/auto-links, encode * and _
			// so they don't conflict with their use in Markdown for
			// italics and strong.
			parts := isUnescapedRe.Split(token, -1)
			escapeSeq, rest := "", token
			if len(parts) >= 3 {
				escapeSeq, rest = parts[1], parts[2]
			}
			escaped.WriteString(strings.ReplaceAll(escapeSeq, `\\`, c.escapeTable.GetOr(`\`, "")))
			escaped.WriteString(strings.ReplaceAll(strings.ReplaceAll(rest,
				"*", c.escapeTable.GetOr("*", "")), "_", c.escapeTable.GetOr("_", "")))
		} else {
			escaped.WriteString(c.encodeBackslashEscapes(
				strings.ReplaceAll(strings.ReplaceAll(token, `\<`, "&lt;"), `\>`, "&gt;")))
		}
		isHTMLMarkup = !isHTMLMarkup
	}
	return escaped.String(), nil
}

// encodeBackslashEscapes mirrors _encode_backslash_escapes.
func (c *Converter) encodeBackslashEscapes(text string) string {
	for _, item := range c.escapeTable.Items() {
		text = strings.ReplaceAll(text, "\\"+item.Key, item.Val)
	}
	return text
}

// unescapeSpecialChars mirrors _unescape_special_chars.
func (c *Converter) unescapeSpecialChars(text string) string {
	replacements := newOrderedMap()
	for _, item := range c.escapeTable.Items() {
		replacements.SetIfAbsent(item.Val, item.Key)
	}
	for _, item := range c.codeTable.Items() {
		replacements.SetIfAbsent(item.Val, item.Key)
	}
	for _, item := range c.htmlBlocks.Items() {
		replacements.SetIfAbsent(item.Key, item.Val)
	}
	for {
		origText := text
		text = md5HashPattern.SubFunc(text, func(m *pyre.Match) string {
			if v, ok := replacements.Get(m.Text()); ok {
				return v
			}
			return m.Text()
		})
		if text == origText {
			break
		}
	}
	return text
}

// encodeAmpsAndAngles mirrors _encode_amps_and_angles.
func (c *Converter) encodeAmpsAndAngles(text string) string {
	out, _ := c.encodeAmpsAndAnglesErr(text)
	return out
}

func (c *Converter) encodeAmpsAndAnglesErr(text string) (string, error) {
	text = ampersandRe.SubFunc(text, func(*pyre.Match) string { return "&amp;" })
	text = pyreSubAll(escapedAmpersandRe, text, `&amp;\1`)
	text = pyreSubAll(nakedLtRe, text, "&lt;")
	text = pyreSubAll(nakedGtRe, text, "&gt;")
	return text, nil
}

// autoLinkSub mirrors _auto_link_sub.
func (c *Converter) autoLinkSub(m *pyre.Match) string {
	g1 := m.Group(1)
	return "<a href=\"" + c.protectURL(g1) + "\">" + htmlEscapeURL(g1, c.safeMode, "") + "</a>"
}

// autoEmailLinkSub mirrors _auto_email_link_sub.
func (c *Converter) autoEmailLinkSub(m *pyre.Match) string {
	return c.encodeEmailAddress(c.unescapeSpecialChars(m.Group(1)))
}

// encodeEmailAddress mirrors _encode_email_address.
func (c *Converter) encodeEmailAddress(addr string) string {
	var chars []string
	for _, ch := range "mailto:" + addr {
		chars = append(chars, xmlEncodeEmailCharAtRandom(ch))
	}
	inner := strings.Join(chars, "")
	return "<a href=\"" + inner + "\">" + strings.Join(chars[7:], "") + "</a>"
}

// xmlEncodeEmailCharAtRandom mirrors _xml_encode_email_char_at_random.
func xmlEncodeEmailCharAtRandom(ch rune) string {
	r := randFloat()
	// Roughly 10% raw, 45% hex, 45% dec.
	// '@' *must* be encoded. I [John Gruber] insist.
	// Issue 26: '_' must be encoded.
	if r > 0.9 && ch != '@' && ch != '_' {
		return string(ch)
	} else if r < 0.45 {
		// The [1:] is to drop leading '0': 0x63 -> x63
		return "&#x" + strconv.FormatInt(int64(ch), 16) + ";"
	}
	return "&#" + anyToString(int(ch)) + ";"
}

// doItalicsAndBold mirrors _do_italics_and_bold.
func (c *Converter) doItalicsAndBold(text string) (string, error) {
	if c.iabProcessor == nil {
		c.iabProcessor = &gfmItalicAndBoldProcessor{md: c, hashTable: newOrderedMap()}
	}
	if c.iabProcessor.test(text) {
		return c.iabProcessor.run(text)
	}
	return text, nil
}

// hashSpan mirrors _hash_span.
func (c *Converter) hashSpan(text string, hashTable *orderedMap) string {
	if hashTable == nil {
		hashTable = c.htmlSpans
	}
	key := hashText(text)
	hashTable.Set(key, text)
	return key
}

// unhashHTMLSpans mirrors _unhash_html_spans.
func (c *Converter) unhashHTMLSpans(text string) string {
	return c.unhashHTMLSpansOpts(text, true, false)
}

func (c *Converter) unhashHTMLSpansOpts(text string, spans, code bool) string {
	orig := ""
	for text != orig {
		orig = text
		if spans {
			for _, item := range c.htmlSpans.Items() {
				text = strings.ReplaceAll(text, item.Key, item.Val)
			}
		}
		if code {
			for _, item := range c.codeTable.Items() {
				text = strings.ReplaceAll(text, item.Val, item.Key)
			}
		}
	}
	return text
}

// sanitizeHTML mirrors _sanitize_html.
func (c *Converter) sanitizeHTML(s string) string {
	switch c.safeMode {
	case "replace":
		return htmlRemovedText
	case "escape":
		s = ampersandRe.SubFunc(s, func(*pyre.Match) string { return "&amp;" })
		s = strings.ReplaceAll(s, "<", "&lt;")
		s = strings.ReplaceAll(s, ">", "&gt;")
		return s
	}
	// The original raises MarkdownError here for any other safe mode. The
	// hashing callbacks have no way to propagate it, so it is recorded and
	// reported by the end of the conversion.
	if c.pendingErr == nil {
		c.pendingErr = newMarkdownError(
			"invalid value for 'safe_mode': %s (must be 'escape' or 'replace')", pyRepr(c.safeMode))
	}
	return ""
}

// protectURL mirrors _protect_url.
func (c *Converter) protectURL(url string) string {
	if url == "" {
		return url
	}
	charset := ""
	if m := dataURLRe.MatchString(url); m != nil {
		mime, _ := m.NamedGroup("mime")
		if mime == "" {
			mime = ""
		}
		if strings.HasPrefix(mime, "image/") {
			if token, _ := m.NamedGroup("token"); token == ";base64" {
				charset = "base64"
			}
		}
	} else {
		url = c.unhashHTMLSpansOpts(url, true, true)
		url = strings.ReplaceAll(strings.ReplaceAll(url,
			"*", c.escapeTable.GetOr("*", "")), "_", c.escapeTable.GetOr("_", ""))
	}
	url = htmlEscapeURL(url, c.safeMode, charset)
	key := hashText(url)
	c.escapeTable.Set(url, key)
	return key
}

// isAutoLink mirrors _is_auto_link.
func (c *Converter) isAutoLink(text string) bool {
	if strings.Contains(text, ":") {
		if m := autoLinkRe.MatchString(text); m != nil {
			return c.safeMode == "" || c.safeHrefRe().MatchString(m.Group(1)) != nil
		}
	}
	if strings.Contains(text, "@") && autoEmailLinkRe.MatchString(text) != nil {
		return true
	}
	return false
}

// encodeIncompleteTags mirrors _encode_incomplete_tags.
func (c *Converter) encodeIncompleteTags(text string) string {
	if c.safeMode != "replace" && c.safeMode != "escape" {
		return text
	}
	if c.isAutoLink(text) {
		return text
	}
	return incompleteTagsRe.SubFunc(text, func(m *pyre.Match) string {
		t := m.Text()
		if matchAtStart(isUnescapedRe, t) == "" {
			t = strings.ReplaceAll(t, `\<`, "&lt;")
		}
		return strings.ReplaceAll(t, "<", "&lt;")
	})
}

var incompleteTagsRe = pyre.MustCompile(`\\*<(!--|/?\w+?(?!\w)\s*?.*?(?:[\s/]+?|$))`, 0)

// hashHTMLSpans mirrors _hash_html_spans.
func (c *Converter) hashHTMLSpans(text string) (string, error) {
	codeHashes := newOrderedMap()
	ltHash := hashText("&lt;")
	c.codeTable.Set("&lt;", ltHash)
	text = codeSpanRe.SubFunc(text, func(m *pyre.Match) string {
		return c.hashSpan(strings.ReplaceAll(m.Text(), "<", ltHash), codeHashes)
	})

	splitTokens := sortaHTMLTokenizeRe.Split(text, 0)
	var tokens []string
	index := 0
	for index < len(splitTokens) {
		isHTMLMarkup := index%2 != 0
		token := splitTokens[index]
		isCode := c.isCodeSpan(splitTokens, index, token)

		if isHTMLMarkup && !c.isAutoLink(token) && !isCode {
			isComment := c.isComment(token)
			if isComment != nil {
				tokens = append(tokens, c.hashSpan(c.sanitizeHTML(isComment.Group(1)), nil))
				tokens = append(tokens, c.sanitizeHTML(isComment.Group(2)))
				tokens = append(tokens, c.hashSpan(c.sanitizeHTML(isComment.Group(3)), nil))
			} else if isUnescapedRe.MatchString(token) == nil {
				escaped, err := c.escapeSpecialChars(token)
				if err != nil {
					return "", err
				}
				tokens = append(tokens, c.sanitizeHTML(escaped))
			} else {
				tokens = append(tokens, c.hashSpan(c.sanitizeHTML(token), nil))
			}
		} else if isHTMLMarkup && isCode {
			tokens = append(tokens, pySlice(splitTokens, index, index+3)...)
			index += 3
			continue
		} else {
			tokens = append(tokens, c.encodeIncompleteTags(token))
		}
		index++
	}

	text = strings.Join(tokens, "")
	for _, item := range codeHashes.Items() {
		text = strings.ReplaceAll(text, item.Key, item.Val)
	}
	return text, nil
}

var commentHTMLRe = pyre.MustCompile(`(<!--)(.*)(-->)`, pyre.DotAll)

// isComment mirrors the _is_comment closure: in replace mode comments are
// handled as a whole, so it never matches.
func (c *Converter) isComment(token string) *pyre.Match {
	if c.safeMode == "replace" {
		return nil
	}
	return commentHTMLRe.MatchString(token)
}

// isCodeSpan mirrors the _is_code_span closure of _hash_html_spans.
func (c *Converter) isCodeSpan(tokens []string, index int, token string) bool {
	var peek []string
	switch token {
	case "<code>":
		peek = pySlice(tokens, index, index+3)
	case "</code>":
		peek = pySlice(tokens, index-2, index+1)
	default:
		return false
	}
	return codeSpanHashRe.MatchString(strings.Join(peek, "")) != nil
}

// pySlice slices a list the way Python does, including negative starts.
func pySlice(list []string, start, stop int) []string {
	n := len(list)
	if start < 0 {
		start += n
		if start < 0 {
			start = 0
		}
	}
	if stop > n {
		stop = n
	}
	if stop < 0 {
		stop += n
	}
	if start >= stop {
		return nil
	}
	return list[start:stop]
}

var codeSpanHashRe = pyre.MustCompile(`<code>md5-[A-Fa-f0-9]{32}</code>`, 0)
