package jinja

import (
	"strings"
)

type evalContext struct {
	autoescape bool
	volatile   bool
}

type buffer struct{ chunks []Value }

func (b *buffer) add(v Value) { b.chunks = append(b.chunks, v) }

type context struct {
	env         *Environment
	parent      *Dict
	vars        *Dict
	name        string
	blocks      map[string][]*blockFunc
	exported    []string
	evalCtx     *evalContext
	globalsKeys map[string]bool
	tmpl        *Template
}

func newContext(env *Environment, tmpl *Template, name string, blocks map[string]*blockFunc,
	vars *Dict, shared bool, globals *Dict, locals *Dict) *context {
	if vars == nil {
		vars = NewDict()
	}
	var parent *Dict
	if shared {
		parent = vars
	} else {
		parent = NewDict()
		if globals != nil {
			for i, k := range globals.keys {
				_ = parent.Set(k, globals.values[i])
			}
		}
		for i, k := range vars.keys {
			_ = parent.Set(k, vars.values[i])
		}
	}
	if locals != nil && locals.Len() > 0 {
		if shared {
			parent = parent.copy()
		}
		for i, k := range locals.keys {
			if locals.values[i] != nil {
				_ = parent.Set(k, locals.values[i])
			}
		}
	}
	gk := map[string]bool{}
	if globals != nil {
		for _, k := range globals.keys {
			if s, ok := asString(k); ok {
				gk[s] = true
			}
		}
	}
	ctx := &context{env: env, parent: parent, vars: NewDict(), name: name,
		blocks: map[string][]*blockFunc{}, evalCtx: env.newEvalContext(name),
		globalsKeys: gk, tmpl: tmpl}
	for k, v := range blocks {
		ctx.blocks[k] = []*blockFunc{v}
	}
	return ctx
}

func (c *context) resolveOrMissing(key string) (Value, bool) {
	if v, ok := c.vars.getStr(key); ok {
		return v, true
	}
	if v, ok := c.parent.getStr(key); ok {
		return v, true
	}
	return nil, false
}

func (c *context) resolve(key string) Value {
	if v, ok := c.resolveOrMissing(key); ok {
		return v
	}
	return c.env.undefined("", false, nil, false, Str(key), true)
}

func (c *context) getAll() *Dict {
	if c.vars.Len() == 0 {
		return c.parent
	}
	if c.parent.Len() == 0 {
		return c.vars
	}
	d := c.parent.copy()
	for i, k := range c.vars.keys {
		_ = d.Set(k, c.vars.values[i])
	}
	return d
}

func (c *context) setVar(name string, v Value) {
	c.vars.setStr(name, v)
}

func (c *context) addExported(name string) {
	for _, e := range c.exported {
		if e == name {
			return
		}
	}
	c.exported = append(c.exported, name)
}

func (c *context) discardExported(name string) {
	for i, e := range c.exported {
		if e == name {
			c.exported = append(c.exported[:i], c.exported[i+1:]...)
			return
		}
	}
}

func (c *context) getExported() *Dict {
	d := NewDict()
	for _, name := range c.exported {
		if v, ok := c.vars.getStr(name); ok {
			d.setStr(name, v)
		}
	}
	return d
}

// derived creates an independent context with extra locals, as Context.derived.
func (c *context) derived(locals *Dict) *context {
	ctx := newContext(c.env, c.tmpl, c.name, nil, c.getAll(), true, nil, locals)
	ctx.evalCtx = c.evalCtx
	for k, v := range c.blocks {
		ctx.blocks[k] = append([]*blockFunc{}, v...)
	}
	return ctx
}

func (c *context) super(name string, current *blockFunc) Value {
	stack, ok := c.blocks[name]
	if ok {
		for i, b := range stack {
			if b == current && i+1 < len(stack) {
				return &blockRefVal{name: name, ctx: c, stack: stack, depth: i + 1}
			}
		}
	}
	return c.env.undefined("there is no parent block called "+reprStr(name)+".", true, nil, false, Str("super"), true)
}

type blockFunc struct {
	name     string
	body     []node
	scoped   bool
	required bool
	tmpl     *Template
}

func (b *blockFunc) render(ctx *context) (string, error) {
	st := &state{env: ctx.env, ctx: ctx, tmpl: b.tmpl}
	buf := &buffer{}
	if err := st.runBlock(b, buf); err != nil {
		return "", err
	}
	out, err := ctx.env.concatValues(buf.chunks)
	if err != nil {
		return "", err
	}
	s, err := ToString(out)
	if err != nil {
		return "", err
	}
	return s, nil
}

type frame struct {
	parent             *frame
	syms               *symbols
	slots              map[string]Value
	out                *buffer
	toplevel           bool
	rootlevel          bool
	loopFrame          bool
	blockFrame         bool
	requireOutputCheck bool
	blockName          string
	loopVars           *Dict
	blockVars          *Dict
	ctxRef             *context
}

func newFrame(parent *frame, syms *symbols) *frame {
	f := &frame{parent: parent, syms: syms, slots: map[string]Value{}}
	if parent != nil {
		f.out = parent.out
		f.requireOutputCheck = parent.requireOutputCheck
		f.blockName = parent.blockName
		f.loopVars = parent.loopVars
		f.blockVars = parent.blockVars
		f.loopFrame = false
		f.blockFrame = false
		f.ctxRef = parent.ctxRef
	}
	return f
}

func (f *frame) inner() *frame {
	return newFrame(f, newSymbols(f.syms, 0, false))
}

func (f *frame) innerIsolated() *frame {
	return newFrame(f, newSymbols(nil, f.syms.level+1, true))
}

func (f *frame) lookupIdent(ident string) (Value, bool) {
	for fr := f; fr != nil; fr = fr.parent {
		if v, ok := fr.slots[ident]; ok {
			return v, true
		}
	}
	return nil, false
}

func (f *frame) setIdent(ident string, v Value) {
	for fr := f; fr != nil; fr = fr.parent {
		if _, ok := fr.slots[ident]; ok {
			fr.slots[ident] = v
			return
		}
	}
	f.slots[ident] = v
}

// control signals
type signal struct{ kind string }

func (s *signal) Error() string { return s.kind }

var (
	sigBreak    = &signal{"break"}
	sigContinue = &signal{"continue"}
)

type state struct {
	env            *Environment
	ctx            *context
	tmpl           *Template
	parentTemplate *Template
	haveExtends    bool
}

// enterFrame applies the frame's load instructions.
func (st *state) enterFrame(fr *frame) error {
	for ident, load := range fr.syms.loads {
		switch load.action {
		case varLoadParameter:
			if _, ok := fr.slots[ident]; !ok {
				fr.slots[ident] = nil
			}
		case varLoadResolve:
			ctx := st.ctx
			if fr.ctxRef != nil {
				ctx = fr.ctxRef
			}
			if v, ok := ctx.resolveOrMissing(load.param); ok {
				fr.slots[ident] = v
			} else {
				fr.slots[ident] = nil
			}
		case varLoadAlias:
			if fr.parent != nil {
				if v, ok := fr.parent.lookupIdent(load.param); ok {
					fr.slots[ident] = v
				} else {
					fr.slots[ident] = nil
				}
			} else {
				fr.slots[ident] = nil
			}
		case varLoadUndefined:
			fr.slots[ident] = nil
		}
	}
	return nil
}

func (st *state) dumpLocalContext(fr *frame) *Dict {
	d := NewDict()
	for _, entry := range fr.syms.dumpStores() {
		if v, ok := fr.lookupIdent(entry.Ident); ok && v != nil {
			d.setStr(entry.Name, v)
		}
	}
	return d
}

func (st *state) contextRef(fr *frame) *context {
	if fr.ctxRef != nil {
		return fr.ctxRef
	}
	return st.ctx
}

func (st *state) deriveContext(fr *frame) *context {
	return st.contextRef(fr).derived(st.dumpLocalContext(fr))
}

// execNodes runs a list of statements.
func (st *state) execNodes(fr *frame, nodes []node) error {
	for _, n := range nodes {
		if err := st.execNode(fr, n); err != nil {
			return err
		}
	}
	return nil
}

func (st *state) execNode(fr *frame, n node) error {
	switch t := n.(type) {
	case *nOutput:
		return st.execOutput(fr, t)
	case *nExtends:
		return st.execExtends(fr, t)
	case *nFor:
		return st.execFor(fr, t)
	case *nIf:
		return st.execIf(fr, t)
	case *nMacro:
		return st.execMacro(fr, t)
	case *nCallBlock:
		return st.execCallBlock(fr, t)
	case *nFilterBlock:
		return st.execFilterBlock(fr, t)
	case *nWith:
		return st.execWith(fr, t)
	case *nBlock:
		return st.execBlockStmt(fr, t)
	case *nInclude:
		return st.execInclude(fr, t)
	case *nImport:
		return st.execImport(fr, t)
	case *nFromImport:
		return st.execFromImport(fr, t)
	case *nExprStmt:
		_, err := st.eval(fr, t.node)
		return err
	case *nAssign:
		return st.execAssign(fr, t)
	case *nAssignBlock:
		return st.execAssignBlock(fr, t)
	case *nScope:
		scopeFrame := fr.inner()
		scopeFrame.syms.analyzeNode(t, "")
		if err := st.enterFrame(scopeFrame); err != nil {
			return err
		}
		return st.execNodes(scopeFrame, t.body)
	case *nOverlayScope:
		return st.execOverlayScope(fr, t)
	case *nScopedEvalCtxModifier:
		return st.execScopedEvalCtx(fr, t)
	case *nBreak:
		return sigBreak
	case *nContinue:
		return sigContinue
	}
	return runtimeErrorf("unknown statement")
}

func (st *state) write(fr *frame, v Value) {
	fr.out.add(v)
}

func (st *state) execOutput(fr *frame, n *nOutput) error {
	if fr.requireOutputCheck && st.parentTemplate != nil {
		return nil
	}
	for _, child := range n.nodes {
		if td, ok := child.(*nTemplateData); ok {
			if st.env.native {
				st.write(fr, Str(td.data))
			} else if st.ctx.evalCtx.autoescape {
				st.write(fr, Markup(td.data))
			} else {
				st.write(fr, Str(td.data))
			}
			continue
		}
		v, err := st.eval(fr, child)
		if err != nil {
			return err
		}
		var out Value
		if c, ok := child.(*nConst); ok && st.env.finalize != nil && !st.env.native {
			// The code generator finalizes constants at compile time, where
			// escaping happens before finalize rather than after it.
			out, err = st.env.finalizeConstOutput(c.value, st.ctx.evalCtx.autoescape)
		} else {
			out, err = st.env.finalizeOutput(v, st.ctx.evalCtx.autoescape)
		}
		if err != nil {
			return err
		}
		st.write(fr, out)
	}
	return nil
}

func (st *state) execExtends(fr *frame, n *nExtends) error {
	if st.parentTemplate != nil {
		return runtimeErrorf("extended multiple times")
	}
	v, err := st.eval(fr, n.template)
	if err != nil {
		return err
	}
	parent, err := st.env.getTemplateValue(v, st.tmpl.name, nil)
	if err != nil {
		return err
	}
	for name, block := range parent.blocks {
		st.ctx.blocks[name] = append(st.ctx.blocks[name], block)
	}
	st.parentTemplate = parent
	return nil
}

func (st *state) execIf(fr *frame, n *nIf) error {
	test, err := st.eval(fr, n.test)
	if err != nil {
		return err
	}
	ok, err := Truthy(test)
	if err != nil {
		return err
	}
	if ok {
		return st.execNodes(fr, n.body)
	}
	for _, elif := range n.elifs {
		test, err := st.eval(fr, elif.test)
		if err != nil {
			return err
		}
		ok, err := Truthy(test)
		if err != nil {
			return err
		}
		if ok {
			return st.execNodes(fr, elif.body)
		}
	}
	return st.execNodes(fr, n.elseBody)
}

func (st *state) execWith(fr *frame, n *nWith) error {
	withFrame := fr.inner()
	withFrame.syms.analyzeNode(n, "")
	if err := st.enterFrame(withFrame); err != nil {
		return err
	}
	for i, target := range n.targets {
		v, err := st.eval(fr, n.values[i])
		if err != nil {
			return err
		}
		if err := st.assign(withFrame, target, v); err != nil {
			return err
		}
	}
	return st.execNodes(withFrame, n.body)
}

func (st *state) execScopedEvalCtx(fr *frame, n *nScopedEvalCtxModifier) error {
	saved := *st.ctx.evalCtx
	for _, opt := range n.options {
		v, err := st.eval(fr, opt.value)
		if err != nil {
			return err
		}
		if opt.key == "autoescape" {
			b, err := Truthy(v)
			if err != nil {
				return err
			}
			st.ctx.evalCtx.autoescape = b
		}
	}
	err := st.execNodes(fr, n.body)
	*st.ctx.evalCtx = saved
	return err
}

func (st *state) execOverlayScope(fr *frame, n *nOverlayScope) error {
	ctxVal, err := st.eval(fr, n.ctx)
	if err != nil {
		return err
	}
	ctx := st.deriveContext(fr)
	if d, ok := ctxVal.(*Dict); ok {
		ctx.vars = d
	}
	scopeFrame := fr.innerIsolated()
	scopeFrame.ctxRef = ctx
	scopeFrame.syms.analyzeNode(n, "")
	saved := st.ctx
	st.ctx = ctx
	defer func() { st.ctx = saved }()
	if err := st.enterFrame(scopeFrame); err != nil {
		return err
	}
	return st.execNodes(scopeFrame, n.body)
}

func (st *state) execAssign(fr *frame, n *nAssign) error {
	// ``a.b = c`` is only valid for namespace objects.
	seen := map[string]bool{}
	var checkErr error
	walk(n.target, func(c node) bool {
		ref, ok := c.(*nNSRef)
		if !ok || seen[ref.name] || checkErr != nil {
			return true
		}
		seen[ref.name] = true
		ident, found := fr.syms.findRef(ref.name)
		var v Value
		if found {
			v, _ = fr.lookupIdent(ident)
		}
		if _, isNS := v.(*nsVal); !isNS {
			checkErr = runtimeErrorf("cannot assign attribute on non-namespace object")
		}
		return true
	})
	if checkErr != nil {
		return checkErr
	}
	v, err := st.eval(fr, n.value)
	if err != nil {
		return err
	}
	return st.assign(fr, n.target, v)
}

func (st *state) execAssignBlock(fr *frame, n *nAssignBlock) error {
	blockFrame := fr.inner()
	blockFrame.requireOutputCheck = false
	blockFrame.syms.analyzeNode(n, "")
	if err := st.enterFrame(blockFrame); err != nil {
		return err
	}
	buf := &buffer{}
	blockFrame.out = buf
	if err := st.execNodes(blockFrame, n.body); err != nil {
		return err
	}
	var value Value
	var err error
	if n.filter != nil {
		value, err = st.applyFilterToBuffer(blockFrame, n.filter, buf)
		if err != nil {
			return err
		}
	} else {
		value, err = st.env.concatValues(buf.chunks)
		if err != nil {
			return err
		}
	}
	if st.ctx.evalCtx.autoescape {
		s, err := ToString(value)
		if err != nil {
			return err
		}
		value = Markup(s)
	}
	return st.assign(fr, n.target, value)
}

func (st *state) bufferContents(fr *frame, buf *buffer, forceUnescaped bool) (Value, error) {
	v, err := st.env.concatValues(buf.chunks)
	if err != nil {
		return nil, err
	}
	if !forceUnescaped && st.ctx.evalCtx.autoescape {
		s, err := ToString(v)
		if err != nil {
			return nil, err
		}
		return Markup(s), nil
	}
	return v, nil
}

func (st *state) execFilterBlock(fr *frame, n *nFilterBlock) error {
	filterFrame := fr.inner()
	filterFrame.syms.analyzeNode(n, "")
	if err := st.enterFrame(filterFrame); err != nil {
		return err
	}
	buf := &buffer{}
	filterFrame.out = buf
	if err := st.execNodes(filterFrame, n.body); err != nil {
		return err
	}
	v, err := st.applyFilterToBuffer(filterFrame, n.filter, buf)
	if err != nil {
		return err
	}
	st.write(fr, v)
	return nil
}

// applyFilterToBuffer applies a filter whose input is the buffered body.
func (st *state) applyFilterToBuffer(fr *frame, f *nFilter, buf *buffer) (Value, error) {
	input, err := st.env.concatValues(buf.chunks)
	if err != nil {
		return nil, err
	}
	if st.ctx.evalCtx.autoescape {
		s, err := ToString(input)
		if err != nil {
			return nil, err
		}
		input = Markup(s)
	}
	return st.callFilterNode(fr, f, input)
}

func (st *state) execBlockStmt(fr *frame, n *nBlock) error {
	if fr.toplevel {
		if st.parentTemplate != nil {
			return nil
		}
	}
	ctx := st.contextRef(fr)
	if n.scoped {
		ctx = st.deriveContext(fr)
	}
	stack, ok := st.ctx.blocks[n.name]
	if !ok || len(stack) == 0 {
		return runtimeErrorf("block %s not found", reprStr(n.name))
	}
	if n.required && len(stack) <= 1 {
		return runtimeErrorf("Required block %s not found", reprStr(n.name))
	}
	sub := &state{env: st.env, ctx: ctx, tmpl: stack[0].tmpl}
	return sub.runBlock(stack[0], fr.out)
}

// runBlock executes a block function with its own frame.
func (st *state) runBlock(b *blockFunc, out *buffer) error {
	blockFrame := newFrame(nil, newSymbols(nil, 0, false))
	blockFrame.out = out
	blockFrame.blockFrame = true
	blockFrame.blockName = b.name
	blockFrame.blockVars = NewDict()
	undeclared := findUndeclared(b.body, []string{"self", "super"})
	if undeclared["self"] {
		ident := blockFrame.syms.declareParameter("self")
		blockFrame.slots[ident] = &selfRefVal{ctx: st.ctx}
	}
	if undeclared["super"] {
		ident := blockFrame.syms.declareParameter("super")
		blockFrame.slots[ident] = st.ctx.super(b.name, b)
	}
	blockFrame.syms.analyzeNode(&nBlock{base: b.bodyBase(), name: b.name, body: b.body}, "")
	if err := st.enterFrame(blockFrame); err != nil {
		return err
	}
	return st.execNodes(blockFrame, b.body)
}

func (b *blockFunc) bodyBase() base {
	if len(b.body) > 0 {
		return base{line: b.body[0].lineno()}
	}
	return base{line: 1}
}

func (st *state) execFor(fr *frame, n *nFor) error {
	loopFrame := fr.inner()
	loopFrame.loopFrame = true
	testFrame := fr.inner()
	elseFrame := fr.inner()

	extendedLoop := n.recursive || findUndeclared(n.body, []string{"loop"})["loop"]
	if !extendedLoop {
		for _, b := range findBlocks(n.body) {
			if b.scoped {
				extendedLoop = true
				break
			}
		}
	}
	if extendedLoop {
		loopFrame.syms.declareParameter("loop")
	}
	loopFrame.syms.analyzeNode(n, "body")
	if len(n.elseBody) > 0 {
		elseFrame.syms.analyzeNode(n, "else")
	}

	iterVal, err := st.eval(fr, n.iter)
	if err != nil {
		return err
	}
	items, err := iterate(iterVal)
	if err != nil {
		return err
	}
	if n.test != nil {
		testFrame.syms.analyzeNode(n, "test")
		if err := st.enterFrame(testFrame); err != nil {
			return err
		}
		filtered := make([]Value, 0, len(items))
		for _, item := range items {
			if err := st.assign(testFrame, n.target, item); err != nil {
				return err
			}
			tv, err := st.eval(testFrame, n.test)
			if err != nil {
				return err
			}
			ok, err := Truthy(tv)
			if err != nil {
				return err
			}
			if ok {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	var runLoop func(items []Value, depth int) (Value, error)
	runLoop = func(items []Value, depth int) (Value, error) {
		var buf *buffer
		if n.recursive {
			buf = &buffer{}
		}
		loop := &loopVal{items: items, index0: -1, depth0: depth, undefKind: st.env.undefinedKind}
		if n.recursive {
			loop.recurse = func(iterable Value, d int) (Value, error) {
				inner, err := iterate(iterable)
				if err != nil {
					return nil, err
				}
				return runLoop(inner, d)
			}
		}
		iterated := false
		for i, item := range items {
			iterated = true
			loop.index0 = i
			iterFrame := fr.inner()
			iterFrame.loopFrame = true
			iterFrame.syms = loopFrame.syms
			iterFrame.loopVars = NewDict()
			if buf != nil {
				iterFrame.out = buf
			}
			if extendedLoop {
				iterFrame.slots[loopFrame.syms.ref("loop")] = loop
			}
			if err := st.enterFrame(iterFrame); err != nil {
				return nil, err
			}
			if err := st.assign(iterFrame, n.target, item); err != nil {
				return nil, err
			}
			if err := st.execNodes(iterFrame, n.body); err != nil {
				if err == sigBreak {
					break
				}
				if err == sigContinue {
					continue
				}
				return nil, err
			}
		}
		if !iterated && len(n.elseBody) > 0 {
			if buf != nil {
				elseFrame.out = buf
			}
			if err := st.enterFrame(elseFrame); err != nil {
				return nil, err
			}
			if err := st.execNodes(elseFrame, n.elseBody); err != nil {
				return nil, err
			}
		}
		if buf != nil {
			return st.bufferContents(fr, buf, false)
		}
		return nil, nil
	}

	out, err := runLoop(items, 0)
	if err != nil {
		return err
	}
	if n.recursive {
		st.write(fr, out)
	}
	return nil
}

func (st *state) execMacro(fr *frame, n *nMacro) error {
	m, err := st.makeMacro(fr, n.args, n.defaults, n.body, n.name, false)
	if err != nil {
		return err
	}
	if fr.toplevel {
		if !strings.HasPrefix(n.name, "_") {
			st.ctx.addExported(n.name)
		}
		st.ctx.setVar(n.name, m)
	}
	fr.setIdent(fr.syms.ref(n.name), m)
	return nil
}

// makeMacro builds the macro object, mirroring macro_body/macro_def.
func (st *state) makeMacro(fr *frame, argNodes []*nName, defaults []node, body []node, name string, isCallBlock bool) (*macroVal, error) {
	var argNames []string
	skipSpecial := map[string]bool{}
	explicitCaller := -1
	for i, a := range argNodes {
		if a.name == "caller" {
			explicitCaller = i
		}
		if a.name == "kwargs" || a.name == "varargs" {
			skipSpecial[a.name] = true
		}
		argNames = append(argNames, a.name)
		_ = i
	}
	undeclared := findUndeclared(body, []string{"caller", "kwargs", "varargs"})
	m := &macroVal{name: name, autoescape: st.ctx.evalCtx.autoescape}
	extraArgs := []string{}
	if undeclared["caller"] {
		if explicitCaller < 0 {
			extraArgs = append(extraArgs, "caller")
		}
		m.caller = true
	}
	if undeclared["kwargs"] && !skipSpecial["kwargs"] {
		extraArgs = append(extraArgs, "kwargs")
		m.catchKwargs = true
	}
	if undeclared["varargs"] && !skipSpecial["varargs"] {
		extraArgs = append(extraArgs, "varargs")
		m.catchVarargs = true
	}
	m.arguments = argNames
	m.explicitCaller = explicitCaller >= 0

	allArgs := append(append([]string{}, argNames...), extraArgs...)
	defFrame := fr
	m.invoke = func(args []Value) (Value, error) {
		callFrame := newFrame(defFrame, newSymbols(defFrame.syms, 0, false))
		callFrame.requireOutputCheck = false
		for i, name := range allArgs {
			ident := callFrame.syms.declareParameter(name)
			if i < len(args) {
				callFrame.slots[ident] = args[i]
			} else {
				callFrame.slots[ident] = nil
			}
		}
		callFrame.syms.analyzeNode(&nMacro{base: base{line: 1}, args: argNodes, defaults: defaults, body: body}, "")
		buf := &buffer{}
		callFrame.out = buf
		if err := st.enterFrame(callFrame); err != nil {
			return nil, err
		}
		for i, a := range argNodes {
			ident := callFrame.syms.ref(a.name)
			if v, ok := callFrame.lookupIdent(ident); ok && v != nil {
				continue
			}
			defIdx := i - len(argNodes) + len(defaults)
			if defIdx >= 0 && defIdx < len(defaults) {
				dv, err := st.eval(callFrame, defaults[defIdx])
				if err != nil {
					return nil, err
				}
				callFrame.setIdent(ident, dv)
			} else {
				callFrame.setIdent(ident, st.env.undefined(
					"parameter "+reprStr(a.name)+" was not provided", true, nil, false, Str(a.name), true))
			}
		}
		if err := st.execNodes(callFrame, body); err != nil {
			return nil, err
		}
		return st.bufferContents(callFrame, buf, true)
	}
	return m, nil
}

func (st *state) execCallBlock(fr *frame, n *nCallBlock) error {
	caller, err := st.makeMacro(fr, n.args, n.defaults, n.body, "", true)
	if err != nil {
		return err
	}
	v, err := st.evalCall(fr, n.call, caller)
	if err != nil {
		return err
	}
	st.write(fr, v)
	return nil
}

func (st *state) execInclude(fr *frame, n *nInclude) error {
	v, err := st.eval(fr, n.template)
	if err != nil {
		return err
	}
	tmpl, err := st.env.getOrSelectTemplateValue(v, st.tmpl.name, nil, n.template)
	if err != nil {
		if n.ignoreMissing && isTemplateNotFound(err) {
			return nil
		}
		return err
	}
	if n.withContext {
		ctx := newContext(st.env, tmpl, tmpl.name, tmpl.blocks, st.ctx.getAll(), true,
			tmpl.globals, st.dumpLocalContext(fr))
		chunks, err := tmpl.renderChunks(ctx)
		if err != nil {
			return err
		}
		for _, c := range chunks {
			st.write(fr, c)
		}
		return nil
	}
	mod, err := tmpl.defaultModule(st.ctx)
	if err != nil {
		return err
	}
	for _, c := range mod.chunks {
		st.write(fr, c)
	}
	return nil
}

func isTemplateNotFound(err error) bool {
	e, ok := err.(*Error)
	return ok && (e.Class == "TemplateNotFound" || e.Class == "TemplatesNotFound")
}

func (st *state) importedModule(fr *frame, tmplNode node, withContext bool) (*Module, error) {
	v, err := st.eval(fr, tmplNode)
	if err != nil {
		return nil, err
	}
	tmpl, err := st.env.getTemplateValue(v, st.tmpl.name, nil)
	if err != nil {
		return nil, err
	}
	if withContext {
		ctx := newContext(st.env, tmpl, tmpl.name, tmpl.blocks, st.ctx.getAll(), true,
			tmpl.globals, st.dumpLocalContext(fr))
		return tmpl.makeModuleFromContext(ctx)
	}
	return tmpl.defaultModule(st.ctx)
}

func (st *state) execImport(fr *frame, n *nImport) error {
	mod, err := st.importedModule(fr, n.template, n.withContext)
	if err != nil {
		return err
	}
	fr.setIdent(fr.syms.ref(n.target), mod.Value())
	if fr.toplevel {
		st.ctx.setVar(n.target, mod.Value())
		if !strings.HasPrefix(n.target, "_") {
			st.ctx.discardExported(n.target)
		}
	}
	return nil
}

func (st *state) execFromImport(fr *frame, n *nFromImport) error {
	mod, err := st.importedModule(fr, n.template, n.withContext)
	if err != nil {
		return err
	}
	for _, name := range n.names {
		v, ok := mod.Get(name.name)
		if !ok {
			position := "line " + itoa(n.lineno())
			if st.tmpl.name != "" {
				position += " in " + reprStr(st.tmpl.name)
			}
			modName := "None"
			if mod.name != "" {
				modName = reprStr(mod.name)
			}
			v = st.env.undefined("the template "+modName+" (imported on "+position+
				") does not export the requested name "+reprStr(name.name), true, nil, false, Str(name.name), true)
		}
		fr.setIdent(fr.syms.ref(name.alias), v)
		if fr.toplevel {
			st.ctx.setVar(name.alias, v)
			if !strings.HasPrefix(name.alias, "_") {
				st.ctx.discardExported(name.alias)
			}
		}
	}
	return nil
}

// assign stores a value into an assignment target.
func (st *state) assign(fr *frame, target node, value Value) error {
	switch t := target.(type) {
	case *nName:
		ident, ok := fr.syms.findRef(t.name)
		if !ok {
			ident = fr.syms.defineRef(t.name, nil)
			fr.slots[ident] = value
		} else {
			fr.setIdent(ident, value)
		}
		switch {
		case fr.loopFrame:
			if fr.loopVars != nil {
				fr.loopVars.setStr(t.name, value)
			}
		case fr.blockFrame:
			if fr.blockVars != nil {
				fr.blockVars.setStr(t.name, value)
			}
		case fr.toplevel:
			st.ctx.setVar(t.name, value)
			if !strings.HasPrefix(t.name, "_") {
				st.ctx.addExported(t.name)
			}
		}
		return nil
	case *nNSRef:
		ident, ok := fr.syms.findRef(t.name)
		if !ok {
			return runtimeErrorf("cannot assign attribute on non-namespace object")
		}
		v, _ := fr.lookupIdent(ident)
		ns, isNS := v.(*nsVal)
		if !isNS {
			return runtimeErrorf("cannot assign attribute on non-namespace object")
		}
		ns.attrs.setStr(t.attr, value)
		return nil
	case *nTuple:
		items, err := unpackValue(value, len(t.items))
		if err != nil {
			return err
		}
		for i, item := range t.items {
			if err := st.assign(fr, item, items[i]); err != nil {
				return err
			}
		}
		return nil
	}
	return runtimeErrorf("invalid assignment target")
}

func unpackValue(v Value, want int) ([]Value, error) {
	if !isIterable(v) {
		if u, ok := v.(*undefinedVal); ok {
			return nil, u.fail()
		}
		return nil, typeErrorf("cannot unpack non-iterable %s object", TypeName(v))
	}
	items, err := iterate(v)
	if err != nil {
		return nil, err
	}
	if len(items) > want {
		return nil, valueErrorf("too many values to unpack (expected %d)", want)
	}
	if len(items) < want {
		return nil, valueErrorf("not enough values to unpack (expected %d, got %d)", want, len(items))
	}
	return items, nil
}
