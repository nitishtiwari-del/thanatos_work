package pyre

import "unicode"

type rrange struct{ lo, hi rune }

// charClass is a (possibly negated) set of runes, matching Python's
// classification of \w, \s and \d for str patterns.
type charClass struct {
	negate bool
	fold   bool
	ranges []rrange
	perl   []byte // 'w', 'W', 's', 'S', 'd', 'D'

	ascii    [128]bool
	nonASCII bool // whether any rune >= 128 can match
	single   rune // >= 0 when the class is a single non-folded rune
}

func (c *charClass) finish() {
	c.single = -1
	for i := rune(0); i < 128; i++ {
		c.ascii[i] = c.slowMatch(i)
	}
	c.nonASCII = c.negate || len(c.perl) > 0
	if !c.nonASCII {
		for _, r := range c.ranges {
			if r.hi >= 128 {
				c.nonASCII = true
				break
			}
		}
		if !c.nonASCII && c.fold {
			// folding can map an ASCII rune to a non-ASCII one (e.g. K -> K)
			for _, r := range c.ranges {
				for x := r.lo; x <= r.hi; x++ {
					for f := unicode.SimpleFold(x); f != x; f = unicode.SimpleFold(f) {
						if f >= 128 {
							c.nonASCII = true
						}
					}
				}
			}
		}
	}
	if !c.negate && len(c.perl) == 0 && len(c.ranges) == 1 &&
		c.ranges[0].lo == c.ranges[0].hi && !c.fold {
		c.single = c.ranges[0].lo
	}
}

func (c *charClass) matches(r rune) bool {
	if r < 128 {
		return c.ascii[r]
	}
	if !c.nonASCII {
		return false
	}
	return c.slowMatch(r)
}

func (c *charClass) slowMatch(r rune) bool {
	in := c.contains(r)
	if !in && c.fold {
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if c.contains(f) {
				in = true
				break
			}
		}
	}
	if c.negate {
		return !in
	}
	return in
}

func (c *charClass) contains(r rune) bool {
	for _, rg := range c.ranges {
		if r >= rg.lo && r <= rg.hi {
			return true
		}
	}
	for _, p := range c.perl {
		if matchPerlClass(p, r) {
			return true
		}
	}
	return false
}

func matchPerlClass(p byte, r rune) bool {
	switch p {
	case 'w':
		return isWordRune(r)
	case 'W':
		return !isWordRune(r)
	case 's':
		return isSpaceRune(r)
	case 'S':
		return !isSpaceRune(r)
	case 'd':
		return unicode.IsDigit(r)
	case 'D':
		return !unicode.IsDigit(r)
	}
	return false
}

// isWordRune mirrors Python's \w: alphanumeric or underscore.
func isWordRune(r rune) bool {
	if r < 128 {
		return r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsNumber(r)
}

// isSpaceRune mirrors Python's \s (str.isspace plus the ASCII separators).
func isSpaceRune(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\r', '\f', '\v', 0x1c, 0x1d, 0x1e, 0x1f:
		return true
	}
	if r < 128 {
		return false
	}
	return unicode.IsSpace(r)
}

func literalClass(r rune, fold bool) *charClass {
	c := &charClass{fold: fold, ranges: []rrange{{r, r}}}
	c.finish()
	return c
}

func perlClass(kind rune, fold bool) *charClass {
	c := &charClass{fold: fold, perl: []byte{byte(kind)}}
	c.finish()
	return c
}

func dotClass(dotAll bool) *charClass {
	var c *charClass
	if dotAll {
		c = &charClass{negate: true}
	} else {
		c = &charClass{negate: true, ranges: []rrange{{'\n', '\n'}}}
	}
	c.finish()
	return c
}
