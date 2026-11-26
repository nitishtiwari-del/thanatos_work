// Python 3.12 parser producing the AST defined in pyast.go.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import (
	"math/big"
	"strconv"
	"strings"
)

type parser struct {
	toks []token
	pos  int
	src  string
}

func newParser(src string) (*parser, error) {
	toks, err := lexTokens(src)
	if err != nil {
		return nil, err
	}
	return &parser{toks: toks, src: src}, nil
}

func (p *parser) cur() *token {
	if p.pos >= len(p.toks) {
		return &token{kind: tEOF}
	}
	return &p.toks[p.pos]
}

func (p *parser) peekKind() tokKind { return p.cur().kind }

func (p *parser) advance() token {
	t := *p.cur()
	if p.pos < len(p.toks) {
		p.pos++
	}
	return t
}

func (p *parser) isOp(val string) bool {
	t := p.cur()
	return t.kind == tOp && t.val == val
}

func (p *parser) isKw(val string) bool {
	t := p.cur()
	return t.kind == tKeyword && t.val == val
}

func (p *parser) eatOp(val string) bool {
	if p.isOp(val) {
		p.pos++
		return true
	}
	return false
}

func (p *parser) eatKw(val string) bool {
	if p.isKw(val) {
		p.pos++
		return true
	}
	return false
}

func (p *parser) syntaxErr(format string, args ...interface{}) error {
	return raiseErr(newExc("SyntaxError", strVal(goSprintf(format, args...))))
}

// ParseModule parses a whole module body.
func ParseModule(src string) ([]stmt, error) {
	p, err := newParser(src)
	if err != nil {
		return nil, err
	}
	return p.parseModule()
}

// ParseExpression parses a single expression, requiring EOF at the end.
func ParseExpression(src string) (expr, error) {
	p, err := newParser(src)
	if err != nil {
		return nil, err
	}
	e, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	if p.peekKind() != tEOF {
		return nil, p.syntaxErr("invalid syntax")
	}
	return e, nil
}

func (p *parser) parseModule() ([]stmt, error) {
	var out []stmt
	for {
		switch p.peekKind() {
		case tEOF:
			return out, nil
		case tNewline, tIndent, tDedent:
			p.pos++
			continue
		}
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		out = append(out, s...)
	}
}

func (p *parser) parseStmt() ([]stmt, error) {
	t := p.cur()
	switch t.kind {
	case tNewline, tIndent, tDedent:
		p.pos++
		return nil, nil
	case tOp:
		if t.val == ";" {
			p.pos++
			return nil, nil
		}
	case tKeyword:
		switch t.val {
		case "if":
			return p.parseIf()
		case "while":
			return p.parseWhile()
		case "for":
			return p.parseFor()
		case "def":
			return p.parseDef()
		case "try":
			return p.parseTry()
		case "return":
			ln := t.line
			p.pos++
			if p.peekKind() == tNewline || p.peekKind() == tEOF || p.isOp(";") {
				return []stmt{&returnStmt{baseStmt: baseStmt{ln}}}, nil
			}
			val, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			return []stmt{&returnStmt{baseStmt: baseStmt{ln}, val: val}}, nil
		case "pass":
			ln := t.line
			p.pos++
			return []stmt{&passStmt{baseStmt: baseStmt{ln}}}, nil
		case "break":
			ln := t.line
			p.pos++
			return []stmt{&breakStmt{baseStmt: baseStmt{ln}}}, nil
		case "continue":
			ln := t.line
			p.pos++
			return []stmt{&continueStmt{baseStmt: baseStmt{ln}}}, nil
		case "del":
			ln := t.line
			p.pos++
			var targets []expr
			for {
				tg, err := p.parseTarget()
				if err != nil {
					return nil, err
				}
				targets = append(targets, tg)
				if !p.eatOp(",") {
					break
				}
				if p.peekKind() == tNewline || p.peekKind() == tEOF {
					break
				}
			}
			return []stmt{&delStmt{baseStmt: baseStmt{ln}, targets: targets}}, nil
		case "assert":
			ln := t.line
			p.pos++
			test, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			var msg expr
			if p.eatOp(",") {
				msg, err = p.parseExprList()
				if err != nil {
					return nil, err
				}
			}
			return []stmt{&assertStmt{baseStmt: baseStmt{ln}, test: test, msg: msg}}, nil
		case "raise":
			ln := t.line
			p.pos++
			if p.peekKind() == tNewline || p.peekKind() == tEOF || p.isOp(";") {
				return []stmt{&raiseStmt{baseStmt: baseStmt{ln}, bare: true}}, nil
			}
			e, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			var cause expr
			if p.eatKw("from") {
				cause, err = p.parseExprList()
				if err != nil {
					return nil, err
				}
			}
			return []stmt{&raiseStmt{baseStmt: baseStmt{ln}, exc: e, cause: cause}}, nil
		case "global":
			ln := t.line
			p.pos++
			var names []string
			for {
				if p.peekKind() != tName {
					return nil, p.syntaxErr("invalid syntax")
				}
				names = append(names, p.advance().val)
				if !p.eatOp(",") {
					break
				}
			}
			return []stmt{&globalStmt{baseStmt: baseStmt{ln}, names: names}}, nil
		case "import", "from", "nonlocal", "class", "yield", "await", "async", "with":
			return nil, p.syntaxErr("invalid syntax")
		}
	}
	ln := t.line
	first, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	if p.isOp("=") {
		var chain []expr
		chain = append(chain, first)
		for p.eatOp("=") {
			v, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			chain = append(chain, v)
		}
		val := chain[len(chain)-1]
		targets := chain[:len(chain)-1]
		for _, tg := range targets {
			if err := p.checkStoreTarget(tg); err != nil {
				return nil, err
			}
		}
		st := &assignStmt{baseStmt: baseStmt{ln}}
		st.targets = append([]expr{val}, targets...)
		return []stmt{st}, nil
	}
	if t.kind == tOp && isAugOp(t.val) {
		op := p.advance().val
		v, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		if err := p.checkStoreTarget(first); err != nil {
			return nil, err
		}
		return []stmt{&augAssignStmt{baseStmt: baseStmt{ln}, target: first, op: strings.TrimSuffix(op, "="), val: v}}, nil
	}
	return []stmt{&exprStmt{baseStmt: baseStmt{ln}, val: first}}, nil
}

func isAugOp(op string) bool {
	switch op {
	case "+=", "-=", "*=", "/=", "//=", "%=", "**=", "<<=", ">>=", "&=", "|=", "^=":
		return true
	}
	return false
}

// checkStoreTarget converts an expression to a store context.
func (p *parser) checkStoreTarget(e expr) error {
	switch t := e.(type) {
	case *nameExpr:
		t.kind = 1
	case *attrExpr:
		t.kind = 1
	case *subExpr:
		t.kind = 1
	case *tupleExpr:
		t.kind = 1
		for _, it := range t.items {
			if err := p.checkStoreTarget(it); err != nil {
				return err
			}
		}
	case *starredExpr:
		return p.checkStoreTarget(t.val)
	default:
		return p.syntaxErr("cannot assign to expression")
	}
	return nil
}

func (p *parser) parseTarget() (expr, error) {
	e, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	if err := p.checkStoreTarget(e); err != nil {
		return nil, err
	}
	return e, nil
}

// parseBody parses a colon followed by a suite.
func (p *parser) parseBody() ([]stmt, error) {
	if !p.eatOp(":") {
		return nil, p.syntaxErr("invalid syntax")
	}
	if p.peekKind() == tNewline {
		p.pos++
		if p.peekKind() != tIndent {
			return nil, p.syntaxErr("expected an indented block")
		}
		p.pos++
		var out []stmt
		for {
			if p.peekKind() == tDedent {
				p.pos++
				return out, nil
			}
			if p.peekKind() == tEOF {
				return nil, p.syntaxErr("expected an indented block")
			}
			s, err := p.parseStmt()
			if err != nil {
				return nil, err
			}
			out = append(out, s...)
		}
	}
	var out []stmt
	for {
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		out = append(out, s...)
		if p.eatOp(";") {
			if p.peekKind() == tNewline || p.peekKind() == tEOF || p.peekKind() == tDedent {
				return out, nil
			}
			continue
		}
		if p.peekKind() == tNewline || p.peekKind() == tEOF || p.peekKind() == tDedent {
			return out, nil
		}
		return nil, p.syntaxErr("invalid syntax")
	}
}

func (p *parser) parseIf() ([]stmt, error) {
	ln := p.cur().line
	p.pos++
	test, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBody()
	if err != nil {
		return nil, err
	}
	var orelse []stmt
	if p.isKw("elif") {
		p.toks[p.pos].val = "if"
		sub, err := p.parseIf()
		if err != nil {
			return nil, err
		}
		orelse = sub
	} else if p.eatKw("else") {
		orelse, err = p.parseBody()
		if err != nil {
			return nil, err
		}
	}
	return []stmt{&ifStmt{baseStmt: baseStmt{ln}, test: test, body: body, orelse: orelse}}, nil
}

func (p *parser) parseWhile() ([]stmt, error) {
	ln := p.cur().line
	p.pos++
	test, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBody()
	if err != nil {
		return nil, err
	}
	var orelse []stmt
	if p.eatKw("else") {
		orelse, err = p.parseBody()
		if err != nil {
			return nil, err
		}
	}
	return []stmt{&whileStmt{baseStmt: baseStmt{ln}, test: test, body: body, orelse: orelse}}, nil
}

func (p *parser) parseFor() ([]stmt, error) {
	ln := p.cur().line
	p.pos++
	var targets []expr
	for {
		tg, err := p.parseTarget()
		if err != nil {
			return nil, err
		}
		targets = append(targets, tg)
		if !p.eatOp(",") {
			break
		}
		if p.isKw("in") {
			break
		}
	}
	if !p.eatKw("in") {
		return nil, p.syntaxErr("invalid syntax")
	}
	iter, err := p.parseExprList()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBody()
	if err != nil {
		return nil, err
	}
	var orelse []stmt
	if p.eatKw("else") {
		orelse, err = p.parseBody()
		if err != nil {
			return nil, err
		}
	}
	return []stmt{&forStmt{baseStmt: baseStmt{ln}, target: targets, iter: iter, body: body, orelse: orelse}}, nil
}

func (p *parser) parseDef() ([]stmt, error) {
	ln := p.cur().line
	p.pos++
	if p.peekKind() != tName {
		return nil, p.syntaxErr("invalid syntax")
	}
	name := p.advance().val
	params, err := p.parseParams()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBody()
	if err != nil {
		return nil, err
	}
	return []stmt{&funcDefStmt{baseStmt: baseStmt{ln}, name: name, params: params, body: body}}, nil
}

// parseParams parses a parameter list.
func (p *parser) parseParams() ([]paramDecl, error) {
	var out []paramDecl
	if !p.eatOp("(") {
		return nil, p.syntaxErr("invalid syntax")
	}
	if p.eatOp(")") {
		return out, nil
	}
	sawStar := false
	for {
		if p.eatOp("**") {
			if p.peekKind() != tName {
				return nil, p.syntaxErr("invalid syntax")
			}
			out = append(out, paramDecl{name: p.advance().val, kind: 3})
			p.eatOp(",")
			break
		}
		if p.eatOp("*") {
			sawStar = true
			if p.isOp(")") {
				break
			}
			if p.peekKind() != tName {
				return nil, p.syntaxErr("invalid syntax")
			}
			out = append(out, paramDecl{name: p.advance().val, kind: 1})
			if !p.eatOp(",") {
				break
			}
			continue
		}
		if p.peekKind() != tName {
			return nil, p.syntaxErr("invalid syntax")
		}
		name := p.advance().val
		var deflt expr
		if p.eatOp("=") {
			d, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			deflt = d
		}
		kind := 0
		if sawStar {
			kind = 2
		}
		out = append(out, paramDecl{name: name, kind: kind, deflt: deflt})
		if !p.eatOp(",") {
			break
		}
	}
	if !p.eatOp(")") {
		return nil, p.syntaxErr("invalid syntax")
	}
	return out, nil
}

func (p *parser) parseTry() ([]stmt, error) {
	ln := p.cur().line
	p.pos++
	body, err := p.parseBody()
	if err != nil {
		return nil, err
	}
	var handlers []exceptHandler
	var orelse []stmt
	var finalbody []stmt
	for p.isKw("except") {
		p.pos++
		var typ expr
		var name string
		if !p.isOp(":") {
			typ, err = p.parseExprList()
			if err != nil {
				return nil, err
			}
			if p.eatKw("as") {
				if p.peekKind() != tName {
					return nil, p.syntaxErr("invalid syntax")
				}
				name = p.advance().val
			}
		}
		hbody, err := p.parseBody()
		if err != nil {
			return nil, err
		}
		handlers = append(handlers, exceptHandler{typ: typ, name: name, body: hbody})
	}
	if p.isKw("else") {
		p.pos++
		orelse, err = p.parseBody()
		if err != nil {
			return nil, err
		}
	}
	if p.isKw("finally") {
		p.pos++
		finalbody, err = p.parseBody()
		if err != nil {
			return nil, err
		}
	}
	if len(handlers) == 0 && len(finalbody) == 0 {
		return nil, p.syntaxErr("invalid syntax")
	}
	return []stmt{&tryStmt{baseStmt: baseStmt{ln}, body: body, handlers: handlers, orelse: orelse, finalbody: finalbody}}, nil
}

// ---------------------------------------------------------------- expressions

func (p *parser) parseExprList() (expr, error) {
	first, err := p.parseConditional()
	if err != nil {
		return nil, err
	}
	if !p.isOp(",") {
		return first, nil
	}
	items := []expr{first}
	ln := first.line()
	for p.eatOp(",") {
		if p.exprEnds() {
			break
		}
		it, err := p.parseConditional()
		if err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return &tupleExpr{baseExpr: baseExpr{ln}, items: items, kind: 0}, nil
}

func (p *parser) exprEnds() bool {
	switch p.peekKind() {
	case tEOF, tNewline, tDedent:
		return true
	case tKeyword:
		return true
	case tOp:
		switch p.cur().val {
		case ")", "]", "}", "=", ";", ":":
			return true
		}
	}
	return false
}

func (p *parser) parseConditional() (expr, error) {
	if p.isKw("lambda") {
		return p.parseLambda()
	}
	test, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.isKw("if") {
		ln := test.line()
		p.pos++
		cond, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		var orelse expr
		if p.eatKw("else") {
			orelse, err = p.parseConditional()
			if err != nil {
				return nil, err
			}
		}
		return &ifExpExpr{baseExpr: baseExpr{ln}, test: cond, body: test, orelse: orelse}, nil
	}
	return test, nil
}

func (p *parser) parseLambda() (expr, error) {
	ln := p.cur().line
	p.pos++
	params, err := p.parseLambdaParams()
	if err != nil {
		return nil, err
	}
	if !p.eatOp(":") {
		return nil, p.syntaxErr("invalid syntax")
	}
	body, err := p.parseConditional()
	if err != nil {
		return nil, err
	}
	return &lambdaExpr{baseExpr: baseExpr{ln}, params: params, body: body}, nil
}

func (p *parser) parseLambdaParams() ([]paramDecl, error) {
	var out []paramDecl
	sawStar := false
	for {
		if p.isOp(":") {
			break
		}
		if p.eatOp("**") {
			if p.peekKind() != tName {
				return nil, p.syntaxErr("invalid syntax")
			}
			out = append(out, paramDecl{name: p.advance().val, kind: 3})
			p.eatOp(",")
			break
		}
		if p.eatOp("*") {
			sawStar = true
			if p.isOp(":") || p.isOp(",") {
				continue
			}
			if p.peekKind() != tName {
				return nil, p.syntaxErr("invalid syntax")
			}
			out = append(out, paramDecl{name: p.advance().val, kind: 1})
			if !p.eatOp(",") {
				break
			}
			continue
		}
		if p.peekKind() != tName {
			return nil, p.syntaxErr("invalid syntax")
		}
		name := p.advance().val
		var deflt expr
		if p.eatOp("=") {
			d, err := p.parseConditional()
			if err != nil {
				return nil, err
			}
			deflt = d
		}
		kind := 0
		if sawStar {
			kind = 2
		}
		out = append(out, paramDecl{name: name, kind: kind, deflt: deflt})
		if !p.eatOp(",") {
			break
		}
	}
	return out, nil
}

func (p *parser) parseOr() (expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	if !p.isKw("or") {
		return left, nil
	}
	ln := left.line()
	values := []expr{left}
	for p.eatKw("or") {
		v, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return &boolOpExpr{baseExpr: baseExpr{ln}, op: "or", values: values}, nil
}

func (p *parser) parseAnd() (expr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	if !p.isKw("and") {
		return left, nil
	}
	ln := left.line()
	values := []expr{left}
	for p.eatKw("and") {
		v, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return &boolOpExpr{baseExpr: baseExpr{ln}, op: "and", values: values}, nil
}

func (p *parser) parseNot() (expr, error) {
	if p.isKw("not") {
		ln := p.cur().line
		p.pos++
		operand, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &unaryExpr{baseExpr: baseExpr{ln}, op: "not", operand: operand}, nil
	}
	return p.parseComparison()
}

var comparisonOps = map[string]bool{
	"<": true, ">": true, "<=": true, ">=": true, "==": true, "!=": true,
}

func (p *parser) parseComparison() (expr, error) {
	left, err := p.parseBinop(0)
	if err != nil {
		return nil, err
	}
	var ops []string
	var right []expr
	ln := left.line()
	for {
		var op string
		if p.cur().kind == tOp && comparisonOps[p.cur().val] {
			op = p.cur().val
		} else if p.isKw("in") {
			op = "in"
		} else if p.isKw("is") {
			op = "is"
		}
		if op == "" {
			break
		}
		p.pos++
		if op == "is" && p.eatKw("not") {
			op = "is not"
		} else if op == "in" && p.isKw("not") {
			p.pos++
			op = "not in"
		}
		r, err := p.parseBinop(0)
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
		right = append(right, r)
	}
	if len(ops) == 0 {
		return left, nil
	}
	return &compareExpr{baseExpr: baseExpr{ln}, left: left, ops: ops, right: right}, nil
}

var binopLevels = [][]string{
	{"|"},
	{"^"},
	{"&"},
	{"<<", ">>"},
	{"+", "-"},
	{"*", "/", "//", "%"},
}

func (p *parser) parseBinop(level int) (expr, error) {
	if level == len(binopLevels) {
		return p.parseUnary()
	}
	left, err := p.parseBinop(level + 1)
	if err != nil {
		return nil, err
	}
	for {
		op := ""
		for _, cand := range binopLevels[level] {
			if p.isOp(cand) {
				op = cand
				break
			}
		}
		if op == "" {
			return left, nil
		}
		ln := left.line()
		p.pos++
		right, err := p.parseBinop(level + 1)
		if err != nil {
			return nil, err
		}
		left = &binExpr{baseExpr: baseExpr{ln}, left: left, op: op, right: right}
	}
}

func (p *parser) parseUnary() (expr, error) {
	t := p.cur()
	if t.kind == tOp && (t.val == "-" || t.val == "+" || t.val == "~") {
		p.pos++
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &unaryExpr{baseExpr: baseExpr{t.line}, op: t.val, operand: operand}, nil
	}
	return p.parsePower()
}

func (p *parser) parsePower() (expr, error) {
	base, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}
	if p.isOp("**") {
		ln := base.line()
		p.pos++
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &binExpr{baseExpr: baseExpr{ln}, left: base, op: "**", right: right}, nil
	}
	return base, nil
}

func (p *parser) parsePostfix() (expr, error) {
	e, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	for {
		switch {
		case p.isOp("("):
			c, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			c.fn = e
			e = c
		case p.isOp("["):
			p.pos++
			idx, err := p.parseSubscript()
			if err != nil {
				return nil, err
			}
			if !p.eatOp("]") {
				return nil, p.syntaxErr("invalid syntax")
			}
			e = &subExpr{baseExpr: baseExpr{e.line()}, val: e, index: idx}
		case p.isOp("."):
			p.pos++
			if p.peekKind() != tName && p.peekKind() != tKeyword {
				return nil, p.syntaxErr("invalid syntax")
			}
			attr := p.advance().val
			e = &attrExpr{baseExpr: baseExpr{e.line()}, val: e, attr: attr}
		default:
			return e, nil
		}
	}
}

func (p *parser) parseSubscript() (expr, error) {
	ln := p.cur().line
	var low, high, step expr
	hasLow := false
	hasColon := false
	if !p.isOp(":") && !p.isOp(",") {
		e, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		if !p.isOp(":") && !p.isOp(",") {
			return e, nil
		}
		low = e
		hasLow = true
	}
	if p.isOp(",") {
		items := []expr{}
		if hasLow {
			items = append(items, low)
		}
		for p.eatOp(",") {
			if p.isOp("]") {
				break
			}
			it, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			items = append(items, it)
		}
		return &tupleExpr{baseExpr: baseExpr{ln}, items: items, kind: 0}, nil
	}
	if p.eatOp(":") {
		hasColon = true
		if !p.sliceEnd() {
			h, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			high = h
		}
		if p.eatOp(":") {
			if !p.sliceEnd() {
				s, err := p.parseExprList()
				if err != nil {
					return nil, err
				}
				step = s
			}
		}
	}
	if !hasLow && !hasColon {
		return nil, p.syntaxErr("invalid syntax")
	}
	return &sliceExpr{baseExpr: baseExpr{ln}, low: low, high: high, step: step}, nil
}

func (p *parser) sliceEnd() bool {
	if p.peekKind() != tOp {
		return true
	}
	switch p.cur().val {
	case "]", ",", ":", "=", ")":
		return true
	}
	return false
}

func (p *parser) parseCallArgs() (*callExpr, error) {
	ln := p.cur().line
	p.pos++
	c := &callExpr{baseExpr: baseExpr{ln}}
	if p.eatOp(")") {
		return c, nil
	}
	for {
		if p.eatOp("*") {
			v, err := p.parseConditional()
			if err != nil {
				return nil, err
			}
			c.star = v
		} else if p.eatOp("**") {
			v, err := p.parseConditional()
			if err != nil {
				return nil, err
			}
			c.dstar = v
		} else if p.peekKind() == tName && p.peekKwAssign() {
			name := p.advance().val
			p.pos++
			v, err := p.parseConditional()
			if err != nil {
				return nil, err
			}
			c.kwargs = append(c.kwargs, kwArg{name: name, value: v})
		} else {
			v, err := p.parseConditional()
			if err != nil {
				return nil, err
			}
			c.args = append(c.args, v)
		}
		if !p.eatOp(",") {
			break
		}
		if p.isOp(")") {
			break
		}
	}
	if !p.eatOp(")") {
		return nil, p.syntaxErr("invalid syntax")
	}
	return c, nil
}

func (p *parser) peekKwAssign() bool {
	if p.pos+1 >= len(p.toks) {
		return false
	}
	nxt := &p.toks[p.pos+1]
	return nxt.kind == tOp && nxt.val == "="
}

func (p *parser) parseAtom() (expr, error) {
	t := p.cur()
	ln := t.line
	switch t.kind {
	case tNumber:
		p.pos++
		return p.numberExpr(*t)
	case tString:
		var parts []expr
		for p.peekKind() == tString {
			st := p.advance()
			e, err := p.stringExpr(st)
			if err != nil {
				return nil, err
			}
			if len(parts) > 0 {
				if lc, ok := parts[len(parts)-1].(*constExpr); ok {
					if nc, ok2 := e.(*constExpr); ok2 {
						ls, ok3 := lc.val.(*pyStrT)
						ns, ok4 := nc.val.(*pyStrT)
						if ok3 && ok4 {
							parts[len(parts)-1] = &constExpr{baseExpr: baseExpr{ln}, val: strVal(ls.v + ns.v)}
							continue
						}
					}
				}
			}
			parts = append(parts, e)
		}
		if len(parts) == 1 {
			return parts[0], nil
		}
		if len(parts) == 0 {
			return nil, p.syntaxErr("invalid syntax")
		}
		js := &joinedStrExpr{baseExpr: baseExpr{ln}}
		for _, part := range parts {
			if j, ok := part.(*joinedStrExpr); ok {
				js.parts = append(js.parts, j.parts...)
				continue
			}
			if c, ok := part.(*constExpr); ok {
				if s, ok2 := c.val.(*pyStrT); ok2 {
					js.parts = append(js.parts, &constExpr{baseExpr: baseExpr{ln}, val: strVal(s.v)})
					continue
				}
			}
			return nil, p.syntaxErr("cannot mix bytes and nonbytes literals")
		}
		return js, nil
	case tName:
		p.pos++
		switch t.val {
		case "True":
			return &constExpr{baseExpr: baseExpr{ln}, val: TrueVal}, nil
		case "False":
			return &constExpr{baseExpr: baseExpr{ln}, val: FalseVal}, nil
		case "None":
			return &constExpr{baseExpr: baseExpr{ln}, val: NoneVal}, nil
		}
		return &nameExpr{baseExpr: baseExpr{ln}, id: t.val}, nil
	case tKeyword:
		switch t.val {
		case "True", "False", "None":
			p.pos++
			var v Value = NoneVal
			switch t.val {
			case "True":
				v = TrueVal
			case "False":
				v = FalseVal
			}
			return &constExpr{baseExpr: baseExpr{ln}, val: v}, nil
		case "not":
			p.pos++
			operand, err := p.parseNot()
			if err != nil {
				return nil, err
			}
			return &unaryExpr{baseExpr: baseExpr{ln}, op: "not", operand: operand}, nil
		case "lambda":
			return p.parseLambda()
		}
		return nil, p.syntaxErr("invalid syntax")
	case tOp:
		switch t.val {
		case "(":
			p.pos++
			if p.eatOp(")") {
				return &tupleExpr{baseExpr: baseExpr{ln}}, nil
			}
			first, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			if p.isKw("for") {
				return p.parseComprehensionTail(first, ln, true)
			}
			if !p.eatOp(")") {
				return nil, p.syntaxErr("invalid syntax")
			}
			return first, nil
		case "[":
			p.pos++
			if p.eatOp("]") {
				return &listExpr{baseExpr: baseExpr{ln}}, nil
			}
			first, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			if p.isKw("for") {
				return p.parseComprehensionTail(first, ln, false)
			}
			if !p.eatOp("]") {
				return nil, p.syntaxErr("invalid syntax")
			}
			if tu, ok := first.(*tupleExpr); ok {
				return &listExpr{baseExpr: baseExpr{ln}, items: tu.items}, nil
			}
			return &listExpr{baseExpr: baseExpr{ln}, items: []expr{first}}, nil
		case "{":
			p.pos++
			if p.eatOp("}") {
				return &dictExpr{baseExpr: baseExpr{ln}}, nil
			}
			first, err := p.parseConditional()
			if err != nil {
				return nil, err
			}
			if p.eatOp(":") {
				val, err := p.parseConditional()
				if err != nil {
					return nil, err
				}
				if p.isKw("for") {
					return p.parseDictCompTail(first, val, ln)
				}
				d := &dictExpr{baseExpr: baseExpr{ln}}
				d.keys = append(d.keys, first)
				d.vals = append(d.vals, val)
				for p.eatOp(",") {
					if p.isOp("}") {
						break
					}
					k2, err := p.parseConditional()
					if err != nil {
						return nil, err
					}
					if !p.eatOp(":") {
						return nil, p.syntaxErr("invalid syntax")
					}
					v2, err := p.parseConditional()
					if err != nil {
						return nil, err
					}
					d.keys = append(d.keys, k2)
					d.vals = append(d.vals, v2)
				}
				if !p.eatOp("}") {
					return nil, p.syntaxErr("invalid syntax")
				}
				return d, nil
			}
			if p.isKw("for") {
				return p.parseComprehensionTail(first, ln, false)
			}
			s := &setExpr{baseExpr: baseExpr{ln}}
			s.items = append(s.items, first)
			for p.eatOp(",") {
				if p.isOp("}") {
					break
				}
				it, err := p.parseConditional()
				if err != nil {
					return nil, err
				}
				s.items = append(s.items, it)
			}
			if !p.eatOp("}") {
				return nil, p.syntaxErr("invalid syntax")
			}
			return s, nil
		case "*":
			p.pos++
			v, err := p.parseUnary()
			if err != nil {
				return nil, err
			}
			return &starredExpr{baseExpr: baseExpr{ln}, val: v}, nil
		}
	}
	return nil, p.syntaxErr("invalid syntax")
}

func (p *parser) parseComprehensionTail(first expr, ln int, isGen bool) (expr, error) {
	clauses, err := p.parseCompClauses()
	if err != nil {
		return nil, err
	}
	closing := "]"
	if isGen {
		closing = ")"
	}
	if !p.eatOp(closing) {
		return nil, p.syntaxErr("invalid syntax")
	}
	if isGen {
		return &genExpExpr{baseExpr: baseExpr{ln}, item: first, clauses: clauses}, nil
	}
	return &listCompExpr{baseExpr: baseExpr{ln}, item: first, clauses: clauses}, nil
}

func (p *parser) parseDictCompTail(k, v expr, ln int) (expr, error) {
	clauses, err := p.parseCompClauses()
	if err != nil {
		return nil, err
	}
	if !p.eatOp("}") {
		return nil, p.syntaxErr("invalid syntax")
	}
	return &dictCompExpr{baseExpr: baseExpr{ln}, key: k, val: v, clauses: clauses}, nil
}

func (p *parser) parseCompClauses() ([]compClause, error) {
	var clauses []compClause
	for p.isKw("for") {
		p.pos++
		var targets []expr
		for {
			tg, err := p.parseTarget()
			if err != nil {
				return nil, err
			}
			targets = append(targets, tg)
			if !p.eatOp(",") {
				break
			}
			if p.isKw("in") {
				break
			}
		}
		if !p.eatKw("in") {
			return nil, p.syntaxErr("invalid syntax")
		}
		iter, err := p.parseConditional()
		if err != nil {
			return nil, err
		}
		var conds []expr
		for p.isKw("if") {
			p.pos++
			c, err := p.parseConditional()
			if err != nil {
				return nil, err
			}
			conds = append(conds, c)
		}
		clauses = append(clauses, compClause{target: targets, iter: iter, conds: conds})
	}
	return clauses, nil
}

func (p *parser) numberExpr(t token) (expr, error) {
	ln := t.line
	switch t.prefix {
	case "hex":
		n := new(big.Int)
		if _, ok := n.SetString(t.val, 16); !ok {
			return nil, p.syntaxErr("invalid hexadecimal literal")
		}
		return &constExpr{baseExpr: baseExpr{ln}, val: &pyIntT{n}}, nil
	case "oct":
		n := new(big.Int)
		if _, ok := n.SetString(t.val, 8); !ok {
			return nil, p.syntaxErr("invalid octal literal")
		}
		return &constExpr{baseExpr: baseExpr{ln}, val: &pyIntT{n}}, nil
	case "bin":
		n := new(big.Int)
		if _, ok := n.SetString(t.val, 2); !ok {
			return nil, p.syntaxErr("invalid binary literal")
		}
		return &constExpr{baseExpr: baseExpr{ln}, val: &pyIntT{n}}, nil
	}
	if t.float {
		f, err := strconv.ParseFloat(t.val, 64)
		if err != nil {
			return nil, p.syntaxErr("invalid decimal literal")
		}
		return &constExpr{baseExpr: baseExpr{ln}, val: Float(f)}, nil
	}
	n := new(big.Int)
	if _, ok := n.SetString(t.val, 10); !ok {
		return nil, p.syntaxErr("invalid decimal literal")
	}
	return &constExpr{baseExpr: baseExpr{ln}, val: &pyIntT{n}}, nil
}

// stringExpr converts a string token into an AST node.
func (p *parser) stringExpr(t token) (expr, error) {
	ln := t.line
	if strings.Contains(strings.ToLower(t.prefix), "f") {
		return p.parseFString(t.val, ln, strings.Contains(strings.ToLower(t.prefix), "r"))
	}
	if t.isBytes {
		return &constExpr{baseExpr: baseExpr{ln}, val: &pyBytesT{[]byte(t.val)}}, nil
	}
	return &constExpr{baseExpr: baseExpr{ln}, val: strVal(t.val)}, nil
}

// parseFString parses the body of an f-string into a joined string.
func (p *parser) parseFString(body string, ln int, isRaw bool) (expr, error) {
	js := &joinedStrExpr{baseExpr: baseExpr{ln}}
	rs := []rune(body)
	i := 0
	var literal strings.Builder
	flush := func() {
		if literal.Len() > 0 {
			s := literal.String()
			if !isRaw {
				s = unescapeString(s, false)
			}
			js.parts = append(js.parts, &constExpr{baseExpr: baseExpr{ln}, val: strVal(s)})
			literal.Reset()
		}
	}
	for i < len(rs) {
		c := rs[i]
		if c == '{' {
			if i+1 < len(rs) && rs[i+1] == '{' {
				literal.WriteRune('{')
				i += 2
				continue
			}
			flush()
			j := i + 1
			var field []rune
			depth := 1
			for j < len(rs) && depth > 0 {
				if rs[j] == '{' {
					depth++
				} else if rs[j] == '}' {
					depth--
					if depth == 0 {
						break
					}
				}
				field = append(field, rs[j])
				j++
			}
			if depth != 0 {
				return nil, p.syntaxErr("f-string: expecting '}'")
			}
			fieldStr := string(field)
			debug := ""
			if k := strings.LastIndex(fieldStr, "="); k > 0 {
				after := fieldStr[k+1:]
				if after == "" || strings.HasPrefix(after, " ") || strings.HasPrefix(after, "!") || strings.HasPrefix(after, ":") {
					debug = fieldStr[:k+1]
					fieldStr = strings.TrimRight(fieldStr[:k], " ")
				}
			}
			conversion := ""
			spec := ""
			if head, conv, rest, ok := splitFString(fieldStr); ok {
				conversion = conv
				fieldStr = head
				spec = rest
			}
			sub, err := ParseExpression(fieldStr)
			if err != nil {
				return nil, err
			}
			fv := &formattedValueExpr{baseExpr: baseExpr{ln}, val: sub, conversion: conversion}
			if spec != "" {
				specExpr, err := p.parseSpecTemplate(spec, ln, isRaw)
				if err != nil {
					return nil, err
				}
				fv.formatSpec = specExpr
			}
			if debug != "" {
				fv.debugText = debug
			}
			js.parts = append(js.parts, fv)
			i = j + 1
			continue
		}
		if c == '}' {
			if i+1 < len(rs) && rs[i+1] == '}' {
				literal.WriteRune('}')
				i += 2
				continue
			}
			return nil, p.syntaxErr("f-string: single '}' is not allowed")
		}
		literal.WriteRune(c)
		i++
	}
	flush()
	if len(js.parts) == 0 {
		return &constExpr{baseExpr: baseExpr{ln}, val: strVal("")}, nil
	}
	return js, nil
}

// splitFString separates expression, conversion and format spec.
func splitFString(s string) (head, conv, spec string, ok bool) {
	depth := 0
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '\'', '"':
			if quote == 0 {
				quote = c
			} else if quote == c {
				quote = 0
			}
		}
		if quote != 0 {
			continue
		}
		if depth == 0 && c == '!' && i+1 < len(s) {
			nxt := s[i+1]
			if (nxt == 's' || nxt == 'r' || nxt == 'a') && (i+2 >= len(s) || s[i+2] == ':' || s[i+2] == ' ') {
				head = s[:i]
				conv = string(nxt)
				rest := s[i+2:]
				if strings.HasPrefix(rest, ":") {
					spec = rest[1:]
				} else {
					spec = rest
				}
				return head, conv, spec, true
			}
		}
		if depth == 0 && c == ':' {
			return s[:i], "", s[i+1:], true
		}
	}
	return s, "", "", false
}

// parseSpecTemplate parses the format spec of an f-string with nested fields.
func (p *parser) parseSpecTemplate(spec string, ln int, isRaw bool) (expr, error) {
	if !strings.Contains(spec, "{") {
		return &constExpr{baseExpr: baseExpr{ln}, val: strVal(spec)}, nil
	}
	js := &joinedStrExpr{baseExpr: baseExpr{ln}}
	rs := []rune(spec)
	i := 0
	var literal strings.Builder
	for i < len(rs) {
		c := rs[i]
		if c == '{' {
			if i+1 < len(rs) && rs[i+1] == '{' {
				literal.WriteRune('{')
				i += 2
				continue
			}
			if literal.Len() > 0 {
				js.parts = append(js.parts, &constExpr{baseExpr: baseExpr{ln}, val: strVal(literal.String())})
				literal.Reset()
			}
			depth := 1
			j := i + 1
			var field []rune
			for j < len(rs) && depth > 0 {
				if rs[j] == '{' {
					depth++
				} else if rs[j] == '}' {
					depth--
					if depth == 0 {
						break
					}
				}
				field = append(field, rs[j])
				j++
			}
			sub, err := ParseExpression(string(field))
			if err != nil {
				return nil, err
			}
			js.parts = append(js.parts, sub)
			i = j + 1
			continue
		}
		literal.WriteRune(c)
		i++
	}
	if literal.Len() > 0 {
		js.parts = append(js.parts, &constExpr{baseExpr: baseExpr{ln}, val: strVal(literal.String())})
	}
	return js, nil
}
