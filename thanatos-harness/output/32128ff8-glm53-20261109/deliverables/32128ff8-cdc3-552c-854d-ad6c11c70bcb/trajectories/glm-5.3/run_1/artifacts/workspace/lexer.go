package jinja

import (
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Token types.
const (
	tkAdd        = "add"
	tkAssign     = "assign"
	tkColon      = "colon"
	tkComma      = "comma"
	tkDiv        = "div"
	tkDot        = "dot"
	tkEq         = "eq"
	tkFloorDiv   = "floordiv"
	tkGt         = "gt"
	tkGteq       = "gteq"
	tkLbrace     = "lbrace"
	tkLbracket   = "lbracket"
	tkLparen     = "lparen"
	tkLt         = "lt"
	tkLteq       = "lteq"
	tkMod        = "mod"
	tkMul        = "mul"
	tkNe         = "ne"
	tkPipe       = "pipe"
	tkPow        = "pow"
	tkRbrace     = "rbrace"
	tkRbracket   = "rbracket"
	tkRparen     = "rparen"
	tkSemicolon  = "semicolon"
	tkSub        = "sub"
	tkTilde      = "tilde"
	tkWhitespace = "whitespace"
	tkFloat      = "float"
	tkInteger    = "integer"
	tkName       = "name"
	tkString     = "string"
	tkOperator   = "operator"
	tkBlockBegin = "block_begin"
	tkBlockEnd   = "block_end"
	tkVarBegin   = "variable_begin"
	tkVarEnd     = "variable_end"
	tkRawBegin   = "raw_begin"
	tkRawEnd     = "raw_end"
	tkCommentBeg = "comment_begin"
	tkCommentEnd = "comment_end"
	tkComment    = "comment"
	tkLineStmtB  = "linestatement_begin"
	tkLineStmtE  = "linestatement_end"
	tkLineCommB  = "linecomment_begin"
	tkLineCommE  = "linecomment_end"
	tkLineComm   = "linecomment"
	tkData       = "data"
	tkInitial    = "initial"
	tkEOF        = "eof"
)

var operators = map[string]string{
	"+": tkAdd, "-": tkSub, "/": tkDiv, "//": tkFloorDiv, "*": tkMul, "%": tkMod,
	"**": tkPow, "~": tkTilde, "[": tkLbracket, "]": tkRbracket, "(": tkLparen,
	")": tkRparen, "{": tkLbrace, "}": tkRbrace, "==": tkEq, "!=": tkNe,
	">": tkGt, ">=": tkGteq, "<": tkLt, "<=": tkLteq, "=": tkAssign, ".": tkDot,
	":": tkColon, "|": tkPipe, ",": tkComma, ";": tkSemicolon,
}

// operatorsSorted: longest first; equal lengths in descending lex order,
// matching sorted(reverse=True) over the operator strings.
var operatorsSorted = []string{
	"//", "**", "==", "!=", ">=", "<=",
	"(", ")", "[", "]", "{", "}", "+", "-", "*", "/", "%", "~", "<", ">",
	"=", ".", ":", "|", ",", ";",
}

var reverseOperators = func() map[string]string {
	m := make(map[string]string)
	for k, v := range operators {
		m[v] = k
	}
	return m
}()

func describeTokenType(typ string) string {
	if v, ok := reverseOperators[typ]; ok {
		return v
	}
	switch typ {
	case tkCommentBeg:
		return "begin of comment"
	case tkCommentEnd:
		return "end of comment"
	case tkComment:
		return "comment"
	case tkLineComm:
		return "comment"
	case tkBlockEnd:
		return "end of statement block"
	case tkVarBegin:
		return "begin of print statement"
	case tkVarEnd:
		return "end of print statement"
	case tkLineStmtB:
		return "begin of line statement"
	case tkLineStmtE:
		return "end of line statement"
	case tkData:
		return "template data / text"
	case tkEOF:
		return "end of template"
	}
	return typ
}

// describeToken returns the description used in error messages.
func describeToken(t token) string {
	if t.typ == tkName {
		return t.val
	}
	return describeTokenType(t.typ)
}

func describeTokenExpr(expr string) string {
	if i := strings.Index(expr, ":"); i >= 0 {
		typ := expr[:i]
		val := expr[i+1:]
		if typ == tkName {
			return val
		}
		return describeTokenType(typ)
	}
	return describeTokenType(expr)
}

// token is a lexed token.
type token struct {
	lineno int
	typ    string
	val    string
}

// tokenTest implements Token.test.
func (t token) test(expr string) bool {
	if t.typ == expr {
		return true
	}
	if i := strings.Index(expr, ":"); i >= 0 {
		return expr[:i] == t.typ && expr[i+1:] == t.val
	}
	return false
}

func (t token) testAny(exprs ...string) bool {
	for _, e := range exprs {
		if t.test(e) {
			return true
		}
	}
	return false
}

// lexer holds the configuration for one environment.
type lexer struct {
	env            *Environment
	blockStart     string
	blockEnd       string
	variableStart  string
	variableEnd    string
	commentStart   string
	commentEnd     string
	stmtPrefix     string
	stmtPrefixSet  bool
	commPrefix     string
	commPrefixSet  bool
	trimBlocks     bool
	lstripBlocks   bool
	newlineSeq     string
	keepTrailingNl bool
}

func newLexer(e *Environment) *lexer {
	return &lexer{
		env:            e,
		blockStart:     e.blockStart,
		blockEnd:       e.blockEnd,
		variableStart:  e.variableStart,
		variableEnd:    e.variableEnd,
		commentStart:   e.commentStart,
		commentEnd:     e.commentEnd,
		stmtPrefix:     e.lineStatementPrefix,
		stmtPrefixSet:  e.lineStatementPrefix != "",
		commPrefix:     e.lineCommentPrefix,
		commPrefixSet:  e.lineCommentPrefix != "",
		trimBlocks:     e.trimBlocks,
		lstripBlocks:   e.lstripBlocks,
		newlineSeq:     e.newlineSequence,
		keepTrailingNl: e.keepTrailingNewline,
	}
}

// isSpaceTab reports c in [ \t\v] (the linestatement prefix whitespace class).
func isSpaceTab(r rune) bool { return r == ' ' || r == '\t' || r == '\v' }

// hspace reports [^\S\r\n]: whitespace without newlines.
func hspace(r rune) bool {
	if r == '\r' || r == '\n' {
		return false
	}
	return unicode.IsSpace(r)
}

type lexState struct {
	l                *lexer
	src              string
	pos              int
	lineno           int
	stack            []string
	balance          []byte
	lineSt           bool
	name             string
	strippedNewlines int
	done             bool
	err              *Error
}

// tokenize lexes a source into a wrapped token list.
func (l *lexer) tokenize(src string, name string) ([]token, *Error) {
	parts := splitNewlines(src)
	if !l.keepTrailingNl && len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	normalized := strings.Join(parts, "\n")

	st := &lexState{l: l, src: normalized, name: name, lineno: 1, lineSt: true}
	st.stack = []string{"root"}
	var raw []token
	if err := st.run(&raw); err != nil {
		return nil, err
	}
	return st.wrap(raw)
}

// wrap converts the raw token stream into the tokens the parser sees.
func (st *lexState) wrap(in []token) ([]token, *Error) {
	out := make([]token, 0, len(in))
	for _, t := range in {
		switch t.typ {
		case tkCommentBeg, tkComment, tkCommentEnd, tkWhitespace,
			tkLineCommB, tkLineCommE, tkLineComm:
			continue
		case tkRawBegin, tkRawEnd:
			continue
		case tkLineStmtB:
			out = append(out, token{t.lineno, tkBlockBegin, t.val})
			continue
		case tkLineStmtE:
			out = append(out, token{t.lineno, tkBlockEnd, t.val})
			continue
		case tkString:
			val, err := unescapeStringLit(t.val, st.l.newlineSeq)
			if err != nil {
				st.err = syntaxError(err.Error(), t.lineno, st.name, "")
				return nil, st.err
			}
			out = append(out, token{t.lineno, tkString, val})
			continue
		case tkName:
			if !isIdentifier(t.val) {
				st.err = syntaxError("Invalid character in identifier", t.lineno, st.name, "")
				return nil, st.err
			}
			out = append(out, t)
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

// splitNewlines returns the non-separator parts of newline_re.split(source).
func splitNewlines(src string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(src); {
		if src[i] == '\r' {
			end := i
			i++
			if i < len(src) && src[i] == '\n' {
				i++
			}
			parts = append(parts, src[start:end])
			start = i
		} else if src[i] == '\n' {
			parts = append(parts, src[start:i])
			start = i + 1
			i++
		} else {
			i++
		}
	}
	parts = append(parts, src[start:])
	return parts
}

func (st *lexState) fail(msg string) {
	if st.err == nil {
		st.err = syntaxError(msg, st.lineno, st.name, "")
	}
}

// matchRoot finds the next begin marker at or after st.pos.
// It returns the data before it, the marker kind, the whitespace control
// sign and the offset of the marker.
func (st *lexState) matchRoot() (string, string, string, int, bool) {

	src := st.src
	var bestKind, bestSign string
	bestOff := -1
	for p := st.pos; p <= len(src); p++ {
		kind, sign, ok := st.matchTagAt(p)
		if ok {
			bestKind, bestSign, bestOff = kind, sign, p
			break
		}
	}
	if bestOff < 0 {
		return "", "", "", 0, false
	}
	return src[st.pos:bestOff], bestKind, bestSign, bestOff, true
}

// matchTagAt checks the begin markers at position p in priority order:
// raw first, then markers by length descending (ties by descending name).
func (st *lexState) matchTagAt(p int) (string, string, bool) {
	l := st.l
	src := st.src
	// raw begin: block_start (sign)? \s* raw \s* (-block_end \s* | block_end)
	if strings.HasPrefix(src[p:], l.blockStart) {
		q := p + len(l.blockStart)
		sign := ""
		if q < len(src) && (src[q] == '-' || src[q] == '+') {
			sign = string(src[q])
			q++
		}
		q2 := q
		for q2 < len(src) && isPySpace(rune(src[q2])) {
			q2++
		}
		if strings.HasPrefix(src[q2:], "raw") {
			q3 := q2 + len("raw")
			for q3 < len(src) && isPySpace(rune(src[q3])) {
				q3++
			}
			if strings.HasPrefix(src[q3:], "-"+l.blockEnd) {
				return tkRawBegin, sign, true
			}
			if strings.HasPrefix(src[q3:], l.blockEnd) {
				return tkRawBegin, sign, true
			}
		}
	}
	type rule struct {
		name, prefix string
		length       int
	}
	rules := []rule{}
	if l.variableStart != "" {
		rules = append(rules, rule{tkVarBegin, l.variableStart, len(l.variableStart)})
	}
	if l.stmtPrefixSet {
		rules = append(rules, rule{tkLineStmtB, l.stmtPrefix, len(l.stmtPrefix)})
	}
	if l.commPrefixSet {
		rules = append(rules, rule{tkLineCommB, l.commPrefix, len(l.commPrefix)})
	}
	if l.commentStart != "" {
		rules = append(rules, rule{tkCommentBeg, l.commentStart, len(l.commentStart)})
	}
	if l.blockStart != "" {
		rules = append(rules, rule{tkBlockBegin, l.blockStart, len(l.blockStart)})
	}
	// sorted(rules, reverse=True) on (length, name, pattern)
	for i := 0; i < len(rules); i++ {
		for j := i + 1; j < len(rules); j++ {
			if rules[j].length > rules[i].length ||
				(rules[j].length == rules[i].length && rules[j].name > rules[i].name) {
				rules[i], rules[j] = rules[j], rules[i]
			}
		}
	}
	for _, r := range rules {
		switch r.name {
		case tkVarBegin, tkCommentBeg, tkBlockBegin:
			if strings.HasPrefix(src[p:], r.prefix) {
				q := p + len(r.prefix)
				sign := ""
				if q < len(src) && (src[q] == '-' || src[q] == '+') {
					sign = string(src[q])
				}
				return r.name, sign, true
			}
		case tkLineStmtB:
			if p == 0 || src[p-1] == '\n' {
				q := p
				for q < len(src) && isSpaceTab(rune(src[q])) {
					q++
				}
				if strings.HasPrefix(src[q:], r.prefix) {
					sign := ""
					if q+len(r.prefix) < len(src) && (src[q+len(r.prefix)] == '-' || src[q+len(r.prefix)] == '+') {
						sign = string(src[q+len(r.prefix)])
					}
					return r.name, sign, true
				}
			}
		case tkLineCommB:
			atLineStart := p == 0 || src[p-1] == '\n'
			prevNonSpace := p > 0 && !unicode.IsSpace(rune(src[p-1]))
			if atLineStart || prevNonSpace {
				q := p
				for q < len(src) && hspace(rune(src[q])) {
					q++
				}
				if strings.HasPrefix(src[q:], r.prefix) {
					sign := ""
					if q+len(r.prefix) < len(src) && (src[q+len(r.prefix)] == '-' || src[q+len(r.prefix)] == '+') {
						sign = string(src[q+len(r.prefix)])
					}
					return r.name, sign, true
				}
			}
		}
	}
	return "", "", false
}

// run lexes the whole source in st.src.
func (st *lexState) run(out *[]token) *Error {
	src := st.src
	for {
		if st.err != nil || st.done {
			return st.err
		}
		state := st.stack[len(st.stack)-1]
		if st.pos >= len(src) && state == "root" {
			return nil
		}
		switch state {
		case "root":
			st.lexRoot(out)
		case tkCommentBeg:
			st.lexComment(out)
		case tkBlockBegin:
			st.lexTagBlock(out, true)
		case tkVarBegin:
			st.lexTagBlock(out, false)
		case tkRawBegin:
			st.lexRaw(out)
		case tkLineStmtB:
			st.lexLineStmt(out)
		case tkLineCommB:
			st.lexLineComment(out)
		default:
			st.fail("internal lexer error")
		}
	}
}

func (st *lexState) lexRoot(out *[]token) {
	src := st.src
	data, kind, sign, off, ok := st.matchRoot()
	if !ok {
		rest := src[st.pos:]
		if rest != "" {
			st.emitData(out, rest)
		}
		st.pos = len(src)
		return
	}
	st.emitBegin(out, data, kind, sign, off)
}

// emitBegin emits the data before a begin marker (with whitespace control)
// and the marker token itself, then pushes the new state.  The marker's
// token value includes the + or - sign, like the original's root rule.
func (st *lexState) emitBegin(out *[]token, data, kind, sign string, off int) {
	src := st.src
	st.pos = off
	newData, matchLen := st.applyStrip(data, kind, sign, off)
	st.emitData(out, newData)
	st.lineno += strings.Count(newData, "\n") + st.strippedNewlines
	st.strippedNewlines = 0
	mEnd := off + matchLen
	if sign != "" && (kind == tkBlockBegin || kind == tkVarBegin ||
		kind == tkCommentBeg || kind == tkLineStmtB || kind == tkLineCommB) {
		mEnd++
	}
	mtext := src[off:mEnd]
	st.emit(out, kind, mtext)
	st.lineno += strings.Count(mtext, "\n")
	st.pos = mEnd
	st.stack = append(st.stack, kind)
	st.lineSt = strings.HasSuffix(data+mtext, "\n")
}

// applyStrip implements the whitespace control before a begin marker and
// returns the adjusted data and the length of the matched marker.
func (st *lexState) applyStrip(data, kind, sign string, off int) (string, int) {
	l := st.l

	matchLen := st.markerLen(kind, off)
	if sign == "-" {
		stripped := strings.TrimRightFunc(data, unicode.IsSpace)
		st.strippedNewlines = strings.Count(data, "\n") - strings.Count(stripped, "\n")
		return stripped, matchLen
	}
	if sign == "+" || !l.lstripBlocks {
		return data, matchLen
	}
	if kind == tkVarBegin {
		return data, matchLen
	}
	lpos := strings.LastIndex(data, "\n") + 1
	if lpos > 0 || st.lineSt {
		tail := data[lpos:]
		if tail != "" && isAllSpace(tail) {
			return data[:lpos], matchLen
		}
	}
	return data, matchLen
}

// markerLen returns the length of the begin marker at off.
func (st *lexState) markerLen(kind string, off int) int {
	l := st.l
	src := st.src
	switch kind {
	case tkRawBegin:
		q := off + len(l.blockStart)
		if q < len(src) && (src[q] == '-' || src[q] == '+') {
			q++
		}
		for q < len(src) && isPySpace(rune(src[q])) {
			q++
		}
		q += len("raw")
		for q < len(src) && isPySpace(rune(src[q])) {
			q++
		}
		if strings.HasPrefix(src[q:], "-"+l.blockEnd) {
			q++
			q += len(l.blockEnd)
			for q < len(src) && isPySpace(rune(src[q])) {
				q++
			}
		} else {
			q += len(l.blockEnd)
		}
		return q - off
	case tkVarBegin:
		return len(l.variableStart)
	case tkCommentBeg:
		return len(l.commentStart)
	case tkBlockBegin:
		return len(l.blockStart)
	case tkLineStmtB:
		q := off
		for q < len(src) && isSpaceTab(rune(src[q])) {
			q++
		}
		return q + len(l.stmtPrefix) - off
	case tkLineCommB:
		q := off
		for q < len(src) && hspace(rune(src[q])) {
			q++
		}
		return q + len(l.commPrefix) - off
	}
	return 0
}

func isAllSpace(s string) bool {
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func (st *lexState) emitData(out *[]token, data string) {
	if data == "" {
		return
	}
	st.emit(out, tkData, st.l.normalizeNewlines(data))
}

func (l *lexer) normalizeNewlines(s string) string {
	if !strings.Contains(s, "\n") && !strings.Contains(s, "\r") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			b.WriteString(l.newlineSeq)
		} else if s[i] == '\r' {
			b.WriteString(l.newlineSeq)
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func (st *lexState) emit(out *[]token, typ, val string) {
	*out = append(*out, token{lineno: st.lineno, typ: typ, val: val})
}

func (st *lexState) pop() {
	if len(st.stack) > 1 {
		st.stack = st.stack[:len(st.stack)-1]
	} else {
		st.stack = []string{"root"}
	}
}

// lexComment lexes the inside of a comment.
func (st *lexState) lexComment(out *[]token) bool {
	l := st.l
	src := st.src
	p := st.pos
	bestEnd, bestLen := -1, 0
	if s := l.commentEnd; s != "" {
		plus := "+" + s
		minus := "-" + s
		for q := p; q <= len(src); q++ {
			if strings.HasPrefix(src[q:], plus) {
				bestEnd, bestLen = q, len(plus)
				break
			}
			if strings.HasPrefix(src[q:], minus) {
				e := q + len(minus)
				for e < len(src) && isPySpace(rune(src[e])) {
					e++
				}
				bestEnd, bestLen = q, e-q
				break
			}
			if strings.HasPrefix(src[q:], s) {
				e := q + len(s)
				if l.trimBlocks && e < len(src) && src[e] == '\n' {
					e++
				}
				bestEnd, bestLen = q, e-q
				break
			}
		}
	}
	if bestEnd < 0 {
		if p >= len(src) {
			// The tokenizer ends silently at the end of the source.
			st.pos = len(src)
			st.done = true
			return true
		}
		st.fail("Missing end of comment tag")
		return true
	}
	text := src[p:bestEnd]
	st.emit(out, tkComment, text)
	st.lineno += strings.Count(text, "\n")
	endText := src[bestEnd : bestEnd+bestLen]
	st.emit(out, tkCommentEnd, endText)
	st.lineno += strings.Count(endText, "\n")
	st.pos = bestEnd + bestLen
	st.pop()
	st.lineSt = strings.HasSuffix(text+endText, "\n")
	return true
}

// lexTagBlock lexes the inside of a block or variable tag.
func (st *lexState) lexTagBlock(out *[]token, block bool) bool {
	l := st.l
	src := st.src
	p := st.pos
	// While braces or parentheses are unbalanced the end tags are not
	// matched; the operator rule takes over.
	if len(st.balance) == 0 {
		if block {
			if s := l.blockEnd; s != "" {
				if strings.HasPrefix(src[p:], "+"+s) {
					st.finishEnd(out, tkBlockEnd, p, p+1+len(s))
					return true
				}
				if strings.HasPrefix(src[p:], "-"+s) {
					e := p + 1 + len(s)
					for e < len(src) && isPySpace(rune(src[e])) {
						e++
					}
					st.finishEnd(out, tkBlockEnd, p, e)
					return true
				}
				if strings.HasPrefix(src[p:], s) {
					e := p + len(s)
					if l.trimBlocks && e < len(src) && src[e] == '\n' {
						e++
					}
					st.finishEnd(out, tkBlockEnd, p, e)
					return true
				}
			}
		} else {
			if s := l.variableEnd; s != "" {
				if strings.HasPrefix(src[p:], "-"+s) {
					e := p + 1 + len(s)
					for e < len(src) && isPySpace(rune(src[e])) {
						e++
					}
					st.finishEnd(out, tkVarEnd, p, e)
					return true
				}
				if strings.HasPrefix(src[p:], s) {
					st.finishEnd(out, tkVarEnd, p, p+len(s))
					return true
				}
			}
		}
	}
	st.lexTagTokens(out)
	return true
}

// finishEnd emits an end tag token and returns to the parent state.
func (st *lexState) finishEnd(out *[]token, typ string, p, e int) {
	src := st.src
	text := src[p:e]
	st.emit(out, typ, text)
	st.lineno += strings.Count(text, "\n")
	st.pos = e
	st.pop()
	st.lineSt = strings.HasSuffix(text, "\n")
}

func (st *lexState) lexTagTokens(out *[]token) {
	src := st.src
	p := st.pos
	if p >= len(src) {
		// The tokenizer ends silently like the original does when no rule
		// matches at the end of the source.
		st.pos = len(src)
		st.done = true
		return
	}
	q := p
	for q < len(src) && isPySpace(rune(src[q])) {
		q++
	}
	if q > p {
		text := src[p:q]
		st.emit(out, tkWhitespace, text)
		st.lineno += strings.Count(text, "\n")
		st.pos = q
		return
	}
	if _, n, ok := matchStringLit(src[p:]); ok {
		text := src[p : p+n]
		st.emit(out, tkString, text)
		st.lineno += strings.Count(text, "\n")
		st.pos = p + n
		return
	}
	if src[p] != '.' {
		if n, ok := matchFloatLit(src[p:]); ok {
			text := src[p : p+n]
			st.emit(out, tkFloat, text)
			st.lineno += strings.Count(text, "\n")
			st.pos = p + n
			return
		}
	}
	if n, ok := matchIntLit(src[p:]); ok {
		st.emit(out, tkInteger, src[p:p+n])
		st.pos = p + n
		return
	}
	if n, ok := matchName(src[p:]); ok {
		st.emit(out, tkName, src[p:p+n])
		st.pos = p + n
		return
	}
	for _, op := range operatorsSorted {
		if strings.HasPrefix(src[p:], op) {
			switch op {
			case "{":
				st.balance = append(st.balance, '}')
			case "(":
				st.balance = append(st.balance, ')')
			case "[":
				st.balance = append(st.balance, ']')
			case "}", ")", "]":
				if len(st.balance) == 0 {
					st.fail("unexpected '" + op + "'")
					return
				}
				expected := st.balance[len(st.balance)-1]
				st.balance = st.balance[:len(st.balance)-1]
				if expected != op[0] {
					st.fail("unexpected '" + op + "', expected '" + string(expected) + "'")
					return
				}
			}
			st.emit(out, operators[op], op)
			st.pos = p + len(op)
			return
		}
	}
	st.fail("unexpected char " + quoteStr(string(src[p])) + " at " + strconv.Itoa(p))
}

// lexRaw lexes the content of a raw block.
func (st *lexState) lexRaw(out *[]token) bool {
	l := st.l
	src := st.src
	p := st.pos
	bestEnd, bestLen := -1, 0
	for q := p; q <= len(src); q++ {
		if !strings.HasPrefix(src[q:], l.blockStart) {
			continue
		}
		q2 := q + len(l.blockStart)
		sign := ""
		if q2 < len(src) && (src[q2] == '-' || src[q2] == '+') {
			sign = string(src[q2])
			q2++
		}
		q3 := q2
		for q3 < len(src) && isPySpace(rune(src[q3])) {
			q3++
		}
		if !strings.HasPrefix(src[q3:], "endraw") {
			continue
		}
		q4 := q3 + len("endraw")
		for q4 < len(src) && isPySpace(rune(src[q4])) {
			q4++
		}
		ok := false
		if strings.HasPrefix(src[q4:], "+"+l.blockEnd) {
			q4 += len(l.blockEnd) + 1
			ok = true
		} else if strings.HasPrefix(src[q4:], "-"+l.blockEnd) {
			q4++
			q4 += len(l.blockEnd)
			for q4 < len(src) && isPySpace(rune(src[q4])) {
				q4++
			}
			ok = true
		} else if strings.HasPrefix(src[q4:], l.blockEnd) {
			q4 += len(l.blockEnd)
			if l.trimBlocks && q4 < len(src) && src[q4] == '\n' {
				q4++
			}
			ok = true
		}
		if ok {
			bestEnd, bestLen = q, q4-q
			_ = sign
			break
		}
	}
	if bestEnd < 0 {
		if p >= len(src) {
			// The tokenizer ends silently at the end of the source.
			st.pos = len(src)
			st.done = true
			return true
		}
		st.fail("Missing end of raw directive")
		return true
	}
	data := src[p:bestEnd]
	// The raw end supports lstrip on its data.
	if l.lstripBlocks {
		lpos := strings.LastIndex(data, "\n") + 1
		if lpos > 0 || st.lineSt {
			tail := data[lpos:]
			if tail != "" && isAllSpace(tail) {
				data = data[:lpos]
			}
		}
	}
	st.emitData(out, data)
	st.lineno += strings.Count(data, "\n") + st.strippedNewlines
	st.strippedNewlines = 0
	endText := src[bestEnd : bestEnd+bestLen]
	st.emit(out, tkRawEnd, endText)
	st.lineno += strings.Count(endText, "\n")
	st.pos = bestEnd + bestLen
	st.pop()
	st.lineSt = strings.HasSuffix(data+endText, "\n")
	return true
}

// lexLineStmt lexes a line statement.
func (st *lexState) lexLineStmt(out *[]token) bool {
	src := st.src
	p := st.pos
	// \s*(\n|$): consume whitespace then require a newline or the end.
	q := p
	for q < len(src) && isPySpace(rune(src[q])) && src[q] != '\n' {
		q++
	}
	if q < len(src) && src[q] == '\n' {
		st.emit(out, tkLineStmtE, "\n")
		st.lineno++
		st.pos = q + 1
		st.pop()
		st.lineSt = true
		return true
	}
	if q == len(src) {
		st.emit(out, tkLineStmtE, "")
		st.pos = q
		st.pop()
		return true
	}
	st.lexTagTokens(out)
	return true
}

// lexLineComment lexes a line comment.
func (st *lexState) lexLineComment(out *[]token) bool {
	src := st.src
	p := st.pos
	q := p
	for q < len(src) && src[q] != '\n' {
		q++
	}
	text := src[p:q]
	st.emit(out, tkLineComm, text)
	st.emit(out, tkLineCommE, "")
	st.pos = q
	st.pop()
	return true
}

// matchStringLit matches the Python string_re.
func matchStringLit(s string) (string, int, bool) {
	if s == "" || (s[0] != '\'' && s[0] != '"') {
		return "", 0, false
	}
	quote := s[0]
	i := 1
	for i < len(s) {
		if s[i] == '\\' {
			i += 2
			continue
		}
		if s[i] == quote {
			return s[:i+1], i + 1, true
		}
		i++
	}
	return "", 0, false
}

// matchIntLit matches the Python integer_re.
func matchIntLit(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	lo := s[0]
	hi := s[0]
	if len(s) >= 2 {
		hi = s[1]
	}
	switch {
	case lo == '0' && (hi == 'b' || hi == 'B'):
		if n := prefixDigits(s[2:], "01"); n > 0 {
			return n + 2, true
		}
	case lo == '0' && (hi == 'o' || hi == 'O'):
		if n := prefixDigits(s[2:], "01234567"); n > 0 {
			return n + 2, true
		}
	case lo == '0' && (hi == 'x' || hi == 'X'):
		if n := prefixDigits(s[2:], "0123456789abcdefABCDEF"); n > 0 {
			return n + 2, true
		}
	case lo >= '1' && lo <= '9':
		if n := prefixDigits(s, "0123456789"); n > 0 {
			return n, true
		}
	case lo == '0':
		// 0(_?0)*
		n := 1
		for n < len(s) {
			if s[n] == '0' {
				n++
				continue
			}
			if s[n] == '_' && n+1 < len(s) && s[n+1] == '0' {
				n += 2
				continue
			}
			break
		}
		return n, true
	}
	return 0, false
}

// prefixDigits matches (_?digit)+ .
func prefixDigits(s, digits string) int {
	i := 0
	for i < len(s) {
		if s[i] == '_' && i+1 < len(s) && strings.IndexByte(digits, s[i+1]) >= 0 {
			i++
		}
		if i < len(s) && strings.IndexByte(digits, s[i]) >= 0 {
			i++
		} else {
			break
		}
	}
	return i
}

// matchFloatLit matches the Python float_re (which cannot start with '.').
func matchFloatLit(s string) (int, bool) {
	i := matchDigitsSeq(s)
	if i == 0 {
		return 0, false
	}
	rest := s[i:]
	// Optional fraction then required exponent, or a required fraction.
	fracLen := 0
	if strings.HasPrefix(rest, ".") {
		n := matchDigitsSeq(rest[1:])
		if n > 0 {
			fracLen = 1 + n
		}
	}
	if len(rest) > fracLen && (rest[fracLen] == 'e' || rest[fracLen] == 'E') {
		j := fracLen + 1
		if j < len(rest) && (rest[j] == '+' || rest[j] == '-') {
			j++
		}
		if n := matchDigitsSeq(rest[j:]); n > 0 {
			return i + j + n, true
		}
	}
	if fracLen > 0 {
		return i + fracLen, true
	}
	return 0, false
}

// matchDigitsSeq matches (\d+_)*\d+ requiring at least one digit.
func matchDigitsSeq(s string) int {
	i := 0
	for i < len(s) {
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == i {
			break
		}
		i = j
		if i < len(s) && s[i] == '_' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
			i++
		} else {
			break
		}
	}
	return i
}

// matchName matches the identifier pattern used by the lexer.
func matchName(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError && size <= 1 {
		return 0, false
	}
	if !isIdentStart(r) {
		return 0, false
	}
	i := size
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size <= 1 {
			break
		}
		if !isIdentContinue(r) {
			break
		}
		i += size
	}
	return i, true
}

func isIdentStart(r rune) bool {
	if r == '_' {
		return true
	}
	return unicode.IsLetter(r)
}

func isIdentContinue(r rune) bool {
	if isIdentStart(r) {
		return true
	}
	return unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) ||
		unicode.Is(unicode.Pc, r) || unicode.Is(unicode.Other_ID_Continue, r)
}

// isIdentifier implements str.isidentifier().
func isIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !isIdentStart(r) {
				return false
			}
		} else if !isIdentContinue(r) {
			return false
		}
	}
	return true
}

// parseIntLit converts an integer literal the way int(value, 0) does.
func parseIntLit(lit string) (Value, *Error) {
	s := strings.ReplaceAll(lit, "_", "")
	base := 10
	body := s
	switch {
	case len(s) > 2 && s[0] == '0' && (s[1] == 'b' || s[1] == 'B'):
		base, body = 2, s[2:]
	case len(s) > 2 && s[0] == '0' && (s[1] == 'o' || s[1] == 'O'):
		base, body = 8, s[2:]
	case len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X'):
		base, body = 16, s[2:]
	}
	if base != 10 && body == "" {
		return nil, valueError("invalid literal for int() with base %d: %s", base, quoteStr(lit))
	}
	n := new(big.Int)
	if _, ok := n.SetString(body, base); !ok {
		return nil, valueError("invalid literal for int() with base %d: %s", base, quoteStr(lit))
	}
	return mkInt(n), nil
}

// parseFloatLit converts a float literal.
func parseFloatLit(lit string) Value {
	s := strings.ReplaceAll(lit, "_", "")
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return floatT(f)
		}
		return floatT(mathNaN())
	}
	return floatT(f)
}
