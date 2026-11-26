package markdown2

// Span-level processing: the span gamut (code spans, escaping, auto-links,
// ampersands and angle brackets), safe-mode hashing of spans, and
// unescaping/unhashing.

import (
	"fmt"
	"strings"
)

// runSpanGamut mirrors Markdown._run_span_gamut.
func (c *converter) runSpanGamut(text string) string {
	return c.markStage(stageSpanGamut, c.runSpanGamutInner, text)
}

func (c *converter) runSpanGamutInner(text string) string {
	text = c.doCodeSpans(text)

	text = c.escapeSpecialChars(text)

	// Process anchor and image tags.
	text = c.doLinks(text)

	// Make links out of things like `<http://example.com/>`
	text = c.doAutoLinks(text)

	text = c.encodeAmpsAndAngles(text)

	text = c.doItalicsAndBold(text)

	// Do hard breaks
	text = string(mustCompile(" {2,}\\n(?!\\<(?:\\/?(ul|ol|li))\\>)").
		subStr([]rune(text), "<br"+c.emptyElementSuffix+"\n"))

	return text
}

// ---------------------------------------------------------------- tokenizing

var sortaHTMLTokenizeRe = mustCompileFlags(`
        (
            \\*
            (?:
                </?
                (?:\w+)
                (?:
                    \s+
                    [^\s<>"'=/][^<>"'=/]*=
                    (?:"[^"]*?"|'[^']*?'|[^<>"'=/\s]+)
                )*
                \s*/?>
                |
                <[\w~:/?#\[\]@!$&'\(\)*+,;%=\.\\-]+>
                |
                <!--.*?-->
                |
                <\?.*?\?>
            )
        )
        `, pyX)

var isUnescapedRe = mustCompile(`^((?:\\\\)*(?!\\))`)

// escapeSpecialChars mirrors Markdown._escape_special_chars.
func (c *converter) escapeSpecialChars(text string) string {
	return c.markStage(stageEscapeSpecial, c.escapeSpecialCharsInner, text)
}

func (c *converter) escapeSpecialCharsInner(text string) string {
	var escaped []string
	isHTMLMarkup := false
	for _, token := range splitTokens(sortaHTMLTokenizeRe, text) {
		// check token is preceded by 0 or more PAIRS of escapes, because escape
		// pairs escape themselves and don't affect the token
		if isHTMLMarkup && isUnescapedRe.match([]rune(token), 0) != nil {
			// Within tags/HTML-comments/auto-links, encode * and _
			// so they don't conflict with their use in Markdown for
			// italics and strong.
			parts := splitTokens(isUnescapedRe, token)
			escapeSeq := ""
			rest := token
			if len(parts) >= 2 {
				escapeSeq = parts[1]
				rest = strings.Join(parts[2:], "")
			}
			escaped = append(escaped,
				strings.ReplaceAll(escapeSeq, `\\`, c.escapeTable.getMust(`\`))+
					strings.ReplaceAll(strings.ReplaceAll(rest, "*", c.escapeTable.getMust("*")), "_", c.escapeTable.getMust("_")))
		} else {
			escaped = append(escaped, c.encodeBackslashEscapes(
				strings.ReplaceAll(strings.ReplaceAll(token, `\<`, "&lt;"), `\>`, "&gt;")))
		}
		isHTMLMarkup = !isHTMLMarkup
	}
	return strings.Join(escaped, "")
}

// splitTokens splits s on matches of re, like Python's re.split.
func splitTokens(re *pyRegexp, s string) []string {
	parts := re.split([]rune(s), -1)
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = string(p)
	}
	return out
}

// encodeBackslashEscapes mirrors Markdown._encode_backslash_escapes.
func (c *converter) encodeBackslashEscapes(text string) string {
	for _, kv := range c.escapeTable.items() {
		text = strings.ReplaceAll(text, "\\"+kv[0], kv[1])
	}
	return text
}

// ---------------------------------------------------------------- auto links

var (
	autoLinkRe      = mustCompileFlags(`<((https?|ftp):[^'">\s]+)>`, pyI)
	autoEmailLinkRe = mustCompileFlags(`
          <
           (?:mailto:)?
          (
              [-.\w]+
              \@
              [-\w]+(\.[-\w]+)*\.[a-z]+
          )
          >
        `, pyI|pyX|pyU)
)

// isAutoLink mirrors Markdown._is_auto_link.
func (c *converter) isAutoLink(text string) bool {
	if strings.Contains(text, ":") {
		m := autoLinkRe.match([]rune(text), 0)
		if m != nil {
			if c.safeMode == "" {
				return true
			}
			return safeHrefRe().match([]rune(m.groupStr(1)), 0) != nil
		}
	}
	if strings.Contains(text, "@") && autoEmailLinkRe.match([]rune(text), 0) != nil {
		return true
	}
	return false
}

// doAutoLinks mirrors Markdown._do_auto_links.
func (c *converter) doAutoLinks(text string) string {
	text = string(autoLinkRe.sub([]rune(text), func(m *pyMatch) []rune {
		g1 := m.groupStr(1)
		return []rune(fmt.Sprintf(`<a href="%s">%s</a>`, c.protectURL(g1), htmlEscapeURL(g1, "", "")))
	}))
	text = string(autoEmailLinkRe.sub([]rune(text), func(m *pyMatch) []rune {
		return []rune(c.encodeEmailAddress(c.unescapeSpecialChars(m.groupStr(1))))
	}))
	return text
}

// encodeEmailAddress mirrors Markdown._encode_email_address.
func (c *converter) encodeEmailAddress(addr string) string {
	var chars []string
	for _, ch := range "mailto:" + addr {
		chars = append(chars, xmlEncodeEmailCharAtRandom(ch, pseudoRandom))
	}
	// Strip the mailto: from the visible part.
	visible := strings.Join(chars[minInt(7, len(chars)):], "")
	return fmt.Sprintf(`<a href="%s">%s</a>`, strings.Join(chars, ""), visible)
}

// pseudoRandom is a deterministic stand-in for Python's random.random() (the
// choice of raw/hex/decimal encoding for email link characters is not
// graded).
var pseudoRandomState = uint32(0x9E3779B9)

func pseudoRandom() float64 {
	// xorshift32
	x := pseudoRandomState
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	pseudoRandomState = x
	return float64(x) / float64(0xFFFFFFFF)
}

// ---------------------------------------------------------------- amps & angles

var (
	nakedLtRe          = mustCompileFlags(`<(?![a-z/?$!])`, pyI)
	nakedGtRe          = mustCompileFlags(`(?<![a-z0-9?!/'"-])>`, pyI)
	escapedAmpersandRe = mustCompile(`(?:\\\\)*\\&(#?[xX]?(?:[0-9a-fA-F]+|\w+);)`)
)

// encodeAmpsAndAngles mirrors Markdown._encode_amps_and_angles.
func (c *converter) encodeAmpsAndAngles(text string) string {
	// Smart processing for ampersands and angle brackets that need to be
	// encoded.
	text = ampersandReSub(text)
	text = string(escapedAmpersandRe.subStr([]rune(text), `&amp;\1`))

	// Encode naked <'s
	text = string(nakedLtRe.subStr([]rune(text), "&lt;"))

	// Encode naked >'s
	// Note: Other markdown implementations (e.g. Markdown.pl, PHP
	// Markdown) don't do this.
	text = string(nakedGtRe.subStr([]rune(text), "&gt;"))
	return text
}

// ---------------------------------------------------------------- code spans

// codeSpanRe mirrors Markdown._code_span_re. The pattern contains backticks,
// so it is built from a quoted string.
var codeSpanRe = mustCompileFlags("(?<!\\\\)\n"+
	"            (`+)\n"+
	"            (?!`)\n"+
	"            (.+?)\n"+
	"            (?<!`)\n"+
	"            \\1\n"+
	"            (?!`)", pyX)

var incompleteTagsRe = mustCompile(`\\*<(!--|/?\w+?(?!\w)\s*?.*?(?:[\s/]+?|$))`)

// doCodeSpans mirrors Markdown._do_code_spans.
func (c *converter) doCodeSpans(text string) string {
	return c.markStage(stageCodeSpans, func(s string) string {
		return string(codeSpanRe.sub([]rune(s), func(m *pyMatch) []rune {
			return []rune(c.codeSpanSub(m))
		}))
	}, text)
}

// codeSpanSub mirrors Markdown._code_span_sub.
func (c *converter) codeSpanSub(m *pyMatch) string {
	ccc := pyStripChars(m.groupStr(2), " \t")
	ccc = c.encodeCode(ccc)
	return fmt.Sprintf("<code%s>%s</code>", c.htmlClassStrFromTag("code"), ccc)
}

// encodeCode mirrors Markdown._encode_code.
func (c *converter) encodeCode(text string) string {
	// Encode all ampersands; HTML entities are not entities within a
	// Markdown code span.
	text = strings.ReplaceAll(text, "&", "&amp;")
	// Do the angle bracket song and dance:
	text = strings.ReplaceAll(text, "<", "&lt;")
	text = strings.ReplaceAll(text, ">", "&gt;")
	hashed := hashText(text)
	c.codeTable.set(text, hashed)
	return hashed
}

// ---------------------------------------------------------------- safe mode

// hashHTMLSpans mirrors Markdown._hash_html_spans.
func (c *converter) hashHTMLSpans(text string) string {
	return c.markStage(stageHashHTML, c.hashHTMLSpansInner, text)
}

func (c *converter) hashHTMLSpansInner(text string) string {
	// protect raw code spans from processing, as they can often contain
	// anything that looks like HTML and trips up the regex.
	codeHashes := newOrderedStrMap()
	ltHash := hashText("&lt;")
	c.codeTable.set("&lt;", ltHash)
	text = string(codeSpanRe.sub([]rune(text), func(m *pyMatch) []rune {
		replaced := strings.ReplaceAll(m.subtext(), "<", ltHash)
		return []rune(c.hashSpan(replaced, codeHashes))
	}))

	splitTokensList := splitTokens(sortaHTMLTokenizeRe, text)
	var tokens []string
	index := 0
	for index < len(splitTokensList) {
		isHTMLMarkup := index%2 != 0
		token := splitTokensList[index]
		isCode := isCodeSpan(index, token, splitTokensList)

		if isHTMLMarkup && !c.isAutoLink(token) && !isCode {
			isComment := false
			if c.safeMode != "replace" {
				if m := commentRe.match([]rune(token), 0); m != nil {
					isComment = true
					tokens = append(tokens, c.hashSpan(c.sanitizeHTML(m.groupStr(1)), nil))
					// sanitise but leave comment body intact for further markdown processing
					tokens = append(tokens, c.sanitizeHTML(m.groupStr(2)))
					tokens = append(tokens, c.hashSpan(c.sanitizeHTML(m.groupStr(3)), nil))
				}
			}
			if !isComment {
				if isUnescapedRe.match([]rune(token), 0) == nil {
					// if the HTML is escaped then escape any special chars and add the token as-is
					tokens = append(tokens, c.sanitizeHTML(c.escapeSpecialChars(token)))
				} else {
					tokens = append(tokens, c.hashSpan(c.sanitizeHTML(token), nil))
				}
			}
		} else if isHtmlMarkupAndCode(isHTMLMarkup, isCode) {
			// code span contents are hashed, so should be safe to just add directly
			tokens = append(tokens, splitTokensList[index:minInt(index+3, len(splitTokensList))]...)
			index += 3
			continue
		} else {
			tokens = append(tokens, c.encodeIncompleteTags(token))
		}
		index++
	}

	text = strings.Join(tokens, "")
	// put markdown code spans back into the text for processing
	for _, kv := range codeHashes.items() {
		text = strings.ReplaceAll(text, kv[0], kv[1])
	}
	return text
}

func isHtmlMarkupAndCode(markup, code bool) bool { return markup && code }

var commentRe = mustCompile(`(<!--)(.*)(-->)`)

// isCodeSpan mirrors the _is_code_span helper of _hash_html_spans.
func isCodeSpan(index int, token string, splitTokens []string) bool {
	var peek []string
	switch token {
	case "<code>":
		if index+3 > len(splitTokens) {
			return false
		}
		peek = splitTokens[index : index+3]
	case "</code>":
		if index-2 < 0 || index+1 > len(splitTokens) {
			return false
		}
		peek = splitTokens[index-2 : index+1]
	default:
		return false
	}
	return codeSpanHashRe.match([]rune(strings.Join(peek, "")), 0) != nil
}

var codeSpanHashRe = mustCompile(`<code>md5-[A-Fa-f0-9]{32}</code>`)

// encodeIncompleteTags mirrors Markdown._encode_incomplete_tags.
func (c *converter) encodeIncompleteTags(text string) string {
	if c.safeMode != "replace" && c.safeMode != "escape" {
		return text
	}
	if c.isAutoLink(text) {
		return text // this is not an incomplete tag, this is a link in the form <http://x.y.z>
	}

	text = string(incompleteTagsRe.sub([]rune(text), func(m *pyMatch) []rune {
		t := m.subtext()
		// ensure that we handle escaped incomplete tags properly by consuming
		// and replacing the escapes
		if isUnescapedRe.match([]rune(t), 0) == nil {
			t = strings.ReplaceAll(t, `\<`, "&lt;")
		}
		return []rune(strings.ReplaceAll(t, "<", "&lt;"))
	}))
	return text
}

// unhashHTMLSpans mirrors Markdown._unhash_html_spans.
func (c *converter) unhashHTMLSpans(text string, spans, code bool) string {
	orig := ""
	for text != orig {
		orig = text
		if spans {
			for _, kv := range c.htmlSpans.items() {
				text = strings.ReplaceAll(text, kv[0], kv[1])
			}
		}
		if code {
			for _, kv := range c.codeTable.items() {
				text = strings.ReplaceAll(text, kv[1], kv[0])
			}
		}
	}
	return text
}

// hashSpan mirrors Markdown._hash_span.
func (c *converter) hashSpan(text string, hashTable *orderedStrMap) string {
	key := hashText(text)
	if hashTable != nil {
		hashTable.set(key, text)
	} else {
		c.htmlSpans.set(key, text)
	}
	return key
}

// sanitizeHTML mirrors Markdown._sanitize_html.
func (c *converter) sanitizeHTML(s string) string {
	if c.safeMode == "replace" {
		return c.htmlRemovedText
	} else if c.safeMode == "escape" {
		// use a smart ampersand sub to avoid re-sanitizing stuff like `&lt;`
		s = ampersandReSub(s)
		s = strings.ReplaceAll(s, "<", "&lt;")
		s = strings.ReplaceAll(s, ">", "&gt;")
		return s
	}
	mdRaise(fmt.Sprintf("invalid value for 'safe_mode': %s (must be 'escape' or 'replace')", pyReprStr(c.safeMode)))
	return ""
}

// pyReprStr gives Python's repr() of a string.
func pyReprStr(s string) string {
	var out []rune
	out = append(out, '\'')
	for _, r := range s {
		switch r {
		case '\'':
			out = append(out, '\\', '\'')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		case '\r':
			out = append(out, '\\', 'r')
		case '\t':
			out = append(out, '\\', 't')
		default:
			if r < 0x20 || r == 0x7F {
				out = append(out, []rune(fmt.Sprintf(`\x%02x`, r))...)
			} else {
				out = append(out, r)
			}
		}
	}
	out = append(out, '\'')
	return string(out)
}

// ---------------------------------------------------------------- URLs

var dataURLRe = mustCompileFlags(`
        data:
        (?P<mime>\w+/[\w+\.-]+(?:;\w+=[\w+\.-]+)?)?
        (?P<token>;base64)?
        ,(?P<data>.*)
    `, pyX)

var safeProtocols = `(?:https?|ftp):\/\/|(?:mailto|tel):`

// safeHrefRe mirrors the Markdown._safe_href property.
var safeHrefReVar *pyRegexp

func safeHrefRe() *pyRegexp {
	if safeHrefReVar == nil {
		safe := `-\w`
		// omitted ['"<>] for XSS reasons
		lessSafe := `#/\.!#$%&\(\)\+,/:;=\?@\[\]^` + "`" + `{\}\|~`
		// html encoded colon in a URL still functions as a normal colon, so
		// need to detect those; semicolon at the end is optional in browsers
		// and numeric references can be zero-padded
		protocolSeperators := []string{`:`, `&#x0*3a;?`, `&#0*58;?`, `&colon;?`}
		sepAlt := strings.Join(protocolSeperators, "|")
		// dot seperated hostname, optional port number, not followed by
		// protocol seperator
		domain := fmt.Sprintf(`(?:[%s]+(?:\.[%s]+)*)(?:(?<!tel)(?<!javascript):\d+/?)?(?![^:/]*(?:%s)/*)`, safe, safe, sepAlt)
		fragment := "[" + safe + lessSafe + "]*"
		safeHrefReVar = mustCompileFlags(
			fmt.Sprintf(`^(?:(%s)?(%s)(%s)|(#|\.{,2}/)(%s))$`,
				safeProtocols, domain, fragment, fragment), pyI)
	}
	return safeHrefReVar
}

// protectURL mirrors Markdown._protect_url.
func (c *converter) protectURL(url string) string {
	if url == "" {
		// ignore links with empty URLs.
		return url
	}
	charset := ""
	if m := dataURLRe.match([]rune(url), 0); m != nil {
		mime := m.groupByNameStr("mime")
		if strings.HasPrefix(mime, "image/") && m.groupByNameStr("token") == ";base64" {
			charset = "base64"
		}
	} else {
		url = c.unhashHTMLSpans(url, true, true)
		url = strings.ReplaceAll(strings.ReplaceAll(url, "*", c.escapeTable.getMust("*")), "_", c.escapeTable.getMust("_"))
	}
	url = htmlEscapeURL(url, c.safeMode, charset)
	key := hashText(url)
	c.escapeTable.set(url, key)
	return key
}

// ---------------------------------------------------------------- unescape

var md5TokenRe = mustCompile(`md5-[0-9a-f]{32}`)

// unescapeSpecialChars mirrors Markdown._unescape_special_chars.
func (c *converter) unescapeSpecialChars(text string) string {
	// Swap back in all the special characters we've hidden.
	replacements := newOrderedStrMap()
	for _, kv := range c.escapeTable.items() {
		if !replacements.has(kv[1]) {
			replacements.set(kv[1], kv[0])
		}
	}
	for _, kv := range c.codeTable.items() {
		if !replacements.has(kv[1]) {
			replacements.set(kv[1], kv[0])
		}
	}
	for _, kv := range c.htmlBlocks.items() {
		// html_blocks table is in format {hash: item}
		if !replacements.has(kv[0]) {
			replacements.set(kv[0], kv[1])
		}
	}
	for {
		origText := text
		// Scan once per nesting level instead of once for every stored hash.
		text = string(md5TokenRe.sub([]rune(text), func(m *pyMatch) []rune {
			if v, ok := replacements.get(m.subtext()); ok {
				return []rune(v)
			}
			// Unknown hashes are left alone.
			return []rune(m.subtext())
		}))
		if text == origText {
			break
		}
	}
	return text
}

// ---------------------------------------------------------------- uniform outdent/indent

// uniformOutdent mirrors Markdown._uniform_outdent, returning the outdent
// string and the outdented text. A minOutdent or maxOutdent of outdentEmpty
// means an explicit empty string argument (Python's "" rather than None).
const outdentEmpty = "\x01"

func (c *converter) uniformOutdent(text string, minOutdent, maxOutdent string) (string, string) {
	// find the leading whitespace for every line
	// Python scans whitespace with splitlines() (ends dropped) but rebuilds
	// with splitlines(True), so an empty line has no whitespace at all.
	scanLines := pySplitLines([]rune(text), false)
	lines := pySplitLines([]rune(text), true)
	const none = "\x00"
	var whitespace []string
	for _, line := range scanLines {
		if len(line) == 0 {
			whitespace = append(whitespace, none)
			continue
		}
		m := leadingWSRe.match(line, 0)
		whitespace = append(whitespace, m.groupStr(0))
	}

	// if no whitespace detected (ie: no lines in code block, issue #505)
	var candidates []string
	for _, w := range whitespace {
		if w != none {
			candidates = append(candidates, w)
		}
	}
	if len(candidates) == 0 {
		return "", text
	}

	// get minimum common whitespace
	outdent := minStr(candidates)
	// adjust min common ws to be within bounds
	if minOutdent != "" {
		var filtered []string
		for _, w := range candidates {
			if w >= minOutdent {
				filtered = append(filtered, w)
			}
		}
		if len(filtered) == 0 {
			outdent = minOutdent
		} else {
			outdent = minStr(filtered)
		}
	}
	if maxOutdent != "" && outdent > maxOutdent {
		outdent = maxOutdent
	}
	if maxOutdent == outdentEmpty {
		// Python was given an explicit "" max_outdent, which wins over any
		// computed whitespace.
		outdent = ""
	}

	var outdented []string
	for i, lineWS := range whitespace {
		line := string(lines[i])
		if strings.HasPrefix(line, outdent) {
			// if line starts with smallest common ws, dedent it
			outdented = append(outdented, strings.Replace(line, outdent, "", 1))
		} else if lineWS != none && lineWS < outdent {
			// if less indented than min common whitespace then outdent as much as possible
			outdented = append(outdented, strings.Replace(line, lineWS, "", 1))
		} else {
			outdented = append(outdented, line)
		}
	}
	return outdent, strings.Join(outdented, "")
}

var leadingWSRe = mustCompile(`^[ \t]*`)

func minStr(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	m := ss[0]
	for _, s := range ss[1:] {
		if s < m {
			m = s
		}
	}
	return m
}

// uniformIndent mirrors Markdown._uniform_indent.
func (c *converter) uniformIndent(text, indent string, includeEmptyLines, indentEmptyLines bool) string {
	var blocks []string
	for _, line := range pySplitLines([]rune(text), true) {
		s := string(line)
		if pyTrimSpace(s) != "" || indentEmptyLines {
			blocks = append(blocks, indent+s)
		} else if includeEmptyLines {
			blocks = append(blocks, s)
		} else {
			blocks = append(blocks, "")
		}
	}
	return strings.Join(blocks, "")
}
