// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

// Locale independent versions of case-insensitive character operations, as
// the original's Strings class.
//
// These operations ignore all case folding for non-ASCII letters: lower-casing
// is exactly equivalent to tr/A-Z/a-z/, upper-casing to tr/a-z/A-Z/, and
// case-insensitive comparison lower-cases both and then compares by rune.

// toLowerCase lower-cases the ASCII letters of s, as the original's
// Strings.toLowerCase does.
func toLowerCase(s string) string {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			b := []byte(s)
			for ; i < len(b); i++ {
				if c := b[i]; 'A' <= c && c <= 'Z' {
					b[i] = c | 0x20
				}
			}
			return string(b)
		}
	}
	return s
}

// regionMatchesIgnoreCase reports whether the n runes at aOffset in a equal
// the n runes at bOffset in b, ignoring the case of ASCII letters.
func regionMatchesIgnoreCase(a string, aOffset int, b string, bOffset int, n int) bool {
	if aOffset+n > len(a) || bOffset+n > len(b) {
		return false
	}
	for i := n - 1; i >= 0; i-- {
		c, d := a[aOffset+i], b[bOffset+i]
		if c != d {
			if 'A' <= c && c <= 'z' {
				if c <= 'Z' {
					c |= 0x20
				}
				if 'A' <= d && d <= 'Z' {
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

// The HTML space characters, per the WHATWG specification.
const htmlSpaceCharBitmask = (1 << ' ') |
	(1 << '\t') |
	(1 << '\n') |
	(1 << 0x0c) |
	(1 << '\r')

// isHTMLSpace reports whether ch is an HTML space character.
func isHTMLSpace(ch rune) bool {
	return ch <= 0x20 && htmlSpaceCharBitmask&(1<<ch) != 0
}

// containsHTMLSpace reports whether s holds any HTML space character.
func containsHTMLSpace(s string) bool {
	for _, ch := range s {
		if isHTMLSpace(ch) {
			return true
		}
	}
	return false
}

// stripHTMLSpaces returns s without leading or trailing HTML space characters.
func stripHTMLSpaces(s string) string {
	i, n := 0, len(s)
	for n > i && isHTMLSpace(rune(s[n-1])) {
		n--
	}
	for i < n && isHTMLSpace(rune(s[i])) {
		i++
	}
	return s[i:n]
}

// skipValidFloatingPointNumber parses a valid floating point number per the
// HTML5 spec.
//
// start is where the number starts in value.  The return value is the index
// after the number if it is valid, or -1 if it is not.
//
// See https://html.spec.whatwg.org/multipage/common-microsyntaxes.html#valid-floating-point-number
func skipValidFloatingPointNumber(value string, start int) int {
	// A string is a valid floating-point number if it consists of:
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
	if i < n && (value[i]|0x20) == 'e' {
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

// stringsBuilder is a builder of strings, as the original's StringBuilder.
type stringsBuilder struct {
	b []byte
}

// WriteByte appends a byte.
func (s *stringsBuilder) PutByte(c byte) { s.b = append(s.b, c) }

// WriteString appends a string.
func (s *stringsBuilder) WriteString(str string) { s.b = append(s.b, str...) }

// WriteRuneAt appends a rune the way the original's appendCodePoint does.
func (s *stringsBuilder) PutRune(r rune) { s.b = appendCodePoint(s.b, r) }

// Len returns the number of bytes written.
func (s *stringsBuilder) Len() int { return len(s.b) }

// LastByte returns the last byte written, or 0 when none.
func (s *stringsBuilder) LastByte() byte {
	if len(s.b) == 0 {
		return 0
	}
	return s.b[len(s.b)-1]
}

// Truncate drops all but the first n bytes.
func (s *stringsBuilder) Truncate(n int) { s.b = s.b[:n] }

// String returns what was written.
func (s *stringsBuilder) String() string { return string(s.b) }

// Write appends the bytes of p to what was written, as the original's
// Appendable interface does.
func (s *stringsBuilder) Write(p []byte) (int, error) {
	s.b = append(s.b, p...)
	return len(p), nil
}

// sortStrings sorts a slice of strings, so that two runs of the same
// configuration see the elements in the same order.
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
