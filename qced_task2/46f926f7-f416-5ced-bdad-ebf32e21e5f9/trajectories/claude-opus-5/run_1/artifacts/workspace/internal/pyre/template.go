// Package pyre reproduces the parts of Python's `re` module that the port
// needs: the parsing and expansion of a replacement template, as performed by
// `re.Match.expand()`.
package pyre

import (
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pystr"
)

// maxGroups mirrors re._parser.MAXGROUPS.
const maxGroups = 2147483647

// Item is one piece of a parsed replacement template: either a literal string
// or a reference to a capture group.
type Item struct {
	Literal string
	Group   int
	IsGroup bool
}

func reError(msg, pattern string, pos int) error {
	full := msg
	if pos >= 0 {
		full = msg + " at position " + strconv.Itoa(pos)
		rs := []rune(pattern)
		if pos <= len(rs) {
			nl := 0
			last := -1
			for i := 0; i < pos && i < len(rs); i++ {
				if rs[i] == '\n' {
					nl++
					last = i
				}
			}
			if nl > 0 {
				full += " (line " + strconv.Itoa(nl+1) + ", column " + strconv.Itoa(pos-last) + ")"
			}
		}
	}
	return &pylatexenc.BuiltinError{Class: "error", Message: full}
}

func indexError(msg string) error {
	return &pylatexenc.BuiltinError{Class: "IndexError", Message: msg}
}

type tokenizer struct {
	s       []rune
	src     string
	index   int
	next    string
	hasNext bool
}

func newTokenizer(src string) (*tokenizer, error) {
	t := &tokenizer{s: []rune(src), src: src}
	if err := t.advance(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *tokenizer) advance() error {
	index := t.index
	if index >= len(t.s) {
		t.next = ""
		t.hasNext = false
		return nil
	}
	ch := string(t.s[index])
	if t.s[index] == '\\' {
		index++
		if index >= len(t.s) {
			return reError("bad escape (end of pattern)", t.src, len(t.s)-1)
		}
		ch += string(t.s[index])
	}
	t.index = index + 1
	t.next = ch
	t.hasNext = true
	return nil
}

func (t *tokenizer) tell() int {
	return t.index - pystr.RuneLen(t.next)
}

func (t *tokenizer) get() (string, bool, error) {
	this := t.next
	ok := t.hasNext
	if err := t.advance(); err != nil {
		return "", false, err
	}
	return this, ok, nil
}

func (t *tokenizer) match(ch string) (bool, error) {
	if t.hasNext && t.next == ch {
		if err := t.advance(); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

func (t *tokenizer) getUntil(terminator, name string) (string, error) {
	result := ""
	for {
		c := t.next
		had := t.hasNext
		if err := t.advance(); err != nil {
			return "", err
		}
		if !had {
			if result == "" {
				return "", t.err("missing "+name, 0)
			}
			return "", t.err("missing "+terminator+", unterminated name", pystr.RuneLen(result))
		}
		if c == terminator {
			if result == "" {
				return "", t.err("missing "+name, 1)
			}
			break
		}
		result += c
	}
	return result, nil
}

func (t *tokenizer) err(msg string, offset int) error {
	return reError(msg, t.src, t.tell()-offset)
}

var escapes = map[byte]rune{
	'a':  '\a',
	'b':  '\b',
	'f':  '\f',
	'n':  '\n',
	'r':  '\r',
	't':  '\t',
	'v':  '\v',
	'\\': '\\',
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(s string) bool {
	return len(s) == 1 && s[0] >= '0' && s[0] <= '9'
}

func isOctDigit(c byte) bool { return c >= '0' && c <= '7' }

func isDecimalASCII(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// isIdentifier approximates Python's str.isidentifier().
func isIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !pystr.IsAlpha(r) && r != '_' {
				return false
			}
			continue
		}
		if !pystr.IsWord(r) {
			return false
		}
	}
	return true
}

// ParseTemplate implements re._parser.parse_template(): it turns a replacement
// template into a list of literals and group references.  `numGroups` is the
// number of capture groups of the pattern and `groupIndex` maps group names to
// their index.
func ParseTemplate(template string, numGroups int, groupIndex map[string]int) ([]Item, error) {
	s, err := newTokenizer(template)
	if err != nil {
		return nil, err
	}

	var result []Item
	var literal strings.Builder

	addLiteral := func() {
		result = append(result, Item{Literal: literal.String()})
		literal.Reset()
	}
	addGroup := func(index, pos int) error {
		if index > numGroups {
			return s.err("invalid group reference "+strconv.Itoa(index), pos)
		}
		addLiteral()
		result = append(result, Item{Group: index, IsGroup: true})
		return nil
	}

	for {
		this, ok, err := s.get()
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		if this[0] != '\\' {
			literal.WriteString(this)
			continue
		}
		c := this[1]
		switch {
		case c == 'g':
			matched, err := s.match("<")
			if err != nil {
				return nil, err
			}
			if !matched {
				return nil, s.err("missing <", 0)
			}
			name, err := s.getUntil(">", "group name")
			if err != nil {
				return nil, err
			}
			var index int
			if !isDecimalASCII(name) {
				if !isIdentifier(name) {
					return nil, s.err("bad character in group name "+pystr.Repr(name),
						pystr.RuneLen(name)+1)
				}
				idx, found := groupIndex[name]
				if !found {
					return nil, indexError("unknown group name " + pystr.Repr(name))
				}
				index = idx
			} else {
				index, err = parseIntSafe(name)
				if err != nil {
					return nil, err
				}
				if index >= maxGroups {
					return nil, s.err("invalid group reference "+strconv.Itoa(index),
						pystr.RuneLen(name)+1)
				}
			}
			if err := addGroup(index, pystr.RuneLen(name)+1); err != nil {
				return nil, err
			}
		case c == '0':
			for n := 0; n < 2; n++ {
				if s.hasNext && len(s.next) == 1 && isOctDigit(s.next[0]) {
					nxt, _, err := s.get()
					if err != nil {
						return nil, err
					}
					this += nxt
				} else {
					break
				}
			}
			v, _ := strconv.ParseInt(this[1:], 8, 32)
			literal.WriteRune(rune(v & 0xff))
		case c >= '1' && c <= '9':
			isoctal := false
			if s.hasNext && isDigit(s.next) {
				nxt, _, err := s.get()
				if err != nil {
					return nil, err
				}
				this += nxt
				if isOctDigit(c) && isOctDigit(this[2]) && s.hasNext &&
					len(s.next) == 1 && isOctDigit(s.next[0]) {
					nxt, _, err := s.get()
					if err != nil {
						return nil, err
					}
					this += nxt
					isoctal = true
					v, _ := strconv.ParseInt(this[1:], 8, 32)
					if v > 0o377 {
						return nil, s.err("octal escape value "+this+
							" outside of range 0-0o377", pystr.RuneLen(this))
					}
					literal.WriteRune(rune(v))
				}
			}
			if !isoctal {
				index, err := parseIntSafe(this[1:])
				if err != nil {
					return nil, err
				}
				if err := addGroup(index, pystr.RuneLen(this)-1); err != nil {
					return nil, err
				}
			}
		default:
			if r, found := escapes[c]; found {
				literal.WriteRune(r)
			} else {
				if isASCIILetter(c) {
					return nil, s.err("bad escape "+this, pystr.RuneLen(this))
				}
				literal.WriteString(this)
			}
		}
	}
	addLiteral()
	return result, nil
}

func parseIntSafe(s string) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, &pylatexenc.BuiltinError{Class: "ValueError", Message: err.Error()}
	}
	return v, nil
}

// Expand joins a parsed template with the groups of a match.  `groups[0]` is
// the whole match; `present[i]` tells whether group i took part in the match.
func Expand(items []Item, groups []string, present []bool) (string, error) {
	var b strings.Builder
	for _, it := range items {
		if !it.IsGroup {
			b.WriteString(it.Literal)
			continue
		}
		if it.Group >= len(groups) || !present[it.Group] {
			return "", &pylatexenc.BuiltinError{Class: "error", Message: "unmatched group"}
		}
		b.WriteString(groups[it.Group])
	}
	return b.String(), nil
}
