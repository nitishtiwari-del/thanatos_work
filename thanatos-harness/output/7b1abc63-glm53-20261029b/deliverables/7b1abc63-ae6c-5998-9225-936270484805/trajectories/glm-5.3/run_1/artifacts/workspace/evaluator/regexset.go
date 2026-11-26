package evaluator

// byteSet is a set of byte values, represented as a 256 bit bitmap.
type byteSet struct {
	bits [4]uint64
}

// addByte adds a single byte to the set.
func (s *byteSet) addByte(b byte) {
	s.bits[b>>6] |= 1 << (b & 63)
}

// addRange adds an inclusive range of bytes to the set.
func (s *byteSet) addRange(lo, hi byte) {
	for b := int(lo); b <= int(hi); b++ {
		s.addByte(byte(b))
	}
}

// addSet adds every byte of another set.
func (s *byteSet) addSet(other byteSet) {
	for i := range s.bits {
		s.bits[i] |= other.bits[i]
	}
}

// negate inverts the set.
func (s *byteSet) negate() {
	for i := range s.bits {
		s.bits[i] = ^s.bits[i]
	}
}

// intersect keeps only the bytes also present in the other set.
func (s *byteSet) intersect(other byteSet) {
	for i := range s.bits {
		s.bits[i] &= other.bits[i]
	}
}

// subtract removes every byte present in the other set.
func (s *byteSet) subtract(other byteSet) {
	for i := range s.bits {
		s.bits[i] &^= other.bits[i]
	}
}

// symmetricSubtract keeps the bytes present in either set, but not in both.
func (s *byteSet) symmetricSubtract(other byteSet) {
	for i := range s.bits {
		s.bits[i] ^= other.bits[i]
	}
}

// contains reports whether the set contains the byte.
func (s *byteSet) contains(b byte) bool {
	return s.bits[b>>6]&(1<<(b&63)) != 0
}

// asciiClassKind identifies a POSIX (also known as ASCII) character class.
type asciiClassKind int

const (
	asciiAlnum asciiClassKind = iota
	asciiAlpha
	asciiAscii
	asciiBlank
	asciiCntrl
	asciiDigit
	asciiGraph
	asciiLower
	asciiPrint
	asciiPunct
	asciiSpace
	asciiUpper
	asciiWord
	asciiXdigit
)

// asciiClassRanges returns the inclusive byte ranges of an ASCII character class.
func asciiClassRanges(kind asciiClassKind) [][2]byte {
	switch kind {
	case asciiAlnum:
		return [][2]byte{{'0', '9'}, {'A', 'Z'}, {'a', 'z'}}
	case asciiAlpha:
		return [][2]byte{{'A', 'Z'}, {'a', 'z'}}
	case asciiAscii:
		return [][2]byte{{0x00, 0x7F}}
	case asciiBlank:
		return [][2]byte{{'\t', '\t'}, {' ', ' '}}
	case asciiCntrl:
		return [][2]byte{{0x00, 0x1F}, {0x7F, 0x7F}}
	case asciiDigit:
		return [][2]byte{{'0', '9'}}
	case asciiGraph:
		return [][2]byte{{'!', '~'}}
	case asciiLower:
		return [][2]byte{{'a', 'z'}}
	case asciiPrint:
		return [][2]byte{{' ', '~'}}
	case asciiPunct:
		return [][2]byte{{'!', '/'}, {':', '@'}, {'[', '`'}, {'{', '~'}}
	case asciiSpace:
		return [][2]byte{{'\t', '\t'}, {'\n', '\n'}, {0x0B, 0x0B}, {0x0C, 0x0C}, {'\r', '\r'}, {' ', ' '}}
	case asciiUpper:
		return [][2]byte{{'A', 'Z'}}
	case asciiWord:
		return [][2]byte{{'0', '9'}, {'A', 'Z'}, {'_', '_'}, {'a', 'z'}}
	case asciiXdigit:
		return [][2]byte{{'0', '9'}, {'A', 'F'}, {'a', 'f'}}
	default:
		return nil
	}
}

// asciiClassSet returns the set of an ASCII character class, negated when requested.
func asciiClassSet(kind asciiClassKind, negated bool) byteSet {
	var set byteSet
	for _, r := range asciiClassRanges(kind) {
		set.addRange(r[0], r[1])
	}
	if negated {
		set.negate()
	}
	return set
}

// asciiClassByName resolves the name of an ASCII character class.
func asciiClassByName(name string) (asciiClassKind, bool) {
	switch name {
	case "alnum":
		return asciiAlnum, true
	case "alpha":
		return asciiAlpha, true
	case "ascii":
		return asciiAscii, true
	case "blank":
		return asciiBlank, true
	case "cntrl":
		return asciiCntrl, true
	case "digit":
		return asciiDigit, true
	case "graph":
		return asciiGraph, true
	case "lower":
		return asciiLower, true
	case "print":
		return asciiPrint, true
	case "punct":
		return asciiPunct, true
	case "space":
		return asciiSpace, true
	case "upper":
		return asciiUpper, true
	case "word":
		return asciiWord, true
	case "xdigit":
		return asciiXdigit, true
	}
	return 0, false
}

// The Perl character classes, which in byte mode use their ASCII definitions.
const (
	perlDigit = iota
	perlSpace
	perlWord
)

// perlClassSet returns the set of a Perl character class, negated when requested.
func perlClassSet(kind int, negated bool) byteSet {
	asciiKind := asciiDigit
	switch kind {
	case perlSpace:
		asciiKind = asciiSpace
	case perlWord:
		asciiKind = asciiWord
	}
	return asciiClassSet(asciiKind, negated)
}
