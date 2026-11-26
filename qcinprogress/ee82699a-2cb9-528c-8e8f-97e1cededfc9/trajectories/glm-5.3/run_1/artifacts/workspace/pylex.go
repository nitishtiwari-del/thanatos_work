// Python 3.12 tokenizer for expressions and code blocks.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import (
	"strconv"
	"strings"
)

type tokKind int

const (
	tEOF tokKind = iota
	tName
	tNumber
	tString
	tOp
	tNewline
	tIndent
	tDedent
	tKeyword
)

type token struct {
	kind    tokKind
	val     string
	pos     int
	isBytes bool
	prefix  string
	float   bool
	line    int
	col     int
}

type lexer struct {
	src     []rune
	pos     int
	toks    []token
	line    int
	col     int
	depth   int
	indents []string
	sawTok  bool
}

func isIdentStart(r rune) bool {
	return r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r >= 0x80
}

func isIdentCont(r rune) bool {
	return isIdentStart(r) || (r >= '0' && r <= '9')
}

var pythonKeywords = map[string]bool{
	"False": true, "None": true, "True": true, "and": true, "as": true,
	"assert": true, "async": true, "await": true, "break": true,
	"class": true, "continue": true, "def": true, "del": true,
	"elif": true, "else": true, "except": true, "finally": true,
	"for": true, "from": true, "global": true, "if": true, "import": true,
	"in": true, "is": true, "lambda": true, "nonlocal": true, "not": true,
	"or": true, "pass": true, "raise": true, "return": true, "try": true,
	"while": true, "with": true, "yield": true,
}

// lexTokens tokenizes Python source into a token stream.
func lexTokens(src string) ([]token, error) {
	lx := &lexer{src: []rune(src), line: 1, col: 1, indents: []string{""}}
	for {
		done, err := lx.lexOne()
		if err != nil {
			return nil, err
		}
		if done {
			break
		}
	}
	return lx.toks, nil
}

func (l *lexer) peek() rune {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}

func (l *lexer) peekAt(n int) rune {
	if l.pos+n >= len(l.src) {
		return 0
	}
	return l.src[l.pos+n]
}

func (l *lexer) advance() rune {
	r := l.src[l.pos]
	l.pos++
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *lexer) emitAt(kind tokKind, val string, pos, line, col int) {
	l.toks = append(l.toks, token{kind: kind, val: val, pos: pos, line: line, col: col})
}

// lexOne consumes one token; returns true when the stream is complete.
func (l *lexer) lexOne() (bool, error) {
	if l.depth == 0 && l.atLineStart() {
		return l.lexIndentation()
	}
	for {
		c := l.peek()
		if c == ' ' || c == '\t' || c == '\r' {
			l.advance()
			continue
		}
		if c == '\\' && l.peekAt(1) == '\n' {
			l.advance()
			l.advance()
			continue
		}
		if c == '#' {
			for l.pos < len(l.src) && l.peek() != '\n' {
				l.advance()
			}
			continue
		}
		break
	}
	if l.pos >= len(l.src) {
		for len(l.indents) > 1 {
			l.indents = l.indents[:len(l.indents)-1]
			l.toks = append(l.toks, token{kind: tDedent})
		}
		l.toks = append(l.toks, token{kind: tEOF})
		return true, nil
	}
	c := l.peek()
	if c == '\n' {
		l.advance()
		if l.depth > 0 {
			return false, nil
		}
		if len(l.toks) > 0 {
			last := l.toks[len(l.toks)-1]
			if last.kind == tNewline || last.kind == tIndent || last.kind == tDedent || last.kind == tEOF {
				return false, nil
			}
		}
		l.toks = append(l.toks, token{kind: tNewline})
		return false, nil
	}
	if isStrStart(l) {
		return false, l.lexString()
	}
	if (c >= '0' && c <= '9') || (c == '.' && l.peekAt(1) >= '0' && l.peekAt(1) <= '9') {
		return false, l.lexNumber()
	}
	if isIdentStart(c) {
		start := l.pos
		line, col := l.line, l.col
		for l.pos < len(l.src) && isIdentCont(l.peek()) {
			l.advance()
		}
		name := string(l.src[start:l.pos])
		kind := tName
		if pythonKeywords[name] {
			kind = tKeyword
		}
		l.emitAt(kind, name, start, line, col)
		return false, nil
	}
	line, col := l.line, l.col
	start := l.pos
	ops3 := []string{"**=", "//=", "<<=", ">>=", "..."}
	ops2 := []string{"**", "//", "<<", ">>", "<=", ">=", "==", "!=", "->",
		"+=", "-=", "*=", "/=", "%=", "&=", "|=", "^="}
	rest := string(l.src[l.pos:])
	for _, op := range ops3 {
		if strings.HasPrefix(rest, op) {
			l.pos += 3
			l.emitAt(tOp, op, start, line, col)
			return false, nil
		}
	}
	for _, op := range ops2 {
		if strings.HasPrefix(rest, op) {
			l.pos += 2
			l.emitAt(tOp, op, start, line, col)
			return false, nil
		}
	}
	singleOps := "()[]{},:;.+-*/%<>=&|^~@"
	for _, opc := range singleOps {
		op := string(opc)
		if strings.HasPrefix(rest, op) {
			switch op {
			case "(", "[", "{":
				l.depth++
			case ")", "]", "}":
				if l.depth > 0 {
					l.depth--
				}
			}
			l.advance()
			l.emitAt(tOp, op, start, line, col)
			return false, nil
		}
	}
	return false, raiseErr(newExc("SyntaxError", strVal(goSprintf("invalid character '%c' (U+%04X)", c, c))))
}

func (l *lexer) atLineStart() bool {
	if l.pos == 0 {
		return true
	}
	i := l.pos - 1
	for i >= 0 && l.src[i] != '\n' {
		if l.src[i] != ' ' && l.src[i] != '\t' && l.src[i] != '\r' {
			return false
		}
		i--
	}
	return true
}

func (l *lexer) lexIndentation() (bool, error) {
	startLine := l.pos
	i := l.pos
	for i < len(l.src) && (l.src[i] == ' ' || l.src[i] == '\t') {
		i++
	}
	if i >= len(l.src) || l.src[i] == '\n' || l.src[i] == '#' {
		for l.pos < len(l.src) && l.peek() != '\n' {
			l.advance()
		}
		if l.pos < len(l.src) {
			l.advance()
		}
		return false, nil
	}
	indent := string(l.src[startLine:i])
	cur := l.indents[len(l.indents)-1]
	if indent == cur {
		l.pos = i
		return false, nil
	}
	if strings.HasPrefix(indent, cur) {
		l.indents = append(l.indents, indent)
		l.pos = i
		l.toks = append(l.toks, token{kind: tIndent})
		return false, nil
	}
	for len(l.indents) > 1 && !strings.HasPrefix(indent, l.indents[len(l.indents)-1]) {
		l.indents = l.indents[:len(l.indents)-1]
		l.toks = append(l.toks, token{kind: tDedent})
	}
	if indent != l.indents[len(l.indents)-1] {
		return false, raiseErr(newExc("IndentationError", strVal("unindent does not match any outer indentation level")))
	}
	l.pos = i
	return false, nil
}

func isStrStart(l *lexer) bool {
	c := l.peek()
	if c == '"' || c == '\'' {
		return true
	}
	if c == 'r' || c == 'R' || c == 'b' || c == 'B' || c == 'f' || c == 'F' || c == 'u' || c == 'U' {
		j := l.pos + 1
		if j < len(l.src) {
			c2 := l.src[j]
			if c2 == '"' || c2 == '\'' {
				return true
			}
			if (c2 == 'r' || c2 == 'R' || c2 == 'b' || c2 == 'B' || c2 == 'f' || c2 == 'F') && j+1 < len(l.src) {
				c3 := l.src[j+1]
				if c3 == '"' || c3 == '\'' {
					return true
				}
			}
		}
	}
	return false
}

func (l *lexer) lexString() error {
	line, col := l.line, l.col
	start := l.pos
	prefix := ""
	for {
		c := l.peek()
		if c == '"' || c == '\'' {
			break
		}
		prefix += string(c)
		l.advance()
	}
	low := strings.ToLower(prefix)
	isRaw := strings.Contains(low, "r")
	isBytes := strings.Contains(low, "b")
	isF := strings.Contains(low, "f")
	quote := string(l.advance())
	if l.peek() == rune(quote[0]) && l.peekAt(1) == rune(quote[0]) {
		l.advance()
		l.advance()
		quote = strings.Repeat(quote, 3)
	}
	var body []rune
	closed := false
	for {
		if l.pos >= len(l.src) {
			break
		}
		c := l.peek()
		if c == '\\' {
			body = append(body, c)
			l.advance()
			if l.pos < len(l.src) {
				body = append(body, l.advance())
			}
			continue
		}
		if c == '\n' && len(quote) == 1 {
			break
		}
		if strings.HasPrefix(string(l.src[l.pos:]), quote) {
			for i := 0; i < len(quote); i++ {
				l.advance()
			}
			closed = true
			break
		}
		body = append(body, l.advance())
	}
	if !closed {
		if len(quote) == 1 {
			return raiseErr(newExc("SyntaxError", strVal(goSprintf("unterminated string literal (detected at line %d)", line))))
		}
		return raiseErr(newExc("SyntaxError", strVal(goSprintf("unterminated triple-quoted string literal (detected at line %d)", line))))
	}
	if isF {
		tk := token{kind: tString, val: string(body), pos: start, line: line, col: col, prefix: prefix}
		tk.isBytes = false
		l.toks = append(l.toks, tk)
		return nil
	}
	var val string
	if isRaw {
		val = string(body)
	} else {
		val = unescapeString(string(body), isBytes)
	}
	l.emitAt(tString, val, start, line, col)
	l.toks[len(l.toks)-1].isBytes = isBytes
	l.toks[len(l.toks)-1].prefix = prefix
	return nil
}

func unescapeString(s string, isBytes bool) string {
	var b strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if c != '\\' {
			b.WriteRune(c)
			continue
		}
		i++
		if i >= len(rs) {
			b.WriteRune('\\')
			break
		}
		e := rs[i]
		switch e {
		case 'n':
			b.WriteRune('\n')
		case 't':
			b.WriteRune('\t')
		case 'r':
			b.WriteRune('\r')
		case 'b':
			b.WriteRune('\b')
		case 'f':
			b.WriteRune('\f')
		case 'v':
			b.WriteRune('\v')
		case '0':
			b.WriteRune(0)
		case 'a':
			b.WriteRune(7)
		case '\\':
			b.WriteRune('\\')
		case '\'':
			b.WriteRune('\'')
		case '"':
			b.WriteRune('"')
		case '\n':
		case 'x':
			hex := ""
			for len(hex) < 2 && i+1 < len(rs) && isHexDigit(rs[i+1]) {
				i++
				hex += string(rs[i])
			}
			n, _ := strconv.ParseUint(hex, 16, 32)
			b.WriteRune(rune(n))
		case 'u', 'U':
			n := 4
			if e == 'U' {
				n = 8
			}
			hex := ""
			for len(hex) < n && i+1 < len(rs) && isHexDigit(rs[i+1]) {
				i++
				hex += string(rs[i])
			}
			v, _ := strconv.ParseUint(hex, 16, 32)
			b.WriteRune(rune(v))
		default:
			if e >= '0' && e <= '7' {
				oct := string(e)
				for len(oct) < 3 && i+1 < len(rs) && rs[i+1] >= '0' && rs[i+1] <= '7' {
					i++
					oct += string(rs[i])
				}
				n, _ := strconv.ParseUint(oct, 8, 32)
				b.WriteRune(rune(n))
			} else {
				b.WriteRune('\\')
				b.WriteRune(e)
			}
		}
	}
	return b.String()
}

func isHexDigit(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func (l *lexer) lexNumber() error {
	line, col := l.line, l.col
	start := l.pos
	c := l.peek()
	if c == '0' && (l.peekAt(1) == 'x' || l.peekAt(1) == 'X') {
		l.advance()
		l.advance()
		h := ""
		for l.pos < len(l.src) && (isHexDigit(l.peek()) || l.peek() == '_') {
			if l.peek() != '_' {
				h += string(l.peek())
			}
			l.advance()
		}
		if h == "" {
			return raiseErr(newExc("SyntaxError", strVal("invalid hexadecimal literal")))
		}
		l.emitAt(tNumber, h, start, line, col)
		l.toks[len(l.toks)-1].prefix = "hex"
		return nil
	}
	if c == '0' && (l.peekAt(1) == 'o' || l.peekAt(1) == 'O') {
		l.advance()
		l.advance()
		o := ""
		for l.pos < len(l.src) && ((l.peek() >= '0' && l.peek() <= '7') || l.peek() == '_') {
			if l.peek() != '_' {
				o += string(l.peek())
			}
			l.advance()
		}
		if o == "" {
			return raiseErr(newExc("SyntaxError", strVal("invalid octal literal")))
		}
		l.emitAt(tNumber, o, start, line, col)
		l.toks[len(l.toks)-1].prefix = "oct"
		return nil
	}
	if c == '0' && (l.peekAt(1) == 'b' || l.peekAt(1) == 'B') {
		l.advance()
		l.advance()
		bn := ""
		for l.pos < len(l.src) && (l.peek() == '0' || l.peek() == '1' || l.peek() == '_') {
			if l.peek() != '_' {
				bn += string(l.peek())
			}
			l.advance()
		}
		if bn == "" {
			return raiseErr(newExc("SyntaxError", strVal("invalid binary literal")))
		}
		l.emitAt(tNumber, bn, start, line, col)
		l.toks[len(l.toks)-1].prefix = "bin"
		return nil
	}
	digits := ""
	for l.pos < len(l.src) && ((l.peek() >= '0' && l.peek() <= '9') || l.peek() == '_') {
		if l.peek() != '_' {
			digits += string(l.peek())
		}
		l.advance()
	}
	isFloat := false
	if l.peek() == '.' && !(l.peekAt(1) == '.' && l.peekAt(2) == '.') {
		isFloat = true
		digits += "."
		l.advance()
		for l.pos < len(l.src) && ((l.peek() >= '0' && l.peek() <= '9') || l.peek() == '_') {
			if l.peek() != '_' {
				digits += string(l.peek())
			}
			l.advance()
		}
	}
	if l.peek() == 'e' || l.peek() == 'E' {
		j := l.pos + 1
		exp := ""
		if j < len(l.src) && (l.src[j] == '+' || l.src[j] == '-') {
			exp += string(l.src[j])
			j++
		}
		seen := false
		for j < len(l.src) && l.src[j] >= '0' && l.src[j] <= '9' {
			exp += string(l.src[j])
			j++
			seen = true
		}
		if seen {
			isFloat = true
			digits += "e" + exp
			l.pos = j
		}
	}
	if l.peek() == 'j' || l.peek() == 'J' {
		return raiseErr(newExc("SyntaxError", strVal("complex numbers are not supported")))
	}
	if isFloat {
		l.emitAt(tNumber, digits, start, line, col)
		l.toks[len(l.toks)-1].float = true
		return nil
	}
	l.emitAt(tNumber, digits, start, line, col)
	return nil
}
