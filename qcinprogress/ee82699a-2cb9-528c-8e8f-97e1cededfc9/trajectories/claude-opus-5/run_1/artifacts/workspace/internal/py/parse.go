// The Python 3.12 parser for the expression and statement grammar Chameleon
// templates may use.
// Ported to Go for Chameleon. Modified: 2026-11-01.

package py

import (
	"strconv"
	"strings"
)

type parser struct {
	toks []token
	i    int
}

// ParseExpr parses an expression (CPython's "eval" mode).
func ParseExpr(src string) (Expr, error) {
	toks, err := tokenize(src, false)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	p.skipNewlines()
	if p.peek().kind == tkEOF {
		return nil, SyntaxErrorf("invalid syntax")
	}
	e, err := p.parseExprList(true)
	if err != nil {
		return nil, err
	}
	p.skipNewlines()
	if p.peek().kind != tkEOF {
		return nil, SyntaxErrorf("invalid syntax")
	}
	return e, nil
}

// ParseStmts parses a suite of statements (CPython's "exec" mode).
func ParseStmts(src string) ([]Stmt, error) {
	toks, err := tokenize(src, true)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	var out []Stmt
	for {
		p.skipNewlines()
		t := p.peek()
		if t.kind == tkEOF {
			break
		}
		if t.kind == tkIndent {
			return nil, IndentationErrorf("unexpected indent")
		}
		if t.kind == tkDedent {
			p.i++
			continue
		}
		stmts, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		out = append(out, stmts...)
	}
	return out, nil
}

func (p *parser) peek() token {
	if p.i < len(p.toks) {
		return p.toks[p.i]
	}
	return token{kind: tkEOF}
}

func (p *parser) peekAt(n int) token {
	if p.i+n < len(p.toks) {
		return p.toks[p.i+n]
	}
	return token{kind: tkEOF}
}

func (p *parser) next() token {
	t := p.peek()
	p.i++
	return t
}

func (p *parser) skipNewlines() {
	for p.peek().kind == tkNewline {
		p.i++
	}
}

func (p *parser) isOp(s string) bool {
	t := p.peek()
	return t.kind == tkOp && t.text == s
}

func (p *parser) isName(s string) bool {
	t := p.peek()
	return t.kind == tkName && t.text == s
}

func (p *parser) acceptOp(s string) bool {
	if p.isOp(s) {
		p.i++
		return true
	}
	return false
}

func (p *parser) acceptName(s string) bool {
	if p.isName(s) {
		p.i++
		return true
	}
	return false
}

func (p *parser) expectOp(s string) error {
	if !p.acceptOp(s) {
		return SyntaxErrorf("invalid syntax: expected '%s'", s)
	}
	return nil
}

// ---------------------------------------------------------------------------
// statements

func (p *parser) parseStatement() ([]Stmt, error) {
	t := p.peek()
	if t.kind == tkName {
		switch t.text {
		case "if":
			s, err := p.parseIf()
			if err != nil {
				return nil, err
			}
			return []Stmt{s}, nil
		case "while":
			s, err := p.parseWhile()
			if err != nil {
				return nil, err
			}
			return []Stmt{s}, nil
		case "for":
			s, err := p.parseFor()
			if err != nil {
				return nil, err
			}
			return []Stmt{s}, nil
		case "def":
			s, err := p.parseDef()
			if err != nil {
				return nil, err
			}
			return []Stmt{s}, nil
		case "try":
			s, err := p.parseTry()
			if err != nil {
				return nil, err
			}
			return []Stmt{s}, nil
		case "class", "with", "import", "from", "global", "nonlocal",
			"async", "await", "yield":
			return nil, SyntaxErrorf("'%s' is not supported", t.text)
		}
	}
	if t.kind == tkOp && t.text == "@" {
		return nil, SyntaxErrorf("decorators are not supported")
	}
	return p.parseSimpleStmtLine()
}

func (p *parser) parseSimpleStmtLine() ([]Stmt, error) {
	var out []Stmt
	for {
		s, err := p.parseSimpleStmt()
		if err != nil {
			return nil, err
		}
		out = append(out, s)
		if p.acceptOp(";") {
			if p.peek().kind == tkNewline || p.peek().kind == tkEOF {
				break
			}
			continue
		}
		break
	}
	if p.peek().kind == tkNewline {
		p.i++
	} else if p.peek().kind != tkEOF && p.peek().kind != tkDedent {
		return nil, SyntaxErrorf("invalid syntax")
	}
	return out, nil
}

func (p *parser) parseSimpleStmt() (Stmt, error) {
	t := p.peek()
	off := t.off
	if t.kind == tkName {
		switch t.text {
		case "pass":
			p.i++
			return &Pass{stmtBase{pos{off}}}, nil
		case "break":
			p.i++
			return &Break{stmtBase{pos{off}}}, nil
		case "continue":
			p.i++
			return &Continue{stmtBase{pos{off}}}, nil
		case "return":
			p.i++
			if p.endOfStmt() {
				return &Return{stmtBase{pos{off}}, nil}, nil
			}
			e, err := p.parseExprList(true)
			if err != nil {
				return nil, err
			}
			return &Return{stmtBase{pos{off}}, e}, nil
		case "raise":
			p.i++
			if p.endOfStmt() {
				return &RaiseStmt{stmtBase{pos{off}}, nil, nil}, nil
			}
			e, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			var cause Expr
			if p.acceptName("from") {
				cause, err = p.parseExpr()
				if err != nil {
					return nil, err
				}
			}
			return &RaiseStmt{stmtBase{pos{off}}, e, cause}, nil
		case "assert":
			p.i++
			e, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			var msg Expr
			if p.acceptOp(",") {
				msg, err = p.parseExpr()
				if err != nil {
					return nil, err
				}
			}
			return &AssertStmt{stmtBase{pos{off}}, e, msg}, nil
		case "del":
			p.i++
			var targets []Expr
			for {
				e, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				targets = append(targets, e)
				if !p.acceptOp(",") {
					break
				}
				if p.endOfStmt() {
					break
				}
			}
			return &DelStmt{stmtBase{pos{off}}, targets}, nil
		}
	}
	// expression, assignment or augmented assignment
	first, err := p.parseExprList(true)
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind == tkOp {
		switch t.text {
		case "=":
			targets := []Expr{first}
			var value Expr
			for {
				p.i++
				e, err := p.parseExprList(true)
				if err != nil {
					return nil, err
				}
				if p.isOp("=") {
					targets = append(targets, e)
					continue
				}
				value = e
				break
			}
			for _, tg := range targets {
				if err := checkTarget(tg); err != nil {
					return nil, err
				}
			}
			return &Assign{stmtBase{pos{off}}, targets, value}, nil
		case "+=", "-=", "*=", "/=", "//=", "%=", "**=", ">>=", "<<=",
			"&=", "|=", "^=", "@=":
			op := strings.TrimSuffix(t.text, "=")
			p.i++
			value, err := p.parseExprList(true)
			if err != nil {
				return nil, err
			}
			if err := checkTarget(first); err != nil {
				return nil, err
			}
			return &AugAssign{stmtBase{pos{off}}, first, op, value}, nil
		case ":":
			return nil, SyntaxErrorf("annotated assignment is not supported")
		}
	}
	return &ExprStmt{stmtBase{pos{off}}, first}, nil
}

func checkTarget(e Expr) error {
	switch t := e.(type) {
	case *Name, *Attribute, *Subscript:
		return nil
	case *TupleExpr:
		for _, el := range t.Elts {
			if err := checkTarget(el); err != nil {
				return err
			}
		}
		return nil
	case *ListDisplay:
		for _, el := range t.Elts {
			if err := checkTarget(el); err != nil {
				return err
			}
		}
		return nil
	case *Starred:
		return checkTarget(t.X)
	}
	return SyntaxErrorf("cannot assign to expression here. Maybe you meant '==' instead of '='?")
}

func (p *parser) endOfStmt() bool {
	t := p.peek()
	if t.kind == tkNewline || t.kind == tkEOF || t.kind == tkDedent {
		return true
	}
	return t.kind == tkOp && t.text == ";"
}

func (p *parser) parseBlock() ([]Stmt, error) {
	if err := p.expectOp(":"); err != nil {
		return nil, err
	}
	if p.peek().kind != tkNewline {
		// simple statement on the same line
		return p.parseSimpleStmtLine()
	}
	p.i++
	p.skipNewlines()
	if p.peek().kind != tkIndent {
		return nil, IndentationErrorf("expected an indented block")
	}
	p.i++
	var out []Stmt
	for {
		p.skipNewlines()
		t := p.peek()
		if t.kind == tkDedent {
			p.i++
			break
		}
		if t.kind == tkEOF {
			break
		}
		stmts, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		out = append(out, stmts...)
	}
	return out, nil
}

func (p *parser) parseIf() (Stmt, error) {
	off := p.peek().off
	p.i++ // if / elif
	test, err := p.parseNamedExpr()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	var orelse []Stmt
	p.skipNewlines()
	if p.isName("elif") {
		s, err := p.parseIf()
		if err != nil {
			return nil, err
		}
		orelse = []Stmt{s}
	} else if p.isName("else") {
		p.i++
		orelse, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}
	return &If{stmtBase{pos{off}}, test, body, orelse}, nil
}

func (p *parser) parseWhile() (Stmt, error) {
	off := p.peek().off
	p.i++
	test, err := p.parseNamedExpr()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	var orelse []Stmt
	p.skipNewlines()
	if p.isName("else") {
		p.i++
		orelse, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}
	return &While{stmtBase{pos{off}}, test, body, orelse}, nil
}

func (p *parser) parseFor() (Stmt, error) {
	off := p.peek().off
	p.i++
	target, err := p.parseTargetList()
	if err != nil {
		return nil, err
	}
	if !p.acceptName("in") {
		return nil, SyntaxErrorf("invalid syntax: expected 'in'")
	}
	iter, err := p.parseExprList(true)
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	var orelse []Stmt
	p.skipNewlines()
	if p.isName("else") {
		p.i++
		orelse, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}
	return &For{stmtBase{pos{off}}, target, iter, body, orelse}, nil
}

func (p *parser) parseTargetList() (Expr, error) {
	off := p.peek().off
	first, err := p.parseTarget()
	if err != nil {
		return nil, err
	}
	if !p.isOp(",") {
		return first, nil
	}
	elts := []Expr{first}
	for p.acceptOp(",") {
		if p.isName("in") || p.endOfStmt() {
			break
		}
		e, err := p.parseTarget()
		if err != nil {
			return nil, err
		}
		elts = append(elts, e)
	}
	return &TupleExpr{exprBase{pos{off}}, elts}, nil
}

func (p *parser) parseTarget() (Expr, error) {
	if p.isOp("(") || p.isOp("[") {
		open := p.peek().text
		close := ")"
		if open == "[" {
			close = "]"
		}
		off := p.peek().off
		p.i++
		var elts []Expr
		for !p.isOp(close) {
			e, err := p.parseTarget()
			if err != nil {
				return nil, err
			}
			elts = append(elts, e)
			if !p.acceptOp(",") {
				break
			}
		}
		if err := p.expectOp(close); err != nil {
			return nil, err
		}
		if open == "[" {
			return &ListDisplay{exprBase{pos{off}}, elts}, nil
		}
		if len(elts) == 1 {
			return elts[0], nil
		}
		return &TupleExpr{exprBase{pos{off}}, elts}, nil
	}
	if p.isOp("*") {
		off := p.peek().off
		p.i++
		e, err := p.parseTarget()
		if err != nil {
			return nil, err
		}
		return &Starred{exprBase{pos{off}}, e}, nil
	}
	e, err := p.parseUnaryPostfix()
	if err != nil {
		return nil, err
	}
	if err := checkTarget(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (p *parser) parseDef() (Stmt, error) {
	off := p.peek().off
	p.i++
	nameTok := p.next()
	if nameTok.kind != tkName {
		return nil, SyntaxErrorf("invalid syntax")
	}
	if err := p.expectOp("("); err != nil {
		return nil, err
	}
	params, err := p.parseParams(")")
	if err != nil {
		return nil, err
	}
	if err := p.expectOp(")"); err != nil {
		return nil, err
	}
	if p.acceptOp("->") {
		if _, err := p.parseExpr(); err != nil {
			return nil, err
		}
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &FuncDef{stmtBase{pos{off}}, nameTok.text, params, body}, nil
}

func (p *parser) parseParams(closing string) (*Params, error) {
	ps := &Params{KwOnlyAt: -1, PosOnly: -1}
	kwOnly := false
	for {
		if closing != "" && p.isOp(closing) {
			break
		}
		if closing == "" && (p.isOp(":") || p.peek().kind == tkEOF) {
			break
		}
		if p.acceptOp("*") {
			if p.isOp(",") || (closing != "" && p.isOp(closing)) || p.isOp(":") {
				kwOnly = true
			} else {
				t := p.next()
				if t.kind != tkName {
					return nil, SyntaxErrorf("invalid syntax")
				}
				ps.VarArg = t.text
				ps.HasVar = true
				kwOnly = true
			}
		} else if p.acceptOp("**") {
			t := p.next()
			if t.kind != tkName {
				return nil, SyntaxErrorf("invalid syntax")
			}
			ps.KwArg = t.text
			ps.HasKw = true
		} else if p.acceptOp("/") {
			ps.PosOnly = len(ps.Params)
		} else {
			t := p.next()
			if t.kind != tkName || keywords[t.text] {
				return nil, SyntaxErrorf("invalid syntax")
			}
			prm := Param{Name: t.text, KwOnly: kwOnly}
			if closing != "" && p.acceptOp(":") {
				if _, err := p.parseExpr(); err != nil {
					return nil, err
				}
			}
			if p.acceptOp("=") {
				d, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				prm.Default = d
			}
			ps.Params = append(ps.Params, prm)
		}
		if !p.acceptOp(",") {
			break
		}
	}
	return ps, nil
}

func (p *parser) parseTry() (Stmt, error) {
	off := p.peek().off
	p.i++
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	st := &Try{stmtBase{pos{off}}, body, nil, nil, nil}
	for {
		p.skipNewlines()
		if !p.isName("except") {
			break
		}
		p.i++
		if p.isOp("*") {
			return nil, SyntaxErrorf("except* is not supported")
		}
		var typ Expr
		var name string
		if !p.isOp(":") {
			typ, err = p.parseExpr()
			if err != nil {
				return nil, err
			}
			if p.acceptName("as") {
				t := p.next()
				if t.kind != tkName {
					return nil, SyntaxErrorf("invalid syntax")
				}
				name = t.text
			}
		}
		hbody, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		st.Handlers = append(st.Handlers, ExceptClause{typ, name, hbody})
	}
	p.skipNewlines()
	if p.isName("else") {
		p.i++
		st.Orelse, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}
	p.skipNewlines()
	if p.isName("finally") {
		p.i++
		st.Final, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}
	if len(st.Handlers) == 0 && st.Final == nil {
		return nil, SyntaxErrorf("expected 'except' or 'finally' block")
	}
	return st, nil
}

// ---------------------------------------------------------------------------
// expressions

// parseExprList parses an expression, building a tuple for comma lists.
func (p *parser) parseExprList(allowStar bool) (Expr, error) {
	off := p.peek().off
	first, err := p.parseStarOrExpr(allowStar)
	if err != nil {
		return nil, err
	}
	if !p.isOp(",") {
		return first, nil
	}
	elts := []Expr{first}
	for p.acceptOp(",") {
		if p.endOfExprList() {
			break
		}
		e, err := p.parseStarOrExpr(allowStar)
		if err != nil {
			return nil, err
		}
		elts = append(elts, e)
	}
	return &TupleExpr{exprBase{pos{off}}, elts}, nil
}

func (p *parser) endOfExprList() bool {
	t := p.peek()
	if t.kind == tkNewline || t.kind == tkEOF || t.kind == tkDedent {
		return true
	}
	if t.kind == tkOp {
		switch t.text {
		case ")", "]", "}", ":", "=", ";":
			return true
		}
	}
	if t.kind == tkName {
		switch t.text {
		case "in":
			return true
		}
	}
	return false
}

func (p *parser) parseStarOrExpr(allowStar bool) (Expr, error) {
	if allowStar && p.isOp("*") {
		off := p.peek().off
		p.i++
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &Starred{exprBase{pos{off}}, e}, nil
	}
	return p.parseNamedExpr()
}

func (p *parser) parseNamedExpr() (Expr, error) {
	e, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.isOp(":=") {
		return nil, SyntaxErrorf("the walrus operator is not supported")
	}
	return e, nil
}

// parseExpr parses a conditional expression or lambda.
func (p *parser) parseExpr() (Expr, error) {
	if p.isName("lambda") {
		return p.parseLambda()
	}
	off := p.peek().off
	cond, err := p.parseOrTest()
	if err != nil {
		return nil, err
	}
	if p.isName("if") {
		p.i++
		test, err := p.parseOrTest()
		if err != nil {
			return nil, err
		}
		if !p.acceptName("else") {
			return nil, SyntaxErrorf("expected 'else' after 'if' expression")
		}
		orelse, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &IfExp{exprBase{pos{off}}, test, cond, orelse}, nil
	}
	return cond, nil
}

func (p *parser) parseLambda() (Expr, error) {
	off := p.peek().off
	p.i++
	params, err := p.parseParams("")
	if err != nil {
		return nil, err
	}
	if err := p.expectOp(":"); err != nil {
		return nil, err
	}
	body, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	return &Lambda{exprBase{pos{off}}, params, body}, nil
}

func (p *parser) parseOrTest() (Expr, error) {
	off := p.peek().off
	e, err := p.parseAndTest()
	if err != nil {
		return nil, err
	}
	if !p.isName("or") {
		return e, nil
	}
	vals := []Expr{e}
	for p.acceptName("or") {
		v, err := p.parseAndTest()
		if err != nil {
			return nil, err
		}
		vals = append(vals, v)
	}
	return &BoolOp{exprBase{pos{off}}, "or", vals}, nil
}

func (p *parser) parseAndTest() (Expr, error) {
	off := p.peek().off
	e, err := p.parseNotTest()
	if err != nil {
		return nil, err
	}
	if !p.isName("and") {
		return e, nil
	}
	vals := []Expr{e}
	for p.acceptName("and") {
		v, err := p.parseNotTest()
		if err != nil {
			return nil, err
		}
		vals = append(vals, v)
	}
	return &BoolOp{exprBase{pos{off}}, "and", vals}, nil
}

func (p *parser) parseNotTest() (Expr, error) {
	if p.isName("not") {
		off := p.peek().off
		p.i++
		e, err := p.parseNotTest()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{exprBase{pos{off}}, "not", e}, nil
	}
	return p.parseComparison()
}

func (p *parser) parseComparison() (Expr, error) {
	off := p.peek().off
	left, err := p.parseBitOr()
	if err != nil {
		return nil, err
	}
	var ops []string
	var comps []Expr
	for {
		op := ""
		switch {
		case p.isOp("<"):
			op = "<"
		case p.isOp(">"):
			op = ">"
		case p.isOp("=="):
			op = "=="
		case p.isOp("!="):
			op = "!="
		case p.isOp("<="):
			op = "<="
		case p.isOp(">="):
			op = ">="
		case p.isName("in"):
			op = "in"
		case p.isName("not") && p.peekAt(1).kind == tkName && p.peekAt(1).text == "in":
			p.i += 2
			r, err := p.parseBitOr()
			if err != nil {
				return nil, err
			}
			ops = append(ops, "not in")
			comps = append(comps, r)
			continue
		case p.isName("is"):
			p.i++
			if p.acceptName("not") {
				r, err := p.parseBitOr()
				if err != nil {
					return nil, err
				}
				ops = append(ops, "is not")
				comps = append(comps, r)
				continue
			}
			r, err := p.parseBitOr()
			if err != nil {
				return nil, err
			}
			ops = append(ops, "is")
			comps = append(comps, r)
			continue
		}
		if op == "" {
			break
		}
		p.i++
		r, err := p.parseBitOr()
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
		comps = append(comps, r)
	}
	if len(ops) == 0 {
		return left, nil
	}
	return &CompareOp{exprBase{pos{off}}, left, ops, comps}, nil
}

func (p *parser) parseBinary(ops []string, sub func() (Expr, error)) (Expr, error) {
	off := p.peek().off
	left, err := sub()
	if err != nil {
		return nil, err
	}
	for {
		matched := ""
		for _, op := range ops {
			if p.isOp(op) {
				matched = op
				break
			}
		}
		if matched == "" {
			return left, nil
		}
		p.i++
		right, err := sub()
		if err != nil {
			return nil, err
		}
		left = &BinOp{exprBase{pos{off}}, matched, left, right}
	}
}

func (p *parser) parseBitOr() (Expr, error) {
	return p.parseBinary([]string{"|"}, p.parseBitXor)
}

func (p *parser) parseBitXor() (Expr, error) {
	return p.parseBinary([]string{"^"}, p.parseBitAnd)
}

func (p *parser) parseBitAnd() (Expr, error) {
	return p.parseBinary([]string{"&"}, p.parseShift)
}

func (p *parser) parseShift() (Expr, error) {
	return p.parseBinary([]string{"<<", ">>"}, p.parseArith)
}

func (p *parser) parseArith() (Expr, error) {
	return p.parseBinary([]string{"+", "-"}, p.parseTerm)
}

func (p *parser) parseTerm() (Expr, error) {
	return p.parseBinary([]string{"*", "//", "/", "%", "@"}, p.parseFactor)
}

func (p *parser) parseFactor() (Expr, error) {
	t := p.peek()
	if t.kind == tkOp && (t.text == "+" || t.text == "-" || t.text == "~") {
		p.i++
		e, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{exprBase{pos{t.off}}, t.text, e}, nil
	}
	return p.parsePower()
}

func (p *parser) parsePower() (Expr, error) {
	off := p.peek().off
	base, err := p.parseUnaryPostfix()
	if err != nil {
		return nil, err
	}
	if p.acceptOp("**") {
		exp, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return &BinOp{exprBase{pos{off}}, "**", base, exp}, nil
	}
	return base, nil
}

// parseUnaryPostfix parses an atom with trailers.
func (p *parser) parseUnaryPostfix() (Expr, error) {
	e, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	for {
		switch {
		case p.isOp("."):
			p.i++
			t := p.next()
			if t.kind != tkName {
				return nil, SyntaxErrorf("invalid syntax")
			}
			e = &Attribute{exprBase{pos{t.off}}, e, t.text, false}
		case p.isOp("("):
			off := p.peek().off
			p.i++
			args, kws, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			if err := p.expectOp(")"); err != nil {
				return nil, err
			}
			e = &CallExpr{exprBase{pos{off}}, e, args, kws}
		case p.isOp("["):
			off := p.peek().off
			p.i++
			idx, err := p.parseSubscript()
			if err != nil {
				return nil, err
			}
			if err := p.expectOp("]"); err != nil {
				return nil, err
			}
			e = &Subscript{exprBase{pos{off}}, e, idx}
		default:
			return e, nil
		}
	}
}

func (p *parser) parseSubscript() (Expr, error) {
	off := p.peek().off
	var items []Expr
	for {
		item, err := p.parseSubscriptItem()
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		if !p.acceptOp(",") {
			break
		}
		if p.isOp("]") {
			break
		}
	}
	if len(items) == 1 {
		return items[0], nil
	}
	return &TupleExpr{exprBase{pos{off}}, items}, nil
}

func (p *parser) parseSubscriptItem() (Expr, error) {
	off := p.peek().off
	var lower, upper, step Expr
	var err error
	if !p.isOp(":") {
		lower, err = p.parseStarOrExpr(true)
		if err != nil {
			return nil, err
		}
		if !p.isOp(":") {
			return lower, nil
		}
	}
	if err := p.expectOp(":"); err != nil {
		return nil, err
	}
	if !p.isOp("]") && !p.isOp(":") && !p.isOp(",") {
		upper, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	}
	if p.acceptOp(":") {
		if !p.isOp("]") && !p.isOp(",") {
			step, err = p.parseExpr()
			if err != nil {
				return nil, err
			}
		}
	}
	return &SliceExpr{exprBase{pos{off}}, lower, upper, step}, nil
}

func (p *parser) parseCallArgs() ([]Expr, []KwArg, error) {
	var args []Expr
	var kws []KwArg
	for !p.isOp(")") {
		switch {
		case p.isOp("*"):
			off := p.peek().off
			p.i++
			e, err := p.parseExpr()
			if err != nil {
				return nil, nil, err
			}
			args = append(args, &Starred{exprBase{pos{off}}, e})
		case p.isOp("**"):
			p.i++
			e, err := p.parseExpr()
			if err != nil {
				return nil, nil, err
			}
			kws = append(kws, KwArg{"", e})
		default:
			// keyword argument?
			if p.peek().kind == tkName && !keywords[p.peek().text] &&
				p.peekAt(1).kind == tkOp && p.peekAt(1).text == "=" {
				name := p.next().text
				p.i++
				e, err := p.parseExpr()
				if err != nil {
					return nil, nil, err
				}
				kws = append(kws, KwArg{name, e})
			} else {
				e, err := p.parseExpr()
				if err != nil {
					return nil, nil, err
				}
				// generator expression as sole argument
				if p.isName("for") {
					comp, err := p.parseCompRest(e, nil, CompGen, e.Offset())
					if err != nil {
						return nil, nil, err
					}
					args = append(args, comp)
				} else {
					args = append(args, e)
				}
			}
		}
		if !p.acceptOp(",") {
			break
		}
	}
	return args, kws, nil
}

func (p *parser) parseAtom() (Expr, error) {
	t := p.peek()
	switch t.kind {
	case tkNumber:
		p.i++
		return &Const{exprBase{pos{t.off}}, t.num}, nil
	case tkString, tkFString:
		return p.parseStrings()
	case tkName:
		if keywords[t.text] {
			switch t.text {
			case "None":
				p.i++
				return &Const{exprBase{pos{t.off}}, None}, nil
			case "True":
				p.i++
				return &Const{exprBase{pos{t.off}}, True}, nil
			case "False":
				p.i++
				return &Const{exprBase{pos{t.off}}, False}, nil
			case "lambda":
				return p.parseLambda()
			case "not":
				return p.parseNotTest()
			}
			return nil, SyntaxErrorf("invalid syntax")
		}
		p.i++
		return &Name{exprBase: exprBase{pos{t.off}}, ID: t.text}, nil
	case tkOp:
		switch t.text {
		case "(":
			return p.parseParenAtom()
		case "[":
			return p.parseListAtom()
		case "{":
			return p.parseBraceAtom()
		case "...":
			p.i++
			return &Const{exprBase{pos{t.off}}, Ellipsis}, nil
		}
	}
	return nil, SyntaxErrorf("invalid syntax")
}

func (p *parser) parseStrings() (Expr, error) {
	off := p.peek().off
	var parts []FStrPart
	hasF := false
	var sb strings.Builder
	var bb []byte
	isBytes := false
	for {
		t := p.peek()
		if t.kind == tkString {
			p.i++
			if t.isBytes {
				isBytes = true
				bb = append(bb, t.bytes...)
			} else {
				sb.WriteString(t.str)
				if hasF {
					parts = append(parts, FStrPart{Literal: t.str})
				}
			}
			continue
		}
		if t.kind == tkFString {
			p.i++
			if !hasF && sb.Len() > 0 {
				parts = append(parts, FStrPart{Literal: sb.String()})
			}
			hasF = true
			ps, err := parseFStringBody(t.fstrBody, t.isRaw)
			if err != nil {
				return nil, err
			}
			parts = append(parts, ps...)
			continue
		}
		break
	}
	if hasF {
		return &FStr{exprBase{pos{off}}, parts}, nil
	}
	if isBytes {
		return &Const{exprBase{pos{off}}, NewBytes(bb)}, nil
	}
	return &Const{exprBase{pos{off}}, internStr(sb.String())}, nil
}

// parseFStringBody splits an f-string body into literal and expression parts.
func parseFStringBody(body string, raw bool) ([]FStrPart, error) {
	var parts []FStrPart
	rs := []rune(body)
	var lit strings.Builder
	flushLit := func() error {
		if lit.Len() == 0 {
			return nil
		}
		s := lit.String()
		if !raw {
			d, err := decodeStringLiteral(s, false)
			if err != nil {
				return err
			}
			s = d
		}
		parts = append(parts, FStrPart{Literal: s})
		lit.Reset()
		return nil
	}
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if c == '{' {
			if i+1 < len(rs) && rs[i+1] == '{' {
				lit.WriteByte('{')
				i++
				continue
			}
			// find the matching brace
			depth := 1
			j := i + 1
			inStr := rune(0)
			for ; j < len(rs); j++ {
				ch := rs[j]
				if inStr != 0 {
					if ch == '\\' {
						j++
						continue
					}
					if ch == inStr {
						inStr = 0
					}
					continue
				}
				switch ch {
				case '\'', '"':
					inStr = ch
				case '{', '[', '(':
					depth++
				case '}', ']', ')':
					depth--
					if depth == 0 && ch == '}' {
						goto found
					}
				}
			}
			return nil, SyntaxErrorf("f-string: expecting '}'")
		found:
			field := string(rs[i+1 : j])
			i = j
			if err := flushLit(); err != nil {
				return nil, err
			}
			part, err := parseFStringField(field, raw)
			if err != nil {
				return nil, err
			}
			parts = append(parts, part)
			continue
		}
		if c == '}' {
			if i+1 < len(rs) && rs[i+1] == '}' {
				lit.WriteByte('}')
				i++
				continue
			}
			return nil, SyntaxErrorf("f-string: single '}' is not allowed")
		}
		lit.WriteRune(c)
	}
	if err := flushLit(); err != nil {
		return nil, err
	}
	return parts, nil
}

func parseFStringField(field string, raw bool) (FStrPart, error) {
	var part FStrPart
	// Split off the format spec and conversion, scanning at depth zero.
	rs := []rune(field)
	depth := 0
	inStr := rune(0)
	specAt := -1
	convAt := -1
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if inStr != 0 {
			if c == '\\' {
				i++
				continue
			}
			if c == inStr {
				inStr = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			inStr = c
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '!':
			if depth == 0 && i+1 < len(rs) && rs[i+1] != '=' &&
				(i == 0 || rs[i-1] != '=' && rs[i-1] != '<' && rs[i-1] != '>' && rs[i-1] != '!') {
				convAt = i
			}
		case ':':
			if depth == 0 && specAt < 0 {
				specAt = i
			}
		}
		if specAt >= 0 {
			break
		}
	}
	exprEnd := len(rs)
	if specAt >= 0 {
		exprEnd = specAt
	}
	if convAt >= 0 && convAt < exprEnd {
		part.Conv = byte(rs[convAt+1])
		exprEnd = convAt
	}
	exprSrc := strings.TrimSpace(string(rs[:exprEnd]))
	if strings.HasSuffix(exprSrc, "=") && !strings.HasSuffix(exprSrc, "==") &&
		!strings.HasSuffix(exprSrc, "!=") && !strings.HasSuffix(exprSrc, ">=") &&
		!strings.HasSuffix(exprSrc, "<=") {
		part.Debug = strings.TrimSuffix(string(rs[:exprEnd]), "=")
		exprSrc = strings.TrimSuffix(exprSrc, "=")
	}
	if strings.TrimSpace(exprSrc) == "" {
		return part, SyntaxErrorf("f-string: valid expression required before '}'")
	}
	e, err := ParseExpr(exprSrc)
	if err != nil {
		return part, err
	}
	part.Expr = e
	if specAt >= 0 {
		part.HasSpec = true
		specParts, err := parseFStringBody(string(rs[specAt+1:]), raw)
		if err != nil {
			return part, err
		}
		part.Spec = specParts
	}
	return part, nil
}

func (p *parser) parseParenAtom() (Expr, error) {
	off := p.peek().off
	p.i++
	if p.isOp(")") {
		p.i++
		return &TupleExpr{exprBase{pos{off}}, nil}, nil
	}
	first, err := p.parseStarOrExpr(true)
	if err != nil {
		return nil, err
	}
	if p.isName("for") {
		comp, err := p.parseCompRest(first, nil, CompGen, off)
		if err != nil {
			return nil, err
		}
		if err := p.expectOp(")"); err != nil {
			return nil, err
		}
		return comp, nil
	}
	if p.isOp(",") {
		elts := []Expr{first}
		for p.acceptOp(",") {
			if p.isOp(")") {
				break
			}
			e, err := p.parseStarOrExpr(true)
			if err != nil {
				return nil, err
			}
			elts = append(elts, e)
		}
		if err := p.expectOp(")"); err != nil {
			return nil, err
		}
		return &TupleExpr{exprBase{pos{off}}, elts}, nil
	}
	if err := p.expectOp(")"); err != nil {
		return nil, err
	}
	return first, nil
}

func (p *parser) parseListAtom() (Expr, error) {
	off := p.peek().off
	p.i++
	if p.isOp("]") {
		p.i++
		return &ListDisplay{exprBase{pos{off}}, nil}, nil
	}
	first, err := p.parseStarOrExpr(true)
	if err != nil {
		return nil, err
	}
	if p.isName("for") {
		comp, err := p.parseCompRest(first, nil, CompList, off)
		if err != nil {
			return nil, err
		}
		if err := p.expectOp("]"); err != nil {
			return nil, err
		}
		return comp, nil
	}
	elts := []Expr{first}
	for p.acceptOp(",") {
		if p.isOp("]") {
			break
		}
		e, err := p.parseStarOrExpr(true)
		if err != nil {
			return nil, err
		}
		elts = append(elts, e)
	}
	if err := p.expectOp("]"); err != nil {
		return nil, err
	}
	return &ListDisplay{exprBase{pos{off}}, elts}, nil
}

func (p *parser) parseBraceAtom() (Expr, error) {
	off := p.peek().off
	p.i++
	if p.isOp("}") {
		p.i++
		return &DictDisplay{exprBase{pos{off}}, nil, nil}, nil
	}
	// dict or set
	if p.isOp("**") {
		p.i++
		v, err := p.parseOrTest()
		if err != nil {
			return nil, err
		}
		keys := []Expr{nil}
		values := []Expr{v}
		for p.acceptOp(",") {
			if p.isOp("}") {
				break
			}
			k, v, err := p.parseDictItem()
			if err != nil {
				return nil, err
			}
			keys = append(keys, k)
			values = append(values, v)
		}
		if err := p.expectOp("}"); err != nil {
			return nil, err
		}
		return &DictDisplay{exprBase{pos{off}}, keys, values}, nil
	}
	first, err := p.parseStarOrExpr(true)
	if err != nil {
		return nil, err
	}
	if p.isOp(":") {
		p.i++
		val, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.isName("for") {
			comp, err := p.parseCompRest(first, val, CompDict, off)
			if err != nil {
				return nil, err
			}
			if err := p.expectOp("}"); err != nil {
				return nil, err
			}
			return comp, nil
		}
		keys := []Expr{first}
		values := []Expr{val}
		for p.acceptOp(",") {
			if p.isOp("}") {
				break
			}
			k, v, err := p.parseDictItem()
			if err != nil {
				return nil, err
			}
			keys = append(keys, k)
			values = append(values, v)
		}
		if err := p.expectOp("}"); err != nil {
			return nil, err
		}
		return &DictDisplay{exprBase{pos{off}}, keys, values}, nil
	}
	if p.isName("for") {
		comp, err := p.parseCompRest(first, nil, CompSet, off)
		if err != nil {
			return nil, err
		}
		if err := p.expectOp("}"); err != nil {
			return nil, err
		}
		return comp, nil
	}
	elts := []Expr{first}
	for p.acceptOp(",") {
		if p.isOp("}") {
			break
		}
		e, err := p.parseStarOrExpr(true)
		if err != nil {
			return nil, err
		}
		elts = append(elts, e)
	}
	if err := p.expectOp("}"); err != nil {
		return nil, err
	}
	return &SetDisplay{exprBase{pos{off}}, elts}, nil
}

func (p *parser) parseDictItem() (Expr, Expr, error) {
	if p.isOp("**") {
		p.i++
		v, err := p.parseOrTest()
		if err != nil {
			return nil, nil, err
		}
		return nil, v, nil
	}
	k, err := p.parseExpr()
	if err != nil {
		return nil, nil, err
	}
	if err := p.expectOp(":"); err != nil {
		return nil, nil, err
	}
	v, err := p.parseExpr()
	if err != nil {
		return nil, nil, err
	}
	return k, v, nil
}

func (p *parser) parseCompRest(elt, val Expr, kind int, off int) (Expr, error) {
	var gens []Comprehension
	for p.isName("for") {
		p.i++
		target, err := p.parseTargetList()
		if err != nil {
			return nil, err
		}
		if !p.acceptName("in") {
			return nil, SyntaxErrorf("invalid syntax: expected 'in'")
		}
		iter, err := p.parseOrTest()
		if err != nil {
			return nil, err
		}
		var ifs []Expr
		for p.isName("if") {
			p.i++
			cond, err := p.parseOrTestNoCond()
			if err != nil {
				return nil, err
			}
			ifs = append(ifs, cond)
		}
		gens = append(gens, Comprehension{target, iter, ifs})
	}
	return &Comp{exprBase{pos{off}}, kind, elt, val, gens}, nil
}

func (p *parser) parseOrTestNoCond() (Expr, error) {
	if p.isName("lambda") {
		return p.parseLambda()
	}
	return p.parseOrTest()
}

func parseFloatStrict(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}
