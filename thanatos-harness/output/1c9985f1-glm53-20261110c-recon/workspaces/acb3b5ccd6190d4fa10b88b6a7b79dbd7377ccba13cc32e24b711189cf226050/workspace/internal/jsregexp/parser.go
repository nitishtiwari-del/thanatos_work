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

import (
	"fmt"
	"strings"

	"github.com/validatorjs/validator/internal/jsunicode"
)

// SyntaxError describes a rejected pattern or flag string, with the exact
// message the JavaScript runtime produces.
type SyntaxError struct{ msg string }

func (e *SyntaxError) Error() string { return e.msg }

// Group kinds.
const (
	gCapture = iota
	gNonCapture
	gLookahead
	gNegLookahead
	gLookbehind
	gNegLookbehind
)

// Assertion kinds.
const (
	aCaret = iota
	aDollar
	aWordBoundary
	aNotWordBoundary
)

type node interface{ reverse() node }

type nEmpty struct{}
type nChar struct{ cp uint32 }
type nClass struct{ set *charSet }
type nDot struct{}
type nAssert struct{ kind int }
type nGroup struct {
	kind int
	idx  int
	body node
	rev  node
}
type nBackref struct{ idx int }
type nRepeat struct {
	child        node
	min, max     int64
	greedy       bool
	capLo, capHi int
}
type nSeq struct{ items []node }
type nAlt struct{ alts []node }

// nPatch is a placeholder whose content is decided after the whole pattern
// has been read: a backreference number or name may name a group that is
// still to come.
type nPatch struct{ inner node }

func (n *nEmpty) reverse() node   { return n }
func (n *nChar) reverse() node    { return n }
func (n *nClass) reverse() node   { return n }
func (n *nDot) reverse() node     { return n }
func (n *nAssert) reverse() node  { return n }
func (n *nBackref) reverse() node { return n }
func (n *nPatch) reverse() node   { return &nPatch{inner: n.inner.reverse()} }
func (n *nSeq) reverse() node {
	rev := make([]node, 0, len(n.items))
	for i := len(n.items) - 1; i >= 0; i-- {
		rev = append(rev, n.items[i].reverse())
	}
	return &nSeq{items: rev}
}
func (n *nAlt) reverse() node {
	rev := make([]node, 0, len(n.alts))
	for _, a := range n.alts {
		rev = append(rev, a.reverse())
	}
	return &nAlt{alts: rev}
}
func (n *nGroup) reverse() node {
	switch n.kind {
	case gLookahead, gNegLookahead, gLookbehind, gNegLookbehind:
		// Lookarounds keep their own direction, so the node is shared.
		return n
	}
	return &nGroup{kind: n.kind, idx: n.idx, body: n.body.reverse()}
}
func (n *nRepeat) reverse() node {
	return &nRepeat{child: n.child.reverse(), min: n.min, max: n.max, greedy: n.greedy,
		capLo: n.capLo, capHi: n.capHi}
}

// RegExp is a compiled ECMAScript regular expression. Matching works over
// UTF-16 code units, as JavaScript strings do.
type RegExp struct {
	Source  string // the pattern as RegExp.prototype.source reports it
	Flags   string
	f       flags
	prog    node
	nCaps   int
	nameIdx map[string]int
	last    int
}

type flags struct {
	global, ignoreCase, multiline, dotAll, unicode, sticky, indices bool
}

// New compiles pattern with the given flags, which may be empty. The error is
// a *SyntaxError carrying the runtime's message.
func New(pattern []uint16, flagsStr string) (*RegExp, error) {
	r := &RegExp{Source: escapeSource(pattern)}
	if err := r.setFlags(flagsStr); err != nil {
		return nil, err
	}
	p := &parser{pat: pattern, re: r, u: r.f.unicode, i: r.f.ignoreCase}
	prog, err := p.parse()
	if err != nil {
		return nil, err
	}
	if err := p.resolve(); err != nil {
		return nil, err
	}
	r.prog = prog
	r.nCaps = p.nCaps
	r.nameIdx = p.names
	return r, nil
}

func escapeSource(pattern []uint16) string {
	if len(pattern) == 0 {
		return "(?:)"
	}
	var b strings.Builder
	for _, u := range pattern {
		switch u {
		case '/':
			b.WriteString(`\/`)
		case '\\':
			b.WriteRune('\\')
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case 0x2028:
			b.WriteString(`\u2028`)
		case 0x2029:
			b.WriteString(`\u2029`)
		default:
			b.WriteRune(rune(u))
		}
	}
	return b.String()
}

func (r *RegExp) setFlags(s string) error {
	seen := map[byte]bool{}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case 'g', 'i', 'm', 's', 'u', 'y', 'd':
			if seen[c] {
				return &SyntaxError{fmt.Sprintf("Invalid flags supplied to RegExp constructor '%s'", s)}
			}
			seen[c] = true
			b.WriteByte(c)
		default:
			return &SyntaxError{fmt.Sprintf("Invalid flags supplied to RegExp constructor '%s'", s)}
		}
	}
	r.Flags = b.String()
	r.f.global = seen['g']
	r.f.ignoreCase = seen['i']
	r.f.multiline = seen['m']
	r.f.dotAll = seen['s']
	r.f.unicode = seen['u']
	r.f.sticky = seen['y']
	r.f.indices = seen['d']
	return nil
}

func (r *RegExp) syntaxErr(detail string) error {
	return &SyntaxError{fmt.Sprintf("Invalid regular expression: /%s/%s: %s", r.Source, r.Flags, detail)}
}

// pending records an escape whose meaning depends on groups still to come.
type pending struct {
	kind string // "decimal", "name" or "bareK"
	node *nPatch
	num  int64    // for a decimal escape
	name string   // for a named reference
	lit  []uint16 // the literal text of a named reference
	pos  int      // where the escape started
}

type parser struct {
	pat        []uint16
	pos        int
	u, i       bool
	nCaps      int
	names      map[string]int
	pending    []pending
	lookbehind []*nGroup
	re         *RegExp
}

func (p *parser) err(detail string) error { return p.re.syntaxErr(detail) }

func (p *parser) peek(off int) (uint16, bool) {
	if p.pos+off < len(p.pat) {
		return p.pat[p.pos+off], true
	}
	return 0, false
}

func (p *parser) parse() (node, error) {
	n, err := p.parseDisjunction()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.pat) {
		return nil, p.err("Unmatched ')'")
	}
	return n, nil
}

// resolve settles the escapes that may look forward: backreference numbers,
// named references, and the bodies of lookbehind groups.
func (p *parser) resolve() error {
	for _, pend := range p.pending {
		switch pend.kind {
		case "decimal":
			if pend.num >= 1 && pend.num <= int64(p.nCaps) {
				pend.node.inner = &nBackref{idx: int(pend.num)}
				continue
			}
			if p.u {
				return p.re.syntaxErr("Invalid escape")
			}
			pend.node.inner = p.octalOrIdentity(p.pat, pend.pos)
		case "name", "uref":
			if idx, ok := p.names[pend.name]; ok {
				pend.node.inner = &nBackref{idx: idx}
				continue
			}
			if p.u || len(p.names) > 0 {
				return p.re.syntaxErr("Invalid named capture referenced")
			}
			// Without any named group the reference is literal text.
			pend.node.inner = p.litSeq(pend.lit)
		case "bareK":
			if len(p.names) > 0 {
				return p.re.syntaxErr("Invalid named reference")
			}
			pend.node.inner = &nChar{cp: 'k'}
		}
	}
	// The lookbehind bodies can only be reversed now, when every reference has
	// been settled.
	for _, g := range p.lookbehind {
		g.rev = g.body.reverse()
	}
	return nil
}

// litSeq builds a sequence of literal code units.
func (p *parser) litSeq(us []uint16) node {
	var items []node
	for _, u := range us {
		items = append(items, p.literalUnit(u))
	}
	if len(items) == 1 {
		return items[0]
	}
	return &nSeq{items: items}
}

// octalOrIdentity builds the legacy octal escape (or identity digit) for a
// decimal escape at pos that does not name a group. The digits that the octal
// escape does not consume stay in the pattern as literals.
func (p *parser) octalOrIdentity(pat []uint16, pos int) node {
	end := pos
	for end < len(pat) && pat[end] >= '0' && pat[end] <= '9' {
		end++
	}
	c := pat[pos]
	var items []node
	if c == '8' || c == '9' {
		items = append(items, p.literalUnit(c))
		for i := pos + 1; i < end; i++ {
			items = append(items, p.literalUnit(pat[i]))
		}
	} else {
		v := uint16(0)
		i := pos
		digits := 0
		for i < end && digits < 3 {
			d := pat[i]
			if d < '0' || d > '7' {
				break
			}
			nv := v*8 + (d - '0')
			if nv > 0xFF {
				break
			}
			v = nv
			i++
			digits++
		}
		items = append(items, p.literalUnit(v))
		for ; i < end; i++ {
			items = append(items, p.literalUnit(pat[i]))
		}
	}
	if len(items) == 1 {
		return items[0]
	}
	return &nSeq{items: items}
}

func (p *parser) parseDisjunction() (node, error) {
	first, err := p.parseAlternative()
	if err != nil {
		return nil, err
	}
	alts := []node{first}
	for {
		c, ok := p.peek(0)
		if !ok || c != '|' {
			break
		}
		p.pos++
		a, err := p.parseAlternative()
		if err != nil {
			return nil, err
		}
		alts = append(alts, a)
	}
	if len(alts) == 1 {
		return first, nil
	}
	return &nAlt{alts: alts}, nil
}

func (p *parser) parseAlternative() (node, error) {
	var items []node
	for {
		c, ok := p.peek(0)
		if !ok || c == '|' || c == ')' {
			break
		}
		t, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	if len(items) == 0 {
		return &nEmpty{}, nil
	}
	if len(items) == 1 {
		return items[0], nil
	}
	return &nSeq{items: items}, nil
}

func (p *parser) parseTerm() (node, error) {
	c, _ := p.peek(0)
	switch c {
	case '^':
		p.pos++
		return p.checkQuantAfter(&nAssert{kind: aCaret}, true)
	case '$':
		p.pos++
		return p.checkQuantAfter(&nAssert{kind: aDollar}, true)
	case '\\':
		if c2, ok := p.peek(1); ok && (c2 == 'b' || c2 == 'B') {
			p.pos += 2
			kind := aWordBoundary
			if c2 == 'B' {
				kind = aNotWordBoundary
			}
			return p.checkQuantAfter(&nAssert{kind: kind}, true)
		}
	}
	atom, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	return p.checkQuantAfter(atom, false)
}

// checkQuantAfter parses an optional quantifier after atom, reporting the
// error the runtime gives when the atom cannot be quantified.
func (p *parser) checkQuantAfter(atom node, assertion bool) (node, error) {
	save := p.pos
	q, has, err := p.parseQuantifier()
	if err != nil {
		return nil, err
	}
	if !has {
		p.pos = save
		return atom, nil
	}
	if assertion {
		return nil, p.err("Nothing to repeat")
	}
	if _, ok := atom.(*nRepeat); ok {
		return nil, p.err("Nothing to repeat")
	}
	if g, ok := atom.(*nGroup); ok {
		switch g.kind {
		case gLookahead:
			if p.u {
				return nil, p.err("Invalid quantifier")
			}
		case gLookbehind, gNegLookbehind:
			return nil, p.err("Invalid quantifier")
		}
	}
	lo, hi := captureRange(atom)
	return &nRepeat{child: atom, min: q.min, max: q.max, greedy: q.greedy, capLo: lo, capHi: hi}, nil
}

// captureRange reports the range of capture indices inside n.
func captureRange(n node) (lo, hi int) {
	lo, hi = -1, -1
	var walk func(n node)
	walk = func(n node) {
		switch t := n.(type) {
		case *nGroup:
			if t.kind == gCapture {
				if lo < 0 || t.idx < lo {
					lo = t.idx
				}
			}
			if t.idx > hi {
				hi = t.idx
			}
			walk(t.body)
		case *nSeq:
			for _, it := range t.items {
				walk(it)
			}
		case *nAlt:
			for _, a := range t.alts {
				walk(a)
			}
		case *nRepeat:
			walk(t.child)
		case *nPatch:
			walk(t.inner)
		}
	}
	walk(n)
	if lo < 0 {
		return 0, 0
	}
	return lo, hi
}

type quant struct {
	min, max int64
	greedy   bool
}

const infMax = int64(1) << 53

// parseQuantifier parses *, +, ?, {n}, {n,} or {n,m}, each with an optional
// lazy '?' suffix.
func (p *parser) parseQuantifier() (q quant, has bool, err error) {
	c, ok := p.peek(0)
	if !ok {
		return quant{}, false, nil
	}
	switch c {
	case '*':
		p.pos++
		q.min, q.max = 0, infMax
	case '+':
		p.pos++
		q.min, q.max = 1, infMax
	case '?':
		p.pos++
		q.min, q.max = 0, 1
	case '{':
		save := p.pos
		p.pos++
		min, max, found, e := p.parseBraceQuant()
		if e != nil {
			return quant{}, false, e
		}
		if !found {
			p.pos = save
			if p.u {
				return quant{}, false, p.err("Incomplete quantifier")
			}
			return quant{}, false, nil
		}
		q.min, q.max = min, max
	default:
		return quant{}, false, nil
	}
	q.greedy = true
	if c2, ok := p.peek(0); ok && c2 == '?' {
		p.pos++
		q.greedy = false
	}
	return q, true, nil
}

// looksLikeQuant reports whether the '{' at the current position begins a
// well-formed quantifier body, which V8 rejects as "Nothing to repeat" when no
// atom precedes it.
func (p *parser) looksLikeQuant() bool {
	i := p.pos + 1
	digits := func() int {
		n := 0
		for i < len(p.pat) && p.pat[i] >= '0' && p.pat[i] <= '9' {
			i++
			n++
		}
		return n
	}
	if digits() == 0 {
		return false
	}
	if i >= len(p.pat) {
		return false
	}
	if p.pat[i] == '}' {
		return true
	}
	if p.pat[i] != ',' {
		return false
	}
	i++
	if i < len(p.pat) && p.pat[i] == '}' {
		return true
	}
	if digits() == 0 {
		return false
	}
	return i < len(p.pat) && p.pat[i] == '}'
}

func (p *parser) parseBraceQuant() (min, max int64, found bool, err error) {
	d, ok := p.readDecimal()
	if !ok {
		return 0, 0, false, nil
	}
	min, max = d, d
	c, has := p.peek(0)
	if !has {
		return 0, 0, false, nil
	}
	if c != ',' {
		if c != '}' {
			return 0, 0, false, nil
		}
		p.pos++
		return min, max, true, nil
	}
	p.pos++
	if c2, has := p.peek(0); has && c2 == '}' {
		p.pos++
		return min, infMax, true, nil
	}
	d2, ok := p.readDecimal()
	if !ok {
		return 0, 0, false, nil
	}
	max = d2
	c3, has := p.peek(0)
	if !has || c3 != '}' {
		return 0, 0, false, nil
	}
	p.pos++
	if min > max {
		return 0, 0, false, p.err("numbers out of order in {} quantifier")
	}
	return min, max, true, nil
}

func (p *parser) readDecimal() (int64, bool) {
	start := p.pos
	for {
		c, ok := p.peek(0)
		if !ok || c < '0' || c > '9' {
			break
		}
		p.pos++
	}
	if p.pos == start {
		return 0, false
	}
	var v int64
	for _, c := range p.pat[start:p.pos] {
		v = v*10 + int64(c-'0')
		if v > infMax {
			v = infMax
		}
	}
	return v, true
}

func (p *parser) parseAtom() (node, error) {
	c, ok := p.peek(0)
	if !ok {
		return nil, p.err("Nothing to repeat")
	}
	switch c {
	case '.':
		p.pos++
		return &nDot{}, nil
	case '[':
		return p.parseClass()
	case '(':
		return p.parseGroup()
	case ']':
		if p.u {
			return nil, p.err("Lone quantifier brackets")
		}
		p.pos++
		return p.literalUnit(c), nil
	case '}':
		if p.u {
			return nil, p.err("Lone quantifier brackets")
		}
		p.pos++
		return p.literalUnit(c), nil
	case '{':
		if p.looksLikeQuant() {
			return nil, p.err("Nothing to repeat")
		}
		if p.u {
			return nil, p.err("Lone quantifier brackets")
		}
		p.pos++
		return p.literalUnit(c), nil
	case '\\':
		return p.parseEscape()
	case '*', '+', '?':
		return nil, p.err("Nothing to repeat")
	case ')':
		return nil, p.err("Unmatched ')'")
	default:
		if p.u {
			return p.charOrClass(p.readPatternCodePoint()), nil
		}
		p.pos++
		return p.literalUnit(c), nil
	}
}

// literalUnit returns the node matching one code unit.
func (p *parser) literalUnit(c uint16) node {
	if p.i {
		if cls := jsunicode.CaseClassN(rune(c)); cls != nil {
			return &nClass{set: newSetFromRunes(cls)}
		}
	}
	return &nChar{cp: uint32(c)}
}

// readPatternCodePoint reads one code point, combining a surrogate pair.
func (p *parser) readPatternCodePoint() uint32 {
	c := p.pat[p.pos]
	if c >= 0xD800 && c <= 0xDBFF && p.pos+1 < len(p.pat) {
		c2 := p.pat[p.pos+1]
		if c2 >= 0xDC00 && c2 <= 0xDFFF {
			p.pos += 2
			return 0x10000 + (uint32(c)-0xD800)<<10 + (uint32(c2) - 0xDC00)
		}
	}
	p.pos++
	return uint32(c)
}

func (p *parser) parseGroup() (node, error) {
	p.pos++ // '('
	c, ok := p.peek(0)
	if !ok {
		return nil, p.err("Unterminated group")
	}
	if c != '?' {
		idx := p.nCaps + 1
		p.nCaps++
		body, err := p.parseGroupBody()
		if err != nil {
			return nil, err
		}
		return &nGroup{kind: gCapture, idx: idx, body: body}, nil
	}
	c2, ok := p.peek(1)
	if !ok {
		return nil, p.err("Invalid group")
	}
	switch c2 {
	case ':':
		p.pos += 2
		body, err := p.parseGroupBody()
		if err != nil {
			return nil, err
		}
		return &nGroup{kind: gNonCapture, body: body}, nil
	case '=':
		p.pos += 2
		body, err := p.parseGroupBody()
		if err != nil {
			return nil, err
		}
		return &nGroup{kind: gLookahead, body: body}, nil
	case '!':
		p.pos += 2
		body, err := p.parseGroupBody()
		if err != nil {
			return nil, err
		}
		return &nGroup{kind: gNegLookahead, body: body}, nil
	case '<':
		if c3, ok3 := p.peek(2); !ok3 {
			return nil, p.err("Invalid capture group name")
		} else if c3 == '=' || c3 == '!' {
			p.pos += 3
			kind := gLookbehind
			if c3 == '!' {
				kind = gNegLookbehind
			}
			body, err := p.parseGroupBody()
			if err != nil {
				return nil, err
			}
			g := &nGroup{kind: kind, body: body}
			p.lookbehind = append(p.lookbehind, g)
			return g, nil
		}
		p.pos += 2
		name, err := p.parseGroupName()
		if err != nil {
			return nil, err
		}
		if p.names == nil {
			p.names = map[string]int{}
		}
		if _, dup := p.names[name]; dup {
			return nil, p.err("Duplicate capture group name")
		}
		idx := p.nCaps + 1
		p.nCaps++
		p.names[name] = idx
		body, err := p.parseGroupBody()
		if err != nil {
			return nil, err
		}
		return &nGroup{kind: gCapture, idx: idx, body: body}, nil
	default:
		return nil, p.err("Invalid group")
	}
}

func (p *parser) parseGroupBody() (node, error) {
	body, err := p.parseDisjunction()
	if err != nil {
		return nil, err
	}
	if c, ok := p.peek(0); !ok || c != ')' {
		return nil, p.err("Unterminated group")
	}
	p.pos++
	return body, nil
}

// parseGroupName reads the name of a named capture group up to '>'.
func (p *parser) parseGroupName() (string, error) {
	var b []rune
	first := true
	for {
		c, ok := p.peek(0)
		if !ok {
			return "", p.err("Invalid capture group name")
		}
		if c == '>' {
			p.pos++
			break
		}
		r := rune(c)
		if p.u && c >= 0xD800 && c <= 0xDBFF {
			if c2, ok2 := p.peek(1); ok2 && c2 >= 0xDC00 && c2 <= 0xDFFF {
				r = rune(0x10000 + (uint32(c)-0xD800)<<10 + (uint32(c2) - 0xDC00))
				p.pos += 2
			} else {
				p.pos++
			}
		} else {
			p.pos++
		}
		if first {
			if !jsunicode.IsIDStart(r) && r != '$' && r != '_' {
				return "", p.err("Invalid capture group name")
			}
			first = false
		} else if !jsunicode.IsIDContinue(r) && r != '$' && r != '_' && r != 0x200C && r != 0x200D {
			return "", p.err("Invalid capture group name")
		}
		b = append(b, r)
	}
	if len(b) == 0 {
		return "", p.err("Invalid capture group name")
	}
	return string(b), nil
}
