package markdown2

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/trentm/python-markdown2/pyre"
)

// htmlEscapeURL mirrors _html_escape_url.
func htmlEscapeURL(attr, safeMode, charset string) string {
	escaped := strings.ReplaceAll(attr, `"`, "&quot;")
	escaped = strings.ReplaceAll(escaped, "<", "&lt;")
	escaped = strings.ReplaceAll(escaped, ">", "&gt;")
	if safeMode != "" {
		escaped = strings.ReplaceAll(escaped, "'", "&#39;")
	}
	return escaped
}

// xmlEscapeAttr mirrors _xml_escape_attr. The original computes an ampersand
// substitution first and then discards it, so only the following three are
// escaped.
func xmlEscapeAttr(s string) string {
	s = strings.ReplaceAll(s, `"`, "&quot;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

// safeProtocols mirrors _safe_protocols.
const safeProtocols = `(?:https?|ftp):\/\/|(?:mailto|tel):`

// safeHrefRe mirrors the _safe_href property of the original.
func (c *Converter) safeHrefRe() *pyre.Regexp {
	if c.safeHrefCached != nil {
		return c.safeHrefCached
	}
	safe := `-\w`
	// omitted ['"<>] for XSS reasons
	lessSafe := "#/\\.!#$%&\\(\\)\\+,/:;=\\?@\\[\\]^`\\{\\}\\|~"
	// html encoded colon in a URL still functions as a normal colon, so need
	// to detect those. semicolon at the end is optional in browsers - see #721.
	// numeric references can be zero-padded (&#058, &#x003a) - see #726.
	protocolSeparators := []string{`:`, `&#x0*3a;?`, `&#0*58;?`, `&colon;?`}
	// dot separated hostname, optional port number, not followed by protocol separator
	domain := fmt.Sprintf(`(?:[%s]+(?:\.[%s]+)*)(?:(?<!tel)(?<!javascript):\d+/?)?(?![^:/]*(?:%s)/*)`,
		safe, safe, strings.Join(protocolSeparators, "|"))
	fragment := `[` + safe + lessSafe + `]*`
	// The fragment and dot alternatives are kept verbatim from the
	// original: "{,2}" is zero to two, and the groups match it one for one.
	pat := `^(?:(` + safeProtocols + `)?(` + domain + `)(` + fragment + `)|(#|\.{,2}/)(` + fragment + `))$`
	c.safeHrefCached = pyre.MustCompile(pat, pyre.IgnoreCase)
	return c.safeHrefCached
}

// randFloat and the e-mail address encoding live in random.go and span.go.

var (
	slugifyStripRe     = pyre.MustCompile(`[^\w\s-]`, 0)
	slugifyHyphenateRe = pyre.MustCompile(`[-\s]+`, 0)
)

// nfkdNormalize applies Unicode NFKD normalization: compatibility
// decomposition followed by canonical ordering of combining marks.
func nfkdNormalize(s string) string {
	// Fast path: nothing in the string decomposes.
	decomp := false
	for _, r := range s {
		if _, ok := nfkdTable[r]; ok {
			decomp = true
			break
		}
		if r >= 0xAC00 && r <= 0xD7A3 {
			decomp = true
			break
		}
	}
	if !decomp {
		return s
	}
	var out []rune
	for _, r := range s {
		if h, ok := hangulNFKD(r); ok {
			out = append(out, []rune(h)...)
			continue
		}
		if d, ok := nfkdTable[r]; ok {
			out = append(out, []rune(d)...)
			continue
		}
		out = append(out, r)
	}
	// canonical ordering: insertion sort by combining class of the trailing
	// marks, mirroring the algorithm in Python's unicodedata
	for i := 1; i < len(out); i++ {
		b := out[i]
		if combiningClass[b] == 0 {
			continue
		}
		j := i - 1
		for j >= 0 && combiningClass[out[j]] > combiningClass[b] {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = b
	}
	return string(out)
}

// slugify mirrors markdown2._slugify.
func slugify(value string) string {
	value = nfkdNormalize(value)
	value = pyStrip(slugifyStripRe.SubFunc(value, func(*pyre.Match) string { return "" }))
	value = pyLower(value)
	return slugifyHyphenateRe.SubFunc(value, func(*pyre.Match) string { return "-" })
}

// headerIDFromText lives in block2.go.

// htmlUnescape mirrors html.unescape for the entity forms the library can
// produce: named entities, decimal and hex references.
func htmlUnescape(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	i := 0
	for i < len(s) {
		if s[i] != '&' {
			b.WriteByte(s[i])
			i++
			continue
		}
		end := -1
		max := i + 33
		if max > len(s) {
			max = len(s)
		}
		for j := i + 1; j < max; j++ {
			if s[j] == ';' {
				end = j
				break
			}
			if s[j] == '&' || s[j] == ' ' || s[j] == '\n' || s[j] == '\t' || s[j] == '<' {
				break
			}
		}
		if end < 0 {
			b.WriteByte(s[i])
			i++
			continue
		}
		if r, ok := unescapeEntity(s[i+1 : end]); ok {
			b.WriteString(r)
			i = end + 1
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func unescapeEntity(ent string) (string, bool) {
	if ent == "" {
		return "", false
	}
	if ent[0] == '#' {
		if len(ent) > 1 && (ent[1] == 'x' || ent[1] == 'X') {
			if v, err := strconv.ParseInt(ent[2:], 16, 32); err == nil && len(ent) > 2 {
				return string(rune(v)), true
			}
			return "", false
		}
		if v, err := strconv.ParseInt(ent[1:], 10, 32); err == nil && len(ent) > 1 {
			return string(rune(v)), true
		}
		return "", false
	}
	if v, ok := namedEntities[ent]; ok {
		return v, true
	}
	return "", false
}

// namedEntities holds the named HTML entities html.unescape expands.
var namedEntities = map[string]string{
	"amp": "&", "lt": "<", "gt": ">", "quot": "\"", "apos": "'",
	"nbsp": " ", "iexcl": "¡", "cent": "¢", "pound": "£", "curren": "¤",
	"yen": "¥", "brvbar": "¦", "sect": "§", "uml": "¨", "copy": "©",
	"ordf": "ª", "laquo": "«", "not": "¬", "shy": "­", "reg": "®",
	"macr": "¯", "deg": "°", "plusmn": "±", "sup2": "²", "sup3": "³",
	"acute": "´", "micro": "µ", "para": "¶", "middot": "·", "cedil": "¸",
	"sup1": "¹", "ordm": "º", "raquo": "»", "frac14": "¼", "frac12": "½",
	"frac34": "¾", "iquest": "¿", "Agrave": "À", "Aacute": "Á",
	"Acirc": "Â", "Atilde": "Ã", "Auml": "Ä", "Aring": "Å", "AElig": "Æ",
	"Ccedil": "Ç", "Egrave": "È", "Eacute": "É", "Ecirc": "Ê", "Euml": "Ë",
	"Igrave": "Ì", "Iacute": "Í", "Icirc": "Î", "Iuml": "Ï", "ETH": "Ð",
	"Ntilde": "Ñ", "Ograve": "Ò", "Oacute": "Ó", "Ocirc": "Ô",
	"Otilde": "Õ", "Ouml": "Ö", "times": "×", "Oslash": "Ø", "Ugrave": "Ù",
	"Uacute": "Ú", "Ucirc": "Û", "Uuml": "Ü", "Yacute": "Ý", "THORN": "Þ",
	"szlig": "ß", "agrave": "à", "aacute": "á", "acirc": "â",
	"atilde": "ã", "auml": "ä", "aring": "å", "aelig": "æ", "ccedil": "ç",
	"egrave": "è", "eacute": "é", "ecirc": "ê", "euml": "ë", "igrave": "ì",
	"iacute": "í", "icirc": "î", "iuml": "ï", "eth": "ð", "ntilde": "ñ",
	"ograve": "ò", "oacute": "ó", "ocirc": "ô", "otilde": "õ", "ouml": "ö",
	"divide": "÷", "oslash": "ø", "ugrave": "ù", "uacute": "ú",
	"ucirc": "û", "uuml": "ü", "yacute": "ý", "thorn": "þ", "yuml": "ÿ",
}
