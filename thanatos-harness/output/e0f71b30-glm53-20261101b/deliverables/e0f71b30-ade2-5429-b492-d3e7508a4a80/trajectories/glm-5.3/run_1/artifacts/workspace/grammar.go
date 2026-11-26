package jsonata

// This file registers the grammar: the operator symbols with their binding
// powers, and the prefix (nud) and infix (led) parse rules for each of them.

// symbol registers a symbol with the given binding power, or no binding power
// at all when bp is omitted.
func (p *parserState) symbol(id string, bp ...int) *symbol {
	bindingPower := 0
	if len(bp) > 0 {
		bindingPower = bp[0]
	}
	return p.lookupSymbol(id, bindingPower)
}

// terminal registers a symbol that can only appear where an operand is
// expected.
func (p *parserState) terminal(id string) {
	s := p.symbol(id, 0)
	s.nud = func(pp *parserState, node *Node) (*Node, *Error) {
		return node, nil
	}
}

// infix registers a left associative binary operator.
func (p *parserState) infix(id string, bp int, led func(*parserState, *Node, *Node) (*Node, *Error)) {
	bindingPower := bp
	if bindingPower == 0 {
		bindingPower = operators[id]
	}
	s := p.symbol(id, bindingPower)
	if led == nil {
		led = func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
			node.LHS = left
			node.set("lhs")
			rhs, err := pp.expression(bindingPower)
			if err != nil {
				return nil, err
			}
			node.RHS = rhs
			node.set("rhs")
			node.Type = "binary"
			node.set("type")
			return node, nil
		}
	}
	s.led = led
}

// infixr registers a right associative binary operator.
func (p *parserState) infixr(id string, bp int, led func(*parserState, *Node, *Node) (*Node, *Error)) {
	s := p.symbol(id, bp)
	s.led = led
}

// prefix registers a prefix (unary) operator.
func (p *parserState) prefix(id string, nud func(*parserState, *Node) (*Node, *Error)) {
	s := p.symbol(id, 0)
	if nud == nil {
		nud = func(pp *parserState, node *Node) (*Node, *Error) {
			expr, err := pp.expression(70)
			if err != nil {
				return nil, err
			}
			node.ExpressionNode = expr
			node.set("expression")
			node.Type = "unary"
			node.set("type")
			return node, nil
		}
	}
	s.nud = nud
}

// defineGrammar registers the symbols of the JSONata grammar.
func (p *parserState) defineGrammar() {
	p.terminal("(end)")
	p.terminal("(name)")
	p.terminal("(literal)")
	p.terminal("(regex)")
	p.symbol(":")
	p.symbol(";")
	p.symbol(",")
	p.symbol(")")
	p.symbol("]")
	p.symbol("}")
	p.symbol("..") // range operator

	p.infix(".", 0, nil)   // map operator
	p.infix("+", 0, nil)   // numeric addition
	p.infix("-", 0, nil)   // numeric subtraction
	p.infix("*", 0, nil)   // numeric multiplication
	p.infix("/", 0, nil)   // numeric division
	p.infix("%", 0, nil)   // numeric modulus
	p.infix("=", 0, nil)   // equality
	p.infix("<", 0, nil)   // less than
	p.infix(">", 0, nil)   // greater than
	p.infix("!=", 0, nil)  // not equal to
	p.infix("<=", 0, nil)  // less than or equal
	p.infix(">=", 0, nil)  // greater than or equal
	p.infix("&", 0, nil)   // string concatenation
	p.infix("and", 0, nil) // Boolean AND
	p.infix("or", 0, nil)  // Boolean OR
	p.infix("in", 0, nil)  // is member of array
	// the keywords can also be used as terminals (field names)
	p.terminal("and")
	p.terminal("or")
	p.terminal("in")
	p.prefix("-", nil)    // unary numeric negation
	p.infix("~>", 0, nil) // function application

	// coalescing operator
	p.infix("??", operators["??"], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		node.Type = "condition"
		node.set("type")
		condition := &Node{Type: "function"}
		condition.set("type")
		condition.Value = "("
		condition.set("value")
		condition.Procedure = &Node{Type: "variable", Value: "exists"}
		condition.Procedure.set("type")
		condition.Procedure.set("value")
		condition.set("procedure")
		condition.Arguments = []*Node{cloneNode(left)}
		condition.set("arguments")
		node.Condition = condition
		node.set("condition")
		node.Then = left
		node.set("then")
		els, err := pp.expression(0)
		if err != nil {
			return nil, err
		}
		node.Else = els
		node.set("else")
		return node, nil
	})

	p.infixr("(error)", 10, func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		node.LHS = left
		node.set("lhs")
		node.Error = pp.node.Error
		node.set("error")
		node.Remaining = pp.remainingTokens()
		node.set("remaining")
		node.Type = "error"
		node.set("type")
		return node, nil
	})

	// field wildcard (single level)
	p.prefix("*", func(pp *parserState, node *Node) (*Node, *Error) {
		node.Type = "wildcard"
		node.set("type")
		return node, nil
	})

	// descendant wildcard (multi level)
	p.prefix("**", func(pp *parserState, node *Node) (*Node, *Error) {
		node.Type = "descendant"
		node.set("type")
		return node, nil
	})

	// parent operator
	p.prefix("%", func(pp *parserState, node *Node) (*Node, *Error) {
		node.Type = "parent"
		node.set("type")
		return node, nil
	})

	// function invocation
	p.infix("(", operators["("], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		node.Procedure = left
		node.set("procedure")
		node.Type = "function"
		node.set("type")
		node.Arguments = []*Node{}
		node.set("arguments")
		if pp.node.ID != ")" {
			for {
				if pp.node.Type == "operator" && pp.node.ID == "?" {
					// partial function application
					node.Type = "partial"
					node.Arguments = append(node.Arguments, pp.node)
					if _, err := pp.advance("?", false); err != nil {
						return nil, err
					}
				} else {
					arg, err := pp.expression(0)
					if err != nil {
						return nil, err
					}
					node.Arguments = append(node.Arguments, arg)
				}
				if pp.node.ID != "," {
					break
				}
				if _, err := pp.advance(",", false); err != nil {
					return nil, err
				}
			}
		}
		if _, err := pp.advance(")", true); err != nil {
			return nil, err
		}
		// if the name of the function is 'function' or λ, this is a lambda
		if left.Type == "name" && (left.Value == "function" || left.Value == "λ") {
			// all of the arguments must be VARIABLE tokens
			for index, arg := range node.Arguments {
				if arg.Type != "variable" {
					err := newError("S0208").
						withPosition(arg.Position).
						withToken(arg.Value).
						withValue(float64(index + 1))
					return pp.handleError(err)
				}
			}
			node.Type = "lambda"
			node.set("type")
			// a '<' introduces the function signature
			if pp.node.ID == "<" {
				sigPos := pp.node.Position
				depth := 1
				sig := "<"
				for depth > 0 && pp.node.ID != "{" && pp.node.ID != "(end)" {
					tok, err := pp.advance("", false)
					if err != nil {
						return nil, err
					}
					if tok.ID == ">" {
						depth--
					} else if tok.ID == "<" {
						depth++
					}
					sig += tokenText(tok)
				}
				if _, err := pp.advance(">", false); err != nil {
					return nil, err
				}
				signature, serr := parseSignature(sig)
				if serr != nil {
					serr.withPosition(sigPos + serr.offset)
					return pp.handleError(serr)
				}
				node.Signature = signature
				node.set("signature")
			}
			// parse the function body
			if _, err := pp.advance("{", false); err != nil {
				return nil, err
			}
			body, err := pp.expression(0)
			if err != nil {
				return nil, err
			}
			node.Body = body
			node.set("body")
			if _, err := pp.advance("}", false); err != nil {
				return nil, err
			}
		}
		return node, nil
	})

	// parenthesis - block expression
	p.prefix("(", func(pp *parserState, node *Node) (*Node, *Error) {
		var expressions []*Node
		for pp.node.ID != ")" {
			expr, err := pp.expression(0)
			if err != nil {
				return nil, err
			}
			expressions = append(expressions, expr)
			if pp.node.ID != ";" {
				break
			}
			if _, err := pp.advance(";", false); err != nil {
				return nil, err
			}
		}
		if _, err := pp.advance(")", true); err != nil {
			return nil, err
		}
		node.Type = "block"
		node.set("type")
		node.Expressions = expressions
		node.set("expressions")
		return node, nil
	})

	// array constructor
	p.prefix("[", func(pp *parserState, node *Node) (*Node, *Error) {
		var items []*Node
		if pp.node.ID != "]" {
			for {
				item, err := pp.expression(0)
				if err != nil {
					return nil, err
				}
				if pp.node.ID == ".." {
					// range operator
					rangeNode := &Node{Type: "binary", Value: "..", Position: pp.node.Position}
					rangeNode.set("type")
					rangeNode.set("value")
					rangeNode.set("position")
					rangeNode.LHS = item
					rangeNode.set("lhs")
					if _, err := pp.advance("..", false); err != nil {
						return nil, err
					}
					rhs, err := pp.expression(0)
					if err != nil {
						return nil, err
					}
					rangeNode.RHS = rhs
					rangeNode.set("rhs")
					item = rangeNode
				}
				items = append(items, item)
				if pp.node.ID != "," {
					break
				}
				if _, err := pp.advance(",", false); err != nil {
					return nil, err
				}
			}
		}
		if _, err := pp.advance("]", true); err != nil {
			return nil, err
		}
		node.Expressions = items
		node.set("expressions")
		node.Type = "unary"
		node.set("type")
		return node, nil
	})

	// filter - predicate or array index
	p.infix("[", operators["["], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		if pp.node.ID == "]" {
			// an empty predicate keeps singleton arrays in the output
			step := left
			for step != nil && step.Type == "binary" && step.Value == "[" {
				step = step.LHS
			}
			if step != nil {
				step.KeepArray = true
				step.set("keepArray")
			}
			if _, err := pp.advance("]", false); err != nil {
				return nil, err
			}
			return left, nil
		}
		node.LHS = left
		node.set("lhs")
		rhs, err := pp.expression(operators["]"])
		if err != nil {
			return nil, err
		}
		node.RHS = rhs
		node.set("rhs")
		node.Type = "binary"
		node.set("type")
		if _, err := pp.advance("]", true); err != nil {
			return nil, err
		}
		return node, nil
	})

	// order-by
	p.infix("^", operators["^"], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		if _, err := pp.advance("(", false); err != nil {
			return nil, err
		}
		var terms []SortTerm
		for {
			term := SortTerm{}
			if pp.node.ID == "<" {
				// ascending sort
				if _, err := pp.advance("<", false); err != nil {
					return nil, err
				}
			} else if pp.node.ID == ">" {
				// descending sort
				term.Descending = true
				if _, err := pp.advance(">", false); err != nil {
					return nil, err
				}
			}
			expr, err := pp.expression(0)
			if err != nil {
				return nil, err
			}
			term.Expression = expr
			terms = append(terms, term)
			if pp.node.ID != "," {
				break
			}
			if _, err := pp.advance(",", false); err != nil {
				return nil, err
			}
		}
		if _, err := pp.advance(")", false); err != nil {
			return nil, err
		}
		node.LHS = left
		node.set("lhs")
		node.Terms = terms
		node.set("rhs")
		node.Type = "binary"
		node.set("type")
		return node, nil
	})

	// object constructor (prefix form) and object grouping (infix form)
	prefixObject := func(pp *parserState, node *Node) (*Node, *Error) {
		return p.objectParser(pp, node, nil)
	}
	infixObject := func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		return p.objectParser(pp, node, left)
	}
	p.prefix("{", prefixObject)
	p.infix("{", operators["{"], infixObject)

	// bind variable
	p.infixr(":=", operators[":="], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		if left.Type != "variable" {
			return pp.handleError(newError("S0212").withPosition(left.Position).withToken(left.Value))
		}
		node.LHS = left
		node.set("lhs")
		rhs, err := pp.expression(operators[":="] - 1) // right associative
		if err != nil {
			return nil, err
		}
		node.RHS = rhs
		node.set("rhs")
		node.Type = "binary"
		node.set("type")
		return node, nil
	})

	// focus variable bind
	p.infix("@", operators["@"], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		node.LHS = left
		node.set("lhs")
		rhs, err := pp.expression(operators["@"])
		if err != nil {
			return nil, err
		}
		node.RHS = rhs
		node.set("rhs")
		if rhs.Type != "variable" {
			return pp.handleError(newError("S0214").withPosition(rhs.Position).withToken("@"))
		}
		node.Type = "binary"
		node.set("type")
		return node, nil
	})

	// index (position) variable bind
	p.infix("#", operators["#"], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		node.LHS = left
		node.set("lhs")
		rhs, err := pp.expression(operators["#"])
		if err != nil {
			return nil, err
		}
		node.RHS = rhs
		node.set("rhs")
		if rhs.Type != "variable" {
			return pp.handleError(newError("S0214").withPosition(rhs.Position).withToken("#"))
		}
		node.Type = "binary"
		node.set("type")
		return node, nil
	})

	// if/then/else ternary operator
	p.infix("?", operators["?"], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		node.Type = "condition"
		node.set("type")
		node.Condition = left
		node.set("condition")
		then, err := pp.expression(0)
		if err != nil {
			return nil, err
		}
		node.Then = then
		node.set("then")
		if pp.node.ID == ":" {
			if _, err := pp.advance(":", false); err != nil {
				return nil, err
			}
			els, err := pp.expression(0)
			if err != nil {
				return nil, err
			}
			node.Else = els
			node.set("else")
		}
		return node, nil
	})

	// elvis/default operator
	p.infix("?:", operators["?:"], func(pp *parserState, node *Node, left *Node) (*Node, *Error) {
		node.Type = "condition"
		node.set("type")
		// deep clone the condition so that the condition and then branches have
		// independent nodes
		node.Condition = cloneNode(left)
		node.set("condition")
		node.Then = left
		node.set("then")
		els, err := pp.expression(0)
		if err != nil {
			return nil, err
		}
		node.Else = els
		node.set("else")
		return node, nil
	})

	// object transformer
	p.prefix("|", func(pp *parserState, node *Node) (*Node, *Error) {
		node.Type = "transform"
		node.set("type")
		pattern, err := pp.expression(0)
		if err != nil {
			return nil, err
		}
		node.Pattern = pattern
		node.set("pattern")
		if _, err := pp.advance("|", false); err != nil {
			return nil, err
		}
		update, err := pp.expression(0)
		if err != nil {
			return nil, err
		}
		node.Update = update
		node.set("update")
		if pp.node.ID == "," {
			if _, err := pp.advance(",", false); err != nil {
				return nil, err
			}
			del, err := pp.expression(0)
			if err != nil {
				return nil, err
			}
			node.Delete = del
			node.set("delete")
		}
		if _, err := pp.advance("|", false); err != nil {
			return nil, err
		}
		return node, nil
	})
}

// objectParser parses an object constructor.  It is used as the nud of '{'
// (constructor) and as its led (grouping), where the left operand is given.
func (p *parserState) objectParser(pp *parserState, node *Node, left *Node) (*Node, *Error) {
	var pairs [][2]*Node
	if pp.node.ID != "}" {
		for {
			name, err := pp.expression(0)
			if err != nil {
				return nil, err
			}
			if _, err := pp.advance(":", false); err != nil {
				return nil, err
			}
			value, err := pp.expression(0)
			if err != nil {
				return nil, err
			}
			pairs = append(pairs, [2]*Node{name, value})
			if pp.node.ID != "," {
				break
			}
			if _, err := pp.advance(",", false); err != nil {
				return nil, err
			}
		}
	}
	if _, err := pp.advance("}", true); err != nil {
		return nil, err
	}
	node.Pairs = pairs
	if left == nil {
		// prefix form: an object constructor
		node.pairsField = "lhs"
		node.set("lhs")
		node.Type = "unary"
		node.set("type")
		return node, nil
	}
	// infix form: grouping
	node.LHS = left
	node.set("lhs")
	node.pairsField = "rhs"
	node.set("rhs")
	node.Type = "binary"
	node.set("type")
	return node, nil
}

// tokenText renders a token's value as the text to append to a signature.
func tokenText(n *Node) string {
	switch v := n.Value.(type) {
	case string:
		return v
	case float64:
		return numToString(v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case Null:
		return "null"
	}
	return ""
}
