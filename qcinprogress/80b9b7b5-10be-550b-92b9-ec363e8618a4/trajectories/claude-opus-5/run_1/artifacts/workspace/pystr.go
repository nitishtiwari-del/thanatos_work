package yaml

import (
	"strings"
	"unicode"
)

// A Python str is a sequence of code points, including unpaired surrogates.
// In Go such a string is held in UTF-8 with every surrogate kept in its
// three-byte form (the encoding CPython itself uses for its "surrogatepass"
// error handler).  pyRunes and pyString convert between that form and a slice
// of code points; all indexing, slicing and length in the port counts code
// points, as Python does.

const surrogateMin, surrogateMax = 0xD800, 0xDFFF

// pyRunes decodes s into its code points. A byte sequence that is not valid
// UTF-8 and not a surrogate form decodes to one U+FFFD per byte, which is what
// Go's own range loop over a string yields.
func pyRunes(s string) []rune {
	out := make([]rune, 0, len(s))
	for i := 0; i < len(s); {
		r, size := decodeRune(s[i:])
		out = append(out, r)
		i += size
	}
	return out
}

// decodeRune decodes the first code point of s, accepting the three-byte form
// of a surrogate.
func decodeRune(s string) (rune, int) {
	b0 := s[0]
	switch {
	case b0 < 0x80:
		return rune(b0), 1
	case b0 < 0xC2:
		return 0xFFFD, 1
	case b0 < 0xE0:
		if len(s) < 2 || !isCont(s[1]) {
			return 0xFFFD, 1
		}
		return rune(b0&0x1F)<<6 | rune(s[1]&0x3F), 2
	case b0 < 0xF0:
		if len(s) < 3 || !isCont(s[1]) || !isCont(s[2]) {
			return 0xFFFD, 1
		}
		r := rune(b0&0x0F)<<12 | rune(s[1]&0x3F)<<6 | rune(s[2]&0x3F)
		if r < 0x800 {
			return 0xFFFD, 1
		}
		return r, 3
	case b0 < 0xF5:
		if len(s) < 4 || !isCont(s[1]) || !isCont(s[2]) || !isCont(s[3]) {
			return 0xFFFD, 1
		}
		r := rune(b0&0x07)<<18 | rune(s[1]&0x3F)<<12 | rune(s[2]&0x3F)<<6 | rune(s[3]&0x3F)
		if r < 0x10000 || r > 0x10FFFF {
			return 0xFFFD, 1
		}
		return r, 4
	default:
		return 0xFFFD, 1
	}
}

func isCont(b byte) bool { return b&0xC0 == 0x80 }

// pyString encodes code points, surrogates included, into a Go string.
func pyString(rs []rune) string {
	var b strings.Builder
	b.Grow(len(rs))
	for _, r := range rs {
		appendRune(&b, r)
	}
	return b.String()
}

func appendRune(b *strings.Builder, r rune) {
	switch {
	case r < 0x80:
		b.WriteByte(byte(r))
	case r < 0x800:
		b.WriteByte(byte(0xC0 | r>>6))
		b.WriteByte(byte(0x80 | r&0x3F))
	case r < 0x10000:
		b.WriteByte(byte(0xE0 | r>>12))
		b.WriteByte(byte(0x80 | r>>6&0x3F))
		b.WriteByte(byte(0x80 | r&0x3F))
	default:
		b.WriteByte(byte(0xF0 | r>>18))
		b.WriteByte(byte(0x80 | r>>12&0x3F))
		b.WriteByte(byte(0x80 | r>>6&0x3F))
		b.WriteByte(byte(0x80 | r&0x3F))
	}
}

// pyLen is len(s) for a Python str.
func pyLen(s string) int {
	n := 0
	for i := 0; i < len(s); {
		_, size := decodeRune(s[i:])
		i += size
		n++
	}
	return n
}

// pyLower is str.lower(). The only unconditional multi-character lowering in
// Unicode's special casing is U+0130; every other code point uses the simple
// mapping, as CPython does.
func pyLower(s string) string {
	var b strings.Builder
	for _, r := range pyRunes(s) {
		if r == 0x0130 {
			b.WriteString("i\u0307")
			continue
		}
		appendRune(&b, unicode.ToLower(r))
	}
	return b.String()
}

// pyIsPrintable is Py_UNICODE_ISPRINTABLE: every code point outside the
// categories Cc, Cf, Cs, Co, Cn, Zl, Zp and Zs is printable, and so is the
// ASCII space. Go's unicode.IsPrint applies exactly that rule, but against a
// newer Unicode release than CPython 3.12's Unicode 15.0.0, so code points
// assigned after 15.0.0 are excluded here.
func pyIsPrintable(r rune) bool {
	if r == ' ' {
		return true
	}
	if !unicode.IsPrint(r) {
		return false
	}
	return !assignedAfterUnicode15(r)
}

// assignedAfterUnicode15 reports whether a code point was unassigned in
// Unicode 15.0.0 (the release CPython 3.12 carries) and assigned in a later
// one. The blocks listed are those added by Unicode 15.1, 16.0 and 17.0.
func assignedAfterUnicode15(r rune) bool {
	for _, rng := range postUnicode15Ranges {
		if r < rng[0] {
			return false
		}
		if r <= rng[1] {
			return true
		}
	}
	return false
}

// Ranges unassigned in Unicode 15.0.0, in ascending order.
var postUnicode15Ranges = [][2]rune{
	{0x0897, 0x0897},
	{0x105C0, 0x105F3},
	{0x10940, 0x1095F},
	{0x10D40, 0x10D8F},
	{0x10EC2, 0x10EC4},
	{0x11380, 0x113E2},
	{0x116D0, 0x116E3},
	{0x11BC0, 0x11BF9},
	{0x11DB0, 0x11DEF},
	{0x13460, 0x143FA},
	{0x16100, 0x1613F},
	{0x16D40, 0x16D79},
	{0x16EA0, 0x16EBF},
	{0x18CFF, 0x18CFF},
	{0x1CC00, 0x1CEB3},
	{0x1E5D0, 0x1E5FF},
	{0x1E6C0, 0x1E6FF},
	{0x1FA89, 0x1FA89},
	{0x1FA8F, 0x1FA8F},
	{0x1FABE, 0x1FABE},
	{0x1FAC6, 0x1FAC6},
	{0x1FADC, 0x1FADC},
	{0x1FAE9, 0x1FAE9},
	{0x1FBCB, 0x1FBEF},
	{0x2EBF0, 0x2EE5D},
	{0x323B0, 0x3347B},
}
