package nunjucks

// Parser turns tokens into the template syntax tree. It follows the original
// parser, including the way it reports errors with one based positions.
type Parser struct {
	tokens *tokenizer
	peeked *token
	// breakOnBlocks holds the block names that stop parsing of the current
	// body.
	breakOnBlocks []string
	// dropLeadingWhitespace records that the previous tag asked for the
	// whitespace after it to be trimmed.
	dropLeadingWhitespace bool
	flags                 lexerFlags
}

// newParser builds a parser for src.
func newParser(src string, opts *Options) *Parser {
	tk := newTokenizer(src, opts)
	return &Parser{tokens: tk, flags: tk.flags}
}

// parse parses a template into its root node, reporting parse errors.
func parse(src string, opts *Options) (*Root, *jsError) {
	return newParser(src, opts).parseAsRoot()
}

// parseAsRoot parses the whole template, turning thrown parse errors into
// returned errors.
func (p *Parser) parseAsRoot() (root *Root, err *jsError) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(*jsError); ok {
				root, err = nil, e
				return
			}
			panic(r)
		}
	}()
	children := p.parseNodes()
	return &Root{NodeList{nodeBase: nodeBase{Pos{Lineno: 0, Colno: 0}}, Children: children}}, nil
}

// nextToken returns the next token, skipping whitespace.
func (p *Parser) nextToken() *token {
	if p.peeked != nil {
		t := p.peeked
		p.peeked = nil
		return t
	}
	return p.skipWhitespace(p.tokens.nextToken())
}

// skipWhitespace skips whitespace tokens.
func (p *Parser) skipWhitespace(t *token) *token {
	for t != nil && t.typ == tokenWhitespace {
		t = p.tokens.nextToken()
	}
	return t
}

// peekToken returns the next token without consuming it.
func (p *Parser) peekToken() *token {
	if p.peeked == nil {
		p.peeked = p.nextToken()
	}
	return p.peeked
}

// pushToken pushes a token back.
func (p *Parser) pushToken(t *token) {
	if p.peeked != nil {
		panic(newJSError("Error", "pushToken: can only push one token on between reads"))
	}
	p.peeked = t
}

// errorAt builds a parse error at the given position, or at the next token
// when no position is given.
func (p *Parser) errorAt(msg string, lineno, colno *int) *jsError {
	if lineno == nil || colno == nil {
		t := p.peekToken()
		l, c := -1, -1
		if t != nil {
			l, c = t.lineno, t.colno
		}
		lineno, colno = &l, &c
	}
	lv, cv := Value(nil), Value(nil)
	if *lineno >= 0 {
		lv = Num(float64(*lineno + 1))
	}
	if *colno >= 0 {
		cv = Num(float64(*colno + 1))
	}
	return newTemplateError(msg, lv, cv)
}

// fail reports a parse error at the given position.
func (p *Parser) fail(msg string, lineno, colno *int) {
	panic(p.errorAt(msg, lineno, colno))
}

// failAt reports a parse error at the position of a token.
func (p *Parser) failAt(msg string, t *token) {
	l, c := -1, -1
	if t != nil {
		l, c = t.lineno, t.colno
	}
	p.fail(msg, &l, &c)
}

// failAtNode reports a parse error at the position of a node.
func (p *Parser) failAtNode(msg string, n Node) {
	pos := nodePos(n)
	l, c := pos.Lineno, pos.Colno
	p.fail(msg, &l, &c)
}

// failHere reports a parse error at the next token.
func (p *Parser) failHere(msg string) { p.fail(msg, nil, nil) }

// skip consumes the next token if it has the given type.
func (p *Parser) skip(typ string) bool {
	t := p.nextToken()
	if t == nil || t.typ != typ {
		p.pushToken(t)
		return false
	}
	return true
}

// expect consumes the next token, which must have the given type.
func (p *Parser) expect(typ string) *token {
	t := p.nextToken()
	if t == nil || t.typ != typ {
		p.pushToken(t)
		p.failAt("expected "+typ+", got "+tokenType(t), t)
	}
	return t
}

// skipValue consumes the next token if it has the given type and value.
func (p *Parser) skipValue(typ, val string) bool {
	t := p.nextToken()
	if t == nil || t.typ != typ || t.value != val {
		p.pushToken(t)
		return false
	}
	return true
}

// skipSymbol consumes the given symbol.
func (p *Parser) skipSymbol(val string) bool { return p.skipValue(tokenSymbol, val) }

// tokenType names a token for error messages.
func tokenType(t *token) string {
	if t == nil {
		return "undefined"
	}
	return t.typ
}

// advanceAfterBlockEnd consumes the end of a block tag, applying the
// whitespace control marker.
func (p *Parser) advanceAfterBlockEnd(name string) *token {
	if name == "" {
		t := p.peekToken()
		if t == nil {
			p.failHere("unexpected end of file")
		}
		if t.typ != tokenSymbol {
			p.failHere("advanceAfterBlockEnd: expected symbol token or " +
				"explicit name to be passed")
		}
		name = p.nextToken().value
	}
	t := p.nextToken()
	if t != nil && t.typ == tokenBlockEnd {
		if len(t.value) > 0 && t.value[0] == '-' {
			p.dropLeadingWhitespace = true
		}
		return t
	}
	p.failHere("expected block end in " + name + " statement")
	return nil
}

// advanceAfterVariableEnd consumes the end of an output tag.
func (p *Parser) advanceAfterVariableEnd() {
	t := p.nextToken()
	if t != nil && t.typ == tokenVariableEnd {
		endLen := len(unitsToStr(p.flags.tags.variableEnd))
		idx := len(t.value) - endLen - 1
		p.dropLeadingWhitespace = idx >= 0 && t.value[idx] == '-'
		return
	}
	p.pushToken(t)
	p.failHere("expected variable end")
}

// parseStatement parses one block tag.
func (p *Parser) parseStatement() Node {
	t := p.peekToken()
	if t.typ != tokenSymbol {
		p.failAt("tag name expected", t)
	}
	if p.isBreakOnBlock(t.value) {
		return nil
	}
	switch t.value {
	case "raw":
		return p.parseRaw("raw")
	case "verbatim":
		return p.parseRaw("verbatim")
	case "if", "ifAsync":
		return p.parseIf()
	case "for", "asyncEach", "asyncAll":
		return p.parseFor()
	case "block":
		return p.parseBlock()
	case "extends":
		return p.parseExtends()
	case "include":
		return p.parseInclude()
	case "set":
		return p.parseSet()
	case "macro":
		return p.parseMacro()
	case "call":
		return p.parseCall()
	case "import":
		return p.parseImport()
	case "from":
		return p.parseFrom()
	case "filter":
		return p.parseFilterStatement()
	case "switch":
		return p.parseSwitch()
	}
	p.failAt("unknown block tag: "+t.value, t)
	return nil
}

// isBreakOnBlock reports whether the block name stops the current body.
func (p *Parser) isBreakOnBlock(name string) bool {
	for _, b := range p.breakOnBlocks {
		if b == name {
			return true
		}
	}
	return false
}

// parseRaw parses a raw block, whose content is plain text.
func (p *Parser) parseRaw(tagName string) Node {
	endTagName := "end" + tagName
	pattern := `([\s\S]*?){%\s*(` + tagName + `|` + endTagName + `)\s*(?=%})%}`
	re := NewRegExp(pattern, "")
	rawLevel := 1
	str := ""

	begun := p.advanceAfterBlockEnd("")
	for {
		m, ok := p.tokens.extractRegex(re)
		if !ok || rawLevel <= 0 {
			break
		}
		all, pre, blockName := m[0], m[1], m[2]
		if blockName == tagName {
			rawLevel++
		} else if blockName == endTagName {
			rawLevel--
		}
		if rawLevel == 0 {
			str += pre
			p.tokens.backN(jsStrLen(all) - jsStrLen(pre))
		} else {
			str += all
		}
	}
	data := &TemplateData{nodeBase: nodeBase{begun.Pos()}, Value: str}
	return &Output{NodeList{nodeBase: nodeBase{begun.Pos()}, Children: []Node{data}}}
}

// parseIf parses an if statement, including elif chains.
func (p *Parser) parseIf() Node {
	t := p.peekToken()
	if !p.skipSymbol("if") && !p.skipSymbol("elif") && !p.skipSymbol("elseif") {
		p.failAt("parseIf: expected if, elif, or elseif", t)
	}
	ifn := &If{nodeBase: nodeBase{t.Pos()}}
	ifn.Cond = p.parseExpression()
	p.advanceAfterBlockEnd(t.value)
	ifn.Body = p.parseUntilBlocks("elif", "elseif", "else", "endif")

	next := p.peekToken()
	switch {
	case next == nil:
		p.failHere("parseIf: expected elif, else, or endif, got end of file")
	case next.value == "elseif" || next.value == "elif":
		ifn.Else = nodeListFrom(p.parseIf())
	case next.value == "else":
		p.advanceAfterBlockEnd("")
		ifn.Else = p.parseUntilBlocks("endif")
		p.advanceAfterBlockEnd("")
	case next.value == "endif":
		ifn.Else = nil
		p.advanceAfterBlockEnd("")
	default:
		p.failHere("parseIf: expected elif, else, or endif, got end of file")
	}
	return ifn
}

// nodeListFrom wraps a statement node in a node list.
func nodeListFrom(n Node) *NodeList {
	return &NodeList{nodeBase: nodeBase{nodePos(n)}, Children: []Node{n}}
}

// parseFor parses a for loop.
func (p *Parser) parseFor() Node {
	forTok := p.peekToken()
	var endBlock string
	switch {
	case p.skipSymbol("for"):
		endBlock = "endfor"
	case p.skipSymbol("asyncEach"):
		endBlock = "endeach"
	case p.skipSymbol("asyncAll"):
		endBlock = "endall"
	default:
		p.failAt("parseFor: expected for{Async}", forTok)
	}

	node := &For{nodeBase: nodeBase{forTok.Pos()}}
	name := p.parsePrimary(false)
	sym, ok := name.(*Symbol)
	if !ok {
		p.failAt("parseFor: variable name expected for loop", forTok)
	}

	if t := p.peekToken(); t != nil && t.typ == tokenComma {
		// Key/value iteration.
		arr := &ArrayNode{NodeList{nodeBase: nodeBase{nodePos(sym)}, Children: nil}}
		arr.appendChild(sym)
		for p.skip(tokenComma) {
			arr.appendChild(p.parsePrimary(true))
		}
		node.Name = arr
	} else {
		node.Name = sym
	}

	if !p.skipSymbol("in") {
		p.failAt("parseFor: expected \"in\" keyword for loop", forTok)
	}

	node.Arr = p.parseExpression()
	p.advanceAfterBlockEnd(forTok.value)
	node.Body = p.parseUntilBlocks(endBlock, "else")
	if p.skipSymbol("else") {
		p.advanceAfterBlockEnd("else")
		node.Else = p.parseUntilBlocks(endBlock)
	}
	p.advanceAfterBlockEnd("")
	return node
}

// parseMacro parses a macro definition.
func (p *Parser) parseMacro() Node {
	macroTok := p.peekToken()
	if !p.skipSymbol("macro") {
		p.failHere("expected macro")
	}
	name := p.parsePrimary(true)
	args := p.parseSignature(false, false)
	node := &Macro{nodeBase: nodeBase{macroTok.Pos()}, Name: name, Args: args}
	p.advanceAfterBlockEnd(macroTok.value)
	node.Body = p.parseUntilBlocks("endmacro")
	p.advanceAfterBlockEnd("")
	return node
}

// parseCall parses a call block.
func (p *Parser) parseCall() Node {
	callTok := p.peekToken()
	if !p.skipSymbol("call") {
		p.failHere("expected call")
	}
	callerArgs := p.parseSignature(true, false)
	if callerArgs == nil {
		callerArgs = &NodeList{}
	}
	macroCall := p.parsePrimary(false).(*FunCall)

	p.advanceAfterBlockEnd(callTok.value)
	body := p.parseUntilBlocks("endcall")
	p.advanceAfterBlockEnd("")

	callerName := &Symbol{nodeBase: nodeBase{callTok.Pos()}, Value: "caller"}
	caller := &Caller{Macro{nodeBase: nodeBase{callTok.Pos()}, Name: callerName,
		Args: callerArgs, Body: body}}

	if len(macroCall.Args.Children) == 0 ||
		!isKeywordArgsNode(macroCall.Args.Children[len(macroCall.Args.Children)-1]) {
		macroCall.Args.Children = append(macroCall.Args.Children, &KeywordArgs{})
	}
	kwargs := macroCall.Args.Children[len(macroCall.Args.Children)-1].(*KeywordArgs)
	kwargs.appendChild(&Pair{nodeBase: nodeBase{callTok.Pos()}, Key: callerName, Value: caller})

	return &Output{NodeList{nodeBase: nodeBase{callTok.Pos()}, Children: []Node{macroCall}}}
}

// isKeywordArgsNode reports whether a node is a keyword arguments list.
func isKeywordArgsNode(n Node) bool {
	_, ok := n.(*KeywordArgs)
	return ok
}

// parseWithContext parses the with/without context clause of imports.
func (p *Parser) parseWithContext() *bool {
	t := p.peekToken()
	var withContext *bool
	if p.skipSymbol("with") {
		v := true
		withContext = &v
	} else if p.skipSymbol("without") {
		v := false
		withContext = &v
	}
	if withContext != nil && !p.skipSymbol("context") {
		p.failAt("parseFrom: expected context after with/without", t)
	}
	return withContext
}

// parseImport parses an import statement.
func (p *Parser) parseImport() Node {
	importTok := p.peekToken()
	if !p.skipSymbol("import") {
		p.failAt("parseImport: expected import", importTok)
	}
	tmpl := p.parseExpression()
	if !p.skipSymbol("as") {
		p.failAt("parseImport: expected \"as\" keyword", importTok)
	}
	target := p.parseExpression()
	withContext := p.parseWithContext()
	node := &Import{nodeBase: nodeBase{importTok.Pos()}, Template: tmpl, Target: target,
		WithContext: withContext}
	p.advanceAfterBlockEnd(importTok.value)
	return node
}

// parseFrom parses a from-import statement.
func (p *Parser) parseFrom() Node {
	fromTok := p.peekToken()
	if !p.skipSymbol("from") {
		p.failHere("parseFrom: expected from")
	}
	tmpl := p.parseExpression()
	if !p.skipSymbol("import") {
		p.failAt("parseFrom: expected import", fromTok)
	}
	names := &NodeList{nodeBase: nodeBase{nodePos(tmpl)}, Children: nil}
	var withContext *bool
	for {
		nextTok := p.peekToken()
		if nextTok == nil {
			p.failHere("parseFrom: expected comma")
		}
		if nextTok.typ == tokenBlockEnd {
			if len(names.Children) == 0 {
				p.failAt("parseFrom: Expected at least one import name", fromTok)
			}
			if len(nextTok.value) > 0 && nextTok.value[0] == '-' {
				p.dropLeadingWhitespace = true
			}
			p.nextToken()
			break
		}
		if len(names.Children) > 0 && !p.skip(tokenComma) {
			p.failAt("parseFrom: expected comma", fromTok)
		}
		name := p.parsePrimary(false)
		symbol, ok := name.(*Symbol)
		if !ok {
			p.failAt("parseFrom: expected comma", fromTok)
		}
		if len(symbol.Value) > 0 && symbol.Value[0] == '_' {
			p.failAtNode("parseFrom: names starting with an underscore cannot be imported", name)
		}
		if p.skipSymbol("as") {
			alias := p.parsePrimary(true)
			names.appendChild(&Pair{nodeBase: nodeBase{nodePos(name)}, Key: name, Value: alias})
		} else {
			names.appendChild(name)
		}
		withContext = p.parseWithContext()
	}
	return &FromImport{nodeBase: nodeBase{fromTok.Pos()}, Template: tmpl, Names: names,
		WithContext: withContext}
}

// parseBlock parses a block definition.
func (p *Parser) parseBlock() Node {
	t := p.peekToken()
	if !p.skipSymbol("block") {
		p.failAt("parseBlock: expected block", t)
	}
	node := &Block{nodeBase: nodeBase{t.Pos()}}
	node.Name = p.parsePrimary(false)
	if _, ok := node.Name.(*Symbol); !ok {
		p.failAt("parseBlock: variable name expected", t)
	}
	p.advanceAfterBlockEnd(t.value)
	node.Body = p.parseUntilBlocks("endblock")
	p.skipSymbol("endblock")
	p.skipSymbol(node.Name.(*Symbol).Value)
	tok := p.peekToken()
	if tok == nil {
		p.failHere("parseBlock: expected endblock, got end of file")
	}
	p.advanceAfterBlockEnd(tok.value)
	return node
}

// parseExtends parses an extends statement.
func (p *Parser) parseExtends() Node {
	tag := p.peekToken()
	if !p.skipSymbol("extends") {
		p.failHere("parseTemplateRef: expected extends")
	}
	node := &Extends{TemplateRef{nodeBase: nodeBase{tag.Pos()}, Template: p.parseExpression()}}
	p.advanceAfterBlockEnd(tag.value)
	return node
}

// parseInclude parses an include statement.
func (p *Parser) parseInclude() Node {
	tag := p.peekToken()
	if !p.skipSymbol("include") {
		p.failHere("parseInclude: expected include")
	}
	node := &Include{nodeBase: nodeBase{tag.Pos()}}
	node.Template = p.parseExpression()
	if p.skipSymbol("ignore") && p.skipSymbol("missing") {
		node.IgnoreMissing = true
	}
	p.advanceAfterBlockEnd(tag.value)
	return node
}

// parseSet parses a set statement.
func (p *Parser) parseSet() Node {
	tag := p.peekToken()
	if !p.skipSymbol("set") {
		p.failAt("parseSet: expected set", tag)
	}
	node := &Set{nodeBase: nodeBase{tag.Pos()}}
	for {
		target := p.parsePrimary(false)
		if target == nil {
			break
		}
		node.Targets = append(node.Targets, target)
		if !p.skip(tokenComma) {
			break
		}
	}
	if !p.skipValue(tokenOperator, "=") {
		if !p.skip(tokenBlockEnd) {
			p.failAt("parseSet: expected = or block end in set tag", tag)
		}
		node.Body = p.parseUntilBlocks("endset")
		node.Value = nil
		p.advanceAfterBlockEnd("")
		return node
	}
	node.Value = p.parseExpression()
	p.advanceAfterBlockEnd(tag.value)
	return node
}

// parseSwitch parses a switch statement.
func (p *Parser) parseSwitch() Node {
	switchStart, switchEnd, caseStart, caseDefault := "switch", "endswitch", "case", "default"
	tag := p.peekToken()
	if !p.skipSymbol(switchStart) && !p.skipSymbol(caseStart) && !p.skipSymbol(caseDefault) {
		p.failAt("parseSwitch: expected \"switch,\" \"case\" or \"default\"", tag)
	}
	expr := p.parseExpression()
	p.advanceAfterBlockEnd(switchStart)
	p.parseUntilBlocks(caseStart, caseDefault, switchEnd)

	tok := p.peekToken()
	var cases []*Case
	var defaultCase *NodeList
	for {
		p.skipSymbol(caseStart)
		cond := p.parseExpression()
		p.advanceAfterBlockEnd(switchStart)
		body := p.parseUntilBlocks(caseStart, caseDefault, switchEnd)
		// The original builds case nodes without a position, so they carry
		// undefined line and column numbers.
		cases = append(cases, &Case{Cond: cond, Body: body})
		tok = p.peekToken()
		if tok == nil || tok.value != caseStart {
			break
		}
	}
	if tok == nil {
		p.failHere("parseSwitch: expected \"case,\" \"default\" or \"endswitch,\" got EOF.")
	}
	switch tok.value {
	case caseDefault:
		p.advanceAfterBlockEnd("")
		defaultCase = p.parseUntilBlocks(switchEnd)
		p.advanceAfterBlockEnd("")
	case switchEnd:
		p.advanceAfterBlockEnd("")
	default:
		p.failHere("parseSwitch: expected \"case,\" \"default\" or \"endswitch,\" got EOF.")
	}
	return &Switch{nodeBase: nodeBase{tag.Pos()}, Expr: expr, Cases: cases, Default: defaultCase}
}

// parseFilterStatement parses a filter block.
func (p *Parser) parseFilterStatement() Node {
	filterTok := p.peekToken()
	if !p.skipSymbol("filter") {
		p.failHere("parseFilterStatement: expected filter")
	}
	name := p.parseFilterName()
	args := p.parseFilterArgs(name)
	p.advanceAfterBlockEnd(filterTok.value)
	body := &Capture{nodeBase: nodeBase{nodePos(name)}, Body: p.parseUntilBlocks("endfilter")}
	p.advanceAfterBlockEnd("")

	callArgs := &NodeList{nodeBase: nodeBase{nodePos(name)},
		Children: append([]Node{body}, args.Children...)}
	filter := &Filter{FunCall{nodeBase: nodeBase{nodePos(name)}, Name: name, Args: callArgs}}
	return &Output{NodeList{nodeBase: nodeBase{nodePos(name)}, Children: []Node{filter}}}
}

// parseUntilBlocks parses nodes until one of the given block names appears.
func (p *Parser) parseUntilBlocks(names ...string) *NodeList {
	prev := p.breakOnBlocks
	p.breakOnBlocks = names
	children := p.parseNodes()
	p.breakOnBlocks = prev
	return &NodeList{nodeBase: nodeBase{Pos{Lineno: 0, Colno: 0}}, Children: children}
}

// parseNodes parses the body of a template or block.
func (p *Parser) parseNodes() []Node {
	var out []Node
	for {
		t := p.nextToken()
		if t == nil {
			break
		}
		switch t.typ {
		case tokenData:
			data := t.value
			if p.dropLeadingWhitespace {
				data = jsTrimStart(data)
				p.dropLeadingWhitespace = false
			}
			if next := p.peekToken(); next != nil && p.isTrimNext(next) {
				data = jsTrimEnd(data)
			}
			node := &TemplateData{nodeBase: nodeBase{t.Pos()}, Value: data}
			out = append(out, &Output{NodeList{nodeBase: nodeBase{t.Pos()}, Children: []Node{node}}})
		case tokenBlockStart:
			p.dropLeadingWhitespace = false
			n := p.parseStatement()
			if n == nil {
				return out
			}
			out = append(out, n)
		case tokenVariableStart:
			e := p.parseExpression()
			p.dropLeadingWhitespace = false
			p.advanceAfterVariableEnd()
			out = append(out, &Output{NodeList{nodeBase: nodeBase{t.Pos()}, Children: []Node{e}}})
		case tokenComment:
			p.dropLeadingWhitespace = p.isTrimComment(t.value)
		default:
			p.failAt("Unexpected token at top-level: "+t.typ, t)
		}
	}
	return out
}

// isTrimNext reports whether the next token asks for the whitespace before it
// to be trimmed.
func (p *Parser) isTrimNext(t *token) bool {
	switch t.typ {
	case tokenBlockStart:
		return len(t.value) > 0 && t.value[len(t.value)-1] == '-'
	case tokenVariableStart:
		vs := unitsToStr(p.flags.tags.variableStart)
		return len(t.value) > len(vs) && t.value[len(vs)] == '-'
	case tokenComment:
		cs := unitsToStr(p.flags.tags.commentStart)
		return len(t.value) > len(cs) && t.value[len(cs)] == '-'
	}
	return false
}

// isTrimComment reports whether a comment token asks for the whitespace after
// it to be trimmed.
func (p *Parser) isTrimComment(value string) bool {
	ce := unitsToStr(p.flags.tags.commentEnd)
	return len(value) > len(ce) && value[len(value)-len(ce)-1] == '-'
}

// parseExpression parses a full expression.
func (p *Parser) parseExpression() Node { return p.parseInlineIf() }

// parseInlineIf parses the inline conditional expression.
func (p *Parser) parseInlineIf() Node {
	node := p.parseOr()
	if p.skipSymbol("if") {
		cond := p.parseOr()
		inline := &InlineIf{nodeBase: nodeBase{nodePos(node)}, Cond: cond, Body: node}
		if p.skipSymbol("else") {
			inline.Else = p.parseOr()
		}
		return inline
	}
	return node
}

// parseOr parses the or operator.
func (p *Parser) parseOr() Node {
	node := p.parseAnd()
	for p.skipSymbol("or") {
		right := p.parseAnd()
		node = &Or{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseAnd parses the and operator.
func (p *Parser) parseAnd() Node {
	node := p.parseNot()
	for p.skipSymbol("and") {
		right := p.parseNot()
		node = &And{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseNot parses the not operator.
func (p *Parser) parseNot() Node {
	t := p.peekToken()
	if p.skipSymbol("not") {
		return &Not{UnaryOp{nodeBase: nodeBase{t.Pos()}, Target: p.parseNot()}}
	}
	return p.parseIn()
}

// parseIn parses the in operator and its negation.
func (p *Parser) parseIn() Node {
	node := p.parseIs()
	for {
		t := p.nextToken()
		if t == nil {
			break
		}
		invert := t.typ == tokenSymbol && t.value == "not"
		if !invert {
			p.pushToken(t)
		}
		if p.skipSymbol("in") {
			right := p.parseIs()
			node = &In{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
			if invert {
				node = &Not{UnaryOp{nodeBase: nodeBase{nodePos(node)}, Target: node}}
			}
			continue
		}
		if invert {
			p.pushToken(t)
		}
		break
	}
	return node
}

// parseIs parses the is operator and its negation.
func (p *Parser) parseIs() Node {
	node := p.parseCompare()
	if p.skipSymbol("is") {
		not := p.skipSymbol("not")
		right := p.parseCompare()
		node = &Is{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
		if not {
			node = &Not{UnaryOp{nodeBase: nodeBase{nodePos(node)}, Target: node}}
		}
	}
	return node
}

// parseCompare parses a comparison chain.
func (p *Parser) parseCompare() Node {
	compareOps := []string{"==", "===", "!=", "!==", "<", ">", "<=", ">="}
	expr := p.parseConcat()
	var ops []*CompareOperand
	for {
		t := p.nextToken()
		if t == nil {
			break
		}
		if contains(compareOps, t.value) {
			ops = append(ops, &CompareOperand{nodeBase: nodeBase{t.Pos()},
				Expr: p.parseConcat(), Type: t.value})
			continue
		}
		p.pushToken(t)
		break
	}
	if len(ops) > 0 {
		return &Compare{nodeBase: nodeBase{nodePos(ops[0])}, Expr: expr, Ops: ops}
	}
	return expr
}

// parseConcat parses the ~ operator.
func (p *Parser) parseConcat() Node {
	node := p.parseAdd()
	for p.skipValue(tokenTilde, "~") {
		right := p.parseAdd()
		node = &Concat{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseAdd parses the + operator.
func (p *Parser) parseAdd() Node {
	node := p.parseSub()
	for p.skipValue(tokenOperator, "+") {
		right := p.parseSub()
		node = &Add{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseSub parses the - operator.
func (p *Parser) parseSub() Node {
	node := p.parseMul()
	for p.skipValue(tokenOperator, "-") {
		right := p.parseMul()
		node = &Sub{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseMul parses the * operator.
func (p *Parser) parseMul() Node {
	node := p.parseDiv()
	for p.skipValue(tokenOperator, "*") {
		right := p.parseDiv()
		node = &Mul{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseDiv parses the / operator.
func (p *Parser) parseDiv() Node {
	node := p.parseFloorDiv()
	for p.skipValue(tokenOperator, "/") {
		right := p.parseFloorDiv()
		node = &Div{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseFloorDiv parses the // operator.
func (p *Parser) parseFloorDiv() Node {
	node := p.parseMod()
	for p.skipValue(tokenOperator, "//") {
		right := p.parseMod()
		node = &FloorDiv{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseMod parses the % operator.
func (p *Parser) parseMod() Node {
	node := p.parsePow()
	for p.skipValue(tokenOperator, "%") {
		right := p.parsePow()
		node = &Mod{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parsePow parses the ** operator.
func (p *Parser) parsePow() Node {
	node := p.parseUnary(false)
	for p.skipValue(tokenOperator, "**") {
		right := p.parseUnary(false)
		node = &Pow{BinOp{nodeBase: nodeBase{nodePos(node)}, Left: node, Right: right}}
	}
	return node
}

// parseUnary parses unary operators, and filters when allowed.
func (p *Parser) parseUnary(noFilters bool) Node {
	t := p.peekToken()
	var node Node
	if p.skipValue(tokenOperator, "-") {
		node = &Neg{UnaryOp{nodeBase: nodeBase{t.Pos()}, Target: p.parseUnary(true)}}
	} else if p.skipValue(tokenOperator, "+") {
		node = &PosOp{UnaryOp{nodeBase: nodeBase{t.Pos()}, Target: p.parseUnary(true)}}
	} else {
		node = p.parsePrimary(false)
	}
	if !noFilters {
		node = p.parseFilter(node)
	}
	return node
}

// parsePrimary parses a primary expression.
func (p *Parser) parsePrimary(noPostfix bool) Node {
	t := p.nextToken()
	if t == nil {
		p.failHere("expected expression, got end of file")
	}

	var node Node
	val, haveVal := literalOf(t)
	if haveVal {
		node = &Literal{nodeBase: nodeBase{t.Pos()}, Value: val}
	} else if t.typ == tokenSymbol {
		node = &Symbol{nodeBase: nodeBase{t.Pos()}, Value: t.value}
	} else {
		p.pushToken(t)
		node = p.parseAggregate()
	}

	if !noPostfix {
		node = p.parsePostfix(node)
	}
	if node == nil {
		p.failAt("unexpected token: "+t.value, t)
	}
	return node
}

// literalOf returns the literal value of a token, and whether it is one.
func literalOf(t *token) (Value, bool) {
	switch t.typ {
	case tokenString:
		return Str(t.value), true
	case tokenInt:
		n, _ := jsParseInt(t.value, 10)
		return Num(n), true
	case tokenFloat:
		n, _ := jsParseFloat(t.value)
		return Num(n), true
	case tokenBoolean:
		return Bool(t.value == "true"), true
	case tokenNone:
		return Null{}, true
	case tokenRegex:
		body, flags, _ := splitOnNull(t.value)
		return NewRegExp(body, flags), true
	}
	return nil, false
}

// splitOnNull splits a regex token value into body and flags.
func splitOnNull(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == 0 {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

// parsePostfix parses function calls and lookups after a primary.
func (p *Parser) parsePostfix(node Node) Node {
	for {
		t := p.peekToken()
		if t == nil {
			break
		}
		switch {
		case t.typ == tokenLeftParen:
			node = &FunCall{nodeBase: nodeBase{t.Pos()}, Name: node,
				Args: p.parseSignature(false, false)}
		case t.typ == tokenLeftBracket:
			lookup := p.parseAggregate()
			if lookup == nil {
				p.failHere("invalid index")
			}
			children := nodeChildren(lookup)
			if len(children) != 1 {
				p.failAt("invalid index", t)
			}
			node = &LookupVal{nodeBase: nodeBase{t.Pos()}, Target: node, Val: children[0]}
		case t.typ == tokenOperator && t.value == ".":
			p.nextToken()
			val := p.nextToken()
			if val.typ != tokenSymbol {
				p.failAt("expected name as lookup value, got "+val.value, val)
			}
			node = &LookupVal{nodeBase: nodeBase{t.Pos()}, Target: node,
				Val: &Literal{nodeBase: nodeBase{val.Pos()}, Value: Str(val.value)}}
		default:
			return node
		}
	}
	return node
}

// parseFilterName parses a filter name, which may be dotted.
func (p *Parser) parseFilterName() Node {
	t := p.expect(tokenSymbol)
	name := t.value
	for p.skipValue(tokenOperator, ".") {
		name += "." + p.expect(tokenSymbol).value
	}
	return &Symbol{nodeBase: nodeBase{t.Pos()}, Value: name}
}

// parseFilterArgs parses the arguments of a filter application.
func (p *Parser) parseFilterArgs(node Node) *NodeList {
	if t := p.peekToken(); t != nil && t.typ == tokenLeftParen {
		call := p.parsePostfix(node).(*FunCall)
		return call.Args
	}
	return &NodeList{}
}

// parseFilter parses a chain of filter applications.
func (p *Parser) parseFilter(node Node) Node {
	for p.skip(tokenPipe) {
		name := p.parseFilterName()
		args := &NodeList{nodeBase: nodeBase{nodePos(name)}, Children: nil}
		args.appendChild(node)
		args.Children = append(args.Children, p.parseFilterArgs(node).Children...)
		node = &Filter{FunCall{nodeBase: nodeBase{nodePos(name)}, Name: name, Args: args}}
	}
	return node
}

// parseAggregate parses an array, dict or group literal. With the jinja
// compatibility layer installed, a failed parse is retried as a Python style
// slice, which is how the original patches the parser.
func (p *Parser) parseAggregate() Node {
	// The opening token may already have been read and pushed back; rewind the
	// lexer to where that token starts so the aggregate parses it again.
	if p.peeked != nil && p.peeked.start >= 0 {
		p.tokens.setState(tokenizerState{index: p.peeked.start,
			lineno: p.peeked.lineno, colno: p.peeked.colno})
		p.peeked = nil
	}
	startState := p.tokens.state()
	node, failed, errState, err := p.tryAggregate()
	if node != nil {
		return node
	}
	if !jinjaCompatInstalled || !failed {
		if err != nil {
			// Without the jinja compatibility layer the original error is
			// reported as it is.
			panic(err)
		}
		return nil
	}

	// Reset to before the failed parse and try a slice.
	p.tokens.setState(startState)
	p.peeked = nil
	t := p.peekToken()
	if t == nil || t.typ != tokenLeftBracket {
		panic(err)
	}
	p.nextToken()

	slice := &Slice{}
	isSlice := false
	fields := []string{"Start", "Stop", "Step"}
	for i := 0; i <= len(fields); i++ {
		if p.skip(tokenRightBracket) {
			break
		}
		if i == len(fields) {
			if isSlice {
				p.failHere("parseSlice: too many slice components")
			}
			break
		}
		if p.skip(tokenColon) {
			isSlice = true
			continue
		}
		setSliceField(slice, fields[i], p.parseExpression())
		if p.skip(tokenColon) {
			isSlice = true
		}
	}
	if !isSlice {
		p.tokens.setState(errState)
		p.peeked = nil
		panic(err)
	}
	if slice.Start == nil {
		slice.Start = &Literal{Value: Null{}}
	}
	if slice.Stop == nil {
		slice.Stop = &Literal{Value: Null{}}
	}
	if slice.Step == nil {
		slice.Step = &Literal{Value: Num(1)}
	}
	arr := &ArrayNode{NodeList{nodeBase: nodeBase{t.Pos()}, Children: nil}}
	arr.appendChild(slice)
	return arr
}

// setSliceField assigns a slice expression to one of its fields.
func setSliceField(s *Slice, field string, n Node) {
	switch field {
	case "Start":
		s.Start = n
	case "Stop":
		s.Stop = n
	case "Step":
		s.Step = n
	}
}

// tryAggregate parses an aggregate, reporting whether it failed, the lexer
// position it failed at, and the error it failed with.
func (p *Parser) tryAggregate() (result Node, failed bool, errState tokenizerState, err *jsError) {
	errState = p.tokens.state()
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(*jsError); ok {
				errState = p.tokens.state()
				failed, err, result = true, e, nil
				return
			}
			panic(r)
		}
	}()

	t := p.nextToken()
	if t == nil {
		return nil, false, errState, nil
	}
	var node listNode
	switch t.typ {
	case tokenLeftParen:
		node = &Group{NodeList{nodeBase: nodeBase{t.Pos()}, Children: nil}}
	case tokenLeftBracket:
		node = &ArrayNode{NodeList{nodeBase: nodeBase{t.Pos()}, Children: nil}}
	case tokenLeftCurly:
		node = &Dict{NodeList{nodeBase: nodeBase{t.Pos()}, Children: nil}}
	default:
		return nil, false, errState, nil
	}

	for {
		nt := p.peekToken()
		if nt == nil {
			p.failHere("unexpected end of file")
		}
		if nt.typ == tokenRightParen || nt.typ == tokenRightBracket || nt.typ == tokenRightCurly {
			p.nextToken()
			break
		}
		if len(node.children()) > 0 {
			if !p.skip(tokenComma) {
				p.failAt("parseAggregate: expected comma after expression", t)
			}
		}
		if _, ok := node.(*Dict); ok {
			key := p.parsePrimary(false)
			if !p.skip(tokenColon) {
				p.failAt("parseAggregate: expected colon after dict key", t)
			}
			value := p.parseExpression()
			node.appendChild(&Pair{nodeBase: nodeBase{nodePos(key)}, Key: key, Value: value})
			continue
		}
		node.appendChild(p.parseExpression())
	}
	return node, false, errState, nil
}

// tokenizerState is a saved lexer position.
type tokenizerState struct {
	index  int
	lineno int
	colno  int
}

// state returns the current position of the lexer.
func (tk *tokenizer) state() tokenizerState {
	return tokenizerState{index: tk.index, lineno: tk.lineno, colno: tk.colno}
}

// setState restores a saved position of the lexer.
func (tk *tokenizer) setState(s tokenizerState) {
	tk.index = s.index
	tk.lineno = s.lineno
	tk.colno = s.colno
}

// parseSignature parses the arguments of a macro, call or filter.
func (p *Parser) parseSignature(tolerant, noParens bool) *NodeList {
	t := p.peekToken()
	if t == nil {
		if tolerant {
			return nil
		}
		p.failHere("expected arguments")
	}
	if !noParens && t.typ != tokenLeftParen {
		if tolerant {
			return nil
		}
		p.failAt("expected arguments", t)
	}
	if t.typ == tokenLeftParen {
		t = p.nextToken()
	}

	args := &NodeList{nodeBase: nodeBase{t.Pos()}, Children: nil}
	kwargs := &KeywordArgs{NodeList{nodeBase: nodeBase{t.Pos()}, Children: nil}}
	checkComma := false

	for {
		t = p.peekToken()
		if t == nil {
			break
		}
		if !noParens && t.typ == tokenRightParen {
			p.nextToken()
			break
		}
		if noParens && t.typ == tokenBlockEnd {
			break
		}
		if checkComma && !p.skip(tokenComma) {
			p.failAt("parseSignature: expected comma after expression", t)
		}
		arg := p.parseExpression()
		if p.skipValue(tokenOperator, "=") {
			kwargs.appendChild(&Pair{nodeBase: nodeBase{nodePos(arg)}, Key: arg,
				Value: p.parseExpression()})
		} else {
			args.appendChild(arg)
		}
		checkComma = true
	}
	if len(kwargs.Children) > 0 {
		args.appendChild(kwargs)
	}
	return args
}

// listNode is a node with a list of children, which the aggregate and call
// parsing code works on.
type listNode interface {
	Node
	appendChild(n Node)
	children() []Node
}

// nodeChildren returns the children of a list node.
func nodeChildren(n Node) []Node {
	if l, ok := n.(listNode); ok {
		return l.children()
	}
	return nil
}

// appendChild adds a child to a node list.
func (l *NodeList) appendChild(n Node) { l.Children = append(l.Children, n) }

// children returns the children of a node list.
func (l *NodeList) children() []Node { return l.Children }
