package nunjucks

import (
	"strings"
)

// Token types produced by the lexer, matching the names the original uses in
// parse errors such as "expected block-end, got block-start".
const (
	tokenString        = "string"
	tokenWhitespace    = "whitespace"
	tokenData          = "data"
	tokenBlockStart    = "block-start"
	tokenBlockEnd      = "block-end"
	tokenVariableStart = "variable-start"
	tokenVariableEnd   = "variable-end"
	tokenComment       = "comment"
	tokenLeftParen     = "left-paren"
	tokenRightParen    = "right-paren"
	tokenLeftBracket   = "left-bracket"
	tokenRightBracket  = "right-bracket"
	tokenLeftCurly     = "left-curly"
	tokenRightCurly    = "right-curly"
	tokenOperator      = "operator"
	tokenComma         = "comma"
	tokenColon         = "colon"
	tokenTilde         = "tilde"
	tokenPipe          = "pipe"
	tokenInt           = "int"
	tokenFloat         = "float"
	tokenBoolean       = "boolean"
	tokenNone          = "none"
	tokenSymbol        = "symbol"
	tokenSpecial       = "special"
	tokenRegex         = "regex"
)

// Pos returns the position of the token.
func (t *token) Pos() Pos { return Pos{Lineno: t.lineno, Colno: t.colno} }

// backN steps back n code units.
func (tk *tokenizer) backN(n int) {
	for i := 0; i < n; i++ {
		tk.back()
	}
}

// token is a lexical token with its position in the source, counted in lines
// and code units. start records where the token begins in code units, which
// the jinja slice parsing uses to rewind the lexer.
type token struct {
	typ    string
	value  string
	lineno int
	colno  int
	start  int
}

// Tags holds the delimiters of a template, as configured by the tags option.
type Tags struct {
	BlockStart    string
	BlockEnd      string
	VariableStart string
	VariableEnd   string
	CommentStart  string
	CommentEnd    string
}

// tags are the code unit form of Tags, used by the tokenizer.
type tags struct {
	blockStart    []uint16
	blockEnd      []uint16
	variableStart []uint16
	variableEnd   []uint16
	commentStart  []uint16
	commentEnd    []uint16
}

// units converts a Go string to code units.
func units(s string) []uint16 { return strUnits(s) }

// defaultTags are the delimiters of a plain template.
func defaultTags() tags {
	return tags{
		blockStart:    units("{%"),
		blockEnd:      units("%}"),
		variableStart: units("{{"),
		variableEnd:   units("}}"),
		commentStart:  units("{#"),
		commentEnd:    units("#}"),
	}
}

// Options configure parsing and rendering, mirroring the options of the
// original Environment.
type Options struct {
	Autoescape       *bool
	ThrowOnUndefined bool
	TrimBlocks       bool
	LstripBlocks     bool
	Tags             *Tags
	Dev              bool
}

// lexerFlags control the tokenizer.
type lexerFlags struct {
	tags         tags
	trimBlocks   bool
	lstripBlocks bool
}

func newLexerFlags(opts *Options) lexerFlags {
	f := lexerFlags{tags: defaultTags()}
	if opts != nil {
		f.trimBlocks = opts.TrimBlocks
		f.lstripBlocks = opts.LstripBlocks
		if opts.Tags != nil {
			c := opts.Tags
			if c.BlockStart != "" {
				f.tags.blockStart = units(c.BlockStart)
			}
			if c.BlockEnd != "" {
				f.tags.blockEnd = units(c.BlockEnd)
			}
			if c.VariableStart != "" {
				f.tags.variableStart = units(c.VariableStart)
			}
			if c.VariableEnd != "" {
				f.tags.variableEnd = units(c.VariableEnd)
			}
			if c.CommentStart != "" {
				f.tags.commentStart = units(c.CommentStart)
			}
			if c.CommentEnd != "" {
				f.tags.commentEnd = units(c.CommentEnd)
			}
		}
	}
	return f
}

const (
	// whitespaceChars is the set the lexer breaks on, which includes the
	// non breaking space the original uses.
	whitespaceChars = " \n\t\r "
	delimChars      = "()[]{}%*-+~/#,:|.<>=!"
	intChars        = "0123456789"
)

// tokenizer turns template source into tokens, one at a time. It works on
// UTF-16 code units so that positions and lengths match the original.
type tokenizer struct {
	src    []uint16
	index  int
	lineno int
	colno  int

	inCode bool
	flags  lexerFlags
}

// tagIsUsable reports whether a delimiter is a string, and panics with the
// error the original produces otherwise. The sentinel starts with a NUL code
// unit, which no real delimiter can contain.
func tagIsUsable(us []uint16, name string) {
	if len(us) > 0 && us[0] == 0 {
		panic(newTypeError("this.tags." + name + ".charAt is not a function"))
	}
}

// newTokenizer builds a tokenizer for src.
func newTokenizer(src string, opts *Options) *tokenizer {
	return &tokenizer{src: strUnits(src), flags: newLexerFlags(opts)}
}

// nextToken returns the next token, or nil at the end of the source. The
// token records the code unit index it starts at, so that the parser can
// rewind to it.
func (tk *tokenizer) nextToken() *token {
	start := tk.index
	t := tk.lexToken()
	if t != nil {
		t.start = start
	}
	return t
}

// lexToken returns the next token without recording its start.
func (tk *tokenizer) lexToken() *token {
	lineno, colno := tk.lineno, tk.colno
	if tk.inCode {
		return tk.nextCodeToken(lineno, colno)
	}
	return tk.nextDataToken(lineno, colno)
}

// nextCodeToken lexes inside a tag.
func (tk *tokenizer) nextCodeToken(lineno, colno int) *token {
	if tk.isFinished() {
		return nil
	}
	tagIsUsable(tk.flags.tags.blockEnd, "BLOCK_END")
	tagIsUsable(tk.flags.tags.variableEnd, "VARIABLE_END")
	cur := tk.current()
	if cur == '"' || cur == '\'' {
		return tok(tokenString, tk.parseString(cur), lineno, colno)
	}
	if t, ok := tk.extractIn(whitespaceChars); ok && t != "" {
		return tok(tokenWhitespace, t, lineno, colno)
	}
	for _, end := range [][]uint16{tk.flags.tags.blockEnd, prependTag('-', tk.flags.tags.blockEnd)} {
		if t, ok := tk.extractUnits(end); ok {
			tk.inCode = false
			if tk.flags.trimBlocks {
				cur = tk.current()
				if cur == '\n' {
					tk.forward()
				} else if cur == '\r' {
					tk.forward()
					cur = tk.current()
					if cur == '\n' {
						tk.forward()
					} else {
						tk.back()
					}
				}
			}
			return tok(tokenBlockEnd, unitsToStr(t), lineno, colno)
		}
	}
	for _, end := range [][]uint16{tk.flags.tags.variableEnd, prependTag('-', tk.flags.tags.variableEnd)} {
		if _, ok := tk.extractUnits(end); ok {
			tk.inCode = false
			return tok(tokenVariableEnd, unitsToStr(end), lineno, colno)
		}
	}
	if cur == 'r' && tk.charAt(tk.index+1) == '/' {
		return tk.lexRegex(lineno, colno)
	}
	if strings.ContainsRune(delimChars, cur) {
		return tk.lexDelimiter(cur, lineno, colno)
	}

	t := tk.extractUntilStr(whitespaceChars + delimChars)
	switch {
	case matchesInt(t):
		if tk.current() == '.' {
			tk.forward()
			dec, _ := tk.extractIn(intChars)
			return tok(tokenFloat, t+"."+dec, lineno, colno)
		}
		return tok(tokenInt, t, lineno, colno)
	case t == "true" || t == "false":
		return tok(tokenBoolean, t, lineno, colno)
	case t == "none" || t == "null":
		return tok(tokenNone, t, lineno, colno)
	case t != "":
		return tok(tokenSymbol, t, lineno, colno)
	default:
		panic(newJSError("Error", "Unexpected value while parsing: "+t))
	}
}

// appendTag adds a character after a code unit slice, for the whitespace
// control form of the start delimiters: "{%-".
func appendTag(r rune, us []uint16) []uint16 {
	return append(append([]uint16{}, us...), uint16(r))
}

// prependTag adds a character before a code unit slice, for the whitespace
// control form of the end delimiters: "-%}".
func prependTag(r rune, us []uint16) []uint16 {
	return append([]uint16{uint16(r)}, us...)
}

// lexDelimiter lexes an operator or bracket.
func (tk *tokenizer) lexDelimiter(cur rune, lineno, colno int) *token {
	tk.forward()
	complexOps := []string{"==", "===", "!=", "!==", "<=", ">=", "//", "**"}
	curComplex := string(cur) + tk.currentStr()
	if contains(complexOps, curComplex) {
		tk.forward()
		curStr := curComplex
		if contains(complexOps, curComplex+tk.currentStr()) {
			curStr = curComplex + tk.currentStr()
			tk.forward()
		}
		return tok(operatorType(curStr), curStr, lineno, colno)
	}
	return tok(operatorType(string(cur)), string(cur), lineno, colno)
}

// operatorType maps an operator to its token type.
func operatorType(op string) string {
	switch op {
	case "(":
		return tokenLeftParen
	case ")":
		return tokenRightParen
	case "[":
		return tokenLeftBracket
	case "]":
		return tokenRightBracket
	case "{":
		return tokenLeftCurly
	case "}":
		return tokenRightCurly
	case ",":
		return tokenComma
	case ":":
		return tokenColon
	case "~":
		return tokenTilde
	case "|":
		return tokenPipe
	}
	return tokenOperator
}

// lexRegex lexes a regular expression literal.
func (tk *tokenizer) lexRegex(lineno, colno int) *token {
	tk.forwardN(2)
	var body strings.Builder
	for !tk.isFinished() {
		if tk.current() == '/' && tk.previous() != '\\' {
			tk.forward()
			break
		}
		body.WriteRune(tk.current())
		tk.forward()
	}
	var flags strings.Builder
	for !tk.isFinished() {
		if strings.ContainsRune("gimy", tk.current()) {
			flags.WriteRune(tk.current())
			tk.forward()
			continue
		}
		break
	}
	return tok(tokenRegex, body.String()+"\x00"+flags.String(), lineno, colno)
}

// nextDataToken lexes template text, breaking on tag delimiters.
func (tk *tokenizer) nextDataToken(lineno, colno int) *token {
	tagIsUsable(tk.flags.tags.blockStart, "BLOCK_START")
	tagIsUsable(tk.flags.tags.variableStart, "VARIABLE_START")
	tagIsUsable(tk.flags.tags.commentStart, "COMMENT_START")
	tagIsUsable(tk.flags.tags.commentEnd, "COMMENT_END")
	beginChars := string([]rune{
		rune(tk.flags.tags.blockStart[0]),
		rune(tk.flags.tags.variableStart[0]),
		rune(tk.flags.tags.commentStart[0]),
		rune(tk.flags.tags.commentEnd[0]),
	})

	if tk.isFinished() {
		return nil
	}
	for _, start := range [][]uint16{appendTag('-', tk.flags.tags.blockStart), tk.flags.tags.blockStart} {
		if t, ok := tk.extractUnits(start); ok {
			tk.inCode = true
			return tok(tokenBlockStart, unitsToStr(t), lineno, colno)
		}
	}
	for _, start := range [][]uint16{appendTag('-', tk.flags.tags.variableStart), tk.flags.tags.variableStart} {
		if t, ok := tk.extractUnits(start); ok {
			tk.inCode = true
			return tok(tokenVariableStart, unitsToStr(t), lineno, colno)
		}
	}

	var acc []uint16
	inComment := false
	if tk.matchesUnits(tk.flags.tags.commentStart) {
		inComment = true
		acc = append(acc, tk.flags.tags.commentStart...)
		tk.forwardN(len(tk.flags.tags.commentStart))
	}

	var data []uint16
	var ok bool
	for {
		data, ok = tk.extractUntil(beginChars)
		if !ok {
			break
		}
		acc = append(acc, data...)

		startTag := tk.matchesUnits(tk.flags.tags.blockStart) || tk.matchesUnits(tk.flags.tags.variableStart) ||
			tk.matchesUnits(tk.flags.tags.commentStart)
		if startTag && !inComment {
			if tk.flags.lstripBlocks && tk.matchesUnits(tk.flags.tags.blockStart) &&
				tk.colno > 0 && tk.colno <= len(acc) {
				if isAllWhitespace(unitsToStr(acc[len(acc)-tk.colno:])) {
					acc = acc[:len(acc)-tk.colno]
					if len(acc) == 0 {
						return tk.nextToken()
					}
				}
			}
			break
		} else if tk.matchesUnits(tk.flags.tags.commentEnd) {
			if !inComment {
				panic(newJSError("Error", "unexpected end of comment"))
			}
			acc = append(acc, tk.flags.tags.commentEnd...)
			tk.forwardN(len(tk.flags.tags.commentEnd))
			break
		} else {
			if tk.isFinished() {
				// The original adds the empty rest of the source and stops,
				// which leaves the loop as if the data had run out.
				ok = false
				break
			}
			acc = append(acc, tk.currentUnit())
			tk.forward()
		}
	}

	if !ok && inComment {
		panic(newJSError("Error", "expected end of comment, got end of file"))
	}
	if inComment {
		return tok(tokenComment, unitsToStr(acc), lineno, colno)
	}
	return tok(tokenData, unitsToStr(acc), lineno, colno)
}

// tok builds a token at the given position.
func tok(typ, value string, lineno, colno int) *token {
	return &token{typ: typ, value: value, lineno: lineno, colno: colno, start: -1}
}

// parseString reads a quoted string literal.
func (tk *tokenizer) parseString(delimiter rune) string {
	tk.forward()
	var str []rune
	for !tk.isFinished() && tk.current() != delimiter {
		cur := tk.current()
		if cur == '\\' {
			tk.forward()
			switch tk.current() {
			case 'n':
				str = append(str, '\n')
			case 't':
				str = append(str, '\t')
			case 'r':
				str = append(str, '\r')
			default:
				str = append(str, tk.current())
			}
			tk.forward()
			continue
		}
		str = append(str, cur)
		tk.forward()
	}
	tk.forward()
	return string(str)
}

// extractUnits consumes the given code units if they are at the current
// position.
func (tk *tokenizer) extractUnits(us []uint16) ([]uint16, bool) {
	if tk.matchesUnits(us) {
		tk.forwardN(len(us))
		return us, true
	}
	return nil, false
}

// matchesUnits reports whether the source at the current position starts with
// the given code units.
func (tk *tokenizer) matchesUnits(us []uint16) bool {
	if tk.index+len(us) > len(tk.src) {
		return false
	}
	for i, u := range us {
		if tk.src[tk.index+i] != u {
			return false
		}
	}
	return true
}

// extractIn consumes the characters of set that appear at the current
// position.
func (tk *tokenizer) extractIn(set string) (string, bool) {
	return tk.extractMatching(false, set)
}

// extractUntilStr consumes characters until one of set appears.
func (tk *tokenizer) extractUntilStr(set string) string {
	t, _ := tk.extractMatching(true, set)
	return t
}

// extractUntil consumes code units until one of the characters in set
// appears. The second result is false at the end of the source.
func (tk *tokenizer) extractUntil(set string) ([]uint16, bool) {
	if tk.isFinished() {
		return nil, false
	}
	var out []uint16
	for !tk.isFinished() && !strings.ContainsRune(set, rune(tk.currentUnit())) {
		out = append(out, tk.currentUnit())
		tk.forward()
	}
	return out, true
}

// extractMatching pulls out characters until, or while, they are in set,
// following the original implementation character by character.
func (tk *tokenizer) extractMatching(breakOnMatch bool, set string) (string, bool) {
	if tk.isFinished() {
		return "", false
	}
	inSet := func(u uint16) bool { return strings.ContainsRune(set, rune(u)) }

	if breakOnMatch == inSet(tk.currentUnit()) {
		return "", true
	}
	var out []rune
	out = append(out, tk.current())
	tk.forward()
	for {
		if breakOnMatch == inSet(tk.currentUnit()) || tk.isFinished() {
			break
		}
		out = append(out, tk.current())
		tk.forward()
	}
	return string(out), true
}

// isFinished reports whether the source is exhausted.
func (tk *tokenizer) isFinished() bool { return tk.index >= len(tk.src) }

// forward advances one code unit, tracking the line and column.
func (tk *tokenizer) forward() {
	tk.index++
	if tk.previousUnit() == '\n' {
		tk.lineno++
		tk.colno = 0
	} else {
		tk.colno++
	}
}

// forwardN advances n code units.
func (tk *tokenizer) forwardN(n int) {
	for i := 0; i < n; i++ {
		tk.forward()
	}
}

// back steps back one code unit.
func (tk *tokenizer) back() {
	tk.index--
	if tk.currentUnit() == '\n' {
		tk.lineno--
		idx := -1
		for i := tk.index - 1; i >= 0; i-- {
			if tk.src[i] == '\n' {
				idx = i
				break
			}
		}
		if idx == -1 {
			tk.colno = tk.index
		} else {
			tk.colno = tk.index - idx
		}
	} else {
		tk.colno--
	}
}

// current returns the character at the current position, or 0 at the end.
func (tk *tokenizer) current() rune {
	if !tk.isFinished() {
		return rune(tk.src[tk.index])
	}
	return 0
}

// currentUnit returns the code unit at the current position.
func (tk *tokenizer) currentUnit() uint16 {
	if !tk.isFinished() {
		return tk.src[tk.index]
	}
	return 0
}

// currentStr returns the character at the current position as a one character
// string, or "" at the end of the source.
func (tk *tokenizer) currentStr() string {
	if !tk.isFinished() {
		return string(rune(tk.src[tk.index]))
	}
	return ""
}

// charAt returns the character at the given code unit index.
func (tk *tokenizer) charAt(i int) rune {
	if i < 0 || i >= len(tk.src) {
		return 0
	}
	return rune(tk.src[i])
}

// previous returns the character before the current position.
func (tk *tokenizer) previous() rune { return tk.charAt(tk.index - 1) }

// previousUnit returns the code unit before the current position.
func (tk *tokenizer) previousUnit() uint16 {
	if tk.index-1 < 0 || tk.index-1 >= len(tk.src) {
		return 0
	}
	return tk.src[tk.index-1]
}

// extractRegex applies a regular expression to the rest of the source, used
// by the raw tag, and consumes whatever matched.
func (tk *tokenizer) extractRegex(re *RegExp) ([]string, bool) {
	rest := unitsToStr(tk.src[tk.index:])
	m, ok := re.execString(rest)
	if !ok || m[0] == "" {
		return nil, false
	}
	tk.forwardN(jsStrLen(m[0]))
	return m, true
}

// contains reports whether the list holds s.
func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// matchesInt reports whether the token text is an integer literal.
func matchesInt(t string) bool {
	if t == "" {
		return false
	}
	i := 0
	if t[0] == '-' || t[0] == '+' {
		i++
	}
	if i >= len(t) {
		return false
	}
	for ; i < len(t); i++ {
		if t[i] < '0' || t[i] > '9' {
			return false
		}
	}
	return true
}

// isAllWhitespace reports whether s is non-empty and all whitespace.
func isAllWhitespace(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isJSUnicodeSpace(r) {
			return false
		}
	}
	return true
}
