// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Package jsstr implements the string operations of JavaScript over the
// UTF-16 code units the language itself uses: the case conversions with
// their full Unicode mappings, the search and split operations, and the
// trimming of the whitespace the language recognises.
package jsstr

import (
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsunicode"
)

// ToLower converts to lower case with the language's own full mappings,
// including the mappings that change length.
func ToLower(us []uint16) []uint16 {
	out := make([]uint16, 0, len(us))
	for i := 0; i < len(us); {
		cp, w := decode(us, i)
		i += w
		for _, r := range jsunicode.ToLower(cp) {
			out = encodeAppend(out, r)
		}
	}
	return out
}

// ToUpper converts to upper case with the language's own full mappings.
func ToUpper(us []uint16) []uint16 {
	out := make([]uint16, 0, len(us))
	for i := 0; i < len(us); {
		cp, w := decode(us, i)
		i += w
		for _, r := range jsunicode.ToUpper(cp) {
			out = encodeAppend(out, r)
		}
	}
	return out
}

// CharAt returns the code unit at i, or 0 outside the string.
func CharAt(us []uint16, i int) uint16 {
	if i < 0 || i >= len(us) {
		return 0
	}
	return us[i]
}

// CharCodeAt returns the code unit at i, or NaN outside the string.
func CharCodeAt(us []uint16, i int) (uint16, bool) {
	if i < 0 || i >= len(us) {
		return 0, false
	}
	return us[i], true
}

// IndexOf returns the first position at or after from where the search string
// occurs, or -1.
func IndexOf(us, search []uint16, from int) int {
	if from < 0 {
		from = 0
	}
	if from > len(us) {
		return -1
	}
	n := len(search)
	if n == 0 {
		if from <= len(us) {
			return from
		}
		return -1
	}
	for i := from; i+n <= len(us); i++ {
		if unitsEqual(us[i:i+n], search) {
			return i
		}
	}
	return -1
}

// LastIndexOf returns the last position where the search string occurs.
func LastIndexOf(us, search []uint16) int {
	for i := len(us) - len(search); i >= 0; i-- {
		if i < 0 {
			break
		}
		if unitsEqual(us[i:i+len(search)], search) {
			return i
		}
	}
	if len(search) == 0 {
		return len(us)
	}
	return -1
}

// Includes reports whether the search string occurs anywhere.
func Includes(us, search []uint16) bool {
	return IndexOf(us, search, 0) >= 0
}

// StartsWith reports whether the string starts with the prefix.
func StartsWith(us, prefix []uint16) bool {
	return len(us) >= len(prefix) && unitsEqual(us[:len(prefix)], prefix)
}

// EndsWith reports whether the string ends with the suffix.
func EndsWith(us, suffix []uint16) bool {
	return len(us) >= len(suffix) && unitsEqual(us[len(us)-len(suffix):], suffix)
}

// Slice returns the code units from start to end, clamped the way the
// language clamps slice indices.
func Slice(us []uint16, start, end int) []uint16 {
	n := len(us)
	start = clampIndex(start, n)
	end = clampIndex(end, n)
	if start >= end {
		return []uint16{}
	}
	return us[start:end]
}

// Substring returns the code units between two indices, swapping them when
// they are out of order, as the language does.
func Substring(us []uint16, start, end int) []uint16 {
	n := len(us)
	start = clampSubstring(start, n)
	end = clampSubstring(end, n)
	if start > end {
		start, end = end, start
	}
	if start >= end {
		return []uint16{}
	}
	return us[start:end]
}

func clampIndex(i, n int) int {
	if i < 0 {
		i += n
		if i < 0 {
			return 0
		}
		return i
	}
	if i > n {
		return n
	}
	return i
}

func clampSubstring(i, n int) int {
	if i < 0 {
		return 0
	}
	if i > n {
		return n
	}
	return i
}

// SplitStr splits on a plain string, as the language does when the separator
// is not a pattern. A limit of zero or less leaves the parts unlimited; a
// positive limit caps the number of parts, leaving the rest out.
func SplitStr(us, sep []uint16, limit int) [][]uint16 {
	var out [][]uint16
	if len(sep) == 0 {
		for i := 0; i < len(us); i++ {
			out = append(out, us[i:i+1])
			if limit > 0 && len(out) == limit {
				return out
			}
		}
		if len(out) == 0 {
			out = append(out, []uint16{})
		}
		return out
	}
	start := 0
	for i := 0; i+len(sep) <= len(us); i++ {
		if unitsEqual(us[i:i+len(sep)], sep) {
			out = append(out, us[start:i])
			if limit > 0 && len(out) == limit {
				return out
			}
			i += len(sep) - 1
			start = i + 1
		}
	}
	out = append(out, us[start:])
	return out
}

// SplitRegExp splits on a pattern, using the language's own split semantics:
// captures are spliced between the parts and a limit caps the result.
func SplitRegExp(us []uint16, re *jsregexp.RegExp, limit int) [][]uint16 {
	return re.Split(us, limit)
}

// Join joins parts with a separator.
func Join(parts [][]uint16, sep []uint16) []uint16 {
	var out []uint16
	for i, p := range parts {
		if i > 0 {
			out = append(out, sep...)
		}
		out = append(out, p...)
	}
	return out
}

// Concat joins any number of strings.
func Concat(parts ...[]uint16) []uint16 {
	total := 0
	for _, p := range parts {
		total += len(p)
	}
	out := make([]uint16, 0, total)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// ReplaceStr replaces the first occurrence of a plain string with another.
func ReplaceStr(us, search, repl []uint16) []uint16 {
	i := IndexOf(us, search, 0)
	if i < 0 {
		return us
	}
	out := make([]uint16, 0, len(us)+len(repl))
	out = append(out, us[:i]...)
	out = append(out, repl...)
	out = append(out, us[i+len(search):]...)
	return out
}

// ReplaceAllStr replaces every occurrence of a plain string with another.
func ReplaceAllStr(us, search, repl []uint16) []uint16 {
	if len(search) == 0 {
		return us
	}
	var out []uint16
	i := 0
	for {
		j := IndexOf(us, search, i)
		if j < 0 {
			out = append(out, us[i:]...)
			return out
		}
		out = append(out, us[i:j]...)
		out = append(out, repl...)
		i = j + len(search)
	}
}

// ReplaceRegExp replaces with a replacement string, expanding $1 and the
// other substitution patterns the language supports.
func ReplaceRegExp(us []uint16, re *jsregexp.RegExp, repl []uint16) []uint16 {
	return re.Replace(us, repl)
}

// SearchRegExp returns the position of the first match, or -1.
func SearchRegExp(us []uint16, re *jsregexp.RegExp) int {
	return re.Search(us)
}

// Match returns the first match with its captures, or nil when there is none.
func Match(us []uint16, re *jsregexp.RegExp) *jsregexp.ExecResult {
	return re.Exec(us)
}

// Test reports whether the pattern matches anywhere in the string, ignoring
// the global start position the way the language's test does for a pattern
// without the global flag.
func Test(us []uint16, re *jsregexp.RegExp) bool {
	return re.Test(us)
}

// Trim removes the whitespace from both ends.
func Trim(us []uint16) []uint16 {
	start := 0
	for start < len(us) && IsSpace(us[start]) {
		start++
	}
	end := len(us)
	for end > start && IsSpace(us[end-1]) {
		end--
	}
	if start == 0 && end == len(us) {
		return us
	}
	return us[start:end]
}

// IsSpace reports whether a code unit is the whitespace the language's trim
// removes.
func IsSpace(c uint16) bool {
	switch c {
	case '\t', '\n', 0x0B, 0x0C, '\r', ' ', 0xA0, 0x1680, 0x2000, 0x2001,
		0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008, 0x2009,
		0x200A, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return false
}

// CodePointAt returns the code point at i and the number of code units it
// occupies, or -1 outside the string.
func CodePointAt(us []uint16, i int) (rune, int) {
	if i < 0 || i >= len(us) {
		return -1, 0
	}
	cp, w := decode(us, i)
	return cp, w
}

// decode reads the code point at i.
func decode(us []uint16, i int) (rune, int) {
	c := us[i]
	if c >= 0xD800 && c <= 0xDBFF && i+1 < len(us) {
		c2 := us[i+1]
		if c2 >= 0xDC00 && c2 <= 0xDFFF {
			return rune(0x10000 + (uint32(c)-0xD800)<<10 + (uint32(c2) - 0xDC00)), 2
		}
	}
	return rune(c), 1
}

// encodeAppend appends a code point as UTF-16 code units.
func encodeAppend(out []uint16, r rune) []uint16 {
	if r > 0xFFFF {
		r -= 0x10000
		return append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
	}
	return append(out, uint16(r))
}

// FromRunes converts code points to code units.
func FromRunes(rs []rune) []uint16 {
	out := make([]uint16, 0, len(rs))
	for _, r := range rs {
		out = encodeAppend(out, r)
	}
	return out
}

// ToRunes converts code units to code points, replacing unpaired surrogates.
func ToRunes(us []uint16) []rune {
	out := make([]rune, 0, len(us))
	for i := 0; i < len(us); {
		cp, w := decode(us, i)
		i += w
		out = append(out, cp)
	}
	return out
}

// Equal reports whether two strings have the same code units.
func Equal(a, b []uint16) bool { return unitsEqual(a, b) }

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
