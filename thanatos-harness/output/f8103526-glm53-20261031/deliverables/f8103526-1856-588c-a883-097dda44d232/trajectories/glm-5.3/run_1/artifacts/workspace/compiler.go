package nunjucks

import (
	"math"
	"strings"
)

// blockFunc is a compiled block. Blocks are compared by identity when a
// template calls super, so they are values holding a closure.
type blockFunc struct {
	name string
	fn   func(env *Environment, ctx *Context, frame *Frame) (string, *jsError)
	pos  Pos
}

// funcState is the mutable state a compiled function shares with the closures
// it builds: the current frame, the position used for error reporting, and the
// parent template of an extends chain. It models the JavaScript variables of
// the generated code, which nested closures capture.
type funcState struct {
	frame          *Frame
	lineno         int
	colno          int
	parentTemplate *Template
	// cbPath is the path of the render whose callback receives the errors
	// of this function; the callback prefixes that path to the message.
	cbPath string
}

// compileFrame is the compile time frame, which records the names that resolve
// to local variables rather than to a context lookup.
type compileFrame struct {
	parent *compileFrame
	vars   map[string]*Value
}

func newCompileFrame() *compileFrame {
	return &compileFrame{vars: make(map[string]*Value)}
}

func (f *compileFrame) push() *compileFrame {
	return &compileFrame{parent: f, vars: make(map[string]*Value)}
}

// set registers a local variable cell.
func (f *compileFrame) set(name string, cell *Value) { f.vars[name] = cell }

// lookup finds a local variable cell in this frame or a parent.
func (f *compileFrame) lookup(name string) (*Value, bool) {
	if cell, ok := f.vars[name]; ok {
		return cell, true
	}
	if f.parent != nil {
		return f.parent.lookup(name)
	}
	return nil, false
}

// hasParent reports whether writes should go to the frame rather than to the
// context, which is what frame.parent decides in the generated code.
func (f *compileFrame) hasParent() bool { return f.parent != nil }

// compiler turns the syntax tree into the closures that render a template.
type compiler struct {
	env  *Environment
	path string
}

// stmtFn is a compiled statement: it appends to out and reports errors.
type stmtFn func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError

// exprFn is a compiled expression.
type exprFn func(env *Environment, ctx *Context, st *funcState) (Value, *jsError)

// compile parses and compiles a template source, reporting errors the way the
// original does. Failures thrown while compiling, such as the error for an
// empty group, are reported like the errors the original produces when the
// generated code cannot be built.
func compile(src string, env *Environment, path string) (tmpl *Template, err *jsError) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(*jsError); ok {
				tmpl, err = nil, e
				return
			}
			panic(r)
		}
	}()
	root, err := parse(src, &env.opts)
	if err != nil {
		return nil, err
	}
	liftSuper(root)
	tmpl, cerr := compileRoot(root, env, path)
	if cerr != nil {
		return nil, cerr
	}
	tmpl.src = src
	tmpl.compiled = true
	return tmpl, nil
}

// compileRoot compiles the root function and every top level block of a
// template.
func compileRoot(root *Root, env *Environment, path string) (*Template, *jsError) {
	c := &compiler{env: env, path: path}
	tmpl := &Template{env: env, path: path, blocks: map[string]*blockFunc{}}

	// Blocks must be unique, and all of them become functions the context can
	// call, including the ones nested inside captures and filter blocks.
	var seen []string
	for _, block := range findAllBlocks(root) {
		name := block.Name.(*Symbol).Value
		if contains(seen, name) {
			return nil, newJSError("Error", "Block \""+name+"\" defined more than once.")
		}
		seen = append(seen, name)
	}

	frame := newCompileFrame()
	rootBody := c.compileNodes(root.Children, frame)
	tmpl.dev = c.env.opts.Dev
	tmpl.rootFn = func(env *Environment, ctx *Context, frame *Frame) (string, *jsError) {
		st := &funcState{frame: frame, cbPath: path}
		var out strings.Builder
		if err := rootBody(env, ctx, st, &out); err != nil {
			return "", handleError(err, numVal(st.lineno), numVal(st.colno))
		}
		if st.parentTemplate != nil {
			return st.parentTemplate.rootRender(env, ctx, st.frame)
		}
		return out.String(), nil
	}

	for _, block := range findAllBlocks(root) {
		name := block.Name.(*Symbol).Value
		tmpl.blocks[name] = c.compileBlockFunc(block, tmpl)
		tmpl.blockNames = append(tmpl.blockNames, name)
	}
	return tmpl, nil
}

// escape applies the two steps every compiled function performs when an error
// leaves it: the catch wraps it with handleError, and the callback of the
// render that invoked the function prefixes its template path.
func (c *compiler) escape(err *jsError, st *funcState) *jsError {
	err = handleError(err, numVal(st.lineno), numVal(st.colno))
	return prettifyError(st.cbPath, c.env.opts.Dev, err)
}

// compileBlockFunc compiles one block into a function with its own frame,
// position and buffer.
func (c *compiler) compileBlockFunc(block *Block, tmpl *Template) *blockFunc {
	name := block.Name.(*Symbol).Value
	pos := block.Pos
	fn := &blockFunc{name: name, pos: pos}

	frame := newCompileFrame()
	body := c.compileBlockBody(block, frame, fn)
	fn.fn = func(env *Environment, ctx *Context, parent *Frame) (string, *jsError) {
		st := &funcState{frame: parent.Push(true), lineno: pos.Lineno, colno: pos.Colno}
		var out strings.Builder
		if err := body(env, ctx, st, &out); err != nil {
			// A block callback belongs to the compiled code, not to a render,
			// so it does not prefix a path to the message.
			return "", handleError(err, numVal(st.lineno), numVal(st.colno))
		}
		return out.String(), nil
	}
	return fn
}

// compileBlockBody compiles the body of a block, wiring the hoisted super call
// to the rest of the body.
func (c *compiler) compileBlockBody(block *Block, frame *compileFrame, fn *blockFunc) stmtFn {
	children := block.Body.Children
	if len(children) > 0 {
		if super, ok := children[0].(*Super); ok {
			cell := new(Value)
			*cell = Undefined{}
			frame.set(super.Symbol.(*Symbol).Value, cell)
			rest := c.compileNodes(children[1:], frame)
			return c.compileSuper(super, cell, fn, rest)
		}
	}
	return c.compileNodes(children, frame)
}

// compileNodes compiles a list of nodes into one statement.
//
// A block reference hands the rest of the body to the callback of the
// block it renders, which is what the generated code of the original
// does: the statements after the block run inside that callback, so their
// errors pass through the catch of the block function first.
func (c *compiler) compileNodes(nodes []Node, frame *compileFrame) stmtFn {
	split := -1
	var block *Block
	for i, child := range nodes {
		if b, ok := child.(*Block); ok {
			split = i
			block = b
			break
		}
	}
	if split < 0 {
		return c.compileSeq(nodes, frame)
	}

	head := c.compileSeq(nodes[:split], frame)
	tail := c.compileSeq(nodes[split+1:], frame)
	blockRef := c.compileBlockRef(block, frame)
	pos := block.Pos

	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		if err := head(env, ctx, st, out); err != nil {
			return err
		}
		if err := blockRef(env, ctx, st, out); err != nil {
			return err
		}
		if err := tail(env, ctx, st, out); err != nil {
			// The tail runs inside the callback of the block, so its errors
			// pass through the catch of the block function and then through
			// the callback of this render, which prefixes the path.
			return prettifyError(st.cbPath, c.env.opts.Dev,
				handleError(err, numVal(pos.Lineno), numVal(pos.Colno)))
		}
		return nil
	}
}

// compileSeq compiles a list of nodes without the block callback handling.
func (c *compiler) compileSeq(nodes []Node, frame *compileFrame) stmtFn {
	var stmts []stmtFn
	for _, child := range nodes {
		if stmt := c.compileNode(child, frame); stmt != nil {
			stmts = append(stmts, stmt)
		}
	}
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		for _, stmt := range stmts {
			if err := stmt(env, ctx, st, out); err != nil {
				return err
			}
		}
		return nil
	}
}

// compileNode compiles a statement node.
func (c *compiler) compileNode(node Node, frame *compileFrame) stmtFn {
	switch n := node.(type) {
	case *Output:
		return c.compileOutput(n, frame)
	case *If:
		return c.compileIf(n, frame)
	case *For:
		return c.compileFor(n, frame)
	case *Block:
		return c.compileBlockRef(n, frame)
	case *Extends:
		return c.compileExtends(n, frame)
	case *Include:
		return c.compileInclude(n, frame)
	case *Import:
		return c.compileImport(n, frame)
	case *FromImport:
		return c.compileFromImport(n, frame)
	case *Set:
		return c.compileSet(n, frame)
	case *Switch:
		return c.compileSwitch(n, frame)
	case *Macro:
		return c.compileMacroDef(n, frame)
	case *Super:
		return c.compileSuper(n, new(Value), &blockFunc{}, c.compileNodes(nil, newCompileFrame()))
	}
	c.failCompile("compile: Cannot compile node: "+node.typename(), nodePos(node))
	return nil
}

// failCompile reports a compile error at a position, matching Compiler.fail.
func (c *compiler) failCompile(msg string, pos Pos) {
	panic(newTemplateError(msg, numVal(pos.Lineno+1), numVal(pos.Colno+1)))
}

// compileExpression compiles an expression node, rejecting the types the
// original rejects in expression position.
func (c *compiler) compileExpression(node Node, frame *compileFrame) exprFn {
	switch n := node.(type) {
	case *Literal:
		return func(*Environment, *Context, *funcState) (Value, *jsError) { return n.Value, nil }
	case *Symbol:
		return c.compileSymbol(n, frame)
	case *Group:
		return c.compileGroup(n, frame)
	case *ArrayNode:
		return c.compileArray(n, frame)
	case *Dict:
		return c.compileDict(n, frame)
	case *FunCall:
		return c.compileFunCall(n, frame)
	case *Filter:
		return c.compileFilter(n, frame)
	case *LookupVal:
		return c.compileLookupVal(n, frame)
	case *Compare:
		return c.compileCompare(n, frame)
	case *InlineIf:
		return c.compileInlineIf(n, frame)
	case *In:
		return c.compileIn(n, frame)
	case *Is:
		return c.compileIs(n, frame)
	case *Or:
		return c.compileBinOp(n.Left, n.Right, "||", frame)
	case *And:
		return c.compileBinOp(n.Left, n.Right, "&&", frame)
	case *Not:
		return c.compileNot(n, frame)
	case *Add:
		return c.compileBinOp(n.Left, n.Right, "+", frame)
	case *Sub:
		return c.compileBinOp(n.Left, n.Right, "-", frame)
	case *Mul:
		return c.compileBinOp(n.Left, n.Right, "*", frame)
	case *Div:
		return c.compileBinOp(n.Left, n.Right, "/", frame)
	case *Mod:
		return c.compileBinOp(n.Left, n.Right, "%", frame)
	case *FloorDiv:
		return c.compileBinOp(n.Left, n.Right, "//", frame)
	case *Pow:
		return c.compileBinOp(n.Left, n.Right, "**", frame)
	case *Concat:
		return c.compileBinOp(n.Left, n.Right, "~", frame)
	case *Neg:
		return c.compileUnary(n.Target, "-", frame)
	case *PosOp:
		return c.compileUnary(n.Target, "+", frame)
	case *Capture:
		return c.compileCaptureExpr(n, frame)
	case *Caller:
		return c.compileCallerExpr(n, frame)
	}
	c.failCompile("assertType: invalid type: "+node.typename(), nodePos(node))
	return nil
}

// compileSymbol compiles a variable reference: local variables read their
// cell, everything else looks in the frame and then the context.
func (c *compiler) compileSymbol(n *Symbol, frame *compileFrame) exprFn {
	if cell, ok := frame.lookup(n.Value); ok {
		return func(*Environment, *Context, *funcState) (Value, *jsError) {
			if *cell == nil {
				return Undefined{}, nil
			}
			return *cell, nil
		}
	}
	name := n.Value
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		return contextOrFrameLookup(ctx, st.frame, name), nil
	}
}

// compileOutput compiles an output node.
func (c *compiler) compileOutput(n *Output, frame *compileFrame) stmtFn {
	type part struct {
		text string
		expr exprFn
	}
	var parts []part
	throwOnUndefined := c.env.opts.ThrowOnUndefined
	for _, child := range n.Children {
		if data, ok := child.(*TemplateData); ok {
			if data.Value != "" {
				parts = append(parts, part{text: data.Value})
			}
			continue
		}
		expr := c.compileExpression(child, frame)
		if throwOnUndefined {
			pos := nodePos(n)
			line, col := pos.Lineno, pos.Colno
			inner := expr
			expr = func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
				v, err := inner(env, ctx, st)
				if err != nil {
					return nil, err
				}
				return ensureDefined(v, line, col)
			}
		}
		parts = append(parts, part{expr: expr})
	}
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		autoescape := env.opts.autoescape()
		for _, p := range parts {
			if p.expr == nil {
				out.WriteString(p.text)
				continue
			}
			v, err := p.expr(env, ctx, st)
			if err != nil {
				return err
			}
			out.WriteString(toString(suppressValue(v, autoescape)))
		}
		return nil
	}
}

// compileGroup compiles a parenthesised expression, whose value is the last
// expression inside it.
func (c *compiler) compileGroup(n *Group, frame *compileFrame) exprFn {
	if len(n.Children) == 0 {
		// The generated code is an empty pair of parentheses, which fails to
		// parse as JavaScript.
		panic(&jsError{name: "SyntaxError", message: "Unexpected token ')'"})
	}
	exprs := make([]exprFn, 0, len(n.Children))
	for _, child := range n.Children {
		exprs = append(exprs, c.compileExpression(child, frame))
	}
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		var last Value = Undefined{}
		for _, e := range exprs {
			v, err := e(env, ctx, st)
			if err != nil {
				return nil, err
			}
			last = v
		}
		return last, nil
	}
}

// compileArray compiles an array literal.
func (c *compiler) compileArray(n *ArrayNode, frame *compileFrame) exprFn {
	items := make([]exprFn, 0, len(n.Children))
	for _, child := range n.Children {
		items = append(items, c.compileExpression(child, frame))
	}
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		arr := &Arr{Items: make([]Value, 0, len(items))}
		for _, item := range items {
			v, err := item(env, ctx, st)
			if err != nil {
				return nil, err
			}
			arr.Items = append(arr.Items, v)
		}
		return arr, nil
	}
}

// compileDict compiles an object literal, whose keys must be strings or names.
func (c *compiler) compileDict(n *Dict, frame *compileFrame) exprFn {
	type entry struct {
		key   string
		value exprFn
	}
	var entries []entry
	for _, child := range n.Children {
		pair, ok := child.(*Pair)
		if !ok {
			c.failCompile("assertType: invalid type: "+child.typename(), nodePos(child))
		}
		var key string
		switch k := pair.Key.(type) {
		case *Symbol:
			key = k.Value
		case *Literal:
			if s, ok := k.Value.(Str); ok {
				key = string(s)
			} else {
				c.failCompile("compilePair: Dict keys must be strings or names", nodePos(pair.Key))
			}
		default:
			c.failCompile("compilePair: Dict keys must be strings or names", nodePos(pair.Key))
		}
		entries = append(entries, entry{key: key, value: c.compileExpression(pair.Value, frame)})
	}
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		obj := NewObj()
		for _, e := range entries {
			v, err := e.value(env, ctx, st)
			if err != nil {
				return nil, err
			}
			obj.Set(e.key, v)
		}
		return obj, nil
	}
}

// compileLookupVal compiles a property or index access, which turns into a
// slice lookup when the jinja compatibility layer parsed a slice.
func (c *compiler) compileLookupVal(n *LookupVal, frame *compileFrame) exprFn {
	target := c.compileExpression(n.Target, frame)
	slice := c.compileSliceParts(n.Val, frame)
	var val exprFn
	if slice == nil {
		val = c.compileExpression(n.Val, frame)
	}
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		t, err := target(env, ctx, st)
		if err != nil {
			return nil, err
		}
		if slice != nil {
			start, err := slice.start(env, ctx, st)
			if err != nil {
				return nil, err
			}
			stop, err := slice.stop(env, ctx, st)
			if err != nil {
				return nil, err
			}
			step, err := slice.step(env, ctx, st)
			if err != nil {
				return nil, err
			}
			return sliceLookup(t, start, stop, step)
		}
		v, err := val(env, ctx, st)
		if err != nil {
			return nil, err
		}
		return memberLookup(t, v), nil
	}
}

// sliceParts holds the compiled parts of a slice expression.
type sliceParts struct {
	start exprFn
	stop  exprFn
	step  exprFn
}

// compileSliceParts returns the compiled parts when the value of a lookup is
// a slice, which only the jinja compatibility layer produces.
func (c *compiler) compileSliceParts(val Node, frame *compileFrame) *sliceParts {
	s, ok := val.(*Slice)
	if !ok {
		return nil
	}
	return &sliceParts{
		start: c.compileExpression(s.Start, frame),
		stop:  c.compileExpression(s.Stop, frame),
		step:  c.compileExpression(s.Step, frame),
	}
}

// compileFunCall compiles a function call, updating the reported position and
// producing the friendly name of the callee in errors.
func (c *compiler) compileFunCall(n *FunCall, frame *compileFrame) exprFn {
	name := c.compileExpression(n.Name, frame)
	args := c.compileArgs(n.Args, frame)
	display := nodeName(n.Name)
	pos := n.Pos
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		st.lineno, st.colno = pos.Lineno, pos.Colno
		fn, err := name(env, ctx, st)
		if err != nil {
			return nil, err
		}
		argVals, err := args(env, ctx, st)
		if err != nil {
			return nil, err
		}
		return callWrap(fn, display, ctx, argVals)
	}
}

// compileArgs compiles the arguments of a call, turning a trailing keyword
// argument list into the object the runtime passes to macros.
func (c *compiler) compileArgs(n *NodeList, frame *compileFrame) func(env *Environment, ctx *Context, st *funcState) ([]Value, *jsError) {
	type kwarg struct {
		key string
		val exprFn
	}
	type arg struct {
		expr     exprFn
		kwargs   []kwarg
		isKwargs bool
	}
	var items []arg
	for _, child := range n.Children {
		if kw, ok := child.(*KeywordArgs); ok {
			a := arg{isKwargs: true}
			for _, pairNode := range kw.Children {
				pair := pairNode.(*Pair)
				a.kwargs = append(a.kwargs, kwarg{
					key: pair.Key.(*Symbol).Value,
					val: c.compileExpression(pair.Value, frame),
				})
			}
			items = append(items, a)
			continue
		}
		items = append(items, arg{expr: c.compileExpression(child, frame)})
	}
	return func(env *Environment, ctx *Context, st *funcState) ([]Value, *jsError) {
		out := make([]Value, 0, len(items))
		for _, item := range items {
			if !item.isKwargs {
				v, err := item.expr(env, ctx, st)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
				continue
			}
			obj := NewObj()
			for _, kw := range item.kwargs {
				v, err := kw.val(env, ctx, st)
				if err != nil {
					return nil, err
				}
				obj.Set(kw.key, v)
			}
			out = append(out, keywordArgs(obj))
		}
		return out, nil
	}
}

// nodeName renders the callee description used in call errors.
func nodeName(n Node) string {
	switch t := n.(type) {
	case *Symbol:
		return t.Value
	case *FunCall:
		return "the return value of (" + nodeName(t.Name) + ")"
	case *LookupVal:
		return nodeName(t.Target) + "[\"" + nodeName(t.Val) + "\"]"
	case *Literal:
		return toString(t.Value)
	}
	return "--expression--"
}

// compileFilter compiles a filter application.
func (c *compiler) compileFilter(n *Filter, frame *compileFrame) exprFn {
	name := n.Name.(*Symbol).Value
	args := c.compileArgs(n.Args, frame)
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		fn, err := env.getFilter(name)
		if err != nil {
			return nil, err
		}
		argVals, err := args(env, ctx, st)
		if err != nil {
			return nil, err
		}
		return fn(ctx, argVals)
	}
}

// compileCompare compiles a chain of comparisons, which short circuits.
func (c *compiler) compileCompare(n *Compare, frame *compileFrame) exprFn {
	expr := c.compileExpression(n.Expr, frame)
	type op struct {
		typ  string
		expr exprFn
	}
	var ops []op
	for _, o := range n.Ops {
		ops = append(ops, op{typ: o.Type, expr: c.compileExpression(o.Expr, frame)})
	}
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		left, err := expr(env, ctx, st)
		if err != nil {
			return nil, err
		}
		for _, o := range ops {
			right, err := o.expr(env, ctx, st)
			if err != nil {
				return nil, err
			}
			ok, err := compareValues(left, right, o.typ)
			if err != nil {
				return nil, err
			}
			if !ok {
				return Bool(false), nil
			}
			// The generated code chains the comparisons left to right, so the
			// result of one becomes the left side of the next.
			left = Bool(true)
		}
		return Bool(true), nil
	}
}

// compileInlineIf compiles a conditional expression.
func (c *compiler) compileInlineIf(n *InlineIf, frame *compileFrame) exprFn {
	cond := c.compileExpression(n.Cond, frame)
	body := c.compileExpression(n.Body, frame)
	var elseExpr exprFn
	if n.Else != nil {
		elseExpr = c.compileExpression(n.Else, frame)
	}
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		cv, err := cond(env, ctx, st)
		if err != nil {
			return nil, err
		}
		if truthy(cv) {
			return body(env, ctx, st)
		}
		if elseExpr == nil {
			return Str(""), nil
		}
		return elseExpr(env, ctx, st)
	}
}

// compileIn compiles the in operator.
func (c *compiler) compileIn(n *In, frame *compileFrame) exprFn {
	left := c.compileExpression(n.Left, frame)
	right := c.compileExpression(n.Right, frame)
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		l, err := left(env, ctx, st)
		if err != nil {
			return nil, err
		}
		r, err := right(env, ctx, st)
		if err != nil {
			return nil, err
		}
		return inOperator(l, r)
	}
}

// compileIs compiles the is operator, which applies a test.
func (c *compiler) compileIs(n *Is, frame *compileFrame) exprFn {
	left := c.compileExpression(n.Left, frame)
	name, argNode := testParts(n.Right)
	var args func(env *Environment, ctx *Context, st *funcState) ([]Value, *jsError)
	if argNode != nil {
		args = c.compileArgs(argNode, frame)
	}
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		fn, err := env.getTest(name)
		if err != nil {
			return nil, err
		}
		l, err := left(env, ctx, st)
		if err != nil {
			return nil, err
		}
		callArgs := []Value{l}
		if args != nil {
			extra, err := args(env, ctx, st)
			if err != nil {
				return nil, err
			}
			callArgs = append(callArgs, extra...)
		}
		res, err := fn(ctx, callArgs)
		if err != nil {
			return nil, err
		}
		return Bool(strictEqual(res, Bool(true))), nil
	}
}

// testParts extracts the name and arguments of a test expression. The name
// is the value of a symbol or of a literal, so the null literal resolves to
// the null test the way the original looks tests up by value.
func testParts(node Node) (string, *NodeList) {
	switch t := node.(type) {
	case *Symbol:
		return t.Value, nil
	case *Literal:
		return keyOf(t.Value), nil
	case *FunCall:
		return symbolValue(t.Name), t.Args
	case *Filter:
		return symbolValue(t.Name), t.Args
	}
	return "--expression--", nil
}

// symbolValue returns the value of a symbol node.
func symbolValue(n Node) string {
	if s, ok := n.(*Symbol); ok {
		return s.Value
	}
	return "--expression--"
}

// compileNot compiles the not operator.
func (c *compiler) compileNot(n *Not, frame *compileFrame) exprFn {
	target := c.compileExpression(n.Target, frame)
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		v, err := target(env, ctx, st)
		if err != nil {
			return nil, err
		}
		return Bool(!truthy(v)), nil
	}
}

// compileBinOp compiles a binary operator with JavaScript semantics.
func (c *compiler) compileBinOp(left, right Node, op string, frame *compileFrame) exprFn {
	l := c.compileExpression(left, frame)
	r := c.compileExpression(right, frame)
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		lv, err := l(env, ctx, st)
		if err != nil {
			return nil, err
		}
		switch op {
		case "&&":
			if !truthy(lv) {
				return lv, nil
			}
			return r(env, ctx, st)
		case "||":
			if truthy(lv) {
				return lv, nil
			}
			return r(env, ctx, st)
		}
		rv, err := r(env, ctx, st)
		if err != nil {
			return nil, err
		}
		return applyBinOp(lv, rv, op)
	}
}

// applyBinOp applies a binary operator to two values.
func applyBinOp(a, b Value, op string) (Value, *jsError) {
	switch op {
	case "+":
		return jsAdd(a, b), nil
	case "~":
		return Str(toString(a) + toString(b)), nil
	case "-":
		return Num(toNumeric(a) - toNumeric(b)), nil
	case "*":
		return Num(toNumeric(a) * toNumeric(b)), nil
	case "/":
		return Num(toNumeric(a) / toNumeric(b)), nil
	case "%":
		return Num(jsMod(toNumeric(a), toNumeric(b))), nil
	case "//":
		return Num(jsFloorDiv(toNumeric(a), toNumeric(b))), nil
	case "**":
		return Num(math.Pow(toNumeric(a), toNumeric(b))), nil
	}
	return nil, newJSError("Error", "unknown operator "+op)
}

// jsAdd implements the JavaScript + operator.
func jsAdd(a, b Value) Value {
	pa, pb := toPrimitive(a), toPrimitive(b)
	if isStringLike(pa) || isStringLike(pb) {
		return Str(toString(pa) + toString(pb))
	}
	na, _ := toNumber(pa)
	nb, _ := toNumber(pb)
	return Num(na + nb)
}

// compileUnary compiles a unary operator.
func (c *compiler) compileUnary(target Node, op string, frame *compileFrame) exprFn {
	t := c.compileExpression(target, frame)
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		v, err := t(env, ctx, st)
		if err != nil {
			return nil, err
		}
		n, _ := toNumber(v)
		if op == "-" {
			return Num(-n), nil
		}
		return Num(n), nil
	}
}

// compareValues applies one comparison operator.
func compareValues(a, b Value, op string) (bool, *jsError) {
	switch op {
	case "==":
		return looseEqual(a, b), nil
	case "!=":
		return !looseEqual(a, b), nil
	case "===":
		return strictEqual(a, b), nil
	case "!==":
		return !strictEqual(a, b), nil
	}
	pa, pb := toPrimitive(a), toPrimitive(b)
	if isNumber(pa) && isNumber(pb) {
		return relationalNum(float64(pa.(Num)), float64(pb.(Num)), op), nil
	}
	if isStringLike(pa) && isStringLike(pb) {
		return relationalStr(toString(pa), toString(pb), op), nil
	}
	na, _ := toNumber(pa)
	nb, _ := toNumber(pb)
	return relationalNum(na, nb, op), nil
}

// relationalNum compares two numbers.
func relationalNum(a, b float64, op string) bool {
	switch op {
	case "<":
		return a < b
	case ">":
		return a > b
	case "<=":
		return a <= b
	case ">=":
		return a >= b
	}
	return false
}

// relationalStr compares two strings by code unit.
func relationalStr(a, b string, op string) bool {
	au, bu := strUnits(a), strUnits(b)
	cmp := 0
	for i := 0; i < len(au) && i < len(bu); i++ {
		if au[i] != bu[i] {
			if au[i] < bu[i] {
				cmp = -1
			} else {
				cmp = 1
			}
			break
		}
	}
	if cmp == 0 {
		switch {
		case len(au) < len(bu):
			cmp = -1
		case len(au) > len(bu):
			cmp = 1
		}
	}
	switch op {
	case "<":
		return cmp < 0
	case ">":
		return cmp > 0
	case "<=":
		return cmp <= 0
	case ">=":
		return cmp >= 0
	}
	return false
}

// compileIf compiles an if statement.
func (c *compiler) compileIf(n *If, frame *compileFrame) stmtFn {
	cond := c.compileExpression(n.Cond, frame)
	body := c.compileNodes(n.Body.Children, frame)
	var elseBody stmtFn
	if n.Else != nil {
		elseBody = c.compileNodes(n.Else.Children, frame)
	}
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		v, err := cond(env, ctx, st)
		if err != nil {
			return err
		}
		if truthy(v) {
			return body(env, ctx, st, out)
		}
		if elseBody != nil {
			return elseBody(env, ctx, st, out)
		}
		return nil
	}
}

// compileFor compiles a for loop with its loop variables and else clause.
func (c *compiler) compileFor(n *For, frame *compileFrame) stmtFn {
	arr := c.compileExpression(n.Arr, frame)
	inner := frame.push()

	var names []string
	if array, ok := n.Name.(*ArrayNode); ok {
		for _, child := range array.Children {
			names = append(names, child.(*Symbol).Value)
		}
	} else {
		names = []string{n.Name.(*Symbol).Value}
	}

	cells := make([]*Value, len(names))
	for i, name := range names {
		cell := new(Value)
		*cell = Undefined{}
		cells[i] = cell
		inner.set(name, cell)
	}

	body := c.compileNodes(n.Body.Children, inner)
	var elseBody stmtFn
	if n.Else != nil {
		elseBody = c.compileNodes(n.Else.Children, inner)
	}

	twoNames := len(names) >= 2

	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		v, err := arr(env, ctx, st)
		if err != nil {
			return err
		}
		parent := st.frame
		st.frame = parent.Push(false)
		defer func() { st.frame = parent }()

		if !truthy(v) {
			if elseBody != nil {
				return elseBody(env, ctx, st, out)
			}
			return nil
		}
		v = fromIterator(v)

		if !twoNames {
			// A single name iterates whatever has a length, which for plain
			// objects is nothing at all.
			items := arrayItems(v)
			length := len(items)
			for i, item := range items {
				*cells[0] = item
				st.frame.Set(names[0], item, false)
				setLoopVars(st.frame, i, length)
				if err := body(env, ctx, st, out); err != nil {
					return err
				}
			}
			if length == 0 && elseBody != nil {
				return elseBody(env, ctx, st, out)
			}
			return nil
		}

		if isArrayLike(v) {
			items := arrayItems(v)
			length := len(items)
			for i, item := range items {
				child, isArr := item.(*Arr)
				for j := range names {
					var part Value = Undefined{}
					if isArr && j < len(child.Items) {
						part = child.Items[j]
					}
					*cells[j] = part
				}
				for j, name := range names {
					st.frame.Set(name, *cells[j], false)
				}
				// The generated code names these variables after the node
				// object, which stringifies to "[object Object]".
				for j := range names {
					st.frame.Set("[object Object]", *cells[j], false)
				}
				setLoopVars(st.frame, i, length)
				if err := body(env, ctx, st, out); err != nil {
					return err
				}
			}
			if length == 0 && elseBody != nil {
				return elseBody(env, ctx, st, out)
			}
			return nil
		}

		keys := runtimeKeys(v)
		length := len(keys)
		for i, key := range keys {
			val := memberLookup(v, key)
			*cells[0] = key
			*cells[1] = val
			st.frame.Set(names[0], key, false)
			st.frame.Set(names[1], val, false)
			setLoopVars(st.frame, i, length)
			if err := body(env, ctx, st, out); err != nil {
				return err
			}
		}
		if length == 0 && elseBody != nil {
			return elseBody(env, ctx, st, out)
		}
		return nil
	}
}

// arrayItems returns the items a single name loop iterates, following the
// generated code, which reads arr.length and indexes into the value.
func arrayItems(v Value) []Value {
	switch t := v.(type) {
	case *Arr:
		return t.Items
	case Str:
		var items []Value
		for _, unit := range splitByUnits(string(t)) {
			items = append(items, Str(unit))
		}
		return items
	}
	return nil
}

// runtimeKeys returns the keys the generated code iterates for objects,
// including the index keys of strings.
func runtimeKeys(v Value) []Value {
	switch t := v.(type) {
	case *Obj:
		keys := make([]Value, 0, t.Len())
		for _, k := range t.Keys() {
			keys = append(keys, Str(k))
		}
		return keys
	case Str:
		var keys []Value
		for i := range splitByUnits(string(t)) {
			keys = append(keys, Str(formatNum(float64(i))))
		}
		return keys
	case SafeStr:
		// A SafeString is an object whose only enumerable property is the
		// wrapped string value.
		return []Value{Str("val")}
	case *Arr:
		keys := make([]Value, 0, len(t.Items))
		for i := range t.Items {
			keys = append(keys, Str(formatNum(float64(i))))
		}
		return keys
	}
	return nil
}

// setLoopVars records the loop.* variables of one iteration.
func setLoopVars(frame *Frame, i, length int) {
	revindex := length - i
	frame.Set("loop.index", Num(float64(i+1)), false)
	frame.Set("loop.index0", Num(float64(i)), false)
	frame.Set("loop.revindex", Num(float64(revindex)), false)
	frame.Set("loop.revindex0", Num(float64(revindex-1)), false)
	frame.Set("loop.first", Bool(i == 0), false)
	frame.Set("loop.last", Bool(i == length-1), false)
	frame.Set("loop.length", Num(float64(length)), false)
}

// compileBlockRef compiles a reference to a block, which is skipped when a
// parent template has taken over rendering.
func (c *compiler) compileBlockRef(n *Block, frame *compileFrame) stmtFn {
	name := n.Name.(*Symbol).Value
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		if st.parentTemplate != nil {
			return nil
		}
		block, err := ctx.getBlock(name)
		if err != nil {
			return err
		}
		res, err := block.fn(env, ctx, st.frame)
		if err != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		out.WriteString(res)
		return nil
	}
}

// compileExtends compiles an extends statement.
func (c *compiler) compileExtends(n *Extends, frame *compileFrame) stmtFn {
	tmpl := c.compileExpression(n.Template, frame)
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		name, err := tmpl(env, ctx, st)
		if err != nil {
			return err
		}
		parent, err := env.getTemplate(toString(name), true, c.path, false)
		if err != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		// The original compiles the extended template eagerly, so its blocks are
		// available to the child right away.
		if perr := parent.ensureCompiled(); perr != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, perr)
		}
		st.parentTemplate = parent
		for _, blockName := range parent.blockOrder() {
			ctx.AddBlock(blockName, parent.blocks[blockName])
		}
		return nil
	}
}

// compileInclude compiles an include statement.
func (c *compiler) compileInclude(n *Include, frame *compileFrame) stmtFn {
	tmpl := c.compileExpression(n.Template, frame)
	ignoreMissing := n.IgnoreMissing
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		name, err := tmpl(env, ctx, st)
		if err != nil {
			return err
		}
		included, err := env.getTemplate(toString(name), false, c.path, ignoreMissing)
		if err != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		res, err := included.render(ctx.getVariables(), st.frame)
		if err != nil {
			// The error goes to this template's callback, which prefixes
			// its path and throws the error back into the body.
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		out.WriteString(res)
		return nil
	}
}

// compileImport compiles an import statement.
func (c *compiler) compileImport(n *Import, frame *compileFrame) stmtFn {
	tmpl := c.compileExpression(n.Template, frame)
	target := n.Target.(*Symbol).Value
	withContext := n.WithContext != nil && *n.WithContext
	cell := new(Value)
	*cell = Undefined{}
	frame.set(target, cell)
	setInFrame := frame.hasParent()

	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		name, err := tmpl(env, ctx, st)
		if err != nil {
			return err
		}
		imported, err := env.getTemplate(toString(name), false, c.path, false)
		if err != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		exported, err := imported.getExported(ctx, st.frame, withContext)
		if err != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		*cell = exported
		if setInFrame {
			st.frame.Set(target, exported, false)
		} else {
			ctx.setVariable(target, exported)
		}
		return nil
	}
}

// compileFromImport compiles a from-import statement.
func (c *compiler) compileFromImport(n *FromImport, frame *compileFrame) stmtFn {
	tmpl := c.compileExpression(n.Template, frame)
	withContext := n.WithContext != nil && *n.WithContext

	type imported struct {
		name  string
		alias string
		cell  *Value
	}
	var names []imported
	for _, child := range n.Names.Children {
		var name, alias string
		switch t := child.(type) {
		case *Pair:
			name = t.Key.(*Symbol).Value
			alias = t.Value.(*Symbol).Value
		case *Symbol:
			name = t.Value
			alias = t.Value
		}
		cell := new(Value)
		*cell = Undefined{}
		frame.set(alias, cell)
		names = append(names, imported{name: name, alias: alias, cell: cell})
	}
	setInFrame := frame.hasParent()

	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		name, err := tmpl(env, ctx, st)
		if err != nil {
			return err
		}
		imported, err := env.getTemplate(toString(name), false, c.path, false)
		if err != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		exported, err := imported.getExported(ctx, st.frame, withContext)
		if err != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		for _, item := range names {
			if !exported.Has(item.name) {
				// The error passes the render callback, then the catch of the
				// imported template, then the render callback again, which is
				// what makes the original report the path three times.
				err := prettifyError(st.cbPath, c.env.opts.Dev,
					newJSError("Error", "cannot import '"+item.name+"'"))
				return prettifyError(st.cbPath, c.env.opts.Dev,
					handleError(err, numVal(0), numVal(0)))
			}
			v, _ := exported.Get(item.name)
			*item.cell = v
			if setInFrame {
				st.frame.Set(item.alias, v, false)
			} else {
				ctx.setVariable(item.alias, v)
			}
		}
		return nil
	}
}

// compileSet compiles a set statement.
func (c *compiler) compileSet(n *Set, frame *compileFrame) stmtFn {
	var names []string
	for _, target := range n.Targets {
		sym, ok := target.(*Symbol)
		if !ok {
			// The generated code reads target.value, which is undefined for
			// other node types, and then fails on it.
			panic(newTypeError("Cannot read properties of undefined (reading 'charAt')"))
		}
		names = append(names, sym.Value)
	}

	var value exprFn
	var capture stmtFn
	if n.Value != nil {
		value = c.compileExpression(n.Value, frame)
	} else {
		capture = c.compileCapture(n.Body, frame)
	}

	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		var v Value
		if value != nil {
			res, err := value(env, ctx, st)
			if err != nil {
				return err
			}
			v = res
		} else {
			var buf strings.Builder
			if err := capture(env, ctx, st, &buf); err != nil {
				return err
			}
			v = Str(buf.String())
		}
		for _, name := range names {
			st.frame.Set(name, v, true)
			if st.frame.topLevel {
				ctx.setVariable(name, v)
			}
			if st.frame.topLevel && (len(name) == 0 || name[0] != '_') {
				ctx.addExport(name)
			}
		}
		return nil
	}
}

// compileSwitch compiles a switch statement with the semantics of the
// generated JavaScript: cases compare strictly, bodies without statements
// fall through, and default runs when no case matches.
func (c *compiler) compileSwitch(n *Switch, frame *compileFrame) stmtFn {
	expr := c.compileExpression(n.Expr, frame)
	type caseFn struct {
		cond  exprFn
		body  stmtFn
		empty bool
	}
	var cases []caseFn
	for _, item := range n.Cases {
		cases = append(cases, caseFn{
			cond:  c.compileExpression(item.Cond, frame),
			body:  c.compileNodes(item.Body.Children, frame),
			empty: len(item.Body.Children) == 0,
		})
	}
	var defaultBody stmtFn
	if n.Default != nil {
		defaultBody = c.compileNodes(n.Default.Children, frame)
	}
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		v, err := expr(env, ctx, st)
		if err != nil {
			return err
		}
		start := -1
		for i, item := range cases {
			cv, err := item.cond(env, ctx, st)
			if err != nil {
				return err
			}
			if strictEqual(v, cv) {
				start = i
				break
			}
		}
		if start == -1 {
			if defaultBody != nil {
				return defaultBody(env, ctx, st, out)
			}
			return nil
		}
		for i := start; i < len(cases); i++ {
			if err := cases[i].body(env, ctx, st, out); err != nil {
				return err
			}
			if !cases[i].empty {
				return nil
			}
		}
		if defaultBody != nil {
			return defaultBody(env, ctx, st, out)
		}
		return nil
	}
}

// compileMacroDef compiles a macro definition, which binds the macro in the
// frame or the context and exports its name.
func (c *compiler) compileMacroDef(n *Macro, frame *compileFrame) stmtFn {
	name := n.Name.(*Symbol).Value
	build := c.compileMacro(n, frame, false)
	setInFrame := frame.hasParent()
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		macroValue := build(env, ctx, st)
		if setInFrame {
			st.frame.Set(name, macroValue, false)
		} else {
			ctx.setVariable(name, macroValue)
			if len(name) > 0 && name[0] != '_' {
				ctx.addExport(name)
			}
		}
		return nil
	}
}

// compileMacro compiles the body of a macro into a closure that builds its
// function value in the scope where it was defined, so that calls use the
// frame and position of that scope.
func (c *compiler) compileMacro(n *Macro, frame *compileFrame, caller bool) func(env *Environment, ctx *Context, st *funcState) Value {
	var argNames []string
	var kwargNames []string
	type kwargDefault struct {
		name  string
		value exprFn
	}
	var defaults []kwargDefault

	args := n.Args.Children
	if len(args) > 0 {
		if last, ok := args[len(args)-1].(*KeywordArgs); ok {
			args = args[:len(args)-1]
			for _, child := range last.Children {
				pair := child.(*Pair)
				name := pair.Key.(*Symbol).Value
				kwargNames = append(kwargNames, name)
				defaults = append(defaults, kwargDefault{name, c.compileExpression(pair.Value, frame)})
			}
		}
	}
	for _, child := range args {
		argNames = append(argNames, child.(*Symbol).Value)
	}

	// The original compiles macro bodies in a fresh frame, so they do not
	// resolve the variables of the scope they are defined in. Call blocks
	// push a frame instead, so their body sees the enclosing scope.
	inner := newCompileFrame()
	if caller {
		inner = frame.push()
	}
	cells := make([]*Value, len(argNames))
	for i, name := range argNames {
		cell := new(Value)
		*cell = Undefined{}
		cells[i] = cell
		inner.set(name, cell)
	}
	body := c.compileNodes(n.Body.Children, inner)
	name := n.Name.(*Symbol).Value

	return func(env *Environment, ctx *Context, st *funcState) Value {
		return newMacro(name, argNames, kwargNames, func(params []Value, kwargs *Obj) (Value, *jsError) {
			callerFrame := st.frame
			if caller {
				st.frame = callerFrame.Push(true)
			} else {
				st.frame = NewFrame()
			}
			for i := range argNames {
				var v Value = Undefined{}
				if i < len(params) {
					v = params[i]
				}
				*cells[i] = v
				st.frame.Set(argNames[i], v, false)
			}
			if kwargs.Has("caller") {
				cv, _ := kwargs.Get("caller")
				st.frame.Set("caller", cv, false)
			}
			for _, d := range defaults {
				v, present := kwargs.Get(d.name)
				if !present {
					var err *jsError
					v, err = d.value(env, ctx, st)
					if err != nil {
						st.frame = callerFrame
						return nil, err
					}
				}
				st.frame.Set(d.name, v, false)
			}
			var buf strings.Builder
			err := body(env, ctx, st, &buf)
			if caller {
				st.frame = callerFrame.Pop()
			} else {
				st.frame = callerFrame
			}
			if err != nil {
				return nil, err
			}
			return SafeStr{S: buf.String()}, nil
		})
	}
}

// compileCallerExpr compiles the macro created by a call block, which is an
// anonymous macro expression evaluated where the call happens.
func (c *compiler) compileCallerExpr(n *Caller, frame *compileFrame) exprFn {
	build := c.compileMacro(&n.Macro, frame, true)
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		return build(env, ctx, st), nil
	}
}

// compileCapture compiles a captured body, which renders into its own buffer.
func (c *compiler) compileCapture(body *NodeList, frame *compileFrame) stmtFn {
	inner := c.compileNodes(body.Children, frame)
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		return inner(env, ctx, st, out)
	}
}

// compileCaptureExpr compiles a capture used as a value, as in a filter block.
func (c *compiler) compileCaptureExpr(n *Capture, frame *compileFrame) exprFn {
	inner := c.compileNodes(n.Body.Children, frame)
	return func(env *Environment, ctx *Context, st *funcState) (Value, *jsError) {
		var buf strings.Builder
		if err := inner(env, ctx, st, &buf); err != nil {
			return nil, err
		}
		return Str(buf.String()), nil
	}
}

// compileSuper compiles the hoisted super call of a block. The rest of the
// block body runs once the parent block has rendered, which is how the
// generated code continues inside the callback of getSuper.
func (c *compiler) compileSuper(n *Super, cell *Value, block *blockFunc, rest stmtFn) stmtFn {
	name := n.BlockName.(*Symbol).Value
	return func(env *Environment, ctx *Context, st *funcState, out *strings.Builder) *jsError {
		blk, err := ctx.getSuper(name, block)
		if err != nil {
			return err
		}
		res, err := blk.fn(env, ctx, st.frame)
		if err != nil {
			return prettifyError(st.cbPath, c.env.opts.Dev, err)
		}
		*cell = markSafe(Str(res))
		return rest(env, ctx, st, out)
	}
}

// sliceLookup implements the slice member lookup of the jinja compatibility
// layer, with the exact bounds handling of the original.
func sliceLookup(obj, start, stop, step Value) (Value, *jsError) {
	steps, ok := toNumber(step)
	if !ok {
		steps = 1
	}
	stepLen := 1
	if !isNaNOrInf(steps) {
		stepLen = int(steps)
	}

	var items []Value
	switch t := obj.(type) {
	case *Arr:
		items = t.Items
	case Str:
		for _, unit := range splitByUnits(string(t)) {
			items = append(items, Str(unit))
		}
	case SafeStr:
		// Slices of a SafeString have no index properties.
	}

	length := len(items)
	st := 0
	if !isNullOrUndefined(start) {
		n, _ := toNumber(start)
		if isNaNOrInf(n) {
			n = 0
		}
		st = int(n)
		if st < 0 {
			st += length
		}
	} else if stepLen < 0 {
		st = length - 1
	}
	sp := length
	if !isNullOrUndefined(stop) {
		n, _ := toNumber(stop)
		if isNaNOrInf(n) {
			n = 0
		}
		sp = int(n)
		if sp < 0 {
			sp += length
		}
	} else if stepLen < 0 {
		sp = -1
	}

	var results []Value
	for i := st; ; i += stepLen {
		if i < 0 || i > length {
			break
		}
		if stepLen > 0 && i >= sp {
			break
		}
		if stepLen < 0 && i <= sp {
			break
		}
		if i < length {
			results = append(results, items[i])
		} else {
			results = append(results, Undefined{})
		}
	}
	if results == nil {
		return &Arr{}, nil
	}
	return &Arr{Items: results}, nil
}
