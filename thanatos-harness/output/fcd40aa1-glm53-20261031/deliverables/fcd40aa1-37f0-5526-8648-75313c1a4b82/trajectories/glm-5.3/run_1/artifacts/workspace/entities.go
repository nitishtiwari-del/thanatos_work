package sanitizer

import "unicode/utf16"

// Utilities for decoding HTML entities, e.g., "&amp;".

// entityTrie maps each named character reference to the UTF-16 code units of
// the text it references, which is the shape decoding appends to its output.
var entityTrie = func() *trie[[]uint16] {
	values := make(map[string][]uint16, len(entityValues))
	for name, value := range entityValues {
		values[name] = utf16.Encode([]rune(value))
	}
	return newTrie(values)
}()

// appendDecodedEntity decodes any HTML entity at the given location in html
// and appends it to dst.  This handles both named and numeric entities.
//
// offset is the position of the sequence to decode in html, and limit the
// last position that could be part of it.  inAttribute says whether html is
// the content of an attribute value.  It returns the offset after the end of
// the decoded sequence in html.
func appendDecodedEntity(html []uint16, offset, limit int, inAttribute bool, dst *[]uint16) int {
	ch := html[offset]
	if '&' != ch {
		*dst = append(*dst, ch)
		return offset + 1
	}

	if offset+2 >= limit {
		*dst = append(*dst, '&')
		return offset + 1
	}
	// Cap limit to limit the amount of time spent processing inputs like
	// &a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a&a
	if limit > offset+1+longestEntityName {
		limit = offset + 1 + longestEntityName
	}

	// Now we know where the entity ends, and that there is at least one
	// character in the entity name.
	ch1 := html[offset+1]
	ch2 := html[offset+2]
	var codepoint int32 = -1
	tail := limit
	if '#' == ch1 {
		// numeric entity
		if 'x' == ch2 || 'X' == ch2 {
			if limit == offset+3 { // No digits
				*dst = append(*dst, '&')
				return offset + 1
			}
			codepoint = 0
			// hex literal
		digloop:
			for i := offset + 3; i < limit; i++ {
				digit := html[i]
				if !isHTMLIDContinueChar(digit) {
					if i == offset+3 {
						codepoint = -1
					}
					if digit == ';' {
						i++
					}
					tail = i
					break
				}
				switch digit & 0xfff8 {
				case 0x30, 0x38: // ASCII 48-57 are '0'-'9'
					decDig := digit & 0xf
					if decDig < 10 {
						codepoint = codepoint<<4 | int32(decDig)
					} else {
						codepoint = -1
						break digloop
					}
				// ASCII 65-70 and 97-102 are 'A'-'Z' and 'a'-'z'
				case 0x40, 0x60:
					hexDig := digit & 0x7
					if hexDig != 0 && hexDig < 7 {
						codepoint = codepoint<<4 | int32(hexDig+9)
					} else {
						codepoint = -1
						break digloop
					}
				default:
					codepoint = -1
					break digloop
				}
			}
			if codepoint > 0x10FFFF {
				codepoint = 0xfffd // Unknown.
			}
		} else {
			codepoint = 0
			// decimal literal
		digloop2:
			for i := offset + 2; i < limit; i++ {
				digit := html[i]
				if !isHTMLIDContinueChar(digit) {
					if i == offset+2 {
						codepoint = -1
					}
					if digit == ';' {
						i++
					}
					tail = i
					break
				}
				switch digit & 0xfff8 {
				case 0x30, 0x38: // ASCII 48-57 are '0'-'9'
					decDig := digit - '0'
					if decDig < 10 {
						codepoint = codepoint*10 + int32(decDig)
					} else {
						codepoint = -1
						break digloop2
					}
				default:
					codepoint = -1
					break digloop2
				}
			}
			if codepoint > 0x10FFFF {
				codepoint = 0xfffd // Unknown.
			}
		}
	} else {
		var longestDecode *trie[[]uint16]
		t := entityTrie
		for i := offset + 1; i < limit; i++ {
			nameChar := html[i]
			t = t.lookupChar(rune(nameChar))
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
				nameChar := html[i]
				if 'Z' >= nameChar && nameChar >= 'A' {
					nameChar |= 32
				}
				t = t.lookupChar(rune(nameChar))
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
			*dst = append(*dst, longestDecode.getValue()...)
			return tail
		}
	}
	if codepoint < 0 {
		*dst = append(*dst, '&')
		return offset + 1
	}
	if 0x80 <= codepoint && codepoint <= 0x9f {
		// Browsers read a numeric reference in the C1 range as a Windows-1252
		// byte, so "&#x85;" is U+2026 HORIZONTAL ELLIPSIS and not the NEL
		// control.  The five bytes that Windows-1252 leaves undefined keep
		// their C1 meaning and are stripped later like any other control.
		// https://html.spec.whatwg.org/multipage/parsing.html#numeric-character-reference-end-state
		codepoint = int32(windows1252C1[codepoint-0x80])
	}
	*dst = append(*dst, utf16.Encode([]rune{rune(codepoint)})...)
	return tail
}

// windows1252C1 maps the byte values 0x80..0x9F to the characters that
// Windows-1252 assigns them, as the HTML numeric character reference end
// state does.  Bytes that Windows-1252 leaves undefined map to themselves.
var windows1252C1 = [32]uint16{
	0x20ac, 0x0081, 0x201a, 0x0192, 0x201e, 0x2026, 0x2020, 0x2021,
	0x02c6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008d, 0x017d, 0x008f,
	0x0090, 0x2018, 0x2019, 0x201c, 0x201d, 0x2022, 0x2013, 0x2014,
	0x02dc, 0x2122, 0x0161, 0x203a, 0x0153, 0x009d, 0x017e, 0x0178,
}

func isHTMLIDContinueChar(ch uint16) bool {
	chLower := ch | 32
	return ('0' <= ch && ch <= '9') ||
		('a' <= chLower && chLower <= 'z') ||
		('-' == ch)
}

// mayComplete reports whether the character at i in html may complete a named
// character reference.
func mayComplete(html []uint16, inAttribute bool, i, limit int) bool {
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

// continuesCharacterReferenceName reports whether ch could be part of a named
// character reference, so that "&param" is not read as "&para;".
//
// See https://github.com/OWASP/java-html-sanitizer/issues/254#issuecomment-1080864368
func continuesCharacterReferenceName(ch uint16) bool {
	chLower := ch | 32
	return ('0' <= ch && ch <= '9') ||
		('a' <= chLower && chLower <= 'z') ||
		(ch == '=')
}
