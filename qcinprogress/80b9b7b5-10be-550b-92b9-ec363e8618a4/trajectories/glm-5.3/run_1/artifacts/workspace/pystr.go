package yaml

import (
	"strings"
	"unicode"
)

// decodePyString returns the code points of s. A Go string holds a Python str
// in UTF-8 with a lone surrogate in its three-byte form, which the decoder
// keeps as the surrogate code point the way a Python str does.
func decodePyString(s string) []rune {
	if len(s) == 0 {
		return nil
	}
	rs := make([]rune, 0, len(s))
	for i := 0; i < len(s); {
		c := s[i]
		if c < 0x80 {
			rs = append(rs, rune(c))
			i++
			continue
		}
		r, size := decodeWTF8(s[i:])
		rs = append(rs, r)
		i += size
	}
	return rs
}

// decodeWTF8 decodes one code point, accepting the three-byte form of a
// surrogate. Invalid input decodes as U+FFFD one byte at a time.
func decodeWTF8(b string) (rune, int) {
	c := b[0]
	if c < 0x80 {
		return rune(c), 1
	}
	var n int
	var r rune
	switch {
	case c&0xE0 == 0xC0:
		n, r = 2, rune(c&0x1F)
	case c&0xF0 == 0xE0:
		n, r = 3, rune(c&0x0F)
	case c&0xF8 == 0xF0:
		n, r = 4, rune(c&0x07)
	default:
		return 0xFFFD, 1
	}
	if len(b) < n {
		return 0xFFFD, 1
	}
	for k := 1; k < n; k++ {
		if b[k]&0xC0 != 0x80 {
			return 0xFFFD, 1
		}
		r = r<<6 | rune(b[k]&0x3F)
	}
	if r > 0x10FFFF {
		return 0xFFFD, 1
	}
	return r, n
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// pyRunes is text[start:end] the way Python slices: empty when the bounds
// cross, and clamped to the string.
func pyRunes(rs []rune, start, end int) []rune {
	if start < 0 {
		start = 0
	}
	if end > len(rs) {
		end = len(rs)
	}
	if start >= end {
		return nil
	}
	return rs[start:end]
}

// encodePyRunes encodes code points as UTF-8, keeping a lone surrogate in its
// three-byte form.
func encodePyRunes(rs []rune) string {
	if len(rs) == 0 {
		return ""
	}
	var b strings.Builder
	b.Grow(len(rs) * 2)
	for _, r := range rs {
		switch {
		case r < 0 || r > 0x10FFFF:
			b.WriteRune(0xFFFD)
		case r < 0x80:
			b.WriteByte(byte(r))
		case r < 0x800:
			b.WriteByte(byte(0xC0 | (r >> 6)))
			b.WriteByte(byte(0x80 | (r & 0x3F)))
		case r < 0x10000:
			b.WriteByte(byte(0xE0 | (r >> 12)))
			b.WriteByte(byte(0x80 | ((r >> 6) & 0x3F)))
			b.WriteByte(byte(0x80 | (r & 0x3F)))
		default:
			b.WriteByte(byte(0xF0 | (r >> 18)))
			b.WriteByte(byte(0x80 | ((r >> 12) & 0x3F)))
			b.WriteByte(byte(0x80 | ((r >> 6) & 0x3F)))
			b.WriteByte(byte(0x80 | (r & 0x3F)))
		}
	}
	return b.String()
}

// firstRune returns the first code point of s, 0 for an empty string.
func firstRune(s string) rune {
	if s == "" {
		return 0
	}
	r, _ := decodeWTF8(s)
	return r
}

// pyLen returns the number of code points of a Python str.
func pyLen(s string) int { return len(decodePyString(s)) }

// pyLower is str.lower().
func pyLower(s string) string {
	rs := decodePyString(s)
	for i, r := range rs {
		rs[i] = unicode.ToLower(r)
	}
	return encodePyRunes(rs)
}

// Code points assigned after Unicode 15.0.0, the revision CPython 3.12 uses;
// Go's tables are newer, so they are not printable the way repr() prints them.
var lateAssigned = [][2]rune{
	{0x11F00, 0x11F5F}, // Kawi (16.0.0)
	{0x13460, 0x143FA}, // Egyptian Hieroglyphs Extended-A (16.0.0)
	{0x1D2C0, 0x1D2DF}, // Kaktovik numerals (15.1.0)
	{0x1E4D0, 0x1E4FF}, // Nag Mundari (16.0.0)
	{0x2EBF0, 0x2EE5D}, // CJK Unified Ideographs Extension I (16.0.0)
	{0x31350, 0x323AF}, // CJK Unified Ideographs Extension H (15.1.0)
}

func isLateAssigned(r rune) bool {
	for _, ra := range lateAssigned {
		if r >= ra[0] && r <= ra[1] {
			return true
		}
	}
	return false
}

// pyIsPrintable reports whether repr() prints the code point as itself.
func pyIsPrintable(r rune) bool {
	if r >= 0x10000 && isLateAssigned(r) {
		return false
	}
	return unicode.IsPrint(r)
}
