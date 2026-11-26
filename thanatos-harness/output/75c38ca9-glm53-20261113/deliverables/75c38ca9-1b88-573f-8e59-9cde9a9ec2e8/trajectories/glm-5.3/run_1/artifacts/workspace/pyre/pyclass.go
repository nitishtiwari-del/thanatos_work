package pyre

import "unicode"

// pyIsSpace reports whether r counts as whitespace for Python's unicode
// str.isspace()/\s. Python additionally treats the file/group/record/unit
// separators (U+001C..U+001F) as whitespace, which Go's unicode.IsSpace does not.
func pyIsSpace(r rune) bool {
	if r >= 0x09 && r <= 0x0D {
		return true
	}
	if r >= 0x1C && r <= 0x1F {
		return true
	}
	return unicode.IsSpace(r)
}

// pyIsWord reports whether r is a "word" character for Python's \w with
// unicode semantics: alphanumeric (letters, decimal digits and other
// numerics) plus underscore.
func pyIsWord(r rune) bool {
	if r == '_' {
		return true
	}
	if r < 0x80 {
		return r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z'
	}
	return unicode.IsLetter(r) || unicode.Is(unicode.Nd, r) ||
		unicode.Is(unicode.Nl, r) || unicode.Is(unicode.No, r)
}

func pyIsDigit(r rune) bool { return unicode.Is(unicode.Nd, r) }

func isWordASCII(r rune) bool {
	return r == '_' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z'
}

func isDigitASCII(r rune) bool { return r >= '0' && r <= '9' }

func isSpaceASCII(r rune) bool {
	return r == ' ' || r >= '\t' && r <= '\r' // \t \n \v \f \r
}

// lowerSimple and upperSimple mirror Python's simple case mappings (as used
// by its case-insensitive regex matching).
func lowerSimple(r rune) rune { return unicode.ToLower(r) }
func upperSimple(r rune) rune { return unicode.ToUpper(r) }

// equalIC reports whether a and b should be considered equal when matching
// case-insensitively. Python's sre engine matches characters that share an
// uppercase or lowercase mapping.
func equalIC(a, b rune) bool {
	return a == b || lowerSimple(a) == lowerSimple(b) || upperSimple(a) == upperSimple(b)
}

// classKind describes a special set inside a character class.
type classKind uint8

const (
	ckRange classKind = iota
	ckWord
	ckNotWord
	ckDigit
	ckNotDigit
	ckSpace
	ckNotSpace
)

type classItem struct {
	kind classKind
	lo   rune
	hi   rune
}

type charClass struct {
	items  []classItem
	negate bool
}

func (c *charClass) matches(r rune, ic bool, ascii bool) bool {
	m := c.matchesPositive(r, ascii)
	if !m && ic {
		// Python also considers the case variants of the character.
		if lo := lowerSimple(r); lo != r {
			m = c.matchesPositive(lo, ascii)
		}
		if !m {
			if up := upperSimple(r); up != r {
				m = c.matchesPositive(up, ascii)
			}
		}
	}
	if c.negate {
		return !m
	}
	return m
}

func (c *charClass) matchesPositive(r rune, ascii bool) bool {
	for i := range c.items {
		it := &c.items[i]
		switch it.kind {
		case ckRange:
			if r >= it.lo && r <= it.hi {
				return true
			}
		case ckWord:
			if isWordSet(r, ascii) {
				return true
			}
		case ckNotWord:
			if !isWordSet(r, ascii) {
				return true
			}
		case ckDigit:
			if isDigitSet(r, ascii) {
				return true
			}
		case ckNotDigit:
			if !isDigitSet(r, ascii) {
				return true
			}
		case ckSpace:
			if isSpaceSet(r, ascii) {
				return true
			}
		case ckNotSpace:
			if !isSpaceSet(r, ascii) {
				return true
			}
		}
	}
	return false
}

func isWordSet(r rune, ascii bool) bool {
	if ascii {
		return isWordASCII(r)
	}
	return pyIsWord(r)
}

func isDigitSet(r rune, ascii bool) bool {
	if ascii {
		return isDigitASCII(r)
	}
	return pyIsDigit(r)
}

func isSpaceSet(r rune, ascii bool) bool {
	if ascii {
		return isSpaceASCII(r)
	}
	return pyIsSpace(r)
}
