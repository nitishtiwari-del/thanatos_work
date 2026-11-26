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
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

import "unicode/utf8"

// entityTrie maps entity names to strings of referenced code points.
//
// The original builds its trie once, lazily; the Go port builds it at package
// initialization from the same table.
var entityTrie = buildEntityTrie()

func buildEntityTrie() *trie[string] {
	m := make(map[string]string, len(entityPairs)/2)
	for i := 0; i+1 < len(entityPairs); i += 2 {
		m[entityPairs[i]] = entityPairs[i+1]
	}
	return newTrie(m)
}

// appendDecodedEntity decodes any HTML entity at the given location and
// appends it to a string builder.  This handles both named and numeric entities.
//
// html is the HTML text, offset the position of the sequence to decode in it
// and limit the last position that could be part of the sequence to decode.
// inAttribute reports whether html is in an attribute value.
//
// It returns the offset after the end of the decoded sequence in html.
func appendDecodedEntity(html string, offset, limit int, inAttribute bool, sb []rune) ([]rune, int) {
	ch := charAt(html, offset)
	if '&' != ch {
		sb = append(sb, ch)
		return sb, offset + utf8.RuneLen(ch)
	}

	if offset+2 >= limit {
		sb = append(sb, '&')
		return sb, offset + 1
	}
	// Cap limit to limit the amount of time spent processing inputs like
	// &a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a
	limit = min(limit, offset+(1+longestEntityName))

	// Now we know where the entity ends, and that there is at least one
	// character in the entity name
	ch1 := charAt(html, offset+1)
	ch2 := charAt(html, offset+2)
	codepoint := -1
	tail := limit
	if '#' == ch1 {
		// numeric entity
		if 'x' == ch2 || 'X' == ch2 {
			if limit == offset+3 { // No digits
				sb = append(sb, '&')
				return sb, offset + 1
			}
			codepoint = 0
			// hex literal
		digloop:
			for i, digit := range html[offset+3 : limit] {
				if !isHtmlIdContinueChar(digit) {
					if i == 0 {
						codepoint = -1
					}
					if digit == ';' {
						i++
					}
					tail = offset + 3 + i
					break
				}
				switch digit & 0xfff8 {
				case 0x30, 0x38: // ASCII 48-57 are '0'-'9'
					decDig := digit & 0xf
					if decDig < 10 {
						codepoint = (codepoint << 4) | int(decDig)
					} else {
						codepoint = -1
						break digloop
					}
				// ASCII 65-70 and 97-102 are 'A'-'Z' && 'a'-'z'
				case 0x40, 0x60:
					hexDig := digit & 0x7
					if hexDig != 0 && hexDig < 7 {
						codepoint = (codepoint << 4) | (int(hexDig) + 9)
					} else {
						codepoint = -1
						break digloop
					}
				default:
					codepoint = -1
					break digloop
				}
			}
			if codepoint > utf8.MaxRune {
				codepoint = 0xfffd // Unknown.
			}
		} else {
			codepoint = 0
			// decimal literal
		digloop2:
			for i, digit := range html[offset+2 : limit] {
				if !isHtmlIdContinueChar(digit) {
					if i == 0 {
						codepoint = -1
					}
					if digit == ';' {
						i++
					}
					tail = offset + 2 + i
					break
				}
				switch digit & 0xfff8 {
				case 0x30, 0x38: // ASCII 48-57 are '0'-'9'
					decDig := digit - '0'
					if decDig >= 0 && decDig < 10 {
						codepoint = (codepoint * 10) + int(decDig)
					} else {
						codepoint = -1
						break digloop2
					}
				default:
					codepoint = -1
					break digloop2
				}
			}
			if codepoint > utf8.MaxRune {
				codepoint = 0xfffd // Unknown.
			}
		}
	} else {
		var longestDecode *trie[string]
		t := entityTrie
		for i, nameChar := range html[offset+1 : limit] {
			t = t.lookupRune(nameChar)
			if t == nil {
				break
			}
			if t.isTerminal() && mayComplete(html, inAttribute, offset+1+i, limit) {
				longestDecode = t
				tail = offset + 1 + i + utf8.RuneLen(nameChar)
			}
		}
		// Try again, case insensitively.
		if longestDecode == nil {
			t = entityTrie
			for i, nameChar := range html[offset+1 : limit] {
				if 'Z' >= nameChar && nameChar >= 'A' {
					nameChar |= 32
				}
				t = t.lookupRune(nameChar)
				if t == nil {
					break
				}
				if t.isTerminal() && mayComplete(html, inAttribute, offset+1+i, limit) {
					longestDecode = t
					tail = offset + 1 + i + utf8.RuneLen(nameChar)
				}
			}
		}
		if longestDecode != nil {
			sb = append(sb, []rune(longestDecode.terminalValue())...)
			return sb, tail
		}
	}
	if codepoint < 0 {
		sb = append(sb, '&')
		return sb, offset + 1
	}
	if 0x80 <= codepoint && codepoint <= 0x9f {
		// Browsers read a numeric reference in the C1 range as a Windows-1252
		// byte, so "&#x85;" is U+2026 HORIZONTAL ELLIPSIS and not the NEL
		// control.  The five bytes that Windows-1252 leaves undefined keep
		// their C1 meaning and are stripped later like any other control.
		// https://html.spec.whatwg.org/multipage/parsing.html#numeric-character-reference-end-state
		codepoint = int(windows1252C1[codepoint-0x80])
	}
	sb = append(sb, rune(codepoint))
	return sb, tail
}

// windows1252C1 maps the byte values 0x80..0x9F to the characters that
// Windows-1252 assigns them, as the HTML numeric character reference end state
// does.  Bytes that Windows-1252 leaves undefined map to themselves.
var windows1252C1 = [...]rune{
	'€', '', '‚', 'ƒ', '„', '…', '†', '‡',
	'ˆ', '‰', 'Š', '‹', 'Œ', '', 'Ž', '',
	'', '‘', '’', '“', '”', '•', '–', '—',
	'˜', '™', 'š', '›', 'œ', '', 'ž', 'Ÿ',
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
	if inAttribute && charAt(html, i) != ';' && i+1 < limit {
		// See if the next character blocks treating this as a full match.
		// This avoids problems like "&para" being treated as a decoding in
		//     <a href="?foo&param=1">
		if continuesCharacterReferenceName(charAt(html, i+1)) {
			return false
		}
	}
	return true
}

// continuesCharacterReferenceName reports whether a character could continue
// a character reference's name; see the comments in issue 254 of the original
// project.
func continuesCharacterReferenceName(ch rune) bool {
	chLower := ch | 32
	return ('0' <= ch && ch <= '9') ||
		('a' <= chLower && chLower <= 'z') ||
		(ch == '=')
}

// charAt returns the rune starting at byte index i in s.  The original reads
// UTF-16 code units; a surrogate pair is one rune here, which every comparison
// the port makes treats the same way.
func charAt(s string, i int) rune {
	r, _ := utf8.DecodeRuneInString(s[i:])
	return r
}
