package markdown2

// Matching, searching, substitution, splitting and template expansion for the
// pyre engine. All operations work over []rune to mirror Python string
// semantics; positions are code point indices.
//
// The iteration semantics (used by findAll/sub/split) mirror Python 3.7+:
// after an empty match at position p the next match may not be an empty match
// at p, but a longer match at p is still accepted.

// pyMatch is the result of a successful match.
type pyMatch struct {
	re    *pyRegexp
	s     []rune
	start int
	end   int
	marks []int
}

func (mt *pyMatch) spanOf(i int) (int, int) {
	if i == 0 {
		return mt.start, mt.end
	}
	if i*2+1 >= len(mt.marks) {
		return -1, -1
	}
	return mt.marks[i*2], mt.marks[i*2+1]
}

// groupRunes returns group i (nil when the group did not participate); the
// result aliases the subject text and must not be modified.
func (mt *pyMatch) groupRunes(i int) []rune {
	st, en := mt.spanOf(i)
	if st < 0 || en < 0 {
		return nil
	}
	return mt.s[st:en:en]
}

func (mt *pyMatch) groupStr(i int) string {
	g := mt.groupRunes(i)
	if g == nil {
		return ""
	}
	return string(g)
}

func (mt *pyMatch) groupByName(name string) []rune {
	idx, ok := mt.re.groupNames[name]
	if !ok {
		return nil
	}
	return mt.groupRunes(idx)
}

func (mt *pyMatch) groupIsSet(i int) bool {
	st, en := mt.spanOf(i)
	return st >= 0 && en >= 0
}

// groups returns all capture groups (nil entries when unset).
func (mt *pyMatch) groups() [][]rune {
	out := make([][]rune, mt.re.ngroups)
	for i := 1; i <= mt.re.ngroups; i++ {
		out[i-1] = mt.groupRunes(i)
	}
	return out
}

// regs mirrors match.regs (positions of all groups, -1 when unset).
func (mt *pyMatch) regs() [][2]int {
	out := make([][2]int, mt.re.ngroups+1)
	out[0] = [2]int{mt.start, mt.end}
	for i := 1; i <= mt.re.ngroups; i++ {
		st, en := mt.spanOf(i)
		out[i] = [2]int{st, en}
	}
	return out
}

// subtext returns the whole match as a string (match.group(0)).
func (mt *pyMatch) subtext() string { return mt.groupStr(0) }

// text is the subject the match was found in.
func (mt *pyMatch) text() []rune { return mt.s }

// groupStart returns the start offset of group i.
func (mt *pyMatch) groupStart(i int) int {
	st, _ := mt.spanOf(i)
	return st
}

// groupByNameStr returns a named group as a string ("" when unset).
func (mt *pyMatch) groupByNameStr(name string) string {
	return string(mt.groupByName(name))
}

// spans returns the offsets of all groups (nil entries when unset), like
// match.regs.
func (mt *pyMatch) spans() [][2]int { return mt.regs() }

// matchAt attempts to match the pattern at position pos. rejectEmpty requires
// a non-empty match (used for the empty-match protection). It returns nil
// when there is no match.
func (re *pyRegexp) matchAt(s []rune, pos, end int, rejectEmpty bool) *pyMatch {
	if pos > end || end > len(s) {
		return nil
	}
	m := re.newMatcher(s, pos, end)
	var result *pyMatch
	ok := m.exec(re.root, func() bool {
		if rejectEmpty && m.pos == pos {
			// keep backtracking for a longer match
			return false
		}
		result = &pyMatch{re: re, s: s, start: pos, end: m.pos, marks: append([]int(nil), m.marks...)}
		return true
	})
	if !ok {
		return nil
	}
	return result
}

// canStart reports whether a match could possibly start at s[i] given the
// pattern's first-rune set.
func (re *pyRegexp) canStart(s []rune, i int) bool {
	if !re.firstKnown || re.firstAny {
		return true
	}
	if i >= len(s) {
		return false
	}
	return re.firstSet[s[i]]
}

// match is the equivalent of pattern.match(s, pos).
func (re *pyRegexp) match(s []rune, pos int) *pyMatch {
	return re.matchAt(s, pos, len(s), false)
}

// matchFull is pattern.match(s, pos, endpos).
func (re *pyRegexp) matchFull(s []rune, pos, end int) *pyMatch {
	return re.matchAt(s, pos, end, false)
}

// searchFrom scans for a match starting at or after pos. With mustAdvance an
// empty match at exactly pos is rejected.
func (re *pyRegexp) searchFrom(s []rune, pos, end int, mustAdvance bool) *pyMatch {
	if end > len(s) {
		end = len(s)
	}
	for i := pos; i <= end; i++ {
		if !re.canStart(s, i) {
			continue
		}
		if mt := re.matchAt(s, i, end, mustAdvance && i == pos); mt != nil {
			return mt
		}
	}
	return nil
}

// search is the equivalent of pattern.search(s, pos).
func (re *pyRegexp) search(s []rune, pos int) *pyMatch {
	return re.searchFrom(s, pos, len(s), false)
}

// searchFull is pattern.search(s, pos, endpos).
func (re *pyRegexp) searchFull(s []rune, pos, end int) *pyMatch {
	return re.searchFrom(s, pos, end, false)
}

// iterate returns up to maxMatches non-overlapping matches (Python's finditer
// semantics; maxMatches < 0 means unlimited).
func (re *pyRegexp) iterate(s []rune, pos, maxMatches int) []*pyMatch {
	var out []*pyMatch
	end := len(s)
	cur := pos
	mustAdvance := false
	for cur <= end {
		if maxMatches >= 0 && len(out) >= maxMatches {
			break
		}
		mt := re.searchFrom(s, cur, end, mustAdvance)
		if mt == nil {
			break
		}
		out = append(out, mt)
		mustAdvance = mt.start == mt.end
		cur = mt.end
	}
	return out
}

// findAll returns all non-overlapping matches (finditer).
func (re *pyRegexp) findAll(s []rune, pos int) []*pyMatch {
	return re.iterate(s, pos, -1)
}

// sub replaces every match in s using repl. It mirrors re.sub, including the
// handling of empty matches.
func (re *pyRegexp) sub(s []rune, repl func(*pyMatch) []rune) []rune {
	matches := re.iterate(s, 0, -1)
	if len(matches) == 0 {
		return append([]rune(nil), s...)
	}
	var out []rune
	last := 0
	for _, mt := range matches {
		out = append(out, s[last:mt.start]...)
		out = append(out, repl(mt)...)
		last = mt.end
		if mt.start == mt.end && mt.end < len(s) {
			// the character at an empty match is copied through
			out = append(out, s[mt.end])
			last = mt.end + 1
		}
	}
	out = append(out, s[last:]...)
	return out
}

// subStr replaces using a replacement template.
func (re *pyRegexp) subStr(s []rune, template string) []rune {
	return re.sub(s, func(mt *pyMatch) []rune { return mt.expand(template) })
}

// split mirrors re.split: s is split around the matches; captured groups are
// included in the result. maxsplit < 0 means no limit.
func (re *pyRegexp) split(s []rune, maxsplit int) [][]rune {
	matches := re.iterate(s, 0, maxsplit)
	var out [][]rune
	if len(matches) == 0 {
		return [][]rune{append([]rune(nil), s...)}
	}
	last := 0
	for _, mt := range matches {
		out = append(out, append([]rune(nil), s[last:mt.start]...))
		for i := 1; i <= re.ngroups; i++ {
			if mt.groupIsSet(i) {
				out = append(out, mt.groupRunes(i))
			} else {
				out = append(out, nil)
			}
		}
		last = mt.end
	}
	out = append(out, append([]rune(nil), s[last:]...))
	return out
}

// expand expands a replacement template like match.expand().
func (mt *pyMatch) expand(template string) []rune {
	return expandTemplate([]rune(template), mt)
}

func expandTemplate(t []rune, mt *pyMatch) []rune {
	var out []rune
	i := 0
	for i < len(t) {
		c := t[i]
		if c != '\\' {
			out = append(out, c)
			i++
			continue
		}
		i++
		if i >= len(t) {
			out = append(out, '\\')
			break
		}
		c = t[i]
		switch c {
		case '\\':
			out = append(out, '\\')
			i++
		case 'n':
			out = append(out, '\n')
			i++
		case 'r':
			out = append(out, '\r')
			i++
		case 't':
			out = append(out, '\t')
			i++
		case 'f':
			out = append(out, '\f')
			i++
		case 'v':
			out = append(out, '\v')
			i++
		case 'a':
			out = append(out, '\a')
			i++
		case 'x':
			if i+2 < len(t) && isPyHexDigit(t[i+1]) && isPyHexDigit(t[i+2]) {
				out = append(out, rune(hexVal(t[i+1])*16+hexVal(t[i+2])))
				i += 3
			} else {
				i++
			}
		case 'g':
			if i+1 < len(t) && t[i+1] == '<' {
				j := i + 2
				name := ""
				for j < len(t) && t[j] != '>' {
					name += string(t[j])
					j++
				}
				if j < len(t) {
					i = j + 1
					if name != "" {
						if allDigits(name) {
							if g := mt.groupRunes(atoiSafe(name)); g != nil {
								out = append(out, g...)
							}
						} else if g := mt.groupByName(name); g != nil {
							out = append(out, g...)
						}
					}
					continue
				}
				out = append(out, 'g')
				i++
			} else {
				out = append(out, 'g')
				i++
			}
		default:
			if c >= '1' && c <= '9' {
				num := int(c - '0')
				j := i + 1
				for j < len(t) && t[j] >= '0' && t[j] <= '9' && num*10+int(t[j]-'0') <= mt.re.ngroups {
					num = num*10 + int(t[j]-'0')
					j++
				}
				if g := mt.groupRunes(num); g != nil {
					out = append(out, g...)
				}
				i = j
				continue
			}
			out = append(out, '\\', c)
			i++
		}
	}
	return out
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// groupIsSetByName reports whether a named group participated in the match.
func (mt *pyMatch) groupIsSetByName(name string) bool {
	idx, ok := mt.re.groupNames[name]
	if !ok {
		return false
	}
	return mt.groupIsSet(idx)
}

// searchByNameStr is a convenience: a named group as a string.
func (mt *pyMatch) groupByNameOrEmpty(name string) string {
	g := mt.groupByName(name)
	if g == nil {
		return ""
	}
	return string(g)
}
