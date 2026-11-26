package jsonata

import ()

// This file is a translation of the reference implementation's parser: a
// tokenizer (lexer), Vaughan Pratt's top down operator precedence algorithm,
// and a post-parse stage (processAST) that flattens paths and annotates the
// tree. Recovery mode collects errors instead of throwing the first one.

// parserOperators lists the binding powers of the operators. The single
// character entries '!' and '~' are not operators at all; they are stop
// characters for name tokens.
var parserOperators = map[string]int{
	".": 75, "[": 80, "]": 0, "{": 70, "}": 0, "(": 80, ")": 0, ",": 0,
	"@": 80, "#": 80, ";": 80, ":": 80, "?": 20, "+": 50, "-": 50, "*": 60,
	"/": 60, "%": 60, "|": 20, "=": 40, "<": 40, ">": 40, "^": 40, "**": 60,
	"..": 20, ":=": 10, "!=": 40, "<=": 40, ">=": 40, "~>": 40, "?:": 40,
	"??": 40, "and": 30, "or": 25, "in": 40, "&": 50, "!": 0, "~": 0,
}

// isOperatorChar reports whether a character terminates a name token.
func isOperatorChar(ch rune) bool {
	_, ok := parserOperators[string(ch)]
	return ok
}

// escapes are the JSON string escape sequences that the tokenizer accepts.
var escapes = map[rune]rune{
	'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t',
}

// tokenizer produces one token at a time. Positions are measured in UTF-16
// code units, as they are in JavaScript.
type tokenizer struct {
	src []rune
	pos int
}

// token is one lexical token; its properties are ordered as the reference
// implementation creates them, because recovery mode prints them.
type token struct {
	node *Node
}

// lex returns the next token, or nil at the end of the input. The infix flag
// distinguishes a '/' that follows an expression (division) from one that
// starts a regular expression.
func (t *tokenizer) lex(infix bool) *Node {
	// skip whitespace
	for t.pos < len(t.src) && isSpaceChar(t.src[t.pos]) {
		t.pos++
	}
	if t.pos >= len(t.src) {
		return nil
	}
	current := t.src[t.pos]
	// skip comments
	if current == '/' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '*' {
		commentStart := t.pos
		t.pos += 2
		for t.pos < len(t.src) && !(t.src[t.pos] == '*' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '/') {
			t.pos++
		}
		if t.pos >= len(t.src) {
			// no closing tag
			panic(lexError("S0106", commentStart, Undefined()))
		}
		t.pos += 2
		return t.lex(infix)
	}
	// test for regex
	if !infix && current == '/' {
		t.pos++
		re := t.scanRegex()
		return t.createToken("regex", RegexVal(re), t.pos)
	}
	// handle double-char operators
	if current == '.' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '.' {
		t.pos += 2
		return t.createToken("operator", Str(".."), t.pos)
	}
	if current == ':' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '=' {
		t.pos += 2
		return t.createToken("operator", Str(":="), t.pos)
	}
	if current == '!' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '=' {
		t.pos += 2
		return t.createToken("operator", Str("!="), t.pos)
	}
	if current == '>' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '=' {
		t.pos += 2
		return t.createToken("operator", Str(">="), t.pos)
	}
	if current == '<' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '=' {
		t.pos += 2
		return t.createToken("operator", Str("<="), t.pos)
	}
	if current == '*' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '*' {
		t.pos += 2
		return t.createToken("operator", Str("**"), t.pos)
	}
	if current == '~' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '>' {
		t.pos += 2
		return t.createToken("operator", Str("~>"), t.pos)
	}
	if current == '?' && t.pos+1 < len(t.src) && t.src[t.pos+1] == ':' {
		t.pos += 2
		return t.createToken("operator", Str("?:"), t.pos)
	}
	if current == '?' && t.pos+1 < len(t.src) && t.src[t.pos+1] == '?' {
		t.pos += 2
		return t.createToken("operator", Str("??"), t.pos)
	}
	// test for single char operators
	if isOperatorChar(current) {
		t.pos++
		return t.createToken("operator", Str(string(current)), t.pos)
	}
	// test for string literals
	if current == '"' || current == '\'' {
		quote := current
		t.pos++
		var qstr []rune
		for t.pos < len(t.src) {
			current = t.src[t.pos]
			if current == '\\' {
				t.pos++
				if t.pos >= len(t.src) {
					panic(lexError("S0103", t.pos, Undefined()))
				}
				current = t.src[t.pos]
				if esc, ok := escapes[current]; ok {
					qstr = append(qstr, esc)
				} else if current == 'u' {
					// \u should be followed by 4 hex digits
					if t.pos+4 < len(t.src) && isHexRunes(t.src[t.pos+1:t.pos+5]) {
						codepoint := hexValue(t.src[t.pos+1 : t.pos+5])
						qstr = append(qstr, rune(codepoint))
						t.pos += 4
					} else {
						panic(lexError("S0104", t.pos, Undefined()))
					}
				} else {
					// illegal escape sequence
					panic(lexError("S0103", t.pos, Str(string(current))))
				}
			} else if current == quote {
				t.pos++
				return t.createToken("string", Str(unitsToString(qstr)), t.pos)
			} else {
				qstr = append(qstr, current)
			}
			t.pos++
		}
		panic(lexError("S0101", t.pos, Undefined()))
	}
	// test for numbers
	if match, n, ok := matchNumber(t.src, t.pos); ok {
		num, valid := jsParseNumberString(match)
		if valid && !isInf(num) && !isNaN(num) {
			t.pos += n
			return t.createToken("number", Num(num), t.pos)
		}
		panic(lexError("S0102", t.pos, Str(match)))
	}
	// test for quoted names (backticks)
	if current == '`' {
		t.pos++
		end := -1
		for i := t.pos; i < len(t.src); i++ {
			if t.src[i] == '`' {
				end = i
				break
			}
		}
		if end != -1 {
			name := unitsToString(t.src[t.pos:end])
			t.pos = end + 1
			return t.createToken("name", Str(name), t.pos)
		}
		panic(lexError("S0105", len(t.src), Undefined()))
	}
	// test for names
	i := t.pos
	for {
		if i == len(t.src) || isSpaceChar(t.src[i]) || isOperatorChar(t.src[i]) {
			if t.src[t.pos] == '$' {
				// variable reference
				name := unitsToString(t.src[t.pos+1 : i])
				pos := i
				t.pos = i
				return t.createToken("variable", Str(name), pos)
			}
			name := unitsToString(t.src[t.pos:i])
			pos := i
			t.pos = i
			switch name {
			case "or", "in", "and":
				return t.createToken("operator", Str(name), pos)
			case "true":
				return t.createToken("value", Bool(true), pos)
			case "false":
				return t.createToken("value", Bool(false), pos)
			case "null":
				return t.createToken("value", Null(), pos)
			default:
				if t.pos == len(t.src) && name == "" {
					// whitespace at end of input
					return nil
				}
				return t.createToken("name", Str(name), pos)
			}
		}
		i++
	}
}

// createToken builds a token with the property order that the reference
// implementation uses. The position is that of the first character of the
// token.
func (t *tokenizer) createToken(typ string, value Value, position int) *Node {
	n := &Node{}
	n.SetStr("type", typ)
	n.SetValue(value)
	n.SetPosition(position)
	return n
}

// lexerError is a lexical error, raised as a panic and recovered by the
// parser. Like the reference implementation's lexical errors, it is a JSONata
// error.
type lexerError struct {
	err *Error
}

func (le *lexerError) Error() string { return le.err.Code }

// lexError builds the lexical error for a code, position and token.
func lexError(code string, position int, token Value) *lexerError {
	e := &Error{Code: code, Position: posPtr(position)}
	if !token.IsUndefined() {
		e.Token = token
	}
	return &lexerError{err: e}
}

// isSpaceChar reports whether a character is JSONata whitespace.
func isSpaceChar(ch rune) bool {
	switch ch {
	case ' ', '\t', '\n', '\r', '\v':
		return true
	}
	return false
}

func isHexRunes(runes []rune) bool {
	for _, r := range runes {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

func hexValue(runes []rune) int {
	v := 0
	for _, r := range runes {
		switch {
		case r >= '0' && r <= '9':
			v = v*16 + int(r-'0')
		case r >= 'a' && r <= 'f':
			v = v*16 + int(r-'a') + 10
		default:
			v = v*16 + int(r-'A') + 10
		}
	}
	return v
}

// matchNumber matches the number grammar at the given position, returning the
// matched text and its length.
func matchNumber(src []rune, pos int) (string, int, bool) {
	i := pos
	if i < len(src) && src[i] == '-' {
		i++
	}
	digits := 0
	if i < len(src) && src[i] == '0' {
		i++
		digits++
	} else if i < len(src) && src[i] >= '1' && src[i] <= '9' {
		for i < len(src) && src[i] >= '0' && src[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return "", 0, false
	}
	if i < len(src) && src[i] == '.' {
		if i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9' {
			i++
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				i++
			}
		} else {
			return unitsToString(src[pos:i]), i - pos, true
		}
	}
	if i < len(src) && (src[i] == 'E' || src[i] == 'e') {
		j := i + 1
		if j < len(src) && (src[j] == '+' || src[j] == '-') {
			j++
		}
		if j < len(src) && src[j] >= '0' && src[j] <= '9' {
			for j < len(src) && src[j] >= '0' && src[j] <= '9' {
				j++
			}
			i = j
		}
	}
	return unitsToString(src[pos:i]), i - pos, true
}

// scanRegex scans the pattern and flags of a regular expression literal. The
// opening '/' has already been consumed.
func (t *tokenizer) scanRegex() *Regex {
	start := t.pos
	depth := 0
	for t.pos < len(t.src) {
		current := t.src[t.pos]
		if current == '/' && depth == 0 {
			backslashes := 0
			for t.pos-(backslashes+1) >= 0 && t.src[t.pos-(backslashes+1)] == '\\' {
				backslashes++
			}
			if backslashes%2 == 0 {
				// end of regex found
				pattern := unitsToString(t.src[start:t.pos])
				if pattern == "" {
					panic(lexError("S0301", t.pos, Undefined()))
				}
				t.pos++
				flagsStart := t.pos
				for t.pos < len(t.src) && (t.src[t.pos] == 'i' || t.src[t.pos] == 'm') {
					t.pos++
				}
				flags := unitsToString(t.src[flagsStart:t.pos]) + "g"
				re, err := CompileRegex(pattern, flags)
				if err != nil {
					// An invalid pattern is the host runtime's SyntaxError.
					panic(&hostError{err: err})
				}
				return re
			}
		}
		if (current == '(' || current == '[' || current == '{') && (t.pos == 0 || t.src[t.pos-1] != '\\') {
			depth++
		}
		if (current == ')' || current == ']' || current == '}') && (t.pos == 0 || t.src[t.pos-1] != '\\') {
			depth--
		}
		t.pos++
	}
	panic(lexError("S0302", t.pos, Undefined()))
}

// hostError marks an error that is not a JSONata error: it stands in for the
// exceptions that the host runtime raises (an invalid regular expression, a
// stack overflow, a cyclic value).
type hostError struct{ err error }

func (h *hostError) Error() string { return h.err.Error() }

// ---------------------------------------------------------------------------
// Pratt parser
// ---------------------------------------------------------------------------

// parseError is a syntax error, raised as a panic and recovered by the parser
// driver. It carries the error object that the parser built.
type parseError struct {
	node *Node
}

func (pe *parseError) Error() string { return pe.node.Str("code") }

// pratt holds the state of one parse: the lookahead node, the collected
// errors and the state of the ancestor resolution.
type pratt struct {
	tok           *tokenizer
	node          *Node
	recoverMode   bool
	errors        []*Node
	ancestorLabel int
	ancestorIndex int
	ancestry      []*Node
	src           []rune
}

// makeNode builds a node from a token, giving it the properties in the order
// that the reference implementation uses: value, type, position.
func (p *pratt) makeNode(tok *Node, id string) *Node {
	n := &Node{id: id, lbp: symbolLBP(id)}
	if tok != nil {
		n.SetValue(tok.Value())
		n.SetStr("type", tokenNodeType(tok))
		n.SetPosition(tok.Position())
	} else {
		n.SetStr("type", "name")
	}
	return n
}

// tokenNodeType maps a token's type to the node type that the parser records.
func tokenNodeType(tok *Node) string {
	return tok.Str("type")
}

// symbolLBPTable lists the binding power of each symbol. The reference
// implementation sets these when it registers each symbol; the values differ
// from the operators table because the symbols that only terminate
// expressions are registered with zero.
var symbolLBPTable = map[string]int{
	".": 75, "[": 80, "{": 70, "(": 80, "^": 40, "@": 80, "#": 80,
	"?": 20, "?:": 40, "??": 40, "**": 60, "~>": 40, ":=": 10, "(error)": 10,
	"+": 50, "-": 50, "*": 60, "/": 60, "%": 60, "=": 40, "<": 40, ">": 40,
	"!=": 40, "<=": 40, ">=": 40, "&": 50, "and": 30, "or": 25, "in": 40,
}

// symbolLBP returns the binding power of a symbol.
func symbolLBP(id string) int {
	return symbolLBPTable[id]
}

// endNode builds the end-of-input node. Like the reference implementation,
// the node carries the symbol's value and the position is the length of the
// source.
func (p *pratt) endNode() *Node {
	n := &Node{id: "(end)", lbp: 0}
	n.SetValue(Str("(end)"))
	n.SetStr("type", "(end)")
	n.SetPosition(len(p.src))
	return n
}

// advance moves to the next token. The id, when not empty, is the symbol that
// the caller expects; the infix flag distinguishes a '/' that follows an
// expression (division) from one that begins a regular expression.
func (p *pratt) advance(id string, infix bool) (*Node, error) {
	if id != "" && p.node.id != id {
		var err *Node
		if p.node.id == "(end)" {
			err = errorNode("S0203", p.node.Position(), p.node.Value(), Str(id))
		} else {
			err = errorNode("S0202", p.node.Position(), p.node.Value(), Str(id))
		}
		if herr := p.handleError(err); herr != nil {
			return nil, herr
		}
		return p.node, nil
	}
	var nextToken *Node
	var lexErr *lexerError
	func() {
		defer func() {
			if r := recover(); r != nil {
				if le, ok := r.(*lexerError); ok {
					lexErr = le
					nextToken = nil
					return
				}
				panic(r)
			}
		}()
		nextToken = p.tok.lex(infix)
	}()
	if lexErr != nil {
		// A lexical error is thrown out of the parser even in recovery mode,
		// and like the reference implementation's errors it is a JSONata
		// error.
		panic(&hostError{err: lexErr.err})
	}
	if nextToken == nil {
		p.node = p.endNode()
		return p.node, nil
	}
	value := nextToken.Value()
	typ := nextToken.Str("type")
	var symID string
	switch typ {
	case "name", "variable":
		symID = "(name)"
	case "operator":
		symID = jsToString(value)
		if !symbolExists(symID) {
			err := errorNode("S0204", nextToken.Position(), value, Undefined())
			if herr := p.handleError(err); herr != nil {
				return nil, herr
			}
			return p.node, nil
		}
	case "string", "number", "value":
		symID = "(literal)"
	case "regex":
		symID = "(regex)"
	default:
		err := errorNode("S0205", nextToken.Position(), value, Undefined())
		if herr := p.handleError(err); herr != nil {
			return nil, herr
		}
		return p.node, nil
	}
	n := p.makeNode(nextToken, symID)
	p.node = n
	return n, nil
}

// symbolExists reports whether the parser knows the operator.
func symbolExists(id string) bool {
	switch id {
	case ".", "[", "]", "{", "}", "(", ")", ",", "@", "#", ";", ":", "?", "+",
		"-", "*", "/", "%", "|", "=", "<", ">", "^", "**", "..", ":=", "!=",
		"<=", ">=", "~>", "?:", "??", "and", "or", "in", "&", "(error)",
		"(end)", "(name)", "(literal)", "(regex)":
		return true
	}
	return false
}

// errorNode builds an error object with the properties in the order that the
// reference implementation uses: code, position, token, value.
func errorNode(code string, position int, token, value Value) *Node {
	n := &Node{}
	n.SetStr("code", code)
	if position >= 0 {
		n.SetPosition(position)
	}
	n.Set("token", nvVal(token))
	if !value.IsUndefined() {
		n.Set("value", nvVal(value))
	}
	return n
}

// handleError records an error. In recovery mode the error is collected, the
// remaining tokens are attached to it and an error node becomes the
// lookahead; otherwise the parse is aborted with the error.
func (p *pratt) handleError(err *Node) error {
	if p.recoverMode {
		remaining := p.remainingTokens()
		err.Set("remaining", remaining)
		p.errors = append(p.errors, err)
		n := &Node{id: "(error)", lbp: 10}
		n.SetValue(Str("(error)"))
		n.SetNode("error", err)
		n.SetStr("type", "(error)")
		p.node = n
		return nil
	}
	panic(&parseError{node: err})
}

// remainingTokens consumes the rest of the input and returns the tokens that
// follow the error, as an array property value.
func (p *pratt) remainingTokens() nodeVal {
	var remaining []nodeVal
	if p.node.id != "(end)" {
		remaining = append(remaining, tokenSnapshot(p.node))
	}
	for {
		tok := p.lexToken(false)
		if tok == nil {
			break
		}
		remaining = append(remaining, nvNodeVal(tok))
	}
	return nvArrayVal(remaining)
}

// lexToken reads one token, converting a lexical error into a panic.
func (p *pratt) lexToken(infix bool) *Node {
	return p.tok.lex(infix)
}

// tokenSnapshot copies the lookahead as a token object, with the properties
// in the order that the reference implementation uses.
func tokenSnapshot(n *Node) nodeVal {
	t := &Node{}
	t.SetStr("type", n.Str("type"))
	if v := n.Value(); !v.IsUndefined() {
		t.SetValue(v)
	}
	if n.Has("position") {
		t.SetPosition(n.Position())
	}
	return nvNodeVal(t)
}

// expression parses one expression with the given right binding power.
func (p *pratt) expression(rbp int) (*Node, error) {
	t := p.node
	if _, err := p.advance("", true); err != nil {
		return nil, err
	}
	left, err := p.nud(t)
	if err != nil {
		return nil, err
	}
	for rbp < p.node.lbp {
		t = p.node
		if _, err := p.advance("", false); err != nil {
			return nil, err
		}
		left, err = p.led(t, left)
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

// nud applies the null denotation (prefix form) of a node.
func (p *pratt) nud(n *Node) (*Node, error) {
	switch n.id {
	case "(end)", "(name)", "(literal)", "(regex)", "and", "or", "in":
		return n, nil
	case "-":
		// unary numeric negation
		expr, err := p.expression(70)
		if err != nil {
			return nil, err
		}
		n.SetNode("expression", expr)
		n.SetStr("type", "unary")
		return n, nil
	case "*":
		n.SetStr("type", "wildcard")
		return n, nil
	case "**":
		n.SetStr("type", "descendant")
		return n, nil
	case "%":
		n.SetStr("type", "parent")
		return n, nil
	case "(":
		// block expression
		var expressions []*Node
		for p.node.id != ")" {
			expr, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			expressions = append(expressions, expr)
			if p.node.id != ";" {
				break
			}
			if _, err := p.advance(";", false); err != nil {
				return nil, err
			}
		}
		if _, err := p.advance(")", true); err != nil {
			return nil, err
		}
		n.SetStr("type", "block")
		n.SetNodes("expressions", expressions)
		return n, nil
	case "[":
		// array constructor
		var items []*Node
		if p.node.id != "]" {
			for {
				item, err := p.expression(0)
				if err != nil {
					return nil, err
				}
				if p.node.id == ".." {
					// range operator
					rng := &Node{id: "..", lbp: 20}
					rng.SetStr("type", "binary")
					rng.SetStr("value", "..")
					rng.SetPosition(p.node.Position())
					rng.SetNode("lhs", item)
					if _, err := p.advance("..", false); err != nil {
						return nil, err
					}
					rhs, err := p.expression(0)
					if err != nil {
						return nil, err
					}
					rng.SetNode("rhs", rhs)
					item = rng
				}
				items = append(items, item)
				if p.node.id != "," {
					break
				}
				if _, err := p.advance(",", false); err != nil {
					return nil, err
				}
			}
		}
		if _, err := p.advance("]", true); err != nil {
			return nil, err
		}
		n.SetNodes("expressions", items)
		n.SetStr("type", "unary")
		return n, nil
	case "{":
		// object constructor (prefix form)
		pairs, err := p.objectPairs()
		if err != nil {
			return nil, err
		}
		n.Set("lhs", pairs)
		n.SetStr("type", "unary")
		return n, nil
	case "|":
		// object transformer
		n.SetStr("type", "transform")
		pattern, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.SetNode("pattern", pattern)
		if _, err := p.advance("|", false); err != nil {
			return nil, err
		}
		update, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.SetNode("update", update)
		if p.node.id == "," {
			if _, err := p.advance(",", false); err != nil {
				return nil, err
			}
			del, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			n.SetNode("delete", del)
		}
		if _, err := p.advance("|", false); err != nil {
			return nil, err
		}
		return n, nil
	}
	// the symbol has been invoked as a unary operator
	err := &Node{}
	err.SetStr("code", "S0211")
	err.Set("token", nvVal(n.Value()))
	if pos := n.Position(); pos >= 0 {
		// an error node produced in recovery mode carries no position
		err.SetPosition(pos)
	}
	if p.recoverMode {
		rem := p.remainingTokens()
		err.Set("remaining", rem)
		err.SetStr("type", "error")
		p.errors = append(p.errors, err)
		return err, nil
	}
	panic(&parseError{node: err})
}

// objectPairs parses the name/value pairs of an object constructor.
func (p *pratt) objectPairs() (nodeVal, error) {
	var pairs []nodeVal
	if p.node.id != "}" {
		for {
			key, err := p.expression(0)
			if err != nil {
				return nodeVal{}, err
			}
			if _, err := p.advance(":", false); err != nil {
				return nodeVal{}, err
			}
			val, err := p.expression(0)
			if err != nil {
				return nodeVal{}, err
			}
			pairs = append(pairs, nvArrayVal([]nodeVal{nvNodeVal(key), nvNodeVal(val)}))
			if p.node.id != "," {
				break
			}
			if _, err := p.advance(",", false); err != nil {
				return nodeVal{}, err
			}
		}
	}
	if _, err := p.advance("}", true); err != nil {
		return nodeVal{}, err
	}
	return nvArrayVal(pairs), nil
}

// led applies the left denotation (infix form) of a node.
func (p *pratt) led(n *Node, left *Node) (*Node, error) {
	switch n.id {
	case ".", "+", "-", "*", "/", "%", "=", "<", ">", "!=", "<=", ">=", "&",
		"and", "or", "in", "~>":
		n.SetNode("lhs", left)
		rhs, err := p.expression(n.lbp)
		if err != nil {
			return nil, err
		}
		n.SetNode("rhs", rhs)
		n.SetStr("type", "binary")
		return n, nil
	case ":=":
		if left.Type() != "variable" {
			if herr := p.handleError(errorNode("S0212", left.Position(), left.Value(), Undefined())); herr != nil {
				return nil, herr
			}
			// in recovery mode the error node becomes the result
			return p.node, nil
		}
		n.SetNode("lhs", left)
		rhs, err := p.expression(n.lbp - 1)
		if err != nil {
			return nil, err
		}
		n.SetNode("rhs", rhs)
		n.SetStr("type", "binary")
		return n, nil
	case "@", "#":
		n.SetNode("lhs", left)
		rhs, err := p.expression(n.lbp)
		if err != nil {
			return nil, err
		}
		n.SetNode("rhs", rhs)
		if rhs.Type() != "variable" {
			if herr := p.handleError(errorNode("S0214", rhs.Position(), Str(n.id), Undefined())); herr != nil {
				return nil, herr
			}
			// in recovery mode the error node becomes the result
			return p.node, nil
		}
		n.SetStr("type", "binary")
		return n, nil
	case "?":
		n.SetStr("type", "condition")
		n.SetNode("condition", left)
		then, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.SetNode("then", then)
		if p.node.id == ":" {
			if _, err := p.advance(":", false); err != nil {
				return nil, err
			}
			els, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			n.SetNode("else", els)
		}
		return n, nil
	case "?:":
		n.SetStr("type", "condition")
		n.SetNode("condition", cloneNode(left))
		n.SetNode("then", left)
		els, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.SetNode("else", els)
		return n, nil
	case "??":
		n.SetStr("type", "condition")
		cond := &Node{}
		cond.SetStr("type", "function")
		cond.SetStr("value", "(")
		proc := &Node{}
		proc.SetStr("type", "variable")
		proc.SetStr("value", "exists")
		cond.SetNode("procedure", proc)
		cond.SetNodes("arguments", []*Node{cloneNode(left)})
		n.SetNode("condition", cond)
		n.SetNode("then", left)
		els, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.SetNode("else", els)
		return n, nil
	case "(":
		return p.ledInvoke(n, left)
	case "[":
		return p.ledFilter(n, left)
	case "^":
		return p.ledSort(n, left)
	case "{":
		pairs, err := p.objectPairs()
		if err != nil {
			return nil, err
		}
		n.SetNode("lhs", left)
		n.Set("rhs", pairs)
		n.SetStr("type", "binary")
		return n, nil
	case "(error)":
		n.SetNode("lhs", left)
		if p.node.Has("error") {
			n.SetNode("error", p.node.Child("error"))
		} else {
			n.Set("error", nodeVal{kind: nvUndefined})
		}
		rem := p.remainingTokens()
		n.Set("remaining", rem)
		n.SetStr("type", "error")
		return n, nil
	}
	if herr := p.handleError(errorNode("S0201", n.Position(), n.Value(), Undefined())); herr != nil {
		return nil, herr
	}
	// in recovery mode the error node becomes the result
	return p.node, nil
}

// ledInvoke parses a function invocation.
func (p *pratt) ledInvoke(n *Node, left *Node) (*Node, error) {
	n.SetNode("procedure", left)
	n.SetStr("type", "function")
	var args []*Node
	if p.node.id != ")" {
		for {
			if p.node.Type() == "operator" && p.node.id == "?" {
				// partial function application
				n.SetStr("type", "partial")
				args = append(args, p.node)
				if _, err := p.advance("?", false); err != nil {
					return nil, err
				}
			} else {
				arg, err := p.expression(0)
				if err != nil {
					return nil, err
				}
				args = append(args, arg)
			}
			if p.node.id != "," {
				break
			}
			if _, err := p.advance(",", false); err != nil {
				return nil, err
			}
		}
	}
	if _, err := p.advance(")", true); err != nil {
		return nil, err
	}
	n.SetNodes("arguments", args)
	// if the name of the function is 'function' or λ, then this is a function
	// definition (lambda function)
	if left.Type() == "name" {
		name := jsToString(left.Value())
		if name == "function" || name == "λ" {
			for index, arg := range args {
				if arg.Type() != "variable" {
					err := errorNode("S0208", arg.Position(), arg.Value(), Num(float64(index+1)))
					return nil, p.handleError(err)
				}
			}
			n.SetStr("type", "lambda")
			// is the next token a '<' - if so, parse the function signature
			if p.node.id == "<" {
				sigPos := p.node.Position()
				depth := 1
				sig := "<"
				for depth > 0 && p.node.id != "{" && p.node.id != "(end)" {
					tok, err := p.advance("", false)
					if err != nil {
						return nil, err
					}
					if tok.id == ">" {
						depth--
					} else if tok.id == "<" {
						depth++
					}
					sig += tokenValueString(tok)
				}
				if _, err := p.advance(">", false); err != nil {
					return nil, err
				}
				sigNode, err := p.parseSignature(sig, sigPos)
				if err != nil {
					return nil, err
				}
				n.Set("signature", nvNodeVal(sigNode))
			}
			// parse the function body
			if _, err := p.advance("{", false); err != nil {
				return nil, err
			}
			body, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			n.SetNode("body", body)
			if _, err := p.advance("}", false); err != nil {
				return nil, err
			}
		}
	}
	return n, nil
}

// tokenValueString renders a token's value the way the signature parser
// accumulates it, which uses JavaScript's string conversion of the value.
func tokenValueString(tok *Node) string {
	v := tok.Value()
	switch v.Kind {
	case KindUndefined:
		// the (end) symbol's value is the symbol id itself
		return "(end)"
	default:
		return jsToString(v)
	}
}

// parseSignatureNode parses a signature string, building the node that the
// syntax tree records for it.
func (p *pratt) parseSignature(sig string, sigPos int) (*Node, error) {
	sigObj, err := parseSignature(sig)
	if err != nil {
		cerr := err.(*Error)
		pos := sigPos + cerr.PositionOr(0)
		n := &Node{}
		n.SetStr("code", cerr.Code)
		n.SetPosition(pos)
		if !cerr.Value.IsUndefined() {
			n.Set("value", nvVal(cerr.Value))
		}
		if !cerr.Token.IsUndefined() {
			n.Set("token", nvVal(cerr.Token))
		}
		if herr := p.handleError(n); herr != nil {
			return nil, herr
		}
		// In recovery mode an error node is the lookahead; the signature is
		// still absent.
		return nil, nil
	}
	sigNode := &Node{}
	sigNode.SetStr("definition", sig)
	sigNode.Set("validate", nvVal(Num(0)))
	sigNode.sig = sigObj
	return sigNode, nil
}

// ledFilter parses a predicate or array index.
func (p *pratt) ledFilter(n *Node, left *Node) (*Node, error) {
	if p.node.id == "]" {
		// an empty predicate means maintain singleton arrays in the output
		step := left
		for step != nil && step.Type() == "binary" && step.Str("value") == "[" {
			step = step.Child("lhs")
		}
		if step != nil {
			step.SetBool("keepArray", true)
		}
		if _, err := p.advance("]", false); err != nil {
			return nil, err
		}
		return left, nil
	}
	n.SetNode("lhs", left)
	rhs, err := p.expression(parserOperators["]"])
	if err != nil {
		return nil, err
	}
	n.SetNode("rhs", rhs)
	n.SetStr("type", "binary")
	if _, err := p.advance("]", true); err != nil {
		return nil, err
	}
	return n, nil
}

// ledSort parses an order-by clause.
func (p *pratt) ledSort(n *Node, left *Node) (*Node, error) {
	if _, err := p.advance("(", false); err != nil {
		return nil, err
	}
	var terms []*Node
	for {
		term := &Node{}
		term.SetBool("descending", false)
		if p.node.id == "<" {
			if _, err := p.advance("<", false); err != nil {
				return nil, err
			}
		} else if p.node.id == ">" {
			term.SetBool("descending", true)
			if _, err := p.advance(">", false); err != nil {
				return nil, err
			}
		}
		expr, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		term.SetNode("expression", expr)
		terms = append(terms, term)
		if p.node.id != "," {
			break
		}
		if _, err := p.advance(",", false); err != nil {
			return nil, err
		}
	}
	if _, err := p.advance(")", false); err != nil {
		return nil, err
	}
	n.SetNode("lhs", left)
	n.SetNodes("rhs", terms)
	n.SetStr("type", "binary")
	return n, nil
}

// parse parses the source into a syntax tree. In recovery mode the errors are
// collected and returned; the first error is returned otherwise.
func parse(source string, recoverMode bool) (expr *Node, errs []*Node, err error) {
	p := &pratt{recoverMode: recoverMode, src: toUnits(source)}
	p.tok = &tokenizer{src: p.src}
	defer func() {
		if r := recover(); r != nil {
			switch t := r.(type) {
			case *parseError:
				expr, errs, err = nil, nil, nodeToError(t.node)
			case *hostError:
				expr, errs, err = nil, nil, t.err
			default:
				panic(r)
			}
		}
	}()
	if _, aerr := p.advance("", false); aerr != nil {
		return nil, nil, aerr
	}
	e, perr := p.expression(0)
	if perr != nil {
		return nil, nil, perr
	}
	if p.node.id != "(end)" {
		n := errorNode("S0201", p.node.Position(), p.node.Value(), Undefined())
		if herr := p.handleError(n); herr != nil {
			return nil, nil, herr
		}
	}
	expr, aerr := processAST(e, p)
	if aerr != nil {
		return nil, nil, aerr
	}
	if expr.Type() == "parent" || expr.Has("seekingParent") {
		errn := &Node{}
		errn.SetStr("code", "S0217")
		errn.Set("token", nvVal(Str(expr.Type())))
		if expr.Has("position") {
			errn.SetPosition(expr.Position())
		}
		panic(&parseError{node: errn})
	}
	if len(p.errors) > 0 {
		expr.SetNodes("errors", p.errors)
	}
	return expr, p.errors, nil
}

// nodeToError converts an error object into a JSONata error.
func nodeToError(n *Node) *Error {
	e := &Error{Code: n.Str("code")}
	if n.Has("position") {
		pos := n.Position()
		e.Position = &pos
	}
	if v := n.Get("token"); !v.IsUndefined() {
		e.Token = v.Value()
	}
	if v := n.Get("value"); !v.IsUndefined() {
		e.Value = v.Value()
	}
	return e
}

// ---------------------------------------------------------------------------
// Post-parse stage
// ---------------------------------------------------------------------------

// processAST annotates the parse tree with semantic information: it flattens
// paths, resolves parent references and marks array constructors. The depth
// bound stands in for the stack limit that the reference implementation
// exceeds when the tree is cyclic (which happens for some recovery mode
// trees).
func processAST(expr *Node, p *pratt) (*Node, error) {
	return processASTDepth(expr, p, 0)
}

func processASTDepth(expr *Node, p *pratt, depth int) (*Node, error) {
	if expr == nil {
		// a recovery mode tree can reference a node that is not there; the
		// reference implementation fails on these with a host error
		return nil, &hostError{err: errCyclicValue}
	}
	if depth > 5000 {
		return nil, &hostError{err: errCyclicValue}
	}
	var result *Node
	var err error
	switch expr.Type() {
	case "binary":
		switch expr.Str("value") {
		case ".":
			lstep, err := processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			if lstep.Type() == "path" {
				result = lstep
			} else {
				result = &Node{}
				result.SetStr("type", "path")
				result.SetNodes("steps", []*Node{lstep})
			}
			if lstep.Type() == "parent" {
				result.Set("seekingParent", nvNodes([]*Node{lstep.Child("slot")}))
			}
			rest, err := processASTDepth(expr.Child("rhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			if rest.Type() == "path" {
				steps := append([]*Node{}, result.Children("steps")...)
				steps = append(steps, rest.Children("steps")...)
				result.SetNodes("steps", steps)
			} else {
				if rest.Has("predicate") {
					rest.SetNodes("stages", rest.Children("predicate"))
					rest.Delete("predicate")
				}
				steps := append([]*Node{}, result.Children("steps")...)
				steps = append(steps, rest)
				result.SetNodes("steps", steps)
			}
			// any steps within a path that are string literals should be
			// changed to 'name'
			for _, step := range result.Children("steps") {
				switch step.Type() {
				case "number", "value":
					errn := errorNode("S0213", step.Position(), Undefined(), step.Value())
					return nil, nodeToError(errn)
				case "string":
					step.SetStr("type", "name")
				}
			}
			// any step that signals keeping a singleton array should be
			// flagged on the path
			for _, step := range result.Children("steps") {
				if step.Bool("keepArray") {
					result.SetBool("keepSingletonArray", true)
					break
				}
			}
			steps := result.Children("steps")
			// if the first step is a path constructor, flag it for special
			// handling
			if len(steps) > 0 && steps[0].Type() == "unary" && steps[0].Str("value") == "[" {
				steps[0].SetBool("consarray", true)
			}
			// if the last step is an array constructor, flag it so it doesn't
			// flatten
			if n := len(steps); n > 0 && steps[n-1].Type() == "unary" && steps[n-1].Str("value") == "[" {
				steps[n-1].SetBool("consarray", true)
			}
			if err := resolveAncestry(result, p); err != nil {
				return nil, err
			}
		case "[":
			// predicated step
			lhsStep, lerr := processASTDepth(expr.Child("lhs"), p, depth+1)
			if lerr != nil {
				return nil, lerr
			}
			result = lhsStep
			step := result
			stageType := "predicate"
			if result.Type() == "path" {
				steps := result.Children("steps")
				step = steps[len(steps)-1]
				stageType = "stages"
			}
			if step.Has("group") {
				errn := errorNode("S0209", expr.Position(), Undefined(), Undefined())
				return nil, nodeToError(errn)
			}
			if !step.Has(stageType) {
				step.Set(stageType, nvNodes(nil))
			}
			predicate, err := processASTDepth(expr.Child("rhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			if predicate.Has("seekingParent") {
				for _, slot := range predicate.Get("seekingParent").Array() {
					slotNode := slot.Node()
					if slotNode.Int("level") == 1 {
						seekParent(step, slotNode, p)
					} else {
						slotNode.SetNum("level", float64(slotNode.Int("level")-1))
					}
				}
				pushAncestry(step, predicate)
			}
			stage := &Node{}
			stage.SetStr("type", "filter")
			stage.SetNode("expr", predicate)
			stage.SetPosition(expr.Position())
			existing := step.Get(stageType).Array()
			existing = append(existing, nvNodeVal(stage))
			step.Set(stageType, nvArrayVal(existing))
		case "{":
			// group-by
			result, err = processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			if result.Has("group") {
				errn := errorNode("S0210", expr.Position(), Undefined(), Undefined())
				return nil, nodeToError(errn)
			}
			var pairs []nodeVal
			for _, pair := range expr.Get("rhs").Array() {
				k, err := processASTDepth(pair.Array()[0].Node(), p, depth+1)
				if err != nil {
					return nil, err
				}
				v, err := processASTDepth(pair.Array()[1].Node(), p, depth+1)
				if err != nil {
					return nil, err
				}
				pairs = append(pairs, nvArrayVal([]nodeVal{nvNodeVal(k), nvNodeVal(v)}))
			}
			group := &Node{}
			group.Set("lhs", nvArrayVal(pairs))
			group.SetPosition(expr.Position())
			result.SetNode("group", group)
		case "^":
			// order-by
			result, err = processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			if result.Type() != "path" {
				wrapped := result
				result = &Node{}
				result.SetStr("type", "path")
				result.SetNodes("steps", []*Node{wrapped})
			}
			sortStep := &Node{}
			sortStep.SetStr("type", "sort")
			sortStep.SetPosition(expr.Position())
			var terms []*Node
			for _, term := range expr.Children("rhs") {
				expression, err := processASTDepth(term.Child("expression"), p, depth+1)
				if err != nil {
					return nil, err
				}
				pushAncestry(sortStep, expression)
				t := &Node{}
				t.SetBool("descending", term.Bool("descending"))
				t.SetNode("expression", expression)
				terms = append(terms, t)
			}
			sortStep.SetNodes("terms", terms)
			steps := append([]*Node{}, result.Children("steps")...)
			steps = append(steps, sortStep)
			result.SetNodes("steps", steps)
			if err := resolveAncestry(result, p); err != nil {
				return nil, err
			}
		case ":=":
			result = &Node{}
			result.SetStr("type", "bind")
			result.SetStr("value", expr.Str("value"))
			result.SetPosition(expr.Position())
			lhs, err := processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result.SetNode("lhs", lhs)
			rhs, err := processASTDepth(expr.Child("rhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result.SetNode("rhs", rhs)
			pushAncestry(result, rhs)
		case "@":
			result, err = processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			step := result
			if result.Type() == "path" {
				steps := result.Children("steps")
				step = steps[len(steps)-1]
			}
			if step.Has("stages") || step.Has("predicate") {
				errn := errorNode("S0215", expr.Position(), Undefined(), Undefined())
				return nil, nodeToError(errn)
			}
			if step.Type() == "sort" {
				errn := errorNode("S0216", expr.Position(), Undefined(), Undefined())
				return nil, nodeToError(errn)
			}
			if expr.Bool("keepArray") {
				step.SetBool("keepArray", true)
			}
			step.Set("focus", nvVal(expr.Child("rhs").Value()))
			step.SetBool("tuple", true)
		case "#":
			result, err = processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			step := result
			if result.Type() != "path" {
				result = &Node{}
				result.SetStr("type", "path")
				result.SetNodes("steps", []*Node{step})
				if step.Has("predicate") {
					step.SetNodes("stages", step.Children("predicate"))
					step.Delete("predicate")
				}
			} else {
				steps := result.Children("steps")
				step = steps[len(steps)-1]
			}
			if !step.Has("stages") {
				step.Set("index", nvVal(expr.Child("rhs").Value()))
			} else {
				stage := &Node{}
				stage.SetStr("type", "index")
				stage.Set("value", nvVal(expr.Child("rhs").Value()))
				stage.SetPosition(expr.Position())
				existing := step.Get("stages").Array()
				existing = append(existing, nvNodeVal(stage))
				step.Set("stages", nvArrayVal(existing))
			}
			step.SetBool("tuple", true)
		case "~>":
			result = &Node{}
			result.SetStr("type", "apply")
			result.SetStr("value", expr.Str("value"))
			result.SetPosition(expr.Position())
			lhs, err := processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result.SetNode("lhs", lhs)
			rhs, err := processASTDepth(expr.Child("rhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result.SetNode("rhs", rhs)
			if lhs.Bool("keepArray") || rhs.Bool("keepArray") {
				result.SetBool("keepArray", true)
			}
		default:
			result = &Node{}
			result.SetStr("type", expr.Type())
			result.SetStr("value", expr.Str("value"))
			result.SetPosition(expr.Position())
			lhs, err := processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result.SetNode("lhs", lhs)
			rhs, err := processASTDepth(expr.Child("rhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result.SetNode("rhs", rhs)
			pushAncestry(result, lhs)
			pushAncestry(result, rhs)
		}
	case "unary":
		switch expr.Str("value") {
		case "[":
			// array constructor - process each item
			result = &Node{}
			result.SetStr("type", expr.Type())
			result.SetStr("value", expr.Str("value"))
			result.SetPosition(expr.Position())
			var items []*Node
			for _, item := range expr.Children("expressions") {
				value, err := processASTDepth(item, p, depth+1)
				if err != nil {
					return nil, err
				}
				pushAncestry(result, value)
				items = append(items, value)
			}
			result.SetNodes("expressions", items)
		case "{":
			// object constructor
			result = &Node{}
			result.SetStr("type", expr.Type())
			result.SetStr("value", expr.Str("value"))
			result.SetPosition(expr.Position())
			var pairs []nodeVal
			for _, pair := range expr.Get("lhs").Array() {
				k, err := processASTDepth(pair.Array()[0].Node(), p, depth+1)
				if err != nil {
					return nil, err
				}
				pushAncestry(result, k)
				v, err := processASTDepth(pair.Array()[1].Node(), p, depth+1)
				if err != nil {
					return nil, err
				}
				pushAncestry(result, v)
				pairs = append(pairs, nvArrayVal([]nodeVal{nvNodeVal(k), nvNodeVal(v)}))
			}
			result.Set("lhs", nvArrayVal(pairs))
		case "-":
			// unary minus
			operand, err := processASTDepth(expr.Child("expression"), p, depth+1)
			if err != nil {
				return nil, err
			}
			if operand.Type() == "number" && operand.Value().IsNumber() {
				// literal value negation
				result = operand
				result.SetValue(Num(-operand.Value().N))
				result.SetStr("type", "number")
			} else {
				result = &Node{}
				result.SetStr("type", expr.Type())
				result.SetStr("value", expr.Str("value"))
				result.SetPosition(expr.Position())
				result.SetNode("expression", operand)
			}
		default:
			operand, err := processASTDepth(expr.Child("expression"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result = &Node{}
			result.SetStr("type", expr.Type())
			result.SetStr("value", expr.Str("value"))
			result.SetPosition(expr.Position())
			result.SetNode("expression", operand)
		}
	case "function", "partial":
		result = &Node{}
		result.SetStr("type", expr.Type())
		result.Set("name", expr.Get("name"))
		result.Set("value", expr.Get("value"))
		result.SetPosition(expr.Position())
		var args []*Node
		for _, arg := range expr.Children("arguments") {
			argAST, err := processASTDepth(arg, p, depth+1)
			if err != nil {
				return nil, err
			}
			pushAncestry(result, argAST)
			args = append(args, argAST)
		}
		result.SetNodes("arguments", args)
		proc, err := processASTDepth(expr.Child("procedure"), p, depth+1)
		if err != nil {
			return nil, err
		}
		result.SetNode("procedure", proc)
	case "lambda":
		result = &Node{}
		result.SetStr("type", expr.Type())
		result.Set("arguments", expr.Get("arguments"))
		result.Set("signature", expr.Get("signature"))
		result.SetPosition(expr.Position())
		body, err := processASTDepth(expr.Child("body"), p, depth+1)
		if err != nil {
			return nil, err
		}
		result.SetNode("body", tailCallOptimize(body))
	case "condition":
		result = &Node{}
		result.SetStr("type", expr.Type())
		result.SetPosition(expr.Position())
		cond, err := processASTDepth(expr.Child("condition"), p, depth+1)
		if err != nil {
			return nil, err
		}
		result.SetNode("condition", cond)
		pushAncestry(result, cond)
		then, err := processASTDepth(expr.Child("then"), p, depth+1)
		if err != nil {
			return nil, err
		}
		result.SetNode("then", then)
		pushAncestry(result, then)
		if expr.Has("else") {
			els, err := processASTDepth(expr.Child("else"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result.SetNode("else", els)
			pushAncestry(result, els)
		}
	case "transform":
		result = &Node{}
		result.SetStr("type", expr.Type())
		result.SetPosition(expr.Position())
		pattern, err := processASTDepth(expr.Child("pattern"), p, depth+1)
		if err != nil {
			return nil, err
		}
		result.SetNode("pattern", pattern)
		update, err := processASTDepth(expr.Child("update"), p, depth+1)
		if err != nil {
			return nil, err
		}
		result.SetNode("update", update)
		if expr.Has("delete") {
			del, err := processASTDepth(expr.Child("delete"), p, depth+1)
			if err != nil {
				return nil, err
			}
			result.SetNode("delete", del)
		}
	case "block":
		result = &Node{}
		result.SetStr("type", expr.Type())
		result.SetPosition(expr.Position())
		var parts []*Node
		for _, item := range expr.Children("expressions") {
			part, err := processASTDepth(item, p, depth+1)
			if err != nil {
				return nil, err
			}
			pushAncestry(result, part)
			if part.Bool("consarray") || (part.Type() == "path" && len(part.Children("steps")) > 0 && part.Children("steps")[0].Bool("consarray")) {
				result.SetBool("consarray", true)
			}
			parts = append(parts, part)
		}
		result.SetNodes("expressions", parts)
	case "name":
		result = &Node{}
		result.SetStr("type", "path")
		result.SetNodes("steps", []*Node{expr})
		if expr.Bool("keepArray") {
			result.SetBool("keepSingletonArray", true)
		}
	case "parent":
		result = &Node{}
		result.SetStr("type", "parent")
		slot := &Node{}
		slot.SetStr("label", "!"+itoa(p.ancestorLabel))
		p.ancestorLabel++
		slot.SetNum("level", 1)
		slot.SetNum("index", float64(p.ancestorIndex))
		p.ancestorIndex++
		result.SetNode("slot", slot)
		p.ancestry = append(p.ancestry, result)
	case "string", "number", "value", "wildcard", "descendant", "variable", "regex":
		result = expr
	case "operator":
		// the tokens 'and' and 'or' might have been used as a name rather than
		// an operator
		switch expr.Str("value") {
		case "and", "or", "in":
			expr.SetStr("type", "name")
			return processASTDepth(expr, p, depth+1)
		case "?":
			// partial application
			result = expr
		default:
			errn := errorNode("S0201", expr.Position(), expr.Value(), Undefined())
			return nil, nodeToError(errn)
		}
	case "error":
		result = expr
		if expr.Has("lhs") {
			var err error
			result, err = processASTDepth(expr.Child("lhs"), p, depth+1)
			if err != nil {
				return nil, err
			}
		}
	default:
		code := "S0206"
		if expr.id == "(end)" {
			code = "S0207"
		}
		errn := errorNode(code, expr.Position(), expr.Value(), Undefined())
		if p.recoverMode {
			p.errors = append(p.errors, errn)
			errNode := &Node{}
			errNode.SetStr("type", "error")
			errNode.SetNode("error", errn)
			result = errNode
		} else {
			return nil, nodeToError(errn)
		}
	}
	if expr.Bool("keepArray") {
		result.SetBool("keepArray", true)
	}
	return result, nil
}

// tailCallOptimize replaces a lambda's tail call with a thunk, so that
// tail-recursive functions do not grow the stack.
func tailCallOptimize(expr *Node) *Node {
	if expr == nil {
		return expr
	}
	switch expr.Type() {
	case "function":
		if !expr.Has("predicate") {
			thunk := &Node{}
			thunk.SetStr("type", "lambda")
			thunk.SetBool("thunk", true)
			thunk.SetNodes("arguments", nil)
			thunk.SetPosition(expr.Position())
			thunk.SetNode("body", expr)
			return thunk
		}
	case "condition":
		expr.SetNode("then", tailCallOptimize(expr.Child("then")))
		if expr.Has("else") {
			expr.SetNode("else", tailCallOptimize(expr.Child("else")))
		}
	case "block":
		parts := expr.Children("expressions")
		if len(parts) > 0 {
			parts[len(parts)-1] = tailCallOptimize(parts[len(parts)-1])
			expr.SetNodes("expressions", parts)
		}
	}
	return expr
}

// pushAncestry propagates parent references from a child node to its parent.
func pushAncestry(result, value *Node) {
	if value.Has("seekingParent") || value.Type() == "parent" {
		var slots []nodeVal
		if value.Has("seekingParent") {
			slots = append(slots, value.Get("seekingParent").Array()...)
		}
		if value.Type() == "parent" {
			slots = append(slots, nvNodeVal(value.Child("slot")))
		}
		if !result.Has("seekingParent") {
			result.Set("seekingParent", nvArrayVal(slots))
		} else {
			existing := result.Get("seekingParent").Array()
			existing = append(existing, slots...)
			result.Set("seekingParent", nvArrayVal(existing))
		}
	}
}

// seekParent finds the node that a parent reference refers to.
func seekParent(node *Node, slot *Node, p *pratt) *Node {
	switch node.Type() {
	case "name", "wildcard":
		level := slot.Int("level") - 1
		slot.SetNum("level", float64(level))
		if level == 0 {
			if !node.Has("ancestor") {
				node.SetNode("ancestor", slot)
			} else {
				// reuse the existing label
				for _, a := range p.ancestry {
					if a.Child("slot") != nil && a.Child("slot") == slot {
						a.Child("slot").SetStr("label", node.Child("ancestor").Str("label"))
					}
				}
				node.SetNode("ancestor", slot)
			}
			node.SetBool("tuple", true)
		}
	case "parent":
		slot.SetNum("level", float64(slot.Int("level")+1))
	case "block":
		// look in the last expression in the block
		parts := node.Children("expressions")
		if len(parts) > 0 {
			node.SetBool("tuple", true)
			slot = seekParent(parts[len(parts)-1], slot, p)
		}
	case "path":
		// last step in path
		node.SetBool("tuple", true)
		steps := node.Children("steps")
		index := len(steps) - 1
		slot = seekParent(steps[index], slot, p)
		index--
		for slot.Int("level") > 0 && index >= 0 {
			slot = seekParent(steps[index], slot, p)
			index--
		}
	default:
		// error - can't derive ancestor
		panic(&parseError{node: errorNode("S0217", node.Position(), Str(node.Type()), Undefined())})
	}
	return slot
}

// resolveAncestry links the parent references of a path's steps, leaving any
// slot that cannot be resolved on the path for the caller to reject.
func resolveAncestry(path *Node, p *pratt) error {
	steps := path.Children("steps")
	laststep := steps[len(steps)-1]
	var slots []*Node
	if laststep.Has("seekingParent") {
		for _, s := range laststep.Get("seekingParent").Array() {
			slots = append(slots, s.Node())
		}
	}
	if laststep.Type() == "parent" {
		slots = append(slots, laststep.Child("slot"))
	}
	for _, slot := range slots {
		index := len(steps) - 2
		for slot.Int("level") > 0 {
			if index < 0 {
				// the slot cannot be resolved within this path
				if !path.Has("seekingParent") {
					path.SetNodes("seekingParent", []*Node{slot})
				} else {
					existing := append([]*Node{}, path.Children("seekingParent")...)
					path.SetNodes("seekingParent", append(existing, slot))
				}
				break
			}
			// try the previous step
			step := steps[index]
			index--
			// multiple contiguous steps that bind the focus should be skipped
			for index >= 0 && step.Str("focus") != "" && steps[index].Str("focus") != "" {
				step = steps[index]
				index--
			}
			slot = seekParent(step, slot, p)
		}
	}
	return nil
}
