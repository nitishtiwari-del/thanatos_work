package nunjucks

import (
	"strings"
	"unicode/utf8"
)

// jsStrLen returns the length of a string in UTF-16 code units, which is what
// JavaScript reports as the length of a string.
func jsStrLen(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// decodeSurrogate combines a surrogate pair into its code point.
func decodeSurrogate(hi, lo uint16) rune {
	if hi >= 0xD800 && hi <= 0xDBFF && lo >= 0xDC00 && lo <= 0xDFFF {
		return rune(0x10000 + (int(hi)-0xD800)<<10 + (int(lo) - 0xDC00))
	}
	return 0xFFFD
}

// strUnits converts a string to its UTF-16 code units.
func strUnits(s string) []uint16 {
	units := make([]uint16, 0, len(s))
	for _, r := range s {
		if r > 0xFFFF {
			units = append(units, uint16(0xD800+(r>>10)-0x40), uint16(0xDC00+(r&0x3FF)))
		} else {
			units = append(units, uint16(r))
		}
	}
	return units
}

// unitsToStr converts UTF-16 code units to a Go string, replacing unpaired
// surrogates with the replacement character the way JavaScript output does.
func unitsToStr(units []uint16) string {
	var b strings.Builder
	for i := 0; i < len(units); i++ {
		u := units[i]
		switch {
		case u >= 0xD800 && u <= 0xDBFF:
			if i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
				r := decodeSurrogate(u, units[i+1])
				b.WriteRune(r)
				i++
				continue
			}
			b.WriteRune(0xFFFD)
		case u >= 0xDC00 && u <= 0xDFFF:
			b.WriteRune(0xFFFD)
		default:
			b.WriteRune(rune(u))
		}
	}
	return b.String()
}

// unitRunes decodes the UTF-16 code units of s, with unpaired surrogates
// replaced by the replacement character so that they behave like single units.
func unitRunes(s string) []rune {
	units := strUnits(s)
	rs := make([]rune, 0, len(units))
	for i := 0; i < len(units); i++ {
		u := units[i]
		switch {
		case u >= 0xD800 && u <= 0xDBFF:
			if i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
				rs = append(rs, decodeSurrogate(u, units[i+1]))
				i++
				continue
			}
			rs = append(rs, 0xFFFD)
		case u >= 0xDC00 && u <= 0xDFFF:
			rs = append(rs, 0xFFFD)
		default:
			rs = append(rs, rune(u))
		}
	}
	return rs
}

// strUnitAt returns the code unit at index i as a string. The second result
// reports whether the index is inside the string.
func strUnitAt(s string, i int) (string, bool) {
	units := strUnits(s)
	if i < 0 || i >= len(units) {
		return "", false
	}
	return unitsToStr(units[i : i+1]), true
}

// sliceByUnits slices a string by UTF-16 code unit indices, which is what
// JavaScript string slicing uses.
func sliceByUnits(s string, start, end int) string {
	units := strUnits(s)
	if start < 0 {
		start += len(units)
	}
	if end < 0 {
		end += len(units)
	}
	start = clampIndex(start, len(units))
	end = clampIndex(end, len(units))
	if start >= end {
		return ""
	}
	return unitsToStr(units[start:end])
}

// clampIndex clamps an index into [0, n].
func clampIndex(i, n int) int {
	if i < 0 {
		return 0
	}
	if i > n {
		return n
	}
	return i
}

// jsSubstr implements String.prototype.substr.
func jsSubstr(s string, start, length float64) string {
	units := strUnits(s)
	n := len(units)
	st := 0
	if !isNaNOrInf(start) {
		st = int(start)
		if st < 0 {
			st = maxInt(n+st, 0)
		}
	}
	ln := n
	if !isNaNOrInf(length) {
		ln = int(length)
		if ln < 0 {
			return ""
		}
	}
	if st > n {
		return ""
	}
	end := minInt(st+ln, n)
	if end < st {
		end = st
	}
	return unitsToStr(units[st:end])
}

func isNaNOrInf(f float64) bool {
	return f != f || f > 1e308 || f < -1e308
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// splitByUnits splits a string into single code units, like "abc".split("").
func splitByUnits(s string) []string {
	units := strUnits(s)
	out := make([]string, 0, len(units))
	for i := range units {
		out = append(out, unitsToStr(units[i:i+1]))
	}
	return out
}

// indexByUnits finds the code unit index of substr in s, or -1.
func indexByUnits(s, substr string, from int) int {
	if substr == "" {
		if from > jsStrLen(s) {
			return -1
		}
		return maxInt(from, 0)
	}
	units := strUnits(s)
	sub := strUnits(substr)
	from = maxInt(from, 0)
	for i := from; i+len(sub) <= len(units); i++ {
		if unitsEqual(units[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

func unitsEqual(a, b []uint16) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// lastIndexByUnits finds the last code unit index of substr in s, or -1.
func lastIndexByUnits(s, substr string, from int) int {
	units := strUnits(s)
	sub := strUnits(substr)
	n := len(units)
	if from > n {
		from = n
	}
	for i := from; i >= 0; i-- {
		if i+len(sub) <= n && unitsEqual(units[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

// charCodeAt returns the UTF-16 code unit at index i, or NaN.
func charCodeAt(s string, i int) (float64, bool) {
	units := strUnits(s)
	if i < 0 || i >= len(units) {
		return 0, false
	}
	return float64(units[i]), true
}

// fromCharCode builds a string from UTF-16 code units.
func fromCharCode(units []Value) string {
	var b strings.Builder
	for _, v := range units {
		n, _ := toNumber(v)
		u := int(n)
		if u < 0 || u > 0xFFFF {
			u &= 0xFFFF
		}
		b.WriteString(unitsToStr([]uint16{uint16(u)}))
	}
	return b.String()
}

// fromCodePoint builds a string from code points.
func fromCodePoint(vals []Value) (string, bool) {
	var b strings.Builder
	for _, v := range vals {
		n, _ := toNumber(v)
		if n < 0 || n > 0x10FFFF || n != float64(int(n)) {
			return "", false
		}
		b.WriteRune(rune(int(n)))
	}
	return b.String(), true
}

// jsTrim trims JavaScript whitespace from both ends of a string.
func jsTrim(s string) string {
	return trimJSUnicodeWhitespace(s)
}

// jsTrimStart trims JavaScript whitespace from the start of a string.
func jsTrimStart(s string) string {
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		if !isJSUnicodeSpace(r) {
			break
		}
		s = s[size:]
	}
	return s
}

// jsTrimEnd trims JavaScript whitespace from the end of a string.
func jsTrimEnd(s string) string {
	for len(s) > 0 {
		r, size := utf8.DecodeLastRuneInString(s)
		if !isJSUnicodeSpace(r) {
			break
		}
		s = s[:len(s)-size]
	}
	return s
}

// repeatStr repeats s n times, the way String.prototype.repeat does.
func repeatStr(s string, n float64) (string, bool) {
	if n < 0 || n != float64(int(n)) {
		return "", false
	}
	count := int(n)
	if count == 0 {
		return "", true
	}
	if float64(len(s))*float64(count) > 1<<29 {
		return "", false
	}
	return strings.Repeat(s, count), true
}
