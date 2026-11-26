package twig

// This file contains the hand written matchers for the token patterns of the
// expression tokenizer, which mirror the regular expressions of the original.

// group is a single regular expression capture.
type group struct {
	s  string
	ok bool
}

func g(s string) group { return group{s: s, ok: true} }

var noGroup = group{}

// spaceLen returns the byte length of the whitespace character at i, or 0 when
// the character is not whitespace. It matches the regular expression class \s.
func spaceLen(s string, i int) int {
	if i >= len(s) {
		return 0
	}
	c := s[i]
	if c < 0x80 {
		switch c {
		case '\t', '\n', '\v', '\f', '\r', ' ':
			return 1
		}
		return 0
	}
	r, size := decodeWTF8(s, i)
	if jsIsSpace(r) {
		return size
	}
	return 0
}

// skipSpaces returns the offset after the run of whitespace starting at i.
func skipSpaces(s string, i int) int {
	for {
		n := spaceLen(s, i)
		if n == 0 {
			return i
		}
		i += n
	}
}

func isWordByte(c byte) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }

func isAlphaUnderscore(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// wordLen returns the length of the \w* run starting at i.
func wordLen(s string, i int) int {
	n := 0
	for i+n < len(s) && isWordByte(s[i+n]) {
		n++
	}
	return n
}

// matchTest matches /^is\s+(not)?\s*([a-zA-Z_]\w*(\s?(?:as|by))?)/.
func matchTest(s string) []group {
	if len(s) < 3 || s[0] != 'i' || s[1] != 's' {
		return nil
	}
	i := 2
	j := skipSpaces(s, i)
	if j == i {
		return nil
	}
	i = j

	tryFrom := func(start int, not bool) []group {
		k := skipSpaces(s, start)
		if k >= len(s) || !isAlphaUnderscore(s[k]) {
			return nil
		}
		nameStart := k
		k++
		k += wordLen(s, k)
		nameEnd := k
		suffix := noGroup
		// (\s?(?:as|by))?
		p := k
		if n := spaceLen(s, p); n > 0 {
			p += n
		}
		if p+2 <= len(s) && (s[p:p+2] == "as" || s[p:p+2] == "by") {
			suffix = g(s[k : p+2])
			nameEnd = p + 2
		}
		notGroup := noGroup
		if not {
			notGroup = g("not")
		}
		return []group{g(s[:nameEnd]), notGroup, g(s[nameStart:nameEnd]), suffix}
	}

	if i+3 <= len(s) && s[i:i+3] == "not" {
		if m := tryFrom(i+3, true); m != nil {
			return m
		}
	}
	return tryFrom(i, false)
}

// matchNumber matches /^-?\d+(\.\d+)?/.
func matchNumber(s string) []group {
	i := 0
	if i < len(s) && s[i] == '-' {
		i++
	}
	start := i
	for i < len(s) && isDigitByte(s[i]) {
		i++
	}
	if i == start {
		return nil
	}
	frac := noGroup
	if i < len(s) && s[i] == '.' {
		j := i + 1
		for j < len(s) && isDigitByte(s[j]) {
			j++
		}
		if j > i+1 {
			frac = g(s[i:j])
			i = j
		}
	}
	return []group{g(s[:i]), frac}
}

// binaryGroupIndex maps the alternations of the binary operator pattern that
// have a capture group onto their group number.
var binaryWordOps = []struct {
	word     string
	groupIdx int
	needTail bool
}{
	{"b-and", 2, false},
	{"b-or", 3, false},
	{"b-xor", 4, false},
}

// matchBinary matches the binary operator pattern of the original.
func matchBinary(s string) []group {
	build := func(full string, groupIdx int, groupText string) []group {
		m := make([]group, 13)
		m[0] = g(full)
		m[1] = g(full)
		for i := 2; i < 13; i++ {
			m[i] = noGroup
		}
		if groupIdx > 0 {
			m[groupIdx] = g(groupText)
		}
		return m
	}

	if len(s) == 0 {
		return nil
	}

	// ^\?\?
	if len(s) >= 2 && s[0] == '?' && s[1] == '?' {
		return build("??", 0, "")
	}
	// ^\?\s*:
	if s[0] == '?' {
		i := skipSpaces(s, 1)
		if i < len(s) && s[i] == ':' {
			return build(s[:i+1], 0, "")
		}
	}
	// ^(b-and) ^(b-or) ^(b-xor)
	for _, op := range binaryWordOps {
		if len(s) >= len(op.word) && s[:len(op.word)] == op.word {
			return build(op.word, op.groupIdx, op.word)
		}
	}
	// ^[+\-~%?]
	switch s[0] {
	case '+', '-', '~', '%', '?':
		return build(s[:1], 0, "")
	}
	// ^(<=>)
	if len(s) >= 3 && s[:3] == "<=>" {
		return build("<=>", 5, "<=>")
	}
	// ^[:](?!\d\])
	if s[0] == ':' {
		bad := len(s) >= 3 && isDigitByte(s[1]) && s[2] == ']'
		if !bad {
			return build(":", 0, "")
		}
	}
	// ^[!=]==?
	if (s[0] == '!' || s[0] == '=') && len(s) >= 2 && s[1] == '=' {
		if len(s) >= 3 && s[2] == '=' {
			return build(s[:3], 0, "")
		}
		return build(s[:2], 0, "")
	}
	// ^[!<>]=?
	if s[0] == '!' || s[0] == '<' || s[0] == '>' {
		if len(s) >= 2 && s[1] == '=' {
			return build(s[:2], 0, "")
		}
		return build(s[:1], 0, "")
	}
	// ^\*\*?
	if s[0] == '*' {
		if len(s) >= 2 && s[1] == '*' {
			return build("**", 0, "")
		}
		return build("*", 0, "")
	}
	// ^\/\/?
	if s[0] == '/' {
		if len(s) >= 2 && s[1] == '/' {
			return build("//", 0, "")
		}
		return build("/", 0, "")
	}
	// ^(and)[(|\s+] ^(or)[(|\s+] ^(in)[(|\s+] ^(not in)[(|\s+]
	wordsWithTail := []struct {
		word     string
		groupIdx int
	}{
		{"and", 6},
		{"or", 7},
		{"in", 8},
		{"not in", 9},
	}
	for _, op := range wordsWithTail {
		if len(s) > len(op.word) && s[:len(op.word)] == op.word {
			rest := s[len(op.word):]
			tail := 0
			if rest[0] == '(' || rest[0] == '|' || rest[0] == '+' {
				tail = 1
			} else {
				tail = spaceLen(rest, 0)
			}
			if tail > 0 {
				return build(s[:len(op.word)+tail], op.groupIdx, op.word)
			}
		}
	}
	// ^(matches) ^(starts with) ^(ends with)
	plainWords := []struct {
		word     string
		groupIdx int
	}{
		{"matches", 10},
		{"starts with", 11},
		{"ends with", 12},
	}
	for _, op := range plainWords {
		if len(s) >= len(op.word) && s[:len(op.word)] == op.word {
			return build(op.word, op.groupIdx, op.word)
		}
	}
	// ^\.\.
	if len(s) >= 2 && s[0] == '.' && s[1] == '.' {
		return build("..", 0, "")
	}

	return nil
}

// matchUnary matches /(^not\s+)/.
func matchUnary(s string) []group {
	if len(s) < 4 || s[:3] != "not" {
		return nil
	}
	i := skipSpaces(s, 3)
	if i == 3 {
		return nil
	}
	return []group{g(s[:i]), g(s[:i])}
}

// matchString matches a quoted string, mirroring
// /^(["'])(?:(?=(\\?))\2[\s\S])*?\1/.
func matchString(s string) []group {
	if len(s) == 0 || (s[0] != '"' && s[0] != '\'') {
		return nil
	}
	quote := s[0]
	i := 1
	for i < len(s) {
		if s[i] == quote {
			return []group{g(s[:i+1]), g(string(quote)), noGroup}
		}
		if s[i] == '\\' && i+1 < len(s) {
			i += 2
			continue
		}
		i++
	}
	return nil
}

// matchLiteral matches a fixed prefix.
func matchLiteral(lit string) func(string) []group {
	return func(s string) []group {
		if len(s) >= len(lit) && s[:len(lit)] == lit {
			return []group{g(lit)}
		}
		return nil
	}
}

// matchSlice matches /^\[(-?\w*:-?\w*)\]/.
func matchSlice(s string) []group {
	if len(s) == 0 || s[0] != '[' {
		return nil
	}
	i := 1
	part := func() bool {
		if i < len(s) && s[i] == '-' {
			i++
		}
		i += wordLen(s, i)
		return true
	}
	part()
	if i >= len(s) || s[i] != ':' {
		return nil
	}
	i++
	part()
	if i >= len(s) || s[i] != ']' {
		return nil
	}
	return []group{g(s[:i+1]), g(s[1:i])}
}

// matchFilter matches /^\|\s?([a-zA-Z_][a-zA-Z0-9_-]*)/.
func matchFilter(s string) []group {
	if len(s) == 0 || s[0] != '|' {
		return nil
	}
	i := 1
	if n := spaceLen(s, i); n > 0 {
		i += n
	}
	if i >= len(s) || !isAlphaUnderscore(s[i]) {
		return nil
	}
	start := i
	i++
	for i < len(s) && (isWordByte(s[i]) || s[i] == '-') {
		i++
	}
	return []group{g(s[:i]), g(s[start:i])}
}

// matchFunction matches /^([a-zA-Z_]\w*)\s*\(/.
func matchFunction(s string) []group {
	if len(s) == 0 || !isAlphaUnderscore(s[0]) {
		return nil
	}
	i := 1
	i += wordLen(s, i)
	name := s[:i]
	j := skipSpaces(s, i)
	if j >= len(s) || s[j] != '(' {
		return nil
	}
	return []group{g(s[:j+1]), g(name)}
}

// matchVariable matches /^[a-zA-Z_]\w*/.
func matchVariable(s string) []group {
	if len(s) == 0 || !isAlphaUnderscore(s[0]) {
		return nil
	}
	i := 1
	i += wordLen(s, i)
	return []group{g(s[:i])}
}

// matchKeyPeriod matches /^\.(\w+)/.
func matchKeyPeriod(s string) []group {
	if len(s) < 2 || s[0] != '.' {
		return nil
	}
	n := wordLen(s, 1)
	if n == 0 {
		return nil
	}
	return []group{g(s[:1+n]), g(s[1 : 1+n])}
}

// matchKeyBrackets matches /^\[([^\]]*)\]/.
func matchKeyBrackets(s string) []group {
	if len(s) == 0 || s[0] != '[' {
		return nil
	}
	for i := 1; i < len(s); i++ {
		if s[i] == ']' {
			return []group{g(s[:i+1]), g(s[1:i])}
		}
	}
	return nil
}

// matchAlternatives matches one of the given literals, in order.
func matchAlternatives(words ...string) func(string) []group {
	return func(s string) []group {
		for _, w := range words {
			if len(s) >= len(w) && s[:len(w)] == w {
				return []group{g(w), g(w)}
			}
		}
		return nil
	}
}
