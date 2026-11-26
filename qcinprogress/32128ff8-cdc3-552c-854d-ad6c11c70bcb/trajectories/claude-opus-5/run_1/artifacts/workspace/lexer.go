package jinja

import (
	"sort"
	"strings"
	"unicode"
)

// token types
const (
	tAdd                = "add"
	tAssign             = "assign"
	tColon              = "colon"
	tComma              = "comma"
	tDiv                = "div"
	tDot                = "dot"
	tEq                 = "eq"
	tFloorDiv           = "floordiv"
	tGt                 = "gt"
	tGteq               = "gteq"
	tLbrace             = "lbrace"
	tLbracket           = "lbracket"
	tLparen             = "lparen"
	tLt                 = "lt"
	tLteq               = "lteq"
	tMod                = "mod"
	tMul                = "mul"
	tNe                 = "ne"
	tPipe               = "pipe"
	tPow                = "pow"
	tRbrace             = "rbrace"
	tRbracket           = "rbracket"
	tRparen             = "rparen"
	tSemicolon          = "semicolon"
	tSub                = "sub"
	tTilde              = "tilde"
	tWhitespace         = "whitespace"
	tFloat              = "float"
	tInteger            = "integer"
	tName               = "name"
	tString             = "string"
	tOperator           = "operator"
	tBlockBegin         = "block_begin"
	tBlockEnd           = "block_end"
	tVariableBegin      = "variable_begin"
	tVariableEnd        = "variable_end"
	tRawBegin           = "raw_begin"
	tRawEnd             = "raw_end"
	tCommentBegin       = "comment_begin"
	tCommentEnd         = "comment_end"
	tComment            = "comment"
	tLinestatementBegin = "linestatement_begin"
	tLinestatementEnd   = "linestatement_end"
	tLinecommentBegin   = "linecomment_begin"
	tLinecommentEnd     = "linecomment_end"
	tLinecomment        = "linecomment"
	tData               = "data"
	tInitial            = "initial"
	tEOF                = "eof"
)

var operatorsByLen = []struct {
	text string
	typ  string
}{
	{"//", tFloorDiv}, {"**", tPow}, {"==", tEq}, {"!=", tNe}, {">=", tGteq}, {"<=", tLteq},
	{"+", tAdd}, {"-", tSub}, {"/", tDiv}, {"*", tMul}, {"%", tMod}, {"~", tTilde},
	{"[", tLbracket}, {"]", tRbracket}, {"(", tLparen}, {")", tRparen}, {"{", tLbrace},
	{"}", tRbrace}, {">", tGt}, {"<", tLt}, {"=", tAssign}, {".", tDot}, {":", tColon},
	{"|", tPipe}, {",", tComma}, {";", tSemicolon},
}

var reverseOperators = map[string]string{
	tAdd: "+", tSub: "-", tDiv: "/", tFloorDiv: "//", tMul: "*", tMod: "%", tPow: "**",
	tTilde: "~", tLbracket: "[", tRbracket: "]", tLparen: "(", tRparen: ")", tLbrace: "{",
	tRbrace: "}", tEq: "==", tNe: "!=", tGt: ">", tGteq: ">=", tLt: "<", tLteq: "<=",
	tAssign: "=", tDot: ".", tColon: ":", tPipe: "|", tComma: ",", tSemicolon: ";",
}

var tokenDescriptions = map[string]string{
	tCommentBegin:       "begin of comment",
	tCommentEnd:         "end of comment",
	tComment:            "comment",
	tLinecomment:        "comment",
	tBlockBegin:         "begin of statement block",
	tBlockEnd:           "end of statement block",
	tVariableBegin:      "begin of print statement",
	tVariableEnd:        "end of print statement",
	tLinestatementBegin: "begin of line statement",
	tLinestatementEnd:   "end of line statement",
	tData:               "template data / text",
	tEOF:                "end of template",
}

func describeTokenType(typ string) string {
	if op, ok := reverseOperators[typ]; ok {
		return op
	}
	if d, ok := tokenDescriptions[typ]; ok {
		return d
	}
	return typ
}

type token struct {
	lineno int
	typ    string
	sval   string
	val    Value
}

func (t token) describe() string {
	if t.typ == tName {
		return t.sval
	}
	return describeTokenType(t.typ)
}

func (t token) test(expr string) bool {
	if t.typ == expr {
		return true
	}
	if typ, value, found := strings.Cut(expr, ":"); found {
		return t.typ == typ && t.sval == value
	}
	return false
}

func describeTokenExpr(expr string) string {
	if typ, value, found := strings.Cut(expr, ":"); found {
		if typ == tName {
			return value
		}
		return describeTokenType(typ)
	}
	return describeTokenType(expr)
}

type tokenStream struct {
	tokens  []token
	pos     int
	current token
	name    string
}

func newTokenStream(tokens []token, name string) *tokenStream {
	s := &tokenStream{tokens: tokens, name: name}
	s.current = token{lineno: 1, typ: tInitial}
	s.next()
	return s
}

func (s *tokenStream) next() token {
	rv := s.current
	if s.pos < len(s.tokens) {
		s.current = s.tokens[s.pos]
		s.pos++
	} else if s.current.typ != tEOF {
		s.current = token{lineno: s.current.lineno, typ: tEOF}
	}
	return rv
}

func (s *tokenStream) look() token {
	if s.pos < len(s.tokens) {
		return s.tokens[s.pos]
	}
	return token{lineno: s.current.lineno, typ: tEOF}
}

func (s *tokenStream) skip(n int) {
	for i := 0; i < n; i++ {
		s.next()
	}
}

func (s *tokenStream) skipIf(expr string) bool {
	if s.current.test(expr) {
		s.next()
		return true
	}
	return false
}

func (s *tokenStream) eos() bool { return s.current.typ == tEOF }

type lexer struct {
	blockStart, blockEnd       string
	variableStart, variableEnd string
	commentStart, commentEnd   string
	lineStatementPrefix        string
	lineCommentPrefix          string
	trimBlocks                 bool
	lstripBlocks               bool
	newlineSequence            string
	keepTrailingNewline        bool
}

type rootRule struct {
	name string
	// match reports whether the rule matches at pos, returning the end of the
	// delimiter (before the whitespace control sign).
	delimLen int
	prefix   string
	kind     int // 0 plain delimiter, 1 line statement, 2 line comment
}

func (l *lexer) rootRules() []rootRule {
	rules := []rootRule{
		{name: tCommentBegin, prefix: l.commentStart, delimLen: len(l.commentStart)},
		{name: tBlockBegin, prefix: l.blockStart, delimLen: len(l.blockStart)},
		{name: tVariableBegin, prefix: l.variableStart, delimLen: len(l.variableStart)},
	}
	if l.lineStatementPrefix != "" {
		rules = append(rules, rootRule{name: tLinestatementBegin, prefix: l.lineStatementPrefix,
			delimLen: len(l.lineStatementPrefix), kind: 1})
	}
	if l.lineCommentPrefix != "" {
		rules = append(rules, rootRule{name: tLinecommentBegin, prefix: l.lineCommentPrefix,
			delimLen: len(l.lineCommentPrefix), kind: 2})
	}
	sort.SliceStable(rules, func(i, j int) bool {
		if rules[i].delimLen != rules[j].delimLen {
			return rules[i].delimLen > rules[j].delimLen
		}
		return rules[i].name > rules[j].name
	})
	return rules
}

// matchRootRule reports whether the rule matches at pos; it returns the start of
// the rule text (which may be before pos for line rules) and the end position.
func matchRootRule(src string, pos int, r rootRule) (int, bool) {
	switch r.kind {
	case 0:
		if strings.HasPrefix(src[pos:], r.prefix) {
			return pos + len(r.prefix), true
		}
		return 0, false
	case 1:
		if pos != 0 && src[pos-1] != '\n' {
			return 0, false
		}
		i := pos
		for i < len(src) && (src[i] == ' ' || src[i] == '\t' || src[i] == '\v') {
			i++
		}
		if strings.HasPrefix(src[i:], r.prefix) {
			return i + len(r.prefix), true
		}
		return 0, false
	default:
		if pos != 0 && src[pos-1] != '\n' && isSpaceByte(src[pos-1]) {
			return 0, false
		}
		i := pos
		for i < len(src) && isHorizontalSpaceByte(src[i]) {
			i++
		}
		if strings.HasPrefix(src[i:], r.prefix) {
			return i + len(r.prefix), true
		}
		return 0, false
	}
}

func isHorizontalSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\v' || c == '\f'
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\v' || c == '\f' || c == '\n' || c == '\r'
}

func (l *lexer) normalizeNewlines(s string) string {
	if l.newlineSequence == "\n" {
		s = strings.ReplaceAll(s, "\r\n", "\n")
		return strings.ReplaceAll(s, "\r", "\n")
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\r' && i+1 < len(s) && s[i+1] == '\n':
			b.WriteString(l.newlineSequence)
			i++
		case s[i] == '\r' || s[i] == '\n':
			b.WriteString(l.newlineSequence)
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

type rawToken struct {
	lineno int
	typ    string
	value  string
}

// tokeniter produces the raw token stream, mirroring Lexer.tokeniter.
func (l *lexer) tokeniter(source string, name string) ([]rawToken, error) {
	var lines []string
	start := 0
	for i := 0; i < len(source); i++ {
		if source[i] == '\n' {
			lines = append(lines, source[start:i])
			start = i + 1
		} else if source[i] == '\r' {
			lines = append(lines, source[start:i])
			if i+1 < len(source) && source[i+1] == '\n' {
				i++
			}
			start = i + 1
		}
	}
	lines = append(lines, source[start:])
	if !l.keepTrailingNewline && len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	src := strings.Join(lines, "\n")

	var out []rawToken
	pos := 0
	lineno := 1
	lineStarting := true
	newlinesStripped := 0
	rules := l.rootRules()

	emit := func(typ, value string) {
		out = append(out, rawToken{lineno: lineno, typ: typ, value: value})
	}

	for pos < len(src) {
		// find the next tag
		matchPos := -1
		var matched rootRule
		var delimEnd int
		for p := pos; p <= len(src); p++ {
			for _, r := range rules {
				if end, ok := matchRootRule(src, p, r); ok {
					matchPos, matched, delimEnd = p, r, end
					break
				}
			}
			if matchPos >= 0 {
				break
			}
			// raw block start is checked with the same priority as the regex
			// alternation: it comes first at a given position.
		}
		if matchPos < 0 {
			// all remaining text is data
			text := src[pos:]
			if text != "" {
				emit(tData, l.normalizeNewlines(text))
				lineno += strings.Count(text, "\n")
			}
			pos = len(src)
			break
		}
		// Check whether a raw block begins at this position; it has priority.
		isRaw := false
		rawEnd := 0
		rawSign := ""
		if e, sign, ok := l.matchRawBegin(src, matchPos); ok {
			isRaw, rawEnd, rawSign = true, e, sign
		}
		text := src[pos:matchPos]
		var sign string
		var tagEnd int
		var tagName string
		if isRaw {
			tagName = tRawBegin
			tagEnd = rawEnd
			sign = rawSign
		} else {
			tagName = matched.name
			tagEnd = delimEnd
			sign = ""
			if tagEnd < len(src) && (src[tagEnd] == '-' || src[tagEnd] == '+') {
				sign = string(src[tagEnd])
				tagEnd++
			}
		}
		// whitespace control
		switch {
		case sign == "-":
			stripped := strings.TrimRight(text, " \t\n\r\v\f")
			newlinesStripped = strings.Count(text[len(stripped):], "\n")
			text = stripped
		case sign != "+" && l.lstripBlocks && tagName != tVariableBegin:
			lPos := strings.LastIndexByte(text, '\n') + 1
			if lPos > 0 || lineStarting {
				tail := text[lPos:]
				if tail != "" && strings.TrimLeft(tail, " \t\n\r\v\f") == "" {
					text = text[:lPos]
				}
			}
		}
		if text != "" {
			emit(tData, l.normalizeNewlines(text))
		}
		lineno += strings.Count(text, "\n") + newlinesStripped
		newlinesStripped = 0

		tagText := src[matchPos:tagEnd]
		emit(tagName, tagText)
		lineno += strings.Count(tagText, "\n")
		lineStarting = strings.HasSuffix(tagText, "\n")
		pos = tagEnd

		var err error
		switch tagName {
		case tCommentBegin:
			pos, err = l.lexComment(src, pos, &out, &lineno, &lineStarting, name)
		case tRawBegin:
			pos, err = l.lexRaw(src, pos, &out, &lineno, &lineStarting, name)
		case tLinecommentBegin:
			pos, err = l.lexLineComment(src, pos, &out, &lineno, &lineStarting)
		case tBlockBegin, tVariableBegin, tLinestatementBegin:
			pos, err = l.lexTag(src, pos, tagName, &out, &lineno, &lineStarting, name)
		}
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (l *lexer) matchRawBegin(src string, pos int) (int, string, bool) {
	if !strings.HasPrefix(src[pos:], l.blockStart) {
		return 0, "", false
	}
	i := pos + len(l.blockStart)
	sign := ""
	if i < len(src) && (src[i] == '-' || src[i] == '+') {
		sign = string(src[i])
		i++
	}
	j := skipSpaces(src, i)
	if !strings.HasPrefix(src[j:], "raw") {
		return 0, "", false
	}
	j += 3
	k := skipSpaces(src, j)
	// \-block_end\s* | block_end
	if strings.HasPrefix(src[k:], "-"+l.blockEnd) {
		k += 1 + len(l.blockEnd)
		k = skipSpaces(src, k)
		return k, sign, true
	}
	if strings.HasPrefix(src[k:], l.blockEnd) {
		return k + len(l.blockEnd), sign, true
	}
	return 0, "", false
}

func skipSpaces(src string, i int) int {
	for i < len(src) && isPySpaceRune(rune(src[i])) {
		i++
	}
	return i
}

// matchTagEnd matches the end delimiter of a block/variable tag.
func (l *lexer) matchTagEnd(src string, pos int, kind string) (int, bool) {
	switch kind {
	case tVariableBegin:
		if strings.HasPrefix(src[pos:], "-"+l.variableEnd) {
			return skipSpaces(src, pos+1+len(l.variableEnd)), true
		}
		if strings.HasPrefix(src[pos:], l.variableEnd) {
			return pos + len(l.variableEnd), true
		}
	case tBlockBegin:
		if strings.HasPrefix(src[pos:], "+"+l.blockEnd) {
			return pos + 1 + len(l.blockEnd), true
		}
		if strings.HasPrefix(src[pos:], "-"+l.blockEnd) {
			return skipSpaces(src, pos+1+len(l.blockEnd)), true
		}
		if strings.HasPrefix(src[pos:], l.blockEnd) {
			end := pos + len(l.blockEnd)
			if l.trimBlocks && end < len(src) && src[end] == '\n' {
				end++
			}
			return end, true
		}
	case tLinestatementBegin:
		// \s*(\n|$): the greedy whitespace run backtracks to the last newline.
		w := skipSpaces(src, pos)
		if w >= len(src) {
			return w, true
		}
		if idx := strings.LastIndexByte(src[pos:w], '\n'); idx >= 0 {
			return pos + idx + 1, true
		}
	}
	return 0, false
}

func (l *lexer) lexTag(src string, pos int, kind string, out *[]rawToken, lineno *int, lineStarting *bool, name string) (int, error) {
	var balancing []string
	endType := tBlockEnd
	if kind == tVariableBegin {
		endType = tVariableEnd
	} else if kind == tLinestatementBegin {
		endType = tLinestatementEnd
	}
	for {
		if len(balancing) == 0 {
			if end, ok := l.matchTagEnd(src, pos, kind); ok {
				text := src[pos:end]
				*out = append(*out, rawToken{lineno: *lineno, typ: endType, value: text})
				*lineno += strings.Count(text, "\n")
				*lineStarting = strings.HasSuffix(text, "\n")
				return end, nil
			}
		}
		if pos >= len(src) {
			return pos, nil
		}
		c := src[pos]
		// whitespace
		if isPySpaceRune(rune(c)) {
			start := pos
			for pos < len(src) && isPySpaceRune(rune(src[pos])) {
				pos++
			}
			text := src[start:pos]
			*lineno += strings.Count(text, "\n")
			*lineStarting = strings.HasSuffix(text, "\n")
			continue
		}
		if end, ok := matchFloat(src, pos); ok {
			text := src[pos:end]
			*out = append(*out, rawToken{lineno: *lineno, typ: tFloat, value: text})
			pos = end
			*lineStarting = false
			continue
		}
		if end, ok := matchInteger(src, pos); ok {
			text := src[pos:end]
			*out = append(*out, rawToken{lineno: *lineno, typ: tInteger, value: text})
			pos = end
			*lineStarting = false
			continue
		}
		if end, ok := matchName(src, pos); ok {
			text := src[pos:end]
			*out = append(*out, rawToken{lineno: *lineno, typ: tName, value: text})
			pos = end
			*lineStarting = false
			continue
		}
		if end, ok := matchString(src, pos); ok {
			text := src[pos:end]
			*out = append(*out, rawToken{lineno: *lineno, typ: tString, value: text})
			*lineno += strings.Count(text, "\n")
			pos = end
			*lineStarting = strings.HasSuffix(text, "\n")
			continue
		}
		if op, ok := matchOperator(src, pos); ok {
			switch op {
			case "{":
				balancing = append(balancing, "}")
			case "(":
				balancing = append(balancing, ")")
			case "[":
				balancing = append(balancing, "]")
			case "}", ")", "]":
				if len(balancing) == 0 {
					return 0, syntaxError("TemplateSyntaxError", "unexpected '"+op+"'", *lineno, name)
				}
				expected := balancing[len(balancing)-1]
				balancing = balancing[:len(balancing)-1]
				if expected != op {
					return 0, syntaxError("TemplateSyntaxError",
						"unexpected '"+op+"', expected '"+expected+"'", *lineno, name)
				}
			}
			*out = append(*out, rawToken{lineno: *lineno, typ: tOperator, value: op})
			pos += len(op)
			*lineStarting = false
			continue
		}
		return 0, syntaxError("TemplateSyntaxError",
			"unexpected char "+reprStr(string(decodeRune(src[pos:])))+" at "+itoa(pos), *lineno, name)
	}
}

func decodeRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

func (l *lexer) lexComment(src string, pos int, out *[]rawToken, lineno *int, lineStarting *bool, name string) (int, error) {
	for i := pos; i <= len(src); i++ {
		if strings.HasPrefix(src[i:], "+"+l.commentEnd) {
			return l.finishComment(src, pos, i, i+1+len(l.commentEnd), out, lineno, lineStarting)
		}
		if strings.HasPrefix(src[i:], "-"+l.commentEnd) {
			return l.finishComment(src, pos, i, skipSpaces(src, i+1+len(l.commentEnd)), out, lineno, lineStarting)
		}
		if strings.HasPrefix(src[i:], l.commentEnd) {
			end := i + len(l.commentEnd)
			if l.trimBlocks && end < len(src) && src[end] == '\n' {
				end++
			}
			return l.finishComment(src, pos, i, end, out, lineno, lineStarting)
		}
	}
	return 0, syntaxError("TemplateSyntaxError", "Missing end of comment tag", *lineno, name)
}

func (l *lexer) finishComment(src string, pos, textEnd, end int, out *[]rawToken, lineno *int, lineStarting *bool) (int, error) {
	text := src[pos:textEnd]
	*lineno += strings.Count(text, "\n")
	endText := src[textEnd:end]
	*lineno += strings.Count(endText, "\n")
	*lineStarting = strings.HasSuffix(endText, "\n")
	return end, nil
}

func (l *lexer) lexRaw(src string, pos int, out *[]rawToken, lineno *int, lineStarting *bool, name string) (int, error) {
	for i := pos; i <= len(src); i++ {
		if !strings.HasPrefix(src[i:], l.blockStart) {
			continue
		}
		j := i + len(l.blockStart)
		sign := ""
		if j < len(src) && (src[j] == '-' || src[j] == '+') {
			sign = string(src[j])
			j++
		}
		j = skipSpaces(src, j)
		if !strings.HasPrefix(src[j:], "endraw") {
			continue
		}
		j += len("endraw")
		j = skipSpaces(src, j)
		var end int
		switch {
		case strings.HasPrefix(src[j:], "+"+l.blockEnd):
			end = j + 1 + len(l.blockEnd)
		case strings.HasPrefix(src[j:], "-"+l.blockEnd):
			end = skipSpaces(src, j+1+len(l.blockEnd))
		case strings.HasPrefix(src[j:], l.blockEnd):
			end = j + len(l.blockEnd)
			if l.trimBlocks && end < len(src) && src[end] == '\n' {
				end++
			}
		default:
			continue
		}
		text := src[pos:i]
		if sign == "-" {
			text = strings.TrimRight(text, " \t\n\r\v\f")
		} else if sign != "+" && l.lstripBlocks {
			lPos := strings.LastIndexByte(text, '\n') + 1
			if lPos > 0 || *lineStarting {
				tail := text[lPos:]
				if tail != "" && strings.TrimLeft(tail, " \t\n\r\v\f") == "" {
					text = text[:lPos]
				}
			}
		}
		if text != "" {
			*out = append(*out, rawToken{lineno: *lineno, typ: tData, value: l.normalizeNewlines(text)})
		}
		*lineno += strings.Count(src[pos:i], "\n")
		endText := src[i:end]
		*lineno += strings.Count(endText, "\n")
		*lineStarting = strings.HasSuffix(endText, "\n")
		return end, nil
	}
	return 0, syntaxError("TemplateSyntaxError", "Missing end of raw directive", *lineno, name)
}

func (l *lexer) lexLineComment(src string, pos int, out *[]rawToken, lineno *int, lineStarting *bool) (int, error) {
	end := strings.IndexByte(src[pos:], '\n')
	if end < 0 {
		return len(src), nil
	}
	*lineStarting = false
	return pos + end, nil
}

func matchFloat(src string, pos int) (int, bool) {
	if pos > 0 && src[pos-1] == '.' {
		return 0, false
	}
	i := pos
	digits := func() bool {
		start := i
		for i < len(src) && (isDigitByte(src[i]) || src[i] == '_') {
			i++
		}
		// must end with a digit and not contain a trailing underscore
		for i > start && src[i-1] == '_' {
			i--
		}
		return i > start
	}
	if !digits() {
		return 0, false
	}
	hasFrac := false
	if i < len(src) && src[i] == '.' {
		save := i
		i++
		if digits() {
			hasFrac = true
		} else {
			i = save
		}
	}
	if i < len(src) && (src[i] == 'e' || src[i] == 'E') {
		save := i
		i++
		if i < len(src) && (src[i] == '+' || src[i] == '-') {
			i++
		}
		if digits() {
			return i, true
		}
		i = save
	}
	if hasFrac {
		return i, true
	}
	return 0, false
}

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }

func matchInteger(src string, pos int) (int, bool) {
	i := pos
	if i >= len(src) {
		return 0, false
	}
	isBase := func(c byte, chars string) bool { return strings.IndexByte(chars, c) >= 0 }
	if src[i] == '0' && i+1 < len(src) {
		switch src[i+1] {
		case 'b', 'B':
			j := i + 2
			start := j
			for j < len(src) && (isBase(src[j], "01") || src[j] == '_') {
				j++
			}
			for j > start && src[j-1] == '_' {
				j--
			}
			if j > start {
				return j, true
			}
		case 'o', 'O':
			j := i + 2
			start := j
			for j < len(src) && (isBase(src[j], "01234567") || src[j] == '_') {
				j++
			}
			for j > start && src[j-1] == '_' {
				j--
			}
			if j > start {
				return j, true
			}
		case 'x', 'X':
			j := i + 2
			start := j
			for j < len(src) && (isHexByte(src[j]) || src[j] == '_') {
				j++
			}
			for j > start && src[j-1] == '_' {
				j--
			}
			if j > start {
				return j, true
			}
		}
	}
	start := i
	for i < len(src) && (isDigitByte(src[i]) || src[i] == '_') {
		i++
	}
	for i > start && src[i-1] == '_' {
		i--
	}
	if i > start {
		return i, true
	}
	return 0, false
}

func isHexByte(c byte) bool {
	return isDigitByte(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func matchName(src string, pos int) (int, bool) {
	i := pos
	for i < len(src) {
		r, size := decodeRuneAt(src, i)
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) ||
			unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Pc, r) || unicode.Is(unicode.Nl, r) {
			i += size
			continue
		}
		break
	}
	if i > pos {
		return i, true
	}
	return 0, false
}

func decodeRuneAt(s string, i int) (rune, int) {
	for idx, r := range s[i:] {
		_ = idx
		return r, len(string(r))
	}
	return 0, 0
}

func matchString(src string, pos int) (int, bool) {
	if pos >= len(src) {
		return 0, false
	}
	q := src[pos]
	if q != '\'' && q != '"' {
		return 0, false
	}
	i := pos + 1
	for i < len(src) {
		if src[i] == '\\' {
			i += 2
			continue
		}
		if src[i] == q {
			return i + 1, true
		}
		i++
	}
	return 0, false
}

var ignoredTokens = map[string]bool{
	tCommentBegin: true, tComment: true, tCommentEnd: true, tWhitespace: true,
	tLinecommentBegin: true, tLinecommentEnd: true, tLinecomment: true,
}

// wrap converts raw tokens into parser tokens, mirroring Lexer.wrap.
func (l *lexer) wrap(raw []rawToken, name string) ([]token, error) {
	out := make([]token, 0, len(raw))
	for _, rt := range raw {
		if ignoredTokens[rt.typ] {
			continue
		}
		typ := rt.typ
		tk := token{lineno: rt.lineno, typ: typ, sval: rt.value}
		switch typ {
		case tLinestatementBegin:
			tk.typ = tBlockBegin
		case tLinestatementEnd:
			tk.typ = tBlockEnd
		case tRawBegin, tRawEnd:
			continue
		case tData:
			tk.val = Str(rt.value)
		case tName:
			if !strPredicate("isidentifier", rt.value) {
				return nil, syntaxError("TemplateSyntaxError", "Invalid character in identifier", rt.lineno, name)
			}
		case tString:
			inner := rt.value[1 : len(rt.value)-1]
			s, err := unescapeStringLiteral(l.normalizeNewlines(inner))
			if err != nil {
				return nil, syntaxError("TemplateSyntaxError", err.Error(), rt.lineno, name)
			}
			tk.val = Str(s)
		case tInteger:
			text := strings.ReplaceAll(rt.value, "_", "")
			base := 10
			lower := strings.ToLower(text)
			switch {
			case strings.HasPrefix(lower, "0b"):
				base, text = 2, text[2:]
			case strings.HasPrefix(lower, "0o"):
				base, text = 8, text[2:]
			case strings.HasPrefix(lower, "0x"):
				base, text = 16, text[2:]
			}
			i, ok := parseIntStringBase(text, base)
			if !ok {
				return nil, syntaxError("TemplateSyntaxError", "invalid integer literal", rt.lineno, name)
			}
			tk.val = bigOf(i)
		case tFloat:
			f, ok := parseFloatString(strings.ReplaceAll(rt.value, "_", ""))
			if !ok {
				return nil, syntaxError("TemplateSyntaxError", "invalid float literal", rt.lineno, name)
			}
			tk.val = Float(f)
		case tOperator:
			for _, op := range operatorsByLen {
				if op.text == rt.value {
					tk.typ = op.typ
					break
				}
			}
		}
		out = append(out, tk)
	}
	return out, nil
}

type literalError struct{ msg string }

func (e *literalError) Error() string { return e.msg }

// unescapeStringLiteral decodes Python string escapes.
func unescapeStringLiteral(s string) (string, error) {
	if !strings.Contains(s, "\\") {
		return s, nil
	}
	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c != '\\' {
			b.WriteRune(c)
			continue
		}
		i++
		if i >= len(runes) {
			b.WriteRune('\\')
			break
		}
		switch runes[i] {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case 'a':
			b.WriteByte(7)
		case 'b':
			b.WriteByte(8)
		case 'f':
			b.WriteByte(12)
		case 'v':
			b.WriteByte(11)
		case '\\':
			b.WriteByte('\\')
		case '\'':
			b.WriteByte('\'')
		case '"':
			b.WriteByte('"')
		case '\n':
			// line continuation
		case '0', '1', '2', '3', '4', '5', '6', '7':
			val := 0
			n := 0
			for n < 3 && i < len(runes) && runes[i] >= '0' && runes[i] <= '7' {
				val = val*8 + int(runes[i]-'0')
				i++
				n++
			}
			i--
			b.WriteRune(rune(val))
		case 'x':
			if i+2 >= len(runes) || !isHexRune(runes[i+1]) || !isHexRune(runes[i+2]) {
				return "", &literalError{"truncated \\xXX escape"}
			}
			val := hexVal(runes[i+1])*16 + hexVal(runes[i+2])
			b.WriteRune(rune(val))
			i += 2
		case 'u':
			if i+4 >= len(runes) {
				return "", &literalError{"truncated \\uXXXX escape"}
			}
			val := 0
			for k := 1; k <= 4; k++ {
				if !isHexRune(runes[i+k]) {
					return "", &literalError{"truncated \\uXXXX escape"}
				}
				val = val*16 + hexVal(runes[i+k])
			}
			b.WriteRune(rune(val))
			i += 4
		case 'U':
			if i+8 >= len(runes) {
				return "", &literalError{"truncated \\UXXXXXXXX escape"}
			}
			val := 0
			for k := 1; k <= 8; k++ {
				if !isHexRune(runes[i+k]) {
					return "", &literalError{"truncated \\UXXXXXXXX escape"}
				}
				val = val*16 + hexVal(runes[i+k])
			}
			if val > 0x10FFFF {
				return "", &literalError{"illegal Unicode character"}
			}
			b.WriteRune(rune(val))
			i += 8
		case 'N':
			return "", &literalError{"malformed \\N character escape"}
		default:
			b.WriteRune('\\')
			b.WriteRune(runes[i])
		}
	}
	return b.String(), nil
}

func isHexRune(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

func hexVal(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10
	default:
		return int(r-'A') + 10
	}
}

func matchOperator(src string, pos int) (string, bool) {
	for _, op := range operatorsByLen {
		if strings.HasPrefix(src[pos:], op.text) {
			return op.text, true
		}
	}
	return "", false
}
