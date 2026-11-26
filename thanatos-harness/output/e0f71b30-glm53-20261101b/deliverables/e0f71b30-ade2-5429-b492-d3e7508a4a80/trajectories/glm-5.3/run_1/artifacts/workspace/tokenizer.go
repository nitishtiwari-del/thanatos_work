package jsonata

import (
	"math"
)

// The tokenizer (lexer) converts an expression into a stream of tokens, one at
// a time, on behalf of the parser.  Positions are character offsets into the
// expression measured in UTF-16 code units, exactly as in the reference
// implementation, and each token's position is the offset just after the
// token's text.

// regexLiteral is a regular expression literal value.  It prints as an empty
// object, exactly as a JavaScript RegExp value does.
type regexLiteral struct {
	pattern  string
	flags    string
	compiled *regexpEngine
}

// token is one lexical token.
type token struct {
	Type     string
	Value    Value
	Position int
}

// operators lists every operator symbol with its binding power.  The symbols
// "!" and "~" are not operators but act as stop characters for name tokens.
var operators = map[string]int{
	".":   75,
	"[":   80,
	"]":   0,
	"{":   70,
	"}":   0,
	"(":   80,
	")":   0,
	",":   0,
	"@":   80,
	"#":   80,
	";":   80,
	":":   80,
	"?":   20,
	"+":   50,
	"-":   50,
	"*":   60,
	"/":   60,
	"%":   60,
	"|":   20,
	"=":   40,
	"<":   40,
	">":   40,
	"^":   40,
	"**":  60,
	"..":  20,
	":=":  10,
	"!=":  40,
	"<=":  40,
	">=":  40,
	"~>":  40,
	"?:":  40,
	"??":  40,
	"and": 30,
	"or":  25,
	"in":  40,
	"&":   50,
	"!":   0, // not an operator, but needed as a stop character for name tokens
	"~":   0, // not an operator, but needed as a stop character for name tokens
}

// escapes are the JSON string escape sequences recognised in string literals.
var escapes = map[byte]uint16{
	'"':  '"',
	'\\': '\\',
	'/':  '/',
	'b':  0x0008,
	'f':  0x000C,
	'n':  0x000A,
	'r':  0x000D,
	't':  0x0009,
}

// isWhitespace reports whether c is one of the characters the tokenizer skips.
func isWhitespace(c uint16) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == 0x000B
}

// isDigitUnit reports whether c is an ASCII digit.
func isDigitUnit(c uint16) bool {
	return c >= '0' && c <= '9'
}

// tokenizer produces tokens from an expression.
type tokenizer struct {
	units []uint16
	pos   int
}

func newTokenizer(source string) *tokenizer {
	return &tokenizer{units: toUnits(source)}
}

func (t *tokenizer) length() int {
	return len(t.units)
}

// charAt returns the code unit at position i, or 0 past the end.
func (t *tokenizer) charAt(i int) uint16 {
	if i < 0 || i >= len(t.units) {
		return 0
	}
	return t.units[i]
}

// slice returns the substring between two positions.
func (t *tokenizer) slice(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(t.units) {
		end = len(t.units)
	}
	if start >= end {
		return ""
	}
	return unitsToString(t.units[start:end])
}

// substring returns the substring from start to the end of the input.
func (t *tokenizer) substring(start int) string {
	return t.slice(start, len(t.units))
}

// next returns the next token, or nil at the end of the input.  prefix is true
// when the token follows an operator, in which case a '/' starts a regular
// expression rather than a division.
func (t *tokenizer) next(prefix bool) (*token, *Error) {
	if t.pos >= len(t.units) {
		return nil, nil
	}
	current := t.charAt(t.pos)
	for t.pos < len(t.units) && isWhitespace(current) {
		t.pos++
		current = t.charAt(t.pos)
	}
	// skip comments
	if current == '/' && t.charAt(t.pos+1) == '*' {
		commentStart := t.pos
		t.pos += 2
		current = t.charAt(t.pos)
		for !(current == '*' && t.charAt(t.pos+1) == '/') {
			t.pos++
			current = t.charAt(t.pos)
			if t.pos >= len(t.units) {
				return nil, newError("S0106").withPosition(commentStart)
			}
		}
		t.pos += 2
		return t.next(prefix) // swallow any following whitespace
	}
	// regular expressions
	if !prefix && current == '/' {
		t.pos++
		return t.scanRegex()
	}
	// double character operators
	if current == '.' && t.charAt(t.pos+1) == '.' {
		t.pos += 2
		return t.operator(".."), nil
	}
	if current == ':' && t.charAt(t.pos+1) == '=' {
		t.pos += 2
		return t.operator(":="), nil
	}
	if current == '!' && t.charAt(t.pos+1) == '=' {
		t.pos += 2
		return t.operator("!="), nil
	}
	if current == '>' && t.charAt(t.pos+1) == '=' {
		t.pos += 2
		return t.operator(">="), nil
	}
	if current == '<' && t.charAt(t.pos+1) == '=' {
		t.pos += 2
		return t.operator("<="), nil
	}
	if current == '*' && t.charAt(t.pos+1) == '*' {
		t.pos += 2
		return t.operator("**"), nil
	}
	if current == '~' && t.charAt(t.pos+1) == '>' {
		t.pos += 2
		return t.operator("~>"), nil
	}
	if current == '?' && t.charAt(t.pos+1) == ':' {
		t.pos += 2
		return t.operator("?:"), nil
	}
	if current == '?' && t.charAt(t.pos+1) == '?' {
		t.pos += 2
		return t.operator("??"), nil
	}
	// single character operators
	if _, ok := singleCharOperators[current]; ok {
		t.pos++
		return t.operator(t.slice(t.pos-1, t.pos)), nil
	}
	// string literals
	if current == '"' || current == '\'' {
		return t.scanString()
	}
	// numbers
	number, isNumber, numErr := t.scanNumber()
	if numErr != nil {
		return nil, numErr
	}
	if isNumber {
		return number, nil
	}
	// quoted names
	if current == '`' {
		return t.scanQuotedName()
	}
	// names and variables
	return t.scanName()
}

func (t *tokenizer) operator(value string) *token {
	return &token{Type: "operator", Value: value, Position: t.pos}
}

// scanRegex scans a regular expression literal, whose opening '/' has already
// been consumed.
func (t *tokenizer) scanRegex() (*token, *Error) {
	start := t.pos
	depth := 0
	isClosingSlash := func(position int) bool {
		if t.charAt(position) != '/' || depth != 0 {
			return false
		}
		backslashCount := 0
		for t.charAt(position-(backslashCount+1)) == '\\' {
			backslashCount++
		}
		return backslashCount%2 == 0
	}
	for t.pos < len(t.units) {
		current := t.charAt(t.pos)
		if isClosingSlash(t.pos) {
			pattern := t.slice(start, t.pos)
			if pattern == "" {
				return nil, newError("S0301").withPosition(t.pos)
			}
			t.pos++
			current = t.charAt(t.pos)
			flagsStart := t.pos
			for current == 'i' || current == 'm' {
				t.pos++
				current = t.charAt(t.pos)
			}
			flags := t.slice(flagsStart, t.pos) + "g"
			return &token{Type: "regex", Value: &regexLiteral{pattern: pattern, flags: flags}, Position: t.pos}, nil
		}
		if (current == '(' || current == '[' || current == '{') && t.charAt(t.pos-1) != '\\' {
			depth++
		}
		if (current == ')' || current == ']' || current == '}') && t.charAt(t.pos-1) != '\\' {
			depth--
		}
		t.pos++
	}
	return nil, newError("S0302").withPosition(t.pos)
}

// scanString scans a string literal.
func (t *tokenizer) scanString() (*token, *Error) {
	quote := t.charAt(t.pos)
	t.pos++
	var units []uint16
	for t.pos < len(t.units) {
		current := t.charAt(t.pos)
		if current == '\\' {
			t.pos++
			current = t.charAt(t.pos)
			if esc, ok := escapes[byte(current)]; ok {
				units = append(units, esc)
			} else if current == 'u' {
				octets := t.substring(t.pos + 1)
				if len(octets) > 4 {
					octets = octets[:4]
				}
				if isHexRun(octets) {
					codepoint := hexValue(octets)
					units = append(units, codepoint)
					t.pos += 4
				} else {
					return nil, newError("S0104").withPosition(t.pos)
				}
			} else {
				return nil, newError("S0103").withPosition(t.pos).withToken(string(rune(current)))
			}
		} else if current == quote {
			t.pos++
			return &token{Type: "string", Value: unitsToString(units), Position: t.pos}, nil
		} else {
			units = append(units, current)
		}
		t.pos++
	}
	return nil, newError("S0101").withPosition(t.pos)
}

func isHexRun(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range []byte(s) {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func hexValue(s string) uint16 {
	var v uint16
	for _, c := range []byte(s) {
		v <<= 4
		switch {
		case c >= '0' && c <= '9':
			v |= uint16(c - '0')
		case c >= 'a' && c <= 'f':
			v |= uint16(c-'a') + 10
		default:
			v |= uint16(c-'A') + 10
		}
	}
	return v
}

// scanNumber scans a number literal, or reports that there is none.
func (t *tokenizer) scanNumber() (*token, bool, *Error) {
	start := t.pos
	rest := t.units[t.pos:]
	end := 0
	if end < len(rest) && rest[end] == '-' {
		end++
	}
	if end >= len(rest) || !isDigitUnit(rest[end]) {
		return nil, false, nil
	}
	if rest[end] == '0' {
		end++
	} else {
		for end < len(rest) && isDigitUnit(rest[end]) {
			end++
		}
	}
	if end+1 < len(rest) && rest[end] == '.' && isDigitUnit(rest[end+1]) {
		end += 2
		for end < len(rest) && isDigitUnit(rest[end]) {
			end++
		}
	}
	if end < len(rest) && (rest[end] == 'e' || rest[end] == 'E') {
		j := end + 1
		if j < len(rest) && (rest[j] == '+' || rest[j] == '-') {
			j++
		}
		if j < len(rest) && isDigitUnit(rest[j]) {
			for j < len(rest) && isDigitUnit(rest[j]) {
				j++
			}
			end = j
		}
	}
	text := unitsToString(rest[:end])
	num := jsParseFloat(text)
	if math.IsNaN(num) || math.IsInf(num, 0) {
		return nil, true, newError("S0102").withPosition(start).withToken(text)
	}
	t.pos += end
	return &token{Type: "number", Value: num, Position: t.pos}, true, nil
}

// scanQuotedName scans a name in backquotes.
func (t *tokenizer) scanQuotedName() (*token, *Error) {
	t.pos++
	end := t.indexOf('`', t.pos)
	if end != -1 {
		name := t.slice(t.pos, end)
		t.pos = end + 1
		return &token{Type: "name", Value: name, Position: t.pos}, nil
	}
	t.pos = len(t.units)
	return nil, newError("S0105").withPosition(t.pos)
}

// indexOf finds the first occurrence of c at or after start.
func (t *tokenizer) indexOf(c uint16, start int) int {
	for i := start; i < len(t.units); i++ {
		if t.units[i] == c {
			return i
		}
	}
	return -1
}

// scanName scans a name, a variable reference or a keyword.
func (t *tokenizer) scanName() (*token, *Error) {
	i := t.pos
	for {
		ch := t.charAt(i)
		if i == len(t.units) || isWhitespace(ch) || isOperatorChar(ch) {
			if t.charAt(t.pos) == '$' {
				name := t.slice(t.pos+1, i)
				t.pos = i
				return &token{Type: "variable", Value: name, Position: t.pos}, nil
			}
			name := t.slice(t.pos, i)
			t.pos = i
			switch name {
			case "or", "in", "and":
				return t.operator(name), nil
			case "true":
				return &token{Type: "value", Value: true, Position: t.pos}, nil
			case "false":
				return &token{Type: "value", Value: false, Position: t.pos}, nil
			case "null":
				return &token{Type: "value", Value: Null{}, Position: t.pos}, nil
			}
			if t.pos == len(t.units) && name == "" {
				return nil, nil
			}
			return &token{Type: "name", Value: name, Position: t.pos}, nil
		}
		i++
	}
}

// operatorChars is the set of characters that start a single character operator
// symbol; they terminate name tokens.
var singleCharOperators = func() map[uint16]bool {
	chars := map[uint16]bool{}
	for op := range operators {
		if len([]rune(op)) == 1 {
			chars[uint16([]rune(op)[0])] = true
		}
	}
	return chars
}()

// isOperatorChar reports whether c starts an operator symbol.
func isOperatorChar(c uint16) bool {
	return singleCharOperators[c]
}
