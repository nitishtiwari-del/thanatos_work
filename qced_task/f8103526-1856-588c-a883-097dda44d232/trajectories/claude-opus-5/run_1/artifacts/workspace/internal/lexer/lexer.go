// Package lexer splits template source into the tokens the parser consumes.
//
// Source is scanned in UTF-16 code units, the unit JavaScript counts, so that
// the line and column numbers that appear in error messages match the ones of
// the original implementation.
package lexer

import (
	"strings"
	"unicode/utf16"

	"github.com/mozilla/nunjucks/internal/jserr"
)

// TokenType names a kind of token. The names are the ones the original uses,
// because parser errors quote them.
type TokenType string

// The kinds of token the tokenizer produces.
const (
	TokenString        TokenType = "string"
	TokenWhitespace    TokenType = "whitespace"
	TokenData          TokenType = "data"
	TokenBlockStart    TokenType = "block-start"
	TokenBlockEnd      TokenType = "block-end"
	TokenVariableStart TokenType = "variable-start"
	TokenVariableEnd   TokenType = "variable-end"
	TokenComment       TokenType = "comment"
	TokenLeftParen     TokenType = "left-paren"
	TokenRightParen    TokenType = "right-paren"
	TokenLeftBracket   TokenType = "left-bracket"
	TokenRightBracket  TokenType = "right-bracket"
	TokenLeftCurly     TokenType = "left-curly"
	TokenRightCurly    TokenType = "right-curly"
	TokenOperator      TokenType = "operator"
	TokenComma         TokenType = "comma"
	TokenColon         TokenType = "colon"
	TokenTilde         TokenType = "tilde"
	TokenPipe          TokenType = "pipe"
	TokenInt           TokenType = "int"
	TokenFloat         TokenType = "float"
	TokenBoolean       TokenType = "boolean"
	TokenNone          TokenType = "none"
	TokenSymbol        TokenType = "symbol"
	TokenRegex         TokenType = "regex"
)

// Token is one lexical token. Lineno and Colno are zero based, as in the
// original.
type Token struct {
	Type   TokenType
	Value  string
	Lineno int
	Colno  int

	// RegexBody and RegexFlags hold the parts of a regular expression
	// literal, the token type that carries a composite value.
	RegexBody  string
	RegexFlags string
}

// Tags holds the delimiters that open and close the template constructs.
type Tags struct {
	BlockStart    string
	BlockEnd      string
	VariableStart string
	VariableEnd   string
	CommentStart  string
	CommentEnd    string
}

// DefaultTags returns the delimiters used when a template does not ask for
// its own.
func DefaultTags() Tags {
	return Tags{
		BlockStart:    "{%",
		BlockEnd:      "%}",
		VariableStart: "{{",
		VariableEnd:   "}}",
		CommentStart:  "{#",
		CommentEnd:    "#}",
	}
}

// Options configures the tokenizer.
type Options struct {
	Tags         Tags
	TrimBlocks   bool
	LstripBlocks bool
}

const (
	whitespaceChars = " \n\t\r\u00A0"
	delimChars      = "()[]{}%*-+~/#,:|.<>=!"
	intChars        = "0123456789"
)

// Tokenizer walks over template source producing tokens.
type Tokenizer struct {
	str   []uint16
	index int
	len   int

	Lineno int
	Colno  int

	inCode bool

	Tags         Tags
	trimBlocks   bool
	lstripBlocks bool
}

// New returns a tokenizer for src.
func New(src string, opts Options) *Tokenizer {
	tags := opts.Tags
	def := DefaultTags()
	if tags.BlockStart == "" {
		tags.BlockStart = def.BlockStart
	}
	if tags.BlockEnd == "" {
		tags.BlockEnd = def.BlockEnd
	}
	if tags.VariableStart == "" {
		tags.VariableStart = def.VariableStart
	}
	if tags.VariableEnd == "" {
		tags.VariableEnd = def.VariableEnd
	}
	if tags.CommentStart == "" {
		tags.CommentStart = def.CommentStart
	}
	if tags.CommentEnd == "" {
		tags.CommentEnd = def.CommentEnd
	}
	units := utf16.Encode([]rune(src))
	return &Tokenizer{
		str:          units,
		len:          len(units),
		Tags:         tags,
		trimBlocks:   opts.TrimBlocks,
		lstripBlocks: opts.LstripBlocks,
	}
}

// State is the scanning position of the tokenizer, saved and restored by the
// Jinja compatibility layer.
type State struct {
	Index  int
	Lineno int
	Colno  int
}

// State returns the current scanning position.
func (t *Tokenizer) State() State {
	return State{Index: t.index, Lineno: t.Lineno, Colno: t.Colno}
}

// SetState restores a scanning position.
func (t *Tokenizer) SetState(s State) {
	t.index = s.Index
	t.Lineno = s.Lineno
	t.Colno = s.Colno
}

// NextToken returns the next token, or nil at the end of the source.
func (t *Tokenizer) NextToken() *Token {
	lineno, colno := t.Lineno, t.Colno

	if t.inCode {
		cur := t.current()
		if t.IsFinished() {
			return nil
		}
		if cur == '"' || cur == '\'' {
			return &Token{Type: TokenString, Value: t.parseString(cur), Lineno: lineno, Colno: colno}
		}
		if tok, ok := t.extract(whitespaceChars); ok {
			return &Token{Type: TokenWhitespace, Value: tok, Lineno: lineno, Colno: colno}
		}
		if tok, ok := t.extractString(t.Tags.BlockEnd); ok {
			return t.blockEndToken(tok, lineno, colno)
		}
		if tok, ok := t.extractString("-" + t.Tags.BlockEnd); ok {
			return t.blockEndToken(tok, lineno, colno)
		}
		if tok, ok := t.extractString(t.Tags.VariableEnd); ok {
			t.inCode = false
			return &Token{Type: TokenVariableEnd, Value: tok, Lineno: lineno, Colno: colno}
		}
		if tok, ok := t.extractString("-" + t.Tags.VariableEnd); ok {
			t.inCode = false
			return &Token{Type: TokenVariableEnd, Value: tok, Lineno: lineno, Colno: colno}
		}
		if cur == 'r' && t.at(t.index+1) == '/' {
			return t.regexToken(lineno, colno)
		}
		if cur < 0x80 && strings.IndexByte(delimChars, byte(cur)) != -1 {
			return t.delimToken(cur, lineno, colno)
		}
		return t.valueToken(lineno, colno)
	}
	return t.dataToken(lineno, colno)
}

func (t *Tokenizer) blockEndToken(tok string, lineno, colno int) *Token {
	t.inCode = false
	if t.trimBlocks {
		cur := t.current()
		if cur == '\n' {
			t.Forward()
		} else if cur == '\r' {
			t.Forward()
			if t.current() == '\n' {
				t.Forward()
			} else {
				t.back()
			}
		}
	}
	return &Token{Type: TokenBlockEnd, Value: tok, Lineno: lineno, Colno: colno}
}

func (t *Tokenizer) regexToken(lineno, colno int) *Token {
	t.forwardN(2)

	var body []uint16
	for !t.IsFinished() {
		if t.current() == '/' && t.previous() != '\\' {
			t.Forward()
			break
		}
		body = append(body, t.current())
		t.Forward()
	}

	var flags []uint16
	for !t.IsFinished() {
		c := t.current()
		if c == 'g' || c == 'i' || c == 'm' || c == 'y' {
			flags = append(flags, c)
			t.Forward()
		} else {
			break
		}
	}

	return &Token{
		Type:       TokenRegex,
		RegexBody:  decode(body),
		RegexFlags: decode(flags),
		Lineno:     lineno,
		Colno:      colno,
	}
}

func (t *Tokenizer) delimToken(cur uint16, lineno, colno int) *Token {
	t.Forward()
	complexOps := []string{"==", "===", "!=", "!==", "<=", ">=", "//", "**"}
	op := decode([]uint16{cur})
	curComplex := op + t.currentChar()
	if contains(complexOps, curComplex) {
		t.Forward()
		op = curComplex
		if contains(complexOps, curComplex+t.currentChar()) {
			op = curComplex + t.currentChar()
			t.Forward()
		}
	}

	var typ TokenType
	switch op {
	case "(":
		typ = TokenLeftParen
	case ")":
		typ = TokenRightParen
	case "[":
		typ = TokenLeftBracket
	case "]":
		typ = TokenRightBracket
	case "{":
		typ = TokenLeftCurly
	case "}":
		typ = TokenRightCurly
	case ",":
		typ = TokenComma
	case ":":
		typ = TokenColon
	case "~":
		typ = TokenTilde
	case "|":
		typ = TokenPipe
	default:
		typ = TokenOperator
	}
	return &Token{Type: typ, Value: op, Lineno: lineno, Colno: colno}
}

func (t *Tokenizer) valueToken(lineno, colno int) *Token {
	tok, _ := t.extractUntil(whitespaceChars + delimChars)

	switch {
	case isIntLiteral(tok):
		if t.current() == '.' {
			t.Forward()
			dec, _ := t.extract(intChars)
			return &Token{Type: TokenFloat, Value: tok + "." + dec, Lineno: lineno, Colno: colno}
		}
		return &Token{Type: TokenInt, Value: tok, Lineno: lineno, Colno: colno}
	case tok == "true" || tok == "false":
		return &Token{Type: TokenBoolean, Value: tok, Lineno: lineno, Colno: colno}
	case tok == "none", tok == "null":
		// null is treated as none so that "null is null" is true.
		return &Token{Type: TokenNone, Value: tok, Lineno: lineno, Colno: colno}
	case tok != "":
		return &Token{Type: TokenSymbol, Value: tok, Lineno: lineno, Colno: colno}
	}
	jserr.Throwf("Unexpected value while parsing: %s", tok)
	return nil
}

func isIntLiteral(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '-' || s[0] == '+' {
		s = s[1:]
	}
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

func (t *Tokenizer) dataToken(lineno, colno int) *Token {
	beginChars := firstChar(t.Tags.BlockStart) +
		firstChar(t.Tags.VariableStart) +
		firstChar(t.Tags.CommentStart) +
		firstChar(t.Tags.CommentEnd)

	if t.IsFinished() {
		return nil
	}
	if tok, ok := t.extractString(t.Tags.BlockStart + "-"); ok {
		t.inCode = true
		return &Token{Type: TokenBlockStart, Value: tok, Lineno: lineno, Colno: colno}
	}
	if tok, ok := t.extractString(t.Tags.BlockStart); ok {
		t.inCode = true
		return &Token{Type: TokenBlockStart, Value: tok, Lineno: lineno, Colno: colno}
	}
	if tok, ok := t.extractString(t.Tags.VariableStart + "-"); ok {
		t.inCode = true
		return &Token{Type: TokenVariableStart, Value: tok, Lineno: lineno, Colno: colno}
	}
	if tok, ok := t.extractString(t.Tags.VariableStart); ok {
		t.inCode = true
		return &Token{Type: TokenVariableStart, Value: tok, Lineno: lineno, Colno: colno}
	}

	tok := ""
	inComment := false
	if t.matches(t.Tags.CommentStart) {
		inComment = true
		tok, _ = t.extractString(t.Tags.CommentStart)
	}

	for {
		data, ok := t.extractUntil(beginChars)
		if !ok {
			if inComment {
				jserr.Throwf("expected end of comment, got end of file")
			}
			break
		}
		tok += data

		if !inComment && (t.matches(t.Tags.BlockStart) ||
			t.matches(t.Tags.VariableStart) ||
			t.matches(t.Tags.CommentStart)) {
			if t.lstripBlocks && t.matches(t.Tags.BlockStart) && t.Colno > 0 && t.Colno <= u16len(tok) {
				lastLine := u16sliceFrom(tok, u16len(tok)-t.Colno)
				if isAllWhitespace(lastLine) {
					tok = u16slice(tok, 0, u16len(tok)-t.Colno)
					if tok == "" {
						// All data removed: return the next token instead of
						// an empty data node.
						return t.NextToken()
					}
				}
			}
			break
		} else if t.matches(t.Tags.CommentEnd) {
			if !inComment {
				jserr.Throwf("unexpected end of comment")
			}
			end, _ := t.extractString(t.Tags.CommentEnd)
			tok += end
			break
		} else {
			tok += t.currentChar()
			t.Forward()
		}
	}

	typ := TokenData
	if inComment {
		typ = TokenComment
	}
	return &Token{Type: typ, Value: tok, Lineno: lineno, Colno: colno}
}

// isAllWhitespace reports whether s is a non-empty run of whitespace, the test
// the lstripBlocks option performs with /^\s+$/.
func isAllWhitespace(s string) bool {
	if s == "" {
		return false
	}
	return strings.TrimLeft(s, jsSpace) == ""
}

// jsSpace is the set of characters JavaScript's \s matches.
const jsSpace = " \t\n\v\f\r\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

func (t *Tokenizer) parseString(delimiter uint16) string {
	t.Forward()

	var out []uint16
	for !t.IsFinished() && t.current() != delimiter {
		cur := t.current()
		if cur == '\\' {
			t.Forward()
			switch {
			case t.current() == 'n':
				out = append(out, '\n')
			case t.current() == 't':
				out = append(out, '\t')
			case t.current() == 'r':
				out = append(out, '\r')
			case !t.IsFinished():
				out = append(out, t.current())
			}
			t.Forward()
		} else {
			out = append(out, cur)
			t.Forward()
		}
	}

	t.Forward()
	return decode(out)
}

func (t *Tokenizer) matches(s string) bool {
	units := utf16.Encode([]rune(s))
	if t.index+len(units) > t.len {
		return false
	}
	for i, u := range units {
		if t.str[t.index+i] != u {
			return false
		}
	}
	return true
}

func (t *Tokenizer) extractString(s string) (string, bool) {
	if t.matches(s) {
		t.forwardN(len(utf16.Encode([]rune(s))))
		return s, true
	}
	return "", false
}

// extractUntil pulls characters until one of the given characters is seen. The
// second result is false at the end of the source, which the original signals
// with a null return value.
func (t *Tokenizer) extractUntil(charString string) (string, bool) {
	return t.extractMatching(true, charString)
}

// extract pulls the run of characters that are in the given set.
func (t *Tokenizer) extract(charString string) (string, bool) {
	s, ok := t.extractMatching(false, charString)
	return s, ok && s != ""
}

func (t *Tokenizer) extractMatching(breakOnMatch bool, charString string) (string, bool) {
	if t.IsFinished() {
		return "", false
	}
	set := utf16.Encode([]rune(charString))
	inSet := func(u uint16) bool {
		for _, s := range set {
			if s == u {
				return true
			}
		}
		return false
	}

	if breakOnMatch == !inSet(t.current()) {
		out := []uint16{t.current()}
		t.Forward()
		for !t.IsFinished() && breakOnMatch == !inSet(t.current()) {
			out = append(out, t.current())
			t.Forward()
		}
		return decode(out), true
	}
	return "", true
}

// ExtractRawBlock scans for the next raw or endraw tag, returning the text up
// to and including the tag, the text before it and the tag name. It replaces
// the regular expression the original matches against the rest of the source,
// which looks for the literal {% and %} delimiters whatever the configured
// tags are.
func (t *Tokenizer) ExtractRawBlock(tagName, endTagName string) (all, pre, name string, ok bool) {
	for i := t.index; i < t.len; i++ {
		if !t.matchesAt(i, "{%") {
			continue
		}
		j := t.skipSpaceAt(i + 2)
		var found string
		switch {
		case t.matchesAt(j, tagName):
			found = tagName
		case t.matchesAt(j, endTagName):
			found = endTagName
		default:
			continue
		}
		j = t.skipSpaceAt(j + len(found))
		if !t.matchesAt(j, "%}") {
			continue
		}
		j += 2
		pre = decode(t.str[t.index:i])
		all = decode(t.str[t.index:j])
		t.forwardN(j - t.index)
		return all, pre, found, true
	}
	return "", "", "", false
}

func (t *Tokenizer) matchesAt(i int, s string) bool {
	units := utf16.Encode([]rune(s))
	if i+len(units) > t.len {
		return false
	}
	for k, u := range units {
		if t.str[i+k] != u {
			return false
		}
	}
	return true
}

func (t *Tokenizer) skipSpaceAt(i int) int {
	for i < t.len {
		r := rune(t.str[i])
		if !strings.ContainsRune(jsSpace, r) {
			break
		}
		i++
	}
	return i
}

// IsFinished reports whether the whole source has been consumed.
func (t *Tokenizer) IsFinished() bool { return t.index >= t.len }

func (t *Tokenizer) forwardN(n int) {
	for i := 0; i < n; i++ {
		t.Forward()
	}
}

// Forward advances one code unit, keeping the line and column up to date.
func (t *Tokenizer) Forward() {
	t.index++
	if t.previous() == '\n' {
		t.Lineno++
		t.Colno = 0
	} else {
		t.Colno++
	}
}

// BackN steps back n code units.
func (t *Tokenizer) BackN(n int) {
	for i := 0; i < n; i++ {
		t.back()
	}
}

func (t *Tokenizer) back() {
	t.index--
	if t.current() == '\n' {
		// The original reads an undefined field here, which fails the same way
		// every time a step back crosses a newline.
		jserr.ThrowType("Cannot read properties of undefined (reading 'lastIndexOf')")
	}
	t.Colno--
}

func (t *Tokenizer) current() uint16 {
	if !t.IsFinished() {
		return t.str[t.index]
	}
	return 0
}

func (t *Tokenizer) at(i int) uint16 {
	if i < 0 || i >= t.len {
		return 0
	}
	return t.str[i]
}

func (t *Tokenizer) previous() uint16 {
	return t.at(t.index - 1)
}

func (t *Tokenizer) currentChar() string {
	if t.IsFinished() {
		return ""
	}
	return decode([]uint16{t.current()})
}

func decode(units []uint16) string {
	if len(units) == 0 {
		return ""
	}
	return string(utf16.Decode(units))
}

// firstChar returns the first UTF-16 code unit of s as a string.
func firstChar(s string) string {
	units := utf16.Encode([]rune(s))
	if len(units) == 0 {
		return ""
	}
	return decode(units[:1])
}

// U16Len returns the length of s in UTF-16 code units, the length the original
// works with.
func U16Len(s string) int { return u16len(s) }

func u16len(s string) int { return len(utf16.Encode([]rune(s))) }

func u16slice(s string, start, end int) string {
	units := utf16.Encode([]rune(s))
	if start < 0 {
		start = 0
	}
	if end > len(units) {
		end = len(units)
	}
	if end <= start {
		return ""
	}
	return decode(units[start:end])
}

func u16sliceFrom(s string, start int) string {
	return u16slice(s, start, u16len(s))
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}
