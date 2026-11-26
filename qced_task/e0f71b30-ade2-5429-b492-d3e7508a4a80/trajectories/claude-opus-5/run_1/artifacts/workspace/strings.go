package jsonata

import (
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// JSONata strings are sequences of UTF-16 code units, as they are in
// JavaScript: positions reported by the parser, by the regular expression
// engine and by the string functions count code units, while a few functions
// ($length and $substring) count code points. The helpers below convert
// between Go strings and those two views. An unpaired surrogate survives the
// round trip: it is held in the Go string as the three byte encoding of its
// code point.

// toUTF16 returns the UTF-16 code units of a string.
func toUTF16(s string) []uint16 {
	units := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		if cp, size, ok := decodeSurrogate(s[i:]); ok {
			units = append(units, uint16(cp))
			i += size
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			hi, lo := utf16.EncodeRune(r)
			units = append(units, uint16(hi), uint16(lo))
		} else {
			units = append(units, uint16(r))
		}
		i += size
	}
	return units
}

// fromUTF16 returns the string holding the given UTF-16 code units.
func fromUTF16(units []uint16) string {
	var sb strings.Builder
	for i := 0; i < len(units); i++ {
		unit := units[i]
		switch {
		case unit >= 0xd800 && unit <= 0xdbff && i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] <= 0xdfff:
			sb.WriteRune(utf16.DecodeRune(rune(unit), rune(units[i+1])))
			i++
		case unit >= 0xd800 && unit <= 0xdfff:
			sb.Write(encodeSurrogate(rune(unit)))
		default:
			sb.WriteRune(rune(unit))
		}
	}
	return sb.String()
}

// decodeSurrogate decodes a three byte sequence holding a surrogate code
// point, which Go's UTF-8 functions reject.
func decodeSurrogate(s string) (rune, int, bool) {
	if len(s) < 3 || s[0] != 0xed || s[1] < 0xa0 || s[1] > 0xbf || s[2] < 0x80 || s[2] > 0xbf {
		return 0, 0, false
	}
	cp := rune(s[0]&0x0f)<<12 | rune(s[1]&0x3f)<<6 | rune(s[2]&0x3f)
	return cp, 3, true
}

// encodeSurrogate encodes a surrogate code point in three bytes.
func encodeSurrogate(cp rune) []byte {
	return []byte{
		byte(0xe0 | (cp >> 12)),
		byte(0x80 | ((cp >> 6) & 0x3f)),
		byte(0x80 | (cp & 0x3f)),
	}
}

// codePoints splits a string into its code points, each as a string.
func codePoints(s string) []string {
	var points []string
	for i := 0; i < len(s); {
		if _, size, ok := decodeSurrogate(s[i:]); ok {
			points = append(points, s[i:i+size])
			i += size
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		points = append(points, s[i:i+size])
		i += size
	}
	return points
}

// utf16Length returns the number of UTF-16 code units in a string.
func utf16Length(s string) int {
	n := 0
	for i := 0; i < len(s); {
		if _, size, ok := decodeSurrogate(s[i:]); ok {
			n++
			i += size
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			n += 2
		} else {
			n++
		}
		i += size
	}
	return n
}

// utf16Substring returns the part of a string between two code unit offsets,
// as JavaScript's substring does for offsets that are already in range.
func utf16Substring(s string, start, end int) string {
	units := toUTF16(s)
	if start < 0 {
		start = 0
	}
	if end > len(units) {
		end = len(units)
	}
	if start >= end {
		return ""
	}
	return fromUTF16(units[start:end])
}

// specialUpperCase holds the characters whose upper case form is more than
// one character, which the simple case mapping of Go does not cover.
var specialUpperCase = map[rune]string{
	0x00df: "SS",                 // latin small letter sharp s
	0x0149: "\u02bcN",            // latin small letter n preceded by apostrophe
	0x01f0: "J\u030c",            // latin small letter j with caron
	0x1e96: "H\u0331",            // latin small letter h with line below
	0x1e97: "T\u0308",            // latin small letter t with diaeresis
	0x1e98: "W\u030a",            // latin small letter w with ring above
	0x1e99: "Y\u030a",            // latin small letter y with ring above
	0x1e9a: "A\u02be",            // latin small letter a with right half ring
	0x0390: "\u0399\u0308\u0301", // greek small letter iota with dialytika and tonos
	0x03b0: "\u03a5\u0308\u0301", // greek small letter upsilon with dialytika and tonos
	0x1f50: "\u03a5\u0313",       // greek small letter upsilon with psili
	0x1f52: "\u03a5\u0313\u0300",
	0x1f54: "\u03a5\u0313\u0301",
	0x1f56: "\u03a5\u0313\u0342",
	0xfb00: "FF",
	0xfb01: "FI",
	0xfb02: "FL",
	0xfb03: "FFI",
	0xfb04: "FFL",
	0xfb05: "ST",
	0xfb06: "ST",
	0xfb13: "\u0544\u0546",
	0xfb14: "\u0544\u0535",
	0xfb15: "\u0544\u053b",
	0xfb16: "\u054e\u0546",
	0xfb17: "\u0544\u053d",
}

// toUpperCase returns the upper case form of a string, as JavaScript's
// toUpperCase does, which includes the mappings that lengthen the string.
func toUpperCase(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if special, ok := specialUpperCase[r]; ok {
			sb.WriteString(special)
			continue
		}
		sb.WriteRune(unicode.ToUpper(r))
	}
	return sb.String()
}

// toLowerCase returns the lower case form of a string, as JavaScript's
// toLowerCase does, which writes a final sigma as the final form.
func toLowerCase(s string) string {
	runes := []rune(s)
	var sb strings.Builder
	for i, r := range runes {
		if r == 0x03a3 && isFinalSigma(runes, i) {
			sb.WriteRune(0x03c2)
			continue
		}
		sb.WriteRune(unicode.ToLower(r))
	}
	return sb.String()
}

// isFinalSigma reports whether a capital sigma at the given position is at
// the end of a word: preceded by a cased letter and not followed by one.
func isFinalSigma(runes []rune, index int) bool {
	before := false
	for i := index - 1; i >= 0; i-- {
		if isCaseIgnorable(runes[i]) {
			continue
		}
		before = isCased(runes[i])
		break
	}
	if !before {
		return false
	}
	for i := index + 1; i < len(runes); i++ {
		if isCaseIgnorable(runes[i]) {
			continue
		}
		return !isCased(runes[i])
	}
	return true
}

func isCased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
}

func isCaseIgnorable(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || unicode.Is(unicode.Cf, r) ||
		unicode.Is(unicode.Lm, r) || unicode.Is(unicode.Sk, r)
}

// utf16IndexOf returns the code unit offset of the first occurrence of
// substr in s at or after start, or -1.
func utf16IndexOf(s, substr string, start int) int {
	units := toUTF16(s)
	needle := toUTF16(substr)
	if start < 0 {
		start = 0
	}
	for i := start; i+len(needle) <= len(units); i++ {
		match := true
		for j := range needle {
			if units[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
