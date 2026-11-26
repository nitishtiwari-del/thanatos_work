// Copyright (c) 2012, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// DecodeHTML decodes the HTML character references in s, which produces text
// containing only valid Unicode scalar values.
//
// inAttribute says whether s is an attribute value, where a named reference
// without its semicolon does not end a run of name characters.
func DecodeHTML(s string, inAttribute bool) string {
	firstAmp := strings.IndexByte(s, '&')
	safeLimit := firstBannedCodeunit(s)
	if firstAmp < 0 && safeLimit < 0 {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s))
	n := len(s)
	pos := 0
	for amp := firstAmp; amp >= 0; {
		sb.WriteString(s[pos:amp])
		end := appendDecodedEntity(s, amp, n, inAttribute, &sb)
		pos = end
		next := strings.IndexByte(s[end:], '&')
		if next < 0 {
			break
		}
		amp = end + next
	}
	sb.WriteString(s[pos:n])
	start := safeLimit
	switch {
	case firstAmp < 0:
		start = safeLimit
	case safeLimit < 0:
		start = firstAmp
	case firstAmp < safeLimit:
		start = firstAmp
	}
	return stripBannedCodeunitsFrom(sb.String(), start)
}

// stripBannedCodeunits returns the portion of s that consists of characters
// that are safe in both XML and HTML: the XML Character production without
// the noncharacters, DEL and the C1 controls that HTML treats as parse
// errors.
//
// See https://www.w3.org/TR/2008/REC-xml-20081126/#charsets and
// https://html.spec.whatwg.org/multipage/parsing.html#preprocessing-the-input-stream
func stripBannedCodeunits(s string) string {
	safeLimit := firstBannedCodeunit(s)
	if safeLimit < 0 {
		return s
	}
	return stripBannedCodeunitsFrom(s, safeLimit)
}

// stripBannedCodeunitsFrom strips the banned characters from s at or after
// start, which must be a character boundary at or before the first banned
// character.
func stripBannedCodeunitsFrom(s string, start int) string {
	if start < 0 {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s))
	sb.WriteString(s[:start])
	for i := start; i < len(s); {
		ch, size := decodeRuneAllowSurrogate(s[i:])
		switch {
		case ch < 0x20:
			if isBannedASCII(ch) {
				i += size
				continue
			}
		case 0x7f <= ch && ch <= 0x9f:
			// DEL and the C1 controls.  encodeHTMLOnto elides them, so they
			// are stripped here too: policies must judge the text that will
			// be emitted, not text that a later elision would join up
			// differently.
			i += size
			continue
		case 0xd800 <= ch && ch <= 0xdfff:
			if ch <= 0xdbff && i+size < len(s) {
				next, nextSize := decodeRuneAllowSurrogate(s[i+size:])
				if 0xdc00 <= next && next <= 0xdfff {
					// The last two code points of each plane are noncharacters.
					if cp := toCodePoint(ch, next); !isNoncharacter(cp) {
						sb.WriteRune(cp)
					}
					i += size + nextSize
					continue
				}
			}
			i += size
			continue
		case isNoncharacter(ch):
			i += size
			continue
		}
		sb.WriteString(s[i : i+size])
		i += size
	}
	return sb.String()
}

// firstBannedCodeunit returns the offset of the first character in s that
// stripBannedCodeunits does not keep, or -1 if all of s is kept.
func firstBannedCodeunit(s string) int {
	for i := 0; i < len(s); {
		ch, size := decodeRuneAllowSurrogate(s[i:])
		switch {
		case ch < 0x20:
			if isBannedASCII(ch) {
				return i
			}
		case 0x7f <= ch && ch <= 0x9f:
			return i
		case 0xd800 <= ch && ch <= 0xdfff:
			// A surrogate is elided when it is alone, and a pair of them
			// becomes the one character it encodes, so either way the text
			// from here on has to be rewritten.
			return i
		case isNoncharacter(ch):
			return i
		}
		i += size
	}
	return -1
}

// isNoncharacter reports whether the code point is one of the 66 Unicode
// noncharacters: U+FDD0..U+FDEF and the last two code points of every plane.
// HTML treats them as parse errors and forbids numeric character references
// to them.
//
// See https://infra.spec.whatwg.org/#noncharacter
func isNoncharacter(codepoint rune) bool {
	return codepoint&0xfffe == 0xfffe || (0xfdd0 <= codepoint && codepoint <= 0xfdef)
}

// isBannedASCII reports whether ch is an ASCII control character that is not
// allowed in an XML source text.
func isBannedASCII(ch rune) bool {
	return ch < 0x20 && ch != '\t' && ch != '\n' && ch != '\r'
}

// toCodePoint combines a surrogate pair into the code point it encodes.
func toCodePoint(high, low rune) rune {
	return 0x10000 + ((high - 0xd800) << 10) + (low - 0xdc00)
}

// decodeRuneAllowSurrogate decodes the first character of s, also decoding
// the three-byte form of a surrogate, which appendCodePoint writes for a
// numeric character reference to one and which no well-formed UTF-8 holds.
func decodeRuneAllowSurrogate(s string) (rune, int) {
	if len(s) >= 3 && s[0] == 0xed && 0xa0 <= s[1] && s[1] <= 0xbf && 0x80 <= s[2] && s[2] <= 0xbf {
		return rune(s[0]&0x0f)<<12 | rune(s[1]&0x3f)<<6 | rune(s[2]&0x3f), 3
	}
	return utf8.DecodeRuneInString(s)
}

// encodeHTMLAttribOnto appends an encoded form of plainText to output where
// the encoding is sufficient to prevent an HTML parser from interpreting any
// characters in the appended chunk as part of an attribute or tag boundary.
func encodeHTMLAttribOnto(plainText string, output *strings.Builder) {
	encodeHTMLOnto(plainText, output, "{\u200b")
}

// encodePcdataOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from transitioning out of
// the data state.
//
// See https://html.spec.whatwg.org/multipage/parsing.html#data-state
func encodePcdataOnto(plainText string, output *strings.Builder) {
	// Avoid problems with client-side template languages like
	// Angular & Polymer which attach special significance to text like
	// {{...}}.
	// We split brackets so that these template languages don't end up
	// executing expressions in sanitized text.
	encodeHTMLOnto(plainText, output, "{<!-- -->")
}

// EncodeRcdataOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from transitioning out of
// the RCDATA state, which suits a text node inside a textarea or title
// element outside foreign content.
//
// See https://html.spec.whatwg.org/multipage/parsing.html#rcdata-state
func EncodeRcdataOnto(plainText string, output *strings.Builder) {
	encodeHTMLOnto(plainText, output, "{\u200b")
}

// encodeHTMLOnto writes the HTML equivalent of the given plain text to
// output.  For example, encodeHTMLOnto("1 < 2", sb, "") is equivalent to
// sb.WriteString("1 &lt; 2").
//
// It elides characters that are not valid XML Characters, and the
// noncharacters, DEL and C1 controls that HTML forbids in character
// references and treats as parse errors in the input stream.  It normalizes
// CR and CRLF to LF as the HTML input stream preprocessor does, so the output
// never contains a raw carriage return.
func encodeHTMLOnto(plainText string, output *strings.Builder, braceReplacement string) {
	n := len(plainText)
	pos := 0
	for i := 0; i < n; {
		ch, size := decodeRuneAllowSurrogate(plainText[i:])
		next := i + size
		if ch < 0x80 { // Handles all ASCII.
			repl, hasRepl := replacements[ch]
			if !hasRepl {
				if ch == '{' {
					if next == n || plainText[next] == '{' {
						repl, hasRepl = braceReplacement, true
					}
				} else if ch == '\r' {
					// CRLF becomes LF by dropping the CR; a lone CR becomes LF.
					if next < n && plainText[next] == '\n' {
						repl, hasRepl = "", true
					} else {
						repl, hasRepl = "\n", true
					}
				}
			}
			if hasRepl {
				output.WriteString(plainText[pos:i])
				output.WriteString(repl)
				pos = next
			}
		} else if ch <= 0x9f || isNoncharacter(ch) {
			// Elide the C1 controls and the noncharacters.
			output.WriteString(plainText[pos:i])
			pos = next
		} else if 0xd800 <= ch && ch <= 0xdfff {
			// Elide the orphaned surrogate.
			output.WriteString(plainText[pos:i])
			pos = next
		} else if 0xfe60 <= ch || isRiskyNormalization(ch) {
			// Above U+FE60 lie the small form variants, Arabic presentation
			// forms, the halfwidth and fullwidth forms, the byte order mark
			// and the specials block: full-width versions of HTML special
			// characters and code points that an encoding conversion may drop
			// or mangle.  Supplemental code points are emitted as a reference
			// too so that they cannot be mis-encoded as UTF-8 of surrogates
			// instead of UTF-8 proper.  Elsewhere in the BMP,
			// isRiskyNormalization picks out characters whose compatibility
			// decomposition contains ASCII punctuation, such as U+1FEF GREEK
			// VARIA which normalizes to a backtick.  Either way, a numeric
			// reference survives any later normalization of the output
			// unchanged.
			output.WriteString(plainText[pos:i])
			pos = next
			writeNumericEntity(output, ch)
		}
		i = next
	}
	output.WriteString(plainText[pos:n])
}

// appendNumericEntity appends a numeric character reference for the code
// point to the output.  It returns an error if HTML forbids a numeric
// character reference to the code point: controls other than TAB and LF,
// surrogates, noncharacters and values above U+10FFFF.
//
// See https://html.spec.whatwg.org/multipage/syntax.html#character-references
func appendNumericEntity(output *strings.Builder, codepoint rune) error {
	if (codepoint < 0x20 && codepoint != '\t' && codepoint != '\n') ||
		(0x7f <= codepoint && codepoint <= 0x9f) ||
		(0xd800 <= codepoint && codepoint <= 0xdfff) ||
		codepoint > maxCodePoint || isNoncharacter(codepoint) {
		return fmt.Errorf("cannot write a character reference to U+%s",
			strconv.FormatInt(int64(uint32(codepoint)), 16))
	}
	writeNumericEntity(output, codepoint)
	return nil
}

// writeNumericEntity writes a numeric character reference for a code point
// that HTML allows one to refer to.
func writeNumericEntity(output *strings.Builder, codepoint rune) {
	output.WriteString("&#")
	if codepoint < 100 {
		// Below 100 the decimal form is shortest.
		output.WriteString(strconv.Itoa(int(codepoint)))
	} else {
		output.WriteByte('x')
		output.WriteString(strconv.FormatInt(int64(codepoint), 16))
	}
	output.WriteByte(';')
}

// replacements maps ASCII characters that need to be encoded to an equivalent
// HTML entity, or to the empty string where the character is elided so that
// the output is in the intersection of valid HTML5 and XML.
var replacements = func() map[rune]string {
	m := make(map[rune]string, 0x20+10)
	for i := rune(0); i < ' '; i++ {
		// According to https://www.w3.org/TR/2008/REC-xml-20081126/#charsets
		// Char ::= #x9 | #xA | #xD | [#x20-#xD7FF] | [#xE000-#xFFFD]
		//        | [#x10000-#x10FFFF]
		if i != '\t' && i != '\n' && i != '\r' {
			m[i] = "" // Elide
		}
	}
	m['"'] = "&#34;"  // Attribute delimiter; shorter than "&quot;".
	m['&'] = "&amp;"  // HTML special.
	m['\''] = "&#39;" // Attribute delimiter; &apos; is not in HTML and XML.
	m['+'] = "&#43;"  // UTF-7 special.
	m['<'] = "&lt;"   // HTML special.
	m['='] = "&#61;"  // Special in attributes.
	m['>'] = "&gt;"   // HTML special.
	m['@'] = "&#64;"  // Conditional compilation.
	m['`'] = "&#96;"  // Attribute delimiter.
	m[0x7f] = ""      // DEL is a control; elide.
	return m
}()

// isPossiblyElidedCodeunit reports whether stripBannedCodeunits may elide ch,
// so that the text on either side of it is joined up in the output.  A policy
// that reads text has to judge the text that will be emitted, not text that a
// later elision would join differently, so this answers true for a surrogate,
// which is elided when it is alone and may be when it is paired.
func isPossiblyElidedCodeunit(ch rune) bool {
	if ch < 0x20 {
		return isBannedASCII(ch)
	}
	return (0x7f <= ch && ch <= 0x9f) ||
		(0xd800 <= ch && ch <= 0xdfff) ||
		isNoncharacter(ch)
}

// riskyNormalization holds the BMP characters that have a compatibility
// decomposition (NFKD) containing a printable, non-alphanumeric ASCII
// character, so that a downstream normalization could turn one into an HTML
// special character: U+FE64 SMALL LESS-THAN SIGN normalizes to "<".
//
// The table is spelled out rather than derived from a normalizer so that
// output does not vary with the Unicode version of the toolchain.
var riskyNormalization = func() map[rune]bool {
	m := make(map[rune]bool, 256)
	// Single characters.
	for _, ch := range "\u037e\u1fef\u203c\u207a\u208a\u2100\u2101\u2105\u2106" +
		"\u2260\u226e\u226f\u33c2\u33c7\u33d8\ufb29\ufe10\ufe19\ufe30\ufe47" +
		"\ufe48\ufe52" {
		m[ch] = true
	}
	// Pairs of characters bounding inclusive ranges.
	ranges := []rune("\u2024\u2026\u2047\u2049\u207c\u207e\u208c\u208e\u2474" +
		"\u24b5\u2a74\u2a76\u3200\u321e\u3220\u3243\ufe13\ufe16\ufe33\ufe38" +
		"\ufe4d\ufe50\ufe54\ufe57\ufe59\ufe5c\ufe5f\ufe66\ufe68\ufe6b\uff01" +
		"\uff0f\uff1a\uff20\uff3b\uff40\uff5b\uff5e")
	for i := 0; i < len(ranges); i += 2 {
		for ch := ranges[i]; ch <= ranges[i+1]; ch++ {
			m[ch] = true
		}
	}
	return m
}()

// isRiskyNormalization reports whether a compatibility normalization of ch
// could produce an ASCII punctuation character.
func isRiskyNormalization(ch rune) bool {
	return riskyNormalization[ch]
}
