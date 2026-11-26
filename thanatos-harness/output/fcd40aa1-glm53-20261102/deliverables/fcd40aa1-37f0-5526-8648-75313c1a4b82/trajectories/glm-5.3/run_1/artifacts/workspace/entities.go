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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

// Utilities for decoding HTML entities, e.g., &amp;.
package htmlsanitizer

import "sync"

// entityPair is one HTML entity name and the code points that it references.
type entityPair struct {
	name  string
	value string
}

var (
	entityTrie        *trie[string]
	longestEntityName int
	entityOnce        sync.Once
)

func initEntities() {
	entityOnce.Do(func() {
		entries := make([]trieEntry[string], 0, len(entityPairs))
		for _, p := range entityPairs {
			entries = append(entries, trieEntry[string]{key: p.name, value: p.value})
			if len(p.name) > longestEntityName {
				longestEntityName = len(p.name)
			}
		}
		entityTrie = newTrie(entries)
	})
}

// AppendDecodedEntity decodes any HTML entity at the given location and
// appends it to a string builder.  This handles both named and numeric
// entities.
//
// offset is the position of the sequence to decode in html and limit is the
// last position that could be part of the sequence to decode.  inAttribute
// tells whether html is in an attribute value.  The return value is the offset
// after the end of the decoded sequence in html.
func AppendDecodedEntity(html string, offset, limit int, inAttribute bool, sb *[]byte) int {
	return appendDecodedEntity(html, offset, limit, inAttribute, sb)
}

func appendDecodedEntity(html string, offset, limit int, inAttribute bool, sb *[]byte) int {
	initEntities()
	if '&' != html[offset] {
		*sb = appendRuneWtf8(*sb, rune(html[offset]))
		return offset + 1
	}

	if offset+2 >= limit {
		*sb = append(*sb, '&')
		return offset + 1
	}
	// Cap limit to limit the amount of time spent processing inputs like
	// &a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a
	if capped := offset + (1 + longestEntityName); limit > capped {
		limit = capped
	}

	// Now we know where the entity ends, and that there is at least one
	// character in the entity name
	ch1 := html[offset+1]
	ch2 := html[offset+2]
	codepoint := int32(-1)
	tail := limit
	if '#' == ch1 {
		// numeric entity
		if 'x' == ch2 || 'X' == ch2 {
			if limit == offset+3 { // No digits
				*sb = append(*sb, '&')
				return offset + 1
			}
			codepoint = 0
			// hex literal
		hexloop:
			for i := offset + 3; i < limit; i++ {
				digit := html[i]
				if !isHtmlIdContinueChar(rune(digit)) {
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
					decDig := digit & 0xf
					if decDig < 10 {
						codepoint = codepoint<<4 | int32(decDig)
					} else {
						codepoint = -1
						break hexloop
					}
				case 0x40, 0x60: // ASCII 65-70 and 97-102 are 'A'-'Z' && 'a'-'z'
					hexDig := digit & 0x7
					if hexDig != 0 && hexDig < 7 {
						codepoint = codepoint<<4 | int32(hexDig+9)
					} else {
						codepoint = -1
						break hexloop
					}
				default:
					codepoint = -1
					break hexloop
				}
			}
			if codepoint > 0x10FFFF {
				codepoint = 0xfffd // Unknown.
			}
		} else {
			codepoint = 0
			// decimal literal
		declloop:
			for i := offset + 2; i < limit; i++ {
				digit := html[i]
				if !isHtmlIdContinueChar(rune(digit)) {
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
					decDig := digit - '0'
					if decDig < 10 {
						codepoint = codepoint*10 + int32(decDig)
					} else {
						codepoint = -1
						break declloop
					}
				default:
					codepoint = -1
					break declloop
				}
			}
			if codepoint > 0x10FFFF {
				codepoint = 0xfffd // Unknown.
			}
		}
	} else {
		var longestDecode *trie[string]
		t := entityTrie
		for i := offset + 1; i < limit; i++ {
			nameChar := rune(html[i])
			t = t.lookup(nameChar)
			if t == nil {
				break
			}
			if t.isTerminal() && mayComplete(html, inAttribute, i, limit) {
				longestDecode = t
				tail = i + 1
			}
		}
		// Try again, case insensitively.
		if longestDecode == nil {
			t = entityTrie
			for i := offset + 1; i < limit; i++ {
				nameChar := rune(html[i])
				if 'Z' >= nameChar && nameChar >= 'A' {
					nameChar |= 32
				}
				t = t.lookup(nameChar)
				if t == nil {
					break
				}
				if t.isTerminal() && mayComplete(html, inAttribute, i, limit) {
					longestDecode = t
					tail = i + 1
				}
			}
		}
		if longestDecode != nil {
			*sb = append(*sb, longestDecode.getValue()...)
			return tail
		}
	}
	if codepoint < 0 {
		*sb = append(*sb, '&')
		return offset + 1
	}
	if 0x80 <= codepoint && codepoint <= 0x9f {
		// Browsers read a numeric reference in the C1 range as a Windows-1252
		// byte, so "&#x85;" is U+2026 HORIZONTAL ELLIPSIS and not the NEL
		// control.  The five bytes that Windows-1252 leaves undefined keep
		// their C1 meaning and are stripped later like any other control.
		// https://html.spec.whatwg.org/multipage/parsing.html#numeric-character-reference-end-state
		codepoint = windows1252C1[codepoint-0x80]
	}
	*sb = appendRuneWtf8(*sb, rune(codepoint))
	return tail
}

// windows1252C1 maps the byte values 0x80..0x9F to the characters that
// Windows-1252 assigns them, as the HTML numeric character reference end state
// does.  Bytes that Windows-1252 leaves undefined map to themselves.
var windows1252C1 = [...]rune{
	'\u20ac', '\u0081', '\u201a', '\u0192', '\u201e', '\u2026', '\u2020', '\u2021',
	'\u02c6', '\u2030', '\u0160', '\u2039', '\u0152', '\u008d', '\u017d', '\u008f',
	'\u0090', '\u2018', '\u2019', '\u201c', '\u201d', '\u2022', '\u2013', '\u2014',
	'\u02dc', '\u2122', '\u0161', '\u203a', '\u0153', '\u009d', '\u017e', '\u0178',
}

func isHtmlIdContinueChar(ch rune) bool {
	chLower := ch | 32
	return ('0' <= ch && ch <= '9') ||
		('a' <= chLower && chLower <= 'z') ||
		('-' == ch)
}

// mayComplete reports whether the character at i in html may complete a named
// character reference.
func mayComplete(html string, inAttribute bool, i, limit int) bool {
	if inAttribute && html[i] != ';' && i+1 < limit {
		// See if the next character blocks treating this as a full match.
		// This avoids problems like "&para" being treated as a decoding in
		//     <a href="?foo&param=1">
		if continuesCharacterReferenceName(rune(html[i+1])) {
			return false
		}
	}
	return true
}

// See https://github.com/OWASP/java-html-sanitizer/issues/254#issuecomment-1080864368
func continuesCharacterReferenceName(ch rune) bool {
	chLower := ch | 32
	return ('0' <= ch && ch <= '9') ||
		('a' <= chLower && chLower <= 'z') ||
		(ch == '=')
}
