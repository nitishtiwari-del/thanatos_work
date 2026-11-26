// Copyright (c) 2011, Mike Samuel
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

import "strings"

// longestEntityName is the length of the longest named character reference,
// which caps the amount of input one reference may span.
var longestEntityName = func() int {
	n := 0
	for name := range entityNames {
		if len(name) > n {
			n = len(name)
		}
	}
	return n
}()

// entityNamePrefixes holds every prefix of every named character reference so
// that a left-to-right scan can stop as soon as no name can still match.
var entityNamePrefixes = func() map[string]bool {
	prefixes := make(map[string]bool, 8*len(entityNames))
	for name := range entityNames {
		for i := 1; i <= len(name); i++ {
			prefixes[name[:i]] = true
		}
	}
	return prefixes
}()

// windows1252C1 maps the byte values 0x80..0x9F to the characters that
// Windows-1252 assigns them, as the HTML numeric character reference end
// state does.  Bytes that Windows-1252 leaves undefined map to themselves.
var windows1252C1 = [32]rune{
	'\u20ac', '\u0081', '\u201a', '\u0192', '\u201e', '\u2026', '\u2020', '\u2021',
	'\u02c6', '\u2030', '\u0160', '\u2039', '\u0152', '\u008d', '\u017d', '\u008f',
	'\u0090', '\u2018', '\u2019', '\u201c', '\u201d', '\u2022', '\u2013', '\u2014',
	'\u02dc', '\u2122', '\u0161', '\u203a', '\u0153', '\u009d', '\u017e', '\u0178',
}

// maxCodePoint is the largest Unicode code point.
const maxCodePoint = 0x10ffff

// appendDecodedEntity decodes any HTML entity, named or numeric, at offset in
// html, which may not extend past limit, appends the text it stands for to sb
// and returns the offset just past the decoded sequence.
func appendDecodedEntity(html string, offset, limit int, inAttribute bool, sb *strings.Builder) int {
	if html[offset] != '&' {
		_, size := decodeRuneAllowSurrogate(html[offset:])
		sb.WriteString(html[offset : offset+size])
		return offset + size
	}

	if offset+2 >= limit {
		sb.WriteByte('&')
		return offset + 1
	}
	// Cap limit to limit the amount of time spent processing inputs like
	// &a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a
	if cap := offset + 1 + longestEntityName; cap < limit {
		limit = cap
	}

	// Now we know where the entity ends, and that there is at least one
	// character in the entity name.
	ch1 := html[offset+1]
	ch2 := html[offset+2]
	codepoint := -1
	tail := limit
	if ch1 == '#' {
		// numeric entity
		if ch2 == 'x' || ch2 == 'X' {
			if limit == offset+3 { // No digits
				sb.WriteByte('&')
				return offset + 1
			}
			codepoint = 0
			// hex literal
		hexloop:
			for i := offset + 3; i < limit; i++ {
				digit := html[i]
				if !isHtmlIDContinueChar(digit) {
					if i == offset+3 {
						codepoint = -1
					}
					if digit == ';' {
						i++
					}
					tail = i
					break
				}
				switch digit & 0xf8 {
				case 0x30, 0x38: // ASCII 48-57 are '0'-'9'
					decDig := int(digit & 0xf)
					if decDig < 10 {
						codepoint = (codepoint << 4) | decDig
					} else {
						codepoint = -1
						break hexloop
					}
				// ASCII 65-70 and 97-102 are 'A'-'Z' && 'a'-'z'
				case 0x40, 0x60:
					hexDig := int(digit & 0x7)
					if hexDig != 0 && hexDig < 7 {
						codepoint = (codepoint << 4) | (hexDig + 9)
					} else {
						codepoint = -1
						break hexloop
					}
				default:
					codepoint = -1
					break hexloop
				}
			}
			if codepoint > maxCodePoint {
				codepoint = 0xfffd // Unknown.
			}
		} else {
			codepoint = 0
			// decimal literal
		decloop:
			for i := offset + 2; i < limit; i++ {
				digit := html[i]
				if !isHtmlIDContinueChar(digit) {
					if i == offset+2 {
						codepoint = -1
					}
					if digit == ';' {
						i++
					}
					tail = i
					break
				}
				switch digit & 0xf8 {
				case 0x30, 0x38: // ASCII 48-57 are '0'-'9'
					decDig := int(digit - '0')
					if decDig < 10 {
						codepoint = (codepoint * 10) + decDig
					} else {
						codepoint = -1
						break decloop
					}
				default:
					codepoint = -1
					break decloop
				}
			}
			if codepoint > maxCodePoint {
				codepoint = 0xfffd // Unknown.
			}
		}
	} else {
		decoded, end, ok := longestEntityMatch(html, offset, limit, inAttribute, false)
		if !ok {
			// Try again, case insensitively.
			decoded, end, ok = longestEntityMatch(html, offset, limit, inAttribute, true)
		}
		if ok {
			sb.WriteString(decoded)
			return end
		}
	}
	if codepoint < 0 {
		sb.WriteByte('&')
		return offset + 1
	}
	if 0x80 <= codepoint && codepoint <= 0x9f {
		// Browsers read a numeric reference in the C1 range as a Windows-1252
		// byte, so "&#x85;" is U+2026 HORIZONTAL ELLIPSIS and not the NEL
		// control.  The five bytes that Windows-1252 leaves undefined keep
		// their C1 meaning and are stripped later like any other control.
		// https://html.spec.whatwg.org/multipage/parsing.html#numeric-character-reference-end-state
		sb.WriteRune(windows1252C1[codepoint-0x80])
		return tail
	}
	appendCodePoint(sb, codepoint)
	return tail
}

// longestEntityMatch finds the longest named character reference that starts
// just after the ampersand at offset in html and ends before limit.  With
// ignoreCase it folds the name's ASCII upper-case letters, as HTML does for
// the references whose name is all upper-case.  It returns the text the
// reference stands for and the offset just past its name.
func longestEntityMatch(html string, offset, limit int, inAttribute, ignoreCase bool) (string, int, bool) {
	decoded, tail, found := "", 0, false
	start := offset + 1
	for i := start; i < limit; i++ {
		name := html[start : i+1]
		if ignoreCase {
			name = lowerCase(name)
		}
		if !entityNamePrefixes[name] {
			break
		}
		if text, ok := entityNames[name]; ok && mayComplete(html, inAttribute, i, limit) {
			decoded, tail, found = text, i+1, true
		}
	}
	return decoded, tail, found
}

// appendCodePoint appends the code point to sb.
func appendCodePoint(sb *strings.Builder, codepoint int) {
	if 0xd800 <= codepoint && codepoint <= 0xdfff {
		// No Go string holds a surrogate, so write the three-byte form that
		// decodeRuneAllowSurrogate reads back.  Stripping banned characters
		// drops it unless the next reference completes a surrogate pair.
		sb.WriteByte(byte(0xe0 | codepoint>>12))
		sb.WriteByte(byte(0x80 | (codepoint>>6)&0x3f))
		sb.WriteByte(byte(0x80 | codepoint&0x3f))
		return
	}
	sb.WriteRune(rune(codepoint))
}

func isHtmlIDContinueChar(ch byte) bool {
	chLower := ch | 32
	return ('0' <= ch && ch <= '9') || ('a' <= chLower && chLower <= 'z') || ch == '-'
}

// mayComplete reports whether the character at i in html may complete a named
// character reference.
func mayComplete(html string, inAttribute bool, i, limit int) bool {
	if inAttribute && html[i] != ';' && i+1 < limit {
		// See if the next character blocks treating this as a full match.
		// This avoids problems like "&para" being treated as a decoding in
		//     <a href="?foo&param=1">
		if continuesCharacterReferenceName(html[i+1]) {
			return false
		}
	}
	return true
}

// continuesCharacterReferenceName reports whether ch could continue the name
// of a character reference.
//
// See https://github.com/OWASP/java-html-sanitizer/issues/254#issuecomment-1080864368
func continuesCharacterReferenceName(ch byte) bool {
	chLower := ch | 32
	return ('0' <= ch && ch <= '9') || ('a' <= chLower && chLower <= 'z') || ch == '='
}
