package sanitizer

import (
	"errors"
	"io"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// htmlWriter is a byte sink that reports write errors to a handler, the way
// the original's output appendable reports IOExceptions.
type htmlWriter struct {
	out     io.Writer
	onError func(error)
}

func (w *htmlWriter) writeString(s string) {
	if _, err := io.WriteString(w.out, s); err != nil && w.onError != nil {
		w.onError(err)
	}
}

// decodeHTML decodes HTML entities to produce a string containing only valid
// Unicode scalar values.
//
// inAttribute says whether s is the content of an attribute value, which
// changes when a named reference without a semicolon may complete.
func decodeHTML(s string, inAttribute bool) string {
	if strings.IndexByte(s, '&') < 0 && longestPrefixOfGoodCodePoints(s) < 0 {
		return s
	}
	// The decoded text is assembled as UTF-16 code units, because a numeric
	// reference can decode to a lone surrogate that a later reference pairs
	// with, and only the pair survives the strip below.
	units := utf16.Encode([]rune(s))
	n := len(units)
	decoded := make([]uint16, 0, n)
	pos := 0
	for amp := indexUnit(units, 0, '&'); amp >= 0; amp = indexUnit(units, pos, '&') {
		decoded = append(decoded, units[pos:amp]...)
		pos = appendDecodedEntity(units, amp, n, inAttribute, &decoded)
	}
	decoded = append(decoded, units[pos:]...)

	start := longestPrefixOfGoodUnits(units)
	if amp := indexUnit(units, 0, '&'); amp >= 0 && (start < 0 || amp < start) {
		start = amp
	}
	decoded = stripBannedUnits(decoded, start)

	return string(utf16.Decode(decoded))
}

// indexUnit returns the index of the first occurrence of u in s at or after
// from, or -1 if there is none.
func indexUnit(s []uint16, from int, u uint16) int {
	for i := from; i < len(s); i++ {
		if s[i] == u {
			return i
		}
	}
	return -1
}

// stripBannedCodeUnits returns the portion of s that consists of characters
// that are safe in both XML and HTML: the XML Character production without
// the noncharacters, DEL and the C1 controls that HTML treats as parse
// errors.
//
// See http://www.w3.org/TR/2008/REC-xml-20081126/#charsets and
// https://html.spec.whatwg.org/multipage/parsing.html#preprocessing-the-input-stream
func stripBannedCodeUnits(s string) string {
	start := longestPrefixOfGoodCodePoints(s)
	if start < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	b.WriteString(s[:start])
	stripBannedFrom(&b, s, start)
	return b.String()
}

// stripBannedFrom appends to b the characters of s from byte offset start on,
// leaving out the ones stripBannedCodeUnits removes.  Its caller has checked
// that s starts no banned character before start.
func stripBannedFrom(b *strings.Builder, s string, start int) {
	for _, ch := range s[start:] {
		if !isBannedCodePoint(ch) {
			b.WriteRune(ch)
		}
	}
}

// isBannedCodePoint reports whether stripBannedCodeUnits removes ch.  Every
// character this library handles is a Unicode scalar value, so what is left
// of the original's surrogate handling is the noncharacter test.
func isBannedCodePoint(ch rune) bool {
	return (ch < 0x20 && ch != '\t' && ch != '\n' && ch != '\r') ||
		(0x7f <= ch && ch <= 0x9f) ||
		isNoncharacter(ch)
}

// longestPrefixOfGoodCodePoints returns the number of bytes at the front of s
// that form characters that stripBannedCodeUnits keeps, or -1 if it keeps all
// of s.
func longestPrefixOfGoodCodePoints(s string) int {
	for i, ch := range s {
		if isBannedCodePoint(ch) {
			return i
		}
	}
	return -1
}

// longestPrefixOfGoodUnits is longestPrefixOfGoodCodePoints over UTF-16 code
// units, for text that decoding an entity reference may have left surrogates
// in.
func longestPrefixOfGoodUnits(units []uint16) int {
	for i, n := 0, len(units); i < n; i++ {
		ch := units[i]
		if ch < 0x20 {
			if ch != '\t' && ch != '\n' && ch != '\r' {
				return i
			}
		} else if 0x7f <= ch && ch <= 0x9f {
			return i
		} else if 0xd800 <= ch && ch <= 0xdfff {
			if i+1 >= n || !isSurrogatePair(ch, units[i+1]) ||
				isNoncharacter(utf16.DecodeRune(rune(ch), rune(units[i+1]))) {
				return i
			}
			i++ // Skip over the low surrogate, which is known to be fine.
		} else if isNoncharacter(rune(ch)) {
			return i
		}
	}
	return -1
}

// stripBannedUnits returns units with every code unit from start on that does
// not form a character safe in both XML and HTML removed.
func stripBannedUnits(units []uint16, start int) []uint16 {
	k := start
	for i, n := start, len(units); i < n; i++ {
		ch := units[i]
		switch {
		case ch < 0x20:
			if ch == '\t' || ch == '\n' || ch == '\r' {
				units[k] = ch
				k++
			}
		case 0x7f <= ch && ch <= 0x9f:
			// DEL and the C1 controls.  encodeHTMLOnto elides them, so they
			// are stripped here too: policies must judge the text that will
			// be emitted, not text that a later elision would join up
			// differently.
		case 0xd800 <= ch && ch <= 0xdfff:
			if i+1 < n && isSurrogatePair(ch, units[i+1]) {
				// The last two code points of each plane are noncharacters.
				if !isNoncharacter(utf16.DecodeRune(rune(ch), rune(units[i+1]))) {
					units[k] = ch
					units[k+1] = units[i+1]
					k += 2
				}
				i++
			}
		case isNoncharacter(rune(ch)):
		default:
			units[k] = ch
			k++
		}
	}
	return units[:k]
}

// isSurrogatePair reports whether hi is a high surrogate that lo completes.
func isSurrogatePair(hi, lo uint16) bool {
	return 0xd800 <= hi && hi <= 0xdbff && 0xdc00 <= lo && lo <= 0xdfff
}

// isNoncharacter reports whether codepoint is one of the 66 Unicode
// noncharacters: U+FDD0..U+FDEF and the last two code points of every plane.
// HTML treats them as parse errors and forbids numeric character references
// to them.
//
// See https://infra.spec.whatwg.org/#noncharacter
func isNoncharacter(codepoint rune) bool {
	return (codepoint&0xfffe) == 0xfffe || (0xfdd0 <= codepoint && codepoint <= 0xfdef)
}

// encodeHTMLAttribOnto appends an encoded form of plainText to output where
// the encoding is sufficient to prevent an HTML parser from interpreting any
// characters in the appended chunk as part of an attribute or tag boundary.
func encodeHTMLAttribOnto(plainText string, output *htmlWriter) {
	encodeHTMLOnto(plainText, output, "{​")
}

// encodePCDATAOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from transitioning out of
// the data state.
//
// See https://html.spec.whatwg.org/multipage/parsing.html#data-state
func encodePCDATAOnto(plainText string, output *htmlWriter) {
	// Avoid problems with client-side template languages like Angular and
	// Polymer which attach special significance to text like {{...}}.  We
	// split brackets so that these template languages don't end up executing
	// expressions in sanitized text.
	encodeHTMLOnto(plainText, output, "{<!-- -->")
}

// encodeRCDATAOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from transitioning out of
// the RCDATA state, as in a textarea or title element.
//
// See https://html.spec.whatwg.org/multipage/parsing.html#rcdata-state
func encodeRCDATAOnto(plainText string, output *htmlWriter) {
	// Avoid problems with client-side template languages like Angular and
	// Polymer which attach special significance to text like {{...}}.  We
	// split brackets so that these template languages don't end up executing
	// expressions in sanitized text.
	encodeHTMLOnto(plainText, output, "{​")
}

// encodeHTMLOnto writes the HTML equivalent of the given plain text to
// output.
//
// For example, encodeHTMLOnto("1 < 2", w, "{") is equivalent to appending
// "1 &lt; 2" to w, but possibly with fewer, smaller writes.
//
// It elides characters that are not valid XML Characters, and the
// noncharacters, DEL and C1 controls that HTML forbids in character
// references and treats as parse errors in the input stream.  It normalizes
// CR and CRLF to LF as the HTML input stream preprocessor does, so the
// output never contains a raw carriage return.
//
// See http://www.w3.org/TR/2008/REC-xml-20081126/#charsets,
// https://html.spec.whatwg.org/multipage/syntax.html#character-references and
// https://infra.spec.whatwg.org/#normalize-newlines
func encodeHTMLOnto(plainText string, output *htmlWriter, braceReplacement string) {
	n := len(plainText)
	pos := 0
	for i := 0; i < n; {
		ch, size := utf8.DecodeRuneInString(plainText[i:])
		if ch < rune(len(replacements)) { // Handles all ASCII.
			repl, present := replacements[ch], hasReplacement[ch]
			if !present {
				switch ch {
				case '{':
					if i+size == n || plainText[i+size] == '{' {
						repl, present = braceReplacement, true
					}
				case '\r':
					// CRLF becomes LF by dropping the CR; a lone CR becomes
					// LF.
					if i+size < n && plainText[i+size] == '\n' {
						repl = ""
					} else {
						repl = "\n"
					}
					present = true
				}
			}
			if present {
				output.writeString(plainText[pos:i])
				output.writeString(repl)
				pos = i + size
			}
		} else if ch <= 0x9f || isNoncharacter(ch) {
			// Elide the C1 controls and the noncharacters.
			output.writeString(plainText[pos:i])
			pos = i + size
		} else if ch >= 0xfe60 || isRiskyNormalization(ch) {
			// Above U+FE60 lie the small form variants, Arabic presentation
			// forms, the halfwidth and fullwidth forms, the byte order mark
			// and the specials block: full-width versions of HTML special
			// characters and code points that an encoding conversion may drop
			// or mangle.  Elsewhere in the BMP, isRiskyNormalization picks
			// out characters whose compatibility decomposition contains
			// ASCII punctuation, such as U+1FEF GREEK VARIA which normalizes
			// to a backtick.  Either way, a numeric reference survives any
			// later normalization of the output unchanged.
			output.writeString(plainText[pos:i])
			pos = i + size
			appendNumericEntity(ch, output)
		}
		i += size
	}
	output.writeString(plainText[pos:])
}

// appendNumericEntity appends a numeric character reference for the code point
// to the output.
//
// It returns an error if HTML forbids a numeric character reference to the
// code point: controls other than TAB and LF, surrogates, noncharacters and
// values above U+10FFFF.
//
// See https://html.spec.whatwg.org/multipage/syntax.html#character-references
func appendNumericEntity(codepoint rune, output *htmlWriter) error {
	if (codepoint < 0x20 && codepoint != '\t' && codepoint != '\n') ||
		(0x7f <= codepoint && codepoint <= 0x9f) ||
		(0xd800 <= codepoint && codepoint <= 0xdfff) ||
		codepoint > utf8.MaxRune ||
		isNoncharacter(codepoint) {
		return errors.New("Cannot write a character reference to U+" + formatHex(uint64(codepoint)))
	}
	output.writeString("&#")
	if codepoint < 100 {
		// Below 100 the decimal form is shortest.
		output.writeString(itoa(int(codepoint)))
	} else {
		output.writeString("x")
		output.writeString(formatHex(uint64(codepoint)))
	}
	output.writeString(";")
	return nil
}

// replacements maps ASCII characters that need to be encoded to an equivalent
// HTML entity; hasReplacement says whether the table holds an entry at all.
// A character with no entry reaches the output as it is, except that '{' and
// carriage return are decided where they are used.
var replacements, hasReplacement = func() (r [0x80]string, present [0x80]bool) {
	// We elide control characters so that we can ensure that our output is
	// in the intersection of valid HTML5 and XML.  According to
	// http://www.w3.org/TR/2008/REC-xml-20081126/#charsets
	// Char      ::=          #x9 | #xA | #xD | [#x20-#xD7FF]
	//             |          [#xE000-#xFFFD] | [#x10000-#x10FFFF]
	for i := 0; i < ' '; i++ {
		if i != '\t' && i != '\n' && i != '\r' {
			r[i], present[i] = "", true // Elide.
		}
	}
	// "&#34;" is shorter than "&quot;"
	r['"'], present['"'] = "&#34;", true // Attribute delimiter.
	r['&'], present['&'] = "&amp;", true // HTML special.
	// We don't use &apos; since that is not in the intersection of HTML&XML.
	r['\''], present['\''] = "&#39;", true // Attribute delimiter.
	r['+'], present['+'] = "&#43;", true   // UTF-7 special.
	r['<'], present['<'] = "&lt;", true    // HTML special.
	r['='], present['='] = "&#61;", true   // Special in attributes.
	r['>'], present['>'] = "&gt;", true    // HTML special.
	r['@'], present['@'] = "&#64;", true   // Conditional compilation.
	r['`'], present['`'] = "&#96;", true   // Attribute delimiter.
	// DEL is a control, so elide it.
	r[0x7f], present[0x7f] = "", true
	return r, present
}()

// isPossiblyElidedCodeUnit reports whether encodeHTMLOnto may elide ch, so
// that the text on either side of it is joined up in the output.  A policy
// that reads text has to judge the text that will be emitted, not text that
// a later elision would join differently, so this answers true for a
// character outside the BMP, which the original sees as two surrogate code
// units and elides when it is alone and may be when it is paired.
func isPossiblyElidedCodeUnit(ch rune) bool {
	if ch < 0x20 {
		return ch != '\t' && ch != '\n' && ch != '\r'
	}
	if ch >= 0x10000 {
		return true
	}
	return (0x7f <= ch && ch <= 0x9f) || isNoncharacter(ch)
}

// riskySingles is each BMP character whose compatibility decomposition
// contains a printable, non-alphanumeric ASCII character.
const riskySingles = "\u037e\u1fef\u203c\u207a\u208a\u2100\u2101\u2105\u2106\u2260\u226e\u226f\u33c2\u33c7\u33d8\ufb29\ufe10\ufe19\ufe30\ufe47\ufe48\ufe52"

// riskyRanges is pairs of BMP characters bounding inclusive ranges of the
// same characters.
const riskyRanges = "\u2024\u2026\u2047\u2049\u207c\u207e\u208c\u208e\u2474\u24b5\u2a74\u2a76\u3200\u321e\u3220\u3243\ufe13\ufe16\ufe33\ufe38\ufe4d\ufe50\ufe54\ufe57\ufe59\ufe5c\ufe5f\ufe66\ufe68\ufe6b\uff01\uff0f\uff1a\uff20\uff3b\uff40\uff5b\uff5e"

// riskyNormalization has a bit for each BMP character U+c that has a
// compatibility decomposition (NFKD) containing a printable, non-alphanumeric
// ASCII character, so that a downstream normalization could turn it into an
// HTML special character: U+FE64 SMALL LESS-THAN SIGN normalizes to '<'.
//
// The table is spelled out rather than derived from a normalizer at package
// load so that output does not vary with the Unicode tables the build links
// in.
var riskyNormalization = func() (bits [0x10000]bool) {
	for _, ch := range riskySingles {
		bits[ch] = true
	}
	for i := 0; i+1 < len(riskyRanges); {
		lo, first := utf8.DecodeRuneInString(riskyRanges[i:])
		hi, second := utf8.DecodeRuneInString(riskyRanges[i+first:])
		for c := lo; c <= hi; c++ {
			bits[c] = true
		}
		i += first + second
	}
	return bits
}()

// isRiskyNormalization reports whether a compatibility normalization of ch
// could produce an ASCII punctuation character.
func isRiskyNormalization(ch rune) bool {
	return 0 <= ch && int(ch) < len(riskyNormalization) && riskyNormalization[ch]
}

// itoa formats a non-negative decimal integer.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	p := len(buf)
	for i > 0 {
		p--
		buf[p] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[p:])
}

// formatHex formats a non-negative integer in lower-case hexadecimal without
// a prefix.
func formatHex(v uint64) string {
	const digits = "0123456789abcdef"
	if v == 0 {
		return "0"
	}
	var buf [16]byte
	p := len(buf)
	for v > 0 {
		p--
		buf[p] = digits[v&0xf]
		v >>= 4
	}
	return string(buf[p:])
}
