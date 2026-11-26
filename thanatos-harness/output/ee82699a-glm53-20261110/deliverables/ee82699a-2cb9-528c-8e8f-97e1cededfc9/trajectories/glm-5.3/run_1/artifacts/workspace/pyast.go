// Python AST for the code the template compiler generates and the Python
// expressions and code blocks templates contain.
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

import "math/big"

// ---------------------------------------------------------------- expressions

type expr interface {
	isExpr()
	line() int
}

type baseExpr struct{ ln int }

func (baseExpr) isExpr()     {}
func (b baseExpr) line() int { return b.ln }

// constExpr is a literal constant (None, True, False, numbers, strings, ...).
type constExpr struct {
	baseExpr
	val Value
}

// nameExpr loads or stores a name.  kind: 0 load, 1 store, 2 delete.
type nameExpr struct {
	baseExpr
	id   string
	kind int
}

// attrExpr is attribute access (load) or setattr (store).
type attrExpr struct {
	baseExpr
	val  expr
	attr string
	kind int
	// 0 load, 1 store, 2 delete
}

// subExpr is subscript x[k] (load/store/delete).
type subExpr struct {
	baseExpr
	val   expr
	index expr
	kind  int
}

// sliceExpr is a slice literal [a:b:c] used inside subscripts.
type sliceExpr struct {
	baseExpr
	low, high, step expr
}

// tupleExpr is a tuple display; kind 0 load, 1 store.
type tupleExpr struct {
	baseExpr
	items []expr
	kind  int
}

// listExpr is a list display.
type listExpr struct {
	baseExpr
	items []expr
}

// dictExpr is a dict display {k: v}.
type dictExpr struct {
	baseExpr
	keys, vals []expr
}

// setExpr is a set display {a, b}.
type setExpr struct {
	baseExpr
	items []expr
}

// callExpr is a function call with positional and keyword arguments and
// star-args.
type callExpr struct {
	baseExpr
	fn     expr
	args   []expr
	kwargs []kwArg
	star   expr // *args or nil
	dstar  expr // **kwargs or nil
}

type kwArg struct {
	name  string
	value expr
}

// binExpr covers arithmetic and comparisons.
type binExpr struct {
	baseExpr
	left, right expr
	op          string
}

type boolOpExpr struct {
	baseExpr
	op     string // "and" or "or"
	values []expr
}

type unaryExpr struct {
	baseExpr
	op      string // "not", "-", "+", "~"
	operand expr
}

// compareExpr is a chained comparison.
type compareExpr struct {
	baseExpr
	left  expr
	ops   []string
	right []expr
}

type ifExpExpr struct {
	baseExpr
	test, body, orelse expr
}

type lambdaExpr struct {
	baseExpr
	params []paramDecl
	body   expr
}

type paramDecl struct {
	name  string
	kind  int // 0 positional (maybe with default), 1 *args, 2 keyword-only, 3 **kwargs
	deflt expr
}

// comprehension clauses
type compClause struct {
	target []expr
	iter   expr
	conds  []expr
}

type listCompExpr struct {
	baseExpr
	item    expr
	clauses []compClause
}

type setCompExpr struct {
	baseExpr
	item    expr
	clauses []compClause
}

type dictCompExpr struct {
	baseExpr
	key, val expr
	clauses  []compClause
}

type genExpExpr struct {
	baseExpr
	item    expr
	clauses []compClause
}

// f-string support
type joinedStrExpr struct {
	baseExpr
	parts []expr // constExpr or formattedValueExpr
}

type formattedValueExpr struct {
	baseExpr
	val        expr
	conversion string // "", "s", "r", "a"
	formatSpec expr
	// debug text for f"{x=}" handling
	debugText string
}

// starredExpr is *x inside call arguments and assignment targets.
type starredExpr struct {
	baseExpr
	val expr
}

// symbolExpr produces a value known at compile time (chameleon Symbol/Builtin).
type symbolExpr struct {
	baseExpr
	val Value
}

// ---------------------------------------------------------------- statements

type stmt interface {
	isStmt()
	line() int
}

type baseStmt struct{ ln int }

func (baseStmt) isStmt()     {}
func (b baseStmt) line() int { return b.ln }

type assignStmt struct {
	baseStmt
	targets []expr // last is the value
}

type augAssignStmt struct {
	baseStmt
	target expr
	op     string
	val    expr
}

type exprStmt struct {
	baseStmt
	val expr
}

type ifStmt struct {
	baseStmt
	test   expr
	body   []stmt
	orelse []stmt
}

type whileStmt struct {
	baseStmt
	test   expr
	body   []stmt
	orelse []stmt
}

type forStmt struct {
	baseStmt
	target []expr
	iter   expr
	body   []stmt
	orelse []stmt
}

type funcDefStmt struct {
	baseStmt
	name   string
	params []paramDecl
	body   []stmt
}

type returnStmt struct {
	baseStmt
	val expr
}

type passStmt struct{ baseStmt }

type breakStmt struct{ baseStmt }

type continueStmt struct{ baseStmt }

type delStmt struct {
	baseStmt
	targets []expr
}

type assertStmt struct {
	baseStmt
	test expr
	msg  expr
}

type raiseStmt struct {
	baseStmt
	exc   expr
	cause expr
	bare  bool // raise with no arguments
}

// tryStmt implements try/except/else/finally.
type tryStmt struct {
	baseStmt
	body      []stmt
	handlers  []exceptHandler
	orelse    []stmt
	finalbody []stmt
}

type exceptHandler struct {
	typ  expr // nil means bare except
	name string
	body []stmt
}

type globalStmt struct {
	baseStmt
	names []string
}

// withStmt is unsupported in code blocks, but appears in generated snippets
// never; kept for completeness.
type withStmt struct {
	baseStmt
	items []withItem
	body  []stmt
}

type withItem struct {
	ctx     expr
	optVars []expr
}

// emitTextStmt is the chameleon EmitText node: append a literal.
type emitTextStmt struct {
	baseStmt
	s string
}

// setTokenStmt is the chameleon TokenRef node: set the current token pos.
type setTokenStmt struct {
	baseStmt
	pos int
}

// tokenValueStmt yields the token info for the current position (used by
// the error handler in generated render functions).
type nopStmt struct{ baseStmt }

// bigZero is a shared constant.
var bigZero = big.NewInt(0)
