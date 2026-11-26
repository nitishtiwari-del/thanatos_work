package jsonata

import (
	"strings"
	"unicode"
)

// JavaScript strings are sequences of UTF-16 code units, and JSONata's string
// functions are faithful to that model: some index by code unit while others
// (which the reference implementation feeds through a for...of loop) index by
// code point.  Internally strings are held as Go strings, extended to encode
// lone surrogates (WTF-8) so that every UTF-16 code unit sequence round trips.

// decodeRunes decodes a (possibly WTF-8) string into code points.  Encoded
// lone surrogates are returned as code points in the surrogate range so that
// they can be counted and re-encoded.
func decodeRunes(s string) []rune {
	out := make([]rune, 0, len(s))
	for i := 0; i < len(s); {
		c := s[i]
		var r rune
		var width int
		switch {
		case c < 0x80:
			r, width = rune(c), 1
		case c < 0xC0:
			// stray continuation byte; keep it as U+FFFD like the UTF-8 decoder
			r, width = unicode.ReplacementChar, 1
		case c < 0xE0:
			if i+1 < len(s) && s[i+1]&0xC0 == 0x80 {
				r = rune(c&0x1F)<<6 | rune(s[i+1]&0x3F)
				width = 2
			} else {
				r, width = unicode.ReplacementChar, 1
			}
		case c < 0xF0:
			if i+2 < len(s) && s[i+1]&0xC0 == 0x80 && s[i+2]&0xC0 == 0x80 {
				r = rune(c&0x0F)<<12 | rune(s[i+1]&0x3F)<<6 | rune(s[i+2]&0x3F)
				width = 3
			} else {
				r, width = unicode.ReplacementChar, 1
			}
		case c < 0xF8:
			if i+3 < len(s) && s[i+1]&0xC0 == 0x80 && s[i+2]&0xC0 == 0x80 && s[i+3]&0xC0 == 0x80 {
				r = rune(c&0x07)<<18 | rune(s[i+1]&0x3F)<<12 | rune(s[i+2]&0x3F)<<6 | rune(s[i+3]&0x3F)
				width = 4
			} else {
				r, width = unicode.ReplacementChar, 1
			}
		default:
			r, width = unicode.ReplacementChar, 1
		}
		if width == 1 && r == unicode.ReplacementChar && c >= 0x80 {
			// invalid: skip just the one bad byte
		}
		out = append(out, r)
		i += width
	}
	return out
}

// encodeRunes encodes code points, emitting lone surrogates as WTF-8.
func encodeRunes(rs []rune) string {
	var b strings.Builder
	b.Grow(len(rs))
	for _, r := range rs {
		switch {
		case r < 0x80:
			b.WriteByte(byte(r))
		case r < 0x800:
			b.WriteByte(byte(0xC0 | r>>6))
			b.WriteByte(byte(0x80 | r&0x3F))
		case r < 0x10000:
			b.WriteByte(byte(0xE0 | r>>12))
			b.WriteByte(byte(0x80 | (r>>6)&0x3F))
			b.WriteByte(byte(0x80 | r&0x3F))
		default:
			b.WriteByte(byte(0xF0 | r>>18))
			b.WriteByte(byte(0x80 | (r>>12)&0x3F))
			b.WriteByte(byte(0x80 | (r>>6)&0x3F))
			b.WriteByte(byte(0x80 | r&0x3F))
		}
	}
	return b.String()
}

// toUnits converts a string into its UTF-16 code units.
func toUnits(s string) []uint16 {
	rs := decodeRunes(s)
	units := make([]uint16, 0, len(rs)+len(rs)/10)
	for _, r := range rs {
		if r >= 0x10000 && r <= 0x10FFFF {
			r -= 0x10000
			units = append(units, uint16(0xD800+r>>10), uint16(0xDC00+r&0x3FF))
		} else {
			units = append(units, uint16(r))
		}
	}
	return units
}

// unitsToString converts UTF-16 code units into a (possibly WTF-8) string.
func unitsToString(units []uint16) string {
	var rs []rune
	for i := 0; i < len(units); {
		u := units[i]
		if u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
			rs = append(rs, 0x10000+(rune(u)-0xD800)<<10+(rune(units[i+1])-0xDC00))
			i += 2
			continue
		}
		rs = append(rs, rune(u))
		i++
	}
	return encodeRunes(rs)
}

// unitLength returns the length of s in UTF-16 code units.
func unitLength(s string) int {
	n := 0
	for _, r := range decodeRunes(s) {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// jsToUpperCase implements JavaScript's String.prototype.toUpperCase.
func jsToUpperCase(s string) string {
	rs := decodeRunes(s)
	out := make([]rune, 0, len(rs)+4)
	for _, r := range rs {
		if repl, ok := upperSpecials[r]; ok {
			out = append(out, repl...)
			continue
		}
		if m, ok := upperSimple[r]; ok {
			out = append(out, m)
			continue
		}
		out = append(out, unicode.ToUpper(r))
	}
	return encodeRunes(out)
}

// jsToLowerCase implements JavaScript's String.prototype.toLowerCase.
func jsToLowerCase(s string) string {
	rs := decodeRunes(s)
	out := make([]rune, 0, len(rs)+4)
	for _, r := range rs {
		if repl, ok := lowerSpecials[r]; ok {
			out = append(out, repl...)
			continue
		}
		if m, ok := lowerSimple[r]; ok {
			out = append(out, m)
			continue
		}
		out = append(out, unicode.ToLower(r))
	}
	return encodeRunes(out)
}
