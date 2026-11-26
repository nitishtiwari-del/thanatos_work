package nunjucks

import (
	"strconv"
	"strings"

	"github.com/mozilla/nunjucks/internal/ast"
	"github.com/mozilla/nunjucks/internal/jserr"
	"github.com/mozilla/nunjucks/internal/jsval"
)

// scope holds the variables the generated code of the original would keep in
// local variables of the function it compiles. A scope is pushed exactly where
// the compiler pushes a frame, so that a name resolves to a local variable in
// the same places.
type scope struct {
	parent *scope
	vars   map[string]*jsval.Value
}

// newScope returns a scope nested in parent, which may be nil.
func newScope(parent *scope) *scope {
	return &scope{parent: parent, vars: map[string]*jsval.Value{}}
}

// push returns a nested scope.
func (s *scope) push() *scope { return newScope(s) }

// lookup returns the cell of a name, or nil when no scope holds it.
func (s *scope) lookup(name string) *jsval.Value {
	for sc := s; sc != nil; sc = sc.parent {
		if cell, ok := sc.vars[name]; ok {
			return cell
		}
	}
	return nil
}

// declare adds a name to this scope and returns its cell.
func (s *scope) declare(name string) *jsval.Value {
	cell := new(jsval.Value)
	*cell = jsval.Undefined
	s.vars[name] = cell
	return cell
}

// execState holds what the generated code of one template function keeps in
// its scope: the frame variable, the position of the last call and the
// callback the function reports to.
type execState struct {
	env     *Env
	tmpl    *Template
	context *renderContext
	frame   *frame
	cb      renderCallback

	// lineno and colno follow the calls the template makes; they are the
	// position an error raised at run time is reported at.
	lineno int
	colno  int

	// parentTemplate is the template an extends tag named, which only the
	// root function of a template looks at.
	parentTemplate *Template
	// block is the block whose body is running, if any.
	block *blockFunc
}

// rootRender runs the body of the template, which is the root function of the
// generated code.
func (t *Template) rootRender(ctx *renderContext, fr *frame, cb renderCallback) {
	st := &execState{env: t.env, tmpl: t, context: ctx, frame: fr, cb: cb}
	var buf strings.Builder

	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*jserr.Err)
			if !ok {
				panic(r)
			}
			cb(jserr.Handle(e, st.lineno, st.colno), jsval.Undefined)
		}
	}()
	defer t.env.enterCall()()

	st.execChildren(t.root.Children, newScope(nil), &buf)

	if st.parentTemplate != nil {
		st.parentTemplate.rootRender(ctx, st.frame, cb)
		return
	}
	cb(nil, buf.String())
}

// call runs the body of one block.
func (bf *blockFunc) call(env *Env, ctx *renderContext, fr *frame, cb renderCallback) {
	st := &execState{
		env:     env,
		tmpl:    bf.tmpl,
		context: ctx,
		frame:   fr.Push(true),
		cb:      cb,
		block:   bf,
		lineno:  bf.node.Lineno,
		colno:   bf.node.Colno,
	}
	var buf strings.Builder

	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*jserr.Err)
			if !ok {
				panic(r)
			}
			cb(jserr.Handle(e, st.lineno, st.colno), jsval.Undefined)
		}
	}()

	st.exec(bf.node.Body, newScope(nil), &buf)
	cb(nil, buf.String())
}

// execChildren runs a sequence of statements.
//
// A statement that renders another template or a block runs the rest of the
// sequence inside its own callback, the way the generated code of the
// original nests them. The nesting is visible in the message of an error
// raised after such a statement, which travels out through the template or
// block that was rendered.
func (st *execState) execChildren(children []ast.Node, sc *scope, buf *strings.Builder) {
	for i, child := range children {
		rest := func() { st.execChildren(children[i+1:], sc, buf) }
		switch node := child.(type) {
		case *ast.Include:
			st.execInclude(node, sc, buf, rest)
			return
		case *ast.Import:
			st.execImport(node, sc, rest)
			return
		case *ast.FromImport:
			st.execFromImport(node, sc, rest)
			return
		case *ast.Block:
			st.execBlock(node, buf, rest)
			return
		case *ast.Super:
			st.execSuper(node, sc, rest)
			return
		default:
			st.exec(child, sc, buf)
		}
	}
}

// exec runs one statement.
func (st *execState) exec(n ast.Node, sc *scope, buf *strings.Builder) {
	switch node := n.(type) {
	case nil:
		return
	case *ast.List:
		if node.Kind == ast.KindOutput {
			st.execOutput(node, sc, buf)
			return
		}
		st.execChildren(node.Children, sc, buf)
	case *ast.If:
		st.execIf(node, sc, buf)
	case *ast.For:
		st.execFor(node, sc, buf)
	case *ast.Set:
		st.execSet(node, sc)
	case *ast.Switch:
		st.execSwitch(node, sc, buf)
	case *ast.Macro:
		st.execMacro(node, sc)
	case *ast.Extends:
		st.execExtends(node, sc)
	case *ast.Block, *ast.Super, *ast.Include, *ast.Import, *ast.FromImport:
		// These statements run the rest of their sequence themselves.
		st.execChildren([]ast.Node{n}, sc, buf)
	default:
		lineno, colno := n.Pos()
		jserr.Throw(jserr.Template("compile: Cannot compile node: "+n.Typename(), lineno+1, colno+1))
	}
}

// execOutput writes the values of an output node.
func (st *execState) execOutput(node *ast.List, sc *scope, buf *strings.Builder) {
	for _, child := range node.Children {
		// Template data is written as it is, it is never autoescaped.
		if lit, ok := child.(*ast.Literal); ok && lit.TemplateData {
			if jsval.ToBoolean(lit.Value) {
				buf.WriteString(jsval.ToString(lit.Value))
			}
			continue
		}
		val := st.eval(child, sc)
		if st.env.opts.ThrowOnUndefined {
			val = ensureDefined(val, node.Lineno, node.Colno)
		}
		buf.WriteString(jsval.ToString(suppressValue(val, st.env.opts.Autoescape)))
	}
}

func (st *execState) execIf(node *ast.If, sc *scope, buf *strings.Builder) {
	if jsval.ToBoolean(st.eval(node.Cond, sc)) {
		st.exec(node.Body, sc, buf)
		return
	}
	if node.Else != nil {
		st.exec(node.Else, sc, buf)
	}
}

func (st *execState) execSwitch(node *ast.Switch, sc *scope, buf *strings.Builder) {
	val := st.eval(node.Expr, sc)

	matched := -1
	for i, c := range node.Cases {
		cas := c.(*ast.Case)
		if jsval.StrictEquals(val, st.eval(cas.Cond, sc)) {
			matched = i
			break
		}
	}

	if matched >= 0 {
		for i := matched; i < len(node.Cases); i++ {
			cas := node.Cases[i].(*ast.Case)
			st.exec(cas.Body, sc, buf)
			// A case with a body breaks; an empty one falls through.
			if body, ok := cas.Body.(*ast.List); ok && len(body.Children) > 0 {
				return
			}
		}
	}
	if node.Default != nil {
		st.exec(node.Default, sc, buf)
	}
}

// execSet assigns to the targets of a set tag.
func (st *execState) execSet(node *ast.Set, sc *scope) {
	cells := make([]*jsval.Value, len(node.Targets))
	for i, target := range node.Targets {
		cells[i] = sc.lookup(symbolName(target))
	}

	var val jsval.Value
	if node.Value != nil {
		val = st.eval(node.Value, sc)
	} else {
		val = st.eval(node.Body, sc)
	}

	for _, cell := range cells {
		if cell != nil {
			*cell = val
		}
	}

	for _, target := range node.Targets {
		name := symbolName(target)
		st.frame.Set(name, val, true)
		if st.frame.topLevel {
			st.context.setVariable(name, val)
			if !strings.HasPrefix(name, "_") {
				st.context.addExport(name)
			}
		}
	}
}

// emitLoopBindings sets the loop variable of the body of a loop. The index
// and the length are values, because the asynchronous loops of the original
// can pass something else than numbers.
func (st *execState) emitLoopBindings(i, length jsval.Value) {
	one := float64(1)
	st.frame.Set("loop.index", jsval.Add(i, one), false)
	st.frame.Set("loop.index0", i, false)
	st.frame.Set("loop.revindex", jsval.Sub(length, i), false)
	st.frame.Set("loop.revindex0", jsval.Sub(jsval.Sub(length, i), one), false)
	st.frame.Set("loop.first", jsval.StrictEquals(i, float64(0)), false)
	st.frame.Set("loop.last", jsval.StrictEquals(i, jsval.Sub(length, one)), false)
	st.frame.Set("loop.length", length, false)
}

// execFor runs a for loop.
func (st *execState) execFor(node *ast.For, sc *scope, buf *strings.Builder) {
	if node.Kind != ast.LoopFor {
		st.execAsyncLoop(node, sc, buf)
		return
	}

	sc = sc.push()
	st.frame = st.frame.Push(false)

	arr := st.eval(node.Arr, sc)
	// The length is unknown when the loop does not run, and an unknown length
	// runs the else branch.
	length := -1

	if jsval.ToBoolean(arr) {
		arr = fromIterator(arr)

		if names, ok := node.Name.(*ast.List); ok {
			cells := make([]*jsval.Value, len(names.Children))
			for i, child := range names.Children {
				cells[i] = sc.declare(symbolName(child))
			}

			if items, isArray := arr.(*jsval.Array); isArray {
				length = len(items.Items)
				for i := 0; i < len(items.Items); i++ {
					for u, cell := range cells {
						v := jsval.GetProp(items.Items[i], strconv.Itoa(u))
						*cell = v
						// The original interpolates the node here, so every
						// name of the loop writes to the same frame variable.
						st.frame.Set("[object Object]", v, false)
					}
					st.emitLoopBindings(float64(i), float64(length))
					st.exec(node.Body, sc, buf)
				}
			} else {
				keys := forInKeys(arr)
				length = len(keys)
				for i, key := range keys {
					val := jsval.GetProp(arr, key)
					if len(cells) > 0 {
						*cells[0] = key
						st.frame.Set(symbolName(names.Children[0]), key, false)
					}
					if len(cells) > 1 {
						*cells[1] = val
						st.frame.Set(symbolName(names.Children[1]), val, false)
					}
					st.emitLoopBindings(float64(i), float64(length))
					st.exec(node.Body, sc, buf)
				}
			}
		} else {
			name := symbolName(node.Name)
			cell := sc.declare(name)
			length = jsval.ToInteger(jsval.GetProp(arr, "length"))
			for i := 0; i < jsval.ToInteger(jsval.GetProp(arr, "length")); i++ {
				v := jsval.GetProp(arr, strconv.Itoa(i))
				*cell = v
				st.frame.Set(name, v, false)
				st.emitLoopBindings(float64(i), float64(length))
				st.exec(node.Body, sc, buf)
			}
		}
	}

	if node.Else != nil && length <= 0 {
		st.exec(node.Else, sc, buf)
	}

	st.frame = st.frame.Pop()
}

// execAsyncLoop runs an asyncEach or asyncAll loop. Both run in order,
// because nothing a template can do here is asynchronous.
//
// The runtime of the original hands the loop body its arguments in a fixed
// shape, and the body declares one parameter per loop name followed by the
// index, the length and the callback that asks for the next step. When the
// shapes do not line up, which is what iterating an object with one name
// does, the body receives the wrong values and fails on the callback; that is
// reproduced here.
func (st *execState) execAsyncLoop(node *ast.For, sc *scope, buf *strings.Builder) {
	parallel := node.Kind == ast.LoopAsyncAll

	sc = sc.push()
	st.frame = st.frame.Push(false)

	arr := fromIterator(st.eval(node.Arr, sc))

	var names []string
	if list, ok := node.Name.(*ast.List); ok {
		for _, child := range list.Children {
			names = append(names, symbolName(child))
		}
	} else {
		names = []string{symbolName(node.Name)}
	}
	cells := make([]*jsval.Value, len(names))
	for i, name := range names {
		cells[i] = sc.declare(name)
	}

	var outputs []string
	// runBody binds the arguments of one step to the parameters of the body,
	// runs it and then calls the callback that asks for the next step.
	runBody := func(callArgs []jsval.Value) {
		for u, cell := range cells {
			val := jsval.Arg(callArgs, u)
			*cell = val
			st.frame.Set(names[u], val, false)
		}
		st.emitLoopBindings(jsval.Arg(callArgs, len(names)), jsval.Arg(callArgs, len(names)+1))

		if parallel {
			var b strings.Builder
			st.exec(node.Body, sc, &b)
			outputs = append(outputs, b.String())
		} else {
			st.exec(node.Body, sc, buf)
		}

		if next := jsval.Arg(callArgs, len(names)+2); !jsval.IsFunction(next) {
			jserr.ThrowType("next is not a function")
		}
	}

	// nextStep stands for the callback the runtime passes as the last
	// argument of a step.
	nextStep := jsval.NewFunction("next", func(jsval.Value, []jsval.Value) jsval.Value {
		return jsval.Undefined
	})

	if items, isArray := arr.(*jsval.Array); isArray {
		length := float64(len(items.Items))
		for i := 0; i < len(items.Items); i++ {
			item := items.Items[i]
			var callArgs []jsval.Value
			switch len(names) {
			case 1:
				callArgs = []jsval.Value{item}
			case 2:
				callArgs = []jsval.Value{jsval.GetProp(item, "0"), jsval.GetProp(item, "1")}
			case 3:
				callArgs = []jsval.Value{jsval.GetProp(item, "0"), jsval.GetProp(item, "1"), jsval.GetProp(item, "2")}
			default:
				// With more names than the runtime destructures, the element
				// itself is extended with the rest of the arguments.
				arrItem, ok := item.(*jsval.Array)
				if !ok {
					jserr.ThrowType("item.push is not a function")
				}
				arrItem.Push(float64(i), length, nextStep)
				runBody(arrItem.Items)
				continue
			}
			callArgs = append(callArgs, float64(i), length, nextStep)
			runBody(callArgs)
		}
	} else {
		keys := forInKeys(arr)
		length := float64(len(keys))
		for i, key := range keys {
			runBody([]jsval.Value{key, jsval.GetProp(arr, key), float64(i), length, nextStep})
		}
	}

	if parallel {
		buf.WriteString(strings.Join(outputs, ""))
	}

	if node.Else != nil {
		// The length of anything but an array is undefined, which runs the
		// else branch whether the loop ran or not.
		runElse := true
		if items, isArray := arr.(*jsval.Array); isArray {
			runElse = len(items.Items) == 0
		}
		if runElse {
			st.exec(node.Else, sc, buf)
		}
	}

	st.frame = st.frame.Pop()
}

// execMacro defines a macro.
func (st *execState) execMacro(node *ast.Macro, sc *scope) {
	fn := st.makeMacroFunc(node, nil)
	name := symbolName(node.Name)

	cell := sc.declare(name)
	*cell = fn

	if sc.parent != nil {
		st.frame.Set(name, fn, false)
		return
	}
	if !strings.HasPrefix(name, "_") {
		st.context.addExport(name)
	}
	st.context.setVariable(name, fn)
}

// makeMacroFunc builds the function a macro definition or a call block
// stands for. A call block keeps the scope it was written in, a macro starts
// with a fresh one.
func (st *execState) makeMacroFunc(node *ast.Macro, defScope *scope) *jsval.Function {
	keepFrame := defScope != nil

	var argNodes []*ast.Symbol
	var kwargPairs []*ast.Pair
	if args, ok := node.Args.(*ast.List); ok {
		for i, arg := range args.Children {
			if i == len(args.Children)-1 {
				if list, isList := arg.(*ast.List); isList && (list.Kind == ast.KindDict || list.Kind == ast.KindKeywordArgs) {
					for _, child := range list.Children {
						if pair, isPair := child.(*ast.Pair); isPair {
							kwargPairs = append(kwargPairs, pair)
						}
					}
					continue
				}
			}
			if sym, isSymbol := arg.(*ast.Symbol); isSymbol {
				argNodes = append(argNodes, sym)
			}
		}
	}

	argNames := make([]string, len(argNodes))
	for i, arg := range argNodes {
		argNames[i] = arg.Value
	}
	kwargNames := make([]string, len(kwargPairs))
	for i, pair := range kwargPairs {
		kwargNames[i] = symbolName(pair.Key)
	}

	return makeMacro(argNames, kwargNames, func(args []jsval.Value, kwargs *jsval.Object) jsval.Value {
		defer st.env.enterCall()()

		callerFrame := st.frame
		var currScope *scope
		if keepFrame {
			st.frame = st.frame.Push(true)
			currScope = defScope.push()
		} else {
			st.frame = newFrame()
			currScope = newScope(nil)
		}

		if kwargs.Has("caller") {
			st.frame.Set("caller", kwargs.Get("caller"), false)
		}

		for i, name := range argNames {
			val := jsval.Arg(args, i)
			st.frame.Set(name, val, false)
			cell := currScope.declare(name)
			*cell = val
		}

		for i, pair := range kwargPairs {
			name := kwargNames[i]
			if kwargs.Has(name) {
				st.frame.Set(name, kwargs.Get(name), false)
			} else {
				st.frame.Set(name, st.eval(pair.Value, currScope), false)
			}
		}

		var b strings.Builder
		st.exec(node.Body, currScope, &b)

		if keepFrame {
			st.frame = st.frame.Pop()
		} else {
			st.frame = callerFrame
		}
		return jsval.NewSafeString(b.String())
	})
}

// execBlock writes the output of a block.
func (st *execState) execBlock(node *ast.Block, buf *strings.Builder, cont func()) {
	// A template that extends another one leaves its top-level blocks to the
	// parent, which calls them where it wants them.
	if st.block == nil && st.parentTemplate != nil {
		cont()
		return
	}

	blk := st.context.getBlock(symbolName(node.Name))
	blk.call(st.env, st.context, st.frame, func(err *jserr.Err, res jsval.Value) {
		if err != nil {
			st.cb(err, jsval.Undefined)
			return
		}
		buf.WriteString(jsval.ToString(res))
		cont()
	})
}

// execSuper runs the block the current one overrides and keeps its output for
// the super() call that asked for it.
func (st *execState) execSuper(node *ast.Super, sc *scope, cont func()) {
	name := symbolName(node.BlockName)
	cell := sc.declare(symbolName(node.Symbol))

	blk := st.context.getSuper(name, st.tmpl.blocks[name])
	blk.call(st.env, st.context, st.frame, func(err *jserr.Err, res jsval.Value) {
		if err != nil {
			st.cb(err, jsval.Undefined)
			return
		}
		*cell = markSafe(res)
		cont()
	})
}

// execExtends names the parent template and registers its blocks.
func (st *execState) execExtends(node *ast.Extends, sc *scope) {
	tmpl, err := st.env.getTemplateValue(st.eval(node.Template, sc), true, st.tmpl.path, false)
	if err != nil {
		st.cb(err, jsval.Undefined)
		return
	}

	st.parentTemplate = tmpl
	for _, name := range tmpl.blockNames {
		st.context.addBlock(name, tmpl.blocks[name])
	}
}

// execInclude renders another template in place.
func (st *execState) execInclude(node *ast.Include, sc *scope, buf *strings.Builder, cont func()) {
	tmpl, err := st.env.getTemplateValue(st.eval(node.Template, sc), false,
		st.tmpl.path, jsval.ToBoolean(node.IgnoreMissing))
	if err != nil {
		st.cb(err, jsval.Undefined)
		return
	}

	tmpl.renderWithCallback(st.context.getVariables(), st.frame, func(rerr *jserr.Err, res jsval.Value) {
		if rerr != nil {
			st.cb(rerr, jsval.Undefined)
			return
		}
		buf.WriteString(jsval.ToString(res))
		cont()
	})
}

// execImport binds the exports of another template to a name.
func (st *execState) execImport(node *ast.Import, sc *scope, cont func()) {
	tmpl, err := st.env.getTemplateValue(st.eval(node.Template, sc), false, st.tmpl.path, false)
	if err != nil {
		st.cb(err, jsval.Undefined)
		return
	}

	st.getExportedOf(tmpl, node.WithContext, func(exported jsval.Value) {
		target := symbolName(node.Target)
		cell := sc.declare(target)
		*cell = exported

		if sc.parent != nil {
			st.frame.Set(target, exported, false)
		} else {
			st.context.setVariable(target, exported)
		}
		cont()
	})
}

// execFromImport binds some of the exports of another template.
func (st *execState) execFromImport(node *ast.FromImport, sc *scope, cont func()) {
	tmpl, err := st.env.getTemplateValue(st.eval(node.Template, sc), false, st.tmpl.path, false)
	if err != nil {
		st.cb(err, jsval.Undefined)
		return
	}

	st.getExportedOf(tmpl, node.WithContext, func(exported jsval.Value) {
		names, _ := node.Names.(*ast.List)
		if names == nil {
			cont()
			return
		}
		for _, nameNode := range names.Children {
			name := ""
			alias := ""
			if pair, ok := nameNode.(*ast.Pair); ok {
				name = symbolName(pair.Key)
				alias = symbolName(pair.Value)
			} else {
				name = symbolName(nameNode)
				alias = name
			}

			obj, isObject := exported.(*jsval.Object)
			if !isObject || !obj.Has(name) {
				st.cb(jserr.New("cannot import '%s'", name), jsval.Undefined)
				return
			}
			val := obj.Get(name)

			cell := sc.declare(alias)
			*cell = val

			if sc.parent != nil {
				st.frame.Set(alias, val, false)
			} else {
				st.context.setVariable(alias, val)
			}
		}
		cont()
	})
}

// getExportedOf collects the exports of a template, passing the current
// context along when the tag asked for it.
func (st *execState) getExportedOf(tmpl *Template, withContext jsval.Value, use func(jsval.Value)) {
	var ctx *jsval.Object
	var fr *frame
	if jsval.ToBoolean(withContext) {
		ctx = st.context.getVariables()
		fr = st.frame
	}
	tmpl.getExported(ctx, fr, func(err *jserr.Err, res jsval.Value) {
		if err != nil {
			st.cb(err, jsval.Undefined)
			return
		}
		use(res)
	})
}

// eval evaluates an expression.
func (st *execState) eval(n ast.Node, sc *scope) jsval.Value {
	switch node := n.(type) {
	case nil:
		return jsval.Undefined
	case *ast.Literal:
		return node.Value
	case *ast.Symbol:
		if cell := sc.lookup(node.Value); cell != nil {
			return *cell
		}
		return st.contextOrFrameLookup(node.Value)
	case *ast.List:
		return st.evalList(node, sc)
	case *ast.LookupVal:
		return st.evalLookup(node, sc)
	case *ast.FunCall:
		return st.evalFunCall(node, sc)
	case *ast.Filter:
		return st.evalFilter(node, sc)
	case *ast.InlineIf:
		if jsval.ToBoolean(st.eval(node.Cond, sc)) {
			return st.eval(node.Body, sc)
		}
		if node.Else == nil {
			return ""
		}
		return st.eval(node.Else, sc)
	case *ast.BinOp:
		return st.evalBinOp(node, sc)
	case *ast.UnaryOp:
		switch node.Op {
		case ast.UnaryNot:
			return !jsval.ToBoolean(st.eval(node.Target, sc))
		case ast.UnaryNeg:
			return jsval.Neg(st.eval(node.Target, sc))
		default:
			return jsval.Pos(st.eval(node.Target, sc))
		}
	case *ast.Compare:
		return st.evalCompare(node, sc)
	case *ast.Capture:
		var b strings.Builder
		st.exec(node.Body, sc, &b)
		return b.String()
	case *ast.Macro:
		// A call block is an anonymous macro.
		return st.makeMacroFunc(node, sc)
	}
	lineno, colno := n.Pos()
	jserr.Throw(jserr.Template("compile: Cannot compile node: "+n.Typename(), lineno+1, colno+1))
	return nil
}

// contextOrFrameLookup reads a name from the frame, then from the context.
func (st *execState) contextOrFrameLookup(name string) jsval.Value {
	if val := st.frame.Lookup(name); !jsval.IsUndefined(val) {
		return val
	}
	val := st.context.lookup(name)
	if jsval.IsUndefined(val) && st.env.opts.JinjaCompat {
		// The compatibility layer adds the Python spellings of the literals.
		switch name {
		case "True":
			return true
		case "False":
			return false
		case "None":
			return jsval.Null
		}
	}
	return val
}

func (st *execState) evalList(node *ast.List, sc *scope) jsval.Value {
	switch node.Kind {
	case ast.KindArray:
		items := jsval.NewArray()
		for _, child := range node.Children {
			items.Push(st.eval(child, sc))
		}
		return items
	case ast.KindDict:
		return st.evalDict(node, sc)
	case ast.KindKeywordArgs:
		return makeKeywordArgs(st.evalDict(node, sc))
	case ast.KindGroup:
		// A group compiles to a comma expression, whose value is its last
		// element.
		var val jsval.Value = jsval.Undefined
		for _, child := range node.Children {
			val = st.eval(child, sc)
		}
		return val
	}
	// A node list in an expression position has no value of its own.
	var val jsval.Value = jsval.Undefined
	for _, child := range node.Children {
		val = st.eval(child, sc)
	}
	return val
}

func (st *execState) evalDict(node *ast.List, sc *scope) *jsval.Object {
	obj := jsval.NewObject()
	for _, child := range node.Children {
		pair, ok := child.(*ast.Pair)
		if !ok {
			continue
		}
		checkDictKey(pair.Key)
		obj.Set(symbolName(pair.Key), st.eval(pair.Value, sc))
	}
	return obj
}

func (st *execState) evalLookup(node *ast.LookupVal, sc *scope) jsval.Value {
	target := st.eval(node.Target, sc)
	if slice, ok := node.Val.(*ast.Slice); ok {
		return sliceLookup(target,
			st.eval(slice.Start, sc), st.eval(slice.Stop, sc), st.eval(slice.Step, sc))
	}
	return st.memberLookup(target, st.eval(node.Val, sc))
}

// memberLookup reads a property, adding the members the Jinja compatibility
// layer provides for arrays and objects.
func (st *execState) memberLookup(obj, val jsval.Value) jsval.Value {
	if st.env.opts.JinjaCompat {
		if member, ok := jinjaMember(obj, val); ok {
			return member
		}
	}
	return jsval.GetMember(obj, val)
}

func (st *execState) evalFunCall(node *ast.FunCall, sc *scope) jsval.Value {
	// The position of a call is where an error inside it is reported.
	st.lineno, st.colno = node.Lineno, node.Colno

	callee := st.eval(node.Name, sc)
	name := nodeName(node.Name)
	args := st.evalArgs(node.Args, sc)
	return callWrap(callee, name, jsval.Undefined, args)
}

func (st *execState) evalFilter(node *ast.Filter, sc *scope) jsval.Value {
	name, ok := node.Name.(*ast.Symbol)
	if !ok {
		lineno, colno := node.Name.Pos()
		jserr.Throw(jserr.Template("assertType: invalid type: "+node.Name.Typename(), lineno+1, colno+1))
	}
	fn := st.env.getFilter(name.Value)
	return fn.Fn(jsval.Undefined, st.evalArgs(node.Args, sc))
}

// evalArgs evaluates the arguments of a call or a filter.
func (st *execState) evalArgs(n ast.Node, sc *scope) []jsval.Value {
	list, ok := n.(*ast.List)
	if !ok {
		return nil
	}
	args := make([]jsval.Value, 0, len(list.Children))
	for _, child := range list.Children {
		args = append(args, st.eval(child, sc))
	}
	return args
}

func (st *execState) evalBinOp(node *ast.BinOp, sc *scope) jsval.Value {
	switch node.Op {
	case ast.OpOr:
		left := st.eval(node.Left, sc)
		if jsval.ToBoolean(left) {
			return left
		}
		return st.eval(node.Right, sc)
	case ast.OpAnd:
		left := st.eval(node.Left, sc)
		if !jsval.ToBoolean(left) {
			return left
		}
		return st.eval(node.Right, sc)
	case ast.OpIn:
		return jsval.InOperator(st.eval(node.Left, sc), st.eval(node.Right, sc))
	case ast.OpIs:
		return st.evalIs(node, sc)
	}

	left := st.eval(node.Left, sc)
	right := st.eval(node.Right, sc)
	switch node.Op {
	case ast.OpAdd:
		return jsval.Add(left, right)
	case ast.OpConcat:
		return jsval.Concat(left, right)
	case ast.OpSub:
		return jsval.Sub(left, right)
	case ast.OpMul:
		return jsval.Mul(left, right)
	case ast.OpDiv:
		return jsval.Div(left, right)
	case ast.OpFloorDiv:
		return jsval.FloorDiv(left, right)
	case ast.OpMod:
		return jsval.Mod(left, right)
	}
	return jsval.Pow(left, right)
}

// evalIs applies a test.
func (st *execState) evalIs(node *ast.BinOp, sc *scope) jsval.Value {
	name := ""
	var argsNode ast.Node
	switch right := node.Right.(type) {
	case *ast.FunCall:
		name = symbolName(right.Name)
		argsNode = right.Args
	case *ast.Filter:
		name = symbolName(right.Name)
		argsNode = right.Args
	case *ast.Symbol:
		name = right.Value
	case *ast.Literal:
		name = jsval.ToString(right.Value)
	default:
		name = "undefined"
	}

	fn := st.env.getTest(name)
	args := []jsval.Value{st.eval(node.Left, sc)}
	args = append(args, st.evalArgs(argsNode, sc)...)
	return jsval.StrictEquals(fn.Fn(jsval.Undefined, args), true)
}

func (st *execState) evalCompare(node *ast.Compare, sc *scope) jsval.Value {
	var res jsval.Value = st.eval(node.Expr, sc)
	for _, opNode := range node.Ops {
		op := opNode.(*ast.CompareOperand)
		right := st.eval(op.Expr, sc)
		switch op.Type {
		case "==":
			res = jsval.LooseEquals(res, right)
		case "===":
			res = jsval.StrictEquals(res, right)
		case "!=":
			res = !jsval.LooseEquals(res, right)
		case "!==":
			res = !jsval.StrictEquals(res, right)
		case "<":
			res = jsval.LessThan(res, right)
		case ">":
			res = jsval.GreaterThan(res, right)
		case "<=":
			res = jsval.LessOrEqual(res, right)
		case ">=":
			res = jsval.GreaterOrEqual(res, right)
		}
	}
	return res
}

// nodeName describes an expression in the message of a failed call.
func nodeName(n ast.Node) string {
	switch node := n.(type) {
	case *ast.Symbol:
		return node.Value
	case *ast.FunCall:
		return "the return value of (" + nodeName(node.Name) + ")"
	case *ast.LookupVal:
		return nodeName(node.Target) + "[\"" + nodeName(node.Val) + "\"]"
	case *ast.Literal:
		return toStringMethod(node.Value)
	}
	return "--expression--"
}
