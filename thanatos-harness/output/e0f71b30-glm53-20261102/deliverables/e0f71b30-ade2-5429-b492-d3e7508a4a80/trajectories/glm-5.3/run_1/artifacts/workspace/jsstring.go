package jsonata

import (
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// JSONata inherits JavaScript's string model: strings are sequences of UTF-16
// code units, and a few operations (notably $length and $substring) work in
// code points instead. Internally strings are held as UTF-8, with unpaired
// surrogate halves encoded in the WTF-8 form so that they round-trip. The
// helpers in this file give the two views of a string that the language
// needs.

// toUnits decodes a string into UTF-16 code units. Each element of the result
// is a code unit; a character outside the basic multilingual plane becomes a
// surrogate pair, and a lone surrogate (encoded as WTF-8) stays as it is.
func toUnits(s string) []rune {
	if s == "" {
		return nil
	}
	units := make([]rune, 0, len(s))
	for _, r := range codePoints(s) {
		if r < 0x10000 {
			units = append(units, r)
		} else {
			units = append(units, (r-0x10000)>>10|0xD800, (r-0x10000)&0x3FF|0xDC00)
		}
	}
	return units
}

// decodeWTF8 decodes one character from the start of the byte string,
// including the surrogate range that strict UTF-8 rejects. It returns the
// rune and its encoded size; the size is 0 for invalid input.
func decodeWTF8(b string) (rune, int) {
	if len(b) == 0 {
		return 0, 0
	}
	c := b[0]
	switch {
	case c < 0x80:
		return rune(c), 1
	case c < 0xC2:
		return 0, 0
	case c < 0xE0:
		if len(b) < 2 {
			return 0, 0
		}
		return rune(c&0x1F)<<6 | rune(b[1]&0x3F), 2
	case c < 0xF0:
		if len(b) < 3 {
			return 0, 0
		}
		return rune(c&0x0F)<<12 | rune(b[1]&0x3F)<<6 | rune(b[2]&0x3F), 3
	case c < 0xF8:
		if len(b) < 4 {
			return 0, 0
		}
		return rune(c&0x07)<<18 | rune(b[1]&0x3F)<<12 | rune(b[2]&0x3F)<<6 | rune(b[3]&0x3F), 4
	}
	return 0, 0
}

// encodeWTF8 encodes a rune, allowing surrogates.
func encodeWTF8(r rune) string {
	switch {
	case r < 0:
		return string(utf8.RuneError)
	case r <= 0x7F:
		return string([]byte{byte(r)})
	case r <= 0x7FF:
		return string([]byte{byte(0xC0 | r>>6), byte(0x80 | r&0x3F)})
	case r <= 0xFFFF:
		return string([]byte{byte(0xE0 | r>>12), byte(0x80 | (r>>6)&0x3F), byte(0x80 | r&0x3F)})
	case r <= 0x10FFFF:
		return string([]byte{byte(0xF0 | r>>18), byte(0x80 | (r>>12)&0x3F), byte(0x80 | (r>>6)&0x3F), byte(0x80 | r&0x3F)})
	}
	return string(utf8.RuneError)
}

// unitsToString converts code units back into a string, pairing surrogates.
func unitsToString(units []rune) string {
	var sb strings.Builder
	for i := 0; i < len(units); i++ {
		u := units[i]
		if utf16.IsSurrogate(rune(u)) {
			if i+1 < len(units) && utf16.IsSurrogate(units[i+1]) &&
				u < 0xDC00 && units[i+1] >= 0xDC00 {
				r := utf16.DecodeRune(rune(u), units[i+1])
				sb.WriteString(encodeWTF8(r))
				i++
				continue
			}
			// A lone surrogate; keep it in WTF-8 form.
			sb.WriteString(encodeWTF8(u))
			continue
		}
		sb.WriteString(encodeWTF8(u))
	}
	return sb.String()
}

// codePoints decodes a string into Unicode code points, as the for...of
// statement does in JavaScript. A lone surrogate counts as one code point.
func codePoints(s string) []rune {
	if s == "" {
		return nil
	}
	rs := make([]rune, 0, len(s))
	for i := 0; i < len(s); {
		r, size := decodeWTF8(s[i:])
		if size == 0 {
			rs = append(rs, utf8.RuneError)
			size = 1
		} else {
			rs = append(rs, r)
		}
		i += size
	}
	return rs
}

// pointsToString encodes code points back into a string.
func pointsToString(rs []rune) string {
	var sb strings.Builder
	for _, r := range rs {
		sb.WriteString(encodeWTF8(r))
	}
	return sb.String()
}

// jsLength returns the number of UTF-16 code units in a string.
func jsLength(s string) int {
	return len(toUnits(s))
}

// jsCharAt returns the code unit at the given index, or an empty string.
func jsCharAt(s string, i int) string {
	units := toUnits(s)
	if i < 0 || i >= len(units) {
		return ""
	}
	return unitsToString(units[i : i+1])
}

// jsSubstring returns the substring between the given code unit indices,
// following JavaScript's substring: out of range arguments are clamped and
// swapped.
func jsSubstring(s string, start, end int) string {
	n := jsLength(s)
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if start > n {
		start = n
	}
	if end > n {
		end = n
	}
	if start > end {
		start, end = end, start
	}
	units := toUnits(s)
	return unitsToString(units[start:end])
}

// jsStrSlice implements JavaScript's String.prototype.slice, which counts
// negative indexes from the end of the string.
func jsStrSlice(s string, start, end int) string {
	n := jsLength(s)
	if start < 0 {
		start = max(n+start, 0)
	}
	if end < 0 {
		end = n + end
	}
	start = min(start, n)
	end = min(max(end, 0), n)
	if start >= end {
		return ""
	}
	units := toUnits(s)
	return unitsToString(units[start:end])
}

// jsSubstr implements JavaScript's legacy substr(start, length), which is
// used by $substringBefore and $substringAfter.
func jsSubstr(s string, start int) string {
	n := jsLength(s)
	if start < 0 {
		start = max(n+start, 0)
	}
	if start > n {
		return ""
	}
	units := toUnits(s)
	return unitsToString(units[start:])
}

// jsIndexOf returns the index of the first occurrence of sub at or after
// from, measured in code units, or -1.
func jsIndexOf(s, sub string, from int) int {
	su, subu := toUnits(s), toUnits(sub)
	if from < 0 {
		from = 0
	}
	if len(subu) == 0 {
		if from > len(su) {
			return -1
		}
		return from
	}
	if len(subu) > len(su) {
		return -1
	}
	for i := from; i+len(subu) <= len(su); i++ {
		if matchUnits(su[i:], subu) {
			return i
		}
	}
	return -1
}

// matchUnits reports whether a begins with b.
func matchUnits(a, b []rune) bool {
	for i, u := range b {
		if i >= len(a) || a[i] != u {
			return false
		}
	}
	return true
}

// jsLastIndexOf returns the last index of sub in s, or -1.
func jsLastIndexOf(s, sub string) int {
	su, subu := toUnits(s), toUnits(sub)
	if len(subu) == 0 {
		return len(su)
	}
	for i := len(su) - len(subu); i >= 0; i-- {
		if matchUnits(su[i:], subu) {
			return i
		}
	}
	return -1
}

// itoa formats a non-negative integer.
func itoa(i int) string { return strconv.Itoa(i) }

// atoi parses a non-negative integer.
func atoi(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		n = n*10 + int(s[i]-'0')
		if n > 1<<30 {
			return 0, false
		}
	}
	return n, true
}
