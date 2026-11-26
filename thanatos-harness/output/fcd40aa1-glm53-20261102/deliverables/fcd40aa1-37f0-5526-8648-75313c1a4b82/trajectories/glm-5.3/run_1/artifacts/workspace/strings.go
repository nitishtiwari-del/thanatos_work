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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

// Package htmlsanitizer is a rewrite of the OWASP Java HTML Sanitizer in Go.
//
// It sanitizes HTML by parsing it into a stream of events, filtering those
// events with a policy, and rendering the events that the policy allows.
package htmlsanitizer

// regionMatchesIgnoreCase reports whether the n bytes starting at aoffset in a
// equal, ignoring the case of ASCII letters, the n bytes starting at boffset
// in b.  It mirrors Strings.regionMatchesIgnoreCase of the original, which
// ignores all case folding for non-Roman letters.
func regionMatchesIgnoreCase(a string, aoffset int, b string, boffset int, n int) bool {
	if aoffset+n > len(a) || boffset+n > len(b) {
		return false
	}
	for i := n - 1; i >= 0; i-- {
		c := a[aoffset+i]
		d := b[boffset+i]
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

// toLowerCase lower-cases the ASCII letters of s, mirroring Strings.toLowerCase
// of the original: it is exactly a tr/A-Z/a-z/ and leaves every other code
// point alone, so it does not depend on the locale.
func toLowerCase(s string) string {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			b := []byte(s)
			b[i] = c | 0x20
			for j := i + 1; j < len(b); j++ {
				if b[j] <= 'Z' && b[j] >= 'A' {
					b[j] |= 0x20
				}
			}
			return string(b)
		}
	}
	return s
}

// isHtmlSpace reports whether ch is one of the HTML space characters: space,
// tab, newline, form feed and carriage return.
func isHtmlSpace(ch rune) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\f' || ch == '\r'
}

func containsHtmlSpace(s string) bool {
	for _, r := range s {
		if isHtmlSpace(r) {
			return true
		}
	}
	return false
}

// stripHtmlSpaces removes leading and trailing HTML space characters.
func stripHtmlSpaces(s string) string {
	i, n := 0, len(s)
	for n > i {
		if !isHtmlSpace(rune(s[n-1])) {
			break
		}
		n--
	}
	for i < n {
		if !isHtmlSpace(rune(s[i])) {
			break
		}
		i++
	}
	return s[i:n]
}

// orderedStringSet is a set of strings that remembers the order they were added
// in, mirroring the LinkedHashSet the original keeps where the order of the
// values reaches the output.
type orderedStringSet struct {
	order  []string
	member map[string]bool
}

func newOrderedStringSet() *orderedStringSet {
	return &orderedStringSet{member: map[string]bool{}}
}

// add records value, keeping the first place it was added in.
func (s *orderedStringSet) add(value string) {
	if !s.member[value] {
		s.member[value] = true
		s.order = append(s.order, value)
	}
}

// addAll records each value in order.
func (s *orderedStringSet) addAll(values []string) {
	for _, v := range values {
		s.add(v)
	}
}

// has reports whether value is in the set.
func (s *orderedStringSet) has(value string) bool { return s.member[value] }

// remove drops value and its place in the order.
func (s *orderedStringSet) remove(value string) {
	if !s.member[value] {
		return
	}
	delete(s.member, value)
	for i, v := range s.order {
		if v == value {
			s.order = append(s.order[:i], s.order[i+1:]...)
			return
		}
	}
}

// removeAll drops each value of other.
func (s *orderedStringSet) removeAll(other map[string]bool) {
	for v := range other {
		s.remove(v)
	}
}

// slice lists the values in the order they were added in.
func (s *orderedStringSet) slice() []string { return s.order }

// len returns the number of values in the set.
func (s *orderedStringSet) len() int { return len(s.order) }

// skipValidFloatingPointNumber parses a valid floating point number per the
// HTML5 spec, starting at start, and returns the offset just past it or -1 if
// the value does not start with a valid floating point number.
//
// See https://html.spec.whatwg.org/multipage/common-microsyntaxes.html#valid-floating-point-number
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
	for i < n {
		ch := value[i]
		if '0' <= ch && ch <= '9' {
			i++
			hasMantissa = true
		} else {
			break
		}
	}
	//    2. Both of the following, in the given order:
	//       1. A single U+002E FULL STOP character (.).
	//       2. A series of one or more ASCII digits.
	if i < n && value[i] == '.' {
		i++
		// Even if there's an integer, you need digits after the decimal point.
		hasMantissa = false
		for i < n {
			ch := value[i]
			if '0' <= ch && ch <= '9' {
				i++
				hasMantissa = true
			} else {
				break
			}
		}
	}
	if !hasMantissa {
		return -1
	}
	// 3. Optionally:
	//    1. Either a U+0065 LATIN SMALL LETTER E character (e)
	//       or a U+004E LATIN CAPITAL LETTER E character (E).
	if i < n && (value[i]|0x20) == 'e' {
		i++
		//    2. Optionally, a U+002D HYPHEN-MINUS character (-) or
		//       U+002B PLUS SIGN character (+).
		if i < n {
			ch := value[i]
			if ch == '+' || ch == '-' {
				i++
			}
		}
		//    3. A series of one or more ASCII digits.
		hasExponent := false
		for i < n {
			ch := value[i]
			if '0' <= ch && ch <= '9' {
				i++
				hasExponent = true
			} else {
				break
			}
		}
		if !hasExponent {
			return -1
		}
	}
	return i
}
