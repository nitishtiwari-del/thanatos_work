// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED ON ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

import (
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// isBannedASCII reports, for an ASCII control character code point below 0x20,
// whether the character is not allowed in an XML source text.
var isBannedASCII = func() [0x20]bool {
	var b [0x20]bool
	for i := range b {
		b[i] = !(i == '\t' || i == '\n' || i == '\r')
	}
	return b
}()

// asciiReplacement is the encoded form of an ASCII character: present reports
// whether it has one at all, and text is it, the empty string to elide the
// character.
type asciiReplacement struct {
	present bool
	text    string
}

// replacements maps ASCII characters that need to be encoded to an equivalent
// HTML entity.
var replacements = func() [0x80]asciiReplacement {
	var r [0x80]asciiReplacement
	for i := 0; i < ' '; i++ {
		// We elide control characters so that we can ensure that our output is
		// in the intersection of valid HTML5 and XML.  According to
		// http://www.w3.org/TR/2008/REC-xml-20081126/#charsets
		// Char      ::=          #x9 | #xA | #xD | [#x20-#xD7FF]
		//             |          [#xE000-#xFFFD] | [#x10000-#x10FFFF]
		if i != '\t' && i != '\n' && i != '\r' {
			r[i] = asciiReplacement{true, ""} // Elide
		}
	}
	// "&#34;" is shorter than "&quot;"
	r['"'] = asciiReplacement{true, "&#34;"} // Attribute delimiter.
	r['&'] = asciiReplacement{true, "&amp;"} // HTML special.
	// We don't use &apos; since that is not in the intersection of HTML & XML.
	r['\''] = asciiReplacement{true, "&#39;"} // Attribute delimiter.
	r['+'] = asciiReplacement{true, "&#43;"}  // UTF-7 special.
	r['<'] = asciiReplacement{true, "&lt;"}   // HTML special.
	r['='] = asciiReplacement{true, "&#61;"}  // Special in attributes.
	r['>'] = asciiReplacement{true, "&gt;"}   // HTML special.
	r['@'] = asciiReplacement{true, "&#64;"}  // Conditional compilation.
	r['`'] = asciiReplacement{true, "&#96;"}  // Attribute delimiter.
	r[0x7f] = asciiReplacement{true, ""}      // DEL is a control; elide.
	return r
}()

// braceReplacementAttrib is the replacement for a left curly bracket that
// starts a client-side template expression, in an attribute value or RCDATA.
const braceReplacementAttrib = "{\u200b"

// braceReplacementPcdata is the replacement for a left curly bracket that
// starts a client-side template expression, in character data.
const braceReplacementPcdata = "{<!-- -->"

// decodeHtml decodes HTML entities to produce a string containing only valid
// Unicode scalar values.
//
// s is text/html, and inAttribute reports whether s is in an attribute value.
func decodeHtml(s string, inAttribute bool) string {
	firstAmp := indexOfByte(s, '&')
	safeLimit := longestPrefixOfGoodCodeunits(s)
	if firstAmp < 0 && safeLimit < 0 {
		return s
	}

	var sb []rune
	n := len(s)
	pos := 0
	amp := firstAmp
	for amp >= 0 {
		sb = append(sb, []rune(s[pos:amp])...)
		var end int
		sb, end = appendDecodedEntity(s, amp, n, inAttribute, sb)
		pos = end
		amp = indexOfByte(s[pos:], '&')
		if amp >= 0 {
			amp += pos
		}
	}
	sb = append(sb, []rune(s[pos:n])...)

	start := -1
	if safeLimit >= 0 {
		start = runeCountOf(s[:safeLimit])
	}
	if firstAmp >= 0 {
		firstAmpRunes := runeCountOf(s[:firstAmp])
		if start < 0 || firstAmpRunes < start {
			start = firstAmpRunes
		}
	}
	return string(stripBannedCodeunits(sb, start))
}

// stripBannedCodeunitsString returns the portion of its input that consists of
// characters that are safe in both XML and HTML: the XML Character production
// without the noncharacters, DEL and the C1 controls that HTML treats as parse
// errors.
//
// See http://www.w3.org/TR/2008/REC-xml-20081126/#charsets and
// https://html.spec.whatwg.org/multipage/parsing.html#preprocessing-the-input-stream
func stripBannedCodeunitsString(s string) string {
	safeLimit := longestPrefixOfGoodCodeunits(s)
	if safeLimit < 0 {
		return s
	}
	sb := []rune(s)
	return string(stripBannedCodeunits(sb, runeCountOf(s[:safeLimit])))
}

// stripBannedCodeunits leaves in the input buffer only code units that comprise
// characters that are safe in both XML and HTML.
//
// A surrogate value in the buffer is a lone surrogate: a character outside the
// basic multilingual plane is one rune here, where the original holds a pair.
func stripBannedCodeunits(sb []rune, start int) []rune {
	k := start
	for i := start; i < len(sb); i++ {
		ch := sb[i]
		if ch < 0x20 {
			if isBannedASCII[ch] {
				continue
			}
		} else if 0x7f <= ch && ch <= 0x9f {
			// DEL and the C1 controls.  encodeHtmlOnto elides them, so they are
			// stripped here too: policies must judge the text that will be
			// emitted, not text that a later elision would join up differently.
			continue
		} else if ch >= 0xd800 {
			if ch <= 0xdfff {
				// An orphaned surrogate, which the original finds only as
				// half of a pair.
				continue
			} else if isNoncharacter(int(ch)) {
				continue
			}
		}
		sb[k] = ch
		k++
	}
	return sb[:k]
}

// runeCountOf returns the number of runes in s, which is a prefix of a string
// that was decoded into runes and is about to be stripped from that rune slice.
func runeCountOf(s string) int {
	return utf8.RuneCountInString(s)
}

// longestPrefixOfGoodCodeunits returns the number of code units at the front of
// s that form code points that stripBannedCodeunits keeps, or -1 if all of s is
// kept.
func longestPrefixOfGoodCodeunits(s string) int {
	for i, ch := range s {
		if ch < 0x20 {
			if isBannedASCII[ch] {
				return i
			}
		} else if 0x7f <= ch && ch <= 0x9f {
			return i
		} else if isNoncharacter(int(ch)) {
			return i
		}
	}
	return -1
}

// isNoncharacter reports whether codepoint is one of the 66 Unicode
// noncharacters: U+FDD0..U+FDEF and the last two code points of every plane.
// HTML treats them as parse errors and forbids numeric character references to
// them.
//
// See https://infra.spec.whatwg.org/#noncharacter
func isNoncharacter(codepoint int) bool {
	return (codepoint&0xfffe) == 0xfffe ||
		(0xfdd0 <= codepoint && codepoint <= 0xfdef)
}

// encodeHtmlAttribOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from interpreting any
// characters in the appended chunk as part of an attribute or tag boundary.
//
// plainText is text/plain and output a buffer of text/html that has a
// well-formed HTML prefix that ends after the open-quote of an attribute value
// and does not yet contain a corresponding close quote.
func encodeHtmlAttribOnto(plainText string, output io.Writer) error {
	return encodeHtmlOnto(plainText, output, braceReplacementAttrib)
}

// encodePcdataOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from transitioning out of
// the Data state.
//
// This is suitable for encoding a text node inside any element that does not
// require special handling as a context element (see "context element" in step
// 4 of https://html.spec.whatwg.org/multipage/parsing.html#parsing-html-fragments).
func encodePcdataOnto(plainText string, output io.Writer) error {
	// Avoid problems with client-side template languages like Angular & Polymer
	// which attach special significance to text like {{...}}.
	// We split brackets so that these template languages don't end up
	// executing expressions in sanitized text.
	return encodeHtmlOnto(plainText, output, braceReplacementPcdata)
}

// encodeRcdataOnto appends an encoded form of plainText to output where the
// encoding is sufficient to prevent an HTML parser from transitioning out of
// the RCDATA state.
//
// This is suitable for encoding a text node inside a textarea or title element
// outside foreign content.
func encodeRcdataOnto(plainText string, output io.Writer) error {
	// Avoid problems with client-side template languages like Angular &
	// Polymer which attach special significance to text like {{...}}.
	// We split brackets so that these template languages don't end up
	// executing expressions in sanitized text.
	return encodeHtmlOnto(plainText, output, braceReplacementAttrib)
}

// encodeHtmlOnto writes the HTML equivalent of the given plain text to output.
//
// It elides code units that are not valid XML Characters, and the
// noncharacters, DEL and C1 controls that HTML forbids in character references
// and treats as parse errors in the input stream.  It normalizes CR and CRLF
// to LF as the HTML input stream preprocessor does, so the output never
// contains a raw carriage return.
func encodeHtmlOnto(plainText string, output io.Writer, braceReplacement string) error {
	n := len(plainText)
	pos := 0
	for i, ch := range plainText {
		if ch < 0x80 { // Handles all ASCII.
			repl := replacements[ch]
			if !repl.present {
				if ch == '{' {
					if i+1 == n || charAt(plainText, i+1) == '{' {
						repl = asciiReplacement{true, braceReplacement}
					}
				} else if ch == '\r' {
					// CRLF becomes LF by dropping the CR; a lone CR becomes LF.
					if i+1 < n && charAt(plainText, i+1) == '\n' {
						repl = asciiReplacement{true, ""}
					} else {
						repl = asciiReplacement{true, "\n"}
					}
				}
			}
			if repl.present {
				if _, err := io.WriteString(output, plainText[pos:i]); err != nil {
					return err
				}
				if _, err := io.WriteString(output, repl.text); err != nil {
					return err
				}
				pos = i + 1
			}
		} else if ch <= 0x9f || isNoncharacter(int(ch)) {
			// Elide the C1 controls and the BMP noncharacters.
			if _, err := io.WriteString(output, plainText[pos:i]); err != nil {
				return err
			}
			pos = i + runeLen(ch)
		} else if ch >= 0x10000 {
			// A character outside the basic multilingual plane, which the
			// original receives as a surrogate pair.
			if _, err := io.WriteString(output, plainText[pos:i]); err != nil {
				return err
			}
			// Emit supplemental code points as an entity so that they cannot be
			// mis-encoded as UTF-8 of surrogates instead of UTF-8 proper and
			// get involved in UTF-16/UCS-2 confusion.
			if err := appendNumericEntity(int(ch), output); err != nil {
				return err
			}
			pos = i + runeLen(ch)
		} else if 0xd800 <= ch && ch <= 0xdfff {
			// Elide the orphaned surrogate.
			if _, err := io.WriteString(output, plainText[pos:i]); err != nil {
				return err
			}
			pos = i + runeLen(ch)
		} else if 0xfe60 <= ch || isRiskyNormalization(ch) {
			// Above U+FE60 lie the small form variants, Arabic presentation
			// forms, the halfwidth and fullwidth forms, the byte order mark and
			// the specials block: full-width versions of HTML special characters
			// and code points that an encoding conversion may drop or mangle.
			// Elsewhere in the BMP, isRiskyNormalization picks out characters
			// whose compatibility decomposition contains ASCII punctuation,
			// such as U+1FEF GREEK VARIA which normalizes to a backtick.
			// Either way, a numeric reference survives any later normalization
			// of the output unchanged.
			if _, err := io.WriteString(output, plainText[pos:i]); err != nil {
				return err
			}
			pos = i + runeLen(ch)
			if err := appendNumericEntity(int(ch), output); err != nil {
				return err
			}
		}
	}
	_, err := io.WriteString(output, plainText[pos:n])
	return err
}

// appendNumericEntity appends a numeric character reference for the code point
// to the output.
//
// It panics if HTML forbids a numeric character reference to the code point:
// controls other than TAB and LF, surrogates, noncharacters and values above
// U+10FFFF.
func appendNumericEntity(codepoint int, output io.Writer) error {
	if (codepoint < 0x20 && codepoint != '\t' && codepoint != '\n') ||
		(0x7f <= codepoint && codepoint <= 0x9f) ||
		(0xd800 <= codepoint && codepoint <= 0xdfff) ||
		codepoint > 0x10FFFF ||
		isNoncharacter(codepoint) {
		panic("Cannot write a character reference to U+" + strconv.FormatInt(int64(codepoint), 16))
	}
	var b strings.Builder
	b.WriteString("&#")
	if codepoint < 100 {
		// Below 100 the decimal form is shortest.
		b.WriteString(strconv.Itoa(codepoint))
	} else {
		b.WriteString("x")
		b.WriteString(strconv.FormatInt(int64(codepoint), 16))
	}
	b.WriteString(";")
	_, err := io.WriteString(output, b.String())
	return err
}

// isPossiblyElidedCodeunit reports whether stripBannedCodeunits may elide ch, so
// that the text on either side of it is joined up in the output.
//
// A policy that reads text has to judge the text that will be emitted, not text
// that a later elision would join differently, so this answers true for a
// surrogate, which is elided when it is alone and may be when it is paired.
func isPossiblyElidedCodeunit(ch rune) bool {
	if ch < 0x20 {
		return isBannedASCII[ch]
	}
	return (0x7f <= ch && ch <= 0x9f) ||
		(0xd800 <= ch && ch <= 0xdfff) ||
		isNoncharacter(int(ch))
}

// riskyNormalization holds the code points for which bit c is set when the BMP
// character U+c has a compatibility decomposition (NFKD) that contains a
// printable, non-alphanumeric ASCII character, so that a downstream
// normalization could turn it into an HTML special character: U+FE64 SMALL
// LESS-THAN SIGN normalizes to <.
//
// The table is spelled out rather than derived from golang.org/x/text at
// package initialization so that output does not vary with the standard
// library's Unicode version; the Encoding tests check it against the running
// tables and say which characters to add if they drift.
var riskyNormalization = func() map[rune]bool {
	m := make(map[rune]bool)
	// Single characters.
	const singles = "\u037e\u1fef\u203c\u207a\u208a\u2100\u2101\u2105\u2106" +
		"\u2260\u226e\u226f\u33c2\u33c7\u33d8\ufb29\ufe10\ufe19\ufe30\ufe47" +
		"\ufe48\ufe52"
	for _, ch := range singles {
		m[ch] = true
	}
	// Pairs of characters bounding inclusive ranges.
	const ranges = "\u2024\u2026\u2047\u2049\u207c\u207e\u208c\u208e\u2474" +
		"\u24b5\u2a74\u2a76\u3200\u321e\u3220\u3243\ufe13\ufe16\ufe33\ufe38" +
		"\ufe4d\ufe50\ufe54\ufe57\ufe59\ufe5c\ufe5f\ufe66\ufe68\ufe6b\uff01" +
		"\uff0f\uff1a\uff20\uff3b\uff40\uff5b\uff5e"
	rs := []rune(ranges)
	for i := 0; i+1 < len(rs); i += 2 {
		for ch := rs[i]; ch <= rs[i+1]; ch++ {
			m[ch] = true
		}
	}
	return m
}()

// isRiskyNormalization reports whether a compatibility normalization of ch could
// produce an ASCII punctuation character.
func isRiskyNormalization(ch rune) bool {
	return riskyNormalization[ch]
}
