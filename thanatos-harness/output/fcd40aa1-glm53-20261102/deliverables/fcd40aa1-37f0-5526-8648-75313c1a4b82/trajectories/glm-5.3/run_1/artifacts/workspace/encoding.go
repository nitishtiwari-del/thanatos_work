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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

// Encoders and decoders for HTML.
package htmlsanitizer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// This package works on Go strings, but the original works on Java strings of
// UTF-16 code units.  A code point outside the BMP is one UTF-16 code unit pair
// there and one rune here, which does not change any output: the encoder below
// writes supplemental code points as numeric character references either way.
// Unpaired surrogates, which decoding a character reference such as &#xD800;
// produces, have no UTF-8 encoding, so they are kept in the WTF-8 form: the
// three byte encoding that the surrogate would have if UTF-8 did not reserve
// them.  The helpers below are the only code that needs to know.

// decodeRuneAt decodes the code point at byte i of s.  Unlike utf8's decoder it
// accepts the WTF-8 encoding of an unpaired surrogate that appendRuneWtf8
// produces.
func decodeRuneAt(s string, i int) (r rune, w int) {
	if s[i] < 0x80 {
		return rune(s[i]), 1
	}
	if s[i] == 0xED && i+2 < len(s) {
		// 0xED starts a three byte sequence which UTF-8 limits to U+FFFF.  A
		// sequence that decodes beyond that is the WTF-8 encoding of a
		// surrogate.
		b1, b2 := s[i+1], s[i+2]
		if 0xA0 <= b1 && b1 <= 0xBF && 0x80 <= b2 && b2 <= 0xBF {
			return rune(0xD000 | rune(b1&0x3F)<<6 | rune(b2&0x3F)), 3
		}
	}
	return utf8.DecodeRuneInString(s[i:])
}

func decodeRune(s string) (r rune, w int) { return decodeRuneAt(s, 0) }

// decodeRuneBytes decodes the code point at byte i of b, allowing the WTF-8
// encoding of an unpaired surrogate.
func decodeRuneBytes(b []byte, i int) (r rune, w int) {
	if b[i] < 0x80 {
		return rune(b[i]), 1
	}
	if b[i] == 0xED && i+2 < len(b) {
		b1, b2 := b[i+1], b[i+2]
		if 0xA0 <= b1 && b1 <= 0xBF && 0x80 <= b2 && b2 <= 0xBF {
			return rune(0xD000 | rune(b1&0x3F)<<6 | rune(b2&0x3F)), 3
		}
	}
	r, w = utf8.DecodeRune(b[i:])
	if r == utf8.RuneError && w <= 1 {
		return utf8.RuneError, 1
	}
	return r, w
}

// appendRuneWtf8 appends the UTF-8 encoding of r to b.  An unpaired surrogate,
// which utf8.AppendRune cannot encode, is appended in WTF-8 form.
func appendRuneWtf8(b []byte, r rune) []byte {
	if 0xD800 <= r && r <= 0xDFFF {
		return append(b, 0xED, byte(0xA0|(r>>6)&0x1F), byte(0x80|r&0x3F))
	}
	return utf8.AppendRune(b, r)
}

// javaIsLetter mirrors Character.isLetter(char): a UTF-16 code unit is a letter
// only if it is a BMP letter, so supplemental code points are not, because the
// original sees only their surrogate halves.
func javaIsLetter(r rune) bool {
	return r <= 0xFFFF && unicode.IsLetter(r)
}

// javaIsLetterOrDigit mirrors Character.isLetterOrDigit(char).
func javaIsLetterOrDigit(r rune) bool {
	return r <= 0xFFFF && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

func isHighSurrogate(r rune) bool { return 0xD800 <= r && r <= 0xDBFF }
func isLowSurrogate(r rune) bool  { return 0xDC00 <= r && r <= 0xDFFF }

func surrogatePairToCodePoint(high, low rune) int {
	return 0x10000 + int(high-0xD800)<<10 + int(low-0xDC00)
}

func isBannedAscii(ch rune) bool {
	return !(ch == '\t' || ch == '\n' || ch == '\r')
}

// DecodeHtml decodes HTML entities to produce a string containing only valid
// Unicode scalar values.
//
// Deprecated: specify whether s is in an attribute value.
func DecodeHtml(s string) string {
	return decodeHtml(s, false)
}

// decodeHtml decodes HTML entities to produce a string containing only valid
// Unicode scalar values.  inAttribute tells whether s is in an attribute
// value.
func decodeHtml(s string, inAttribute bool) string {
	firstAmp := strings.IndexByte(s, '&')
	safeLimit := longestPrefixOfGoodCodeunits(s)
	// The original writes this test with a bitwise and, so it only skips the
	// work when there is neither an ampersand nor a banned code unit.
	if firstAmp < 0 && safeLimit < 0 {
		return s
	}

	var sb []byte
	{
		n := len(s)
		pos := 0
		amp := firstAmp
		for amp >= 0 {
			sb = append(sb, s[pos:amp]...)
			end := appendDecodedEntity(s, amp, n, inAttribute, &sb)
			pos = end
			if next := strings.IndexByte(s[end:], '&'); next >= 0 {
				amp = end + next
			} else {
				amp = -1
			}
		}
		sb = append(sb, s[pos:]...)
	}

	limit := min(firstAmp, safeLimit)
	if firstAmp < 0 {
		limit = safeLimit
	} else if safeLimit < 0 {
		limit = firstAmp
	}
	return string(stripBannedCodeunitsFrom(sb, limit))
}

// StripBannedCodeunits returns the portion of s that consists of code points
// that are safe in both XML and HTML: the XML Character production without the
// noncharacters, DEL and the C1 controls that HTML treats as parse errors.
//
// See http://www.w3.org/TR/2008/REC-xml-20081126/#charsets and
// https://html.spec.whatwg.org/multipage/parsing.html#preprocessing-the-input-stream
func stripBannedCodeunits(s string) string {
	safeLimit := longestPrefixOfGoodCodeunits(s)
	if safeLimit < 0 {
		return s
	}
	return string(stripBannedCodeunitsFrom([]byte(s), safeLimit))
}

// stripBannedCodeunitsFrom leaves in the buffer only code points that are safe
// in both XML and HTML, starting the scan at start.
func stripBannedCodeunitsFrom(sb []byte, start int) []byte {
	k := start
	for i := start; i < len(sb); {
		ch, w := decodeRuneBytes(sb, i)
		if ch < 0x20 {
			if isBannedAscii(ch) {
				i += w
				continue
			}
		} else if 0x7f <= ch && ch <= 0x9f {
			// DEL and the C1 controls.  encodeHtmlOnto elides them, so they are
			// stripped here too: policies must judge the text that will be
			// emitted, not text that a later elision would join up
			// differently.
			i += w
			continue
		} else if 0xd800 <= ch {
			if ch <= 0xdfff {
				// An unpaired surrogate, which no UTF-8 input produces.
				if i+w < len(sb) {
					if next, nw := decodeRuneBytes(sb, i+w); isHighSurrogate(ch) && isLowSurrogate(next) && nw == w {
						// The last two code points of each plane are
						// noncharacters.
						if !isNoncharacter(surrogatePairToCodePoint(ch, next)) {
							k += copy(sb[k:], sb[i:i+w+w])
						}
						i += w
					}
				}
				i += w
				continue
			} else if isNoncharacter(int(ch)) {
				i += w
				continue
			}
		}
		k += copy(sb[k:], sb[i:i+w])
		i += w
	}
	return sb[:k]
}

// longestPrefixOfGoodCodeunits returns the number of bytes at the front of s
// that form code points that stripBannedCodeunits keeps, or -1 if it keeps all
// of s.
func longestPrefixOfGoodCodeunits(s string) int {
	n := len(s)
	for i := 0; i < n; {
		ch, w := decodeRuneAt(s, i)
		if ch < 0x20 {
			if isBannedAscii(ch) {
				return i
			}
		} else if 0x7f <= ch && ch <= 0x9f {
			return i
		} else if 0xd800 <= ch {
			if ch <= 0xdfff {
				if i+w < n {
					next, nw := decodeRuneAt(s, i+w)
					if isHighSurrogate(ch) && isLowSurrogate(next) && nw == w &&
						!isNoncharacter(surrogatePairToCodePoint(ch, next)) {
						i += w // Skip over low surrogate since we know it's ok.
						continue
					}
				}
				return i // Orphaned surrogate.
			} else if isNoncharacter(int(ch)) {
				return i
			}
		}
		i += w
	}
	return -1
}

// isNoncharacter is true for the 66 Unicode noncharacters: U+FDD0..U+FDEF and
// the last two code points of every plane.  HTML treats them as parse errors
// and forbids numeric character references to them.
//
// See https://infra.spec.whatwg.org/#noncharacter
func isNoncharacter(codepoint int) bool {
	return (codepoint&0xfffe) == 0xfffe ||
		(0xfdd0 <= codepoint && codepoint <= 0xfdef)
}

// encodeHtmlAttribOnto appends an encoded form of plainText to output where
// the encoding is sufficient to prevent an HTML parser from interpreting any
// characters in the appended chunk as part of an attribute or tag boundary.
func encodeHtmlAttribOnto(plainText string, output *strings.Builder) {
	encodeHtmlOnto(plainText, output, "{\u200B")
}

// encodePcdataOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from transitioning out of
// the data state.
//
// This is suitable for encoding a text node inside any element that does not
// require special handling as a context element.
func encodePcdataOnto(plainText string, output *strings.Builder) {
	// Avoid problems with client-side template languages like
	// Angular & Polymer which attach special significance to text like
	// {{...}}.
	// We split brackets so that these template languages don't end up
	// executing expressions in sanitized text.
	encodeHtmlOnto(plainText, output, "{<!-- -->")
}

// EncodeRcdataOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from transitioning out of
// the RCDATA state.
//
// This is suitable for encoding a text node inside a textarea or title element
// outside foreign content.
func EncodeRcdataOnto(plainText string, output *strings.Builder) {
	encodeHtmlOnto(plainText, output, "{\u200B")
}

// encodeHtmlOnto writes the HTML equivalent of the given plain text to output.
//
// It elides code points that are not valid XML Characters, and the
// noncharacters, DEL and C1 controls that HTML forbids in character references
// and treats as parse errors in the input stream.  It normalizes CR and CRLF
// to LF as the HTML input stream preprocessor does, so the output never
// contains a raw carriage return.
//
// See http://www.w3.org/TR/2008/REC-xml-20081126/#charsets,
// https://html.spec.whatwg.org/multipage/syntax.html#character-references and
// https://infra.spec.whatwg.org/#normalize-newlines.
func encodeHtmlOnto(plainText string, output *strings.Builder, braceReplacement string) {
	n := len(plainText)
	pos := 0
	for i := 0; i < n; {
		ch, w := decodeRuneAt(plainText, i)
		if ch < 0x80 { // Handles all ASCII.
			repl, replaced := htmlReplacements[ch], htmlReplacementSet[ch]
			if !replaced {
				if ch == '{' {
					if i+1 == n || plainText[i+1] == '{' {
						repl = braceReplacement
						replaced = true
					}
				} else if ch == '\r' {
					// CRLF becomes LF by dropping the CR; a lone CR becomes LF.
					if i+1 < n && plainText[i+1] == '\n' {
						repl = ""
					} else {
						repl = "\n"
					}
					replaced = true
				}
			}
			if replaced {
				output.WriteString(plainText[pos:i])
				output.WriteString(repl)
				pos = i + 1
			}
		} else if ch <= 0x9f || isNoncharacter(int(ch)) {
			// Elide the C1 controls and the BMP noncharacters.
			output.WriteString(plainText[pos:i])
			pos = i + w
		} else if 0xd800 <= ch && ch <= 0xdfff {
			if i+w < n {
				next, nw := decodeRuneAt(plainText, i+w)
				if isHighSurrogate(ch) && isLowSurrogate(next) && nw == w {
					codepoint := surrogatePairToCodePoint(ch, next)
					output.WriteString(plainText[pos:i])
					if !isNoncharacter(codepoint) {
						// Emit supplemental code points as an entity so that they
						// cannot be mis-encoded as UTF-8 of surrogates instead of
						// UTF-8 proper and get involved in UTF-16/UCS-2 confusion.
						appendNumericEntity(codepoint, output)
					}
					i += w
					pos = i + w
				} else {
					output.WriteString(plainText[pos:i])
					// Elide the orphaned surrogate.
					pos = i + w
				}
			} else {
				output.WriteString(plainText[pos:i])
				// Elide the orphaned surrogate.
				pos = i + w
			}
		} else if 0xfe60 <= ch || isRiskyNormalization(ch) {
			// Above U+FE60 lie the small form variants, Arabic presentation
			// forms, the halfwidth and fullwidth forms, the byte order mark and
			// the specials block: full-width versions of HTML special
			// characters and code points that an encoding conversion may drop
			// or mangle.  Elsewhere in the BMP, isRiskyNormalization picks out
			// characters whose compatibility decomposition contains ASCII
			// punctuation, such as U+1FEF GREEK VARIA which normalizes to a
			// backtick.  Either way, a numeric reference survives any later
			// normalization of the output unchanged.
			output.WriteString(plainText[pos:i])
			pos = i + w
			appendNumericEntity(int(ch), output)
		}
		i += w
	}
	output.WriteString(plainText[pos:])
}

// appendNumericEntity appends a numeric character reference for the code point
// to the output.  It panics, as the original throws, if HTML forbids a numeric
// character reference to the code point: controls other than TAB and LF,
// surrogates, noncharacters and values above U+10FFFF.
//
// See https://html.spec.whatwg.org/multipage/syntax.html#character-references
func appendNumericEntity(codepoint int, output *strings.Builder) {
	if (codepoint < 0x20 && codepoint != '\t' && codepoint != '\n') ||
		(0x7f <= codepoint && codepoint <= 0x9f) ||
		(0xd800 <= codepoint && codepoint <= 0xdfff) ||
		codepoint > 0x10FFFF ||
		isNoncharacter(codepoint) {
		panic(fmt.Sprintf("Cannot write a character reference to U+%x", codepoint))
	}
	output.WriteString("&#")
	if codepoint < 100 {
		// Below 100 the decimal form is shortest.
		output.WriteString(strconv.Itoa(codepoint))
	} else {
		output.WriteByte('x')
		output.WriteString(strconv.FormatInt(int64(codepoint), 16))
	}
	output.WriteByte(';')
}

// htmlReplacements maps an ASCII character that needs an encoding to its HTML
// equivalent, or to the empty string when the original elides it.
// htmlReplacementSet marks the characters that have an entry.
var htmlReplacements, htmlReplacementSet = func() ([0x80]string, [0x80]bool) {
	var r [0x80]string
	var set [0x80]bool
	for i := 0; i < ' '; i++ {
		// We elide control characters so that we can ensure that our output is
		// in the intersection of valid HTML5 and XML.  According to
		// http://www.w3.org/TR/2008/REC-xml-20081126/#charsets
		// Char ::= #x9 | #xA | #xD | [#x20-#xD7FF]
		//       | [#xE000-#xFFFD] | [#x10000-#x10FFFF]
		if i != '\t' && i != '\n' && i != '\r' {
			r[i] = "" // Elide
			set[i] = true
		}
	}
	// "&#34;" is shorter than "&quot;"
	r['"'] = "&#34;" // Attribute delimiter.
	r['&'] = "&amp;" // HTML special.
	// We don't use &apos; since that is not in the intersection of HTML&XML.
	r['\''] = "&#39;" // Attribute delimiter.
	r['+'] = "&#43;"  // UTF-7 special.
	r['<'] = "&lt;"   // HTML special.
	r['='] = "&#61;"  // Special in attributes.
	r['>'] = "&gt;"   // HTML special.
	r['@'] = "&#64;"  // Conditional compilation.
	r['`'] = "&#96;"  // Attribute delimiter.
	r[0x7f] = ""      // DEL is a control; elide.
	for _, ch := range []byte{'"', '&', '\'', '+', '<', '=', '>', '@', '`', 0x7f} {
		set[ch] = true
	}
	return r, set
}()

// isPossiblyElidedCodeunit reports whether stripBannedCodeunits may elide ch,
// so that the text on either side of it is joined up in the output.  A policy
// that reads text has to judge the text that will be emitted, not text that a
// later elision would join differently, so this answers true for a surrogate,
// which is elided when it is alone and may be when it is paired.
func isPossiblyElidedCodeunit(ch rune) bool {
	if ch < 0x20 {
		return isBannedAscii(ch)
	}
	return (0x7f <= ch && ch <= 0x9f) ||
		(0xd800 <= ch && ch <= 0xdfff) ||
		isNoncharacter(int(ch))
}

// riskyNormalization is set for the BMP characters that have a compatibility
// decomposition (NFKD) containing a printable, non-alphanumeric ASCII
// character, so that a downstream normalization could turn them into an HTML
// special character: U+FE64 SMALL LESS-THAN SIGN normalizes to '<'.
//
// The table is spelled out rather than derived from the Unicode tables at
// package load so that output does not vary with the Unicode version.
var riskyNormalization = func() map[rune]bool {
	m := map[rune]bool{}
	// Single characters.
	singles := "\u037e\u1fef\u203c\u207a\u208a\u2100\u2101\u2105\u2106" +
		"\u2260\u226e\u226f\u33c2\u33c7\u33d8\ufb29\ufe10\ufe19\ufe30\ufe47" +
		"\ufe48\ufe52"
	for _, r := range singles {
		m[r] = true
	}
	// Pairs of characters bounding inclusive ranges.
	ranges := "\u2024\u2026\u2047\u2049\u207c\u207e\u208c\u208e\u2474" +
		"\u24b5\u2a74\u2a76\u3200\u321e\u3220\u3243\ufe13\ufe16\ufe33\ufe38" +
		"\ufe4d\ufe50\ufe54\ufe57\ufe59\ufe5c\ufe5f\ufe66\ufe68\ufe6b\uff01" +
		"\uff0f\uff1a\uff20\uff3b\uff40\uff5b\uff5e"
	runes := []rune(ranges)
	for i := 0; i+1 < len(runes); i += 2 {
		for r := runes[i]; r <= runes[i+1]; r++ {
			m[r] = true
		}
	}
	return m
}()

// isRiskyNormalization reports whether a compatibility normalization of ch
// could produce an ASCII punctuation character.
func isRiskyNormalization(ch rune) bool {
	return riskyNormalization[ch]
}
