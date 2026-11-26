package twig

import (
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// jsWhitespaceChars is the set of characters String.prototype.trim removes:
// the WhiteSpace and LineTerminator productions.
const jsWhitespaceChars = "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

func trimJSWhitespace(s string) string {
	return strings.Trim(s, jsWhitespaceChars)
}

func trimJSWhitespaceRight(s string) string {
	return strings.TrimRight(s, jsWhitespaceChars)
}

func trimJSWhitespaceLeft(s string) string {
	return strings.TrimLeft(s, jsWhitespaceChars)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// decodeWTF8 decodes one code point, accepting the surrogate code points that
// utf16Encode may have produced.
func decodeWTF8(s string, i int) (rune, int) {
	c := s[i]
	if c < utf8.RuneSelf {
		return rune(c), 1
	}
	if c == 0xED && i+2 < len(s) && s[i+1] >= 0xA0 && s[i+1] <= 0xBF && s[i+2] >= 0x80 && s[i+2] <= 0xBF {
		r := rune(c&0x0F)<<12 | rune(s[i+1]&0x3F)<<6 | rune(s[i+2]&0x3F)
		return r, 3
	}
	return utf8.DecodeRuneInString(s[i:])
}

// appendWTF8 appends a code point, encoding surrogates in three bytes.
func appendWTF8(dst []byte, r rune) []byte {
	if r >= 0xD800 && r <= 0xDFFF {
		return append(dst,
			byte(0xE0|r>>12),
			byte(0x80|(r>>6)&0x3F),
			byte(0x80|r&0x3F))
	}
	return utf8.AppendRune(dst, r)
}

// utf16Len returns the length of s in UTF-16 code units.
func utf16Len(s string) int {
	if isASCII(s) {
		return len(s)
	}
	n := 0
	for i := 0; i < len(s); {
		r, size := decodeWTF8(s, i)
		i += size
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// toUTF16 converts s into UTF-16 code units.
func toUTF16(s string) []uint16 {
	out := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		r, size := decodeWTF8(s, i)
		i += size
		if r > 0xFFFF {
			r1, r2 := utf16.EncodeRune(r)
			out = append(out, uint16(r1), uint16(r2))
		} else {
			out = append(out, uint16(r))
		}
	}
	return out
}

// fromUTF16 converts UTF-16 code units back into a string, keeping lone
// surrogates.
func fromUTF16(units []uint16) string {
	out := make([]byte, 0, len(units))
	for i := 0; i < len(units); i++ {
		u := units[i]
		if u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
			out = utf8.AppendRune(out, utf16.DecodeRune(rune(u), rune(units[i+1])))
			i++
			continue
		}
		out = appendWTF8(out, rune(u))
	}
	return string(out)
}

// utf16Slice returns the code units [start, end) of s.
func utf16Slice(s string, start, end int) string {
	if isASCII(s) {
		if start < 0 {
			start = 0
		}
		if end > len(s) {
			end = len(s)
		}
		if start >= end {
			return ""
		}
		return s[start:end]
	}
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

// utf16CharAt returns the code unit at index i as a string.
func utf16CharAt(s string, i int) string {
	return utf16Slice(s, i, i+1)
}

// utf16CodeUnitAt returns the code unit at index i, or -1 when out of range.
func utf16CodeUnitAt(s string, i int) int {
	if isASCII(s) {
		if i < 0 || i >= len(s) {
			return -1
		}
		return int(s[i])
	}
	units := toUTF16(s)
	if i < 0 || i >= len(units) {
		return -1
	}
	return int(units[i])
}

// compareUTF16 compares two strings by UTF-16 code unit, as JavaScript does.
func compareUTF16(a, b string) int {
	if isASCII(a) && isASCII(b) {
		return strings.Compare(a, b)
	}
	ua, ub := toUTF16(a), toUTF16(b)
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			if ua[i] < ub[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(ua) < len(ub):
		return -1
	case len(ua) > len(ub):
		return 1
	}
	return 0
}

// toWellFormed replaces lone surrogates with U+FFFD, like
// String.prototype.toWellFormed.
func toWellFormed(s string) string {
	if isASCII(s) {
		return s
	}
	var b strings.Builder
	changed := false
	for i := 0; i < len(s); {
		r, size := decodeWTF8(s, i)
		if r >= 0xD800 && r <= 0xDFFF {
			if !changed {
				b.WriteString(s[:i])
				changed = true
			}
			b.WriteRune(0xFFFD)
		} else if changed {
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	if !changed {
		return s
	}
	return b.String()
}

// specialUpper holds the code points whose full uppercase mapping is not a
// single code point.
var specialUpper = map[rune][]rune{
	0x00df: {0x0053, 0x0053}, 0x0149: {0x02bc, 0x004e}, 0x01f0: {0x004a, 0x030c},
	0x0390: {0x0399, 0x0308, 0x0301}, 0x03b0: {0x03a5, 0x0308, 0x0301},
	0x0587: {0x0535, 0x0552}, 0x1e96: {0x0048, 0x0331}, 0x1e97: {0x0054, 0x0308},
	0x1e98: {0x0057, 0x030a}, 0x1e99: {0x0059, 0x030a}, 0x1e9a: {0x0041, 0x02be},
	0x1f50: {0x03a5, 0x0313}, 0x1f52: {0x03a5, 0x0313, 0x0300},
	0x1f54: {0x03a5, 0x0313, 0x0301}, 0x1f56: {0x03a5, 0x0313, 0x0342},
	0x1f80: {0x1f08, 0x0399}, 0x1f81: {0x1f09, 0x0399}, 0x1f82: {0x1f0a, 0x0399},
	0x1f83: {0x1f0b, 0x0399}, 0x1f84: {0x1f0c, 0x0399}, 0x1f85: {0x1f0d, 0x0399},
	0x1f86: {0x1f0e, 0x0399}, 0x1f87: {0x1f0f, 0x0399}, 0x1f88: {0x1f08, 0x0399},
	0x1f89: {0x1f09, 0x0399}, 0x1f8a: {0x1f0a, 0x0399}, 0x1f8b: {0x1f0b, 0x0399},
	0x1f8c: {0x1f0c, 0x0399}, 0x1f8d: {0x1f0d, 0x0399}, 0x1f8e: {0x1f0e, 0x0399},
	0x1f8f: {0x1f0f, 0x0399}, 0x1f90: {0x1f28, 0x0399}, 0x1f91: {0x1f29, 0x0399},
	0x1f92: {0x1f2a, 0x0399}, 0x1f93: {0x1f2b, 0x0399}, 0x1f94: {0x1f2c, 0x0399},
	0x1f95: {0x1f2d, 0x0399}, 0x1f96: {0x1f2e, 0x0399}, 0x1f97: {0x1f2f, 0x0399},
	0x1f98: {0x1f28, 0x0399}, 0x1f99: {0x1f29, 0x0399}, 0x1f9a: {0x1f2a, 0x0399},
	0x1f9b: {0x1f2b, 0x0399}, 0x1f9c: {0x1f2c, 0x0399}, 0x1f9d: {0x1f2d, 0x0399},
	0x1f9e: {0x1f2e, 0x0399}, 0x1f9f: {0x1f2f, 0x0399}, 0x1fa0: {0x1f68, 0x0399},
	0x1fa1: {0x1f69, 0x0399}, 0x1fa2: {0x1f6a, 0x0399}, 0x1fa3: {0x1f6b, 0x0399},
	0x1fa4: {0x1f6c, 0x0399}, 0x1fa5: {0x1f6d, 0x0399}, 0x1fa6: {0x1f6e, 0x0399},
	0x1fa7: {0x1f6f, 0x0399}, 0x1fa8: {0x1f68, 0x0399}, 0x1fa9: {0x1f69, 0x0399},
	0x1faa: {0x1f6a, 0x0399}, 0x1fab: {0x1f6b, 0x0399}, 0x1fac: {0x1f6c, 0x0399},
	0x1fad: {0x1f6d, 0x0399}, 0x1fae: {0x1f6e, 0x0399}, 0x1faf: {0x1f6f, 0x0399},
	0x1fb2: {0x1fba, 0x0399}, 0x1fb3: {0x0391, 0x0399}, 0x1fb4: {0x0386, 0x0399},
	0x1fb6: {0x0391, 0x0342}, 0x1fb7: {0x0391, 0x0342, 0x0399},
	0x1fbc: {0x0391, 0x0399}, 0x1fc2: {0x1fca, 0x0399}, 0x1fc3: {0x0397, 0x0399},
	0x1fc4: {0x0389, 0x0399}, 0x1fc6: {0x0397, 0x0342},
	0x1fc7: {0x0397, 0x0342, 0x0399}, 0x1fcc: {0x0397, 0x0399},
	0x1fd2: {0x0399, 0x0308, 0x0300}, 0x1fd3: {0x0399, 0x0308, 0x0301},
	0x1fd6: {0x0399, 0x0342}, 0x1fd7: {0x0399, 0x0308, 0x0342},
	0x1fe2: {0x03a5, 0x0308, 0x0300}, 0x1fe3: {0x03a5, 0x0308, 0x0301},
	0x1fe4: {0x03a1, 0x0313}, 0x1fe6: {0x03a5, 0x0342},
	0x1fe7: {0x03a5, 0x0308, 0x0342}, 0x1ff2: {0x1ffa, 0x0399},
	0x1ff3: {0x03a9, 0x0399}, 0x1ff4: {0x038f, 0x0399},
	0x1ff6: {0x03a9, 0x0342}, 0x1ff7: {0x03a9, 0x0342, 0x0399},
	0x1ffc: {0x03a9, 0x0399}, 0xfb00: {0x0046, 0x0046}, 0xfb01: {0x0046, 0x0049},
	0xfb02: {0x0046, 0x004c}, 0xfb03: {0x0046, 0x0046, 0x0049},
	0xfb04: {0x0046, 0x0046, 0x004c}, 0xfb05: {0x0053, 0x0054},
	0xfb06: {0x0053, 0x0054}, 0xfb13: {0x0544, 0x0546}, 0xfb14: {0x0544, 0x0535},
	0xfb15: {0x0544, 0x053b}, 0xfb16: {0x054e, 0x0546}, 0xfb17: {0x0544, 0x053d},
}

// specialLower holds the code points whose full lowercase mapping is not a
// single code point.
var specialLower = map[rune][]rune{
	0x0130: {0x0069, 0x0307},
}

// jsToUpperCase implements String.prototype.toUpperCase.
func jsToUpperCase(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		r, size := decodeWTF8(s, i)
		i += size
		if mapped, ok := specialUpper[r]; ok {
			for _, m := range mapped {
				out = appendWTF8(out, m)
			}
			continue
		}
		out = appendWTF8(out, unicode.ToUpper(r))
	}
	return string(out)
}

// jsToLowerCase implements String.prototype.toLowerCase, including the
// Final_Sigma context rule.
func jsToLowerCase(s string) string {
	runes := make([]rune, 0, len(s))
	for i := 0; i < len(s); {
		r, size := decodeWTF8(s, i)
		i += size
		runes = append(runes, r)
	}
	out := make([]byte, 0, len(s))
	for i, r := range runes {
		if mapped, ok := specialLower[r]; ok {
			for _, m := range mapped {
				out = appendWTF8(out, m)
			}
			continue
		}
		if r == 0x03a3 && finalSigma(runes, i) {
			out = appendWTF8(out, 0x03c2)
			continue
		}
		out = appendWTF8(out, unicode.ToLower(r))
	}
	return string(out)
}

// finalSigma reports whether the sigma at index i is in final position: it is
// preceded by a cased character and not followed by one, ignoring
// case-ignorable characters.
func finalSigma(runes []rune, i int) bool {
	before := false
	for j := i - 1; j >= 0; j-- {
		if isCaseIgnorable(runes[j]) {
			continue
		}
		before = isCased(runes[j])
		break
	}
	if !before {
		return false
	}
	for j := i + 1; j < len(runes); j++ {
		if isCaseIgnorable(runes[j]) {
			continue
		}
		return !isCased(runes[j])
	}
	return true
}

func isCased(r rune) bool {
	return unicode.Is(unicode.Lu, r) || unicode.Is(unicode.Ll, r) ||
		unicode.Is(unicode.Lt, r) ||
		unicode.Is(unicode.Other_Lowercase, r) || unicode.Is(unicode.Other_Uppercase, r)
}

func isCaseIgnorable(r rune) bool {
	switch r {
	case '\'', '.', ':', '^', '`', 0x00a8, 0x00ad, 0x00af, 0x00b4, 0x00b7, 0x00b8,
		0x0387, 0x05f4, 0x2018, 0x2019, 0x2024, 0x2027, 0xfe13, 0xfe52, 0xfe55,
		0xff07, 0xff0e, 0xff1a:
		return true
	}
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) ||
		unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Lm, r) ||
		unicode.Is(unicode.Sk, r)
}

// jsIsSpace reports whether the code unit matches the regular expression \s.
func jsIsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00a0, 0x1680, 0x2028, 0x2029,
		0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}
