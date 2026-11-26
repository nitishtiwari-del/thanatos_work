package glom

import (
	"strconv"
	"strings"
	"unicode"
)

// Flags from Python's re module.
const (
	reIgnoreCase = 2
	reLocale     = 4
	reMultiline  = 8
	reDotAll     = 16
	reUnicode    = 32
	reVerbose    = 64
	reASCII      = 256
)

const reMaxRepeat = 1 << 30

// reError raises re.error the way CPython's re module does.
func reError(msg, pattern string, pos int) {
	full := msg
	if pos >= 0 {
		full += " at position " + strconv.Itoa(pos)
		if nl := strings.Count(pattern[:pos], "\n"); nl > 0 {
			lineno := nl + 1
			colno := pos - strings.LastIndex(pattern[:pos], "\n")
			full += " (line " + strconv.Itoa(lineno) + ", column " + strconv.Itoa(colno) + ")"
		}
	}
	e := newExc(clsReError, full)
	raiseExc(e)
}

// ---------------------------------------------------------------- AST

type reNode interface {
	match(st *reState, pos int, k func(int) bool) bool
}

type reState struct {
	input  []rune
	groups []int // 2*n start/end, -1 for unset
	flags  int
}

type reLit struct {
	r    rune
	fold bool
}

func foldRune(r rune) rune { return unicode.ToLower(unicode.ToUpper(r)) }

func (n *reLit) match(st *reState, pos int, k func(int) bool) bool {
	if pos >= len(st.input) {
		return false
	}
	c := st.input[pos]
	if n.fold {
		if foldRune(c) != foldRune(n.r) {
			return false
		}
	} else if c != n.r {
		return false
	}
	return k(pos + 1)
}

type reRange struct{ lo, hi rune }

type reClass struct {
	negate  bool
	ranges  []reRange
	classes []byte // 'd','D','w','W','s','S'
	fold    bool
	ascii   bool
}

func (n *reClass) matchRune(c rune) bool {
	in := n.containsRune(c)
	if !in && n.fold {
		lower := unicode.ToLower(c)
		upper := unicode.ToUpper(c)
		if lower != c {
			in = n.containsRune(lower)
		}
		if !in && upper != c {
			in = n.containsRune(upper)
		}
	}
	if n.negate {
		return !in
	}
	return in
}

func (n *reClass) containsRune(c rune) bool {
	for _, r := range n.ranges {
		if c >= r.lo && c <= r.hi {
			return true
		}
	}
	for _, cl := range n.classes {
		if matchClass(cl, c, n.ascii) {
			return true
		}
	}
	return false
}

func matchClass(cl byte, c rune, asciiOnly bool) bool {
	switch cl {
	case 'd':
		if asciiOnly {
			return c >= '0' && c <= '9'
		}
		return unicode.IsDigit(c)
	case 'D':
		return !matchClass('d', c, asciiOnly)
	case 'w':
		if asciiOnly {
			return c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		}
		return c == '_' || unicode.IsLetter(c) || unicode.IsDigit(c)
	case 'W':
		return !matchClass('w', c, asciiOnly)
	case 's':
		if asciiOnly {
			return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
		}
		return unicode.IsSpace(c)
	case 'S':
		return !matchClass('s', c, asciiOnly)
	}
	return false
}

func (n *reClass) match(st *reState, pos int, k func(int) bool) bool {
	if pos >= len(st.input) {
		return false
	}
	if !n.matchRune(st.input[pos]) {
		return false
	}
	return k(pos + 1)
}

type reAny struct{ dotAll bool }

func (n *reAny) match(st *reState, pos int, k func(int) bool) bool {
	if pos >= len(st.input) {
		return false
	}
	if !n.dotAll && st.input[pos] == '\n' {
		return false
	}
	return k(pos + 1)
}

type reSeq struct{ nodes []reNode }

func (n *reSeq) match(st *reState, pos int, k func(int) bool) bool {
	return seqMatch(n.nodes, st, pos, k)
}

func seqMatch(nodes []reNode, st *reState, pos int, k func(int) bool) bool {
	if len(nodes) == 0 {
		return k(pos)
	}
	return nodes[0].match(st, pos, func(np int) bool {
		return seqMatch(nodes[1:], st, np, k)
	})
}

type reAlt struct{ branches []reNode }

func (n *reAlt) match(st *reState, pos int, k func(int) bool) bool {
	for _, b := range n.branches {
		saved := append([]int(nil), st.groups...)
		if b.match(st, pos, k) {
			return true
		}
		copy(st.groups, saved)
	}
	return false
}

type reRepeat struct {
	node       reNode
	min, max   int
	greedy     bool
	possessive bool
}

func (n *reRepeat) match(st *reState, pos int, k func(int) bool) bool {
	if n.possessive {
		p := pos
		count := 0
		for count < n.max {
			advanced := false
			n.node.match(st, p, func(np int) bool {
				if np == p {
					return false
				}
				p = np
				advanced = true
				return true
			})
			if !advanced {
				break
			}
			count++
		}
		if count < n.min {
			return false
		}
		return k(p)
	}
	var try func(count, p int) bool
	try = func(count, p int) bool {
		if n.greedy {
			if count < n.max {
				saved := append([]int(nil), st.groups...)
				if n.node.match(st, p, func(np int) bool {
					if np == p {
						return false
					}
					return try(count+1, np)
				}) {
					return true
				}
				copy(st.groups, saved)
			}
			if count >= n.min {
				return k(p)
			}
			return false
		}
		if count >= n.min && k(p) {
			return true
		}
		if count < n.max {
			saved := append([]int(nil), st.groups...)
			if n.node.match(st, p, func(np int) bool {
				if np == p {
					return false
				}
				return try(count+1, np)
			}) {
				return true
			}
			copy(st.groups, saved)
		}
		return false
	}
	return try(0, pos)
}

type reGroup struct {
	idx  int
	node reNode
}

func (n *reGroup) match(st *reState, pos int, k func(int) bool) bool {
	oldStart, oldEnd := st.groups[2*n.idx], st.groups[2*n.idx+1]
	ok := n.node.match(st, pos, func(np int) bool {
		prevS, prevE := st.groups[2*n.idx], st.groups[2*n.idx+1]
		st.groups[2*n.idx], st.groups[2*n.idx+1] = pos, np
		if k(np) {
			return true
		}
		st.groups[2*n.idx], st.groups[2*n.idx+1] = prevS, prevE
		return false
	})
	if !ok {
		st.groups[2*n.idx], st.groups[2*n.idx+1] = oldStart, oldEnd
	}
	return ok
}

type reBackref struct {
	idx  int
	fold bool
}

func (n *reBackref) match(st *reState, pos int, k func(int) bool) bool {
	s, e := st.groups[2*n.idx], st.groups[2*n.idx+1]
	if s < 0 || e < 0 {
		return false
	}
	length := e - s
	if pos+length > len(st.input) {
		return false
	}
	for i := 0; i < length; i++ {
		a, b := st.input[pos+i], st.input[s+i]
		if n.fold {
			if foldRune(a) != foldRune(b) {
				return false
			}
		} else if a != b {
			return false
		}
	}
	return k(pos + length)
}

type reAnchor struct {
	kind      byte // '^', '$', 'A', 'Z', 'b', 'B'
	multiline bool
}

func isWordRune(c rune) bool { return matchClass('w', c, false) }

func (n *reAnchor) match(st *reState, pos int, k func(int) bool) bool {
	switch n.kind {
	case '^':
		if pos == 0 || (n.multiline && st.input[pos-1] == '\n') {
			return k(pos)
		}
		return false
	case '$':
		if pos == len(st.input) ||
			(pos == len(st.input)-1 && st.input[pos] == '\n') ||
			(n.multiline && pos < len(st.input) && st.input[pos] == '\n') {
			return k(pos)
		}
		return false
	case 'A':
		if pos == 0 {
			return k(pos)
		}
		return false
	case 'Z':
		if pos == len(st.input) {
			return k(pos)
		}
		return false
	case 'b', 'B':
		before := pos > 0 && isWordRune(st.input[pos-1])
		after := pos < len(st.input) && isWordRune(st.input[pos])
		atBoundary := before != after
		if (n.kind == 'b') == atBoundary {
			return k(pos)
		}
		return false
	}
	return false
}

type reLook struct {
	node   reNode
	negate bool
	behind bool
	width  int // fixed width for lookbehind
}

func (n *reLook) match(st *reState, pos int, k func(int) bool) bool {
	saved := append([]int(nil), st.groups...)
	var found bool
	if n.behind {
		start := pos - n.width
		if start >= 0 {
			found = n.node.match(st, start, func(np int) bool { return np == pos })
		}
	} else {
		found = n.node.match(st, pos, func(np int) bool { return true })
	}
	if n.negate {
		copy(st.groups, saved)
		if found {
			return false
		}
		return k(pos)
	}
	if !found {
		copy(st.groups, saved)
		return false
	}
	if k(pos) {
		return true
	}
	copy(st.groups, saved)
	return false
}

// ---------------------------------------------------------------- compiler

type reParser struct {
	pat        string
	src        []rune
	pos        int
	flags      int
	groupCount int
	groupNames map[string]int
	seenAtom   bool
}

type pyRegex struct {
	pattern    string
	flags      int
	root       reNode
	groupCount int
	groupNames map[string]int
}

func reCompile(pattern string, flags int) *pyRegex {
	p := &reParser{pat: pattern, src: []rune(pattern), flags: flags, groupNames: map[string]int{}}
	node := p.parseAlt(true)
	if p.pos < len(p.src) {
		if p.src[p.pos] == ')' {
			reError("unbalanced parenthesis", pattern, p.pos)
		}
		reError("unexpected end of pattern", pattern, p.pos)
	}
	return &pyRegex{pattern: pattern, flags: p.flags, root: node,
		groupCount: p.groupCount, groupNames: p.groupNames}
}

func (p *reParser) parseAlt(top bool) reNode {
	branches := []reNode{p.parseSeq(top)}
	for p.pos < len(p.src) && p.src[p.pos] == '|' {
		p.pos++
		branches = append(branches, p.parseSeq(top))
	}
	if len(branches) == 1 {
		return branches[0]
	}
	return &reAlt{branches: branches}
}

func (p *reParser) parseSeq(top bool) reNode {
	var nodes []reNode
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '|' || c == ')' {
			break
		}
		n := p.parseQuantified(&nodes)
		if n != nil {
			nodes = append(nodes, n)
		}
	}
	return &reSeq{nodes: nodes}
}

// parseQuantified parses one atom plus any quantifier that follows it.
func (p *reParser) parseQuantified(prev *[]reNode) reNode {
	start := p.pos
	atom := p.parseAtom()
	if atom == nil {
		return nil
	}
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		var min, max int
		qStart := p.pos
		switch c {
		case '*':
			min, max = 0, reMaxRepeat
			p.pos++
		case '+':
			min, max = 1, reMaxRepeat
			p.pos++
		case '?':
			min, max = 0, 1
			p.pos++
		case '{':
			m, mx, ok := p.tryParseBrace()
			if !ok {
				return atom
			}
			min, max = m, mx
			if min > max {
				reError("min repeat greater than max repeat", p.pat, qStart)
			}
		default:
			return atom
		}
		if !isRepeatable(atom) {
			reError("nothing to repeat", p.pat, start)
		}
		if _, ok := atom.(*reRepeat); ok {
			reError("multiple repeat", p.pat, qStart)
		}
		greedy := true
		possessive := false
		if p.pos < len(p.src) {
			if p.src[p.pos] == '?' {
				greedy = false
				p.pos++
			} else if p.src[p.pos] == '+' {
				possessive = true
				p.pos++
			}
		}
		atom = &reRepeat{node: atom, min: min, max: max, greedy: greedy, possessive: possessive}
	}
	return atom
}

func isRepeatable(n reNode) bool {
	switch t := n.(type) {
	case *reAnchor:
		return false
	case *reSeq:
		if len(t.nodes) == 0 {
			return false
		}
	}
	return true
}

func (p *reParser) tryParseBrace() (int, int, bool) {
	save := p.pos
	p.pos++ // consume {
	readNum := func() (int, bool) {
		s := p.pos
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
		if s == p.pos {
			return 0, false
		}
		n, _ := strconv.Atoi(string(p.src[s:p.pos]))
		return n, true
	}
	min, hasMin := readNum()
	max := min
	hasMax := hasMin
	if p.pos < len(p.src) && p.src[p.pos] == ',' {
		p.pos++
		max, hasMax = readNum()
		if !hasMax {
			max = reMaxRepeat
			hasMax = true
		}
		if !hasMin {
			min = 0
		}
	}
	if (!hasMin && !hasMax) || p.pos >= len(p.src) || p.src[p.pos] != '}' {
		p.pos = save
		return 0, 0, false
	}
	p.pos++ // consume }
	return min, max, true
}

func (p *reParser) ignoreCase() bool { return p.flags&reIgnoreCase != 0 }

func (p *reParser) asciiOnly() bool { return p.flags&reASCII != 0 }

func (p *reParser) parseAtom() reNode {
	if p.flags&reVerbose != 0 {
		for p.pos < len(p.src) {
			c := p.src[p.pos]
			if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f' {
				p.pos++
				continue
			}
			if c == '#' {
				for p.pos < len(p.src) && p.src[p.pos] != '\n' {
					p.pos++
				}
				continue
			}
			break
		}
		if p.pos >= len(p.src) {
			return &reSeq{}
		}
		if p.src[p.pos] == '|' || p.src[p.pos] == ')' {
			return &reSeq{}
		}
	}
	c := p.src[p.pos]
	switch c {
	case '^':
		p.pos++
		return &reAnchor{kind: '^', multiline: p.flags&reMultiline != 0}
	case '$':
		p.pos++
		return &reAnchor{kind: '$', multiline: p.flags&reMultiline != 0}
	case '.':
		p.pos++
		return &reAny{dotAll: p.flags&reDotAll != 0}
	case '*', '+':
		reError("nothing to repeat", p.pat, p.pos)
	case '?':
		reError("nothing to repeat", p.pat, p.pos)
	case '[':
		return p.parseClass()
	case '(':
		return p.parseGroup()
	case '\\':
		return p.parseEscape()
	}
	p.pos++
	return &reLit{r: c, fold: p.ignoreCase()}
}

func (p *reParser) parseGroup() reNode {
	open := p.pos
	p.pos++ // (
	if p.pos < len(p.src) && p.src[p.pos] == '?' {
		p.pos++
		if p.pos >= len(p.src) {
			reError("unexpected end of pattern", p.pat, p.pos)
		}
		switch p.src[p.pos] {
		case ':':
			p.pos++
			node := p.parseAlt(false)
			p.expectClose(open)
			return node
		case '=':
			p.pos++
			node := p.parseAlt(false)
			p.expectClose(open)
			return &reLook{node: node}
		case '!':
			p.pos++
			node := p.parseAlt(false)
			p.expectClose(open)
			return &reLook{node: node, negate: true}
		case '#':
			for p.pos < len(p.src) && p.src[p.pos] != ')' {
				p.pos++
			}
			if p.pos >= len(p.src) {
				reError("missing ), unterminated comment", p.pat, open)
			}
			p.pos++
			return nil
		case '<':
			p.pos++
			if p.pos < len(p.src) && (p.src[p.pos] == '=' || p.src[p.pos] == '!') {
				neg := p.src[p.pos] == '!'
				p.pos++
				node := p.parseAlt(false)
				p.expectClose(open)
				w, ok := fixedWidth(node)
				if !ok {
					reError("look-behind requires fixed-width pattern", p.pat, p.pos)
				}
				return &reLook{node: node, negate: neg, behind: true, width: w}
			}
			name := p.parseGroupName('>')
			idx := p.newGroup(name, open)
			node := p.parseAlt(false)
			p.expectClose(open)
			return &reGroup{idx: idx, node: node}
		case 'P':
			p.pos++
			if p.pos < len(p.src) && p.src[p.pos] == '<' {
				p.pos++
				name := p.parseGroupName('>')
				idx := p.newGroup(name, open)
				node := p.parseAlt(false)
				p.expectClose(open)
				return &reGroup{idx: idx, node: node}
			}
			if p.pos < len(p.src) && p.src[p.pos] == '=' {
				p.pos++
				start := p.pos
				name := p.parseGroupName(')')
				idx, ok := p.groupNames[name]
				if !ok {
					reError("unknown group name '"+name+"'", p.pat, start)
				}
				return &reBackref{idx: idx, fold: p.ignoreCase()}
			}
			reError("unknown extension ?P"+string(p.src[p.pos:p.pos+1]), p.pat, p.pos-2)
		default:
			// inline flags
			start := p.pos
			add := 0
			for p.pos < len(p.src) {
				ch := p.src[p.pos]
				f, ok := flagChar(ch)
				if !ok {
					break
				}
				add |= f
				p.pos++
			}
			if p.pos < len(p.src) && p.src[p.pos] == ')' {
				if start == 0 || !p.seenAtom {
					p.flags |= add
					p.pos++
					return nil
				}
				reError("global flags not at the start of the expression", p.pat, open)
			}
			if p.pos < len(p.src) && p.src[p.pos] == ':' {
				p.pos++
				savedFlags := p.flags
				p.flags |= add
				node := p.parseAlt(false)
				p.flags = savedFlags
				p.expectClose(open)
				return node
			}
			reError("missing -, : or )", p.pat, p.pos)
		}
	}
	idx := p.newGroup("", open)
	p.seenAtom = true
	node := p.parseAlt(false)
	p.expectClose(open)
	return &reGroup{idx: idx, node: node}
}

func flagChar(c rune) (int, bool) {
	switch c {
	case 'i':
		return reIgnoreCase, true
	case 'L':
		return reLocale, true
	case 'm':
		return reMultiline, true
	case 's':
		return reDotAll, true
	case 'x':
		return reVerbose, true
	case 'a':
		return reASCII, true
	case 'u':
		return reUnicode, true
	}
	return 0, false
}

func (p *reParser) expectClose(open int) {
	if p.pos >= len(p.src) || p.src[p.pos] != ')' {
		reError("missing ), unterminated subpattern", p.pat, open)
	}
	p.pos++
}

func (p *reParser) parseGroupName(end rune) string {
	start := p.pos
	for p.pos < len(p.src) && p.src[p.pos] != end {
		p.pos++
	}
	if p.pos >= len(p.src) {
		reError("missing "+string(end)+", unterminated name", p.pat, start)
	}
	name := string(p.src[start:p.pos])
	p.pos++
	if name == "" {
		reError("missing group name", p.pat, start)
	}
	if !isValidGroupName(name) {
		reError("bad character in group name '"+name+"'", p.pat, start)
	}
	return name
}

func isValidGroupName(name string) bool {
	for i, r := range name {
		if r == '_' || unicode.IsLetter(r) {
			continue
		}
		if i > 0 && unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return true
}

func (p *reParser) newGroup(name string, pos int) int {
	p.groupCount++
	idx := p.groupCount
	if name != "" {
		if prev, ok := p.groupNames[name]; ok {
			reError("redefinition of group name '"+name+"' as group "+strconv.Itoa(idx)+
				"; was group "+strconv.Itoa(prev), p.pat, pos)
		}
		p.groupNames[name] = idx
	}
	p.seenAtom = true
	return idx
}

func (p *reParser) parseClass() reNode {
	open := p.pos
	p.pos++ // [
	cl := &reClass{fold: p.ignoreCase(), ascii: p.asciiOnly()}
	if p.pos < len(p.src) && p.src[p.pos] == '^' {
		cl.negate = true
		p.pos++
	}
	first := true
	for {
		if p.pos >= len(p.src) {
			reError("unterminated character set", p.pat, open)
		}
		c := p.src[p.pos]
		if c == ']' && !first {
			p.pos++
			return cl
		}
		first = false
		if c == ']' {
			p.pos++
			cl.ranges = append(cl.ranges, reRange{']', ']'})
			continue
		}
		var lo rune
		if c == '\\' {
			esc, isClass, clChar := p.parseClassEscape()
			if isClass {
				cl.classes = append(cl.classes, clChar)
				continue
			}
			lo = esc
		} else {
			lo = c
			p.pos++
		}
		if p.pos+1 < len(p.src) && p.src[p.pos] == '-' && p.src[p.pos+1] != ']' {
			dashPos := p.pos
			p.pos++
			var hi rune
			if p.src[p.pos] == '\\' {
				esc, isClass, _ := p.parseClassEscape()
				if isClass {
					reError("bad character range", p.pat, dashPos)
				}
				hi = esc
			} else {
				hi = p.src[p.pos]
				p.pos++
			}
			if hi < lo {
				reError("bad character range "+string(lo)+"-"+string(hi), p.pat, dashPos-1)
			}
			cl.ranges = append(cl.ranges, reRange{lo, hi})
			continue
		}
		cl.ranges = append(cl.ranges, reRange{lo, lo})
	}
}

// parseClassEscape handles an escape inside a character class.
func (p *reParser) parseClassEscape() (rune, bool, byte) {
	start := p.pos
	p.pos++ // backslash
	if p.pos >= len(p.src) {
		reError("bad escape (end of pattern)", p.pat, start)
	}
	c := p.src[p.pos]
	switch c {
	case 'd', 'D', 'w', 'W', 's', 'S':
		p.pos++
		return 0, true, byte(c)
	case 'b':
		p.pos++
		return '\b', false, 0
	}
	return p.parseLiteralEscape(start), false, 0
}

func (p *reParser) parseLiteralEscape(start int) rune {
	c := p.src[p.pos]
	p.pos++
	switch c {
	case 'a':
		return 7
	case 'f':
		return 12
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	case 'v':
		return 11
	case '0':
		return 0
	case 'x':
		if p.pos+2 > len(p.src) {
			reError("incomplete escape \\x", p.pat, start)
		}
		v, err := strconv.ParseInt(string(p.src[p.pos:p.pos+2]), 16, 32)
		if err != nil {
			reError("incomplete escape \\x"+string(p.src[p.pos:]), p.pat, start)
		}
		p.pos += 2
		return rune(v)
	case 'u':
		if p.pos+4 > len(p.src) {
			reError("incomplete escape \\u", p.pat, start)
		}
		v, err := strconv.ParseInt(string(p.src[p.pos:p.pos+4]), 16, 32)
		if err != nil {
			reError("incomplete escape \\u", p.pat, start)
		}
		p.pos += 4
		return rune(v)
	case 'U':
		if p.pos+8 > len(p.src) {
			reError("incomplete escape \\U", p.pat, start)
		}
		v, err := strconv.ParseInt(string(p.src[p.pos:p.pos+8]), 16, 32)
		if err != nil {
			reError("incomplete escape \\U", p.pat, start)
		}
		p.pos += 8
		return rune(v)
	}
	if unicode.IsLetter(c) || unicode.IsDigit(c) {
		reError("bad escape \\"+string(c), p.pat, start)
	}
	return c
}

func (p *reParser) parseEscape() reNode {
	start := p.pos
	p.pos++ // backslash
	if p.pos >= len(p.src) {
		reError("bad escape (end of pattern)", p.pat, start)
	}
	c := p.src[p.pos]
	switch c {
	case 'd', 'D', 'w', 'W', 's', 'S':
		p.pos++
		return &reClass{classes: []byte{byte(c)}, ascii: p.asciiOnly(), fold: false}
	case 'A':
		p.pos++
		return &reAnchor{kind: 'A'}
	case 'Z':
		p.pos++
		return &reAnchor{kind: 'Z'}
	case 'b':
		p.pos++
		return &reAnchor{kind: 'b'}
	case 'B':
		p.pos++
		return &reAnchor{kind: 'B'}
	}
	if c >= '1' && c <= '9' {
		numStart := p.pos
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
			if p.pos-numStart >= 2 {
				break
			}
		}
		n, _ := strconv.Atoi(string(p.src[numStart:p.pos]))
		if n > p.groupCount {
			reError("invalid group reference "+strconv.Itoa(n), p.pat, numStart)
		}
		return &reBackref{idx: n, fold: p.ignoreCase()}
	}
	r := p.parseLiteralEscape(start)
	return &reLit{r: r, fold: p.ignoreCase()}
}

func fixedWidth(n reNode) (int, bool) {
	switch t := n.(type) {
	case *reLit:
		return 1, true
	case *reClass:
		return 1, true
	case *reAny:
		return 1, true
	case *reSeq:
		total := 0
		for _, c := range t.nodes {
			w, ok := fixedWidth(c)
			if !ok {
				return 0, false
			}
			total += w
		}
		return total, true
	case *reGroup:
		return fixedWidth(t.node)
	case *reAlt:
		w, ok := fixedWidth(t.branches[0])
		if !ok {
			return 0, false
		}
		for _, b := range t.branches[1:] {
			w2, ok := fixedWidth(b)
			if !ok || w2 != w {
				return 0, false
			}
		}
		return w, true
	case *reAnchor:
		return 0, true
	case *reRepeat:
		if t.min == t.max {
			w, ok := fixedWidth(t.node)
			if !ok {
				return 0, false
			}
			return w * t.min, true
		}
		return 0, false
	}
	return 0, false
}

// ---------------------------------------------------------------- matching

type reMatch struct {
	groups []int
	input  []rune
	re     *pyRegex
}

// run applies the pattern in the given mode: "match", "search" or
// "fullmatch".
func (r *pyRegex) run(s string, mode string) *reMatch {
	input := []rune(s)
	st := &reState{input: input, flags: r.flags}
	n := r.groupCount + 1
	starts := 0
	last := len(input)
	if mode == "match" || mode == "fullmatch" {
		last = 0
	}
	for start := starts; start <= last; start++ {
		st.groups = make([]int, 2*n)
		for i := range st.groups {
			st.groups[i] = -1
		}
		end := -1
		ok := r.root.match(st, start, func(np int) bool {
			if mode == "fullmatch" && np != len(input) {
				return false
			}
			end = np
			return true
		})
		if ok {
			st.groups[0], st.groups[1] = start, end
			return &reMatch{groups: st.groups, input: input, re: r}
		}
	}
	return nil
}

// groupDict is match.groupdict(); values follow the target's type.
func (m *reMatch) groupDict(target Value) map[string]Value {
	out := map[string]Value{}
	_, isBytes := target.(*pyBytes)
	for name, idx := range m.re.groupNames {
		s, e := m.groups[2*idx], m.groups[2*idx+1]
		if s < 0 || e < 0 {
			out[name] = None()
			continue
		}
		text := string(m.input[s:e])
		if isBytes {
			out[name] = &pyBytes{[]byte(text)}
		} else {
			out[name] = str(text)
		}
	}
	return out
}
