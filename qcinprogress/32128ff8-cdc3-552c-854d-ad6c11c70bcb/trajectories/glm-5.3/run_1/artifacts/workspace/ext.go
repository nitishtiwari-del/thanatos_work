package jinja

import (
	"regexp"
	"sort"
	"strings"
)

var transWSRe = regexp.MustCompile(`\s*\n\s*`)

// parseDo implements ExprStmtExtension.parse.
func parseDo(p *parser) (Node, *Error) {
	lineno := p.stream.next().lineno
	node, err := p.parseTuple(false, true, nil, false, false)
	if err != nil {
		return nil, err
	}
	return &ExprStmt{stmtAt(lineno), node}, nil
}

// parseLoopControl implements LoopControlExtension.parse.
func parseLoopControl(p *parser) (Node, *Error) {
	tok := p.stream.next()
	if tok.val == "break" {
		return &Break{stmtAt(tok.lineno)}, nil
	}
	return &Continue{stmtAt(tok.lineno)}, nil
}

// parseTrans implements InternationalizationExtension.parse for the
// "trans" tag.
func parseTrans(p *parser) (Node, *Error) {
	lineno := p.stream.next().lineno

	var context *string
	if tok := p.stream.nextIf("string"); tok != nil {
		s := tok.val
		context = &s
	}

	var pluralExpr Expr
	var pluralExprAssignment Node
	numCalledNum := false
	variables := map[string]Expr{}
	variableOrder := []string{}
	var trimmed *bool
	for p.stream.current.typ != tkBlockEnd {
		if len(variables) > 0 {
			if _, err := p.expectTok("comma"); err != nil {
				return nil, err
			}
		}
		if p.stream.skipIf("colon") {
			break
		}
		tok, err := p.expectTok("name")
		if err != nil {
			return nil, err
		}
		if _, ok := variables[tok.val]; ok {
			return nil, p.failAssert("translatable variable "+quoteStr(tok.val)+" defined twice.", tok.lineno)
		}
		var value Expr
		if p.stream.current.typ == tkAssign {
			p.stream.next()
			value, err = p.parseExpression(true)
			if err != nil {
				return nil, err
			}
		} else if trimmed == nil && (tok.val == "trimmed" || tok.val == "notrimmed") {
			t := tok.val == "trimmed"
			trimmed = &t
			continue
		} else {
			value = &Name{exprAt(lineno), tok.val, "load"}
		}
		variables[tok.val] = value
		variableOrder = append(variableOrder, tok.val)
		if pluralExpr == nil {
			if call, ok := value.(*CallNode); ok {
				pluralExpr = &Name{exprAt(lineno), "_trans", "load"}
				variables[tok.val] = pluralExpr
				pluralExprAssignment = &Assign{stmtAt(lineno),
					&Name{exprAt(lineno), "_trans", "store"}, call}
			} else {
				pluralExpr = value
			}
			numCalledNum = tok.val == "num"
		}
	}
	if _, err := p.expectTok("block_end"); err != nil {
		return nil, err
	}

	var plural string
	havePlural := false
	referenced := map[string]bool{}

	singularNames, singular, err := parseTransBlock(p, true)
	if err != nil {
		return nil, err
	}
	for _, n := range singularNames {
		referenced[n] = true
	}
	if len(singularNames) > 0 && pluralExpr == nil {
		pluralExpr = &Name{exprAt(lineno), singularNames[0], "load"}
		numCalledNum = singularNames[0] == "num"
	}

	if p.stream.current.test("name:pluralize") {
		havePlural = true
		p.stream.next()
		if p.stream.current.typ != tkBlockEnd {
			tok, err := p.expectTok("name")
			if err != nil {
				return nil, err
			}
			if _, ok := variables[tok.val]; !ok {
				return nil, p.failAssert("unknown variable "+quoteStr(tok.val)+" for pluralization", tok.lineno)
			}
			pluralExpr = variables[tok.val]
			numCalledNum = tok.val == "num"
		}
		if _, err := p.expectTok("block_end"); err != nil {
			return nil, err
		}
		pluralNames, pluralStr, err := parseTransBlock(p, false)
		if err != nil {
			return nil, err
		}
		plural = pluralStr
		p.stream.next()
		for _, n := range pluralNames {
			referenced[n] = true
		}
	} else {
		p.stream.next()
	}

	// register free names as simple name expressions, like the
	// original's iteration over a set does.
	var freeNames []string
	for name := range referenced {
		if _, ok := variables[name]; !ok {
			variables[name] = &Name{exprAt(lineno), name, "load"}
			freeNames = append(freeNames, name)
		}
	}
	sort.Strings(freeNames)
	variableOrder = append(variableOrder, freeNames...)

	if !havePlural {
		pluralExpr = nil
	} else if pluralExpr == nil {
		return nil, p.fail("pluralize without variables", lineno)
	}

	if trimmed == nil {
		t := p.env.i18nTrimmed()
		trimmed = &t
	}
	if *trimmed {
		singular = trimTransWhitespace(singular)
		if plural != "" {
			plural = trimTransWhitespace(plural)
		}
	}

	node := p.env.makeTransNode(singular, plural, context, variables, variableOrder,
		pluralExpr, len(referenced) > 0, numCalledNum && havePlural, lineno)
	out := &Output{stmtAt(lineno), []Expr{node}}
	if pluralExprAssignment != nil {
		return multiNode{[]Node{pluralExprAssignment, out}}, nil
	}
	return out, nil
}

// multiNode carries the list of nodes an extension parser returned.
type multiNode struct{ nodes []Node }

func (multiNode) node() {}
func (multiNode) stmt() {}
func (n multiNode) line() int {
	if len(n.nodes) > 0 {
		return linenoOf(n.nodes[0])
	}
	return 1
}

// trimTransWhitespace implements _trim_whitespace: any whitespace run
// containing a newline becomes a single space.
func trimTransWhitespace(s string) string {
	return transWSRe.ReplaceAllString(strings.TrimSpace(s), " ")
}

// parseTransBlock implements InternationalizationExtension._parse_block.
func parseTransBlock(p *parser, allowPluralize bool) ([]string, string, *Error) {
	var referenced []string
	var buf strings.Builder
	for {
		tok := p.stream.current
		switch tok.typ {
		case tkData:
			buf.WriteString(strings.ReplaceAll(tok.val, "%", "%%"))
			p.stream.next()
		case tkVarBegin:
			p.stream.next()
			nameTok, err := p.expectTok("name")
			if err != nil {
				return nil, "", err
			}
			referenced = append(referenced, nameTok.val)
			buf.WriteString("%(" + nameTok.val + ")s")
			if _, err := p.expectTok("variable_end"); err != nil {
				return nil, "", err
			}
		case tkBlockBegin:
			p.stream.next()
			var blockName string
			if p.stream.current.typ == tkName {
				blockName = p.stream.current.val
			}
			switch blockName {
			case "endtrans":
				return referenced, buf.String(), nil
			case "pluralize":
				if allowPluralize {
					return referenced, buf.String(), nil
				}
				return nil, "", p.fail("a translatable section can have only one pluralize section", tok.lineno)
			case "trans":
				return nil, "", p.fail("trans blocks can't be nested; did you mean `endtrans`?", tok.lineno)
			}
			return nil, "", p.fail("control structures in translatable sections are not allowed; saw `"+blockName+"`", tok.lineno)
		default:
			if p.stream.eos() {
				return nil, "", p.fail("unclosed translation block", tok.lineno)
			}
			return nil, "", p.fail("internal parser error", tok.lineno)
		}
	}
}

// makeTransNode implements InternationalizationExtension._make_node.
func (e *Environment) makeTransNode(singular, plural string, context *string,
	variables map[string]Expr, variableOrder []string, pluralExpr Expr,
	varsReferenced, numCalledNum bool, lineno int) Expr {
	newstyle := e.gettextCallables.newstyle

	if !varsReferenced && !newstyle {
		singular = strings.ReplaceAll(singular, "%%", "%")
		if plural != "" {
			plural = strings.ReplaceAll(plural, "%%", "%")
		}
	}

	funcName := "gettext"
	funcArgs := []Expr{&Const{exprAt(lineno), mkStr(singular)}}

	if context != nil {
		funcArgs = append([]Expr{&Const{exprAt(lineno), mkStr(*context)}}, funcArgs...)
		funcName = "p" + funcName
	}

	if pluralExpr != nil {
		funcName = "n" + funcName
		funcArgs = append(funcArgs, &Const{exprAt(lineno), mkStr(plural)}, pluralExpr)
	}

	call := &CallNode{exprAt(lineno), &Name{exprAt(lineno), funcName, "load"},
		funcArgs, nil, nil, nil}
	var node Expr = call

	if newstyle {
		var kwargs []*Keyword
		for _, key := range variableOrder {
			if numCalledNum && key == "num" {
				continue
			}
			if _, ok := variables[key]; ok {
				kwargs = append(kwargs, &Keyword{exprAt(lineno), key, variables[key]})
			}
		}
		call.kwargs = kwargs
	} else {
		node = &MarkSafeIfAutoescape{exprAt(lineno), node}
		if len(variables) > 0 {
			var pairs []*Pair
			for _, key := range variableOrder {
				pairs = append(pairs, &Pair{exprAt(lineno),
					&Const{exprAt(lineno), mkStr(key)}, variables[key]})
			}
			node = &BinExpr{exprAt(lineno), node, &DictLit{exprAt(lineno), pairs}, "mod"}
		}
	}
	return node
}

// gettextAliasT is the "_" global the i18n extension installs.
type gettextAliasT struct{}

func (*gettextAliasT) value() {}

func (*gettextAliasT) call(ctx *Context, args []Value, kwargs *Dict) (Value, *Error) {
	fn := ctx.resolveOrMissing("gettext")
	if u, ok := fn.(*undefinedT); ok {
		return nil, u.fail(nil)
	}
	return callValueCtx(ctx, fn, args, kwargs)
}

// newstyleGettextT wraps a gettext callable like _make_new_gettext.
type newstyleGettextT struct{ fn Func }

func (*newstyleGettextT) value() {}

func (g *newstyleGettextT) call(ctx *Context, args []Value, kwargs *Dict) (Value, *Error) {
	if len(args) == 0 {
		return nil, typeError("gettext() missing 1 required positional argument: 'message'")
	}
	rv, err := g.fn([]Value{args[0]}, nil)
	if err != nil {
		return nil, err2Error(err)
	}
	if ctx.evalCtx.autoescape() {
		rv = mkMk(strOf(rv))
	}
	if kwargs == nil {
		kwargs = NewDict()
	}
	return binOp("mod", rv, kwargs)
}

// newstyleNgettextT wraps an ngettext callable like _make_new_ngettext.
type newstyleNgettextT struct{ fn Func }

func (*newstyleNgettextT) value() {}

func (g *newstyleNgettextT) call(ctx *Context, args []Value, kwargs *Dict) (Value, *Error) {
	if len(args) < 3 {
		return nil, typeError("ngettext() missing required positional arguments")
	}
	if kwargs == nil {
		kwargs = NewDict()
	}
	if _, ok := kwargs.Get(mkStr("num")); !ok {
		kwargs.Set(mkStr("num"), args[2])
	}
	rv, err := g.fn([]Value{args[0], args[1], args[2]}, nil)
	if err != nil {
		return nil, err2Error(err)
	}
	if ctx.evalCtx.autoescape() {
		rv = mkMk(strOf(rv))
	}
	return binOp("mod", rv, kwargs)
}

// newstylePgettextT wraps a pgettext callable like _make_new_pgettext.
type newstylePgettextT struct{ fn Func }

func (*newstylePgettextT) value() {}

func (g *newstylePgettextT) call(ctx *Context, args []Value, kwargs *Dict) (Value, *Error) {
	if len(args) < 2 {
		return nil, typeError("pgettext() missing required positional arguments")
	}
	if kwargs == nil {
		kwargs = NewDict()
	}
	if _, ok := kwargs.Get(mkStr("context")); !ok {
		kwargs.Set(mkStr("context"), args[0])
	}
	rv, err := g.fn([]Value{args[0], args[1]}, nil)
	if err != nil {
		return nil, err2Error(err)
	}
	if ctx.evalCtx.autoescape() {
		rv = mkMk(strOf(rv))
	}
	return binOp("mod", rv, kwargs)
}

// newstyleNpgettextT wraps an npgettext callable like _make_new_npgettext.
type newstyleNpgettextT struct{ fn Func }

func (*newstyleNpgettextT) value() {}

func (g *newstyleNpgettextT) call(ctx *Context, args []Value, kwargs *Dict) (Value, *Error) {
	if len(args) < 4 {
		return nil, typeError("npgettext() missing required positional arguments")
	}
	if kwargs == nil {
		kwargs = NewDict()
	}
	if _, ok := kwargs.Get(mkStr("context")); !ok {
		kwargs.Set(mkStr("context"), args[0])
	}
	if _, ok := kwargs.Get(mkStr("num")); !ok {
		kwargs.Set(mkStr("num"), args[3])
	}
	rv, err := g.fn([]Value{args[0], args[1], args[2], args[3]}, nil)
	if err != nil {
		return nil, err2Error(err)
	}
	if ctx.evalCtx.autoescape() {
		rv = mkMk(strOf(rv))
	}
	return binOp("mod", rv, kwargs)
}
