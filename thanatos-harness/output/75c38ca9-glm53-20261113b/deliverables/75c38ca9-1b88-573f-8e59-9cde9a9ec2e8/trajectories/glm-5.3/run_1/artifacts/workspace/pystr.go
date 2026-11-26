package markdown2

// Helpers implementing Python string semantics over []rune, plus the
// rune-class lookups backed by the generated Unicode tables.

import (
	"sort"
	"unicode"
)

// ---- rune class lookups (backed by generated tables) ----

func inRanges(r rune, ranges []runeRange) bool {
	lo, hi := 0, len(ranges)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		switch {
		case r < ranges[mid].lo:
			hi = mid - 1
		case r > ranges[mid].hi:
			lo = mid + 1
		default:
			return true
		}
	}
	return false
}

func isReWordRune(r rune) bool  { return inRanges(r, reWordRanges) }
func isReDigitRune(r rune) bool { return inRanges(r, reDigitRanges) }
func isReSpaceRune(r rune) bool { return inRanges(r, reSpaceRanges) }

// isPySpaceRune mirrors str.isspace() for a single character.
func isPySpaceRune(r rune) bool { return inRanges(r, pySpaceRanges) }

// pyLower implements str.lower().
func pyLowerString(s string) string {
	rs := []rune(s)
	out := make([]rune, 0, len(rs))
	for _, r := range rs {
		if v, ok := lowerSpecial[r]; ok {
			out = append(out, []rune(v)...)
			continue
		}
		out = append(out, lowerMapRune(r))
	}
	return string(out)
}

func pyLowerRune(r rune) rune {
	if v, ok := lowerSpecial[r]; ok {
		rs := []rune(v)
		if len(rs) > 0 {
			return rs[0]
		}
		return r
	}
	return lowerMapRune(r)
}

func lowerMapRune(r rune) rune {
	lo, hi := 0, len(lowerRuns)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		rr := lowerRuns[mid]
		switch {
		case r < rr.lo:
			hi = mid - 1
		case r > rr.hi:
			lo = mid + 1
		default:
			return r + rr.d
		}
	}
	return r
}

func pyUpperRune(r rune) rune { return unicode.ToUpper(r) }

func pyUpperString(s string) string {
	rs := []rune(s)
	out := make([]rune, 0, len(rs))
	for _, r := range rs {
		out = append(out, unicode.ToUpper(r))
	}
	return string(out)
}

// foldPartners returns the runes that r can match case-insensitively
// (including r itself), or nil when r has no case partners.
func foldPartners(r rune) []rune {
	for _, cls := range foldClasses {
		if cls[0] > r {
			return nil
		}
		for _, m := range cls {
			if m == r {
				return cls
			}
		}
	}
	return nil
}

// foldEqual reports whether a and b match under re.IGNORECASE.
func foldEqual(a, b rune) bool {
	if a == b {
		return true
	}
	if a < 128 && b < 128 {
		if a >= 'A' && a <= 'Z' {
			a += 32
		}
		if b >= 'A' && b <= 'Z' {
			b += 32
		}
		return a == b
	}
	for _, cls := range foldClasses {
		if cls[0] > a && cls[0] > b {
			return false
		}
		var fa, fb bool
		for _, m := range cls {
			if m == a {
				fa = true
			}
			if m == b {
				fb = true
			}
		}
		if fa || fb {
			return fa && fb
		}
	}
	return false
}

// ---- Python string functions over []rune ----

func runesStr(s []rune) string {
	if s == nil {
		return ""
	}
	return string(s)
}

func strRunes(s string) []rune { return []rune(s) }

// pyStrip strips characters from both ends. If cutset is empty, Python
// whitespace is stripped.
func pyStrip(s []rune, cutset string) []rune {
	return pyStripSides(s, cutset, true, true)
}

func pyLStrip(s []rune, cutset string) []rune { return pyStripSides(s, cutset, true, false) }
func pyRStrip(s []rune, cutset string) []rune { return pyStripSides(s, cutset, false, true) }

func pyStripSides(s []rune, cutset string, left, right bool) []rune {
	cs := []rune(cutset)
	inCut := func(r rune) bool {
		if len(cs) == 0 {
			return isPySpaceRune(r)
		}
		for _, c := range cs {
			if c == r {
				return true
			}
		}
		return false
	}
	start := 0
	end := len(s)
	if left {
		for start < end && inCut(s[start]) {
			start++
		}
	}
	if right {
		for end > start && inCut(s[end-1]) {
			end--
		}
	}
	return s[start:end]
}

// pySplitLines implements str.splitlines(keepends).
func pySplitLines(s []rune, keepends bool) [][]rune {
	var out [][]rune
	i := 0
	start := 0
	for i < len(s) {
		c := s[i]
		var w int
		switch {
		case c == '\r':
			w = 1
			if i+1 < len(s) && s[i+1] == '\n' {
				w = 2
			}
		case c == '\n' || c == '\v' || c == '\f' || c == '\x1c' || c == '\x1d' ||
			c == '\x1e' || c == '\x85' || c == 0x2028 || c == 0x2029:
			w = 1
		default:
			i++
			continue
		}
		if keepends {
			out = append(out, s[start:i+w])
		} else {
			out = append(out, s[start:i])
		}
		i += w
		start = i
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// pySplit implements str.split(sep) with a non-empty sep (maxsplit < 0 =
// unlimited).
func pySplit(s []rune, sep []rune, maxsplit int) [][]rune {
	var out [][]rune
	i := 0
	count := 0
	for {
		if maxsplit >= 0 && count >= maxsplit {
			break
		}
		idx := indexRunes(s[i:], sep)
		if idx < 0 {
			break
		}
		out = append(out, s[i:i+idx])
		i += idx + len(sep)
		count++
	}
	out = append(out, s[i:])
	return out
}

// pyRSplitNone implements str.rsplit(None, maxsplit): split on runs of
// whitespace, from the right, keeping at most maxsplit+1 pieces.
func pyRSplitNone(s []rune, maxsplit int) [][]rune {
	trimmed := pyStrip(s, "")
	// locate whitespace runs
	type run struct{ start, end int }
	var runs []run
	i := 0
	for i < len(trimmed) {
		if isPySpaceRune(trimmed[i]) {
			j := i
			for j < len(trimmed) && isPySpaceRune(trimmed[j]) {
				j++
			}
			runs = append(runs, run{i, j})
			i = j
		} else {
			i++
		}
	}
	if len(runs) == 0 {
		return [][]rune{trimmed}
	}
	// split at all runs, or only at the last maxsplit
	cut := runs
	if maxsplit >= 0 && len(runs) > maxsplit {
		cut = runs[len(runs)-maxsplit:]
	}
	var pieces [][]rune
	prev := 0
	for _, r := range cut {
		pieces = append(pieces, trimmed[prev:r.start])
		prev = r.end
	}
	pieces = append(pieces, trimmed[prev:])
	return pieces
}

// indexRunes finds the first occurrence of sep in s, returning -1 if absent.
func indexRunes(s, sep []rune) int {
	if len(sep) == 0 {
		return 0
	}
	if len(sep) == 1 {
		for i, r := range s {
			if r == sep[0] {
				return i
			}
		}
		return -1
	}
	for i := 0; i+len(sep) <= len(s); i++ {
		if matchRunesAt(s, i, sep) {
			return i
		}
	}
	return -1
}

func rindexRunes(s, sep []rune) int {
	if len(sep) == 0 {
		return len(s)
	}
	for i := len(s) - len(sep); i >= 0; i-- {
		if matchRunesAt(s, i, sep) {
			return i
		}
	}
	return -1
}

func containsRunes(s []rune, sub []rune) bool { return indexRunes(s, sub) >= 0 }

func countRunes(s []rune, sub []rune) int {
	if len(sub) == 0 {
		return len(s) + 1
	}
	n := 0
	for i := 0; i+len(sub) <= len(s); {
		if matchRunesAt(s, i, sub) {
			n++
			i += len(sub)
		} else {
			i++
		}
	}
	return n
}

func matchRunesAt(s []rune, at int, sub []rune) bool {
	if at < 0 || at+len(sub) > len(s) {
		return false
	}
	for j, r := range sub {
		if s[at+j] != r {
			return false
		}
	}
	return true
}

func replaceRunes(s, old, new []rune) []rune {
	if len(old) == 0 {
		var out []rune
		for i, r := range s {
			if i > 0 {
				out = append(out, new...)
			}
			out = append(out, r)
		}
		return append(out, new...)
	}
	idx := indexRunes(s, old)
	if idx < 0 {
		return append([]rune(nil), s...)
	}
	var out []rune
	i := 0
	for idx >= 0 {
		out = append(out, s[i:i+idx]...)
		out = append(out, new...)
		i += idx + len(old)
		idx = indexRunes(s[i:], old)
	}
	return append(out, s[i:]...)
}

func runesEqual(a, b []rune) bool {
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

// pyNFKD implements unicodedata.normalize('NFKD', s).
func pyNFKD(s []rune) []rune {
	var out []rune
	for _, r := range s {
		if r >= 0xAC00 && r <= 0xD7A3 {
			// algorithmic Hangul syllable decomposition
			sIndex := r - 0xAC00
			l := rune(0x1100 + sIndex/(21*28))
			v := rune(0x1161 + (sIndex%(21*28))/28)
			out = append(out, l, v)
			t := sIndex % 28
			if t != 0 {
				out = append(out, rune(0x11A7+t))
			}
			continue
		}
		if d, ok := nfkdDecomp[r]; ok {
			out = append(out, []rune(d)...)
		} else {
			out = append(out, r)
		}
	}
	return canonicalOrder(out)
}

// canonicalOrder sorts each maximal run of combining marks by combining
// class (stable), as required by normalization.
func canonicalOrder(rs []rune) []rune {
	i := 0
	for i < len(rs) {
		if cccOf(rs[i]) == 0 {
			i++
			continue
		}
		j := i
		for j < len(rs) && cccOf(rs[j]) != 0 {
			j++
		}
		run := append([]rune(nil), rs[i:j]...)
		sort.SliceStable(run, func(a, b int) bool { return cccOf(run[a]) < cccOf(run[b]) })
		copy(rs[i:j], run)
		i = j
	}
	return rs
}

func cccOf(r rune) int {
	if c, ok := combiningClass[r]; ok {
		return int(c)
	}
	return 0
}

// pyTitle implements str.title() for ASCII text (alert headings).
func pyTitle(s string) string {
	rs := []rune(s)
	out := make([]rune, len(rs))
	prevLetter := false
	for i, r := range rs {
		letter := unicode.IsLetter(r) || unicode.IsDigit(r)
		if !prevLetter {
			out[i] = pyUpperRune(r)
		} else {
			out[i] = pyLowerRune(r)
		}
		prevLetter = letter
	}
	return string(out)
}

// pyCapitalize implements str.capitalize().
func pyCapitalize(s string) string {
	rs := []rune(s)
	if len(rs) == 0 {
		return ""
	}
	return string(append([]rune{pyUpperRune(rs[0])}, []rune(pyLowerString(string(rs[1:])))...))
}
