// The Python 3.12 tokenizer.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"math/big"
	"strings"
	"unicode"
)

type tokKind int

const (
	tkEOF tokKind = iota
	tkName
	tkNumber
	tkString
	tkFString
	tkOp
	tkNewline
	tkIndent
	tkDedent
)

type token struct {
	kind tokKind
	text string
	// For strings: the decoded value and flags.
	str      string
	bytes    []byte
	isBytes  bool
	isRaw    bool
	num      Value
	off      int
	fstrBody string
}

var keywords = map[string]bool{
	"False": true, "None": true, "True": true, "and": true, "as": true,
	"assert": true, "async": true, "await": true, "break": true,
	"class": true, "continue": true, "def": true, "del": true,
	"elif": true, "else": true, "except": true, "finally": true,
	"for": true, "from": true, "global": true, "if": true, "import": true,
	"in": true, "is": true, "lambda": true, "nonlocal": true, "not": true,
	"or": true, "pass": true, "raise": true, "return": true, "try": true,
	"while": true, "with": true, "yield": true,
}

var operators = []string{
	"**=", "//=", ">>=", "<<=", "...", "!=", ">=", "<=", "==", "->", ":=",
	"+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "@=", "**", "//", "<<",
	">>", "+", "-", "*", "/", "%", "@", "&", "|", "^", "~", "<", ">", "(",
	")", "[", "]", "{", "}", ",", ":", ".", ";", "=",
}

type lexer struct {
	src    []rune
	pos    int
	toks   []token
	indent []int
	paren  int
	atLine bool
}

func tokenize(src string, exec bool) ([]token, error) {
	lx := &lexer{src: []rune(src), indent: []int{0}, atLine: true}
	if err := lx.run(exec); err != nil {
		return nil, err
	}
	return lx.toks, nil
}

func (lx *lexer) emit(t token) { lx.toks = append(lx.toks, t) }

func (lx *lexer) run(exec bool) error {
	for {
		if lx.atLine && lx.paren == 0 {
			if done, err := lx.handleIndent(); err != nil {
				return err
			} else if done {
				break
			}
			continue
		}
		lx.skipSpaces()
		if lx.pos >= len(lx.src) {
			break
		}
		c := lx.src[lx.pos]
		switch {
		case c == '#':
			for lx.pos < len(lx.src) && lx.src[lx.pos] != '\n' {
				lx.pos++
			}
		case c == '\n':
			lx.pos++
			if lx.paren == 0 {
				lx.emit(token{kind: tkNewline, off: lx.pos - 1})
				lx.atLine = true
			}
		case c == '\\':
			if lx.pos+1 < len(lx.src) && lx.src[lx.pos+1] == '\n' {
				lx.pos += 2
			} else {
				return SyntaxErrorf("unexpected character after line continuation character")
			}
		case unicode.IsDigit(c) || (c == '.' && lx.pos+1 < len(lx.src) && unicode.IsDigit(lx.src[lx.pos+1])):
			if err := lx.lexNumber(); err != nil {
				return err
			}
		case isIdentStart(c):
			start := lx.pos
			for lx.pos < len(lx.src) && isIdentCont(lx.src[lx.pos]) {
				lx.pos++
			}
			word := string(lx.src[start:lx.pos])
			if isStringPrefix(word) && lx.pos < len(lx.src) &&
				(lx.src[lx.pos] == '\'' || lx.src[lx.pos] == '"') {
				if err := lx.lexString(word, start); err != nil {
					return err
				}
				continue
			}
			lx.emit(token{kind: tkName, text: word, off: start})
		case c == '\'' || c == '"':
			if err := lx.lexString("", lx.pos); err != nil {
				return err
			}
		default:
			if op, ok := lx.matchOp(); ok {
				switch op {
				case "(", "[", "{":
					lx.paren++
				case ")", "]", "}":
					lx.paren--
				}
				continue
			}
			return SyntaxErrorf("invalid character '%c' (U+%04X)", c, c)
		}
	}
	if lx.paren > 0 {
		return SyntaxErrorf("unexpected EOF while parsing")
	}
	if len(lx.toks) > 0 && lx.toks[len(lx.toks)-1].kind != tkNewline {
		lx.emit(token{kind: tkNewline, off: lx.pos})
	}
	for len(lx.indent) > 1 {
		lx.indent = lx.indent[:len(lx.indent)-1]
		lx.emit(token{kind: tkDedent, off: lx.pos})
	}
	lx.emit(token{kind: tkEOF, off: lx.pos})
	return nil
}

func (lx *lexer) handleIndent() (bool, error) {
	// Measure indentation, skipping blank lines and comments.
	for {
		start := lx.pos
		col := 0
		for lx.pos < len(lx.src) {
			switch lx.src[lx.pos] {
			case ' ':
				col++
			case '\t':
				col = (col/8 + 1) * 8
			case '\f':
				col = 0
			default:
				goto measured
			}
			lx.pos++
		}
	measured:
		if lx.pos >= len(lx.src) {
			lx.atLine = false
			return true, nil
		}
		c := lx.src[lx.pos]
		if c == '\n' {
			lx.pos++
			continue
		}
		if c == '#' {
			for lx.pos < len(lx.src) && lx.src[lx.pos] != '\n' {
				lx.pos++
			}
			continue
		}
		_ = start
		cur := lx.indent[len(lx.indent)-1]
		if col > cur {
			lx.indent = append(lx.indent, col)
			lx.emit(token{kind: tkIndent, off: lx.pos})
		} else if col < cur {
			for len(lx.indent) > 1 && col < lx.indent[len(lx.indent)-1] {
				lx.indent = lx.indent[:len(lx.indent)-1]
				lx.emit(token{kind: tkDedent, off: lx.pos})
			}
			if col != lx.indent[len(lx.indent)-1] {
				return false, IndentationErrorf("unindent does not match any outer indentation level")
			}
		}
		lx.atLine = false
		return false, nil
	}
}

func (lx *lexer) skipSpaces() {
	for lx.pos < len(lx.src) {
		c := lx.src[lx.pos]
		if c == ' ' || c == '\t' || c == '\f' || (c == '\r') {
			lx.pos++
			continue
		}
		if c == '\\' && lx.pos+1 < len(lx.src) && lx.src[lx.pos+1] == '\n' {
			lx.pos += 2
			continue
		}
		if lx.paren > 0 && c == '\n' {
			lx.pos++
			continue
		}
		if lx.paren > 0 && c == '#' {
			for lx.pos < len(lx.src) && lx.src[lx.pos] != '\n' {
				lx.pos++
			}
			continue
		}
		return
	}
}

func (lx *lexer) matchOp() (string, bool) {
	rest := string(lx.src[lx.pos:])
	for _, op := range operators {
		if strings.HasPrefix(rest, op) {
			lx.emit(token{kind: tkOp, text: op, off: lx.pos})
			lx.pos += len([]rune(op))
			return op, true
		}
	}
	return "", false
}

func isIdentStart(c rune) bool {
	return c == '_' || unicode.IsLetter(c)
}

func isIdentCont(c rune) bool {
	return c == '_' || unicode.IsLetter(c) || unicode.IsDigit(c) ||
		unicode.Is(unicode.Mn, c) || unicode.Is(unicode.Mc, c) ||
		unicode.Is(unicode.Pc, c)
}

func isStringPrefix(w string) bool {
	switch strings.ToLower(w) {
	case "r", "b", "u", "f", "rb", "br", "fr", "rf":
		return true
	}
	return false
}

func (lx *lexer) lexNumber() error {
	start := lx.pos
	src := lx.src
	isFloat := false
	if src[lx.pos] == '0' && lx.pos+1 < len(src) &&
		(src[lx.pos+1] == 'x' || src[lx.pos+1] == 'X' ||
			src[lx.pos+1] == 'o' || src[lx.pos+1] == 'O' ||
			src[lx.pos+1] == 'b' || src[lx.pos+1] == 'B') {
		base := 16
		switch src[lx.pos+1] {
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		lx.pos += 2
		ds := lx.pos
		for lx.pos < len(src) && (isHexDigit(src[lx.pos]) || src[lx.pos] == '_') {
			lx.pos++
		}
		digits := strings.ReplaceAll(string(src[ds:lx.pos]), "_", "")
		i, ok := new(big.Int).SetString(digits, base)
		if !ok {
			return SyntaxErrorf("invalid literal")
		}
		lx.emit(token{kind: tkNumber, num: internNumber("i"+i.String(), bigToValue(i)), off: start,
			text: string(src[start:lx.pos])})
		return nil
	}
	for lx.pos < len(src) && (unicode.IsDigit(src[lx.pos]) || src[lx.pos] == '_') {
		lx.pos++
	}
	if lx.pos < len(src) && src[lx.pos] == '.' {
		isFloat = true
		lx.pos++
		for lx.pos < len(src) && (unicode.IsDigit(src[lx.pos]) || src[lx.pos] == '_') {
			lx.pos++
		}
	}
	if lx.pos < len(src) && (src[lx.pos] == 'e' || src[lx.pos] == 'E') {
		save := lx.pos
		lx.pos++
		if lx.pos < len(src) && (src[lx.pos] == '+' || src[lx.pos] == '-') {
			lx.pos++
		}
		if lx.pos < len(src) && unicode.IsDigit(src[lx.pos]) {
			isFloat = true
			for lx.pos < len(src) && (unicode.IsDigit(src[lx.pos]) || src[lx.pos] == '_') {
				lx.pos++
			}
		} else {
			lx.pos = save
		}
	}
	imaginary := false
	if lx.pos < len(src) && (src[lx.pos] == 'j' || src[lx.pos] == 'J') {
		imaginary = true
		lx.pos++
	}
	text := strings.ReplaceAll(string(src[start:lx.pos]), "_", "")
	if imaginary {
		text = text[:len(text)-1]
		f, err := parseFloatText(text)
		if err != nil {
			return err
		}
		lx.emit(token{kind: tkNumber, num: NewComplex(0, f), off: start, text: text})
		return nil
	}
	if isFloat {
		f, err := parseFloatText(text)
		if err != nil {
			return err
		}
		lx.emit(token{kind: tkNumber, num: internNumber("f"+text, NewFloat(f)), off: start, text: text})
		return nil
	}
	i, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return SyntaxErrorf("invalid decimal literal")
	}
	if len(text) > 1 && text[0] == '0' && i.Sign() != 0 {
		return SyntaxErrorf("leading zeros in decimal integer literals are not permitted")
	}
	lx.emit(token{kind: tkNumber, num: internNumber("i"+i.String(), bigToValue(i)), off: start, text: text})
	return nil
}

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// lexString reads a string literal with the given prefix.
func (lx *lexer) lexString(prefix string, start int) error {
	src := lx.src
	lower := strings.ToLower(prefix)
	isRaw := strings.Contains(lower, "r")
	isBytes := strings.Contains(lower, "b")
	isF := strings.Contains(lower, "f")
	quote := src[lx.pos]
	triple := false
	if lx.pos+2 < len(src) && src[lx.pos+1] == quote && src[lx.pos+2] == quote {
		triple = true
		lx.pos += 3
	} else {
		lx.pos++
	}
	var body []rune
	for {
		if lx.pos >= len(src) {
			if triple {
				return SyntaxErrorf("unterminated triple-quoted string literal")
			}
			return SyntaxErrorf("unterminated string literal")
		}
		c := src[lx.pos]
		if c == '\\' && lx.pos+1 < len(src) {
			body = append(body, c, src[lx.pos+1])
			lx.pos += 2
			continue
		}
		if c == quote {
			if triple {
				if lx.pos+2 < len(src) && src[lx.pos+1] == quote && src[lx.pos+2] == quote {
					lx.pos += 3
					break
				}
			} else {
				lx.pos++
				break
			}
		}
		if c == '\n' && !triple {
			return SyntaxErrorf("unterminated string literal")
		}
		if isF && c == '{' {
			// Copy the replacement field verbatim so that nested quotes are
			// preserved.
			depth := 0
			for lx.pos < len(src) {
				ch := src[lx.pos]
				body = append(body, ch)
				if ch == '{' {
					depth++
				} else if ch == '}' {
					depth--
					if depth == 0 {
						lx.pos++
						break
					}
				} else if ch == '\'' || ch == '"' {
					// skip nested string
					q := ch
					lx.pos++
					for lx.pos < len(src) && src[lx.pos] != q {
						if src[lx.pos] == '\\' && lx.pos+1 < len(src) {
							body = append(body, src[lx.pos])
							lx.pos++
						}
						body = append(body, src[lx.pos])
						lx.pos++
					}
					if lx.pos < len(src) {
						body = append(body, src[lx.pos])
					}
				}
				lx.pos++
			}
			continue
		}
		body = append(body, c)
		lx.pos++
	}
	raw := string(body)
	if isF {
		lx.emit(token{kind: tkFString, fstrBody: raw, isRaw: isRaw, off: start})
		return nil
	}
	if isBytes {
		b, err := decodeBytesLiteral(raw, isRaw)
		if err != nil {
			return err
		}
		lx.emit(token{kind: tkString, bytes: b, isBytes: true, off: start})
		return nil
	}
	s, err := decodeStringLiteral(raw, isRaw)
	if err != nil {
		return err
	}
	lx.emit(token{kind: tkString, str: s, off: start})
	return nil
}

// internedStrings holds the string literal objects, which CPython shares
// between equal constants.
var internedStrings = map[string]*Str{}

// internStr returns the shared str object for a literal.
func internStr(s string) *Str {
	if v, ok := internedStrings[s]; ok {
		return v
	}
	v := NewStr(s)
	internedStrings[s] = v
	return v
}

// internedNumbers holds number literal objects, which the compiler folds
// per code object.
var internedNumbers = map[string]Value{}

func internNumber(key string, v Value) Value {
	if cached, ok := internedNumbers[key]; ok {
		return cached
	}
	internedNumbers[key] = v
	return v
}

func decodeStringLiteral(s string, raw bool) (string, error) {
	if raw {
		return s, nil
	}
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
			b.WriteByte('\\')
			break
		}
		switch rs[i] {
		case '\n':
		case '\\':
			b.WriteByte('\\')
		case '\'':
			b.WriteByte('\'')
		case '"':
			b.WriteByte('"')
		case 'a':
			b.WriteByte(7)
		case 'b':
			b.WriteByte(8)
		case 'f':
			b.WriteByte(12)
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'v':
			b.WriteByte(11)
		case '0', '1', '2', '3', '4', '5', '6', '7':
			n := 0
			cnt := 0
			for cnt < 3 && i < len(rs) && rs[i] >= '0' && rs[i] <= '7' {
				n = n*8 + int(rs[i]-'0')
				i++
				cnt++
			}
			i--
			b.WriteRune(rune(n))
		case 'x':
			if i+2 < len(rs) && isHexDigit(rs[i+1]) && isHexDigit(rs[i+2]) {
				n := hexVal(rs[i+1])*16 + hexVal(rs[i+2])
				b.WriteRune(rune(n))
				i += 2
			} else {
				return "", ValueErrorf("invalid \\x escape at position %d", i)
			}
		case 'u', 'U':
			width := 4
			if rs[i] == 'U' {
				width = 8
			}
			if i+width < len(rs) {
				n := 0
				ok := true
				for j := 1; j <= width; j++ {
					if !isHexDigit(rs[i+j]) {
						ok = false
						break
					}
					n = n*16 + hexVal(rs[i+j])
				}
				if ok {
					b.WriteRune(rune(n))
					i += width
					continue
				}
			}
			return "", ValueErrorf("truncated \\uXXXX escape")
		case 'N':
			b.WriteByte('\\')
			b.WriteRune(rs[i])
		default:
			b.WriteByte('\\')
			b.WriteRune(rs[i])
		}
	}
	return b.String(), nil
}

func hexVal(c rune) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	default:
		return int(c-'A') + 10
	}
}

func decodeBytesLiteral(s string, raw bool) ([]byte, error) {
	if raw {
		return []byte(s), nil
	}
	var out []byte
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if c != '\\' {
			if c > 0xFF {
				return nil, SyntaxErrorf("bytes can only contain ASCII literal characters")
			}
			out = append(out, byte(c))
			continue
		}
		i++
		if i >= len(rs) {
			out = append(out, '\\')
			break
		}
		switch rs[i] {
		case '\n':
		case '\\':
			out = append(out, '\\')
		case '\'':
			out = append(out, '\'')
		case '"':
			out = append(out, '"')
		case 'a':
			out = append(out, 7)
		case 'b':
			out = append(out, 8)
		case 'f':
			out = append(out, 12)
		case 'n':
			out = append(out, '\n')
		case 'r':
			out = append(out, '\r')
		case 't':
			out = append(out, '\t')
		case 'v':
			out = append(out, 11)
		case '0', '1', '2', '3', '4', '5', '6', '7':
			n := 0
			cnt := 0
			for cnt < 3 && i < len(rs) && rs[i] >= '0' && rs[i] <= '7' {
				n = n*8 + int(rs[i]-'0')
				i++
				cnt++
			}
			i--
			out = append(out, byte(n))
		case 'x':
			if i+2 < len(rs) && isHexDigit(rs[i+1]) && isHexDigit(rs[i+2]) {
				out = append(out, byte(hexVal(rs[i+1])*16+hexVal(rs[i+2])))
				i += 2
			} else {
				return nil, ValueErrorf("invalid \\x escape")
			}
		default:
			out = append(out, '\\')
			out = append(out, byte(rs[i]))
		}
	}
	return out, nil
}

func parseFloatText(s string) (float64, error) {
	f, err := parseFloatStrict(s)
	if err != nil {
		return 0, SyntaxErrorf("invalid float literal")
	}
	return f, nil
}
