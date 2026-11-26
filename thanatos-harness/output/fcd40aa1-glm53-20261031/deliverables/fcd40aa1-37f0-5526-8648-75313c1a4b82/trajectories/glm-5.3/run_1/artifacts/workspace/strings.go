package sanitizer

import "unicode/utf8"

// This file holds locale independent versions of string case-insensitive
// operations.
//
// The normal case insensitive operators strings.ToLower and strings.EqualFold
// depend on Unicode case folding rules.  These operations fold only the ASCII
// letters, so lower-casing is exactly equivalent to tr/A-Z/a-z/, and case
// insensitive comparison is equivalent to lower-casing both then comparing
// by code unit.

// regionMatchesIgnoreCase reports whether the n code points at aoffset in a
// equal the n code points at boffset in b, ignoring the case of ASCII letters.
func regionMatchesIgnoreCase(a string, aoffset int, b string, boffset int, n int) bool {
	if aoffset+n > len(a) || boffset+n > len(b) {
		return false
	}
	for i := n - 1; i >= 0; i-- {
		c, d := a[aoffset+i], b[boffset+i]
		if c != d {
			if c <= 'z' && c >= 'A' {
				if c <= 'Z' {
					c |= 0x20
				}
				if d <= 'Z' && d >= 'A' {
					d |= 0x20
				}
				if c == d {
					continue
				}
			}
			return false
		}
	}
	return true
}

// toLower returns s with ASCII letters mapped to lower case, or s itself when
// it holds none, so that it never allocates for the common already-lower-case
// value.
func toLower(s string) string {
	// The last ASCII upper-case letter, or -1 if there is none.  Scanning
	// backwards from it is enough: no letter after it needs changing, and the
	// bytes of any multi-byte code point are all above 'Z'.
	last := -1
	for i := len(s) - 1; i >= 0; i-- {
		if c := s[i]; c >= 'A' && c <= 'Z' {
			last = i
			break
		}
	}
	if last < 0 {
		return s
	}
	b := []byte(s)
	for i := last; i >= 0; i-- {
		if c := b[i]; c >= 'A' && c <= 'Z' {
			b[i] = c | 0x20
		}
	}
	return string(b)
}

// isHTMLSpace reports whether ch is one of the code points the HTML spec
// treats as whitespace: space, tab, newline, form feed and carriage return.
func isHTMLSpace(ch rune) bool {
	return ch <= 0x20 && (ch == ' ' || ch == '\t' || ch == '\n' || ch == '\f' || ch == '\r')
}

// containsHTMLSpace reports whether s holds any HTML space code point.
func containsHTMLSpace(s string) bool {
	for i := 0; i < len(s); i++ {
		if isHTMLSpace(rune(s[i])) {
			return true
		}
	}
	return false
}

// stripHTMLSpaces returns s with any leading and trailing HTML spaces
// removed.
func stripHTMLSpaces(s string) string {
	start, end := 0, len(s)
	for end > start && isHTMLSpace(rune(s[end-1])) {
		end--
	}
	for start < end && isHTMLSpace(rune(s[start])) {
		start++
	}
	return s[start:end]
}

// skipValidFloatingPointNumber parses a valid floating point number per the
// HTML5 spec, starting at start.
// https://html.spec.whatwg.org/multipage/common-microsyntaxes.html#valid-floating-point-number
// It returns the end of the floating point number, or -1 if the text there is
// not one.
func skipValidFloatingPointNumber(value string, start int) int {
	i := start
	n := len(value)

	if i >= n {
		return -1
	}

	// 1. Optionally, a U+002D HYPHEN-MINUS character (-).
	if value[i] == '-' {
		i++
	}
	// 2. One or both of the following, in the given order:
	hasMantissa := false
	//    1. A series of one or more ASCII digits.
	for i < n && '0' <= value[i] && value[i] <= '9' {
		i++
		hasMantissa = true
	}
	//    2. Both of the following, in the given order:
	//       1. A single U+002E FULL STOP character (.).
	//       2. A series of one or more ASCII digits.
	if i < n && value[i] == '.' {
		i++
		// Even if there's an integer, you need digits after the decimal point.
		hasMantissa = false
		for i < n && '0' <= value[i] && value[i] <= '9' {
			i++
			hasMantissa = true
		}
	}
	if !hasMantissa {
		return -1
	}
	// 3. Optionally:
	//    1. Either a U+0065 LATIN SMALL LETTER E character (e)
	//       or a U+0045 LATIN CAPITAL LETTER E character (E).
	if i < n && value[i]|32 == 'e' {
		i++
		//    2. Optionally, a U+002D HYPHEN-MINUS character (-) or
		//       U+002B PLUS SIGN character (+).
		if i < n && (value[i] == '+' || value[i] == '-') {
			i++
		}
		//    3. A series of one or more ASCII digits.
		hasExponent := false
		for i < n && '0' <= value[i] && value[i] <= '9' {
			i++
			hasExponent = true
		}
		if !hasExponent {
			return -1
		}
	}
	return i
}

// charAt returns the code point that starts at byte offset i in s.
func charAt(s string, i int) rune {
	r, _ := utf8.DecodeRuneInString(s[i:])
	return r
}
