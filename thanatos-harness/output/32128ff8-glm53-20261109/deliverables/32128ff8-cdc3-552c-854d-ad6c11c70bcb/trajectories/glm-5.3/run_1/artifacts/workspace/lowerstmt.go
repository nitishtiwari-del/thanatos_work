package jinja

import (
	"sort"
	"strings"
)

// track registers a frame so its slots can be collected for the
// function it belongs to.
func (l *lowerer) track(f *frame) *frame {
	if f.parent != nil {
		l.children[f.parent] = append(l.children[f.parent], f)
	}
	return f
}

func (l *lowerer) innerOf(f *frame) *frame { return l.track(f.inner()) }
func (l *lowerer) isolatedOf(f *frame) *frame {
	return l.track(f.innerIsolated())
}
func (l *lowerer) softOf(f *frame) *frame { return l.track(f.soft()) }
func (l *lowerer) rootFrameAt(level int) *frame {
	return l.track(newFrame(nil, level))
}

// compileTemplate lowers a parsed template.
func compileTemplate(env *Environment, node *TemplateNode, name, source string) (*templateCode, *Error) {
	l := newLowerer(env, name, source)
	l.compileRoot(node)
	if l.failErr != nil {
		return nil, l.failErr
	}
	return l.compiled, nil
}

// slotsOf collects the slot keys of a function: its own frames plus
// every inline child frame, stopping at function boundaries.
func (l *lowerer) slotsOf(frames ...*frame) map[string]Value {
	slots := map[string]Value{}
	var walk func(f *frame)
	walk = func(f *frame) {
		for _, r := range f.symbols.refs {
			slots[r.key] = missingV
		}
		for k := range f.symbols.loads {
			slots[k] = missingV
		}
		for _, child := range l.children[f] {
			if child.funcBoundary {
				continue
			}
			walk(child)
		}
	}
	for _, f := range frames {
		walk(f)
	}
	return slots
}

// compileRoot mirrors CodeGenerator.visit_Template.
func (l *lowerer) compileRoot(node *TemplateNode) {
	haveExtends := findNode(node, func(n Node) bool { _, ok := n.(*Extends); return ok }) != nil

	for _, b := range findAll(node, func(n Node) bool { _, ok := n.(*Block); return ok }) {
		block := b.(*Block)
		if _, ok := l.blocks[block.name]; ok {
			l.fail("block "+quoteStr(block.name)+" defined twice", block.lineno)
			return
		}
		l.blocks[block.name] = block
	}

	l.compiled = &templateCode{env: l.env, name: l.name, blocks: map[string]*compiledFunc{}}
	rootFrame := l.rootFrameAt(0)
	l.rootFrame = rootFrame

	cf := &compiledFunc{level: 0}
	var pre []execFn

	if haveExtends {
		l.parentTemplateRef = l.funcSlot(rootFrame, "parent_template")
		ref := l.parentTemplateRef
		pre = append(pre, func(fr *frameInst, out *[]Value) *Error {
			fr.slots[ref.key] = noneV
			return nil
		})
	}

	if _, ok := findUndeclared(node.body, []string{"self"})["self"]; ok {
		selfRef := rootFrame.symbols.declareParameter("self")
		pre = append(pre, func(fr *frameInst, out *[]Value) *Error {
			fr.slots[selfRef.key] = &templateRefT{ctx: fr.ctx}
			return nil
		})
	}

	rootFrame.symbols.analyzeNode(node, "body")
	rootFrame.toplevel = true
	rootFrame.rootlevel = true
	rootFrame.requireOutputCheck = haveExtends && !l.hasKnownExtends

	pre = append(pre, l.enterFrame(rootFrame)...)

	body := l.blockvisit(node.body, rootFrame, nil, rootFrame)
	if l.failErr != nil {
		return
	}

	if haveExtends {
		body = append(body, func(fr *frameInst, out *[]Value) *Error {
			pt := fr.slots[l.parentTemplateRef.key]
			if pt == nil || pt == noneV || pt == missingV {
				return nil
			}
			parent, ok := pt.(*Template)
			if !ok {
				return nil
			}
			items, err := parent.code.root.run(fr.ctx, nil)
			if err != nil {
				return err
			}
			*out = append(*out, items...)
			return nil
		})
	}

	cf.slots = l.slotsOf(rootFrame)
	cf.pre = pre
	cf.body = body
	l.compiled.root = cf

	for _, blockName := range sortedBlockNames(l.blocks) {
		l.compileBlock(l.blocks[blockName])
		if l.failErr != nil {
			return
		}
	}
}

func sortedBlockNames(m map[string]*Block) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// compileBlock lowers one block function.
func (l *lowerer) compileBlock(block *Block) {
	blockFrame := l.rootFrameAt(0)
	blockFrame.blockFrame = true
	cf := &compiledFunc{level: 0}
	var pre []execFn

	undeclared := findUndeclared(block.body, []string{"self", "super"})
	if _, ok := undeclared["self"]; ok {
		selfRef := blockFrame.symbols.declareParameter("self")
		pre = append(pre, func(fr *frameInst, out *[]Value) *Error {
			fr.slots[selfRef.key] = &templateRefT{ctx: fr.ctx}
			return nil
		})
	}
	if _, ok := undeclared["super"]; ok {
		superRef := blockFrame.symbols.declareParameter("super")
		blockName := block.name
		pre = append(pre, func(fr *frameInst, out *[]Value) *Error {
			// context.super(name, block) resolves the position of the
			// running block function in the stack and references the
			// one after it.
			stack := fr.ctx.blocks[blockName]
			idx := -1
			for i, fn := range stack {
				if fn == cf {
					idx = i
					break
				}
			}
			depth := idx + 1
			if depth >= len(stack) {
				fr.slots[superRef.key] = fr.ctx.env.undefined2(
					"there is no parent block called "+quoteStr(blockName)+".", nil, false, nil)
				return nil
			}
			fr.slots[superRef.key] = &blockRefT{
				name: blockName, ctx: fr.ctx,
				stack: stack, depth: depth,
			}
			return nil
		})
	}

	blockFrame.symbols.analyzeNode(block, "body")
	blockFrame.block = block.name
	blockVarsRef := l.funcSlot(blockFrame, "_block_vars")
	pre = append(pre, func(fr *frameInst, out *[]Value) *Error {
		fr.slots[blockVarsRef.key] = NewDict()
		return nil
	})
	pre = append(pre, l.enterFrame(blockFrame)...)

	l.loopDepth = 0
	body := l.blockvisit(block.body, blockFrame, nil, blockFrame)
	if l.failErr != nil {
		return
	}
	cf.slots = l.slotsOf(blockFrame)
	cf.pre = pre
	cf.body = body
	l.compiled.blocks[block.name] = cf
}

// blockvisit lowers a list of statements.
func (l *lowerer) blockvisit(nodes []Node, f *frame, body []execFn, ff *frame) []execFn {
	for _, n := range nodes {
		body = l.lowerStmt(n, f, body, ff)
		if l.failErr != nil {
			return body
		}
		if l.exitBlocks {
			return body
		}
	}
	return body
}

// lowerStmt lowers one statement node.
func (l *lowerer) lowerStmt(n Node, f *frame, body []execFn, ff *frame) []execFn {
	if l.failErr != nil {
		return body
	}
	switch x := n.(type) {
	case *Output:
		return l.lowerOutput(x, f, body, ff)
	case *Extends:
		return l.lowerExtends(x, f, body, ff)
	case *For:
		return l.lowerFor(x, f, body, ff)
	case *If:
		return l.lowerIf(x, f, body, ff)
	case *Macro:
		return l.lowerMacro(x, f, body, ff)
	case *CallBlock:
		return l.lowerCallBlock(x, f, body, ff)
	case *FilterBlock:
		return l.lowerFilterBlock(x, f, body, ff)
	case *With:
		return l.lowerWith(x, f, body, ff)
	case *Block:
		return l.lowerBlockCall(x, f, body, ff)
	case *Include:
		return l.lowerInclude(x, f, body, ff)
	case *Import:
		return l.lowerImport(x, f, body, ff)
	case *FromImport:
		return l.lowerFromImport(x, f, body, ff)
	case *ExprStmt:
		v := l.lowerExpr(x.target, f, ff)
		return append(body, func(fr *frameInst, out *[]Value) *Error {
			_, err := v(fr)
			return err
		})
	case *Assign:
		return l.lowerAssign(x, f, body, ff)
	case *AssignBlock:
		return l.lowerAssignBlock(x, f, body, ff)
	case *Continue:
		if l.loopDepth == 0 {
			l.failSyntax("'continue' not properly in loop")
			return body
		}
		return append(body, func(fr *frameInst, out *[]Value) *Error { return errContinueSignal })
	case *Break:
		if l.loopDepth == 0 {
			l.failSyntax("'break' outside loop")
			return body
		}
		return append(body, func(fr *frameInst, out *[]Value) *Error { return errBreakSignal })
	case *Scope:
		return l.lowerScope(x, f, body, ff)
	case *OverlayScope:
		return l.lowerOverlayScope(x, f, body, ff)
	case *EvalContextModifier:
		return l.lowerEvalCtxModifier(x.options, f, body, ff)
	case *ScopedEvalContextModifier:
		return l.lowerScopedEvalCtxModifier(x, f, body, ff)
	}
	l.fail("internal compiler error: unknown node "+nodeTypeName(n), linenoOf(n))
	return body
}

// lowerOutput mirrors visit_Output.
func (l *lowerer) lowerOutput(node *Output, f *frame, body []execFn, ff *frame) []execFn {
	if f.requireOutputCheck && l.hasKnownExtends {
		return body
	}
	buf := f.bufferRef
	for _, child := range node.nodes {
		child := child
		val := l.lowerExpr(child, f, ff)
		body = append(body, func(fr *frameInst, out *[]Value) *Error {
			if f.requireOutputCheck {
				pt := fr.slots[l.parentTemplateRef.key]
				if pt != nil && pt != noneV && pt != missingV {
					return nil
				}
			}
			v, err := val(fr)
			if err != nil {
				return err
			}
			s, err2 := l.finalizeOutput(fr, v)
			if err2 != nil {
				return err2
			}
			appendOut(fr, out, buf, s)
			return nil
		})
	}
	return body
}

// finalizeOutput applies (escape|str)(finalize(x)) like the original.
// In a native environment the value passes through as it is.
func (l *lowerer) finalizeOutput(fr *frameInst, v Value) (Value, *Error) {
	if l.env.native {
		if l.env.finalize != nil {
			fv, err := l.env.finalize(v)
			if err != nil {
				return nil, err2Error(err)
			}
			return fv, nil
		}
		return v, nil
	}
	autoescape := fr.ctx.evalCtx.autoescape()
	finalized := v
	if l.env.finalize != nil {
		fv, err := l.env.finalize(v)
		if err != nil {
			return nil, err2Error(err)
		}
		finalized = fv
	}
	if autoescape {
		return escapeV(finalized)
	}
	s, err := strOfErr(finalized)
	if err != nil {
		return nil, err
	}
	return mkStr(s), nil
}

// lowerExtends mirrors visit_Extends.
func (l *lowerer) lowerExtends(node *Extends, f *frame, body []execFn, ff *frame) []execFn {
	if !f.toplevel {
		l.fail("cannot use extend from a non top-level scope", node.lineno)
		return body
	}
	if l.extendsSoFar > 0 {
		if !l.hasKnownExtends {
			body = append(body, func(fr *frameInst, out *[]Value) *Error {
				pt := fr.slots[l.parentTemplateRef.key]
				if pt == nil || pt == noneV {
					return nil
				}
				return exc("TemplateRuntimeError", "extended multiple times")
			})
		} else {
			body = append(body, func(fr *frameInst, out *[]Value) *Error {
				return exc("TemplateRuntimeError", "extended multiple times")
			})
			l.exitBlocks = true
			return body
		}
	}
	tpl := l.lowerExpr(node.template, f, ff)
	name := l.name
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		nv, err := tpl(fr)
		if err != nil {
			return err
		}
		parent, err2 := l.env.getTemplateValue(nv, name)
		if err2 != nil {
			return err2
		}
		fr.slots[l.parentTemplateRef.key] = parent
		for bname, parentBlock := range parent.code.blocks {
			fr.ctx.blocks[bname] = append(fr.ctx.blocks[bname], parentBlock)
		}
		return nil
	})
	if f.rootlevel {
		l.hasKnownExtends = true
	}
	l.extendsSoFar++
	return body
}

// lowerBlockCall mirrors visit_Block.
func (l *lowerer) lowerBlockCall(node *Block, f *frame, body []execFn, ff *frame) []execFn {
	if f.toplevel && l.hasKnownExtends {
		return body
	}
	var ctxFn valFn
	if node.scoped {
		ctxFn = l.contextDerived(f)
	}
	blockName := node.name
	required := node.required
	runBlock := func(fr *frameInst, out *[]Value) *Error {
		ctx := fr.ctx
		if ctxFn != nil {
			c, err := ctxFn(fr)
			if err != nil {
				return err
			}
			ctx = c.(*Context)
		}
		if required && len(ctx.blocks[blockName]) <= 1 {
			return exc("TemplateRuntimeError", "%s", "Required block "+quoteStr(blockName)+" not found")
		}
		stack := ctx.blocks[blockName]
		if len(stack) == 0 {
			return nil
		}
		items, err := stack[0].run(ctx, nil)
		if err != nil {
			return err
		}
		*out = append(*out, items...)
		return nil
	}
	if f.toplevel && l.extendsSoFar > 0 {
		return append(body, func(fr *frameInst, out *[]Value) *Error {
			pt := fr.slots[l.parentTemplateRef.key]
			if pt == nil || pt == noneV {
				return runBlock(fr, out)
			}
			return nil
		})
	}
	return append(body, runBlock)
}

// lowerScope mirrors visit_Scope.
func (l *lowerer) lowerScope(node *Scope, f *frame, body []execFn, ff *frame) []execFn {
	scopeFrame := l.innerOf(f)
	scopeFrame.symbols.analyzeNode(node, "body")
	body = append(body, l.enterFrame(scopeFrame)...)
	body = l.blockvisit(node.body, scopeFrame, body, ff)
	body = append(body, l.leaveFrame(scopeFrame))
	return body
}

// lowerOverlayScope mirrors visit_OverlayScope.
func (l *lowerer) lowerOverlayScope(node *OverlayScope, f *frame, body []execFn, ff *frame) []execFn {
	ctxSlot := l.funcSlot(ff, l.temporaryIdent())
	derived := l.contextDerived(f)
	overlay := l.lowerExpr(node.context, f, ff)
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		c, err := derived(fr)
		if err != nil {
			return err
		}
		ov, err2 := overlay(fr)
		if err2 != nil {
			return err2
		}
		ctx := c.(*Context)
		newVars := map[string]Value{}
		if d, ok := ov.(*Dict); ok {
			for _, e := range d.entries {
				if k, isStr := e.key.(strT); isStr {
					newVars[k.s] = e.val
				}
			}
		}
		ctx.vars = newVars
		fr.slots[ctxSlot.key] = ctx
		return nil
	})
	l.contextRefStack = append(l.contextRefStack, &ctxRefHolder{slot: ctxSlot})
	scopeFrame := l.isolatedOf(f)
	scopeFrame.symbols.analyzeNode(node, "body")
	body = append(body, l.enterFrame(scopeFrame)...)
	body = l.blockvisit(node.body, scopeFrame, body, ff)
	body = append(body, l.leaveFrame(scopeFrame))
	l.contextRefStack = l.contextRefStack[:len(l.contextRefStack)-1]
	return body
}

// lowerEvalCtxModifier mirrors visit_EvalContextModifier.
func (l *lowerer) lowerEvalCtxModifier(options []*Keyword, f *frame, body []execFn, ff *frame) []execFn {
	for _, kw := range options {
		kw := kw
		val := l.lowerExpr(kw.value, f, ff)
		body = append(body, func(fr *frameInst, out *[]Value) *Error {
			v, err := val(fr)
			if err != nil {
				return err
			}
			b, err2 := Truthy(v)
			if err2 != nil {
				return err2Error(err2)
			}
			if kw.key == "autoescape" {
				fr.ctx.evalCtx.autoesc = b
			}
			return nil
		})
	}
	return body
}

// lowerScopedEvalCtxModifier mirrors visit_ScopedEvalContextModifier.
func (l *lowerer) lowerScopedEvalCtxModifier(node *ScopedEvalContextModifier, f *frame, body []execFn, ff *frame) []execFn {
	saveSlot := l.funcSlot(ff, l.temporaryIdent())
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		fr.slots[saveSlot.key] = pyEvalSave(fr.ctx.evalCtx.save())
		return nil
	})
	body = l.lowerEvalCtxModifier(node.options, f, body, ff)
	body = l.blockvisit(node.body, f, body, ff)
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		if s, ok := fr.slots[saveSlot.key].(pyEvalSave); ok {
			fr.ctx.evalCtx.revert(map[string]any(s))
		}
		return nil
	})
	return body
}

type pyEvalSave map[string]any

func (pyEvalSave) value() {}

// lowerIf mirrors visit_If.
func (l *lowerer) lowerIf(node *If, f *frame, body []execFn, ff *frame) []execFn {
	ifFrame := l.softOf(f)
	test := l.lowerExpr(node.test, ifFrame, ff)
	ifBody := l.blockvisit(node.body, ifFrame, nil, ff)
	if l.failErr != nil {
		return body
	}
	var elseBody []execFn
	if len(node.elseBody) > 0 {
		elseBody = l.blockvisit(node.elseBody, ifFrame, nil, ff)
		if l.failErr != nil {
			return body
		}
	}
	// elif chains are nested in reverse so the first runs first
	for i := len(node.elifs) - 1; i >= 0; i-- {
		elif := node.elifs[i]
		elifTest := l.lowerExpr(elif.test, ifFrame, ff)
		elifBody := l.blockvisit(elif.body, ifFrame, nil, ff)
		if l.failErr != nil {
			return body
		}
		inner := elseBody
		elseBody = []execFn{func(fr *frameInst, out *[]Value) *Error {
			v, err := elifTest(fr)
			if err != nil {
				return err
			}
			b, err2 := Truthy(v)
			if err2 != nil {
				return err2Error(err2)
			}
			if b {
				for _, st := range elifBody {
					if err := st(fr, out); err != nil {
						return err
					}
				}
				return nil
			}
			for _, st := range inner {
				if err := st(fr, out); err != nil {
					return err
				}
			}
			return nil
		}}
	}
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		v, err := test(fr)
		if err != nil {
			return err
		}
		b, err2 := Truthy(v)
		if err2 != nil {
			return err2Error(err2)
		}
		if b {
			for _, st := range ifBody {
				if err := st(fr, out); err != nil {
					return err
				}
			}
			return nil
		}
		for _, st := range elseBody {
			if err := st(fr, out); err != nil {
				return err
			}
		}
		return nil
	})
	return body
}

// lowerWith mirrors visit_With.
func (l *lowerer) lowerWith(node *With, f *frame, body []execFn, ff *frame) []execFn {
	withFrame := l.innerOf(f)
	withFrame.symbols.analyzeNode(node, "body")
	var pre []execFn
	for i, target := range node.targets {
		target := target
		value := l.lowerExpr(node.values[i], f, ff)
		store := l.lowerStore(target, withFrame, ff)
		pre = append(pre, func(fr *frameInst, out *[]Value) *Error {
			v, err := value(fr)
			if err != nil {
				return err
			}
			return store(fr, v)
		})
	}
	body = append(body, l.enterFrame(withFrame)...)
	body = append(body, pre...)
	body = l.blockvisit(node.body, withFrame, body, ff)
	body = append(body, l.leaveFrame(withFrame))
	return body
}

// lowerFilterBlock mirrors visit_FilterBlock.
func (l *lowerer) lowerFilterBlock(node *FilterBlock, f *frame, body []execFn, ff *frame) []execFn {
	filterFrame := l.innerOf(f)
	filterFrame.symbols.analyzeNode(node, "body")
	bufRef := l.buffer(filterFrame, ff)
	filterVal := l.lowerFilterApply(node.filter, filterFrame, ff)
	body = append(body, l.enterFrame(filterFrame)...)
	body = append(body, l.bufferInit(bufRef))
	body = l.blockvisit(node.body, filterFrame, body, ff)
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		v, err := filterVal(fr)
		if err != nil {
			return err
		}
		appendOut(fr, out, f.bufferRef, v)
		return nil
	})
	body = append(body, l.leaveFrame(filterFrame))
	return body
}

// lowerAssign mirrors visit_Assign.
func (l *lowerer) lowerAssign(node *Assign, f *frame, body []execFn, ff *frame) []execFn {
	l.pushAssignTracking()
	seen := map[string]bool{}
	for _, nr := range findAll(node, func(n Node) bool { _, ok := n.(*NSRef); return ok }) {
		nsref := nr.(*NSRef)
		if seen[nsref.name] {
			continue
		}
		seen[nsref.name] = true
		ref := f.symbols.ref(nsref.name)
		body = append(body, func(fr *frameInst, out *[]Value) *Error {
			if _, ok := slotGet(fr, ref).(*namespaceT); !ok {
				return exc("TemplateRuntimeError", "cannot assign attribute on non-namespace object")
			}
			return nil
		})
	}
	value := l.lowerExpr(node.value, f, ff)
	store := l.lowerStore(node.target, f, ff)
	pop := l.popAssignTracking(f, ff)
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		v, err := value(fr)
		if err != nil {
			return err
		}
		if err2 := store(fr, v); err2 != nil {
			return err2
		}
		return pop(fr)
	})
	return body
}

// popAssignTracking builds the runtime part of pop_assign_tracking.
func (l *lowerer) popAssignTracking(f *frame, ff *frame) func(*frameInst) *Error {
	vars := l.assignStack[len(l.assignStack)-1]
	l.assignStack = l.assignStack[:len(l.assignStack)-1]
	type pair struct {
		name string
		ref  refKey
	}
	var ps []pair
	for name := range vars {
		ps = append(ps, pair{name, f.symbols.ref(name)})
	}
	skip := (f.blockFrame || f.loopFrame || !f.toplevel) || len(vars) == 0
	var loopVars, blockVars refKey
	if f.loopFrame {
		loopVars = l.funcSlot(ff, "_loop_vars")
	}
	if f.blockFrame {
		blockVars = l.funcSlot(ff, "_block_vars")
	}
	var public []string
	for _, p := range ps {
		if !strings.HasPrefix(p.name, "_") {
			public = append(public, p.name)
		}
	}
	return func(fr *frameInst) *Error {
		if skip {
			return nil
		}
		if f.loopFrame {
			if d, ok := slotGet(fr, loopVars).(*Dict); ok {
				for _, p := range ps {
					d.Set(mkStr(p.name), slotGet(fr, p.ref))
				}
			}
			return nil
		}
		if f.blockFrame {
			if d, ok := slotGet(fr, blockVars).(*Dict); ok {
				for _, p := range ps {
					d.Set(mkStr(p.name), slotGet(fr, p.ref))
				}
			}
			return nil
		}
		for _, p := range ps {
			fr.ctx.vars[p.name] = slotGet(fr, p.ref)
		}
		for _, name := range public {
			fr.ctx.exportedVars[name] = true
		}
		return nil
	}
}

// lowerAssignBlock mirrors visit_AssignBlock.
func (l *lowerer) lowerAssignBlock(node *AssignBlock, f *frame, body []execFn, ff *frame) []execFn {
	l.pushAssignTracking()
	blockFrame := l.innerOf(f)
	blockFrame.requireOutputCheck = false
	blockFrame.symbols.analyzeNode(node, "body")
	bufRef := l.buffer(blockFrame, ff)
	store := l.lowerStore(node.target, f, ff)
	var filterVal valFn
	if node.filter != nil {
		filterVal = l.lowerFilterApply(node.filter, blockFrame, ff)
	} else {
		filterVal = func(fr *frameInst) (Value, *Error) {
			return mkStr(concatItems(readBuffer(fr, bufRef))), nil
		}
	}
	pop := l.popAssignTracking(f, ff)
	body = append(body, l.enterFrame(blockFrame)...)
	body = append(body, l.bufferInit(bufRef))
	body = l.blockvisit(node.body, blockFrame, body, ff)
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		v, err := filterVal(fr)
		if err != nil {
			return err
		}
		if fr.ctx.evalCtx.autoescape() {
			if s, ok := v.(strT); ok {
				v = mkMk(s.s)
			}
		}
		if err2 := store(fr, v); err2 != nil {
			return err2
		}
		return pop(fr)
	})
	body = append(body, l.leaveFrame(blockFrame))
	return body
}

// lowerInclude mirrors visit_Include.
func (l *lowerer) lowerInclude(node *Include, f *frame, body []execFn, ff *frame) []execFn {
	funcName := "get_or_select_template"
	switch t := node.template.(type) {
	case *Const:
		if _, ok := t.value.(strT); ok {
			funcName = "get_template"
		} else if _, ok := t.value.(*listT); ok {
			funcName = "select_template"
		} else if _, ok := t.value.(tupleT); ok {
			funcName = "select_template"
		}
	case *TupleNode, *ListNode:
		funcName = "select_template"
	}
	tpl := l.lowerExpr(node.template, f, ff)
	locals := l.dumpLocalContext(f)
	name := l.name
	withContext := node.withContext
	runInclude := func(fr *frameInst, out *[]Value) *Error {
		nv, err := tpl(fr)
		if err != nil {
			return err
		}
		var template *Template
		if funcName == "get_template" {
			template, err = l.env.getTemplateValue(nv, name)
		} else if funcName == "select_template" {
			template, err = l.env.selectTemplateValue(nv, name)
		} else {
			template, err = l.env.getOrSelectTemplateValue(nv, name)
		}
		if err != nil {
			if node.ignoreMissing && (err.Class == "TemplateNotFound" || err.Class == "TemplatesNotFound") {
				return nil
			}
			return err
		}
		if withContext {
			if err := fr.ctx.enterCall(); err != nil {
				return err
			}
			defer func() { fr.ctx.depth-- }()
			ctx := newContext(l.env, template.Name(), templateBlocks(template),
				fr.ctx.getAll(), true, nil, l.buildLocals(fr, locals))
			ctx.evalCtx = fr.ctx.evalCtx
			ctx.depth = fr.ctx.depth
			items, err := template.code.root.run(ctx, nil)
			if err != nil {
				return err
			}
			*out = append(*out, items...)
			return nil
		}
		module, err := template.defaultModuleFor(nil)
		if err != nil {
			return err
		}
		*out = append(*out, module.bodyStream...)
		return nil
	}
	if node.ignoreMissing {
		return append(body, func(fr *frameInst, out *[]Value) *Error {
			err := runInclude(fr, out)
			if err != nil && (err.Class == "TemplateNotFound" || err.Class == "TemplatesNotFound") {
				return nil
			}
			return err
		})
	}
	return append(body, runInclude)
}

// lowerImport mirrors visit_Import.
func (l *lowerer) lowerImport(node *Import, f *frame, body []execFn, ff *frame) []execFn {
	tpl := l.lowerExpr(node.template, f, ff)
	locals := l.dumpLocalContext(f)
	name := l.name
	ref := f.symbols.ref(node.target)
	withContext := node.withContext
	target := node.target
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		nv, err := tpl(fr)
		if err != nil {
			return err
		}
		template, err2 := l.env.getTemplateValue(nv, name)
		if err2 != nil {
			return err2
		}
		if err := fr.ctx.enterCall(); err != nil {
			return err
		}
		defer func() { fr.ctx.depth-- }()
		var module *moduleT
		if withContext {
			ctx := newContext(l.env, template.Name(), templateBlocks(template),
				fr.ctx.getAll(), true, nil, l.buildLocals(fr, locals))
			ctx.evalCtx = fr.ctx.evalCtx
			ctx.depth = fr.ctx.depth
			module, err = template.makeModuleCtx(ctx)
		} else {
			module, err = template.defaultModuleFor(fr.ctx)
		}
		if err != nil {
			return err
		}
		fr.slots[ref.key] = module
		if f.toplevel {
			fr.ctx.vars[target] = module
			if !strings.HasPrefix(target, "_") {
				delete(fr.ctx.exportedVars, target)
			}
		}
		return nil
	})
	return body
}

// lowerFromImport mirrors visit_FromImport.
func (l *lowerer) lowerFromImport(node *FromImport, f *frame, body []execFn, ff *frame) []execFn {
	tpl := l.lowerExpr(node.template, f, ff)
	locals := l.dumpLocalContext(f)
	name := l.name
	withContext := node.withContext
	type imp struct {
		name, alias string
		ref         refKey
	}
	var imps []imp
	for _, n := range node.names {
		alias := n.alias
		if alias == "" {
			alias = n.name
		}
		imps = append(imps, imp{name: n.name, alias: alias, ref: f.symbols.ref(alias)})
	}
	position := "line " + itoa(node.lineno)
	if name != "" {
		position = position + " in " + quoteStr(name)
	}
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		nv, err := tpl(fr)
		if err != nil {
			return err
		}
		template, err2 := l.env.getTemplateValue(nv, name)
		if err2 != nil {
			return err2
		}
		var module *moduleT
		if withContext {
			ctx := newContext(l.env, template.Name(), templateBlocks(template),
				fr.ctx.getAll(), true, nil, l.buildLocals(fr, locals))
			ctx.evalCtx = fr.ctx.evalCtx
			module, err = template.makeModuleCtx(ctx)
		} else {
			module, err = template.defaultModuleFor(fr.ctx)
		}
		if err != nil {
			return err
		}
		for _, im := range imps {
			var v Value = missingV
			if gv, ok := module.exported[im.name]; ok {
				v = gv
			}
			if v == missingV {
				v = l.env.undefined2("the template "+quoteStr(module.name)+
					" (imported on "+position+") does not export the requested name "+
					quoteStr(im.name), nil, false, nil)
			}
			fr.slots[im.ref.key] = v
		}
		if f.toplevel {
			for _, im := range imps {
				fr.ctx.vars[im.alias] = slotGet(fr, im.ref)
				if !strings.HasPrefix(im.alias, "_") {
					delete(fr.ctx.exportedVars, im.alias)
				}
			}
		}
		return nil
	})
	return body
}
