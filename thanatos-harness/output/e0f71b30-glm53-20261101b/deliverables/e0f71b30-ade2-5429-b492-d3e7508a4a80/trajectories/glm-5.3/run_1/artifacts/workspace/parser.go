package jsonata

// This file implements the JSONata expression parser: a top down operator
// precedence (Pratt) parser that produces the syntax tree, followed by a
// post-parse stage that flattens location paths into arrays of steps and
// annotates the tree for the evaluator.

// parserState holds the state of one parse.
type parserState struct {
	lexer   *tokenizer
	node    *Node
	symbols map[string]*symbol
	errors  []*Error
	recover bool

	ancestorLabel int
	ancestorIndex int
	ancestry      []*Node
}

// symbol is a symbol of the grammar: an identifier, a binding power and the
// functions that parse a prefix (nud) or infix (led) use of the symbol.
type symbol struct {
	id  string
	lbp int
	nud func(p *parserState, node *Node) (*Node, *Error)
	led func(p *parserState, node *Node, left *Node) (*Node, *Error)
}

// newNode creates a node for a symbol.
func newNode(s *symbol) *Node {
	return &Node{ID: s.id, lbp: s.lbp}
}

// lookupSymbol returns the symbol registered under id, creating it if needed.
func (p *parserState) lookupSymbol(id string, bp int) *symbol {
	if s, ok := p.symbols[id]; ok {
		if bp >= s.lbp {
			s.lbp = bp
		}
		return s
	}
	s := &symbol{id: id, lbp: bp}
	p.symbols[id] = s
	return s
}

// remainingTokens returns the tokens left in the buffer from the current node
// onwards.
func (p *parserState) remainingTokens() []Token {
	var remaining []Token
	if p.node.ID != "(end)" {
		remaining = append(remaining, Token{Type: p.node.Type, Value: p.node.Value, Position: p.node.Position})
	}
	for {
		tok, err := p.lexer.next(false)
		if err != nil {
			break
		}
		if tok == nil {
			break
		}
		remaining = append(remaining, Token{Type: tok.Type, Value: tok.Value, Position: tok.Position})
	}
	return remaining
}

// handleError records a parse error.  In recovery mode the error is collected
// and an error node is returned for the parser to continue with; otherwise the
// error is thrown.
func (p *parserState) handleError(err *Error) (*Node, *Error) {
	if p.recover {
		err.withRemaining(p.remainingTokens())
		p.errors = append(p.errors, err)
		s := p.symbols["(error)"]
		node := newNode(s)
		node.Error = err
		node.set("error")
		node.Type = "(error)"
		node.set("type")
		p.node = node
		return node, nil
	}
	return nil, err
}

// advance reads the next token, matching it against id when given.
func (p *parserState) advance(id string, infix bool) (*Node, *Error) {
	if id != "" {
		if p.node.ID != id {
			code := "S0202"
			if p.node.ID == "(end)" {
				code = "S0203"
			}
			err := newError(code).
				withPosition(p.node.Position).
				withToken(p.node.Value).
				withValue(id)
			return p.handleError(err)
		}
	}
	tok, err := p.lexer.next(infix)
	if err != nil {
		if p.recover {
			return p.handleError(err)
		}
		return nil, err
	}
	if tok == nil {
		node := newNode(p.symbols["(end)"])
		node.Position = len(p.lexer.units)
		p.node = node
		return node, nil
	}
	value := tok.Value
	tokenType := tok.Type
	var s *symbol
	switch tokenType {
	case "name", "variable":
		s = p.symbols["(name)"]
	case "operator":
		var ok bool
		s, ok = p.symbols[value.(string)]
		if !ok {
			err := newError("S0204").withPosition(tok.Position).withToken(value)
			return p.handleError(err)
		}
	case "string", "number", "value":
		s = p.symbols["(literal)"]
	case "regex":
		tokenType = "regex"
		s = p.symbols["(regex)"]
	default:
		err := newError("S0205").withPosition(tok.Position).withToken(value)
		return p.handleError(err)
	}
	node := newNode(s)
	node.Value = value
	node.set("value")
	node.Type = tokenType
	node.set("type")
	node.Position = tok.Position
	node.set("position")
	p.node = node
	return node, nil
}

// expression parses an expression whose operators bind tighter than rbp.
func (p *parserState) expression(rbp int) (*Node, *Error) {
	t := p.node
	if _, err := p.advance("", true); err != nil {
		return nil, err
	}
	s := p.symbolFor(t)
	left, err := p.applyNud(s, t)
	if err != nil {
		return nil, err
	}
	for rbp < p.node.lbp {
		t = p.node
		if _, err := p.advance("", false); err != nil {
			return nil, err
		}
		ls := p.symbolFor(t)
		if ls.led == nil {
			// the reference implementation has no base led, so a symbol
			// without one cannot appear here; treat it as an unknown symbol
			return nil, newError("S0206").withPosition(t.Position).withToken(t.Value)
		}
		left, err = ls.led(p, t, left)
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

// symbolFor returns the symbol that a node was created from.
func (p *parserState) symbolFor(node *Node) *symbol {
	if s, ok := p.symbols[node.ID]; ok {
		return s
	}
	return &symbol{id: node.ID, lbp: node.lbp}
}

// applyNud applies a symbol's prefix parse rule.  Symbols that do not have one
// cannot be used where an operand is expected.
func (p *parserState) applyNud(s *symbol, node *Node) (*Node, *Error) {
	if s.nud != nil {
		return s.nud(p, node)
	}
	err := newError("S0211").withToken(node.Value)
	if node.has("position") {
		err.withPosition(node.Position)
	}
	if p.recover {
		err.withRemaining(p.remainingTokens())
		err.withType("error")
		p.errors = append(p.errors, err)
		return p.errorObjectNode(err), nil
	}
	return nil, err
}

// errorObjectNode wraps an error as a node, mirroring the reference
// implementation, which returns the error object itself from its base parse
// rule in recovery mode.
func (p *parserState) errorObjectNode(err *Error) *Node {
	return &Node{ID: "(error)", Type: "error", Error: err, rawError: true}
}

// parse compiles source into a syntax tree.  When recover is true, syntax errors
// are collected in the returned errors slice instead of being reported.
func parse(source string, recover bool) (*Node, []*Error, *Error) {
	p := &parserState{
		lexer:   newTokenizer(source),
		symbols: map[string]*symbol{},
		recover: recover,
	}
	p.defineGrammar()

	if _, err := p.advance("", false); err != nil {
		return nil, nil, err
	}
	expr, err := p.expression(0)
	if err != nil {
		return nil, nil, err
	}
	if p.node.ID != "(end)" {
		syntaxErr := newError("S0201").withPosition(p.node.Position).withToken(p.node.Value)
		if _, herr := p.handleError(syntaxErr); herr != nil {
			return nil, nil, herr
		}
	}
	tree, err := p.processAST(expr)
	if err != nil {
		return nil, nil, err
	}

	if tree.Type == "parent" || tree.has("seekingParent") {
		// error - trying to derive ancestor at top level
		err := newError("S0217").withToken(tree.Type)
		if tree.has("position") {
			err.withPosition(tree.Position)
		}
		return nil, nil, err
	}

	return tree, p.errors, nil
}
