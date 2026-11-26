package markdown2

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/trentm/python-markdown2/internal/pyre"
)

var (
	autoLinkRe = pyre.MustCompile(`<((https?|ftp):[^'">\s]+)>`, pyre.IgnoreCase)

	autoEmailLinkRe = pyre.MustCompile(`
          <
           (?:mailto:)?
          (
              [-.\w]+
              \@
              [-\w]+(\.[-\w]+)*\.[a-z]+
          )
          >
        `, pyre.IgnoreCase|pyre.Verbose|pyre.Unicode)

	hashTokenRe = pyre.MustCompile(`md5-[0-9a-f]{32}`, 0)
)

func (c *Converter) autoLinkSub(m *pyre.Match) string {
	g1 := m.Group(1)
	return fmt.Sprintf(`<a href="%s">%s</a>`, c.protectURL(g1), htmlEscapeURL(g1, false))
}

func (c *Converter) doAutoLinks(text string) string {
	text = autoLinkRe.ReplaceFunc(text, -1, c.autoLinkSub)
	text = autoEmailLinkRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
		return c.encodeEmailAddress(c.unescapeSpecialChars(m.Group(1)))
	})
	return text
}

// encodeEmailAddress obfuscates an email address as a mailto link with its
// characters encoded as decimal or hex entities.
func (c *Converter) encodeEmailAddress(addr string) string {
	var chars []string
	for _, ch := range "mailto:" + addr {
		chars = append(chars, xmlEncodeEmailCharAtRandom(ch))
	}
	return fmt.Sprintf(`<a href="%s">%s</a>`, strings.Join(chars, ""), strings.Join(chars[7:], ""))
}

func xmlEncodeEmailCharAtRandom(ch rune) string {
	r := rand.Float64() //nolint:gosec // obfuscation only, not security
	switch {
	case r > 0.9 && ch != '@' && ch != '_':
		return string(ch)
	case r < 0.45:
		return fmt.Sprintf("&#x%x;", ch)
	default:
		return fmt.Sprintf("&#%d;", ch)
	}
}

// unescapeSpecialChars swaps back in all the special characters that have
// been hidden behind hashes.
func (c *Converter) unescapeSpecialChars(text string) string {
	replacements := map[string]string{}
	add := func(ch, hash string) {
		if _, ok := replacements[hash]; !ok {
			replacements[hash] = ch
		}
	}
	for _, item := range c.escapeTable.Items() {
		add(item.Key, item.Value)
	}
	for _, item := range c.codeTable.Items() {
		add(item.Key, item.Value)
	}
	// The html_blocks table is in {hash: item} format, the reverse of usual.
	for _, item := range c.htmlBlocks.Items() {
		add(item.Value, item.Key)
	}
	for {
		orig := text
		// Scan once per nesting level instead of once for every stored hash.
		text = hashTokenRe.ReplaceFunc(text, -1, func(m *pyre.Match) string {
			if v, ok := replacements[m.Group(0)]; ok {
				return v
			}
			return m.Group(0)
		})
		if text == orig {
			return text
		}
	}
}

// dataURLRe matches "data:" URLs so they can be left alone.
var dataURLRe = pyre.MustCompile(`
        data:
        # in format type/subtype;parameter=optional
        (?P<mime>\w+/[\w+\.-]+(?:;\w+=[\w+\.-]+)?)?
        # optional base64 token
        (?P<token>;base64)?
        ,(?P<data>.*)
    `, pyre.Verbose)

// protectURL escapes nasty characters in a URL and hashes the result so that
// other safety mechanisms don't tamper with it.
func (c *Converter) protectURL(url string) string {
	if url == "" {
		// Ignore links with empty URLs.
		return url
	}
	if dataURLRe.MatchAt(url, 0) == nil {
		// Data URLs are left alone; anything else is unhashed so that the
		// escaping below sees the real characters.
		url = c.unhashHTMLSpans(url, true, true)
		url = strings.ReplaceAll(url, "*", c.escapeTable.GetOr("*", ""))
		url = strings.ReplaceAll(url, "_", c.escapeTable.GetOr("_", ""))
	}
	url = htmlEscapeURL(url, c.safeMode != "")
	key := hashText(url)
	c.escapeTable.Set(url, key)
	return key
}

const safeProtocols = `(?:https?|ftp):\/\/|(?:mailto|tel):`

// safeHref is adapted from pagedown's Markdown.Sanitizer.js.
func (c *Converter) safeHref() *pyre.Regexp {
	if cachedSafeHref != nil {
		return cachedSafeHref
	}
	const safe = `-\w`
	// Omitted ['"<>] for XSS reasons.
	const lessSafe = `#/\.!#$%&\(\)\+,/:;=\?@\[\]^` + "`" + `\{\}\|~`
	// An HTML encoded colon in a URL still functions as a normal colon, and
	// numeric references can be zero-padded.
	protocolSeparators := strings.Join([]string{`:`, `&#x0*3a;?`, `&#0*58;?`, `&colon;?`}, "|")
	domain := fmt.Sprintf(`(?:[%s]+(?:\.[%s]+)*)(?:(?<!tel)(?<!javascript):\d+/?)?(?![^:/]*(?:%s)/*)`,
		safe, safe, protocolSeparators)
	fragment := fmt.Sprintf(`[%s]*`, safe+lessSafe)
	cachedSafeHref = pyre.MustCompile(fmt.Sprintf(`^(?:(%s)?(%s)(%s)|(#|\.{,2}/)(%s))$`,
		safeProtocols, domain, fragment, fragment), pyre.IgnoreCase)
	return cachedSafeHref
}

var cachedSafeHref *pyre.Regexp

var (
	strongRe = pyre.MustCompile(`(\*\*|__)(?=\S)(.+?[*_]?)(?<=\S)\1`, pyre.DotAll)
	emRe     = pyre.MustCompile(`(\*|_)(?=\S)(.*?\S)\1`, pyre.DotAll)
)

func (c *Converter) doItalicsAndBold(text string) string {
	return c.markStage(stageItalicAndBold, text, func(text string) string {
		if c.iabProcessor == nil {
			c.iabProcessor = newGFMItalicAndBoldProcessor(c, nil)
		}
		if c.iabProcessor.test(text) {
			text = c.iabProcessor.run(text)
		}
		return text
	})
}

// findNonWhitespace returns the index of the first non-whitespace character
// in text at or after start.
func findNonWhitespace(text string, start int) int {
	if m := whitespaceRe.MatchAt(text, start); m != nil {
		return m.End()
	}
	return len(text)
}

var whitespaceRe = pyre.MustCompile(`\s*`, 0)

// findBalanced returns the index where openC and closeC balance out, or the
// end of the string if the balance point is never reached.
func findBalanced(text string, start int, openC, closeC byte) int {
	i := start
	l := len(text)
	count := 1
	for count > 0 && i < l {
		switch text[i] {
		case openC:
			count++
		case closeC:
			count--
		}
		i++
	}
	return i
}
