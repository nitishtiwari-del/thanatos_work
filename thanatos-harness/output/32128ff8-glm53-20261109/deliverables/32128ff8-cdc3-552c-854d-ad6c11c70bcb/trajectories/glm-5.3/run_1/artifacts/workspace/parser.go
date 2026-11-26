package jinja

import (
	"fmt"
	"strings"
)

// tokenStream implements the parser's token stream with pushback.
type tokenStream struct {
	current token
	tokens  []token
	pos     int
	pushed  []token
	name    string
}

func newTokenStream(tokens []token, name string) *tokenStream {
	s := &tokenStream{tokens: tokens, name: name}
	s.current = token{1, tkInitial, ""}
	s.next()
	return s
}

// next advances the stream and returns the previous current token.
func (s *tokenStream) next() token {
	rv := s.current
	if len(s.pushed) > 0 {
		s.current = s.pushed[0]
		s.pushed = s.pushed[1:]
	} else if s.current.typ != tkEOF {
		if s.pos < len(s.tokens) {
			s.current = s.tokens[s.pos]
			s.pos++
		} else {
			s.close()
		}
	}
	return rv
}

func (s *tokenStream) close() {
	s.current = token{s.current.lineno, tkEOF, ""}
	s.pos = len(s.tokens)
}

func (s *tokenStream) push(t token) {
	s.pushed = append(s.pushed, t)
}

func (s *tokenStream) ok() bool {
	return len(s.pushed) > 0 || s.current.typ != tkEOF
}

func (s *tokenStream) look() token {
	old := s.next()
	result := s.current
	s.push(result)
	s.current = old
	return result
}

func (s *tokenStream) skip(n int) {
	for i := 0; i < n; i++ {
		s.next()
	}
}

func (s *tokenStream) nextIf(expr string) *token {
	if s.current.test(expr) {
		t := s.next()
		return &t
	}
	return nil
}

func (s *tokenStream) skipIf(expr string) bool {
	return s.nextIf(expr) != nil
}

func (s *tokenStream) eos() bool { return !s.ok() }

// parser parses templates for an environment.
type parser struct {
	env       *Environment
	stream    *tokenStream
	name      string
	exts      map[string]*Extension
	tagStack  []string
	endStack  [][]string
	rawSource string
}

var statementKeywords = map[string]bool{
	"for": true, "if": true, "block": true, "extends": true, "print": true,
	"macro": true, "include": true, "from": true, "import": true, "set": true,
	"with": true, "autoescape": true,
}

var compareOperators = map[string]bool{
	"eq": true, "ne": true, "lt": true, "lteq": true, "gt": true, "gteq": true,
}

func newParser(env *Environment, source string, name string, rawSource string) (*parser, *Error) {
	p := &parser{env: env, name: name, rawSource: rawSource}
	p.exts = map[string]*Extension{}
	for _, ext := range env.extensionsList {
		for tag := range ext.tags {
			p.exts[tag] = ext
		}
	}
	toks, err := newLexer(env).tokenize(source, name)
	if err != nil {
		return nil, err
	}
	p.stream = newTokenStream(toks, name)
	return p, nil
}

func (p *parser) fail(msg string, lineno int) *Error {
	if lineno == 0 {
		lineno = p.stream.current.lineno
	}
	return syntaxError(msg, lineno, p.name, p.rawSource)
}

func (p *parser) failAssert(msg string, lineno int) *Error {
	if lineno == 0 {
		lineno = p.stream.current.lineno
	}
	return assertionError(msg, lineno, p.name, p.rawSource)
}

// expectTok consumes the current token or raises like TokenStream.expect.
func (p *parser) expectTok(expr string) (token, *Error) {
	if !p.stream.current.test(expr) {
		desc := describeTokenExpr(expr)
		if p.stream.current.typ == tkEOF {
			return token{}, p.fail(fmt.Sprintf("unexpected end of template, expected %s.", quoteStr(desc)), p.stream.current.lineno)
		}
		return token{}, p.fail(fmt.Sprintf("expected token %s, got %s", quoteStr(desc), quoteStr(describeToken(p.stream.current))), p.stream.current.lineno)
	}
	return p.stream.next(), nil
}

// failUnknownTag reports an unknown tag like the original.
func (p *parser) failUnknownTag(name string, lineno int) *Error {
	return p.failUTEOF(name, p.endStack, lineno)
}

func (p *parser) failEOF(endTokens []string, lineno int) *Error {
	stack := make([][]string, len(p.endStack))
	copy(stack, p.endStack)
	if endTokens != nil {
		stack = append(stack, endTokens)
	}
	return p.failUTEOF("", stack, lineno)
}

func (p *parser) failUTEOF(name string, endTokenStack [][]string, lineno int) *Error {
	expected := map[string]bool{}
	for _, exprs := range endTokenStack {
		for _, e := range exprs {
			expected[describeTokenExpr(e)] = true
		}
	}
	currentlyLooking := ""
	if len(endTokenStack) > 0 {
		var parts []string
		for _, e := range endTokenStack[len(endTokenStack)-1] {
			parts = append(parts, quoteStr(describeTokenExpr(e)))
		}
		currentlyLooking = strings.Join(parts, " or ")
	}
	var message []string
	if name == "" {
		message = []string{"Unexpected end of template."}
	} else {
		message = []string{fmt.Sprintf("Encountered unknown tag %s.", quoteStr(name))}
	}
	if currentlyLooking != "" {
		if name != "" && expected[name] {
			message = append(message, fmt.Sprintf("You probably made a nesting mistake. Jinja is expecting this tag, but currently looking for %s.", currentlyLooking))
		} else {
			message = append(message, fmt.Sprintf("Jinja was looking for the following tags: %s.", currentlyLooking))
		}
	}
	if len(p.tagStack) > 0 {
		message = append(message, fmt.Sprintf("The innermost block that needs to be closed is %s.", quoteStr(p.tagStack[len(p.tagStack)-1])))
	}
	return p.fail(strings.Join(message, " "), lineno)
}

func (p *parser) isTupleEnd(extraEndRules []string) bool {
	t := p.stream.current
	if t.typ == tkVarEnd || t.typ == tkBlockEnd || t.typ == tkRparen {
		return true
	}
	if extraEndRules != nil && t.testAny(extraEndRules...) {
		return true
	}
	return false
}

// parse parses the whole template.
func (p *parser) parse() (*TemplateNode, *Error) {
	body, err := p.subparse(nil)
	if err != nil {
		return nil, err
	}
	return &TemplateNode{nodeT{1}, body}, nil
}

func (p *parser) parseStatement() (Node, []Node, *Error) {
	tok := p.stream.current
	if tok.typ != tkName {
		return nil, nil, p.fail("tag name expected", tok.lineno)
	}
	p.tagStack = append(p.tagStack, tok.val)
	popTag := true
	defer func() {
		if popTag {
			p.tagStack = p.tagStack[:len(p.tagStack)-1]
		}
	}()
	var single Node
	var err *Error
	if statementKeywords[tok.val] {
		switch tok.val {
		case "for":
			single, err = p.parseFor()
		case "if":
			single, err = p.parseIf()
		case "block":
			single, err = p.parseBlock()
		case "extends":
			single, err = p.parseExtends()
		case "print":
			single, err = p.parsePrint()
		case "macro":
			single, err = p.parseMacro()
		case "include":
			single, err = p.parseInclude()
		case "from":
			single, err = p.parseFrom()
		case "import":
			single, err = p.parseImport()
		case "set":
			single, err = p.parseSet()
		case "with":
			single, err = p.parseWith()
		case "autoescape":
			single, err = p.parseAutoescape()
		}
		if err != nil {
			return nil, nil, err
		}
		return single, nil, nil
	}
	switch tok.val {
	case "call":
		single, err = p.parseCallBlock()
	case "filter":
		single, err = p.parseFilterBlock()
	default:
		if ext, ok := p.exts[tok.val]; ok {
			node, perr := ext.parseTag(p)
			if perr != nil {
				return nil, nil, perr
			}
			if multi, ok := node.(multiNode); ok {
				return nil, multi.nodes, nil
			}
			return node, nil, nil
		}
		p.tagStack = p.tagStack[:len(p.tagStack)-1]
		popTag = false
		return nil, nil, p.failUnknownTag(tok.val, tok.lineno)
	}
	if err != nil {
		return nil, nil, err
	}
	return single, nil, nil
}

func (p *parser) parseStatements(endTokens []string, dropNeedle bool) ([]Node, *Error) {
	// the first token may be a colon for python compatibility
	p.stream.skipIf("colon")
	if _, err := p.expectTok("block_end"); err != nil {
		return nil, err
	}
	result, err := p.subparse(&endTokens)
	if err != nil {
		return nil, err
	}
	if p.stream.current.typ == tkEOF {
		return nil, p.failEOF(endTokens, p.stream.current.lineno)
	}
	if dropNeedle {
		p.stream.next()
	}
	return result, nil
}

func (p *parser) parseSet() (Node, *Error) {
	t := p.stream.next()
	target, err := p.parseAssignTarget(true, false, nil, true)
	if err != nil {
		return nil, err
	}
	if p.stream.skipIf("assign") {
		expr, err := p.parseTuple(false, true, nil, false, false)
		if err != nil {
			return nil, err
		}
		return &Assign{stmtAt(t.lineno), target, expr}, nil
	}
	filterNode, err := p.parseFilter(nil, false)
	if err != nil {
		return nil, err
	}
	var f *Filter
	if filterNode != nil {
		f = filterNode.(*Filter)
	}
	body, err := p.parseStatements([]string{"name:endset"}, true)
	if err != nil {
		return nil, err
	}
	return &AssignBlock{stmtAt(t.lineno), target, f, body}, nil
}

func (p *parser) parseFor() (Node, *Error) {
	lineno := p.stream.current.lineno
	p.stream.next()
	target, err := p.parseAssignTarget(true, false, []string{"name:in"}, false)
	if err != nil {
		return nil, err
	}
	if _, err := p.expectTok("name:in"); err != nil {
		return nil, err
	}
	iter, err := p.parseTuple(false, false, []string{"name:recursive"}, false, false)
	if err != nil {
		return nil, err
	}
	var test Expr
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
	var elseBody []Node
	if p.stream.next().val == "endfor" {
		elseBody = []Node{}
	} else {
		elseBody, err = p.parseStatements([]string{"name:endfor"}, true)
		if err != nil {
			return nil, err
		}
	}
	return &For{stmtAt(lineno), target, iter, body, elseBody, test, recursive}, nil
}

func (p *parser) parseIf() (Node, *Error) {
	lineno := p.stream.current.lineno
	p.stream.next()
	result := &If{stmtAt(lineno), nil, nil, nil, nil}
	node := result
	for {
		var err *Error
		node.test, err = p.parseTuple(false, false, nil, false, false)
		if err != nil {
			return nil, err
		}
		node.body, err = p.parseStatements([]string{"name:elif", "name:else", "name:endif"}, false)
		if err != nil {
			return nil, err
		}
		node.elifs = []*If{}
		node.elseBody = []Node{}
		tok := p.stream.next()
		if tok.test("name:elif") {
			node = &If{stmtAt(p.stream.current.lineno), nil, nil, nil, nil}
			result.elifs = append(result.elifs, node)
			continue
		} else if tok.test("name:else") {
			result.elseBody, err = p.parseStatements([]string{"name:endif"}, true)
			if err != nil {
				return nil, err
			}
		}
		break
	}
	return result, nil
}

func (p *parser) parseWith() (Node, *Error) {
	lineno := p.stream.next().lineno
	var targets []Expr
	var values []Expr
	for p.stream.current.typ != tkBlockEnd {
		if len(targets) > 0 {
			if _, err := p.expectTok("comma"); err != nil {
				return nil, err
			}
		}
		target, err := p.parseAssignTarget(true, false, nil, false)
		if err != nil {
			return nil, err
		}
		setCtx(target, "param")
		targets = append(targets, target)
		if _, err := p.expectTok("assign"); err != nil {
			return nil, err
		}
		v, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	body, err := p.parseStatements([]string{"name:endwith"}, true)
	if err != nil {
		return nil, err
	}
	return &With{stmtAt(lineno), targets, values, body}, nil
}

func setCtx(n Node, ctx string) {
	todo := []Node{n}
	for len(todo) > 0 {
		node := todo[0]
		todo = todo[1:]
		if x, ok := node.(*Name); ok {
			x.ctx = ctx
		}
		for _, c := range childNodes(node) {
			todo = append(todo, c)
		}
	}
}

// childNodes returns the direct child nodes of n.
func childNodes(n Node) []Node {
	var out []Node
	switch x := n.(type) {
	case *TemplateNode:
		out = append(out, x.body...)
	case *Output:
		for _, e := range x.nodes {
			out = append(out, e)
		}
	case *Extends:
		out = append(out, x.template)
	case *For:
		out = append(out, x.target, x.iter)
		out = append(out, x.body...)
		out = append(out, x.elseBody...)
		if x.test != nil {
			out = append(out, x.test)
		}
	case *If:
		out = append(out, x.test)
		out = append(out, x.body...)
		for _, e := range x.elifs {
			out = append(out, e)
		}
		out = append(out, x.elseBody...)
	case *Macro:
		for _, a := range x.args {
			out = append(out, a)
		}
		for _, d := range x.defaults {
			out = append(out, d)
		}
		out = append(out, x.body...)
	case *CallBlock:
		out = append(out, x.call)
		for _, a := range x.args {
			out = append(out, a)
		}
		for _, d := range x.defaults {
			out = append(out, d)
		}
		out = append(out, x.body...)
	case *FilterBlock:
		out = append(out, x.body...)
		if x.filter != nil {
			out = append(out, x.filter)
		}
	case *With:
		for _, e := range x.targets {
			out = append(out, e)
		}
		for _, e := range x.values {
			out = append(out, e)
		}
		out = append(out, x.body...)
	case *Block:
		out = append(out, x.body...)
	case *Include:
		out = append(out, x.template)
	case *Import:
		out = append(out, x.template)
	case *FromImport:
		out = append(out, x.template)
	case *ExprStmt:
		out = append(out, x.target)
	case *Assign:
		out = append(out, x.target, x.value)
	case *AssignBlock:
		out = append(out, x.target)
		if x.filter != nil {
			out = append(out, x.filter)
		}
		out = append(out, x.body...)
	case *BinExpr:
		out = append(out, x.left, x.right)
	case *UnaryExpr:
		out = append(out, x.target)
	case *NSRef, *Const, *TemplateData, *ContextReference,
		*DerivedContextReference, *Continue, *Break:
	case *TupleNode:
		for _, e := range x.items {
			out = append(out, e)
		}
	case *ListNode:
		for _, e := range x.items {
			out = append(out, e)
		}
	case *DictLit:
		for _, pr := range x.items {
			out = append(out, pr)
		}
	case *Pair:
		out = append(out, x.key, x.value)
	case *Keyword:
		out = append(out, x.value)
	case *CondExpr:
		out = append(out, x.test, x.expr1)
		if x.expr2 != nil {
			out = append(out, x.expr2)
		}
	case *Filter:
		if x.target != nil {
			out = append(out, x.target)
		}
		for _, e := range x.args {
			out = append(out, e)
		}
		for _, k := range x.kwargs {
			out = append(out, k)
		}
		if x.dynArgs != nil {
			out = append(out, x.dynArgs)
		}
		if x.dynKwargs != nil {
			out = append(out, x.dynKwargs)
		}
	case *Test:
		out = append(out, x.target)
		for _, e := range x.args {
			out = append(out, e)
		}
		for _, k := range x.kwargs {
			out = append(out, k)
		}
		if x.dynArgs != nil {
			out = append(out, x.dynArgs)
		}
		if x.dynKwargs != nil {
			out = append(out, x.dynKwargs)
		}
	case *CallNode:
		out = append(out, x.target)
		for _, e := range x.args {
			out = append(out, e)
		}
		for _, k := range x.kwargs {
			out = append(out, k)
		}
		if x.dynArgs != nil {
			out = append(out, x.dynArgs)
		}
		if x.dynKwargs != nil {
			out = append(out, x.dynKwargs)
		}
	case *Getitem:
		out = append(out, x.target, x.arg)
	case *Getattr:
		out = append(out, x.target)
	case *Slice:
		if x.start != nil {
			out = append(out, x.start)
		}
		if x.stop != nil {
			out = append(out, x.stop)
		}
		if x.step != nil {
			out = append(out, x.step)
		}
	case *Concat:
		for _, e := range x.nodes {
			out = append(out, e)
		}
	case *Compare:
		out = append(out, x.first)
		for _, op := range x.ops {
			out = append(out, op)
		}
	case *MarkSafe:
		out = append(out, x.target)
	case *MarkSafeIfAutoescape:
		out = append(out, x.target)
	case *Scope:
		out = append(out, x.body...)
	case *OverlayScope:
		out = append(out, x.context)
		out = append(out, x.body...)
	case *EvalContextModifier:
		for _, k := range x.options {
			out = append(out, k)
		}
	case *ScopedEvalContextModifier:
		for _, k := range x.options {
			out = append(out, k)
		}
		out = append(out, x.body...)
	case *Operand:
		out = append(out, x.operand)
	}
	return out
}

// childNodesExclude returns the child nodes of n, skipping the named
// field's children, like iter_child_nodes(exclude=[name]).
func childNodesExclude(n Node, exclude string) []Node {
	all := childNodes(n)
	if exclude == "" {
		return all
	}
	switch x := n.(type) {
	case *CallBlock:
		out := make([]Node, 0, len(all))
		for _, a := range x.args {
			out = append(out, a)
		}
		for _, d := range x.defaults {
			out = append(out, d)
		}
		out = append(out, x.body...)
		return out
	}
	return all
}

func (p *parser) parseAutoescape() (Node, *Error) {
	lineno := p.stream.next().lineno
	expr, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	body, err := p.parseStatements([]string{"name:endautoescape"}, true)
	if err != nil {
		return nil, err
	}
	mod := &ScopedEvalContextModifier{stmtAt(lineno),
		[]*Keyword{{exprAt(lineno), "autoescape", expr}}, body}
	return &Scope{stmtAt(lineno), []Node{mod}}, nil
}

func (p *parser) parseBlock() (Node, *Error) {
	lineno := p.stream.next().lineno
	nameTok, err := p.expectTok("name")
	if err != nil {
		return nil, err
	}
	scoped := p.stream.skipIf("name:scoped")
	required := p.stream.skipIf("name:required")
	if p.stream.current.typ == tkSub {
		return nil, p.fail("Block names in Jinja have to be valid Python identifiers and may not contain hyphens, use an underscore instead.", 0)
	}
	body, err := p.parseStatements([]string{"name:endblock"}, true)
	if err != nil {
		return nil, err
	}
	if required {
		for _, bodyNode := range body {
			if !isWhitespaceOnlyOutput(bodyNode) {
				return nil, p.fail("Required blocks can only contain comments or whitespace", 0)
			}
		}
	}
	p.stream.skipIf("name:" + nameTok.val)
	return &Block{stmtAt(lineno), nameTok.val, body, scoped, required}, nil
}

func isWhitespaceOnlyOutput(n Node) bool {
	o, ok := n.(*Output)
	if !ok {
		return false
	}
	for _, c := range o.nodes {
		td, ok := c.(*TemplateData)
		if !ok || !isAllSpace(td.data) {
			return false
		}
	}
	return true
}

func (p *parser) parseExtends() (Node, *Error) {
	lineno := p.stream.next().lineno
	expr, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	return &Extends{stmtAt(lineno), expr}, nil
}

func (p *parser) parseImportContext(withContext *bool, def bool) {
	if p.stream.current.testAny("name:with", "name:without") && p.stream.look().test("name:context") {
		*withContext = p.stream.current.val == "with"
		p.stream.skip(2)
	} else {
		*withContext = def
	}
}

func (p *parser) parseInclude() (Node, *Error) {
	lineno := p.stream.next().lineno
	expr, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	ignoreMissing := false
	if p.stream.current.test("name:ignore") && p.stream.look().test("name:missing") {
		ignoreMissing = true
		p.stream.skip(2)
	}
	var withContext bool
	p.parseImportContext(&withContext, true)
	return &Include{stmtAt(lineno), expr, withContext, ignoreMissing}, nil
}

func (p *parser) parseImport() (Node, *Error) {
	lineno := p.stream.next().lineno
	expr, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	if _, err := p.expectTok("name:as"); err != nil {
		return nil, err
	}
	target, err := p.parseAssignTarget(false, true, nil, false)
	if err != nil {
		return nil, err
	}
	var withContext bool
	p.parseImportContext(&withContext, false)
	return &Import{stmtAt(lineno), expr, target.(*Name).name, withContext}, nil
}

func (p *parser) parseFrom() (Node, *Error) {
	lineno := p.stream.next().lineno
	expr, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	if _, err := p.expectTok("name:import"); err != nil {
		return nil, err
	}
	node := &FromImport{stmtAt(lineno), expr, nil, false}
	hasWithContext := false
	parseContext := func() (bool, *Error) {
		if p.stream.current.val == "with" || p.stream.current.val == "without" {
			if p.stream.look().test("name:context") {
				node.withContext = p.stream.current.val == "with"
				hasWithContext = true
				p.stream.skip(2)
				return true, nil
			}
		}
		return false, nil
	}
	for {
		if len(node.names) > 0 {
			if _, err := p.expectTok("comma"); err != nil {
				return nil, err
			}
		}
		if p.stream.current.typ == tkName {
			found, err := parseContext()
			if err != nil {
				return nil, err
			}
			if found {
				break
			}
			target, err := p.parseAssignTarget(false, true, nil, false)
			if err != nil {
				return nil, err
			}
			name := target.(*Name).name
			if strings.HasPrefix(name, "_") {
				return nil, p.failAssert("names starting with an underline can not be imported", target.(*Name).lineno)
			}
			if p.stream.skipIf("name:as") {
				alias, err := p.parseAssignTarget(false, true, nil, false)
				if err != nil {
					return nil, err
				}
				node.names = append(node.names, ImportName{name, alias.(*Name).name})
			} else {
				node.names = append(node.names, ImportName{name, ""})
			}
			found, err = parseContext()
			if err != nil {
				return nil, err
			}
			if found || p.stream.current.typ != tkComma {
				break
			}
		} else {
			if _, err := p.expectTok("name"); err != nil {
				return nil, err
			}
		}
	}
	if !hasWithContext {
		node.withContext = false
	}
	return node, nil
}

func (p *parser) parseSignature(args *[]*Name, defaults *[]Expr) *Error {
	if _, err := p.expectTok("lparen"); err != nil {
		return err
	}
	for p.stream.current.typ != tkRparen {
		if len(*args) > 0 {
			if _, err := p.expectTok("comma"); err != nil {
				return err
			}
		}
		arg, err := p.parseAssignTarget(false, true, nil, false)
		if err != nil {
			return err
		}
		setCtx(arg, "param")
		if p.stream.skipIf("assign") {
			d, err := p.parseExpression(true)
			if err != nil {
				return err
			}
			*defaults = append(*defaults, d)
		} else if len(*defaults) > 0 {
			return p.fail("non-default argument follows default argument", 0)
		}
		*args = append(*args, arg.(*Name))
	}
	if _, err := p.expectTok("rparen"); err != nil {
		return err
	}
	return nil
}

func (p *parser) parseCallBlock() (Node, *Error) {
	lineno := p.stream.next().lineno
	node := &CallBlock{stmtAt(lineno), nil, nil, nil, nil}
	if p.stream.current.typ == tkLparen {
		if err := p.parseSignature(&node.args, &node.defaults); err != nil {
			return nil, err
		}
	} else {
		node.args = []*Name{}
		node.defaults = []Expr{}
	}
	callNode, err := p.parseExpression(true)
	if err != nil {
		return nil, err
	}
	call, ok := callNode.(*CallNode)
	if !ok {
		return nil, p.fail("expected call", lineno)
	}
	node.call = call
	body, err := p.parseStatements([]string{"name:endcall"}, true)
	if err != nil {
		return nil, err
	}
	node.body = body
	return node, nil
}

func (p *parser) parseFilterBlock() (Node, *Error) {
	lineno := p.stream.next().lineno
	filterExpr, err := p.parseFilter(nil, true)
	if err != nil {
		return nil, err
	}
	var f *Filter
	if filterExpr != nil {
		f = filterExpr.(*Filter)
	}
	body, err := p.parseStatements([]string{"name:endfilter"}, true)
	if err != nil {
		return nil, err
	}
	return &FilterBlock{stmtAt(lineno), body, f}, nil
}

func (p *parser) parseMacro() (Node, *Error) {
	lineno := p.stream.next().lineno
	nameNode, err := p.parseAssignTarget(false, true, nil, false)
	if err != nil {
		return nil, err
	}
	node := &Macro{stmtAt(lineno), nameNode.(*Name).name, nil, nil, nil}
	if err := p.parseSignature(&node.args, &node.defaults); err != nil {
		return nil, err
	}
	body, err := p.parseStatements([]string{"name:endmacro"}, true)
	if err != nil {
		return nil, err
	}
	node.body = body
	return node, nil
}

func (p *parser) parsePrint() (Node, *Error) {
	lineno := p.stream.next().lineno
	var nodes []Expr
	for p.stream.current.typ != tkBlockEnd {
		if len(nodes) > 0 {
			if _, err := p.expectTok("comma"); err != nil {
				return nil, err
			}
		}
		e, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, e)
	}
	return &Output{stmtAt(lineno), nodes}, nil
}

func (p *parser) parseAssignTarget(withTuple, nameOnly bool, extraEndRules []string, withNamespace bool) (Expr, *Error) {
	var target Expr
	if nameOnly {
		tok, err := p.expectTok("name")
		if err != nil {
			return nil, err
		}
		target = &Name{exprAt(tok.lineno), tok.val, "store"}
	} else {
		if withTuple {
			t, err := p.parseTuple(true, false, extraEndRules, false, withNamespace)
			if err != nil {
				return nil, err
			}
			target = t
		} else {
			t, err := p.parsePrimary(withNamespace)
			if err != nil {
				return nil, err
			}
			target = t
		}
		setCtx(target, "store")
	}
	if !canAssign(target) {
		return nil, p.fail(fmt.Sprintf("can't assign to %s", quoteStr(strings.ToLower(nodeTypeName(target)))), linenoOf(target))
	}
	return target, nil
}

func nodeTypeName(n Node) string {
	switch n.(type) {
	case *TemplateNode:
		return "Template"
	case *Output:
		return "Output"
	case *Extends:
		return "Extends"
	case *For:
		return "For"
	case *If:
		return "If"
	case *Macro:
		return "Macro"
	case *CallBlock:
		return "CallBlock"
	case *FilterBlock:
		return "FilterBlock"
	case *With:
		return "With"
	case *Block:
		return "Block"
	case *Include:
		return "Include"
	case *Import:
		return "Import"
	case *FromImport:
		return "FromImport"
	case *ExprStmt:
		return "ExprStmt"
	case *Assign:
		return "Assign"
	case *AssignBlock:
		return "AssignBlock"
	case *BinExpr:
		return "BinExpr"
	case *UnaryExpr:
		return "UnaryExpr"
	case *Name:
		return "Name"
	case *NSRef:
		return "NSRef"
	case *Const:
		return "Const"
	case *TemplateData:
		return "TemplateData"
	case *TupleNode:
		return "Tuple"
	case *ListNode:
		return "List"
	case *DictLit:
		return "Dict"
	case *Pair:
		return "Pair"
	case *Keyword:
		return "Keyword"
	case *CondExpr:
		return "CondExpr"
	case *Filter:
		return "Filter"
	case *Test:
		return "Test"
	case *CallNode:
		return "Call"
	case *Getitem:
		return "Getitem"
	case *Getattr:
		return "Getattr"
	case *Slice:
		return "Slice"
	case *Concat:
		return "Concat"
	case *Compare:
		return "Compare"
	case *Operand:
		return "Operand"
	case *MarkSafe:
		return "MarkSafe"
	case *MarkSafeIfAutoescape:
		return "MarkSafeIfAutoescape"
	case *ContextReference:
		return "ContextReference"
	case *DerivedContextReference:
		return "DerivedContextReference"
	case *Continue:
		return "Continue"
	case *Break:
		return "Break"
	case *Scope:
		return "Scope"
	case *OverlayScope:
		return "OverlayScope"
	case *EvalContextModifier:
		return "EvalContextModifier"
	case *ScopedEvalContextModifier:
		return "ScopedEvalContextModifier"
	}
	return "Node"
}

func canAssign(n Node) bool {
	switch x := n.(type) {
	case *Name:
		switch x.name {
		case "true", "false", "none", "True", "False", "None":
			return false
		}
		return true
	case *NSRef:
		return true
	case *TupleNode:
		for _, it := range x.items {
			if !canAssign(it) {
				return false
			}
		}
		return true
	}
	return false
}

func (p *parser) parseExpression(withCondexpr bool) (Expr, *Error) {
	if withCondexpr {
		return p.parseCondExpr()
	}
	return p.parseOr()
}

func (p *parser) parseCondExpr() (Expr, *Error) {
	lineno := p.stream.current.lineno
	expr1, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	for p.stream.skipIf("name:if") {
		expr2, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		var expr3 Expr
		if p.stream.skipIf("name:else") {
			expr3, err = p.parseCondExpr()
			if err != nil {
				return nil, err
			}
		}
		expr1 = &CondExpr{exprAt(lineno), expr2, expr1, expr3}
		lineno = p.stream.current.lineno
	}
	return expr1, nil
}

func (p *parser) parseOr() (Expr, *Error) {
	lineno := p.stream.current.lineno
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.stream.skipIf("name:or") {
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &BinExpr{exprAt(lineno), left, right, "or"}
		lineno = p.stream.current.lineno
	}
	return left, nil
}

func (p *parser) parseAnd() (Expr, *Error) {
	lineno := p.stream.current.lineno
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.stream.skipIf("name:and") {
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &BinExpr{exprAt(lineno), left, right, "and"}
		lineno = p.stream.current.lineno
	}
	return left, nil
}

func (p *parser) parseNot() (Expr, *Error) {
	if p.stream.current.test("name:not") {
		lineno := p.stream.next().lineno
		inner, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{exprAt(lineno), inner, "not"}, nil
	}
	return p.parseCompare()
}

func (p *parser) parseCompare() (Expr, *Error) {
	lineno := p.stream.current.lineno
	expr, err := p.parseMath1()
	if err != nil {
		return nil, err
	}
	var ops []*Operand
	for {
		tt := p.stream.current.typ
		if compareOperators[tt] {
			p.stream.next()
			right, err := p.parseMath1()
			if err != nil {
				return nil, err
			}
			ops = append(ops, &Operand{exprAt(lineno), tt, right})
		} else if p.stream.skipIf("name:in") {
			right, err := p.parseMath1()
			if err != nil {
				return nil, err
			}
			ops = append(ops, &Operand{exprAt(lineno), "in", right})
		} else if p.stream.current.test("name:not") && p.stream.look().test("name:in") {
			p.stream.skip(2)
			right, err := p.parseMath1()
			if err != nil {
				return nil, err
			}
			ops = append(ops, &Operand{exprAt(lineno), "notin", right})
		} else {
			break
		}
		lineno = p.stream.current.lineno
	}
	if len(ops) == 0 {
		return expr, nil
	}
	return &Compare{exprAt(lineno), expr, ops}, nil
}

func (p *parser) parseMath1() (Expr, *Error) {
	lineno := p.stream.current.lineno
	left, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	for p.stream.current.typ == tkAdd || p.stream.current.typ == tkSub {
		op := p.stream.current.typ
		p.stream.next()
		right, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		left = &BinExpr{exprAt(lineno), left, right, mathOpName(op)}
		lineno = p.stream.current.lineno
	}
	return left, nil
}

func mathOpName(tok string) string {
	switch tok {
	case tkAdd:
		return "add"
	case tkSub:
		return "sub"
	case tkMul:
		return "mul"
	case tkDiv:
		return "div"
	case tkFloorDiv:
		return "floordiv"
	case tkMod:
		return "mod"
	}
	return tok
}

func (p *parser) parseConcat() (Expr, *Error) {
	lineno := p.stream.current.lineno
	first, err := p.parseMath2()
	if err != nil {
		return nil, err
	}
	args := []Expr{first}
	for p.stream.current.typ == tkTilde {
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
	return &Concat{exprAt(lineno), args}, nil
}

func (p *parser) parseMath2() (Expr, *Error) {
	lineno := p.stream.current.lineno
	left, err := p.parsePow()
	if err != nil {
		return nil, err
	}
	for p.stream.current.typ == tkMul || p.stream.current.typ == tkDiv ||
		p.stream.current.typ == tkFloorDiv || p.stream.current.typ == tkMod {
		op := p.stream.current.typ
		p.stream.next()
		right, err := p.parsePow()
		if err != nil {
			return nil, err
		}
		left = &BinExpr{exprAt(lineno), left, right, mathOpName(op)}
		lineno = p.stream.current.lineno
	}
	return left, nil
}

func (p *parser) parsePow() (Expr, *Error) {
	lineno := p.stream.current.lineno
	left, err := p.parseUnary(true)
	if err != nil {
		return nil, err
	}
	for p.stream.current.typ == tkPow {
		p.stream.next()
		right, err := p.parseUnary(true)
		if err != nil {
			return nil, err
		}
		left = &BinExpr{exprAt(lineno), left, right, "pow"}
		lineno = p.stream.current.lineno
	}
	return left, nil
}

func (p *parser) parseUnary(withFilter bool) (Expr, *Error) {
	tt := p.stream.current.typ
	lineno := p.stream.current.lineno
	var node Expr
	if tt == tkSub {
		p.stream.next()
		inner, err := p.parseUnary(false)
		if err != nil {
			return nil, err
		}
		node = &UnaryExpr{exprAt(lineno), inner, "sub"}
	} else if tt == tkAdd {
		p.stream.next()
		inner, err := p.parseUnary(false)
		if err != nil {
			return nil, err
		}
		node = &UnaryExpr{exprAt(lineno), inner, "add"}
	} else {
		var err *Error
		node, err = p.parsePrimary(false)
		if err != nil {
			return nil, err
		}
	}
	node, err := p.parsePostfix(node)
	if err != nil {
		return nil, err
	}
	if withFilter {
		node, err = p.parseFilterExpr(node)
		if err != nil {
			return nil, err
		}
	}
	return node, nil
}

func (p *parser) parsePrimary(withNamespace bool) (Expr, *Error) {
	tok := p.stream.current
	var node Expr
	switch tok.typ {
	case tkName:
		p.stream.next()
		switch {
		case tok.val == "true" || tok.val == "false" || tok.val == "True" || tok.val == "False":
			node = &Const{exprAt(tok.lineno), boolT(tok.val == "true" || tok.val == "True")}
		case tok.val == "none" || tok.val == "None":
			node = &Const{exprAt(tok.lineno), noneV}
		default:
			if withNamespace && p.stream.current.typ == tkDot {
				p.stream.next()
				attr, err := p.expectTok("name")
				if err != nil {
					return nil, err
				}
				node = &NSRef{exprAt(tok.lineno), tok.val, attr.val}
			} else {
				node = &Name{exprAt(tok.lineno), tok.val, "load"}
			}
		}
	case tkString:
		p.stream.next()
		buf := []string{tok.val}
		lineno := tok.lineno
		for p.stream.current.typ == tkString {
			buf = append(buf, p.stream.current.val)
			p.stream.next()
		}
		node = &Const{exprAt(lineno), mkStr(strings.Join(buf, ""))}
	case tkInteger:
		p.stream.next()
		v, err := parseIntLit(tok.val)
		if err != nil {
			return nil, err
		}
		node = &Const{exprAt(tok.lineno), v}
	case tkFloat:
		p.stream.next()
		node = &Const{exprAt(tok.lineno), parseFloatLit(tok.val)}
	case tkLparen:
		p.stream.next()
		inner, err := p.parseTuple(false, true, nil, true, false)
		if err != nil {
			return nil, err
		}
		if _, err := p.expectTok("rparen"); err != nil {
			return nil, err
		}
		node = inner
	case tkLbracket:
		n, err := p.parseList()
		if err != nil {
			return nil, err
		}
		node = n
	case tkLbrace:
		n, err := p.parseDict()
		if err != nil {
			return nil, err
		}
		node = n
	default:
		return nil, p.fail(fmt.Sprintf("unexpected %s", quoteStr(describeToken(tok))), tok.lineno)
	}
	return node, nil
}

func (p *parser) parseTuple(simplified, withCondexpr bool, extraEndRules []string, explicitParens, withNamespace bool) (Expr, *Error) {
	lineno := p.stream.current.lineno
	parse := func() (Expr, *Error) {
		if simplified {
			return p.parsePrimary(withNamespace)
		}
		return p.parseExpression(withCondexpr)
	}
	var args []Expr
	isTuple := false
	for {
		if len(args) > 0 {
			if _, err := p.expectTok("comma"); err != nil {
				return nil, err
			}
		}
		if p.isTupleEnd(extraEndRules) {
			break
		}
		arg, err := parse()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
		if p.stream.current.typ == tkComma {
			isTuple = true
		} else {
			break
		}
		lineno = p.stream.current.lineno
	}
	if !isTuple {
		if len(args) > 0 {
			return args[0], nil
		}
		if !explicitParens {
			return nil, p.fail(fmt.Sprintf("Expected an expression, got %s", quoteStr(describeToken(p.stream.current))), 0)
		}
	}
	return &TupleNode{exprAt(lineno), args, "load"}, nil
}

func (p *parser) parseList() (Expr, *Error) {
	tok, err := p.expectTok("lbracket")
	if err != nil {
		return nil, err
	}
	var items []Expr
	for p.stream.current.typ != tkRbracket {
		if len(items) > 0 {
			if _, err := p.expectTok("comma"); err != nil {
				return nil, err
			}
		}
		if p.stream.current.typ == tkRbracket {
			break
		}
		e, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	if _, err := p.expectTok("rbracket"); err != nil {
		return nil, err
	}
	return &ListNode{exprAt(tok.lineno), items}, nil
}

func (p *parser) parseDict() (Expr, *Error) {
	tok, err := p.expectTok("lbrace")
	if err != nil {
		return nil, err
	}
	var items []*Pair
	for p.stream.current.typ != tkRbrace {
		if len(items) > 0 {
			if _, err := p.expectTok("comma"); err != nil {
				return nil, err
			}
		}
		if p.stream.current.typ == tkRbrace {
			break
		}
		key, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		if _, err := p.expectTok("colon"); err != nil {
			return nil, err
		}
		value, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		items = append(items, &Pair{exprAt(linenoOf(key)), key, value})
	}
	if _, err := p.expectTok("rbrace"); err != nil {
		return nil, err
	}
	return &DictLit{exprAt(tok.lineno), items}, nil
}

func (p *parser) parsePostfix(node Expr) (Expr, *Error) {
	for {
		switch p.stream.current.typ {
		case tkDot, tkLbracket:
			var err *Error
			node, err = p.parseSubscript(node)
			if err != nil {
				return nil, err
			}
		case tkLparen:
			var err *Error
			node, err = p.parseCall(node)
			if err != nil {
				return nil, err
			}
		default:
			return node, nil
		}
	}
}

// parseFilterExpr applies filters, tests and calls after an expression.
func (p *parser) parseFilterExpr(node Expr) (Expr, *Error) {
	for {
		tt := p.stream.current.typ
		switch {
		case tt == tkPipe:
			var err *Error
			node, err = p.parseFilter(node, false)
			if err != nil {
				return nil, err
			}
		case tt == tkName && p.stream.current.val == "is":
			var err *Error
			node, err = p.parseTest(node)
			if err != nil {
				return nil, err
			}
		case tt == tkLparen:
			var err *Error
			node, err = p.parseCall(node)
			if err != nil {
				return nil, err
			}
		default:
			return node, nil
		}
	}
}

// parseFilter parses one or more pipe filters, optionally starting inline.
func (p *parser) parseFilter(node Expr, startInline bool) (Expr, *Error) {
	for p.stream.current.typ == tkPipe || startInline {
		if !startInline {
			p.stream.next()
		}
		tok, err := p.expectTok("name")
		if err != nil {
			return nil, err
		}
		name := tok.val
		for p.stream.current.typ == tkDot {
			p.stream.next()
			n, err := p.expectTok("name")
			if err != nil {
				return nil, err
			}
			name += "." + n.val
		}
		var args []Expr
		var kwargs []*Keyword
		var dynArgs, dynKwargs Expr
		if p.stream.current.typ == tkLparen {
			a, kw, da, dk, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			args, kwargs, dynArgs, dynKwargs = a, kw, da, dk
		}
		node = &Filter{exprAt(tok.lineno), node, name, args, kwargs, dynArgs, dynKwargs}
		startInline = false
	}
	return node, nil
}

func (p *parser) parseSubscript(node Expr) (Expr, *Error) {
	tok := p.stream.next()
	var arg Expr
	if tok.typ == tkDot {
		attrTok := p.stream.current
		p.stream.next()
		if attrTok.typ == tkName {
			return &Getattr{exprAt(tok.lineno), node, attrTok.val, "load"}, nil
		} else if attrTok.typ != tkInteger {
			return nil, p.fail("expected name or number", attrTok.lineno)
		}
		v, err := parseIntLit(attrTok.val)
		if err != nil {
			return nil, err
		}
		return &Getitem{exprAt(tok.lineno), node, &Const{exprAt(attrTok.lineno), v}, "load"}, nil
	}
	if tok.typ == tkLbracket {
		var args []Expr
		for p.stream.current.typ != tkRbracket {
			if len(args) > 0 {
				if _, err := p.expectTok("comma"); err != nil {
					return nil, err
				}
			}
			a, err := p.parseSubscribed()
			if err != nil {
				return nil, err
			}
			args = append(args, a)
		}
		if _, err := p.expectTok("rbracket"); err != nil {
			return nil, err
		}
		if len(args) == 1 {
			arg = args[0]
		} else {
			arg = &TupleNode{exprAt(tok.lineno), args, "load"}
		}
		return &Getitem{exprAt(tok.lineno), node, arg, "load"}, nil
	}
	return nil, p.fail("expected subscript expression", tok.lineno)
}

func (p *parser) parseSubscribed() (Expr, *Error) {
	lineno := p.stream.current.lineno
	var args []Expr
	if p.stream.current.typ == tkColon {
		p.stream.next()
		args = []Expr{nil}
	} else {
		node, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		if p.stream.current.typ != tkColon {
			return node, nil
		}
		p.stream.next()
		args = []Expr{node}
	}
	if p.stream.current.typ == tkColon {
		args = append(args, nil)
	} else if p.stream.current.typ != tkRbracket && p.stream.current.typ != tkComma {
		e, err := p.parseExpression(true)
		if err != nil {
			return nil, err
		}
		args = append(args, e)
	} else {
		args = append(args, nil)
	}
	if p.stream.current.typ == tkColon {
		p.stream.next()
		if p.stream.current.typ != tkRbracket && p.stream.current.typ != tkComma {
			e, err := p.parseExpression(true)
			if err != nil {
				return nil, err
			}
			args = append(args, e)
		} else {
			args = append(args, nil)
		}
	} else {
		args = append(args, nil)
	}
	return &Slice{exprAt(lineno), args[0], args[1], args[2]}, nil
}

func (p *parser) parseCallArgs() ([]Expr, []*Keyword, Expr, Expr, *Error) {
	tok, err := p.expectTok("lparen")
	if err != nil {
		return nil, nil, nil, nil, err
	}
	var args []Expr
	var kwargs []*Keyword
	var dynArgs, dynKwargs Expr
	requireComma := false
	ensure := func(cond bool) *Error {
		if !cond {
			return p.fail("invalid syntax for function call expression", tok.lineno)
		}
		return nil
	}
	for p.stream.current.typ != tkRparen {
		if requireComma {
			if _, err := p.expectTok("comma"); err != nil {
				return nil, nil, nil, nil, err
			}
			if p.stream.current.typ == tkRparen {
				break
			}
		}
		switch p.stream.current.typ {
		case tkMul:
			if e := ensure(dynArgs == nil && dynKwargs == nil); e != nil {
				return nil, nil, nil, nil, e
			}
			p.stream.next()
			dynArgs, err = p.parseExpression(true)
			if err != nil {
				return nil, nil, nil, nil, err
			}
		case tkPow:
			if e := ensure(dynKwargs == nil); e != nil {
				return nil, nil, nil, nil, e
			}
			p.stream.next()
			dynKwargs, err = p.parseExpression(true)
			if err != nil {
				return nil, nil, nil, nil, err
			}
		default:
			if p.stream.current.typ == tkName && p.stream.look().typ == tkAssign {
				if e := ensure(dynKwargs == nil); e != nil {
					return nil, nil, nil, nil, e
				}
				key := p.stream.current.val
				p.stream.skip(2)
				value, err2 := p.parseExpression(true)
				if err2 != nil {
					return nil, nil, nil, nil, err2
				}
				kwargs = append(kwargs, &Keyword{exprAt(linenoOf(value)), key, value})
			} else {
				if e := ensure(dynArgs == nil && dynKwargs == nil && len(kwargs) == 0); e != nil {
					return nil, nil, nil, nil, e
				}
				a, err2 := p.parseExpression(true)
				if err2 != nil {
					return nil, nil, nil, nil, err2
				}
				args = append(args, a)
			}
		}
		requireComma = true
	}
	if _, err := p.expectTok("rparen"); err != nil {
		return nil, nil, nil, nil, err
	}
	return args, kwargs, dynArgs, dynKwargs, nil
}

func (p *parser) parseCall(node Expr) (Expr, *Error) {
	tok := p.stream.current
	args, kwargs, dynArgs, dynKwargs, err := p.parseCallArgs()
	if err != nil {
		return nil, err
	}
	return &CallNode{exprAt(tok.lineno), node, args, kwargs, dynArgs, dynKwargs}, nil
}

func (p *parser) parseTest(node Expr) (Expr, *Error) {
	token := p.stream.next()
	negated := false
	if p.stream.current.test("name:not") {
		p.stream.next()
		negated = true
	}
	nameTok, err := p.expectTok("name")
	if err != nil {
		return nil, err
	}
	name := nameTok.val
	for p.stream.current.typ == tkDot {
		p.stream.next()
		n, err := p.expectTok("name")
		if err != nil {
			return nil, err
		}
		name += "." + n.val
	}
	var dynArgs, dynKwargs Expr
	var kwargs []*Keyword
	var args []Expr
	if p.stream.current.typ == tkLparen {
		args, kwargs, dynArgs, dynKwargs, err = p.parseCallArgs()
		if err != nil {
			return nil, err
		}
	} else {
		ct := p.stream.current
		if (ct.typ == tkName || ct.typ == tkString || ct.typ == tkInteger ||
			ct.typ == tkFloat || ct.typ == tkLparen || ct.typ == tkLbracket ||
			ct.typ == tkLbrace) && !ct.testAny("name:else", "name:or", "name:and") {
			if ct.test("name:is") {
				return nil, p.fail("You cannot chain multiple tests with is", token.lineno)
			}
			argNode, err := p.parsePrimary(false)
			if err != nil {
				return nil, err
			}
			argNode, err = p.parsePostfix(argNode)
			if err != nil {
				return nil, err
			}
			args = []Expr{argNode}
		} else {
			args = []Expr{}
		}
	}
	result := Expr(&Test{exprAt(token.lineno), node, name, args, kwargs, dynArgs, dynKwargs})
	if negated {
		result = &UnaryExpr{exprAt(token.lineno), result, "not"}
	}
	return result, nil
}

func (p *parser) subparse(endTokens *[]string) ([]Node, *Error) {
	var body []Node
	var dataBuffer []Node
	flushData := func() {
		if len(dataBuffer) > 0 {
			lineno := linenoOf(dataBuffer[0])
			nodes := make([]Expr, len(dataBuffer))
			for i, n := range dataBuffer {
				nodes[i] = n.(Expr)
			}
			body = append(body, &Output{stmtAt(lineno), nodes})
			dataBuffer = nil
		}
	}
	if endTokens != nil {
		p.endStack = append(p.endStack, *endTokens)
		defer func() {
			p.endStack = p.endStack[:len(p.endStack)-1]
		}()
	}
	for p.stream.ok() {
		tok := p.stream.current
		switch tok.typ {
		case tkData:
			if tok.val != "" {
				dataBuffer = append(dataBuffer, &TemplateData{exprAt(tok.lineno), tok.val})
			}
			p.stream.next()
		case tkVarBegin:
			p.stream.next()
			expr, err := p.parseTuple(false, true, nil, false, false)
			if err != nil {
				return nil, err
			}
			dataBuffer = append(dataBuffer, expr)
			if _, err := p.expectTok("variable_end"); err != nil {
				return nil, err
			}
		case tkBlockBegin:
			flushData()
			p.stream.next()
			if endTokens != nil && p.stream.current.testAny(*endTokens...) {
				return body, nil
			}
			single, multi, err := p.parseStatement()
			if err != nil {
				return nil, err
			}
			if multi != nil {
				body = append(body, multi...)
			} else {
				body = append(body, single)
			}
			if _, err := p.expectTok("block_end"); err != nil {
				return nil, err
			}
		default:
			return nil, p.fail("internal parsing error", tok.lineno)
		}
	}
	flushData()
	return body, nil
}

// findUndeclared lives in symbols.go, mirroring compiler.find_undeclared.
