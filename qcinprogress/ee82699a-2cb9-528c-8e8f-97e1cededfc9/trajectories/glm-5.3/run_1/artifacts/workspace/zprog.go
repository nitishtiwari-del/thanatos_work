// Program nodes, TALES expression types and TAL/i18n attribute parsing.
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
	"regexp"
	"strings"
	"unicode"
)

// ---------------------------------------------------------------- nodes

type znode interface{ isZNode() }

type znBase struct{}

func (znBase) isZNode() {}

type znSequence struct{ items []znode }
type znElement struct{ start, content, end znode }
type znText struct{ value string }
type znStart struct {
	name       string
	prefix     string
	suffix     string
	suffixNone bool
	attributes znode
}
type znEnd struct {
	name       string
	space      string
	prefix     string
	suffix     string
	suffixNone bool
}
type znAttribute struct {
	name    string
	value   znode
	quote   string
	eq      string
	space   string
	deflt   expr
	filters []znode
}
type znDictAttributes struct {
	expression znode
	charEscape []string
	quote      string
	exclude    []string
	boolNames  []string
}
type znContent struct {
	expression znode
	charEscape bool
	translate  bool
}
type znInterpolation struct {
	value       znode // znValue or znSubstitution
	bracesReq   bool
	translation bool
}
type znValue struct {
	value  *Token
	deflt  expr
	marker Value
}
type znSub struct {
	value      *Token
	charEscape []string
	deflt      expr
	marker     Value
	litFalse   bool
}
type znBoolean struct {
	value  *Token
	s      string
	deflt  expr
	marker Value
}
type znNegate struct{ val znode }
type znAnd struct{ exprs []znode }
type znOr struct{ exprs []znode }
type znBinOp struct {
	left  znode
	right znode
	op    int // 0 is, 1 is not, 2 ==
}
type znCache struct {
	exprs []znode
	node  znode
}
type znCancel struct {
	exprs []znode
	node  znode
	value Value
}
type znReplace struct {
	val znode
	s   string
}
type znTranslate struct {
	msgid string // "" means use the node value
	node  znode
}
type znStatic struct{ e expr }
type znAssignment struct {
	names      []string
	expression znode
	local      bool
}
type znAlias struct {
	names      []string
	expression znode
}
type znDefine struct {
	assignments []znode
	node        znode
}
type znRepeat struct {
	names      []string
	expression znode
	local      bool
	whitespace string
	node       znode
}
type znCondition struct {
	expression znode
	node       znode
	orelse     znode
}
type znOnError struct {
	fallback znode
	name     string
	node     znode
}
type znMacro struct {
	name string // "" means None
	body []znode
}
type znUseInternal struct{ name string } // "" means None
type znDefineSlot struct {
	name string
	node znode
}
type znFillSlot struct {
	name string
	node znode
}
type znUseExternal struct {
	expression znode
	slots      []znode
	extend     bool
}
type znContext struct{ node znode }
type znName struct {
	name string
	node znode
}
type znDomain struct {
	name string
	node znode
}
type znTarget struct {
	expression znode
	node       znode
}
type znTxContext struct {
	name string
	node znode
}
type znCodeBlock struct{ source *Token }
type znMacroProgram struct {
	macros []znode
	body   []znode
}

func (z *znSequence) isZNode()       {}
func (z *znElement) isZNode()        {}
func (z *znText) isZNode()           {}
func (z *znStart) isZNode()          {}
func (z *znEnd) isZNode()            {}
func (z *znAttribute) isZNode()      {}
func (z *znDictAttributes) isZNode() {}
func (z *znContent) isZNode()        {}
func (z *znInterpolation) isZNode()  {}
func (z *znValue) isZNode()          {}
func (z *znSub) isZNode()            {}
func (z *znBoolean) isZNode()        {}
func (z *znNegate) isZNode()         {}
func (z *znAnd) isZNode()            {}
func (z *znOr) isZNode()             {}
func (z *znBinOp) isZNode()          {}
func (z *znCache) isZNode()          {}
func (z *znCancel) isZNode()         {}
func (z *znReplace) isZNode()        {}
func (z *znTranslate) isZNode()      {}
func (z *znStatic) isZNode()         {}
func (z *znAssignment) isZNode()     {}
func (z *znAlias) isZNode()          {}
func (z *znDefine) isZNode()         {}
func (z *znRepeat) isZNode()         {}
func (z *znCondition) isZNode()      {}
func (z *znOnError) isZNode()        {}
func (z *znMacro) isZNode()          {}
func (z *znUseInternal) isZNode()    {}
func (z *znDefineSlot) isZNode()     {}
func (z *znFillSlot) isZNode()       {}
func (z *znUseExternal) isZNode()    {}
func (z *znContext) isZNode()        {}
func (z *znName) isZNode()           {}
func (z *znDomain) isZNode()         {}
func (z *znTarget) isZNode()         {}
func (z *znTxContext) isZNode()      {}
func (z *znCodeBlock) isZNode()      {}
func (z *znMacroProgram) isZNode()   {}

// znBase embeds for pointer-free wrappers above; marker types satisfy the
// interface through their pointer receivers.

// ---------------------------------------------------------------- helpers

var reName = regexp.MustCompile(`^[a-zA-Z_][-a-zA-Z0-9_]*$`)

// ---------------------------------------------------------------- tales

// exprFactory compiles an expression into assignment statements for target.
type exprFactory interface {
	compile(target *nameExpr, engine *exprEngine, engineParse func(*Token, bool) (*exprCompiler, error)) ([]stmt, error)
}

// matchPrefix mirrors tales.match_prefix: ^\s*([a-z][a-z0-9\-_]*:)
func matchPrefix(s string) (string, int, bool) {
	i := 0
	for i < len(s) {
		r := rune(s[i])
		if r < 0x80 && isSpaceRune(r) {
			i++
		} else {
			break
		}
	}
	if i >= len(s) {
		return "", 0, false
	}
	c := s[i]
	if !(c >= 'a' && c <= 'z') {
		return "", 0, false
	}
	j := i
	for j < len(s) {
		c := s[j]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			j++
		} else {
			break
		}
	}
	if j < len(s) && s[j] == ':' {
		return s[i:j], j + 1, true
	}
	return "", 0, false
}

var reContinuation = regexp.MustCompile(`(?m)\\\s*$`)

// splitPartsByPipe splits on unescaped pipes, mirroring (?<!\\)\|.
func splitPartsByPipe(s string) [][]int {
	var res [][]int
	for i := 0; i < len(s); i++ {
		if s[i] == '|' && !(i > 0 && s[i-1] == '\\') {
			res = append(res, []int{i, i + 1})
		}
	}
	return res
}

// talesExpr is the base TALES expression with pipe fallback support.
type talesExpr struct {
	expression   *Token
	ignorePrefix bool
	exceptions   []string
	translateFn  func(engine *exprEngine, expression *Token, target *nameExpr, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error)
}

func (t *talesExpr) compile(target *nameExpr, engine *exprEngine, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	remaining := t.expression
	var assignments [][]stmt
	for remaining != nil && remaining.s != "" {
		if t.ignorePrefix {
			if _, _, ok := matchPrefix(remaining.s); ok {
				compiler, err := ep(remaining, true)
				if err != nil {
					return nil, err
				}
				assignment, err := compiler.assignValue(target)
				if err != nil {
					return nil, err
				}
				assignments = append(assignments, assignment)
				remaining = nil
				break
			}
		}
		var expression *Token
		found := false
		for _, m := range splitPartsByPipe(remaining.s) {
			expression = remaining.slice(0, m[0])
			rest := remaining.slice(m[1], len(remaining.s))
			remaining = rest
			found = true
			break
		}
		if !found {
			expression = remaining
			remaining = nil
		}
		expression = newToken(strings.ReplaceAll(expression.s, "\\|", "|"), expression.pos, expression.source, expression.filename)
		assignment, err := t.translateProxy(engine, expression, target, ep)
		if err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	if len(assignments) == 0 {
		if remaining == nil || remaining.s == "" {
			return nil, zraiseExprError("No input:", remaining)
		}
		assignment, err := t.translateProxy(engine, remaining, target, ep)
		if err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	var body []stmt
	for i := len(assignments) - 1; i >= 0; i-- {
		if i == len(assignments)-1 {
			body = assignments[i]
		} else {
			body = []stmt{&tryStmt{
				body: assignments[i],
				handlers: []exceptHandler{{
					typ: tupleOfExcClasses(t.exceptions),
				}},
			}}
		}
	}
	return body, nil
}

func (t *talesExpr) translateProxy(engine *exprEngine, expression *Token, target *nameExpr, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	return t.translateFn(engine, expression, target, ep)
}

func tupleOfExcClasses(names []string) expr {
	items := make([]expr, 0, len(names))
	for _, n := range names {
		items = append(items, &symbolExpr{val: excClasses[n]})
	}
	return &tupleExpr{items: items}
}

// pythonExpr compiles a Python expression.
type pythonExpr struct{ talesExpr }

func newPythonExpr(expression *Token) *pythonExpr {
	p := &pythonExpr{}
	p.expression = expression
	p.ignorePrefix = true
	p.exceptions = []string{"AttributeError", "NameError", "LookupError", "TypeError", "ValueError"}
	p.translateFn = func(engine *exprEngine, expression *Token, target *nameExpr, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
		return pythonExprTranslate(expression, target)
	}
	return p
}

// substituteContinuation replaces \\<ws>$ with a newline (MULTILINE).
func substituteContinuation(s string) string {
	return reContinuation.ReplaceAllString(s, "\n")
}

func pythonExprTranslate(expression *Token, target *nameExpr) ([]stmt, error) {
	string := tokenStrip(expression)
	string = newToken(substituteContinuation(string.s), string.pos, string.source, string.filename)
	s := strings.ReplaceAll(string.s, "\n", " ")
	value, err := parsePythonExpr(s)
	if err != nil {
		if se := pyExcFrom(err); se != nil && se.typ.name == "SyntaxError" {
			msg := se.msg
			if msg == "" {
				if len(se.args) > 0 {
					if m, ok2 := goStr(se.args[0]); ok2 {
						msg = m
					}
				}
			}
			return nil, zraiseExprError(msg, string)
		}
		return nil, err
	}
	// Rewrite attribute access to lookup_attr(obj, 'attr').
	value = transformAttrs(value)
	return []stmt{&assignStmt{targets: []expr{target, value}}}, nil
}

// transformAttrs rewrites every attribute access into a lookup_attr call.
func transformAttrs(e expr) expr {
	switch t := e.(type) {
	case *attrExpr:
		obj := transformAttrs(t.val)
		t.val = obj
		return &callExpr{
			fn:   &symbolExpr{val: lookupAttrSymbol},
			args: []expr{obj, &constExpr{val: strVal(t.attr)}},
		}
	case *callExpr:
		t.fn = transformAttrs(t.fn)
		for i, a := range t.args {
			t.args[i] = transformAttrs(a)
		}
		for i, a := range t.kwargs {
			t.kwargs[i].value = transformAttrs(a.value)
		}
		if t.star != nil {
			t.star = transformAttrs(t.star)
		}
		if t.dstar != nil {
			t.dstar = transformAttrs(t.dstar)
		}
		return t
	case *binExpr:
		t.left = transformAttrs(t.left)
		t.right = transformAttrs(t.right)
		return t
	case *boolOpExpr:
		for i, v := range t.values {
			t.values[i] = transformAttrs(v)
		}
		return t
	case *unaryExpr:
		t.operand = transformAttrs(t.operand)
		return t
	case *compareExpr:
		t.left = transformAttrs(t.left)
		for i, r := range t.right {
			t.right[i] = transformAttrs(r)
		}
		return t
	case *ifExpExpr:
		t.test = transformAttrs(t.test)
		t.body = transformAttrs(t.body)
		t.orelse = transformAttrs(t.orelse)
		return t
	case *lambdaExpr:
		t.body = transformAttrs(t.body)
		return t
	case *listCompExpr:
		t.item = transformAttrs(t.item)
		transformClauses(t.clauses)
		return t
	case *setCompExpr:
		t.item = transformAttrs(t.item)
		transformClauses(t.clauses)
		return t
	case *dictCompExpr:
		t.key = transformAttrs(t.key)
		t.val = transformAttrs(t.val)
		transformClauses(t.clauses)
		return t
	case *genExpExpr:
		t.item = transformAttrs(t.item)
		transformClauses(t.clauses)
		return t
	case *joinedStrExpr:
		for i, p := range t.parts {
			t.parts[i] = transformAttrs(p)
		}
		return t
	case *formattedValueExpr:
		t.val = transformAttrs(t.val)
		if t.formatSpec != nil {
			t.formatSpec = transformAttrs(t.formatSpec)
		}
		return t
	case *subExpr:
		t.val = transformAttrs(t.val)
		t.index = transformAttrs(t.index)
		return t
	case *sliceExpr:
		if t.low != nil {
			t.low = transformAttrs(t.low)
		}
		if t.high != nil {
			t.high = transformAttrs(t.high)
		}
		if t.step != nil {
			t.step = transformAttrs(t.step)
		}
		return t
	case *tupleExpr:
		for i, it := range t.items {
			t.items[i] = transformAttrs(it)
		}
		return t
	case *listExpr:
		for i, it := range t.items {
			t.items[i] = transformAttrs(it)
		}
		return t
	case *dictExpr:
		for i, k := range t.keys {
			t.keys[i] = transformAttrs(k)
			t.vals[i] = transformAttrs(t.vals[i])
		}
		return t
	case *setExpr:
		for i, it := range t.items {
			t.items[i] = transformAttrs(it)
		}
		return t
	case *starredExpr:
		t.val = transformAttrs(t.val)
		return t
	}
	return e
}

func transformClauses(clauses []compClause) {
	for i := range clauses {
		c := &clauses[i]
		for j, tg := range c.target {
			c.target[j] = transformAttrs(tg)
		}
		c.iter = transformAttrs(c.iter)
		for j, cond := range c.conds {
			c.conds[j] = transformAttrs(cond)
		}
	}
}

// notExpr negates the expression.
type notExpr struct{ expression *Token }

func (n *notExpr) compile(target *nameExpr, engine *exprEngine, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	compiler, err := ep(n.expression, true)
	if err != nil {
		return nil, err
	}
	body, err := compiler.assignValue(target)
	if err != nil {
		return nil, err
	}
	body = append(body, &assignStmt{
		targets: []expr{&nameExpr{id: target.id, kind: 1},
			&unaryExpr{op: "not", operand: &nameExpr{id: target.id, kind: 0}}},
	})
	return body, nil
}

// structureExpr wraps the result in Markup.
type structureExpr struct{ expression *Token }

func (s *structureExpr) compile(target *nameExpr, engine *exprEngine, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	compiler, err := ep(s.expression, true)
	if err != nil {
		return nil, err
	}
	body, err := compiler.assignValue(target)
	if err != nil {
		return nil, err
	}
	body = append(body, &assignStmt{
		targets: []expr{&nameExpr{id: target.id, kind: 1}, &callExpr{
			fn:   &symbolExpr{val: markupClassSymbol},
			args: []expr{&nameExpr{id: target.id, kind: 0}},
		}},
	})
	return body, nil
}

// existsExpr returns 0/1 for whether the expression raised.
type existsExpr struct{ expression *Token }

var existsExceptions = []string{"AttributeError", "LookupError", "TypeError", "NameError"}

func (e *existsExpr) compile(target *nameExpr, engine *exprEngine, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	ignore := &nameExpr{id: "__ignore", kind: 1}
	compiler, err := ep(e.expression, false)
	if err != nil {
		return nil, err
	}
	body, err := compiler.assignValue(ignore)
	if err != nil {
		return nil, err
	}
	return []stmt{&tryStmt{
		body: body,
		handlers: []exceptHandler{{
			typ: tupleOfExcClasses(existsExceptions),
			body: []stmt{&assignStmt{
				targets: []expr{&nameExpr{id: target.id, kind: 1}, &constExpr{val: intFromInt64(0)}},
			}},
		}},
		orelse: []stmt{&assignStmt{
			targets: []expr{&nameExpr{id: target.id, kind: 1}, &constExpr{val: intFromInt64(1)}},
		}},
	}}, nil
}

// stringExpr interpolates with the interpolator.
type stringExpr struct {
	expression *Token
	bracesReq  bool
}

func (s *stringExpr) compile(target *nameExpr, engine *exprEngine, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	tok := s.expression
	in := &interpolator{
		expression: tok,
		bracesReq:  s.bracesReq,
		translate:  false,
		decodeHTML: false,
	}
	return in.compile(target, engine, ep)
}

// proxyExpr interpolates then calls a named function on the result.
type proxyExpr struct {
	name       string
	expression *Token
	bracesReq  bool
	ignorePre  bool
	pipe       *talesExpr
}

func newProxyExpr(name string, expression *Token, ignorePrefix bool) *proxyExpr {
	p := &proxyExpr{name: name, expression: expression, ignorePre: ignorePrefix}
	p.pipe = &talesExpr{}
	p.pipe.expression = expression
	p.pipe.ignorePrefix = ignorePrefix
	p.pipe.exceptions = []string{"AttributeError", "NameError", "LookupError", "TypeError", "ValueError"}
	p.pipe.translateFn = func(engine *exprEngine, expression *Token, target *nameExpr, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
		in := &interpolator{expression: expression, bracesReq: p.bracesReq}
		assignment, err := in.compile(target, engine, ep)
		if err != nil {
			return nil, err
		}
		assignment = append(assignment, &assignStmt{
			targets: []expr{&nameExpr{id: target.id, kind: 1}, &callExpr{
				fn:   &nameExpr{id: p.name, kind: 0},
				args: []expr{&nameExpr{id: target.id, kind: 0}},
			}},
		})
		return assignment, nil
	}
	return p
}

func (p *proxyExpr) compile(target *nameExpr, engine *exprEngine, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	return p.pipe.compile(target, engine, ep)
}

// importExpr is the (out of scope) import: expression.
type importExpr struct{ expression *Token }

func (i *importExpr) compile(target *nameExpr, engine *exprEngine, ep func(*Token, bool) (*exprCompiler, error)) ([]stmt, error) {
	return nil, zraiseLangError("Import expressions are not supported.", i.expression)
}

// ---------------------------------------------------------------- tal

var entityRe = regexp.MustCompile(`(&(#?)(x?)(\d{1,5}|\w{1,8});)`)

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// splitPartsTAL splits on undoubled semicolons, mirroring tal.split_parts.
func splitPartsTAL(arg *Token) []*Token {
	s := arg.s
	// Replace entities with ';' first.
	i := 0
	out := s
	for i < len(out) {
		loc := entityRe.FindStringIndex(out[i:])
		if loc == nil {
			break
		}
		end := i + loc[1]
		out = out[:end] + ";" + out[end:]
		i = end
	}
	out = strings.ReplaceAll(out, ";;", "\x00")
	parts := strings.Split(out, ";")
	var toks []*Token
	pos := 0
	for _, p := range parts {
		p2 := strings.ReplaceAll(p, "\x00", ";")
		toks = append(toks, newToken(p2, arg.pos+pos, arg.source, arg.filename))
		pos += len(p) + 1
	}
	if len(toks) > 1 && strings.TrimSpace(toks[len(toks)-1].s) == "" {
		toks = toks[:len(toks)-1]
	}
	return toks
}

var defineRe = regexp.MustCompile(`(?s)\s*(?:(global|local)\s+)?([a-zA-Z_][-a-zA-Z0-9_]*|\([a-zA-Z_][-a-zA-Z0-9_]*(?:,\s*[a-zA-Z_][-a-zA-Z0-9_]*)*\))\s+(.*)\z`)
var substRe = regexp.MustCompile(`(?s)\s*(?:(text|structure)\s+)?(.*)\z`)
var attrRe = regexp.MustCompile(`(?s)\s*([^\s{}'"]+)\s+([^\s].*)\z`)

// talDefine is one parsed tal:define part.
type talDefine struct {
	context string
	names   []string
	expr    *Token
}

func parseDefines(clause *Token) ([]talDefine, error) {
	var defines []talDefine
	for _, part := range splitPartsTAL(clause) {
		m := defineRe.FindStringSubmatchIndex(part.s)
		if m == nil {
			return nil, zraiseLangError("Invalid define syntax", part)
		}
		context := sliceSub(part, m, 1)
		name := sliceSub(part, m, 2)
		expr := sliceSub(part, m, 3)
		if context == "" {
			context = "local"
		}
		var names []string
		if strings.HasPrefix(name, "(") {
			for _, n := range strings.Split(strings.Trim(name, "()"), ",") {
				names = append(names, strings.TrimSpace(n))
			}
		} else {
			names = []string{name}
		}
		defines = append(defines, talDefine{context: context, names: names, expr: newToken(expr, part.pos, part.source, part.filename)})
	}
	return defines, nil
}

func sliceSub(tok *Token, m []int, group int) string {
	if len(m) < 2*group+1 || m[2*group] < 0 {
		return ""
	}
	return tok.s[m[2*group]:m[2*group+1]]
}

func parseSubstitution(clause *Token) (string, *Token, error) {
	m := substRe.FindStringSubmatchIndex(clause.s)
	if m == nil {
		return "", nil, zraiseLangError("Invalid content substitution syntax.", clause)
	}
	key := sliceSub(clause, m, 1)
	expr := sliceTok(clause, m, 2)
	if key == "" {
		key = "text"
	}
	return key, expr, nil
}

func sliceTok(tok *Token, m []int, group int) *Token {
	if len(m) < 2*group+1 || m[2*group] < 0 {
		return newToken("", tok.pos, tok.source, tok.filename)
	}
	return tok.slice(m[2*group], m[2*group+1])
}

// parseAttributesTAL parses tal:attributes.
func parseAttributesTAL(clause *Token) ([]struct {
	name string
	expr *Token
}, error) {
	var attrs []struct {
		name string
		expr *Token
	}
	seen := map[string]bool{}
	for _, part := range splitPartsTAL(clause) {
		m := attrRe.FindStringSubmatchIndex(part.s)
		var name string
		var expr *Token
		if m == nil {
			expr = tokenStrip(part)
			// name stays empty (None)
		} else {
			name = sliceSub(part, m, 1)
			expr = sliceTok(part, m, 2)
		}
		if seen[name] {
			return nil, zraiseLangError("Duplicate attribute name in attributes.", part)
		}
		seen[name] = true
		attrs = append(attrs, struct {
			name string
			expr *Token
		}{name, expr})
	}
	return attrs, nil
}

// preparedAttr is one attribute prepared by tal.prepare_attributes.
type preparedAttr struct {
	name    string // "" means None
	text    string
	hasText bool
	quote   string
	space   string
	eq      string
	expr    *Token
	hasExpr bool
}

// prepareAttributes mirrors tal.prepare_attributes. nsPairs pairs each
// original attribute with its namespace URI.
type nsAttrPair struct {
	ns    string
	name  string
	value string
}

func prepareAttributes(attrs []attribute, nsPairs []nsAttrPair,
	dynAttrs []struct {
		name string
		expr *Token
	}, i18nAttrs []string, dropNS map[string]bool) []preparedAttr {

	drop := map[string]bool{}
	for i, a := range attrs {
		var ns string
		if i < len(nsPairs) {
			ns = nsPairs[i].ns
		}
		if dropNS[ns] || (ns == XMLNS_NS && dropNS[a.value]) {
			drop[a.name] = true
		}
	}

	var attributes []preparedAttr
	normalized := map[string]int{}

	for _, a := range attrs {
		if drop[a.name] {
			continue
		}
		attributes = append(attributes, preparedAttr{
			name:    a.name,
			text:    a.value,
			hasText: true,
			quote:   a.quote,
			space:   a.space,
			eq:      a.eq,
		})
		normalized[strings.ToLower(a.name)] = len(attributes) - 1
	}

	for _, da := range dynAttrs {
		index := -1
		if da.name != "" {
			if i, ok := normalized[strings.ToLower(da.name)]; ok {
				index = i
			}
		}
		if index >= 0 {
			src := attributes[index]
			attributes[index] = preparedAttr{
				name:    da.name,
				text:    src.text,
				hasText: src.hasText,
				quote:   src.quote,
				space:   src.space,
				eq:      src.eq,
				expr:    da.expr,
				hasExpr: true,
			}
		} else {
			attributes = append(attributes, preparedAttr{
				name:    da.name,
				text:    "",
				hasText: false,
				quote:   "\"",
				space:   " ",
				eq:      "=",
				expr:    da.expr,
				hasExpr: true,
			})
			if da.name != "" {
				normalized[strings.ToLower(da.name)] = len(attributes) - 1
			}
		}
	}

	for _, name := range i18nAttrs {
		attr := strings.ToLower(name)
		if _, ok := normalized[attr]; !ok {
			attributes = append(attributes, preparedAttr{
				name:    name,
				text:    name,
				hasText: true,
				quote:   "\"",
				space:   " ",
				eq:      "=",
			})
			normalized[attr] = len(attributes) - 1
		}
	}

	return attributes
}
