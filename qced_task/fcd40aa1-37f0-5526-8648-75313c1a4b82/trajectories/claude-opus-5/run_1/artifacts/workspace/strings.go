// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import "strings"

// Locale independent versions of case-insensitive string operations.
//
// Lower-casing is exactly equivalent to tr/A-Z/a-z/ and case insensitive
// comparison is equivalent to lower-casing both then comparing by code unit,
// so that letters outside the ASCII range are never folded.

// lowerCase returns s with every ASCII upper-case letter replaced by its
// lower-case equivalent.
func lowerCase(s string) string {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			b := []byte(s)
			for ; i < len(b); i++ {
				if b[i] >= 'A' && b[i] <= 'Z' {
					b[i] |= 0x20
				}
			}
			return string(b)
		}
	}
	return s
}

// equalsIgnoreCase reports whether a and b are equal but for the case of
// their ASCII letters.
func equalsIgnoreCase(a, b string) bool {
	return len(a) == len(b) && regionMatchesIgnoreCase(a, 0, b, 0, len(a))
}

// regionMatchesIgnoreCase reports whether the n bytes of a at aoffset and of
// b at boffset are equal but for the case of their ASCII letters.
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

// isHtmlSpace reports whether ch is one of the five HTML space characters.
func isHtmlSpace(ch rune) bool {
	switch ch {
	case ' ', '\t', '\n', '\f', '\r':
		return true
	}
	return false
}

// containsHtmlSpace reports whether s contains an HTML space character.
func containsHtmlSpace(s string) bool {
	return strings.ContainsAny(s, " \t\n\f\r")
}

// stripHtmlSpaces returns s without leading or trailing HTML space.
func stripHtmlSpaces(s string) string {
	return strings.Trim(s, " \t\n\f\r")
}

// skipValidFloatingPointNumber returns the end of the valid HTML5 floating
// point number that starts at start in value, or -1 if there is none.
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
