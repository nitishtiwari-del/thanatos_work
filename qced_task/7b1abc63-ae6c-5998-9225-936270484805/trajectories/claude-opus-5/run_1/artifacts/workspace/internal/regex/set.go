package regex

// byteSet is a set of byte values.
type byteSet [4]uint64

func (s *byteSet) has(b byte) bool {
	return s[b>>6]&(1<<(b&63)) != 0
}

func (s *byteSet) add(b byte) {
	s[b>>6] |= 1 << (b & 63)
}

func (s *byteSet) addRange(lo, hi byte) {
	for b := int(lo); b <= int(hi); b++ {
		s.add(byte(b))
	}
}

func (s byteSet) negate() byteSet {
	var out byteSet
	for i := range out {
		out[i] = ^s[i]
	}
	return out
}

func (s byteSet) union(other byteSet) byteSet {
	var out byteSet
	for i := range out {
		out[i] = s[i] | other[i]
	}
	return out
}

func (s byteSet) intersect(other byteSet) byteSet {
	var out byteSet
	for i := range out {
		out[i] = s[i] & other[i]
	}
	return out
}

func (s byteSet) difference(other byteSet) byteSet {
	var out byteSet
	for i := range out {
		out[i] = s[i] & ^other[i]
	}
	return out
}

func (s byteSet) symmetricDifference(other byteSet) byteSet {
	var out byteSet
	for i := range out {
		out[i] = s[i] ^ other[i]
	}
	return out
}

func (s byteSet) empty() bool {
	return s == byteSet{}
}

// ranges counts the contiguous runs of bytes in the set, which is how many
// transitions the set needs once compiled.
func (s byteSet) ranges() int {
	count, inRange := 0, false
	for b := 0; b < 256; b++ {
		switch present := s.has(byte(b)); {
		case present && !inRange:
			count++
			inRange = true
		case !present:
			inRange = false
		}
	}
	return count
}

// singleRange reports the only byte in the set when it holds exactly one.
func (s byteSet) singleRange() (byte, bool) {
	var only byte
	count := 0
	for b := 0; b < 256; b++ {
		if s.has(byte(b)) {
			only = byte(b)
			count++
		}
	}
	return only, count == 1
}

func singleByte(b byte) byteSet {
	var set byteSet
	set.add(b)
	return set
}

func anyByteExcept(b byte) byteSet {
	return singleByte(b).negate()
}

func anyByte() byteSet {
	return byteSet{}.negate()
}

// asciiClass returns the bytes of a named ASCII class, which is what the Perl
// and POSIX classes stand for while Unicode mode is off.
func asciiClass(name string, negated bool) byteSet {
	var set byteSet

	switch name {
	case "alnum":
		set.addRange('0', '9')
		set.addRange('A', 'Z')
		set.addRange('a', 'z')
	case "alpha":
		set.addRange('A', 'Z')
		set.addRange('a', 'z')
	case "ascii":
		set.addRange(0x00, 0x7F)
	case "blank":
		set.add('\t')
		set.add(' ')
	case "cntrl":
		set.addRange(0x00, 0x1F)
		set.add(0x7F)
	case "digit":
		set.addRange('0', '9')
	case "graph":
		set.addRange('!', '~')
	case "lower":
		set.addRange('a', 'z')
	case "print":
		set.addRange(' ', '~')
	case "punct":
		set.addRange('!', '/')
		set.addRange(':', '@')
		set.addRange('[', '`')
		set.addRange('{', '~')
	case "space":
		set.addRange('\t', '\r')
		set.add(' ')
	case "upper":
		set.addRange('A', 'Z')
	case "word":
		set.addRange('0', '9')
		set.addRange('A', 'Z')
		set.addRange('a', 'z')
		set.add('_')
	case "xdigit":
		set.addRange('0', '9')
		set.addRange('A', 'F')
		set.addRange('a', 'f')
	default:
		return byteSet{}
	}

	if negated {
		return set.negate()
	}

	return set
}

// isAsciiClassName reports whether the name is one of the POSIX classes.
func isAsciiClassName(name string) bool {
	return !asciiClass(name, false).empty()
}
