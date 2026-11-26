package jsval

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Strings are held as UTF-8 but JavaScript measures and indexes them in UTF-16
// code units. The helpers in this file provide the UTF-16 view: for strings
// made of ASCII only, code unit indexes are byte indexes, otherwise the
// conversion is computed.

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// U16Len returns the length of s in UTF-16 code units.
func U16Len(s string) int {
	if isASCII(s) {
		return len(s)
	}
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

// byteOffset converts a UTF-16 code unit index into a byte offset into s,
// clamped to the bounds of s. Indexes inside a surrogate pair round down to
// the start of the pair.
func byteOffset(s string, cu int) int {
	if cu <= 0 {
		return 0
	}
	if isASCII(s) {
		if cu > len(s) {
			return len(s)
		}
		return cu
	}
	n := 0
	for i, r := range s {
		if n >= cu {
			return i
		}
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return len(s)
}

// U16Slice returns the substring of s between the code unit indexes start and
// end, both clamped to the bounds of s.
func U16Slice(s string, start, end int) string {
	if end <= start {
		return ""
	}
	a := byteOffset(s, start)
	b := byteOffset(s, end)
	if b < a {
		return ""
	}
	return s[a:b]
}

// U16At returns the code unit at index i as a string. The second result is
// false when i is out of range.
func U16At(s string, i int) (string, bool) {
	if i < 0 {
		return "", false
	}
	if isASCII(s) {
		if i >= len(s) {
			return "", false
		}
		return s[i : i+1], true
	}
	units := utf16.Encode([]rune(s))
	if i >= len(units) {
		return "", false
	}
	return string(utf16.Decode(units[i : i+1])), true
}

// U16CodeUnitAt returns the UTF-16 code unit at index i.
func U16CodeUnitAt(s string, i int) (uint16, bool) {
	if i < 0 {
		return 0, false
	}
	if isASCII(s) {
		if i >= len(s) {
			return 0, false
		}
		return uint16(s[i]), true
	}
	units := utf16.Encode([]rune(s))
	if i >= len(units) {
		return 0, false
	}
	return units[i], true
}

// U16CodePointAt returns the code point starting at code unit index i.
func U16CodePointAt(s string, i int) (rune, bool) {
	units := u16Units(s)
	if i < 0 || i >= len(units) {
		return 0, false
	}
	runes := utf16.Decode(units[i:])
	if len(runes) == 0 {
		return 0, false
	}
	return runes[0], true
}

func u16Units(s string) []uint16 {
	if isASCII(s) {
		units := make([]uint16, len(s))
		for i := 0; i < len(s); i++ {
			units[i] = uint16(s[i])
		}
		return units
	}
	return utf16.Encode([]rune(s))
}

// U16IndexOf returns the code unit index of the first occurrence of sub in s at
// or after the code unit index from, or -1.
func U16IndexOf(s, sub string, from int) int {
	if from < 0 {
		from = 0
	}
	b := byteOffset(s, from)
	if b > len(s) {
		return -1
	}
	i := strings.Index(s[b:], sub)
	if i < 0 {
		return -1
	}
	return U16Len(s[:b+i])
}

// U16LastIndexOf returns the code unit index of the last occurrence of sub in s
// that starts at or before the code unit index from, or -1. A negative from
// means the end of the string.
func U16LastIndexOf(s, sub string, from int) int {
	limit := len(s)
	if from >= 0 {
		limit = byteOffset(s, from) + len(sub)
		if limit > len(s) {
			limit = len(s)
		}
	}
	i := strings.LastIndex(s[:limit], sub)
	if i < 0 {
		return -1
	}
	return U16Len(s[:i])
}

// U16Chars splits s into its code units, each as a string.
func U16Chars(s string) []string {
	if isASCII(s) {
		res := make([]string, len(s))
		for i := 0; i < len(s); i++ {
			res[i] = s[i : i+1]
		}
		return res
	}
	units := utf16.Encode([]rune(s))
	res := make([]string, len(units))
	for i := range units {
		res[i] = string(utf16.Decode(units[i : i+1]))
	}
	return res
}
