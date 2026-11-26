package jinja

import (
	"sort"
	"strings"
)

var statementKeywords = map[string]bool{
	"for": true, "if": true, "block": true, "extends": true, "print": true, "macro": true,
	"include": true, "from": true, "import": true, "set": true, "with": true, "autoescape": true,
}

var compareOperators = map[string]bool{
	tEq: true, tNe: true, tLt: true, tLteq: true, tGt: true, tGteq: true,
}

var mathNodes = map[string]string{
	tAdd: "add", tSub: "sub", tMul: "mul", tDiv: "div", tFloorDiv: "floordiv", tMod: "mod",
}

type parser struct {
	env           *Environment
	stream        *tokenStream
	name          string
	extensions    map[string]func(*parser) ([]node, error)
	tagStack      []string
	endTokenStack [][]string
}

func newParser(env *Environment, source, name string) (*parser, error) {
	lex := env.lexer()
	raw, err := lex.tokeniter(source, name)
	if err != nil {
		return nil, err
	}
	tokens, err := lex.wrap(raw, name)
	if err != nil {
		return nil, err
	}
	p := &parser{env: env, stream: newTokenStream(tokens, name), name: name,
		extensions: map[string]func(*parser) ([]node, error){}}
	for _, ext := range env.extensionList() {
		for _, tag := range ext.tags {
			p.extensions[tag] = ext.parse
		}
	}
	return p, nil
}

func (p *parser) fail(msg string, lineno int) error {
	return syntaxError("TemplateSyntaxError", msg, lineno, p.name)
}

func (p *parser) failAssert(msg string, lineno int) error {
	return syntaxError("TemplateAssertionError", msg, lineno, p.name)
}

func (p *parser) curLine() int { return p.stream.current.lineno }

func (p *parser) expect(expr string) (token, error) {
	if !p.stream.current.test(expr) {
		desc := describeTokenExpr(expr)
		if p.stream.current.typ == tEOF {
			return token{}, p.fail("unexpected end of template, expected "+reprStr(desc)+".", p.stream.current.lineno)
		}
		return token{}, p.fail("expected token "+reprStr(desc)+", got "+reprStr(p.stream.current.describe()), p.stream.current.lineno)
	}
	return p.stream.next(), nil
}

func (p *parser) failUTEOF(name string, hasName bool, endTokenStack [][]string, lineno int) error {
	expected := map[string]bool{}
	for _, exprs := range endTokenStack {
		for _, e := range exprs {
			expected[describeTokenExpr(e)] = true
		}
	}
	currentlyLooking := ""
	if len(endTokenStack) > 0 {
		last := endTokenStack[len(endTokenStack)-1]
		parts := make([]string, 0, len(last))
		for _, e := range last {
			parts = append(parts, reprStr(describeTokenExpr(e)))
		}
		currentlyLooking = strings.Join(parts, " or ")
	}
	var message []string
	if !hasName {
		message = append(message, "Unexpected end of template.")
	} else {
		message = append(message, "Encountered unknown tag "+reprStr(name)+".")
	}
	if currentlyLooking != "" {
		if hasName && expected[name] {
			message = append(message, "You probably made a nesting mistake. Jinja is expecting this tag,"+
				" but currently looking for "+currentlyLooking+".")
		} else {
			message = append(message, "Jinja was looking for the following tags: "+currentlyLooking+".")
		}
	}
	if len(p.tagStack) > 0 {
		message = append(message, "The innermost block that needs to be closed is "+
			reprStr(p.tagStack[len(p.tagStack)-1])+".")
	}
	return p.fail(strings.Join(message, " "), lineno)
}

func (p *parser) failUnknownTag(name string, lineno int) error {
	return p.failUTEOF(name, true, p.endTokenStack, lineno)
}

func (p *parser) failEOF(endTokens []string, lineno int) error {
	stack := append([][]string{}, p.endTokenStack...)
	if endTokens != nil {
		stack = append(stack, endTokens)
	}
	return p.failUTEOF("", false, stack, lineno)
}

func (p *parser) isTupleEnd(extraEndRules []string) bool {
	switch p.stream.current.typ {
	case tVariableEnd, tBlockEnd, tRparen:
		return true
	}
	for _, r := range extraEndRules {
		if p.stream.current.test(r) {
			return true
		}
	}
	return false
}

func (p *parser) parseStatement() ([]node, error) {
	tok := p.stream.current
	if tok.typ != tName {
		return nil, p.fail("tag name expected", tok.lineno)
	}
	p.tagStack = append(p.tagStack, tok.sval)
	popTag := true
	defer func() {
		if popTag {
			p.tagStack = p.tagStack[:len(p.tagStack)-1]
		}
	}()
	if statementKeywords[tok.sval] {
		var n node
		var err error
		switch tok.sval {
		case "for":
			n, err = p.parseFor()
		case "if":
			n, err = p.parseIf()
		case "block":
			n, err = p.parseBlock()
		case "extends":
			n, err = p.parseExtends()
		case "print":
			n, err = p.parsePrint()
		case "macro":
			n, err = p.parseMacro()
		case "include":
			n, err = p.parseInclude()
		case "from":
			n, err = p.parseFrom()
		case "import":
			n, err = p.parseImport()
		case "set":
			n, err = p.parseSet()
		case "with":
			n, err = p.parseWith()
		case "autoescape":
			n, err = p.parseAutoescape()
		}
		if err != nil {
			return nil, err
		}
		return []node{n}, nil
	}
	if tok.sval == "call" {
		n, err := p.parseCallBlock()
		if err != nil {
			return nil, err
		}
		return []node{n}, nil
	}
	if tok.sval == "filter" {
		n, err := p.parseFilterBlock()
		if err != nil {
			return nil, err
		}
		return []node{n}, nil
	}
	if ext, ok := p.extensions[tok.sval]; ok {
		return ext(p)
	}
	p.tagStack = p.tagStack[:len(p.tagStack)-1]
	popTag = false
	return nil, p.failUnknownTag(tok.sval, tok.lineno)
}

func (p *parser) parseStatements(endTokens []string, dropNeedle bool) ([]node, error) {
	p.stream.skipIf(tColon)
	if _, err := p.expect(tBlockEnd); err != nil {
		return nil, err
	}
	result, err := p.subparse(endTokens)
	if err != nil {
		return nil, err
	}
	if p.stream.current.typ == tEOF {
		return nil, p.failEOF(endTokens, p.stream.current.lineno)
	}
	if dropNeedle {
		p.stream.next()
	}
	return result, nil
}

func (p *parser) parseSet() (node, error) {
	lineno := p.stream.next().lineno
	target, err := p.parseAssignTarget(true, false, nil, true)
	if err != nil {
		return nil, err
	}
	if p.stream.skipIf(tAssign) {
		expr, err := p.parseTuple(false, true, nil, false, false)
		if err != nil {
			return nil, err
		}
		return &nAssign{base: pos(lineno), target: target, value: expr}, nil
	}
	filterNode, err := p.parseFilter(nil, false)
	if err != nil {
		return nil, err
	}
	body, err := p.parseStatements([]string{"name:endset"}, true)
	if err != nil {
		return nil, err
	}
	var f *nFilter
	if filterNode != nil {
		f = filterNode.(*nFilter)
	}
	return &nAssignBlock{base: pos(lineno), target: target, filter: f, body: body}, nil
}

func (p *parser) parseFor() (node, error) {
	tok, err := p.expect("name:for")
	if err != nil {
		return nil, err
	}
	lineno := tok.lineno
	target, err := p.parseAssignTarget(true, false, []string{"name:in"}, false)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("name:in"); err != nil {
		return nil, err
	}
	iter, err := p.parseTuple(false, false, []string{"name:recursive"}, false, false)
	if err != nil {
		return nil, err
	}
	var test node
	if p.stream.skipIf("name:if") {
		test, err = p.parseExpression(true)
		if err != nil {
			return nil, err
		}
	}
	recursive := p.stream.skipIf("name:recursive")
	body, err := p.parseStatements([]string{"name:endfor", "name:else"}, false)
	if err != nil {
		return nil, err
	}
	var elseBody []node
	if p.stream.next().sval != "endfor" {
		elseBody, err = p.parseStatements([]string{"name:endfor"}, true)
		if err != nil {
			return nil, err
		}
	}
	return &nFor{base: pos(lineno), target: target, iter: iter, body: body,
		elseBody: elseBody, test: test, recursive: recursive}, nil
}

func (p *parser) parseIf() (node, error) {
	tok, err := p.expect("name:if")
	if err != nil {
		return nil, err
	}
	result := &nIf{base: pos(tok.lineno)}
	cur := result
	for {
		cur.test, err = p.parseTuple(false, false, nil, false, false)
		if err != nil {
			return nil, err
		}
		cur.body, err = p.parseStatements([]string{"name:elif", "name:else", "name:endif"}, false)
		if err != nil {
			return nil, err
		}
		tok := p.stream.next()
		if tok.test("name:elif") {
			cur = &nIf{base: pos(p.stream.current.lineno)}
			result.elifs = append(result.elifs, cur)
			continue
		}
		if tok.test("name:else") {
			result.elseBody, err = p.parseStatements([]string{"name:endif"}, true)
			if err != nil {
				return nil, err
			}
		}
		break
	}
	return result, nil
}

func (p *parser) parseWith() (node, error) {
	lineno := p.stream.next().lineno
	n := &nWith{base: pos(lineno)}
	for p.stream.current.typ != tBlockEnd {
		if len(n.targets) > 0 {
			if _, err := p.expect(tComma); err != nil {
				return nil, err
			}
		}
		target, err := p.parseAssignTarget(true, false, nil, false)
		if err != nil {
			return nil, err
		}
		setCtx(target, "param")
		n.targets = append(n.targets, target)
		if _, err := p.expect(tAssign); err != nil {
			return nil, err
		}
		value, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		n.values = append(n.values, value)
	}
	body, err := p.parseStatements([]string{"name:endwith"}, true)
	if err != nil {
		return nil, err
	}
	n.body = body
	return n, nil
}

func (p *parser) parseAutoescape() (node, error) {
	lineno := p.stream.next().lineno
	expr, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	n := &nScopedEvalCtxModifier{base: pos(lineno),
		options: []*nKeyword{{base: pos(lineno), key: "autoescape", value: expr}}}
	body, err := p.parseStatements([]string{"name:endautoescape"}, true)
	if err != nil {
		return nil, err
	}
	n.body = body
	return &nScope{base: pos(lineno), body: []node{n}}, nil
}

func (p *parser) parseBlock() (node, error) {
	lineno := p.stream.next().lineno
	n := &nBlock{base: pos(lineno)}
	tok, err := p.expect(tName)
	if err != nil {
		return nil, err
	}
	n.name = tok.sval
	n.scoped = p.stream.skipIf("name:scoped")
	n.required = p.stream.skipIf("name:required")
	if p.stream.current.typ == tSub {
		return nil, p.fail("Block names in Jinja have to be valid Python identifiers and may not"+
			" contain hyphens, use an underscore instead.", p.curLine())
	}
	n.body, err = p.parseStatements([]string{"name:endblock"}, true)
	if err != nil {
		return nil, err
	}
	if n.required {
		for _, bodyNode := range n.body {
			out, ok := bodyNode.(*nOutput)
			if !ok {
				return nil, p.fail("Required blocks can only contain comments or whitespace", p.curLine())
			}
			for _, outputNode := range out.nodes {
				td, ok := outputNode.(*nTemplateData)
				if !ok || !strPredicate("isspace", td.data) {
					return nil, p.fail("Required blocks can only contain comments or whitespace", p.curLine())
				}
			}
		}
	}
	p.stream.skipIf("name:" + n.name)
	return n, nil
}

func (p *parser) parseExtends() (node, error) {
	lineno := p.stream.next().lineno
	tmpl, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	return &nExtends{base: pos(lineno), template: tmpl}, nil
}

func (p *parser) parseImportContext(def bool) (bool, error) {
	if (p.stream.current.test("name:with") || p.stream.current.test("name:without")) &&
		p.stream.look().test("name:context") {
		withContext := p.stream.next().sval == "with"
		p.stream.skip(1)
		return withContext, nil
	}
	return def, nil
}

func (p *parser) parseInclude() (node, error) {
	lineno := p.stream.next().lineno
	n := &nInclude{base: pos(lineno)}
	tmpl, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	n.template = tmpl
	if p.stream.current.test("name:ignore") && p.stream.look().test("name:missing") {
		n.ignoreMissing = true
		p.stream.skip(2)
	}
	n.withContext, err = p.parseImportContext(true)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseImport() (node, error) {
	lineno := p.stream.next().lineno
	n := &nImport{base: pos(lineno)}
	tmpl, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	n.template = tmpl
	if _, err := p.expect("name:as"); err != nil {
		return nil, err
	}
	target, err := p.parseAssignTarget(true, true, nil, false)
	if err != nil {
		return nil, err
	}
	n.target = target.(*nName).name
	n.withContext, err = p.parseImportContext(false)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseFrom() (node, error) {
	lineno := p.stream.next().lineno
	n := &nFromImport{base: pos(lineno)}
	tmpl, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	n.template = tmpl
	if _, err := p.expect("name:import"); err != nil {
		return nil, err
	}
	hasContext := false
	parseContext := func() bool {
		if (p.stream.current.sval == "with" || p.stream.current.sval == "without") &&
			p.stream.look().test("name:context") {
			n.withContext = p.stream.next().sval == "with"
			hasContext = true
			p.stream.skip(1)
			return true
		}
		return false
	}
	for {
		if len(n.names) > 0 {
			if _, err := p.expect(tComma); err != nil {
				return nil, err
			}
		}
		if p.stream.current.typ == tName {
			if parseContext() {
				break
			}
			target, err := p.parseAssignTarget(true, true, nil, false)
			if err != nil {
				return nil, err
			}
			tname := target.(*nName).name
			if strings.HasPrefix(tname, "_") {
				return nil, p.failAssert("names starting with an underline can not be imported", target.lineno())
			}
			if p.stream.skipIf("name:as") {
				alias, err := p.parseAssignTarget(true, true, nil, false)
				if err != nil {
					return nil, err
				}
				n.names = append(n.names, importName{name: tname, alias: alias.(*nName).name})
			} else {
				n.names = append(n.names, importName{name: tname, alias: tname})
			}
			if parseContext() || p.stream.current.typ != tComma {
				break
			}
		} else {
			if _, err := p.expect(tName); err != nil {
				return nil, err
			}
		}
	}
	if !hasContext {
		n.withContext = false
	}
	return n, nil
}

func (p *parser) parseSignature() ([]*nName, []node, error) {
	var args []*nName
	var defaults []node
	if _, err := p.expect(tLparen); err != nil {
		return nil, nil, err
	}
	for p.stream.current.typ != tRparen {
		if len(args) > 0 {
			if _, err := p.expect(tComma); err != nil {
				return nil, nil, err
			}
		}
		arg, err := p.parseAssignTarget(true, true, nil, false)
		if err != nil {
			return nil, nil, err
		}
		name := arg.(*nName)
		name.ctx = "param"
		if p.stream.skipIf(tAssign) {
			def, err := p.parseExpression(true)
			if err != nil {
				return nil, nil, err
			}
			defaults = append(defaults, def)
		} else if len(defaults) > 0 {
			return nil, nil, p.fail("non-default argument follows default argument", p.curLine())
		}
		args = append(args, name)
	}
	if _, err := p.expect(tRparen); err != nil {
		return nil, nil, err
	}
	return args, defaults, nil
}

func (p *parser) parseCallBlock() (node, error) {
	lineno := p.stream.next().lineno
	n := &nCallBlock{base: pos(lineno)}
	if p.stream.current.typ == tLparen {
		args, defaults, err := p.parseSignature()
		if err != nil {
			return nil, err
		}
		n.args, n.defaults = args, defaults
	}
	callNode, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	call, ok := callNode.(*nCall)
	if !ok {
		return nil, p.fail("expected call", lineno)
	}
	n.call = call
	n.body, err = p.parseStatements([]string{"name:endcall"}, true)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseFilterBlock() (node, error) {
	lineno := p.stream.next().lineno
	n := &nFilterBlock{base: pos(lineno)}
	f, err := p.parseFilter(nil, true)
	if err != nil {
		return nil, err
	}
	n.filter = f.(*nFilter)
	n.body, err = p.parseStatements([]string{"name:endfilter"}, true)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseMacro() (node, error) {
	lineno := p.stream.next().lineno
	n := &nMacro{base: pos(lineno)}
	target, err := p.parseAssignTarget(true, true, nil, false)
	if err != nil {
		return nil, err
	}
	n.name = target.(*nName).name
	args, defaults, err := p.parseSignature()
	if err != nil {
		return nil, err
	}
	n.args, n.defaults = args, defaults
	n.body, err = p.parseStatements([]string{"name:endmacro"}, true)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parsePrint() (node, error) {
	lineno := p.stream.next().lineno
	n := &nOutput{base: pos(lineno)}
	for p.stream.current.typ != tBlockEnd {
		if len(n.nodes) > 0 {
			if _, err := p.expect(tComma); err != nil {
				return nil, err
			}
		}
		expr, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		n.nodes = append(n.nodes, expr)
	}
	return n, nil
}

func (p *parser) parseAssignTarget(withTuple, nameOnly bool, extraEndRules []string, withNamespace bool) (node, error) {
	var target node
	if nameOnly {
		tok, err := p.expect(tName)
		if err != nil {
			return nil, err
		}
		target = &nName{base: pos(tok.lineno), name: tok.sval, ctx: "store"}
	} else {
		var err error
		if withTuple {
			target, err = p.parseTuple(true, true, extraEndRules, false, withNamespace)
		} else {
			target, err = p.parsePrimary(withNamespace)
		}
		if err != nil {
			return nil, err
		}
		setCtx(target, "store")
	}
	if !canAssign(target) {
		return nil, p.fail("can't assign to "+reprStr(nodeTypeName(target)), target.lineno())
	}
	return target, nil
}

func (p *parser) parseExpression(withCondexpr bool) (node, error) {
	if withCondexpr {
		return p.parseCondexpr()
	}
	return p.parseOr()
}

func (p *parser) parseCondexpr() (node, error) {
	lineno := p.curLine()
	expr1, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	for p.stream.skipIf("name:if") {
		expr2, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		var expr3 node
		if p.stream.skipIf("name:else") {
			expr3, err = p.parseCondexpr()
			if err != nil {
				return nil, err
			}
		}
		expr1 = &nCondExpr{base: pos(lineno), test: expr2, expr1: expr1, expr2: expr3}
		lineno = p.curLine()
	}
	return expr1, nil
}

func (p *parser) parseOr() (node, error) {
	lineno := p.curLine()
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.stream.skipIf("name:or") {
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &nBinOp{base: pos(lineno), op: "or", left: left, right: right}
		lineno = p.curLine()
	}
	return left, nil
}

func (p *parser) parseAnd() (node, error) {
	lineno := p.curLine()
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.stream.skipIf("name:and") {
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &nBinOp{base: pos(lineno), op: "and", left: left, right: right}
		lineno = p.curLine()
	}
	return left, nil
}

func (p *parser) parseNot() (node, error) {
	if p.stream.current.test("name:not") {
		lineno := p.stream.next().lineno
		inner, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &nUnaryOp{base: pos(lineno), op: "not", node: inner}, nil
	}
	return p.parseCompare()
}

func (p *parser) parseCompare() (node, error) {
	lineno := p.curLine()
	expr, err := p.parseMath1()
	if err != nil {
		return nil, err
	}
	var ops []*nOperand
	for {
		typ := p.stream.current.typ
		if compareOperators[typ] {
			p.stream.next()
			right, err := p.parseMath1()
			if err != nil {
				return nil, err
			}
			ops = append(ops, &nOperand{base: pos(lineno), op: typ, expr: right})
		} else if p.stream.skipIf("name:in") {
			right, err := p.parseMath1()
			if err != nil {
				return nil, err
			}
			ops = append(ops, &nOperand{base: pos(lineno), op: "in", expr: right})
		} else if p.stream.current.test("name:not") && p.stream.look().test("name:in") {
			p.stream.skip(2)
			right, err := p.parseMath1()
			if err != nil {
				return nil, err
			}
			ops = append(ops, &nOperand{base: pos(lineno), op: "notin", expr: right})
		} else {
			break
		}
		lineno = p.curLine()
	}
	if len(ops) == 0 {
		return expr, nil
	}
	return &nCompare{base: pos(lineno), expr: expr, ops: ops}, nil
}

func (p *parser) parseMath1() (node, error) {
	lineno := p.curLine()
	left, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	for p.stream.current.typ == tAdd || p.stream.current.typ == tSub {
		op := mathNodes[p.stream.current.typ]
		p.stream.next()
		right, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		left = &nBinOp{base: pos(lineno), op: op, left: left, right: right}
		lineno = p.curLine()
	}
	return left, nil
}

func (p *parser) parseConcat() (node, error) {
	lineno := p.curLine()
	args := []node{}
	first, err := p.parseMath2()
	if err != nil {
		return nil, err
	}
	args = append(args, first)
	for p.stream.current.typ == tTilde {
		p.stream.next()
		next, err := p.parseMath2()
		if err != nil {
			return nil, err
		}
		args = append(args, next)
	}
	if len(args) == 1 {
		return args[0], nil
	}
	return &nConcat{base: pos(lineno), nodes: args}, nil
}

func (p *parser) parseMath2() (node, error) {
	lineno := p.curLine()
	left, err := p.parsePow()
	if err != nil {
		return nil, err
	}
	for {
		typ := p.stream.current.typ
		if typ != tMul && typ != tDiv && typ != tFloorDiv && typ != tMod {
			break
		}
		op := mathNodes[typ]
		p.stream.next()
		right, err := p.parsePow()
		if err != nil {
			return nil, err
		}
		left = &nBinOp{base: pos(lineno), op: op, left: left, right: right}
		lineno = p.curLine()
	}
	return left, nil
}

func (p *parser) parsePow() (node, error) {
	lineno := p.curLine()
	left, err := p.parseUnary(true)
	if err != nil {
		return nil, err
	}
	for p.stream.current.typ == tPow {
		p.stream.next()
		right, err := p.parseUnary(true)
		if err != nil {
			return nil, err
		}
		left = &nBinOp{base: pos(lineno), op: "pow", left: left, right: right}
		lineno = p.curLine()
	}
	return left, nil
}

func (p *parser) parseUnary(withFilter bool) (node, error) {
	typ := p.stream.current.typ
	lineno := p.curLine()
	var n node
	var err error
	switch typ {
	case tSub:
		p.stream.next()
		inner, err := p.parseUnary(false)
		if err != nil {
			return nil, err
		}
		n = &nUnaryOp{base: pos(lineno), op: "neg", node: inner}
	case tAdd:
		p.stream.next()
		inner, err := p.parseUnary(false)
		if err != nil {
			return nil, err
		}
		n = &nUnaryOp{base: pos(lineno), op: "pos", node: inner}
	default:
		n, err = p.parsePrimary(false)
		if err != nil {
			return nil, err
		}
	}
	n, err = p.parsePostfix(n)
	if err != nil {
		return nil, err
	}
	if withFilter {
		n, err = p.parseFilterExpr(n)
		if err != nil {
			return nil, err
		}
	}
	return n, nil
}

func (p *parser) parsePrimary(withNamespace bool) (node, error) {
	tok := p.stream.current
	switch tok.typ {
	case tName:
		p.stream.next()
		switch tok.sval {
		case "true", "True":
			return &nConst{base: pos(tok.lineno), value: Bool(true)}, nil
		case "false", "False":
			return &nConst{base: pos(tok.lineno), value: Bool(false)}, nil
		case "none", "None":
			return &nConst{base: pos(tok.lineno), value: None()}, nil
		}
		if withNamespace && p.stream.current.typ == tDot {
			p.stream.next()
			attr, err := p.expect(tName)
			if err != nil {
				return nil, err
			}
			return &nNSRef{base: pos(tok.lineno), name: tok.sval, attr: attr.sval}, nil
		}
		return &nName{base: pos(tok.lineno), name: tok.sval, ctx: "load"}, nil
	case tString:
		p.stream.next()
		s, _ := asString(tok.val)
		var b strings.Builder
		b.WriteString(s)
		for p.stream.current.typ == tString {
			next, _ := asString(p.stream.current.val)
			b.WriteString(next)
			p.stream.next()
		}
		return &nConst{base: pos(tok.lineno), value: Str(b.String())}, nil
	case tInteger, tFloat:
		p.stream.next()
		return &nConst{base: pos(tok.lineno), value: tok.val}, nil
	case tLparen:
		p.stream.next()
		n, err := p.parseTuple(false, true, nil, true, false)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tRparen); err != nil {
			return nil, err
		}
		return n, nil
	case tLbracket:
		return p.parseList()
	case tLbrace:
		return p.parseDict()
	}
	return nil, p.fail("unexpected "+reprStr(tok.describe()), tok.lineno)
}

func (p *parser) parseTuple(simplified, withCondexpr bool, extraEndRules []string, explicitParens, withNamespace bool) (node, error) {
	lineno := p.curLine()
	parse := func() (node, error) {
		if simplified {
			return p.parsePrimary(withNamespace)
		}
		return p.parseExpression(withCondexpr)
	}
	var args []node
	isTuple := false
	for {
		if len(args) > 0 {
			if _, err := p.expect(tComma); err != nil {
				return nil, err
			}
		}
		if p.isTupleEnd(extraEndRules) {
			break
		}
		item, err := parse()
		if err != nil {
			return nil, err
		}
		args = append(args, item)
		if p.stream.current.typ == tComma {
			isTuple = true
		} else {
			break
		}
		lineno = p.curLine()
	}
	if !isTuple {
		if len(args) > 0 {
			return args[0], nil
		}
		if !explicitParens {
			return nil, p.fail("Expected an expression, got "+reprStr(p.stream.current.describe()), p.curLine())
		}
	}
	return &nTuple{base: pos(lineno), items: args, ctx: "load"}, nil
}

func (p *parser) parseList() (node, error) {
	tok, err := p.expect(tLbracket)
	if err != nil {
		return nil, err
	}
	var items []node
	for p.stream.current.typ != tRbracket {
		if len(items) > 0 {
			if _, err := p.expect(tComma); err != nil {
				return nil, err
			}
		}
		if p.stream.current.typ == tRbracket {
			break
		}
		item, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if _, err := p.expect(tRbracket); err != nil {
		return nil, err
	}
	return &nList{base: pos(tok.lineno), items: items}, nil
}

func (p *parser) parseDict() (node, error) {
	tok, err := p.expect(tLbrace)
	if err != nil {
		return nil, err
	}
	var items []*nPair
	for p.stream.current.typ != tRbrace {
		if len(items) > 0 {
			if _, err := p.expect(tComma); err != nil {
				return nil, err
			}
		}
		if p.stream.current.typ == tRbrace {
			break
		}
		key, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tColon); err != nil {
			return nil, err
		}
		value, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		items = append(items, &nPair{base: pos(key.lineno()), key: key, value: value})
	}
	if _, err := p.expect(tRbrace); err != nil {
		return nil, err
	}
	return &nDictLit{base: pos(tok.lineno), items: items}, nil
}

func (p *parser) parsePostfix(n node) (node, error) {
	for {
		typ := p.stream.current.typ
		var err error
		switch {
		case typ == tDot || typ == tLbracket:
			n, err = p.parseSubscript(n)
		case typ == tLparen:
			n, err = p.parseCall(n)
		default:
			return n, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func (p *parser) parseFilterExpr(n node) (node, error) {
	for {
		typ := p.stream.current.typ
		var err error
		switch {
		case typ == tPipe:
			var f node
			f, err = p.parseFilter(n, false)
			if err == nil {
				n = f
			}
		case typ == tName && p.stream.current.sval == "is":
			n, err = p.parseTest(n)
		case typ == tLparen:
			n, err = p.parseCall(n)
		default:
			return n, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func (p *parser) parseSubscript(n node) (node, error) {
	tok := p.stream.next()
	if tok.typ == tDot {
		attrToken := p.stream.current
		p.stream.next()
		if attrToken.typ == tName {
			return &nGetattr{base: pos(tok.lineno), node: n, attr: attrToken.sval}, nil
		}
		if attrToken.typ != tInteger {
			return nil, p.fail("expected name or number", attrToken.lineno)
		}
		arg := &nConst{base: pos(attrToken.lineno), value: attrToken.val}
		return &nGetitem{base: pos(tok.lineno), node: n, arg: arg}, nil
	}
	if tok.typ == tLbracket {
		var args []node
		for p.stream.current.typ != tRbracket {
			if len(args) > 0 {
				if _, err := p.expect(tComma); err != nil {
					return nil, err
				}
			}
			item, err := p.parseSubscribed()
			if err != nil {
				return nil, err
			}
			args = append(args, item)
		}
		if _, err := p.expect(tRbracket); err != nil {
			return nil, err
		}
		var arg node
		if len(args) == 1 {
			arg = args[0]
		} else {
			arg = &nTuple{base: pos(tok.lineno), items: args, ctx: "load"}
		}
		return &nGetitem{base: pos(tok.lineno), node: n, arg: arg}, nil
	}
	return nil, p.fail("expected subscript expression", tok.lineno)
}

func (p *parser) parseSubscribed() (node, error) {
	lineno := p.curLine()
	var args []node
	if p.stream.current.typ == tColon {
		p.stream.next()
		args = append(args, nil)
	} else {
		n, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		if p.stream.current.typ != tColon {
			return n, nil
		}
		p.stream.next()
		args = append(args, n)
	}
	if p.stream.current.typ == tColon {
		args = append(args, nil)
	} else if p.stream.current.typ != tRbracket && p.stream.current.typ != tComma {
		n, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		args = append(args, n)
	} else {
		args = append(args, nil)
	}
	if p.stream.current.typ == tColon {
		p.stream.next()
		if p.stream.current.typ != tRbracket && p.stream.current.typ != tComma {
			n, err := p.parseExpression(true)
			if err != nil {
				return nil, err
			}
			args = append(args, n)
		} else {
			args = append(args, nil)
		}
	} else {
		args = append(args, nil)
	}
	return &nSlice{base: pos(lineno), start: args[0], stop: args[1], step: args[2]}, nil
}

func (p *parser) parseCallArgs() (callArgs, error) {
	var ca callArgs
	tok, err := p.expect(tLparen)
	if err != nil {
		return ca, err
	}
	requireComma := false
	ensure := func(ok bool) error {
		if !ok {
			return p.fail("invalid syntax for function call expression", tok.lineno)
		}
		return nil
	}
	for p.stream.current.typ != tRparen {
		if requireComma {
			if _, err := p.expect(tComma); err != nil {
				return ca, err
			}
			if p.stream.current.typ == tRparen {
				break
			}
		}
		switch {
		case p.stream.current.typ == tMul:
			if err := ensure(ca.dynArgs == nil && ca.dynKwargs == nil); err != nil {
				return ca, err
			}
			p.stream.next()
			n, err := p.parseExpression(true)
			if err != nil {
				return ca, err
			}
			ca.dynArgs = n
		case p.stream.current.typ == tPow:
			if err := ensure(ca.dynKwargs == nil); err != nil {
				return ca, err
			}
			p.stream.next()
			n, err := p.parseExpression(true)
			if err != nil {
				return ca, err
			}
			ca.dynKwargs = n
		default:
			if p.stream.current.typ == tName && p.stream.look().typ == tAssign {
				if err := ensure(ca.dynKwargs == nil); err != nil {
					return ca, err
				}
				key := p.stream.current.sval
				p.stream.skip(2)
				value, err := p.parseExpression(true)
				if err != nil {
					return ca, err
				}
				ca.kwargs = append(ca.kwargs, &nKeyword{base: pos(value.lineno()), key: key, value: value})
			} else {
				if err := ensure(ca.dynArgs == nil && ca.dynKwargs == nil && len(ca.kwargs) == 0); err != nil {
					return ca, err
				}
				n, err := p.parseExpression(true)
				if err != nil {
					return ca, err
				}
				ca.args = append(ca.args, n)
			}
		}
		requireComma = true
	}
	if _, err := p.expect(tRparen); err != nil {
		return ca, err
	}
	return ca, nil
}

func (p *parser) parseCall(n node) (node, error) {
	tok := p.stream.current
	ca, err := p.parseCallArgs()
	if err != nil {
		return nil, err
	}
	return &nCall{base: pos(tok.lineno), node: n, callArgs: ca}, nil
}

func (p *parser) parseFilter(n node, startInline bool) (node, error) {
	for p.stream.current.typ == tPipe || startInline {
		if !startInline {
			p.stream.next()
		}
		tok, err := p.expect(tName)
		if err != nil {
			return nil, err
		}
		name := tok.sval
		for p.stream.current.typ == tDot {
			p.stream.next()
			next, err := p.expect(tName)
			if err != nil {
				return nil, err
			}
			name += "." + next.sval
		}
		var ca callArgs
		if p.stream.current.typ == tLparen {
			ca, err = p.parseCallArgs()
			if err != nil {
				return nil, err
			}
		}
		n = &nFilter{base: pos(tok.lineno), node: n, name: name, callArgs: ca}
		startInline = false
	}
	return n, nil
}

var testArgStart = map[string]bool{
	tName: true, tString: true, tInteger: true, tFloat: true, tLparen: true,
	tLbracket: true, tLbrace: true,
}

func (p *parser) parseTest(n node) (node, error) {
	tok := p.stream.next()
	negated := false
	if p.stream.current.test("name:not") {
		p.stream.next()
		negated = true
	}
	nameTok, err := p.expect(tName)
	if err != nil {
		return nil, err
	}
	name := nameTok.sval
	for p.stream.current.typ == tDot {
		p.stream.next()
		next, err := p.expect(tName)
		if err != nil {
			return nil, err
		}
		name += "." + next.sval
	}
	var ca callArgs
	if p.stream.current.typ == tLparen {
		ca, err = p.parseCallArgs()
		if err != nil {
			return nil, err
		}
	} else if testArgStart[p.stream.current.typ] &&
		!p.stream.current.test("name:else") && !p.stream.current.test("name:or") &&
		!p.stream.current.test("name:and") {
		if p.stream.current.test("name:is") {
			return nil, p.fail("You cannot chain multiple tests with is", p.curLine())
		}
		argNode, err := p.parsePrimary(false)
		if err != nil {
			return nil, err
		}
		argNode, err = p.parsePostfix(argNode)
		if err != nil {
			return nil, err
		}
		ca.args = []node{argNode}
	}
	var result node = &nTest{base: pos(tok.lineno), node: n, name: name, callArgs: ca}
	if negated {
		result = &nUnaryOp{base: pos(tok.lineno), op: "not", node: result}
	}
	return result, nil
}

func (p *parser) subparse(endTokens []string) ([]node, error) {
	var body []node
	var dataBuffer []node
	if endTokens != nil {
		p.endTokenStack = append(p.endTokenStack, endTokens)
		defer func() { p.endTokenStack = p.endTokenStack[:len(p.endTokenStack)-1] }()
	}
	flushData := func() {
		if len(dataBuffer) > 0 {
			body = append(body, &nOutput{base: pos(dataBuffer[0].lineno()), nodes: dataBuffer})
			dataBuffer = nil
		}
	}
	for p.stream.current.typ != tEOF {
		tok := p.stream.current
		switch tok.typ {
		case tData:
			if tok.sval != "" {
				dataBuffer = append(dataBuffer, &nTemplateData{base: pos(tok.lineno), data: tok.sval})
			}
			p.stream.next()
		case tVariableBegin:
			p.stream.next()
			n, err := p.parseTuple(false, true, nil, false, false)
			if err != nil {
				return nil, err
			}
			dataBuffer = append(dataBuffer, n)
			if _, err := p.expect(tVariableEnd); err != nil {
				return nil, err
			}
		case tBlockBegin:
			flushData()
			p.stream.next()
			if endTokens != nil {
				for _, e := range endTokens {
					if p.stream.current.test(e) {
						return body, nil
					}
				}
			}
			rv, err := p.parseStatement()
			if err != nil {
				return nil, err
			}
			body = append(body, rv...)
			if _, err := p.expect(tBlockEnd); err != nil {
				return nil, err
			}
		default:
			return nil, p.fail("internal parsing error", tok.lineno)
		}
	}
	flushData()
	return body, nil
}

func (p *parser) parse() (*nTemplate, error) {
	body, err := p.subparse(nil)
	if err != nil {
		return nil, err
	}
	return &nTemplate{base: pos(1), body: body}, nil
}

// sortedNames is a helper for deterministic iteration over name sets.
func sortedNames(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
