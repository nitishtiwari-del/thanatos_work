package jinja

// node is an AST node.
type node interface {
	lineno() int
	setLineno(int)
}

type base struct{ line int }

func (b *base) lineno() int     { return b.line }
func (b *base) setLineno(n int) { b.line = n }
func pos(line int) base         { return base{line: line} }

type nTemplate struct {
	base
	body []node
}

type nOutput struct {
	base
	nodes []node
}

type nExtends struct {
	base
	template node
}

type nFor struct {
	base
	target    node
	iter      node
	body      []node
	elseBody  []node
	test      node
	recursive bool
}

type nIf struct {
	base
	test     node
	body     []node
	elifs    []*nIf
	elseBody []node
}

type nMacro struct {
	base
	name     string
	args     []*nName
	defaults []node
	body     []node
}

type nCallBlock struct {
	base
	call     *nCall
	args     []*nName
	defaults []node
	body     []node
}

type nFilterBlock struct {
	base
	body   []node
	filter *nFilter
}

type nWith struct {
	base
	targets []node
	values  []node
	body    []node
}

type nBlock struct {
	base
	name     string
	body     []node
	scoped   bool
	required bool
}

type nInclude struct {
	base
	template      node
	withContext   bool
	ignoreMissing bool
}

type nImport struct {
	base
	template    node
	target      string
	withContext bool
}

type importName struct {
	name  string
	alias string
}

type nFromImport struct {
	base
	template    node
	names       []importName
	withContext bool
}

type nExprStmt struct {
	base
	node node
}

type nAssign struct {
	base
	target node
	value  node
}

type nAssignBlock struct {
	base
	target node
	filter *nFilter
	body   []node
}

type nScope struct {
	base
	body []node
}

type nOverlayScope struct {
	base
	ctx  node
	body []node
}

type nScopedEvalCtxModifier struct {
	base
	options []*nKeyword
	body    []node
}

type nBreak struct{ base }

type nContinue struct{ base }

type nName struct {
	base
	name string
	ctx  string
}

type nNSRef struct {
	base
	name string
	attr string
}

type nConst struct {
	base
	value Value
}

type nTemplateData struct {
	base
	data string
}

type nTuple struct {
	base
	items []node
	ctx   string
}

type nList struct {
	base
	items []node
}

type nPair struct {
	base
	key   node
	value node
}

type nDictLit struct {
	base
	items []*nPair
}

type nKeyword struct {
	base
	key   string
	value node
}

type nCondExpr struct {
	base
	test  node
	expr1 node
	expr2 node
}

type callArgs struct {
	args      []node
	kwargs    []*nKeyword
	dynArgs   node
	dynKwargs node
}

type nFilter struct {
	base
	node node
	name string
	callArgs
}

type nTest struct {
	base
	node node
	name string
	callArgs
}

type nCall struct {
	base
	node node
	callArgs
}

type nGetattr struct {
	base
	node node
	attr string
}

type nGetitem struct {
	base
	node node
	arg  node
}

type nSlice struct {
	base
	start node
	stop  node
	step  node
}

type nConcat struct {
	base
	nodes []node
}

type nOperand struct {
	base
	op   string
	expr node
}

type nCompare struct {
	base
	expr node
	ops  []*nOperand
}

type nBinOp struct {
	base
	op    string
	left  node
	right node
}

type nUnaryOp struct {
	base
	op   string
	node node
}

type nMarkSafeIfAutoescape struct {
	base
	expr node
}

// children returns the child nodes in field order.
func children(n node) []node {
	switch t := n.(type) {
	case *nTemplate:
		return t.body
	case *nOutput:
		return t.nodes
	case *nExtends:
		return []node{t.template}
	case *nFor:
		out := []node{t.target, t.iter}
		out = append(out, t.body...)
		out = append(out, t.elseBody...)
		if t.test != nil {
			out = append(out, t.test)
		}
		return out
	case *nIf:
		out := []node{t.test}
		out = append(out, t.body...)
		for _, e := range t.elifs {
			out = append(out, e)
		}
		out = append(out, t.elseBody...)
		return out
	case *nMacro:
		var out []node
		for _, a := range t.args {
			out = append(out, a)
		}
		out = append(out, t.defaults...)
		out = append(out, t.body...)
		return out
	case *nCallBlock:
		out := []node{t.call}
		for _, a := range t.args {
			out = append(out, a)
		}
		out = append(out, t.defaults...)
		out = append(out, t.body...)
		return out
	case *nFilterBlock:
		out := append([]node{}, t.body...)
		if t.filter != nil {
			out = append(out, t.filter)
		}
		return out
	case *nWith:
		out := append([]node{}, t.targets...)
		out = append(out, t.values...)
		out = append(out, t.body...)
		return out
	case *nBlock:
		return t.body
	case *nInclude:
		return []node{t.template}
	case *nImport:
		return []node{t.template}
	case *nFromImport:
		return []node{t.template}
	case *nExprStmt:
		return []node{t.node}
	case *nAssign:
		return []node{t.target, t.value}
	case *nAssignBlock:
		out := []node{t.target}
		if t.filter != nil {
			out = append(out, t.filter)
		}
		out = append(out, t.body...)
		return out
	case *nScope:
		return t.body
	case *nOverlayScope:
		return append([]node{t.ctx}, t.body...)
	case *nScopedEvalCtxModifier:
		var out []node
		for _, o := range t.options {
			out = append(out, o)
		}
		return append(out, t.body...)
	case *nTuple:
		return t.items
	case *nList:
		return t.items
	case *nDictLit:
		var out []node
		for _, p := range t.items {
			out = append(out, p)
		}
		return out
	case *nPair:
		return []node{t.key, t.value}
	case *nKeyword:
		return []node{t.value}
	case *nCondExpr:
		out := []node{t.test, t.expr1}
		if t.expr2 != nil {
			out = append(out, t.expr2)
		}
		return out
	case *nFilter:
		var out []node
		if t.node != nil {
			out = append(out, t.node)
		}
		return append(out, t.callArgs.children()...)
	case *nTest:
		var out []node
		if t.node != nil {
			out = append(out, t.node)
		}
		return append(out, t.callArgs.children()...)
	case *nCall:
		return append([]node{t.node}, t.callArgs.children()...)
	case *nGetattr:
		return []node{t.node}
	case *nGetitem:
		return []node{t.node, t.arg}
	case *nSlice:
		var out []node
		if t.start != nil {
			out = append(out, t.start)
		}
		if t.stop != nil {
			out = append(out, t.stop)
		}
		if t.step != nil {
			out = append(out, t.step)
		}
		return out
	case *nConcat:
		return t.nodes
	case *nCompare:
		out := []node{t.expr}
		for _, o := range t.ops {
			out = append(out, o)
		}
		return out
	case *nOperand:
		return []node{t.expr}
	case *nBinOp:
		return []node{t.left, t.right}
	case *nUnaryOp:
		return []node{t.node}
	case *nMarkSafeIfAutoescape:
		return []node{t.expr}
	}
	return nil
}

func (c callArgs) children() []node {
	out := append([]node{}, c.args...)
	for _, k := range c.kwargs {
		out = append(out, k)
	}
	if c.dynArgs != nil {
		out = append(out, c.dynArgs)
	}
	if c.dynKwargs != nil {
		out = append(out, c.dynKwargs)
	}
	return out
}

// walk calls fn for n and all of its descendants.
func walk(n node, fn func(node) bool) {
	if n == nil {
		return
	}
	if !fn(n) {
		return
	}
	for _, c := range children(n) {
		walk(c, fn)
	}
}

func findBlocks(nodes []node) []*nBlock {
	var out []*nBlock
	for _, n := range nodes {
		walk(n, func(c node) bool {
			if b, ok := c.(*nBlock); ok {
				out = append(out, b)
			}
			return true
		})
	}
	return out
}

func hasExtends(nodes []node) bool {
	found := false
	for _, n := range nodes {
		walk(n, func(c node) bool {
			if _, ok := c.(*nExtends); ok {
				found = true
			}
			return true
		})
	}
	return found
}

// setCtx mirrors Node.set_ctx.
func setCtx(n node, ctx string) {
	walk(n, func(c node) bool {
		switch t := c.(type) {
		case *nName:
			t.ctx = ctx
		case *nTuple:
			t.ctx = ctx
		}
		return true
	})
}

func canAssign(n node) bool {
	switch t := n.(type) {
	case *nName:
		switch t.name {
		case "true", "false", "none", "True", "False", "None":
			return false
		}
		return true
	case *nNSRef:
		return true
	case *nTuple:
		for _, item := range t.items {
			if !canAssign(item) {
				return false
			}
		}
		return true
	}
	return false
}

func nodeTypeName(n node) string {
	switch n.(type) {
	case *nName:
		return "name"
	case *nNSRef:
		return "nsref"
	case *nTuple:
		return "tuple"
	case *nList:
		return "list"
	case *nDictLit:
		return "dict"
	case *nConst:
		return "const"
	case *nCall:
		return "call"
	case *nGetattr:
		return "getattr"
	case *nGetitem:
		return "getitem"
	case *nFilter:
		return "filter"
	case *nTest:
		return "test"
	case *nConcat:
		return "concat"
	case *nCompare:
		return "compare"
	case *nCondExpr:
		return "condexpr"
	case *nSlice:
		return "slice"
	case *nTemplateData:
		return "templatedata"
	case *nBinOp:
		return n.(*nBinOp).op
	case *nUnaryOp:
		return n.(*nUnaryOp).op
	}
	return "node"
}
