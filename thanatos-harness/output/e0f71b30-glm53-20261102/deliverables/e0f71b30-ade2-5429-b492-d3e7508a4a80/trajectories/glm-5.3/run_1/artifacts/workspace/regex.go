package jsonata

import (
	"strings"
	"unicode"
)

// JSONata expressions use JavaScript regular expressions, including the
// constructs that Go's standard regexp package does not implement
// (backreferences and look-around), so a small backtracking engine is
// provided here. Matching works on UTF-16 code units, which is how
// JavaScript sees strings, so the offsets it reports agree with the
// reference implementation's.

// Regex is a compiled regular expression.
type Regex struct {
	Source     string
	Flags      string
	numGroups  int
	groupNames map[string]int
	root       reNode
	global     bool
	ignoreCase bool
	multiline  bool
	dotAll     bool
}

// ErrRegex is the error returned for an invalid pattern. It stands in for
// the SyntaxError that the host runtime throws.
type ErrRegex struct{ msg string }

func (e *ErrRegex) Error() string { return e.msg }

// CompileRegex compiles a pattern with the given flags, which may contain
// any of "gimsy".
func CompileRegex(pattern, flags string) (*Regex, error) {
	re := &Regex{Source: pattern, Flags: flags}
	for _, f := range flags {
		switch f {
		case 'g':
			re.global = true
		case 'i':
			re.ignoreCase = true
		case 'm':
			re.multiline = true
		case 's':
			re.dotAll = true
		case 'y':
			// Sticky matching is treated as anchoring at the start index,
			// which the callers of this engine never rely on.
		default:
			return nil, &ErrRegex{msg: "invalid regular expression flags"}
		}
	}
	p := &reParser{src: []rune(pattern), re: re}
	node, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.src) {
		return nil, &ErrRegex{msg: "invalid regular expression: unexpected )"}
	}
	re.root = node
	return re, nil
}

// Match holds one match of a regular expression against a subject.
type Match struct {
	Text   string
	Start  int
	End    int
	Groups []Value // strings, or the undefined value for groups that did not match
}

// Exec searches for a match at or after from, measured in code units.
func (re *Regex) Exec(s string, from int) (*Match, bool) {
	units := toUnits(s)
	if from < 0 {
		from = 0
	}
	if from > len(units) {
		return nil, false
	}
	m := &matcher{re: re, input: units, caps: make([]int, 2*(re.numGroups+1))}
	for start := from; start <= len(units); start++ {
		for i := range m.caps {
			m.caps[i] = -1
		}
		m.end = -1
		if m.match(re.root, start, func(p int) bool { m.end = p; return true }) {
			mm := &Match{Start: start, End: m.end}
			mm.Text = unitsToString(units[start:m.end])
			mm.Groups = make([]Value, re.numGroups)
			for i := 0; i < re.numGroups; i++ {
				if m.caps[2*(i+1)] >= 0 {
					mm.Groups[i] = Str(unitsToString(units[m.caps[2*(i+1)]:m.caps[2*(i+1)+1]]))
				} else {
					mm.Groups[i] = Undefined()
				}
			}
			return mm, true
		}
	}
	return nil, false
}

// Test reports whether the pattern matches anywhere in s.
func (re *Regex) Test(s string) bool {
	_, ok := re.Exec(s, 0)
	return ok
}

// MatchString reports whether the pattern matches anywhere in s.
func (re *Regex) MatchString(s string) bool {
	return re.Test(s)
}

// ReplaceAllString replaces every match of a global regular expression with
// the replacement, the way String.prototype.replace does. The replacement may
// refer to capture groups with $1 and so on.
func (re *Regex) ReplaceAllString(s, replacement string) string {
	units := toUnits(s)
	var out strings.Builder
	from := 0
	last := 0
	for {
		match, ok := re.Exec(s, from)
		if !ok {
			break
		}
		out.WriteString(unitsToString(units[last:match.Start]))
		out.WriteString(expandReplacement(replacement, match))
		last = match.End
		if match.End == match.Start {
			// an empty match must advance to make progress
			if match.Start >= len(units) {
				break
			}
			out.WriteString(unitsToString(units[match.Start : match.Start+1]))
			last++
		}
		from = last
		if !re.global {
			break
		}
	}
	out.WriteString(unitsToString(units[last:]))
	return out.String()
}

// expandReplacement substitutes the group references in a replacement string.
func expandReplacement(replacement string, match *Match) string {
	if !strings.Contains(replacement, "$") {
		return replacement
	}
	units := toUnits(replacement)
	var out strings.Builder
	for i := 0; i < len(units); i++ {
		if units[i] != '$' || i+1 >= len(units) {
			out.WriteRune(units[i])
			continue
		}
		switch {
		case units[i+1] == '$':
			out.WriteByte('$')
			i++
		case units[i+1] >= '0' && units[i+1] <= '9':
			group := int(units[i+1] - '0')
			if group-1 < len(match.Groups) && !match.Groups[group-1].IsUndefined() {
				out.WriteString(match.Groups[group-1].S)
			}
			i++
		default:
			out.WriteRune(units[i])
		}
	}
	return out.String()
}

// Split splits s at every match of the regular expression, the way
// String.prototype.split does with a regular expression separator.
func (re *Regex) Split(s string, limit int) []string {
	units := toUnits(s)
	var out []string
	last := 0
	from := 0
	for {
		match, ok := re.Exec(s, from)
		if !ok {
			break
		}
		if match.End == match.Start && match.Start == last {
			// an empty match at the current position does not split
			if match.Start >= len(units) {
				break
			}
			from = match.Start + 1
			continue
		}
		out = append(out, unitsToString(units[last:match.Start]))
		last = match.End
		if match.End == match.Start {
			from = match.End + 1
		} else {
			from = match.End
		}
	}
	out = append(out, unitsToString(units[last:]))
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// --- syntax tree ---

type reNode interface{}

type reSeq struct{ items []reNode }

type reAlt struct{ options []reNode }

type reChar struct {
	r    rune
	fold bool
}

type reDot struct{}

type reClass struct {
	ranges []reRange
	neg    bool
	fold   bool
}

type reRange struct{ lo, hi rune }

type reGroup struct {
	idx  int
	name string
	sub  reNode
}

type reNonCap struct{ sub reNode }

type reQuant struct {
	min, max int // max is -1 for unbounded
	greedy   bool
	sub      reNode
}

type reBackref struct {
	idx int
}

type reAnchor struct {
	kind rune // '^', '$', 'b', 'B'
}

type reLook struct {
	neg    bool
	behind bool
	sub    reNode
}

type reEmpty struct{}

// --- parser ---

type reParser struct {
	src  []rune
	pos  int
	re   *Regex
	name string
}

func (p *reParser) eof() bool { return p.pos >= len(p.src) }

func (p *reParser) peek() rune {
	if p.eof() {
		return -1
	}
	return p.src[p.pos]
}

func (p *reParser) next() rune {
	c := p.src[p.pos]
	p.pos++
	return c
}

func (p *reParser) parseAlternation() (reNode, error) {
	var options []reNode
	first, err := p.parseSequence()
	if err != nil {
		return nil, err
	}
	options = append(options, first)
	for !p.eof() && p.peek() == '|' {
		p.next()
		opt, err := p.parseSequence()
		if err != nil {
			return nil, err
		}
		options = append(options, opt)
	}
	if len(options) == 1 {
		return options[0], nil
	}
	return &reAlt{options: options}, nil
}

func (p *reParser) parseSequence() (reNode, error) {
	var items []reNode
	for !p.eof() {
		c := p.peek()
		if c == '|' || c == ')' {
			break
		}
		atom, err := p.parseAtom()
		if err != nil {
			return nil, err
		}
		atom, err = p.parseQuantifier(atom)
		if err != nil {
			return nil, err
		}
		items = append(items, atom)
	}
	if len(items) == 0 {
		return &reEmpty{}, nil
	}
	if len(items) == 1 {
		return items[0], nil
	}
	return &reSeq{items: items}, nil
}

func (p *reParser) parseQuantifier(atom reNode) (reNode, error) {
	if p.eof() {
		return atom, nil
	}
	var min, max int
	switch p.peek() {
	case '*':
		min, max = 0, -1
		p.next()
	case '+':
		min, max = 1, -1
		p.next()
	case '?':
		min, max = 0, 1
		p.next()
	case '{':
		save := p.pos
		p.next()
		var lo, hi string
		for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
			lo += string(rune(p.next()))
		}
		if lo == "" {
			p.pos = save
			return atom, nil
		}
		if !p.eof() && p.peek() == ',' {
			p.next()
			for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
				hi += string(rune(p.next()))
			}
		} else {
			hi = lo
		}
		if p.eof() || p.peek() != '}' {
			p.pos = save
			return atom, nil
		}
		p.next()
		min = atoiOrDie(lo)
		if hi == "" {
			max = -1
		} else {
			max = atoiOrDie(hi)
			if max < min {
				return nil, &ErrRegex{msg: "numbers out of order in {} quantifier"}
			}
		}
	default:
		return atom, nil
	}
	greedy := true
	if !p.eof() && p.peek() == '?' {
		p.next()
		greedy = false
	}
	switch atom.(type) {
	case *reQuant:
		return nil, &ErrRegex{msg: "nothing to repeat"}
	case *reAnchor:
		// Assertions cannot be repeated.
		return nil, &ErrRegex{msg: "nothing to repeat"}
	}
	return &reQuant{min: min, max: max, greedy: greedy, sub: atom}, nil
}

func atoiOrDie(s string) int {
	v := 0
	for i := 0; i < len(s); i++ {
		v = v*10 + int(s[i]-'0')
	}
	return v
}

func (p *reParser) parseAtom() (reNode, error) {
	c := p.next()
	switch c {
	case '(':
		if !p.eof() && p.peek() == '?' {
			p.next()
			if p.eof() {
				return nil, &ErrRegex{msg: "invalid group"}
			}
			switch p.peek() {
			case ':':
				p.next()
				sub, err := p.parseAlternation()
				if err != nil {
					return nil, err
				}
				if err := p.expect(')'); err != nil {
					return nil, err
				}
				return &reNonCap{sub: sub}, nil
			case '=':
				p.next()
				sub, err := p.parseAlternation()
				if err != nil {
					return nil, err
				}
				if err := p.expect(')'); err != nil {
					return nil, err
				}
				return &reLook{sub: sub}, nil
			case '!':
				p.next()
				sub, err := p.parseAlternation()
				if err != nil {
					return nil, err
				}
				if err := p.expect(')'); err != nil {
					return nil, err
				}
				return &reLook{neg: true, sub: sub}, nil
			case '<':
				p.next()
				if p.eof() {
					return nil, &ErrRegex{msg: "invalid group"}
				}
				if p.peek() == '=' || p.peek() == '!' {
					kind := p.next()
					sub, err := p.parseAlternation()
					if err != nil {
						return nil, err
					}
					if err := p.expect(')'); err != nil {
						return nil, err
					}
					return &reLook{behind: true, neg: kind == '!', sub: sub}, nil
				}
				var name []rune
				for !p.eof() && p.peek() != '>' {
					name = append(name, p.next())
				}
				if p.eof() {
					return nil, &ErrRegex{msg: "invalid named group"}
				}
				p.next() // consume '>'
				idx := p.re.numGroups + 1
				p.re.numGroups++
				if p.re.groupNames == nil {
					p.re.groupNames = make(map[string]int)
				}
				p.re.groupNames[string(name)] = idx
				sub, err := p.parseAlternation()
				if err != nil {
					return nil, err
				}
				if err := p.expect(')'); err != nil {
					return nil, err
				}
				return &reGroup{idx: idx, name: string(name), sub: sub}, nil
			default:
				return nil, &ErrRegex{msg: "invalid group"}
			}
		}
		idx := p.re.numGroups + 1
		p.re.numGroups++
		sub, err := p.parseAlternation()
		if err != nil {
			return nil, err
		}
		if err := p.expect(')'); err != nil {
			return nil, err
		}
		return &reGroup{idx: idx, sub: sub}, nil
	case '[':
		return p.parseClass()
	case '.':
		return &reDot{}, nil
	case '^':
		return &reAnchor{kind: '^'}, nil
	case '$':
		return &reAnchor{kind: '$'}, nil
	case '\\':
		return p.parseEscape(false)
	case ')':
		return nil, &ErrRegex{msg: "unmatched )"}
	case '*', '+', '?':
		return nil, &ErrRegex{msg: "nothing to repeat"}
	default:
		return &reChar{r: c, fold: p.re.ignoreCase}, nil
	}
}

func (p *reParser) expect(c rune) error {
	if p.eof() || p.peek() != c {
		return &ErrRegex{msg: "missing " + string(c)}
	}
	p.next()
	return nil
}

// octalEscape parses a legacy octal escape sequence whose first digit has
// already been consumed.
func (p *reParser) octalEscape(first rune) reNode {
	v := int(first - '0')
	n := 1
	for n < 3 && !p.eof() && p.peek() >= '0' && p.peek() <= '7' {
		next := v*8 + int(p.peek()-'0')
		if next > 255 {
			break
		}
		v = next
		n++
		p.next()
	}
	return &reChar{r: rune(v), fold: false}
}

// parseEscape parses an escape sequence. When inClass is true the escape is
// being parsed inside a character class.
func (p *reParser) parseEscape(inClass bool) (reNode, error) {
	if p.eof() {
		return nil, &ErrRegex{msg: "pattern ends with a backslash"}
	}
	c := p.next()
	switch c {
	case 'd':
		return &reClass{ranges: []reRange{{'0', '9'}}}, nil
	case 'D':
		return &reClass{ranges: []reRange{{'0', '9'}}, neg: true}, nil
	case 'w':
		return &reClass{ranges: []reRange{{'0', '9'}, {'A', 'Z'}, {'_', '_'}, {'a', 'z'}}}, nil
	case 'W':
		return &reClass{ranges: []reRange{{'0', '9'}, {'A', 'Z'}, {'_', '_'}, {'a', 'z'}}, neg: true}, nil
	case 's':
		return &reClass{ranges: []reRange{{0x9, 0xD}, {0x20, 0x20}, {0xA0, 0xA0}, {0x1680, 0x1680}, {0x2000, 0x200A}, {0x2028, 0x2029}, {0x202F, 0x202F}, {0x205F, 0x205F}, {0x3000, 0x3000}, {0xFEFF, 0xFEFF}}}, nil
	case 'S':
		return &reClass{ranges: []reRange{{0x9, 0xD}, {0x20, 0x20}, {0xA0, 0xA0}, {0x1680, 0x1680}, {0x2000, 0x200A}, {0x2028, 0x2029}, {0x202F, 0x202F}, {0x205F, 0x205F}, {0x3000, 0x3000}, {0xFEFF, 0xFEFF}}, neg: true}, nil
	case 'b':
		if inClass {
			return &reChar{r: 0x8, fold: false}, nil
		}
		return &reAnchor{kind: 'b'}, nil
	case 'B':
		if inClass {
			return nil, &ErrRegex{msg: "invalid class escape"}
		}
		return &reAnchor{kind: 'B'}, nil
	case 'n':
		return &reChar{r: '\n', fold: p.re.ignoreCase}, nil
	case 'r':
		return &reChar{r: '\r', fold: p.re.ignoreCase}, nil
	case 't':
		return &reChar{r: '\t', fold: p.re.ignoreCase}, nil
	case 'f':
		return &reChar{r: '\f', fold: p.re.ignoreCase}, nil
	case 'v':
		return &reChar{r: '\v', fold: p.re.ignoreCase}, nil
	case '0':
		if !inClass {
			// a legacy octal escape: up to three digits, unless the first
			// digit after the nul is not an octal digit
			v := 0
			if !p.eof() && p.peek() >= '0' && p.peek() <= '7' {
				v = int(p.next() - '0')
				if !p.eof() && p.peek() >= '0' && p.peek() <= '7' {
					v = v*8 + int(p.next()-'0')
				}
				return &reChar{r: rune(v), fold: false}, nil
			}
		}
		return &reChar{r: 0, fold: false}, nil
	case 'c':
		if !p.eof() {
			l := p.peek()
			if (l >= 'a' && l <= 'z') || (l >= 'A' && l <= 'Z') {
				p.next()
				return &reChar{r: l % 32, fold: p.re.ignoreCase}, nil
			}
		}
		if inClass {
			// within a class the escape matches the letter
			return &reChar{r: 'c', fold: p.re.ignoreCase}, nil
		}
		// a control escape that names no control character matches the
		// backslash and the letter itself, as JavaScript's legacy syntax does
		return &reSeq{items: []reNode{&reChar{r: '\\', fold: false}, &reChar{r: 'c', fold: p.re.ignoreCase}}}, nil
	case 'x':
		if p.pos+2 <= len(p.src) {
			if v, ok := hex4(string(p.src[p.pos : p.pos+2])); ok {
				p.pos += 2
				return &reChar{r: rune(v), fold: p.re.ignoreCase}, nil
			}
		}
		// without two hexadecimal digits the escape matches the letter
		return &reChar{r: 'x', fold: p.re.ignoreCase}, nil
	case 'u':
		if p.pos+4 <= len(p.src) {
			if v, ok := hex4(string(p.src[p.pos : p.pos+4])); ok {
				p.pos += 4
				return &reChar{r: rune(v), fold: p.re.ignoreCase}, nil
			}
		}
		// without four hexadecimal digits the escape matches the letter
		return &reChar{r: 'u', fold: p.re.ignoreCase}, nil
	case 'k':
		if !p.eof() && p.peek() == '<' {
			p.next()
			var name []rune
			for !p.eof() && p.peek() != '>' {
				name = append(name, p.next())
			}
			if p.eof() {
				return nil, &ErrRegex{msg: "invalid named backreference"}
			}
			p.next()
			idx, ok := p.re.groupNames[string(name)]
			if !ok {
				return nil, &ErrRegex{msg: "unknown group name"}
			}
			return &reBackref{idx: idx}, nil
		}
		// without a group name the escape matches the letter
		return &reChar{r: 'k', fold: p.re.ignoreCase}, nil
	default:
		if c >= '1' && c <= '9' {
			// In the legacy syntax a reference to a group that exists wins;
			// otherwise an escape of a leading digit 1-7 is a legacy octal
			// escape, and 8 and 9 match themselves. Within a character class
			// there are no backreferences, so these escapes are always octal
			// or self-matching.
			if inClass {
				if c <= '7' {
					return p.octalEscape(c), nil
				}
				return &reChar{r: c, fold: p.re.ignoreCase}, nil
			}
			idx := int(c - '0')
			multi := false
			for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
				next := idx*10 + int(p.peek()-'0')
				if next > p.re.numGroups {
					break
				}
				idx = next
				multi = true
				p.next()
			}
			if !multi && idx > p.re.numGroups {
				if c <= '7' {
					return p.octalEscape(c), nil
				}
				return &reChar{r: c, fold: p.re.ignoreCase}, nil
			}
			return &reBackref{idx: idx}, nil
		}
		// Any other character, letters included, matches itself; JavaScript's
		// legacy syntax accepts these identity escapes.
		return &reChar{r: c, fold: p.re.ignoreCase}, nil
	}
}

// parseClass parses a character class [...] including its negation and the
// escapes and ranges inside it.
func (p *reParser) parseClass() (reNode, error) {
	neg := false
	if !p.eof() && p.peek() == '^' {
		neg = true
		p.next()
	}
	var ranges []reRange
	// A ']' immediately after '[' or '[^' closes the class, making it empty.
	for {
		if p.eof() {
			return nil, &ErrRegex{msg: "unterminated character class"}
		}
		c := p.next()
		if c == ']' {
			break
		}
		var lo rune
		switch c {
		case '\\':
			node, err := p.parseEscape(true)
			if err != nil {
				return nil, err
			}
			switch n := node.(type) {
			case *reChar:
				lo = n.r
			case *reClass:
				ranges = append(ranges, n.ranges...)
				continue
			default:
				return nil, &ErrRegex{msg: "invalid character class"}
			}
		default:
			lo = c
		}
		// Look for a range.
		if !p.eof() && p.peek() == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
			p.next() // consume '-'
			c2 := p.next()
			var hi rune
			switch c2 {
			case '\\':
				node, err := p.parseEscape(true)
				if err != nil {
					return nil, err
				}
				ch, ok := node.(*reChar)
				if !ok {
					return nil, &ErrRegex{msg: "invalid range in character class"}
				}
				hi = ch.r
			default:
				hi = c2
			}
			if hi < lo {
				return nil, &ErrRegex{msg: "range out of order in character class"}
			}
			ranges = append(ranges, reRange{lo, hi})
			continue
		}
		ranges = append(ranges, reRange{lo, lo})
	}
	return &reClass{ranges: ranges, neg: neg, fold: p.re.ignoreCase}, nil
}

// --- matcher ---

type matcher struct {
	re    *Regex
	input []rune
	caps  []int
	end   int
}

// cont is the continuation of a match: it is called with the position after
// the node matched and reports whether the rest of the pattern matched.
type cont func(pos int) bool

func (m *matcher) match(node reNode, pos int, k cont) bool {
	switch n := node.(type) {
	case *reEmpty:
		return k(pos)
	case *reSeq:
		return m.matchSeq(n.items, pos, k)
	case *reAlt:
		for _, opt := range n.options {
			if m.match(opt, pos, k) {
				return true
			}
		}
		return false
	case *reChar:
		if pos >= len(m.input) {
			return false
		}
		c := m.input[pos]
		if n.fold {
			if canonicalize(c) != canonicalize(n.r) {
				return false
			}
		} else if c != n.r {
			return false
		}
		return k(pos + 1)
	case *reDot:
		if pos >= len(m.input) {
			return false
		}
		c := m.input[pos]
		if !m.re.dotAll && c == '\n' {
			return false
		}
		return k(pos + 1)
	case *reClass:
		if pos >= len(m.input) {
			return false
		}
		c := m.input[pos]
		in := classContains(n, c)
		if in == n.neg {
			return false
		}
		return k(pos + 1)
	case *reGroup:
		oldS, oldE := m.caps[2*n.idx], m.caps[2*n.idx+1]
		return m.match(n.sub, pos, func(p int) bool {
			m.caps[2*n.idx], m.caps[2*n.idx+1] = pos, p
			if k(p) {
				return true
			}
			m.caps[2*n.idx], m.caps[2*n.idx+1] = oldS, oldE
			return false
		})
	case *reNonCap:
		return m.match(n.sub, pos, k)
	case *reQuant:
		return m.matchQuant(n, 0, pos, k)
	case *reBackref:
		s, e := m.caps[2*n.idx], m.caps[2*n.idx+1]
		if s < 0 {
			// A backreference to a group that did not participate matches the
			// empty string.
			return k(pos)
		}
		length := e - s
		if pos+length > len(m.input) {
			return false
		}
		for i := 0; i < length; i++ {
			a, b := m.input[s+i], m.input[pos+i]
			if m.re.ignoreCase {
				if canonicalize(a) != canonicalize(b) {
					return false
				}
			} else if a != b {
				return false
			}
		}
		return k(pos + length)
	case *reAnchor:
		return m.matchAnchor(n, pos, k)
	case *reLook:
		return m.matchLook(n, pos, k)
	}
	return false
}

func (m *matcher) matchSeq(items []reNode, pos int, k cont) bool {
	if len(items) == 0 {
		return k(pos)
	}
	return m.match(items[0], pos, func(p int) bool {
		return m.matchSeq(items[1:], p, k)
	})
}

func (m *matcher) matchQuant(q *reQuant, count int, pos int, k cont) bool {
	if q.greedy {
		if q.max < 0 || count < q.max {
			if m.match(q.sub, pos, func(p int) bool {
				if p == pos {
					// An iteration that matched the empty string cannot make
					// progress.
					return false
				}
				return m.matchQuant(q, count+1, p, k)
			}) {
				return true
			}
		}
		if count >= q.min {
			return k(pos)
		}
		return false
	}
	// Lazy quantifier.
	if count >= q.min {
		if k(pos) {
			return true
		}
	}
	if q.max < 0 || count < q.max {
		return m.match(q.sub, pos, func(p int) bool {
			if p == pos {
				return false
			}
			return m.matchQuant(q, count+1, p, k)
		})
	}
	return false
}

func (m *matcher) matchAnchor(a *reAnchor, pos int, k cont) bool {
	switch a.kind {
	case '^':
		if pos != 0 && !(m.re.multiline && m.input[pos-1] == '\n') {
			return false
		}
	case '$':
		if pos != len(m.input) {
			if !(m.re.multiline && m.input[pos] == '\n') {
				return false
			}
		}
	case 'b':
		if !m.atWordBoundary(pos) {
			return false
		}
	case 'B':
		if m.atWordBoundary(pos) {
			return false
		}
	}
	return k(pos)
}

func (m *matcher) atWordBoundary(pos int) bool {
	before := pos > 0 && isWordChar(m.input[pos-1])
	after := pos < len(m.input) && isWordChar(m.input[pos])
	return before != after
}

func isWordChar(c rune) bool {
	return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func (m *matcher) matchLook(l *reLook, pos int, k cont) bool {
	if !l.behind {
		saved := append([]int(nil), m.caps...)
		matched := m.match(l.sub, pos, func(p int) bool { return true })
		if l.neg {
			copy(m.caps, saved)
			if matched {
				return false
			}
			return k(pos)
		}
		if matched {
			return k(pos)
		}
		copy(m.caps, saved)
		return false
	}
	// Lookbehind: the sub-pattern must match ending at pos.
	saved := append([]int(nil), m.caps...)
	matched := false
	for start := pos; start >= 0; start-- {
		if m.match(l.sub, start, func(p int) bool { return p == pos }) {
			matched = true
			break
		}
	}
	if l.neg {
		copy(m.caps, saved)
		if matched {
			return false
		}
		return k(pos)
	}
	if matched {
		return k(pos)
	}
	copy(m.caps, saved)
	return false
}

func classContains(c *reClass, ch rune) bool {
	if c.fold {
		cc := canonicalize(ch)
		for _, r := range c.ranges {
			if cc >= canonicalize(r.lo) && cc <= canonicalize(r.hi) {
				return true
			}
		}
		// Case-insensitive classes also match by the original case.
		for _, r := range c.ranges {
			if ch >= r.lo && ch <= r.hi {
				return true
			}
		}
		return false
	}
	for _, r := range c.ranges {
		if ch >= r.lo && ch <= r.hi {
			return true
		}
	}
	return false
}

// canonicalize maps a code unit to its case-insensitive form, following the
// ECMAScript rules for the non-unicode mode: the uppercase form when it is a
// single code unit.
func canonicalize(c rune) rune {
	if c >= 'a' && c <= 'z' {
		return c - 32
	}
	u := unicode.ToUpper(c)
	if u > 0xFFFF {
		return c
	}
	return u
}

// String renders the regular expression as JavaScript does.
func (re *Regex) String() string {
	return "/" + re.Source + "/" + re.Flags
}

// quoteRegexEscaped renders a string for use in a diagnostic message.
