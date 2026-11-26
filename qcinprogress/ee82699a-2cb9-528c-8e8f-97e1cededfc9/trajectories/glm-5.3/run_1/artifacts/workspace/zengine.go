// Expression engine: parses TALES expressions and assigns values.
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

import "strings"

// exprEngine is the ExpressionEngine: it parses expressions with an
// ExpressionParser and converts results.
type exprEngine struct {
	parser        *expressionParser
	charEscape    []string
	defaultExpr   expr
	defaultMarker Value
	literalFalse  bool
}

// expressionParser maps prefixes to expression factories.
type expressionParser struct {
	factories       map[string]func(*Token) exprFactory
	defaultExprType string
}

func (p *expressionParser) parse(s *Token) (exprFactory, error) {
	if prefix, end, ok := matchPrefix(s.s); ok {
		expr := s.slice(end, len(s.s))
		factory, ok2 := p.factories[prefix]
		if !ok2 {
			return nil, zraiseLookupError("Unknown expression type: '" + prefix + "'.")
		}
		return factory(expr), nil
	}
	factory, ok := p.factories[p.defaultExprType]
	if !ok {
		return nil, zraiseLookupError("Unknown expression type: '" + p.defaultExprType + "'.")
	}
	return factory(s), nil
}

// exprCompiler is the ExpressionCompiler: wraps an expression with
// conversion steps.
type exprCompiler struct {
	factory      exprFactory
	engine       *exprEngine
	tok          *Token
	handleErrors bool
	charEscape   []string
}

// parse is the engine.parse used by expression factories.
func (e *exprEngine) parse(s *Token, handleErrors bool) (*exprCompiler, error) {
	factory, err := e.parser.parse(s)
	if err != nil {
		return nil, err
	}
	return &exprCompiler{
		factory:      factory,
		engine:       e,
		tok:          s,
		handleErrors: handleErrors,
		charEscape:   e.charEscape,
	}, nil
}

func (c *exprCompiler) assignValue(target *nameExpr) ([]stmt, error) {
	return c.run(target, "")
}

func (c *exprCompiler) assignText(target *nameExpr) ([]stmt, error) {
	return c.run(target, "text")
}

func (c *exprCompiler) assignBool(target *nameExpr, s string) ([]stmt, error) {
	return c.run(target, "bool", s)
}

func (c *exprCompiler) run(target *nameExpr, resultType string, args ...string) ([]stmt, error) {
	stmts, err := c.factory.compile(target, c.engine, c.engine.parse)
	if err != nil {
		return nil, err
	}
	if resultType != "" {
		var steps []stmt
		if resultType == "text" {
			steps = c.engine.convertText(target, c.charEscape)
		} else if resultType == "bool" {
			steps = c.engine.convertBool(target, args[0])
		}
		stmts = append(stmts, steps...)
	}
	if c.handleErrors && c.tok != nil {
		trimmed := strings.TrimSpace(c.tok.s)
		stmts = append([]stmt{&setTokenStmt{pos: c.tok.pos + (len(c.tok.s) - len(strings.TrimLeft(c.tok.s, " \t\n\r\v\f"))) + (len(trimmed) - len(strings.TrimLeft(trimmed, " \t\n\r\v\f"))) - (len(trimmed) - len(strings.TrimLeft(trimmed, " \t\n\r\v\f")))}}, stmts...)
		stmts[0] = &setTokenStmt{pos: c.tok.pos + len(c.tok.s) - len(strings.TrimLeft(c.tok.s, " \t\n\r\v\f")) + len(trimmed) - len(strings.TrimLeft(trimmed, " \t\n\r\v\f")) - len(trimmed) + len(strings.TrimLeft(trimmed, " \t\n\r\v\f")) - len(strings.TrimRight(trimmed, " \t\n\r\v\f"))}
		stmts[0] = &setTokenStmt{pos: c.tok.pos + len(c.tok.s) - len(strings.TrimLeft(c.tok.s, " \t\n\r\v\f")) - len(strings.TrimRight(trimmed, " \t\n\r\v\f"))}
	}
	return stmts, nil
}

// convertBool mirrors _convert_bool.
func (e *exprEngine) convertBool(target *nameExpr, s string) []stmt {
	return []stmt{&ifStmt{
		test: &compareExpr{
			left:  &nameExpr{id: target.id, kind: 0},
			ops:   []string{"is"},
			right: []expr{&constExpr{val: NoneVal}},
		},
		body: []stmt{&assignStmt{
			targets: []expr{&nameExpr{id: target.id, kind: 1}, &constExpr{val: NoneVal}},
		}},
		orelse: []stmt{&assignStmt{
			targets: []expr{&nameExpr{id: target.id, kind: 1}, &constExpr{val: strVal(s)}},
		}},
	}}
}

// convertText mirrors _convert_text/_convert_structure.
func (e *exprEngine) convertText(target *nameExpr, charEscape []string) []stmt {
	return []stmt{&assignStmt{
		targets: []expr{&nameExpr{id: target.id, kind: 1}, &callExpr{
			fn:   &nameExpr{id: "__convert", kind: 0},
			args: []expr{&nameExpr{id: target.id, kind: 0}},
		}},
	}}
}

// zraiseLookupError raises the LookupError of an unknown expression type.
func zraiseLookupError(msg string) error {
	return raiseErr(newExc("LookupError", strVal(msg)))
}
