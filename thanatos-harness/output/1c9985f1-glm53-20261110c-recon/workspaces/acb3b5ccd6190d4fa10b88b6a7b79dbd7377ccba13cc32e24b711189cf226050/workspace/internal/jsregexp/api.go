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

package jsregexp

// ExecResult holds the result of a successful match.
type ExecResult struct {
	// Start and End are the code unit range of the whole match.
	Start, End int
	// Caps holds the capture group ranges: Caps[2*i], Caps[2*i+1] are the
	// start and end of capture i; -1 when the group did not participate.
	Caps []int
}

// LastIndex is the sticky/global start position, as RegExp.prototype.lastIndex.
func (r *RegExp) LastIndex() int { return r.last }

// SetLastIndex sets the sticky/global start position.
func (r *RegExp) SetLastIndex(v int) { r.last = v }

// Test reports whether the pattern matches, with the lastIndex semantics of
// RegExp.prototype.test.
func (r *RegExp) Test(input []uint16) bool {
	return r.Exec(input) != nil
}

// Search returns the index of the first match, or -1. It ignores and resets
// lastIndex, as String.prototype.search does.
func (r *RegExp) Search(input []uint16) int {
	saved := r.last
	r.last = 0
	m := r.Exec(input)
	r.last = saved
	if m == nil {
		return -1
	}
	return m.Start
}

// MatchAll implements the global String.prototype.match: it returns every
// matched substring. For a non-global pattern use Exec instead.
func (r *RegExp) MatchAll(input []uint16) [][]uint16 {
	if !r.f.global {
		m := r.Exec(input)
		if m == nil {
			return nil
		}
		return [][]uint16{input[m.Start:m.End]}
	}
	r.last = 0
	var all [][]uint16
	for {
		m := r.Exec(input)
		if m == nil {
			break
		}
		all = append(all, input[m.Start:m.End])
		if m.End == m.Start {
			// The spec's @@match steps past an empty match so that the next
			// attempt starts after it.
			r.last = advanceStringIndex(input, m.End, r.f.unicode)
			if r.last > len(input) {
				break
			}
		}
	}
	r.last = 0
	return all
}

// Exec implements RegExp.prototype.exec including lastIndex handling.
func (r *RegExp) Exec(input []uint16) *ExecResult {
	start := 0
	if r.f.global || r.f.sticky {
		start = r.last
		if start > len(input) {
			r.last = 0
			return nil
		}
	}
	var m *ExecResult
	if r.f.sticky {
		m = r.execAt(input, start)
	} else {
		m = r.execFrom(input, start)
	}
	if m == nil {
		if r.f.global || r.f.sticky {
			r.last = 0
		}
		return nil
	}
	if r.f.global || r.f.sticky {
		r.last = m.End
	}
	return m
}

// execFrom finds the first match at or after from.
func (r *RegExp) execFrom(input []uint16, from int) *ExecResult {
	start := from
	if start < 0 {
		start = 0
	}
	for start <= len(input) {
		if m := r.execAt(input, start); m != nil {
			return m
		}
		start = advanceStringIndex(input, start, r.f.unicode)
	}
	return nil
}

// execAt tries to match only at the given position.
func (r *RegExp) execAt(input []uint16, at int) *ExecResult {
	if at < 0 || at > len(input) {
		return nil
	}
	m := newMatcher(r, input)
	m.resetCaps()
	if m.match(r.prog, at, 1, func(p int) bool {
		m.caps[0], m.caps[1] = at, p
		return true
	}) {
		caps := make([]int, len(m.caps))
		copy(caps, m.caps)
		return &ExecResult{Start: at, End: m.caps[1], Caps: caps}
	}
	return nil
}

// advanceStringIndex implements the spec's AdvanceStringIndex: one code unit,
// or two when a surrogate pair starts at the position and the pattern is
// unicode.
func advanceStringIndex(input []uint16, pos int, unicode bool) int {
	if unicode && pos < len(input) {
		c := input[pos]
		if c >= 0xD800 && c <= 0xDBFF && pos+1 < len(input) {
			c2 := input[pos+1]
			if c2 >= 0xDC00 && c2 <= 0xDFFF {
				return pos + 2
			}
		}
	}
	return pos + 1
}

// Replace implements String.prototype.replace with a replacement string.
func (r *RegExp) Replace(input []uint16, replacement []uint16) []uint16 {
	return r.replaceWith(input, func(m *ExecResult) []uint16 {
		return expandReplacement(replacement, input, m, r)
	})
}

// ReplaceFunc calls repl for each match and appends its result.
func (r *RegExp) ReplaceFunc(input []uint16, repl func(m *ExecResult) []uint16) []uint16 {
	return r.replaceWith(input, repl)
}

func (r *RegExp) replaceWith(input []uint16, repl func(m *ExecResult) []uint16) []uint16 {
	var out []uint16
	if r.f.global {
		// @@replace drives the loop with exec, which honours lastIndex, so a
		// sticky pattern stops at the first position it cannot match.
		r.last = 0
		consumed := 0
		for {
			m := r.Exec(input)
			if m == nil {
				break
			}
			out = append(out, input[consumed:m.Start]...)
			out = append(out, repl(m)...)
			consumed = m.End
			if m.End == m.Start {
				r.last = advanceStringIndex(input, m.End, r.f.unicode)
			}
		}
		out = append(out, input[consumed:]...)
		r.last = 0
		if out == nil {
			return []uint16{}
		}
		return out
	}
	m := r.Exec(input)
	if m == nil {
		return append([]uint16{}, input...)
	}
	out = append(out, input[:m.Start]...)
	out = append(out, repl(m)...)
	out = append(out, input[m.End:]...)
	return out
}
func expandReplacement(rep []uint16, input []uint16, m *ExecResult, r *RegExp) []uint16 {
	nCaps := len(m.Caps)/2 - 1
	appendCap := func(out []uint16, idx int) []uint16 {
		s, e := m.Caps[2*idx], m.Caps[2*idx+1]
		if s >= 0 {
			return append(out, input[s:e]...)
		}
		return out
	}
	var out []uint16
	pos := 0
	for pos < len(rep) {
		c := rep[pos]
		if c != '$' {
			out = append(out, c)
			pos++
			continue
		}
		if pos+1 >= len(rep) {
			out = append(out, c)
			pos++
			continue
		}
		nxt := rep[pos+1]
		switch {
		case nxt == '$':
			out = append(out, '$')
			pos += 2
		case nxt == '&':
			out = append(out, input[m.Start:m.End]...)
			pos += 2
		case nxt == '`':
			out = append(out, input[:m.Start]...)
			pos += 2
		case nxt == '\'':
			out = append(out, input[m.End:]...)
			pos += 2
		case nxt == '<':
			end := -1
			for i := pos + 2; i < len(rep); i++ {
				if rep[i] == '>' {
					end = i
					break
				}
			}
			if end < 0 || r.nameIdx == nil {
				out = append(out, '$')
				pos++
				continue
			}
			name := runesToString(rep[pos+2 : end])
			if idx, ok := r.nameIdx[name]; ok {
				out = appendCap(out, idx)
			}
			pos = end + 1
		case nxt >= '0' && nxt <= '9':
			d1 := int(nxt - '0')
			if pos+2 < len(rep) && rep[pos+2] >= '0' && rep[pos+2] <= '9' {
				nn := d1*10 + int(rep[pos+2]-'0')
				if nn >= 1 && nn <= nCaps {
					out = appendCap(out, nn)
					pos += 3
					continue
				}
			}
			if d1 >= 1 && d1 <= nCaps {
				out = appendCap(out, d1)
				pos += 2
				continue
			}
			out = append(out, '$')
			pos++
		default:
			out = append(out, '$')
			pos++
		}
	}
	return out
}

// Split implements String.prototype.split with a regular expression
// separator, returning the pieces and captured groups, at most limit of
// them. A limit of 0 yields no pieces, the way the language's own limit of
// zero does; a negative limit leaves the pieces unlimited, which the
// language reaches with any limit the machine cannot count.
func (r *RegExp) Split(input []uint16, limit int) [][]uint16 {
	// The spec builds a sticky splitter from the same pattern and flags.
	sticky := &RegExp{f: r.f, prog: r.prog, nCaps: r.nCaps, nameIdx: r.nameIdx, Source: r.Source}
	sticky.f.global = false
	sticky.f.sticky = true
	if limit == 0 {
		return nil
	}
	size := len(input)
	if size == 0 {
		if sticky.execAt(input, 0) != nil {
			return nil
		}
		return [][]uint16{{}}
	}
	var out [][]uint16
	p := 0
	q := 0
	for q < size {
		z := sticky.execAt(input, q)
		if z == nil {
			q = advanceStringIndex(input, q, sticky.f.unicode)
			continue
		}
		if z.End == p {
			q = advanceStringIndex(input, q, sticky.f.unicode)
			continue
		}
		out = append(out, input[p:z.Start])
		if len(out) == limit {
			return out
		}
		for i := 1; i <= sticky.nCaps; i++ {
			s, e := z.Caps[2*i], z.Caps[2*i+1]
			if s >= 0 {
				out = append(out, input[s:e])
			} else {
				out = append(out, nil)
			}
			if len(out) == limit {
				return out
			}
		}
		p = z.End
		q = z.End
	}
	out = append(out, input[p:])
	if out == nil {
		return [][]uint16{}
	}
	return out
}

// runesToString converts a slice of code units to a Go string, encoding each
// unit above 0x7F as its own rune (only ASCII names can matter here).
func runesToString(us []uint16) string {
	b := make([]rune, 0, len(us))
	for _, u := range us {
		b = append(b, rune(u))
	}
	return string(b)
}
