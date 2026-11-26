// Package parser turns template source into a syntax tree.
//
// Parse errors are raised as panics carrying a *jserr.Err, the way the
// original throws them; Parse recovers them and returns them as an error.
package parser

import (
	"strings"

	"github.com/mozilla/nunjucks/internal/ast"
	"github.com/mozilla/nunjucks/internal/jserr"
	"github.com/mozilla/nunjucks/internal/jsval"
	"github.com/mozilla/nunjucks/internal/lexer"
)

// Parser builds a syntax tree out of the tokens of a template.
type Parser struct {
	tokens                *lexer.Tokenizer
	peeked                *lexer.Token
	breakOnBlocks         []string
	dropLeadingWhitespace bool

	// jinjaCompat enables the slice syntax the compatibility layer adds to
	// the parser.
	jinjaCompat bool
}

// Options configures parsing.
type Options struct {
	Lexer lexer.Options
	// JinjaCompat enables the slice expressions of the Jinja compatibility
	// layer.
	JinjaCompat bool
}

// Parse parses a whole template.
func Parse(src string, opts Options) (root ast.Node, err *jserr.Err) {
	p := &Parser{
		tokens:      lexer.New(src, opts.Lexer),
		jinjaCompat: opts.JinjaCompat,
	}
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*jserr.Err)
			if !ok {
				panic(r)
			}
			root, err = nil, e
		}
	}()
	return p.parseAsRoot(), nil
}

func (p *Parser) nextToken(withWhitespace bool) *lexer.Token {
	var tok *lexer.Token

	if p.peeked != nil {
		if !withWhitespace && p.peeked.Type == lexer.TokenWhitespace {
			p.peeked = nil
		} else {
			tok = p.peeked
			p.peeked = nil
			return tok
		}
	}

	tok = p.tokens.NextToken()

	if !withWhitespace {
		for tok != nil && tok.Type == lexer.TokenWhitespace {
			tok = p.tokens.NextToken()
		}
	}

	return tok
}

func (p *Parser) peekToken() *lexer.Token {
	if p.peeked == nil {
		p.peeked = p.nextToken(false)
	}
	return p.peeked
}

func (p *Parser) pushToken(tok *lexer.Token) {
	if p.peeked != nil {
		jserr.Throwf("pushToken: can only push one token on between reads")
	}
	p.peeked = tok
}

// errorAt builds a parse error at a one based position.
func (p *Parser) errorAt(msg string, lineno, colno int) *jserr.Err {
	return jserr.Template(msg, lineno+1, colno+1)
}

// errorHere builds a parse error at the position of the next token.
func (p *Parser) errorHere(msg string) *jserr.Err {
	tok := p.peekToken()
	if tok == nil {
		return jserr.Template(msg, 0, 0)
	}
	return p.errorAt(msg, tok.Lineno, tok.Colno)
}

func (p *Parser) fail(msg string) {
	jserr.Throw(p.errorHere(msg))
}

func (p *Parser) failAt(msg string, lineno, colno int) {
	jserr.Throw(p.errorAt(msg, lineno, colno))
}

func (p *Parser) skip(typ lexer.TokenType) bool {
	tok := p.nextToken(false)
	if tok == nil || tok.Type != typ {
		p.pushToken(tok)
		return false
	}
	return true
}

func (p *Parser) expect(typ lexer.TokenType) *lexer.Token {
	tok := p.nextToken(false)
	if tok == nil {
		throwNullRead("type")
	}
	if tok.Type != typ {
		p.failAt("expected "+string(typ)+", got "+string(tok.Type), tok.Lineno, tok.Colno)
	}
	return tok
}

func (p *Parser) skipValue(typ lexer.TokenType, val string) bool {
	tok := p.nextToken(false)
	if tok == nil || tok.Type != typ || tok.Value != val {
		p.pushToken(tok)
		return false
	}
	return true
}

func (p *Parser) skipSymbol(val string) bool {
	return p.skipValue(lexer.TokenSymbol, val)
}

func (p *Parser) advanceAfterBlockEnd(name string) *lexer.Token {
	if name == "" {
		tok := p.peekToken()
		if tok == nil {
			p.fail("unexpected end of file")
		}
		if tok.Type != lexer.TokenSymbol {
			p.fail("advanceAfterBlockEnd: expected symbol token or explicit name to be passed")
		}
		name = p.nextToken(false).Value
	}

	tok := p.nextToken(false)
	if tok != nil && tok.Type == lexer.TokenBlockEnd {
		if strings.HasPrefix(tok.Value, "-") {
			p.dropLeadingWhitespace = true
		}
	} else {
		p.fail("expected block end in " + name + " statement")
	}
	return tok
}

func (p *Parser) advanceAfterVariableEnd() {
	tok := p.nextToken(false)
	if tok != nil && tok.Type == lexer.TokenVariableEnd {
		idx := lexer.U16Len(tok.Value) - lexer.U16Len(p.tokens.Tags.VariableEnd) - 1
		p.dropLeadingWhitespace = charAt(tok.Value, idx) == "-"
	} else {
		p.pushToken(tok)
		p.fail("expected variable end")
	}
}

func (p *Parser) parseFor() ast.Node {
	forTok := p.peekToken()
	node := &ast.For{Base: ast.Base{Lineno: forTok.Lineno, Colno: forTok.Colno}}
	var endBlock string

	switch {
	case p.skipSymbol("for"):
		endBlock = "endfor"
	case p.skipSymbol("asyncEach"):
		node.Kind = ast.LoopAsyncEach
		endBlock = "endeach"
	case p.skipSymbol("asyncAll"):
		node.Kind = ast.LoopAsyncAll
		endBlock = "endall"
	default:
		p.failAt("parseFor: expected for{Async}", forTok.Lineno, forTok.Colno)
	}

	node.Name = p.parsePrimary(false)

	if _, ok := node.Name.(*ast.Symbol); !ok {
		p.fail("parseFor: variable name expected for loop")
	}

	if p.peekTypeOrThrow() == lexer.TokenComma {
		// Key and value iteration.
		key := node.Name
		lineno, colno := key.Pos()
		names := ast.NewList(ast.KindArray, lineno, colno, key)
		node.Name = names

		for p.skip(lexer.TokenComma) {
			names.AddChild(p.parsePrimary(false))
		}
	}

	if !p.skipSymbol("in") {
		p.failAt("parseFor: expected \"in\" keyword for loop", forTok.Lineno, forTok.Colno)
	}

	node.Arr = p.parseExpression()
	p.advanceAfterBlockEnd(forTok.Value)

	node.Body = p.parseUntilBlocks(endBlock, "else")

	if p.skipSymbol("else") {
		p.advanceAfterBlockEnd("else")
		node.Else = p.parseUntilBlocks(endBlock)
	}

	p.advanceAfterBlockEnd("")

	return node
}

func (p *Parser) parseMacro() ast.Node {
	macroTok := p.peekToken()
	if !p.skipSymbol("macro") {
		p.fail("expected macro")
	}

	name := p.parsePrimary(true)
	args := p.parseSignature(false, false)
	node := &ast.Macro{
		Base: ast.Base{Lineno: macroTok.Lineno, Colno: macroTok.Colno},
		Name: name,
		Args: args,
	}

	p.advanceAfterBlockEnd(macroTok.Value)
	node.Body = p.parseUntilBlocks("endmacro")
	p.advanceAfterBlockEnd("")

	return node
}

func (p *Parser) parseCall() ast.Node {
	// A call block is parsed as a normal function call with an added "caller"
	// keyword argument holding the body of the block.
	callTok := p.peekToken()
	if !p.skipSymbol("call") {
		p.fail("expected call")
	}

	callerArgs := p.parseSignature(true, false)
	if callerArgs == nil {
		callerArgs = ast.NewList(ast.KindNodeList, 0, 0)
	}
	macroCall := p.parsePrimary(false)

	p.advanceAfterBlockEnd(callTok.Value)
	body := p.parseUntilBlocks("endcall")
	p.advanceAfterBlockEnd("")

	callerName := &ast.Symbol{Base: ast.Base{Lineno: callTok.Lineno, Colno: callTok.Colno}, Value: "caller"}
	callerNode := &ast.Macro{
		Base:   ast.Base{Lineno: callTok.Lineno, Colno: callTok.Colno},
		Name:   callerName,
		Args:   callerArgs,
		Body:   body,
		Caller: true,
	}

	call, ok := macroCall.(*ast.FunCall)
	if !ok {
		p.failAt("parseCall: expected function call", callTok.Lineno, callTok.Colno)
	}
	callArgs, _ := call.Args.(*ast.List)
	var kwargs *ast.List
	if n := len(callArgs.Children); n > 0 {
		if last, isList := callArgs.Children[n-1].(*ast.List); isList && last.Kind == ast.KindKeywordArgs {
			kwargs = last
		}
	}
	if kwargs == nil {
		kwargs = ast.NewList(ast.KindKeywordArgs, 0, 0)
		callArgs.AddChild(kwargs)
	}
	kwargs.AddChild(&ast.Pair{
		Base:  ast.Base{Lineno: callTok.Lineno, Colno: callTok.Colno},
		Key:   callerName,
		Value: callerNode,
	})

	return ast.NewList(ast.KindOutput, callTok.Lineno, callTok.Colno, macroCall)
}

func (p *Parser) parseWithContext() jsval.Value {
	tok := p.peekToken()
	if tok == nil {
		tok = &lexer.Token{}
	}

	var withContext jsval.Value = jsval.Null

	if p.skipSymbol("with") {
		withContext = true
	} else if p.skipSymbol("without") {
		withContext = false
	}

	if withContext != jsval.Null {
		if !p.skipSymbol("context") {
			p.failAt("parseFrom: expected context after with/without", tok.Lineno, tok.Colno)
		}
	}

	return withContext
}

func (p *Parser) parseImport() ast.Node {
	importTok := p.peekToken()
	if !p.skipSymbol("import") {
		p.failAt("parseImport: expected import", importTok.Lineno, importTok.Colno)
	}

	template := p.parseExpression()

	if !p.skipSymbol("as") {
		p.failAt("parseImport: expected \"as\" keyword", importTok.Lineno, importTok.Colno)
	}

	target := p.parseExpression()
	withContext := p.parseWithContext()
	node := &ast.Import{
		Base:        ast.Base{Lineno: importTok.Lineno, Colno: importTok.Colno},
		Template:    template,
		Target:      target,
		WithContext: withContext,
	}

	p.advanceAfterBlockEnd(importTok.Value)

	return node
}

func (p *Parser) parseFrom() ast.Node {
	fromTok := p.peekToken()
	if !p.skipSymbol("from") {
		p.fail("parseFrom: expected from")
	}

	template := p.parseExpression()

	if !p.skipSymbol("import") {
		p.failAt("parseFrom: expected import", fromTok.Lineno, fromTok.Colno)
	}

	names := ast.NewList(ast.KindNodeList, 0, 0)
	var withContext jsval.Value = jsval.Undefined

	for {
		nextTok := p.peekToken()
		if nextTok == nil {
			throwNullRead("type")
		}
		if nextTok.Type == lexer.TokenBlockEnd {
			if len(names.Children) == 0 {
				p.failAt("parseFrom: Expected at least one import name", fromTok.Lineno, fromTok.Colno)
			}

			// The block end is consumed here, so whitespace control has to be
			// handled here too.
			if strings.HasPrefix(nextTok.Value, "-") {
				p.dropLeadingWhitespace = true
			}

			p.nextToken(false)
			break
		}

		if len(names.Children) > 0 && !p.skip(lexer.TokenComma) {
			p.failAt("parseFrom: expected comma", fromTok.Lineno, fromTok.Colno)
		}

		name := p.parsePrimary(false)
		sym, ok := name.(*ast.Symbol)
		if ok && strings.HasPrefix(sym.Value, "_") {
			lineno, colno := name.Pos()
			p.failAt("parseFrom: names starting with an underscore cannot be imported", lineno, colno)
		}

		if p.skipSymbol("as") {
			alias := p.parsePrimary(false)
			lineno, colno := name.Pos()
			names.AddChild(&ast.Pair{Base: ast.Base{Lineno: lineno, Colno: colno}, Key: name, Value: alias})
		} else {
			names.AddChild(name)
		}

		withContext = p.parseWithContext()
	}

	return &ast.FromImport{
		Base:        ast.Base{Lineno: fromTok.Lineno, Colno: fromTok.Colno},
		Template:    template,
		Names:       names,
		WithContext: withContext,
	}
}

func (p *Parser) parseBlock() ast.Node {
	tag := p.peekToken()
	if !p.skipSymbol("block") {
		p.failAt("parseBlock: expected block", tag.Lineno, tag.Colno)
	}

	node := &ast.Block{Base: ast.Base{Lineno: tag.Lineno, Colno: tag.Colno}}

	node.Name = p.parsePrimary(false)
	sym, ok := node.Name.(*ast.Symbol)
	if !ok {
		p.failAt("parseBlock: variable name expected", tag.Lineno, tag.Colno)
	}

	p.advanceAfterBlockEnd(tag.Value)

	node.Body = p.parseUntilBlocks("endblock")
	p.skipSymbol("endblock")
	p.skipSymbol(sym.Value)

	tok := p.peekToken()
	if tok == nil {
		p.fail("parseBlock: expected endblock, got end of file")
	}

	p.advanceAfterBlockEnd(tok.Value)

	return node
}

func (p *Parser) parseExtends() ast.Node {
	tag := p.peekToken()
	if !p.skipSymbol("extends") {
		p.fail("parseTemplateRef: expected extends")
	}

	node := &ast.Extends{Base: ast.Base{Lineno: tag.Lineno, Colno: tag.Colno}}
	node.Template = p.parseExpression()

	p.advanceAfterBlockEnd(tag.Value)
	return node
}

func (p *Parser) parseInclude() ast.Node {
	tag := p.peekToken()
	if !p.skipSymbol("include") {
		p.fail("parseInclude: expected include")
	}

	node := &ast.Include{Base: ast.Base{Lineno: tag.Lineno, Colno: tag.Colno}, IgnoreMissing: jsval.Null}
	node.Template = p.parseExpression()

	if p.skipSymbol("ignore") && p.skipSymbol("missing") {
		node.IgnoreMissing = true
	}

	p.advanceAfterBlockEnd(tag.Value)
	return node
}

func (p *Parser) parseIf() ast.Node {
	tag := p.peekToken()
	node := &ast.If{Base: ast.Base{Lineno: tag.Lineno, Colno: tag.Colno}}

	switch {
	case p.skipSymbol("if"), p.skipSymbol("elif"), p.skipSymbol("elseif"):
	case p.skipSymbol("ifAsync"):
		node.Async = true
	default:
		p.failAt("parseIf: expected if, elif, or elseif", tag.Lineno, tag.Colno)
	}

	node.Cond = p.parseExpression()
	p.advanceAfterBlockEnd(tag.Value)

	node.Body = p.parseUntilBlocks("elif", "elseif", "else", "endif")
	tok := p.peekToken()

	value := ""
	if tok != nil {
		value = tok.Value
	}
	switch value {
	case "elseif", "elif":
		node.Else = p.parseIf()
	case "else":
		p.advanceAfterBlockEnd("")
		node.Else = p.parseUntilBlocks("endif")
		p.advanceAfterBlockEnd("")
	case "endif":
		node.Else = nil
		p.advanceAfterBlockEnd("")
	default:
		p.fail("parseIf: expected elif, else, or endif, got end of file")
	}

	return node
}

func (p *Parser) parseSet() ast.Node {
	tag := p.peekToken()
	if !p.skipSymbol("set") {
		p.failAt("parseSet: expected set", tag.Lineno, tag.Colno)
	}

	node := &ast.Set{Base: ast.Base{Lineno: tag.Lineno, Colno: tag.Colno}}

	for {
		target := p.parsePrimary(false)
		if target == nil {
			break
		}
		node.Targets = append(node.Targets, target)
		if !p.skip(lexer.TokenComma) {
			break
		}
	}

	if !p.skipValue(lexer.TokenOperator, "=") {
		if !p.skip(lexer.TokenBlockEnd) {
			p.failAt("parseSet: expected = or block end in set tag", tag.Lineno, tag.Colno)
		} else {
			node.Body = &ast.Capture{
				Base: ast.Base{Lineno: tag.Lineno, Colno: tag.Colno},
				Body: p.parseUntilBlocks("endset"),
			}
			node.Value = nil
			p.advanceAfterBlockEnd("")
		}
	} else {
		node.Value = p.parseExpression()
		p.advanceAfterBlockEnd(tag.Value)
	}

	return node
}

func (p *Parser) parseSwitch() ast.Node {
	const (
		switchStart = "switch"
		switchEnd   = "endswitch"
		caseStart   = "case"
		caseDefault = "default"
	)

	tag := p.peekToken()

	if !p.skipSymbol(switchStart) && !p.skipSymbol(caseStart) && !p.skipSymbol(caseDefault) {
		p.failAt("parseSwitch: expected \"switch,\" \"case\" or \"default\"", tag.Lineno, tag.Colno)
	}

	expr := p.parseExpression()

	// Advance until the start of a case, a default case or an endswitch.
	p.advanceAfterBlockEnd(switchStart)
	p.parseUntilBlocks(caseStart, caseDefault, switchEnd)

	tok := p.peekToken()

	var cases []ast.Node
	var defaultCase ast.Node

	for {
		p.skipSymbol(caseStart)
		cond := p.parseExpression()
		p.advanceAfterBlockEnd(switchStart)
		body := p.parseUntilBlocks(caseStart, caseDefault, switchEnd)
		cases = append(cases, &ast.Case{Cond: cond, Body: body})
		tok = p.peekToken()
		if tok == nil || tok.Value != caseStart {
			break
		}
	}

	if tok == nil {
		throwNullRead("value")
	}
	switch tok.Value {
	case caseDefault:
		p.advanceAfterBlockEnd("")
		defaultCase = p.parseUntilBlocks(switchEnd)
		p.advanceAfterBlockEnd("")
	case switchEnd:
		p.advanceAfterBlockEnd("")
	default:
		p.fail("parseSwitch: expected \"case,\" \"default\" or \"endswitch,\" got EOF.")
	}

	return &ast.Switch{
		Base:    ast.Base{Lineno: tag.Lineno, Colno: tag.Colno},
		Expr:    expr,
		Cases:   cases,
		Default: defaultCase,
	}
}

func (p *Parser) parseStatement() ast.Node {
	tok := p.peekToken()
	if tok == nil {
		throwNullRead("type")
	}

	if tok.Type != lexer.TokenSymbol {
		p.failAt("tag name expected", tok.Lineno, tok.Colno)
	}

	for _, name := range p.breakOnBlocks {
		if name == tok.Value {
			return nil
		}
	}

	switch tok.Value {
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
	p.failAt("unknown block tag: "+tok.Value, tok.Lineno, tok.Colno)
	return nil
}

func (p *Parser) parseRaw(tagName string) ast.Node {
	endTagName := "end" + tagName
	rawLevel := 1
	str := ""

	// Skip the opening raw token, keeping it for the line and column numbers.
	begun := p.advanceAfterBlockEnd("")

	// The original tests the nesting level after looking for the next tag, so
	// the tag that closes the block is consumed by the last, idle look.
	for {
		all, pre, blockName, ok := p.tokens.ExtractRawBlock(tagName, endTagName)
		if !ok || rawLevel <= 0 {
			break
		}

		if blockName == tagName {
			rawLevel++
		} else if blockName == endTagName {
			rawLevel--
		}

		if rawLevel == 0 {
			// Exclude the closing tag and move back to its start.
			str += pre
			p.tokens.BackN(lexer.U16Len(all) - lexer.U16Len(pre))
		} else {
			str += all
		}
	}

	return ast.NewList(ast.KindOutput, begun.Lineno, begun.Colno,
		&ast.Literal{
			Base:         ast.Base{Lineno: begun.Lineno, Colno: begun.Colno},
			Value:        str,
			TemplateData: true,
		})
}

func (p *Parser) parsePostfix(node ast.Node) ast.Node {
	tok := p.peekToken()

	for tok != nil {
		switch {
		case tok.Type == lexer.TokenLeftParen:
			// A function call.
			node = &ast.FunCall{
				Base: ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
				Name: node,
				Args: p.parseSignature(false, false),
			}
		case tok.Type == lexer.TokenLeftBracket:
			lookup := p.parseAggregate()
			list, _ := lookup.(*ast.List)
			if list != nil && len(list.Children) > 1 {
				p.fail("invalid index")
			}
			var val ast.Node
			if list != nil && len(list.Children) > 0 {
				val = list.Children[0]
			}
			node = &ast.LookupVal{
				Base:   ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
				Target: node,
				Val:    val,
			}
		case tok.Type == lexer.TokenOperator && tok.Value == ".":
			p.nextToken(false)
			val := p.nextToken(false)

			if val == nil {
				throwNullRead("type")
			}
			if val.Type != lexer.TokenSymbol {
				p.failAt("expected name as lookup value, got "+val.Value, val.Lineno, val.Colno)
			}

			// The name is a literal string, not a variable reference.
			lookup := &ast.Literal{Base: ast.Base{Lineno: val.Lineno, Colno: val.Colno}, Value: val.Value}

			node = &ast.LookupVal{
				Base:   ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
				Target: node,
				Val:    lookup,
			}
		default:
			return node
		}

		tok = p.peekToken()
	}

	return node
}

func (p *Parser) parseExpression() ast.Node {
	return p.parseInlineIf()
}

func (p *Parser) parseInlineIf() ast.Node {
	node := p.parseOr()
	if p.skipSymbol("if") {
		condNode := p.parseOr()
		bodyNode := node
		lineno, colno := node.Pos()
		inline := &ast.InlineIf{Base: ast.Base{Lineno: lineno, Colno: colno}}
		inline.Body = bodyNode
		inline.Cond = condNode
		if p.skipSymbol("else") {
			inline.Else = p.parseOr()
		} else {
			inline.Else = nil
		}
		node = inline
	}
	return node
}

func (p *Parser) binOp(op ast.BinOpKind, left, right ast.Node) ast.Node {
	lineno, colno := left.Pos()
	return &ast.BinOp{Base: ast.Base{Lineno: lineno, Colno: colno}, Op: op, Left: left, Right: right}
}

func (p *Parser) parseOr() ast.Node {
	node := p.parseAnd()
	for p.skipSymbol("or") {
		node = p.binOp(ast.OpOr, node, p.parseAnd())
	}
	return node
}

func (p *Parser) parseAnd() ast.Node {
	node := p.parseNot()
	for p.skipSymbol("and") {
		node = p.binOp(ast.OpAnd, node, p.parseNot())
	}
	return node
}

func (p *Parser) parseNot() ast.Node {
	tok := p.peekToken()
	if p.skipSymbol("not") {
		return &ast.UnaryOp{
			Base:   ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
			Op:     ast.UnaryNot,
			Target: p.parseNot(),
		}
	}
	return p.parseIn()
}

func (p *Parser) parseIn() ast.Node {
	node := p.parseIs()
	for {
		// Check whether the next token is "not".
		tok := p.nextToken(false)
		if tok == nil {
			break
		}
		invert := tok.Type == lexer.TokenSymbol && tok.Value == "not"
		if !invert {
			p.pushToken(tok)
		}
		if p.skipSymbol("in") {
			node = p.binOp(ast.OpIn, node, p.parseIs())
			if invert {
				lineno, colno := node.Pos()
				node = &ast.UnaryOp{Base: ast.Base{Lineno: lineno, Colno: colno}, Op: ast.UnaryNot, Target: node}
			}
		} else {
			// A "not" that was not followed by "in" goes back.
			if invert {
				p.pushToken(tok)
			}
			break
		}
	}
	return node
}

func (p *Parser) parseIs() ast.Node {
	node := p.parseCompare()
	if p.skipSymbol("is") {
		not := p.skipSymbol("not")
		node = p.binOp(ast.OpIs, node, p.parseCompare())
		if not {
			lineno, colno := node.Pos()
			node = &ast.UnaryOp{Base: ast.Base{Lineno: lineno, Colno: colno}, Op: ast.UnaryNot, Target: node}
		}
	}
	return node
}

var compareOps = []string{"==", "===", "!=", "!==", "<", ">", "<=", ">="}

func (p *Parser) parseCompare() ast.Node {
	expr := p.parseConcat()
	var ops []ast.Node

	for {
		tok := p.nextToken(false)
		if tok == nil {
			break
		}
		if contains(compareOps, tok.Value) {
			ops = append(ops, &ast.CompareOperand{
				Base: ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
				Expr: p.parseConcat(),
				Type: tok.Value,
			})
		} else {
			p.pushToken(tok)
			break
		}
	}

	if len(ops) > 0 {
		lineno, colno := ops[0].Pos()
		return &ast.Compare{Base: ast.Base{Lineno: lineno, Colno: colno}, Expr: expr, Ops: ops}
	}
	return expr
}

func (p *Parser) parseConcat() ast.Node {
	node := p.parseAdd()
	for p.skipValue(lexer.TokenTilde, "~") {
		node = p.binOp(ast.OpConcat, node, p.parseAdd())
	}
	return node
}

func (p *Parser) parseAdd() ast.Node {
	node := p.parseSub()
	for p.skipValue(lexer.TokenOperator, "+") {
		node = p.binOp(ast.OpAdd, node, p.parseSub())
	}
	return node
}

func (p *Parser) parseSub() ast.Node {
	node := p.parseMul()
	for p.skipValue(lexer.TokenOperator, "-") {
		node = p.binOp(ast.OpSub, node, p.parseMul())
	}
	return node
}

func (p *Parser) parseMul() ast.Node {
	node := p.parseDiv()
	for p.skipValue(lexer.TokenOperator, "*") {
		node = p.binOp(ast.OpMul, node, p.parseDiv())
	}
	return node
}

func (p *Parser) parseDiv() ast.Node {
	node := p.parseFloorDiv()
	for p.skipValue(lexer.TokenOperator, "/") {
		node = p.binOp(ast.OpDiv, node, p.parseFloorDiv())
	}
	return node
}

func (p *Parser) parseFloorDiv() ast.Node {
	node := p.parseMod()
	for p.skipValue(lexer.TokenOperator, "//") {
		node = p.binOp(ast.OpFloorDiv, node, p.parseMod())
	}
	return node
}

func (p *Parser) parseMod() ast.Node {
	node := p.parsePow()
	for p.skipValue(lexer.TokenOperator, "%") {
		node = p.binOp(ast.OpMod, node, p.parsePow())
	}
	return node
}

func (p *Parser) parsePow() ast.Node {
	node := p.parseUnary(false)
	for p.skipValue(lexer.TokenOperator, "**") {
		node = p.binOp(ast.OpPow, node, p.parseUnary(false))
	}
	return node
}

func (p *Parser) parseUnary(noFilters bool) ast.Node {
	tok := p.peekToken()
	var node ast.Node

	switch {
	case p.skipValue(lexer.TokenOperator, "-"):
		node = &ast.UnaryOp{
			Base:   ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
			Op:     ast.UnaryNeg,
			Target: p.parseUnary(true),
		}
	case p.skipValue(lexer.TokenOperator, "+"):
		node = &ast.UnaryOp{
			Base:   ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
			Op:     ast.UnaryPos,
			Target: p.parseUnary(true),
		}
	default:
		node = p.parsePrimary(false)
	}

	if !noFilters {
		node = p.parseFilter(node)
	}

	return node
}

func (p *Parser) parsePrimary(noPostfix bool) ast.Node {
	tok := p.nextToken(false)
	var val jsval.Value
	var node ast.Node

	if tok == nil {
		p.fail("expected expression, got end of file")
	}

	switch tok.Type {
	case lexer.TokenString:
		val = tok.Value
	case lexer.TokenInt:
		val = jsval.ParseIntJS(tok.Value, 10)
	case lexer.TokenFloat:
		val = jsval.ParseFloatJS(tok.Value)
	case lexer.TokenBoolean:
		switch tok.Value {
		case "true":
			val = true
		case "false":
			val = false
		default:
			p.failAt("invalid boolean: "+tok.Value, tok.Lineno, tok.Colno)
		}
	case lexer.TokenNone:
		val = jsval.Null
	case lexer.TokenRegex:
		val = jsval.NewRegExp(tok.RegexBody, tok.RegexFlags)
	}

	switch {
	case val != nil:
		node = &ast.Literal{Base: ast.Base{Lineno: tok.Lineno, Colno: tok.Colno}, Value: val}
	case tok.Type == lexer.TokenSymbol:
		node = &ast.Symbol{Base: ast.Base{Lineno: tok.Lineno, Colno: tok.Colno}, Value: tok.Value}
	default:
		// It may be an aggregate type, so the delimiter goes back.
		p.pushToken(tok)
		node = p.parseAggregate()
	}

	if !noPostfix && node != nil {
		node = p.parsePostfix(node)
	}

	if node != nil {
		return node
	}
	jserr.Throw(p.errorAt("unexpected token: "+tok.Value, tok.Lineno, tok.Colno))
	return nil
}

func (p *Parser) parseFilterName() *ast.Symbol {
	tok := p.expect(lexer.TokenSymbol)
	name := tok.Value

	for p.skipValue(lexer.TokenOperator, ".") {
		name += "." + p.expect(lexer.TokenSymbol).Value
	}

	return &ast.Symbol{Base: ast.Base{Lineno: tok.Lineno, Colno: tok.Colno}, Value: name}
}

func (p *Parser) parseFilterArgs(node ast.Node) []ast.Node {
	if p.peekTypeOrThrow() == lexer.TokenLeftParen {
		// Parse the arguments as a function call and take its arguments.
		call := p.parsePostfix(node)
		if funCall, ok := call.(*ast.FunCall); ok {
			if list, isList := funCall.Args.(*ast.List); isList {
				return list.Children
			}
		}
	}
	return nil
}

func (p *Parser) parseFilter(node ast.Node) ast.Node {
	for p.skip(lexer.TokenPipe) {
		name := p.parseFilterName()

		args := append([]ast.Node{node}, p.parseFilterArgs(node)...)
		node = &ast.Filter{
			Base: ast.Base{Lineno: name.Lineno, Colno: name.Colno},
			Name: name,
			Args: ast.NewList(ast.KindNodeList, name.Lineno, name.Colno, args...),
		}
	}

	return node
}

func (p *Parser) parseFilterStatement() ast.Node {
	filterTok := p.peekToken()
	if !p.skipSymbol("filter") {
		p.fail("parseFilterStatement: expected filter")
	}

	name := p.parseFilterName()
	args := p.parseFilterArgs(name)

	p.advanceAfterBlockEnd(filterTok.Value)
	body := &ast.Capture{
		Base: ast.Base{Lineno: name.Lineno, Colno: name.Colno},
		Body: p.parseUntilBlocks("endfilter"),
	}
	p.advanceAfterBlockEnd("")

	node := &ast.Filter{
		Base: ast.Base{Lineno: name.Lineno, Colno: name.Colno},
		Name: name,
		Args: ast.NewList(ast.KindNodeList, name.Lineno, name.Colno,
			append([]ast.Node{body}, args...)...),
	}

	return ast.NewList(ast.KindOutput, name.Lineno, name.Colno, node)
}

func (p *Parser) parseAggregate() ast.Node {
	if p.jinjaCompat {
		return p.parseAggregateWithSlices()
	}
	return p.parseAggregatePlain()
}

// parseAggregateWithSlices is the aggregate parser the Jinja compatibility
// layer installs: when the usual parse fails it tries again, reading the
// brackets as a slice expression, and re-raises the first error when the
// expression turns out not to be a slice.
func (p *Parser) parseAggregateWithSlices() (result ast.Node) {
	origState := p.tokens.State()
	// Step back one, accounting for the opening bracket.
	origState.Colno--
	origState.Index--
	origPeeked := p.peeked

	firstErr := func() (err *jserr.Err) {
		defer func() {
			if r := recover(); r != nil {
				e, ok := r.(*jserr.Err)
				if !ok {
					panic(r)
				}
				err = e
			}
		}()
		result = p.parseAggregatePlain()
		return nil
	}()
	if firstErr == nil {
		return result
	}

	errState := p.tokens.State()
	errPeeked := p.peeked
	rethrow := func() {
		p.tokens.SetState(errState)
		p.peeked = errPeeked
		jserr.Throw(firstErr)
	}

	p.tokens.SetState(origState)
	p.peeked = nil
	_ = origPeeked

	tok := p.peekToken()
	if tok == nil || tok.Type != lexer.TokenLeftBracket {
		rethrow()
	}
	p.nextToken(false)

	node := &ast.Slice{
		Base:  ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
		Start: &ast.Literal{Base: ast.Base{Lineno: tok.Lineno, Colno: tok.Colno}, Value: jsval.Null},
		Stop:  &ast.Literal{Base: ast.Base{Lineno: tok.Lineno, Colno: tok.Colno}, Value: jsval.Null},
		Step:  &ast.Literal{Base: ast.Base{Lineno: tok.Lineno, Colno: tok.Colno}, Value: float64(1)},
	}
	fields := []*ast.Node{&node.Start, &node.Stop, &node.Step}

	// Without a colon the brackets hold an index, not a slice.
	isSlice := false

	for i := 0; i <= len(fields); i++ {
		if p.skip(lexer.TokenRightBracket) {
			break
		}
		if i == len(fields) {
			if isSlice {
				p.failAt("parseSlice: too many slice components", tok.Lineno, tok.Colno)
			}
			break
		}
		if p.skip(lexer.TokenColon) {
			isSlice = true
		} else {
			*fields[i] = p.parseExpression()
			isSlice = p.skip(lexer.TokenColon) || isSlice
		}
	}
	if !isSlice {
		rethrow()
	}
	return ast.NewList(ast.KindArray, tok.Lineno, tok.Colno, node)
}

func (p *Parser) parseAggregatePlain() ast.Node {
	tok := p.nextToken(false)
	if tok == nil {
		return nil
	}
	var node *ast.List

	switch tok.Type {
	case lexer.TokenLeftParen:
		node = ast.NewList(ast.KindGroup, tok.Lineno, tok.Colno)
	case lexer.TokenLeftBracket:
		node = ast.NewList(ast.KindArray, tok.Lineno, tok.Colno)
	case lexer.TokenLeftCurly:
		node = ast.NewList(ast.KindDict, tok.Lineno, tok.Colno)
	default:
		return nil
	}

	for {
		typ := p.peekTypeOrThrow()
		if typ == lexer.TokenRightParen || typ == lexer.TokenRightBracket || typ == lexer.TokenRightCurly {
			p.nextToken(false)
			break
		}

		if len(node.Children) > 0 {
			if !p.skip(lexer.TokenComma) {
				p.failAt("parseAggregate: expected comma after expression", tok.Lineno, tok.Colno)
			}
		}

		if node.Kind == ast.KindDict {
			key := p.parsePrimary(false)

			// Dictionaries expect a key and a value separated by a colon.
			if !p.skip(lexer.TokenColon) {
				p.failAt("parseAggregate: expected colon after dict key", tok.Lineno, tok.Colno)
			}

			value := p.parseExpression()
			lineno, colno := key.Pos()
			node.AddChild(&ast.Pair{Base: ast.Base{Lineno: lineno, Colno: colno}, Key: key, Value: value})
		} else {
			node.AddChild(p.parseExpression())
		}
	}

	return node
}

func (p *Parser) parseSignature(tolerant, noParens bool) ast.Node {
	tok := p.peekToken()
	if tok == nil {
		throwNullRead("type")
	}
	if !noParens && tok.Type != lexer.TokenLeftParen {
		if tolerant {
			return nil
		}
		p.failAt("expected arguments", tok.Lineno, tok.Colno)
	}

	if tok.Type == lexer.TokenLeftParen {
		tok = p.nextToken(false)
	}

	args := ast.NewList(ast.KindNodeList, tok.Lineno, tok.Colno)
	kwargs := ast.NewList(ast.KindKeywordArgs, tok.Lineno, tok.Colno)
	checkComma := false

	for {
		tok = p.peekToken()
		if tok == nil {
			throwNullRead("type")
		}
		if !noParens && tok.Type == lexer.TokenRightParen {
			p.nextToken(false)
			break
		} else if noParens && tok.Type == lexer.TokenBlockEnd {
			break
		}

		if checkComma && !p.skip(lexer.TokenComma) {
			p.failAt("parseSignature: expected comma after expression", tok.Lineno, tok.Colno)
		} else {
			arg := p.parseExpression()

			if p.skipValue(lexer.TokenOperator, "=") {
				lineno, colno := arg.Pos()
				kwargs.AddChild(&ast.Pair{
					Base:  ast.Base{Lineno: lineno, Colno: colno},
					Key:   arg,
					Value: p.parseExpression(),
				})
			} else {
				args.AddChild(arg)
			}
		}

		checkComma = true
	}

	if len(kwargs.Children) > 0 {
		args.AddChild(kwargs)
	}

	return args
}

func (p *Parser) parseUntilBlocks(blockNames ...string) ast.Node {
	prev := p.breakOnBlocks
	p.breakOnBlocks = blockNames

	ret := p.parse()

	p.breakOnBlocks = prev
	return ret
}

func (p *Parser) parseNodes() []ast.Node {
	var buf []ast.Node

	for tok := p.nextToken(false); tok != nil; tok = p.nextToken(false) {
		switch tok.Type {
		case lexer.TokenData:
			data := tok.Value
			nextToken := p.peekToken()
			nextVal := ""
			if nextToken != nil {
				nextVal = nextToken.Value
			}

			// A trailing "-" on the previous tag trims the leading whitespace
			// of this data.
			if p.dropLeadingWhitespace {
				data = trimLeadingSpace(data)
				p.dropLeadingWhitespace = false
			}

			// The same for a "-" at the start of the next tag.
			if nextToken != nil &&
				((nextToken.Type == lexer.TokenBlockStart &&
					charAt(nextVal, lexer.U16Len(nextVal)-1) == "-") ||
					(nextToken.Type == lexer.TokenVariableStart &&
						charAt(nextVal, lexer.U16Len(p.tokens.Tags.VariableStart)) == "-") ||
					(nextToken.Type == lexer.TokenComment &&
						charAt(nextVal, lexer.U16Len(p.tokens.Tags.CommentStart)) == "-")) {
				data = trimTrailingSpace(data)
			}

			buf = append(buf, ast.NewList(ast.KindOutput, tok.Lineno, tok.Colno,
				&ast.Literal{
					Base:         ast.Base{Lineno: tok.Lineno, Colno: tok.Colno},
					Value:        data,
					TemplateData: true,
				}))
		case lexer.TokenBlockStart:
			p.dropLeadingWhitespace = false
			n := p.parseStatement()
			if n == nil {
				return buf
			}
			buf = append(buf, n)
		case lexer.TokenVariableStart:
			e := p.parseExpression()
			p.dropLeadingWhitespace = false
			p.advanceAfterVariableEnd()
			buf = append(buf, ast.NewList(ast.KindOutput, tok.Lineno, tok.Colno, e))
		case lexer.TokenComment:
			p.dropLeadingWhitespace = charAt(tok.Value,
				lexer.U16Len(tok.Value)-lexer.U16Len(p.tokens.Tags.CommentEnd)-1) == "-"
		default:
			p.failAt("Unexpected token at top-level: "+string(tok.Type), tok.Lineno, tok.Colno)
		}
	}

	return buf
}

func (p *Parser) parse() ast.Node {
	return ast.NewList(ast.KindNodeList, 0, 0, p.parseNodes()...)
}

func (p *Parser) parseAsRoot() ast.Node {
	return ast.NewList(ast.KindRoot, 0, 0, p.parseNodes()...)
}

// charAt returns the UTF-16 code unit of s at index i as a string, or "" when
// the index is out of range, like String.prototype.charAt.
func charAt(s string, i int) string {
	c, ok := jsval.U16At(s, i)
	if !ok {
		return ""
	}
	return c
}

// trimLeadingSpace removes the leading whitespace, the /^\s*/ of the original.
func trimLeadingSpace(s string) string {
	return strings.TrimLeft(s, jsSpace)
}

// trimTrailingSpace removes the trailing whitespace, the /\s*$/ of the
// original.
func trimTrailingSpace(s string) string {
	return strings.TrimRight(s, jsSpace)
}

const jsSpace = " \t\n\v\f\r\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// peekTypeOrThrow returns the type of the next token, raising the error the
// original raises when it reads a property of a missing token.
func (p *Parser) peekTypeOrThrow() lexer.TokenType {
	tok := p.peekToken()
	if tok == nil {
		throwNullRead("type")
	}
	return tok.Type
}

// throwNullRead raises the TypeError V8 produces when the original reads a
// property of a token that is not there.
func throwNullRead(prop string) {
	jserr.ThrowType("Cannot read properties of null (reading '%s')", prop)
}

// nameValue returns the string an import name holds, raising the error the
// original raises for names that are not strings.
func nameValue(n ast.Node) string {
	switch node := n.(type) {
	case *ast.Symbol:
		return node.Value
	case *ast.Literal:
		if s, ok := node.Value.(string); ok {
			return s
		}
	}
	jserr.ThrowType("name.value.charAt is not a function")
	return ""
}
