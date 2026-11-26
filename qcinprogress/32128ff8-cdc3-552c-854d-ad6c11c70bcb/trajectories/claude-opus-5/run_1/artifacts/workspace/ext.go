package jinja

import (
	"strings"
)

func doExtension() *extension {
	return &extension{
		name: "jinja2.ext.ExprStmtExtension",
		tags: []string{"do"},
		parse: func(p *parser) ([]node, error) {
			lineno := p.stream.next().lineno
			expr, err := p.parseTuple(false, true, nil, false, false)
			if err != nil {
				return nil, err
			}
			return []node{&nExprStmt{base: pos(lineno), node: expr}}, nil
		},
	}
}

func loopControlExtension() *extension {
	return &extension{
		name: "jinja2.ext.LoopControlExtension",
		tags: []string{"break", "continue"},
		parse: func(p *parser) ([]node, error) {
			tok := p.stream.next()
			if tok.sval == "break" {
				return []node{&nBreak{base: pos(tok.lineno)}}, nil
			}
			return []node{&nContinue{base: pos(tok.lineno)}}, nil
		},
	}
}

func i18nExtension(e *Environment) *extension {
	return &extension{
		name: "jinja2.ext.InternationalizationExtension",
		tags: []string{"trans"},
		parse: func(p *parser) ([]node, error) {
			return parseTrans(p, e)
		},
	}
}

type orderedVars struct {
	names  []string
	values map[string]node
}

func (o *orderedVars) has(name string) bool {
	_, ok := o.values[name]
	return ok
}

func (o *orderedVars) set(name string, v node) {
	if o.values == nil {
		o.values = map[string]node{}
	}
	if !o.has(name) {
		o.names = append(o.names, name)
	}
	o.values[name] = v
}

func parseTrans(p *parser, e *Environment) ([]node, error) {
	lineno := p.stream.next().lineno
	contextStr := ""
	hasContext := false
	if p.stream.current.typ == tString {
		contextStr, _ = asString(p.stream.current.val)
		hasContext = true
		p.stream.next()
	}
	var pluralExpr node
	var pluralExprAssignment node
	numCalledNum := false
	vars := &orderedVars{}
	trimmed := -1
	for p.stream.current.typ != tBlockEnd {
		if len(vars.names) > 0 {
			if _, err := p.expect(tComma); err != nil {
				return nil, err
			}
		}
		if p.stream.skipIf(tColon) {
			break
		}
		tok, err := p.expect(tName)
		if err != nil {
			return nil, err
		}
		if vars.has(tok.sval) {
			return nil, p.failAssert("translatable variable "+reprStr(tok.sval)+" defined twice.", tok.lineno)
		}
		var v node
		if p.stream.current.typ == tAssign {
			p.stream.next()
			expr, err := p.parseExpression(true)
			if err != nil {
				return nil, err
			}
			v = expr
			vars.set(tok.sval, v)
		} else if trimmed < 0 && (tok.sval == "trimmed" || tok.sval == "notrimmed") {
			if tok.sval == "trimmed" {
				trimmed = 1
			} else {
				trimmed = 0
			}
			continue
		} else {
			v = &nName{base: pos(tok.lineno), name: tok.sval, ctx: "load"}
			vars.set(tok.sval, v)
		}
		if pluralExpr == nil {
			if call, ok := v.(*nCall); ok {
				pluralExpr = &nName{base: pos(tok.lineno), name: "_trans", ctx: "load"}
				vars.set(tok.sval, pluralExpr)
				pluralExprAssignment = &nAssign{base: pos(tok.lineno),
					target: &nName{base: pos(tok.lineno), name: "_trans", ctx: "store"}, value: call}
			} else {
				pluralExpr = v
			}
			numCalledNum = tok.sval == "num"
		}
	}
	if _, err := p.expect(tBlockEnd); err != nil {
		return nil, err
	}
	havePlural := false
	plural := ""
	referenced := map[string]bool{}

	singularNames, singular, err := parseTransBlock(p, true)
	if err != nil {
		return nil, err
	}
	if len(singularNames) > 0 {
		for _, n := range singularNames {
			referenced[n] = true
		}
		if pluralExpr == nil {
			pluralExpr = &nName{base: pos(lineno), name: singularNames[0], ctx: "load"}
			numCalledNum = singularNames[0] == "num"
		}
	}
	if p.stream.current.test("name:pluralize") {
		havePlural = true
		p.stream.next()
		if p.stream.current.typ != tBlockEnd {
			tok, err := p.expect(tName)
			if err != nil {
				return nil, err
			}
			if !vars.has(tok.sval) {
				return nil, p.failAssert("unknown variable "+reprStr(tok.sval)+" for pluralization", tok.lineno)
			}
			pluralExpr = vars.values[tok.sval]
			numCalledNum = tok.sval == "num"
		}
		if _, err := p.expect(tBlockEnd); err != nil {
			return nil, err
		}
		pluralNames, pluralText, err := parseTransBlock(p, false)
		if err != nil {
			return nil, err
		}
		plural = pluralText
		p.stream.next()
		for _, n := range pluralNames {
			referenced[n] = true
		}
	} else {
		p.stream.next()
	}
	for _, name := range sortedNames(referenced) {
		if !vars.has(name) {
			vars.set(name, &nName{base: pos(lineno), name: name, ctx: "load"})
		}
	}
	if !havePlural {
		pluralExpr = nil
	} else if pluralExpr == nil {
		return nil, p.fail("pluralize without variables", lineno)
	}
	if trimmed < 0 {
		if e.policyTrimmed() {
			trimmed = 1
		} else {
			trimmed = 0
		}
	}
	if trimmed == 1 {
		singular = trimTransWhitespace(singular)
		if plural != "" {
			plural = trimTransWhitespace(plural)
		}
	}
	transNode := makeTransNode(e, singular, plural, contextStr, hasContext, vars, pluralExpr,
		len(referenced) > 0, numCalledNum && havePlural, lineno)
	if pluralExprAssignment != nil {
		return []node{pluralExprAssignment, transNode}, nil
	}
	return []node{transNode}, nil
}

func trimTransWhitespace(s string) string {
	s = strings.TrimFunc(s, isPySpaceRune)
	var b strings.Builder
	runes := []rune(s)
	i := 0
	for i < len(runes) {
		if isPySpaceRune(runes[i]) {
			j := i
			hasNewline := false
			for j < len(runes) && isPySpaceRune(runes[j]) {
				if runes[j] == '\n' {
					hasNewline = true
				}
				j++
			}
			if hasNewline {
				b.WriteString(" ")
				i = j
				continue
			}
			b.WriteString(string(runes[i:j]))
			i = j
			continue
		}
		b.WriteRune(runes[i])
		i++
	}
	return b.String()
}

func parseTransBlock(p *parser, allowPluralize bool) ([]string, string, error) {
	var referenced []string
	var buf strings.Builder
	for {
		switch {
		case p.stream.current.typ == tData:
			buf.WriteString(strings.ReplaceAll(p.stream.current.sval, "%", "%%"))
			p.stream.next()
		case p.stream.current.typ == tVariableBegin:
			p.stream.next()
			tok, err := p.expect(tName)
			if err != nil {
				return nil, "", err
			}
			referenced = append(referenced, tok.sval)
			buf.WriteString("%(" + tok.sval + ")s")
			if _, err := p.expect(tVariableEnd); err != nil {
				return nil, "", err
			}
		case p.stream.current.typ == tBlockBegin:
			p.stream.next()
			blockName := ""
			if p.stream.current.typ == tName {
				blockName = p.stream.current.sval
			}
			if blockName == "endtrans" {
				return referenced, buf.String(), nil
			}
			if blockName == "pluralize" {
				if allowPluralize {
					return referenced, buf.String(), nil
				}
				return nil, "", p.fail("a translatable section can have only one pluralize section", p.curLine())
			}
			if blockName == "trans" {
				return nil, "", p.fail("trans blocks can't be nested; did you mean `endtrans`?", p.curLine())
			}
			return nil, "", p.fail("control structures in translatable sections are not allowed; saw `"+blockName+"`", p.curLine())
		case p.stream.eos():
			return nil, "", p.fail("unclosed translation block", p.curLine())
		default:
			return nil, "", p.fail("internal parser error", p.curLine())
		}
	}
}

func makeTransNode(e *Environment, singular, plural, context string, hasContext bool,
	vars *orderedVars, pluralExpr node, varsReferenced, numCalledNum bool, lineno int) node {
	newstyle := e.i18nNewstyle
	if !varsReferenced && !newstyle {
		singular = strings.ReplaceAll(singular, "%%", "%")
		if plural != "" {
			plural = strings.ReplaceAll(plural, "%%", "%")
		}
	}
	funcName := "gettext"
	funcArgs := []node{&nConst{base: pos(lineno), value: Str(singular)}}
	if hasContext {
		funcArgs = append([]node{&nConst{base: pos(lineno), value: Str(context)}}, funcArgs...)
		funcName = "p" + funcName
	}
	if pluralExpr != nil {
		funcName = "n" + funcName
		funcArgs = append(funcArgs, &nConst{base: pos(lineno), value: Str(plural)}, pluralExpr)
	}
	call := &nCall{base: pos(lineno), node: &nName{base: pos(lineno), name: funcName, ctx: "load"},
		callArgs: callArgs{args: funcArgs}}
	var out node = call
	if newstyle {
		for _, key := range vars.names {
			if numCalledNum && key == "num" {
				continue
			}
			call.kwargs = append(call.kwargs, &nKeyword{base: pos(lineno), key: key, value: vars.values[key]})
		}
	} else {
		out = &nMarkSafeIfAutoescape{base: pos(lineno), expr: out}
		if len(vars.names) > 0 {
			pairs := make([]*nPair, 0, len(vars.names))
			for _, key := range vars.names {
				pairs = append(pairs, &nPair{base: pos(lineno),
					key: &nConst{base: pos(lineno), value: Str(key)}, value: vars.values[key]})
			}
			out = &nBinOp{base: pos(lineno), op: "mod", left: out,
				right: &nDictLit{base: pos(lineno), items: pairs}}
		}
	}
	return &nOutput{base: pos(lineno), nodes: []node{out}}
}

func (e *Environment) policyTrimmed() bool {
	if v, ok := e.policies["ext.i18n.trimmed"]; ok {
		b, err := Truthy(v)
		return err == nil && b
	}
	return false
}

func (e *Environment) installI18nDefaults() {
	e.AddGlobal("_", &funcVal{name: "_gettext_alias", ctxFn: func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		fn := fc.ctx.resolve("gettext")
		if fc.st != nil {
			return fc.st.callValue(fc.fr, fn, args, kwargs)
		}
		return callValueGeneric(nil, fn, args, kwargs)
	}})
}

func nullGettext(args []Value, kwargs *Dict) (Value, error) {
	b, err := params{fname: "gettext", names: []string{"message"}, required: 1}.bind(args, kwargs)
	if err != nil {
		return nil, err
	}
	return softStr(b.get(0))
}

func nullNgettext(args []Value, kwargs *Dict) (Value, error) {
	b, err := params{fname: "ngettext", names: []string{"msgid1", "msgid2", "n"}, required: 3}.bind(args, kwargs)
	if err != nil {
		return nil, err
	}
	eq, err := compareOp("eq", b.get(2), intOf(1))
	if err != nil {
		return nil, err
	}
	ok, err := Truthy(eq)
	if err != nil {
		return nil, err
	}
	if ok {
		return b.get(0), nil
	}
	return b.get(1), nil
}

func nullPgettext(args []Value, kwargs *Dict) (Value, error) {
	b, err := params{fname: "pgettext", names: []string{"context", "message"}, required: 2}.bind(args, kwargs)
	if err != nil {
		return nil, err
	}
	return b.get(1), nil
}

func nullNpgettext(args []Value, kwargs *Dict) (Value, error) {
	b, err := params{fname: "npgettext", names: []string{"context", "msgid1", "msgid2", "n"}, required: 4}.bind(args, kwargs)
	if err != nil {
		return nil, err
	}
	eq, err := compareOp("eq", b.get(3), intOf(1))
	if err != nil {
		return nil, err
	}
	ok, err := Truthy(eq)
	if err != nil {
		return nil, err
	}
	if ok {
		return b.get(1), nil
	}
	return b.get(2), nil
}

// installI18nGlobals installs the gettext callables, wrapping them for the
// newstyle interface when requested.
func (e *Environment) installI18nGlobals() {
	gettext := e.gettextFn
	ngettext := e.ngettextFn
	var pgettext, npgettext Func
	if gettext == nil {
		gettext = nullGettext
		ngettext = nullNgettext
		pgettext = nullPgettext
		npgettext = nullNpgettext
	}
	if e.i18nNewstyle {
		e.AddGlobal("gettext", newStyleGettext(gettext))
		e.AddGlobal("ngettext", newStyleNgettext(ngettext))
		if pgettext != nil {
			e.AddGlobal("pgettext", newStylePgettext(pgettext))
			e.AddGlobal("npgettext", newStyleNpgettext(npgettext))
		} else {
			e.AddGlobal("pgettext", None())
			e.AddGlobal("npgettext", None())
		}
		return
	}
	e.AddGlobal("gettext", &funcVal{name: "gettext", fn: gettext})
	e.AddGlobal("ngettext", &funcVal{name: "ngettext", fn: ngettext})
	if pgettext != nil {
		e.AddGlobal("pgettext", &funcVal{name: "pgettext", fn: pgettext})
		e.AddGlobal("npgettext", &funcVal{name: "npgettext", fn: npgettext})
	} else {
		e.AddGlobal("pgettext", None())
		e.AddGlobal("npgettext", None())
	}
}

// applyTransVariables implements “rv % variables“ of the newstyle callables.
func applyTransVariables(fc *fctx, rv Value, variables *Dict) (Value, error) {
	s, err := softStr(rv)
	if err != nil {
		return nil, err
	}
	sv := s.(strVal)
	if fc.autoescape() {
		sv = strVal{s: sv.s, html: true}
	}
	return formatPercent(sv, variables)
}

func newStyleGettext(fn Func) Value {
	return &funcVal{name: "gettext", ctxFn: func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) < 1 {
			return nil, typeErrorf("gettext() missing 1 required positional argument: '__string'")
		}
		if len(args) > 1 {
			return nil, typeErrorf("gettext() takes 2 positional arguments but %d were given", len(args)+1)
		}
		rv, err := fn([]Value{args[0]}, nil)
		if err != nil {
			return nil, err
		}
		return applyTransVariables(fc, rv, kwargs)
	}}
}

func newStyleNgettext(fn Func) Value {
	return &funcVal{name: "ngettext", ctxFn: func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) < 3 {
			return nil, typeErrorf("ngettext() missing %d required positional arguments", 3-len(args))
		}
		if len(args) > 3 {
			return nil, typeErrorf("ngettext() takes 4 positional arguments but %d were given", len(args)+1)
		}
		vars := kwargs.copy()
		if _, ok := vars.getStr("num"); !ok {
			vars.setStr("num", args[2])
		}
		rv, err := fn([]Value{args[0], args[1], args[2]}, nil)
		if err != nil {
			return nil, err
		}
		return applyTransVariables(fc, rv, vars)
	}}
}

func newStylePgettext(fn Func) Value {
	return &funcVal{name: "pgettext", ctxFn: func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) < 2 {
			return nil, typeErrorf("pgettext() missing %d required positional arguments", 2-len(args))
		}
		vars := kwargs.copy()
		if _, ok := vars.getStr("context"); !ok {
			vars.setStr("context", args[0])
		}
		rv, err := fn([]Value{args[0], args[1]}, nil)
		if err != nil {
			return nil, err
		}
		return applyTransVariables(fc, rv, vars)
	}}
}

func newStyleNpgettext(fn Func) Value {
	return &funcVal{name: "npgettext", ctxFn: func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) < 4 {
			return nil, typeErrorf("npgettext() missing %d required positional arguments", 4-len(args))
		}
		vars := kwargs.copy()
		if _, ok := vars.getStr("context"); !ok {
			vars.setStr("context", args[0])
		}
		if _, ok := vars.getStr("num"); !ok {
			vars.setStr("num", args[3])
		}
		rv, err := fn([]Value{args[0], args[1], args[2], args[3]}, nil)
		if err != nil {
			return nil, err
		}
		return applyTransVariables(fc, rv, vars)
	}}
}
