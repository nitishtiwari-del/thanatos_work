/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// operators maps each operator to its binding power. The entries for ! and ~
// are not operators: they stop name tokens, as the original implementation
// notes.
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
	"!":   0,
	"~":   0,
}

// escapes maps the escape sequences of a string literal to the characters they
// produce.
var escapes = map[string]string{
	`"`: `"`,
	`\`: `\`,
	"/": "/",
	"b": "\b",
	"f": "\f",
	"n": "\n",
	"r": "\r",
	"t": "\t",
}

// whitespace lists the characters the tokenizer skips.
const whitespace = " \t\n\r\v"

// numberRegex matches a number at the start of a string.
var numberRegex = regexp.MustCompile(`^-?(0|([1-9][0-9]*))(\.[0-9]+)?([Ee][-+]?[0-9]+)?`)

// hexDigits matches the four hexadecimal digits of a \u escape sequence.
var hexDigits = regexp.MustCompile(`^[0-9a-fA-F]+$`)

// isWhitespace reports whether the byte is one of the characters the tokenizer
// skips.
func isWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v'
}

// tokenizer produces one token at a time. A token's position is the position
// after its last character, counted in the code units of the host runtime's
// strings, as the original implementation counts them.
type tokenizer struct {
	source   string
	position int
	// utf16 maps each byte offset of the source to the number of code units
	// that precede it, so that a byte offset can be reported as a position.
	utf16 []int
}

// newTokenizer builds a tokenizer for an expression.
func newTokenizer(source string) *tokenizer {
	utf16 := make([]int, len(source)+1)
	units := 0
	for i, r := range source {
		utf16[i] = units
		units++
		if r > 0xFFFF {
			// a supplementary plane character takes two code units
			units++
		}
	}
	utf16[len(source)] = units
	return &tokenizer{source: source, utf16: utf16}
}

// pos reports the position of a byte offset within the expression.
func (t *tokenizer) pos(byteOffset int) int {
	if byteOffset < 0 {
		return 0
	}
	if byteOffset > len(t.source) {
		byteOffset = len(t.source)
	}
	return t.utf16[byteOffset]
}

// charAt returns the character at the given position, or the empty string past
// the end of the expression. A character is a whole Unicode code point.
func (t *tokenizer) charAt(position int) string {
	if position < 0 || position >= len(t.source) {
		return ""
	}
	r, _ := utf8.DecodeRuneInString(t.source[position:])
	return string(r)
}

// create builds a token at the tokenizer's current position.
func (t *tokenizer) create(typ string, value Value) *Token {
	return &Token{Type: typ, Value: value, Position: t.pos(t.position)}
}

// scanRegex finds the end of the regular expression that starts at the
// tokenizer's position, and compiles it. Slashes within brackets do not end the
// expression, and escaped slashes do not end it either.
func (t *tokenizer) scanRegex() (Value, error) {
	start := t.position
	depth := 0
	for t.position < len(t.source) {
		currentChar := t.charAt(t.position)
		if t.charAt(t.position) == "/" && depth == 0 {
			backslashCount := 0
			for t.charAt(t.position-(backslashCount+1)) == `\` {
				backslashCount++
			}
			if backslashCount%2 == 0 {
				pattern := t.source[start:t.position]
				if pattern == "" {
					return nil, newError("S0301", "position", t.pos(t.position))
				}
				t.position++
				flagStart := t.position
				for {
					c := t.charAt(t.position)
					if c != "i" && c != "m" {
						break
					}
					t.position++
				}
				flags := t.source[flagStart:t.position] + "g"
				re, err := newRegex(pattern, flags)
				if err != nil {
					return nil, newHostError(err)
				}
				return re, nil
			}
		}
		if strings.Contains("([{", currentChar) && t.charAt(t.position-1) != `\` {
			depth++
		}
		if strings.Contains(")]}", currentChar) && t.charAt(t.position-1) != `\` {
			depth--
		}
		t.position++
	}
	return nil, newError("S0302", "position", t.pos(t.position))
}

// next returns the next token, or nil at the end of the expression. A slash
// starts a regular expression unless it follows an infix operator, when prefix
// is true.
func (t *tokenizer) next(prefix bool) (*Token, error) {
	if t.position >= len(t.source) {
		return nil, nil
	}
	for t.position < len(t.source) && isWhitespace(t.source[t.position]) {
		t.position++
	}
	if t.position >= len(t.source) {
		return nil, nil
	}
	currentChar := t.charAt(t.position)
	// comments
	if currentChar == "/" && t.charAt(t.position+1) == "*" {
		commentStart := t.position
		t.position += 2
		for !(t.charAt(t.position) == "*" && t.charAt(t.position+1) == "/") {
			if t.position >= len(t.source) {
				return nil, newError("S0106", "position", t.pos(commentStart))
			}
			t.position++
		}
		t.position += 2
		return t.next(prefix)
	}
	// regular expressions
	if !prefix && currentChar == "/" {
		t.position++
		value, err := t.scanRegex()
		if err != nil {
			return nil, err
		}
		// The original implementation builds the token after scanning, so a
		// regex token's position follows the expression.
		return t.create("regex", value), nil
	}
	// double character operators
	if tok, ok := t.doubleChar(".", "."); ok {
		return tok, nil
	}
	if tok, ok := t.doubleChar(":", "="); ok {
		return tok, nil
	}
	if tok, ok := t.doubleChar("!", "="); ok {
		return tok, nil
	}
	if tok, ok := t.doubleChar(">", "="); ok {
		return tok, nil
	}
	if tok, ok := t.doubleChar("<", "="); ok {
		return tok, nil
	}
	if tok, ok := t.doubleChar("*", "*"); ok {
		return tok, nil
	}
	if tok, ok := t.doubleChar("~", ">"); ok {
		return tok, nil
	}
	if tok, ok := t.doubleChar("?", ":"); ok {
		return tok, nil
	}
	if tok, ok := t.doubleChar("?", "?"); ok {
		return tok, nil
	}
	// single character operators
	if _, ok := operators[currentChar]; ok {
		t.position++
		return t.create("operator", currentChar), nil
	}
	// string literals
	if currentChar == `"` || currentChar == "'" {
		quoteType := currentChar
		t.position++
		var qstr strings.Builder
		var pendingHighSurrogate rune
		for t.position < len(t.source) {
			currentChar = t.charAt(t.position)
			if currentChar == `\` {
				t.position++
				currentChar = t.charAt(t.position)
				if esc, ok := escapes[currentChar]; ok {
					qstr.WriteString(esc)
					pendingHighSurrogate = 0
				} else if currentChar == "u" {
					octets := t.source[t.position+1:]
					if len(octets) > 4 {
						octets = octets[:4]
					}
					if !hexDigits.MatchString(octets) {
						return nil, newError("S0104", "position", t.pos(t.position))
					}
					codepoint, _ := strconv.ParseUint(octets, 16, 32)
					r := rune(codepoint)
					if pendingHighSurrogate != 0 {
						// the escape produced a low surrogate: combine the pair
						if r >= 0xDC00 && r <= 0xDFFF {
							qstr.WriteRune(utf16.DecodeRune(pendingHighSurrogate, r))
							pendingHighSurrogate = 0
							t.position += 4
							t.position++
							continue
						}
					}
					if r >= 0xD800 && r <= 0xDBFF {
						// a high surrogate: wait for the low surrogate that
						// follows it
						pendingHighSurrogate = r
					} else {
						qstr.WriteRune(r)
						pendingHighSurrogate = 0
					}
					t.position += 4
				} else {
					return nil, newError("S0103", "position", t.position, "token", currentChar)
				}
			} else if currentChar == quoteType {
				t.position++
				if pendingHighSurrogate != 0 {
					// an unterminated surrogate pair
					qstr.WriteRune(utf8.RuneError)
				}
				return t.create("string", qstr.String()), nil
			} else {
				qstr.WriteString(currentChar)
				pendingHighSurrogate = 0
			}
			t.position += len(currentChar)
		}
		return nil, newError("S0101", "position", t.pos(t.position))
	}
	// numbers
	if match := numberRegex.FindString(t.source[t.position:]); match != "" {
		num, err := strconv.ParseFloat(match, 64)
		if err == nil && !math.IsInf(num, 0) {
			t.position += len(match)
			return t.create("number", num), nil
		}
		return nil, newError("S0102", "position", t.position, "token", match)
	}
	// quoted names
	var name string
	if currentChar == "`" {
		t.position++
		end := strings.IndexByte(t.source[t.position:], '`')
		if end != -1 {
			name = t.source[t.position : t.position+end]
			t.position += end + 1
			return t.create("name", name), nil
		}
		t.position = len(t.source)
		return nil, newError("S0105", "position", t.pos(t.position))
	}
	// names, variables and keywords
	i := t.position
	for {
		if i == len(t.source) || isWhitespace(t.source[i]) || hasOperatorChar(t.charAt(i)) {
			return t.nameToken(i), nil
		}
		i++
	}
}

// doubleChar consumes a two character operator, reporting whether it did.
func (t *tokenizer) doubleChar(first, second string) (*Token, bool) {
	if t.charAt(t.position) != first || t.charAt(t.position+1) != second {
		return nil, false
	}
	t.position += 2
	return t.create("operator", first+second), true
}

// hasOperatorChar reports whether the single character is an operator.
func hasOperatorChar(c string) bool {
	_, ok := operators[c]
	return ok
}

// nameToken builds the name, variable or keyword token that ends at the given
// position.
func (t *tokenizer) nameToken(i int) *Token {
	if t.charAt(t.position) == "$" {
		name := t.source[t.position+1 : i]
		t.position = i
		return t.create("variable", name)
	}
	name := t.source[t.position:i]
	t.position = i
	switch name {
	case "or", "in", "and":
		return t.create("operator", name)
	case "true":
		return t.create("value", true)
	case "false":
		return t.create("value", false)
	case "null":
		return t.create("value", nil)
	}
	if t.position == len(t.source) && name == "" {
		// whitespace at the end of the input
		return nil
	}
	return t.create("name", name)
}

// symbol is an entry of the parser's symbol table: a token identifier, the
// binding power at which it binds as an infix operator, and the functions that
// build a node from it as a unary (nud) or infix (led) operator.
type symbol struct {
	id  string
	lbp int
	nud func(p *parser, n *Node) (*Node, error)
	led func(p *parser, n *Node, left *Node) (*Node, error)
}

// parser parses an expression. It implements Vaughan Pratt's top down operator
// precedence algorithm, as the original implementation does.
type parser struct {
	source        string
	recover       bool
	tokens        *tokenizer
	node          *Node
	symbolTable   map[string]*symbol
	errors        []*Error
	ancestorLabel int
	ancestorIndex int
	ancestry      []*Node
	depth         int
}

// parse parses an expression into a syntax tree. When recover is true, syntax
// errors are collected in the tree's Errors member rather than reported.
func parse(source string, recover bool) (*Node, error) {
	p := &parser{
		source:      source,
		recover:     recover,
		tokens:      newTokenizer(source),
		symbolTable: map[string]*symbol{},
	}
	p.setup()
	if _, err := p.advance("", false); err != nil {
		return nil, err
	}
	expr, err := p.expression(0)
	if err != nil {
		return nil, err
	}
	if p.node.ID != "(end)" {
		err := newError("S0201", "position", p.node.Position, "token", p.node.Value)
		if _, err2 := p.handleError(err); err2 != nil {
			return nil, err2
		}
	}
	result, err := p.processAST(expr)
	if err != nil {
		return nil, err
	}
	if result.Type == "parent" || result.hasMember("seekingParent") {
		// an ancestor cannot be derived at the top level
		err := newError("S0217", "token", result.Type)
		if result.hasMember("position") {
			err.set("position", result.Position)
		}
		return nil, err
	}
	if len(p.errors) > 0 {
		result.Errors = p.errors
		result.record("errors")
	}
	return result, nil
}

// symbol returns the symbol table entry for id, creating it if it does not
// exist, and raising its binding power to bp if bp is greater.
func (p *parser) symbol(id string, bp int) *symbol {
	s, ok := p.symbolTable[id]
	if ok {
		if bp >= s.lbp {
			s.lbp = bp
		}
		return s
	}
	s = &symbol{id: id, lbp: bp, nud: p.baseNud}
	p.symbolTable[id] = s
	return s
}

// terminal registers a symbol that can only appear as an operand.
func (p *parser) terminal(id string) {
	s := p.symbol(id, 0)
	s.nud = func(p *parser, n *Node) (*Node, error) {
		return n, nil
	}
}

// infix registers a left-associative infix operator.
func (p *parser) infix(id string, bp int, led func(p *parser, n *Node, left *Node) (*Node, error)) {
	if bp == 0 {
		bp = operators[id]
	}
	s := p.symbol(id, bp)
	if led == nil {
		led = func(p *parser, n *Node, left *Node) (*Node, error) {
			n.LHS = left
			n.record("lhs")
			rhs, err := p.expression(bp)
			if err != nil {
				return nil, err
			}
			n.RHS = rhs
			n.record("rhs")
			n.Type = "binary"
			n.record("type")
			return n, nil
		}
	}
	s.led = led
}

// infixr registers a right-associative infix operator.
func (p *parser) infixr(id string, bp int, led func(p *parser, n *Node, left *Node) (*Node, error)) {
	s := p.symbol(id, bp)
	s.led = led
}

// prefix registers a unary operator.
func (p *parser) prefix(id string, nud func(p *parser, n *Node) (*Node, error)) {
	s := p.symbol(id, 0)
	if nud == nil {
		nud = func(p *parser, n *Node) (*Node, error) {
			expr, err := p.expression(70)
			if err != nil {
				return nil, err
			}
			n.Expression = expr
			n.record("expression")
			n.Type = "unary"
			n.record("type")
			return n, nil
		}
	}
	s.nud = nud
}

// baseNud reports the error raised when a symbol is used where an operand is
// expected.
func (p *parser) baseNud(p2 *parser, n *Node) (*Node, error) {
	// a node that stands in for a symbol has no position of its own, so the
	// error it raises has none either
	var members []any
	members = append(members, "token", n.Value)
	if n.hasMember("position") {
		members = append(members, "position", n.Position)
	}
	err := newError("S0211", members...)
	if p2.recover {
		err.setRemaining(p2.remainingTokens())
		err.set("type", "error")
		p2.errors = append(p2.errors, err)
		return errorObjectNode(err), nil
	}
	return nil, err
}

// errorObjectNode builds the node that stands in for an error object. The
// original implementation returns the error object itself as a node, so the
// node's members are the error's members.
func errorObjectNode(err *Error) *Node {
	err.owner = &Node{Type: "error", Err: err, errObject: true}
	return err.owner
}

// errorNode builds a node that carries an error.
func errorNode(err *Error) *Node {
	n := &Node{Type: "error", Err: err}
	n.order = append(n.order, "type", "error")
	return n
}

// remainingTokens returns the current token together with all of the tokens that
// follow it. It consumes the rest of the input, as the original implementation
// does.
func (p *parser) remainingTokens() []Token {
	var remaining []Token
	if p.node != nil && p.node.ID != "(end)" {
		// the nodes the parser recovers with carry no position of their own
		tok := Token{Type: p.node.Type, Value: p.node.Value, Position: p.node.Position, HasPosition: p.node.hasMember("position")}
		remaining = append(remaining, tok)
	}
	for {
		tok, err := p.tokens.next(false)
		if err != nil || tok == nil {
			break
		}
		tok.HasPosition = true
		remaining = append(remaining, *tok)
	}
	return remaining
}

// handleError records an error. In recovery mode the error is collected and
// parsing continues with an error node; otherwise the error is reported.
func (p *parser) handleError(err *Error) (*Node, error) {
	if p.recover {
		err.setRemaining(p.remainingTokens())
		p.errors = append(p.errors, err)
		sym := p.symbolTable["(error)"]
		node := &Node{ID: sym.id, Value: sym.id, Type: "(error)", Err: err, sym: sym}
		node.order = append(node.order, "error", "type")
		p.node = node
		return node, nil
	}
	return nil, err
}

// advance reads the next token, checking that the current token matches id when
// id is given.
func (p *parser) advance(id string, infix bool) (*Node, error) {
	if id != "" && p.node.ID != id {
		code := "S0202"
		if p.node.ID == "(end)" {
			code = "S0203"
		}
		// the node the parser recovers with has no position of its own, so the
		// error it raises has none either
		var members []any
		if p.node.hasMember("position") {
			members = append(members, "position", p.node.Position)
		}
		members = append(members, "token", p.node.Value, "value", id)
		err := newError(code, members...)
		return p.handleError(err)
	}
	tok, err := p.tokens.next(infix)
	if err != nil {
		return nil, err
	}
	if tok == nil {
		sym := p.symbolTable["(end)"]
		node := &Node{ID: sym.id, Value: sym.id, Position: p.tokens.pos(len(p.source)), sym: sym}
		node.order = append(node.order, "position")
		p.node = node
		return p.node, nil
	}
	var sym *symbol
	nodeType := tok.Type
	switch tok.Type {
	case "name", "variable":
		sym = p.symbolTable["(name)"]
	case "operator":
		op, ok := tok.Value.(string)
		if !ok {
			return p.handleError(newError("S0205", "position", tok.Position, "token", tok.Value))
		}
		sym, ok = p.symbolTable[op]
		if !ok {
			return p.handleError(newError("S0204", "position", tok.Position, "token", tok.Value))
		}
	case "string", "number", "value":
		sym = p.symbolTable["(literal)"]
	case "regex":
		nodeType = "regex"
		sym = p.symbolTable["(regex)"]
	default:
		return p.handleError(newError("S0205", "position", tok.Position, "token", tok.Value))
	}
	p.node = &Node{ID: sym.id, Value: tok.Value, Type: nodeType, Position: tok.Position, sym: sym}
	p.node.order = append(p.node.order, "value", "type", "position")
	return p.node, nil
}

// expression parses an expression whose operators bind tighter than rbp.
func (p *parser) expression(rbp int) (*Node, error) {
	t := p.node
	if _, err := p.advance("", true); err != nil {
		return nil, err
	}
	left, err := t.sym.nud(p, t)
	if err != nil {
		return nil, err
	}
	for rbp < p.node.sym.lbp {
		t = p.node
		if _, err := p.advance("", false); err != nil {
			return nil, err
		}
		if t.sym.led == nil {
			return nil, newError("S0201", "position", t.Position, "token", t.Value)
		}
		left, err = t.sym.led(p, t, left)
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

// setup registers the expression's symbols.
func (p *parser) setup() {
	p.terminal("(end)")
	p.terminal("(name)")
	p.terminal("(literal)")
	p.terminal("(regex)")
	p.symbol(":", 0)
	p.symbol(";", 0)
	p.symbol(",", 0)
	p.symbol(")", 0)
	p.symbol("]", 0)
	p.symbol("}", 0)
	p.symbol("..", 0)
	for _, id := range []string{".", "+", "-", "*", "/", "%", "=", "<", ">", "!=", "<=", ">=", "&", "and", "or", "in"} {
		p.infix(id, 0, nil)
	}
	p.terminal("and")
	p.terminal("or")
	p.terminal("in")
	p.prefix("-", nil)
	p.infix("~>", 0, nil)

	// coalescing operator
	p.infix("??", operators["??"], func(p *parser, n *Node, left *Node) (*Node, error) {
		n.Type = "condition"
		n.record("type")
		condition := &Node{Type: "function", Value: "("}
		condition.order = append(condition.order, "type", "value")
		condition.Procedure = &Node{Type: "variable", Value: "exists"}
		condition.Procedure.order = append(condition.Procedure.order, "type", "value")
		condition.Arguments = []*Node{cloneNode(left)}
		condition.record("arguments")
		n.Condition = condition
		n.record("condition")
		n.Then = left
		n.record("then")
		els, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.Else = els
		n.record("else")
		return n, nil
	})

	// the error symbol, with which recovery mode continues parsing
	p.infixr("(error)", 10, func(p *parser, n *Node, left *Node) (*Node, error) {
		// a node can end up as its own left side when an error node is
		// returned where an expression was expected; the original
		// implementation then recurses for ever when it processes the tree, so
		// it is best left alone
		if left != nil && left != n {
			n.LHS = left
			n.record("lhs")
		}
		n.Err = p.node.Err
		n.record("error")
		n.Remaining = p.remainingTokens()
		n.record("remaining")
		n.Type = "error"
		n.record("type")
		return n, nil
	})

	p.prefix("*", func(p *parser, n *Node) (*Node, error) {
		n.Type = "wildcard"
		n.record("type")
		return n, nil
	})
	p.prefix("**", func(p *parser, n *Node) (*Node, error) {
		n.Type = "descendant"
		n.record("type")
		return n, nil
	})
	p.prefix("%", func(p *parser, n *Node) (*Node, error) {
		n.Type = "parent"
		n.record("type")
		return n, nil
	})

	// function invocation
	p.infix("(", operators["("], func(p *parser, n *Node, left *Node) (*Node, error) {
		n.Procedure = left
		n.record("procedure")
		n.Type = "function"
		n.record("type")
		n.Arguments = nil
		if p.node.ID != ")" {
			for {
				if p.node.Type == "operator" && p.node.ID == "?" {
					// partial function application
					n.Type = "partial"
					n.record("type")
					n.Arguments = append(n.Arguments, p.node)
					if _, err := p.advance("?", false); err != nil {
						return nil, err
					}
				} else {
					arg, err := p.expression(0)
					if err != nil {
						return nil, err
					}
					n.Arguments = append(n.Arguments, arg)
				}
				if p.node.ID != "," {
					break
				}
				if _, err := p.advance(",", false); err != nil {
					return nil, err
				}
			}
		}
		n.record("arguments")
		if _, err := p.advance(")", true); err != nil {
			return nil, err
		}
		// a function definition (lambda) if the name is 'function' or λ
		if left.Type == "name" && (left.Value == "function" || left.Value == "λ") {
			for index, arg := range n.Arguments {
				if arg.Type != "variable" {
					err := newError("S0208", "position", arg.Position, "token", arg.Value, "value", float64(index+1))
					// in recovery mode the error is recorded and the remaining
					// arguments are checked too, as the original implementation does
					// in its forEach; otherwise the error is reported
					if _, err2 := p.handleError(err); err2 != nil {
						return nil, err2
					}
				}
			}
			n.Type = "lambda"
			n.record("type")
			if p.node.ID == "<" {
				// parse the function signature
				sigPos := p.node.Position
				depth := 1
				sig := "<"
				for depth > 0 && p.node.ID != "{" && p.node.ID != "(end)" {
					tok, err := p.advance("", false)
					if err != nil {
						return nil, err
					}
					if tok.ID == ">" {
						depth--
					} else if tok.ID == "<" {
						depth++
					}
					sig += jsToString(tok.Value)
				}
				if _, err := p.advance(">", false); err != nil {
					return nil, err
				}
				signature, err := parseSignature(sig)
				if err != nil {
					if serr, ok := err.(*Error); ok && serr.Offset != nil {
						serr.setPosition(sigPos + *serr.Offset)
					}
					return p.handleError(err.(*Error))
				}
				n.Signature = signature
				n.record("signature")
			}
			if _, err := p.advance("{", false); err != nil {
				return nil, err
			}
			body, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			n.Body = body
			n.record("body")
			if _, err := p.advance("}", false); err != nil {
				return nil, err
			}
		}
		return n, nil
	})

	// parenthesis - block expression
	p.prefix("(", func(p *parser, n *Node) (*Node, error) {
		var expressions []*Node
		for p.node.ID != ")" {
			expr, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			expressions = append(expressions, expr)
			if p.node.ID != ";" {
				break
			}
			if _, err := p.advance(";", false); err != nil {
				return nil, err
			}
		}
		if _, err := p.advance(")", true); err != nil {
			return nil, err
		}
		n.Type = "block"
		n.record("type")
		n.Expressions = expressions
		n.record("expressions")
		return n, nil
	})

	// array constructor
	p.prefix("[", func(p *parser, n *Node) (*Node, error) {
		var items []*Node
		if p.node.ID != "]" {
			for {
				item, err := p.expression(0)
				if err != nil {
					return nil, err
				}
				if p.node.ID == ".." {
					// range operator
					rangeNode := &Node{Type: "binary", Value: "..", Position: p.node.Position, LHS: item}
					rangeNode.order = append(rangeNode.order, "type", "value", "position", "lhs")
					if _, err := p.advance("..", false); err != nil {
						return nil, err
					}
					rhs, err := p.expression(0)
					if err != nil {
						return nil, err
					}
					rangeNode.RHS = rhs
					rangeNode.record("rhs")
					item = rangeNode
				}
				items = append(items, item)
				if p.node.ID != "," {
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
		n.Expressions = items
		n.record("expressions")
		n.Type = "unary"
		n.record("type")
		return n, nil
	})

	// filter - predicate or array index
	p.infix("[", operators["["], func(p *parser, n *Node, left *Node) (*Node, error) {
		if p.node.ID == "]" {
			// an empty predicate keeps singleton arrays in the output
			step := left
			for step != nil && step.Type == "binary" && step.Value == "[" {
				step = step.LHS
			}
			if step != nil {
				step.KeepArray = true
				step.record("keepArray")
			}
			if _, err := p.advance("]", false); err != nil {
				return nil, err
			}
			return left, nil
		}
		n.LHS = left
		n.record("lhs")
		rhs, err := p.expression(operators["]"])
		if err != nil {
			return nil, err
		}
		n.RHS = rhs
		n.record("rhs")
		n.Type = "binary"
		n.record("type")
		if _, err := p.advance("]", true); err != nil {
			return nil, err
		}
		return n, nil
	})

	// order-by
	p.infix("^", operators["^"], func(p *parser, n *Node, left *Node) (*Node, error) {
		if _, err := p.advance("(", false); err != nil {
			return nil, err
		}
		var terms []Term
		for {
			term := Term{}
			if p.node.ID == "<" {
				if _, err := p.advance("<", false); err != nil {
					return nil, err
				}
			} else if p.node.ID == ">" {
				term.Descending = true
				if _, err := p.advance(">", false); err != nil {
					return nil, err
				}
			}
			expr, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			term.Expression = expr
			terms = append(terms, term)
			if p.node.ID != "," {
				break
			}
			if _, err := p.advance(",", false); err != nil {
				return nil, err
			}
		}
		if _, err := p.advance(")", false); err != nil {
			return nil, err
		}
		n.LHS = left
		n.record("lhs")
		n.Terms = terms
		n.record("rhs")
		n.Type = "binary"
		n.record("type")
		return n, nil
	})

	// object constructor and object grouping
	objectParser := func(p *parser, n *Node, left *Node) (*Node, error) {
		var pairs []Pair
		if p.node.ID != "}" {
			for {
				key, err := p.expression(0)
				if err != nil {
					return nil, err
				}
				if _, err := p.advance(":", false); err != nil {
					return nil, err
				}
				value, err := p.expression(0)
				if err != nil {
					return nil, err
				}
				pairs = append(pairs, Pair{Name: key, Value: value})
				if p.node.ID != "," {
					break
				}
				if _, err := p.advance(",", false); err != nil {
					return nil, err
				}
			}
		}
		if _, err := p.advance("}", true); err != nil {
			return nil, err
		}
		if left == nil {
			// unary prefix form
			n.LHSPairs = pairs
			n.record("lhs")
			n.Type = "unary"
			n.record("type")
		} else {
			// binary infix form
			n.LHS = left
			n.record("lhs")
			n.RHSPairs = pairs
			n.record("rhs")
			n.Type = "binary"
			n.record("type")
		}
		return n, nil
	}

	p.prefix("{", func(p *parser, n *Node) (*Node, error) {
		return objectParser(p, n, nil)
	})
	p.infix("{", operators["{"], objectParser)

	// bind variable
	p.infixr(":=", operators[":="], func(p *parser, n *Node, left *Node) (*Node, error) {
		if left.Type != "variable" {
			return p.handleError(newError("S0212", "position", left.Position, "token", left.Value))
		}
		n.LHS = left
		n.record("lhs")
		rhs, err := p.expression(operators[":="] - 1)
		if err != nil {
			return nil, err
		}
		n.RHS = rhs
		n.record("rhs")
		n.Type = "binary"
		n.record("type")
		return n, nil
	})

	// focus variable bind
	p.infix("@", operators["@"], func(p *parser, n *Node, left *Node) (*Node, error) {
		n.LHS = left
		n.record("lhs")
		rhs, err := p.expression(operators["@"])
		if err != nil {
			return nil, err
		}
		n.RHS = rhs
		n.record("rhs")
		if rhs.Type != "variable" {
			return p.handleError(newError("S0214", "position", rhs.Position, "token", "@"))
		}
		n.Type = "binary"
		n.record("type")
		return n, nil
	})

	// index (position) variable bind
	p.infix("#", operators["#"], func(p *parser, n *Node, left *Node) (*Node, error) {
		n.LHS = left
		n.record("lhs")
		rhs, err := p.expression(operators["#"])
		if err != nil {
			return nil, err
		}
		n.RHS = rhs
		n.record("rhs")
		if rhs.Type != "variable" {
			return p.handleError(newError("S0214", "position", rhs.Position, "token", "#"))
		}
		n.Type = "binary"
		n.record("type")
		return n, nil
	})

	// if/then/else ternary operator
	p.infix("?", operators["?"], func(p *parser, n *Node, left *Node) (*Node, error) {
		n.Type = "condition"
		n.record("type")
		n.Condition = left
		n.record("condition")
		then, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.Then = then
		n.record("then")
		if p.node.ID == ":" {
			if _, err := p.advance(":", false); err != nil {
				return nil, err
			}
			els, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			n.Else = els
			n.record("else")
		}
		return n, nil
	})

	// elvis/default operator
	p.infix("?:", operators["?:"], func(p *parser, n *Node, left *Node) (*Node, error) {
		n.Type = "condition"
		n.record("type")
		// Deep-clone `left` so that the condition and then branches have
		// independent nodes: sharing the same node would let post-parse
		// processing mutate it twice.
		n.Condition = cloneNode(left)
		n.record("condition")
		n.Then = left
		n.record("then")
		els, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.Else = els
		n.record("else")
		return n, nil
	})

	// object transformer
	p.prefix("|", func(p *parser, n *Node) (*Node, error) {
		n.Type = "transform"
		n.record("type")
		pattern, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.Pattern = pattern
		n.record("pattern")
		if _, err := p.advance("|", false); err != nil {
			return nil, err
		}
		update, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		n.Update = update
		n.record("update")
		if p.node.ID == "," {
			if _, err := p.advance(",", false); err != nil {
				return nil, err
			}
			del, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			n.Delete = del
			n.record("delete")
		}
		if _, err := p.advance("|", false); err != nil {
			return nil, err
		}
		return n, nil
	})
}
