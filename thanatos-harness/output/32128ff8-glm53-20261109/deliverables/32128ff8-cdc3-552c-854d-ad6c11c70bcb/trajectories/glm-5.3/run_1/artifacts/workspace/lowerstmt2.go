package jinja

import "math/big"

// lowerStore compiles an assignment target: it returns a closure that
// stores a value into the frame's slots, mirroring Python assignment
// (tuple unpacking and namespace attributes included).
func (l *lowerer) lowerStore(target Expr, f *frame, ff *frame) func(*frameInst, Value) *Error {
	switch x := target.(type) {
	case *Name:
		ref := f.symbols.ref(x.name)
		if len(l.assignStack) > 0 && (f.toplevel || f.loopFrame || f.blockFrame) {
			l.assignStack[len(l.assignStack)-1][x.name] = true
		}
		return func(fr *frameInst, v Value) *Error {
			slotSet(fr, ref, v)
			return nil
		}
	case *NSRef:
		nsRef := f.symbols.ref(x.name)
		attr := x.attr
		return func(fr *frameInst, v Value) *Error {
			nso, ok := slotGet(fr, nsRef).(*namespaceT)
			if !ok {
				return exc("TemplateRuntimeError", "cannot assign attribute on non-namespace object")
			}
			if err := nso.attrs.Set(mkStr(attr), v); err != nil {
				return err2Error(err)
			}
			return nil
		}
	case *TupleNode:
		stores := make([]func(*frameInst, Value) *Error, 0, len(x.items))
		for _, item := range x.items {
			stores = append(stores, l.lowerStore(item, f, ff))
		}
		n := len(stores)
		return func(fr *frameInst, v Value) *Error {
			it, err := iterOf(v)
			if err != nil {
				return err
			}
			items := make([]Value, 0, n)
			for {
				item, done, err2 := it()
				if err2 != nil {
					return err2
				}
				if done {
					break
				}
				items = append(items, item)
			}
			if len(items) < n {
				return valueError("not enough values to unpack (expected %d, got %d)", n, len(items))
			}
			if len(items) > n {
				return valueError("too many values to unpack (expected %d)", n)
			}
			for i, store := range stores {
				if err := store(fr, items[i]); err != nil {
					return err
				}
			}
			return nil
		}
	}
	return func(fr *frameInst, v Value) *Error { return nil }
}

// lowerFor mirrors visit_For.
func (l *lowerer) lowerFor(node *For, f *frame, body []execFn, ff *frame) []execFn {
	loopFrame := l.innerOf(f)
	loopFrame.loopFrame = true
	elseFrame := l.innerOf(f)
	testFrame := l.innerOf(f)

	_, usesLoop := findUndeclared(node.body, []string{"loop"})["loop"]
	extendedLoop := node.recursive || usesLoop || anyScopedBlock(node)

	var loopRef refKey
	if extendedLoop {
		loopRef = loopFrame.symbols.declareParameter("loop")
	}
	loopFrame.symbols.analyzeNode(node, "body")
	if len(node.elseBody) > 0 {
		elseFrame.symbols.analyzeNode(node, "else")
	}
	if node.test != nil {
		testFrame.symbols.analyzeNode(node, "test")
	}
	if node.recursive {
		loopFrame.funcBoundary = true
		if len(node.elseBody) > 0 {
			elseFrame.funcBoundary = true
		}
	}

	for _, name := range findAll(node, func(n Node) bool {
		x, ok := n.(*Name)
		return ok && x.ctx == "store" && x.name == "loop"
	}) {
		l.fail("Can't assign to special loop variable in for-loop target", linenoOf(name))
		return body
	}

	bodyFF := ff
	if node.recursive {
		bodyFF = loopFrame
	}

	targetStore := l.lowerStore(node.target, loopFrame, bodyFF)
	iterVal := l.lowerExpr(node.iter, f, ff)

	enterSteps := l.enterFrame(loopFrame)
	nEnter := len(enterSteps)
	loopVarsRef := l.funcSlot(bodyFF, "_loop_vars")
	loopBody := append([]execFn{}, enterSteps...)
	loopBody = append(loopBody, func(fr *frameInst, out *[]Value) *Error {
		fr.slots[loopVarsRef.key] = NewDict()
		return nil
	})
	l.loopDepth++
	loopBody = l.blockvisit(node.body, loopFrame, loopBody, bodyFF)
	l.loopDepth--
	if l.failErr != nil {
		return body
	}

	var elseSteps []execFn
	if len(node.elseBody) > 0 {
		elseSteps = l.enterFrame(elseFrame)
		elseBody := l.blockvisit(node.elseBody, elseFrame, nil, bodyFF)
		if l.failErr != nil {
			return body
		}
		elseSteps = append(elseSteps, elseBody...)
		elseSteps = append(elseSteps, l.leaveFrame(elseFrame))
	}

	var filterTest valFn
	var filterLoads []execFn
	if node.test != nil {
		filterTest = l.lowerExpr(node.test, testFrame, ff)
		filterLoads = l.enterFrame(testFrame)
	}

	if node.recursive {
		return l.lowerRecursiveFor(node, f, body, ff, loopFrame, elseFrame, targetStore,
			iterVal, filterTest, filterLoads, loopBody, nEnter, elseSteps, extendedLoop, loopRef)
	}

	runLoop := func(fr *frameInst, out *[]Value) *Error {
		if extendedLoop {
			fr.slots[loopRef.key] = missingV
		}
		iterV, err := iterVal(fr)
		if err != nil {
			return err
		}
		it, err := l.buildIterator(fr, iterV, filterTest, filterLoads, targetStore)
		if err != nil {
			return err
		}
		var loop *loopT
		if extendedLoop {
			undefClass := l.env.undefinedClassName()
			var err2 *Error
			loop, err2 = newLoopT(iterV, it, undefClass, nil, 0)
			if err2 != nil {
				return err2
			}
		}
		ranBody := false
		for {
			var item Value
			var done bool
			var err3 *Error
			if extendedLoop {
				item, done, err3 = loop.nextItem()
			} else {
				item, done, err3 = it()
			}
			if err3 != nil {
				return err3
			}
			if done {
				break
			}
			// The enter steps initialize the frame's parameters; the
			// target values are stored into them afterwards, the way
			// the generated body function receives them as arguments.
			for _, st := range loopBody[:nEnter] {
				if err := st(fr, nil); err != nil {
					return err
				}
			}
			if err := targetStore(fr, item); err != nil {
				return err
			}
			if extendedLoop {
				slotSet(fr, loopRef, loop)
			}
			for _, st := range loopBody[nEnter:] {
				if err := st(fr, out); err != nil {
					if isSignal(err, sigBreak) {
						return nil
					}
					if isSignal(err, sigContinue) {
						// continue skips the rest of this iteration
						break
					}
					return err
				}
			}
			ranBody = true
		}
		if !ranBody && elseSteps != nil {
			for _, st := range elseSteps {
				if err := st(fr, out); err != nil {
					return err
				}
			}
		}
		return nil
	}
	body = append(body, runLoop)
	if len(l.assignStack) > 0 {
		deleteAll(l.assignStack[len(l.assignStack)-1], loopFrame.symbols.stores)
	}
	return body
}

// buildIterator wraps an iterable with the loop filter, running the
// filter lazily like the generated generator function.
func (l *lowerer) buildIterator(fr *frameInst, iterV Value, filterTest valFn,
	filterLoads []execFn, targetStore func(*frameInst, Value) *Error) (iteratorFn, *Error) {
	baseIt, err := iterOf(iterV)
	if err != nil {
		return nil, err
	}
	if filterTest == nil {
		return baseIt, nil
	}
	for _, e := range filterLoads {
		if err := e(fr, nil); err != nil {
			return nil, err
		}
	}
	return func() (Value, bool, *Error) {
		for {
			v, done, err2 := baseIt()
			if err2 != nil {
				return nil, false, err2
			}
			if done {
				return nil, true, nil
			}
			if err := targetStore(fr, v); err != nil {
				return nil, false, err
			}
			tv, err3 := filterTest(fr)
			if err3 != nil {
				return nil, false, err3
			}
			b, err4 := Truthy(tv)
			if err4 != nil {
				return nil, false, err2Error(err4)
			}
			if b {
				return v, false, nil
			}
		}
	}, nil
}

func deleteAll(m map[string]bool, names map[string]bool) {
	for name := range names {
		delete(m, name)
	}
}

// anyScopedBlock reports whether the loop contains a scoped block.
func anyScopedBlock(node *For) bool {
	for _, b := range findAll(node, func(n Node) bool { _, ok := n.(*Block); return ok }) {
		if b.(*Block).scoped {
			return true
		}
	}
	return false
}

// lowerRecursiveFor compiles the recursive loop helper function and the
// call site that invokes it.
func (l *lowerer) lowerRecursiveFor(node *For, f *frame, body []execFn, ff *frame,
	loopFrame, elseFrame *frame, targetStore func(*frameInst, Value) *Error,
	iterVal valFn, filterTest valFn, filterLoads []execFn,
	loopBody []execFn, nEnter int, elseSteps []execFn, extendedLoop bool, loopRef refKey) []execFn {

	bufRef := l.buffer(loopFrame, loopFrame)
	reciterRef := l.funcSlot(loopFrame, "reciter")
	lrfRef := l.funcSlot(loopFrame, "loop_render_func")
	depthRef := l.funcSlot(loopFrame, "depth")

	cf := &compiledFunc{level: loopFrame.symbols.level}
	pre := []execFn{l.bufferInit(bufRef)}

	fnBody := []execFn{func(fr *frameInst, out *[]Value) *Error {
		if extendedLoop {
			fr.slots[loopRef.key] = missingV
		}
		reciter := slotGet(fr, reciterRef)
		it, err := l.buildIterator(fr, reciter, filterTest, filterLoads, targetStore)
		if err != nil {
			return err
		}
		var loop *loopT
		if extendedLoop {
			depth := slotGet(fr, depthRef)
			depthN := int64(0)
			if d, ok := depth.(intT); ok && d.n != nil {
				depthN = d.n.Int64()
			}
			var err2 *Error
			loop, err2 = newLoopT(reciter, it, l.env.undefinedClassName(),
				func(reciter Value, lrf Value, d int64) ([]Value, *Error) {
					return invokeLoopFunc(cf, fr, reciter, lrf, d, reciterRef, lrfRef, depthRef)
				}, depthN)
			if err2 != nil {
				return err2
			}
		}
		ranBody := false
		for {
			var item Value
			var done bool
			var err3 *Error
			if extendedLoop {
				item, done, err3 = loop.nextItem()
			} else {
				item, done, err3 = it()
			}
			if err3 != nil {
				return err3
			}
			if done {
				break
			}
			// Like the non recursive loop: enter the frame, then store
			// the target values into its parameters.
			for _, st := range loopBody[:nEnter] {
				if err := st(fr, nil); err != nil {
					return err
				}
			}
			if err := targetStore(fr, item); err != nil {
				return err
			}
			if extendedLoop {
				slotSet(fr, loopRef, loop)
			}
			for _, st := range loopBody[nEnter:] {
				if err := st(fr, out); err != nil {
					if isSignal(err, sigBreak) {
						return nil
					}
					if isSignal(err, sigContinue) {
						// continue skips the rest of this iteration
						break
					}
					return err
				}
			}
			ranBody = true
		}
		if !ranBody && elseSteps != nil {
			for _, st := range elseSteps {
				if err := st(fr, out); err != nil {
					return err
				}
			}
		}
		return nil
	}}
	fnBody = append(fnBody, func(fr *frameInst, out *[]Value) *Error {
		s := concatItems(readBuffer(fr, bufRef))
		if fr.ctx.evalCtx.autoescape() {
			appendOut(fr, out, refKey{}, mkMk(s))
		} else {
			appendOut(fr, out, refKey{}, mkStr(s))
		}
		return errReturnSignal
	})
	cf.slots = l.slotsOf(loopFrame, elseFrame)
	cf.pre = pre
	cf.body = fnBody

	loopVarsRef := l.funcSlot(ff, "_loop_vars")
	body = append(body, func(fr *frameInst, out *[]Value) *Error {
		fr.slots[loopVarsRef.key] = NewDict()
		iterV, err := iterVal(fr)
		if err != nil {
			return err
		}
		items, err2 := invokeLoopFunc(cf, fr, iterV, nil, 0, reciterRef, lrfRef, depthRef)
		if err2 != nil {
			return err2
		}
		*out = append(*out, items...)
		return nil
	})
	if len(l.assignStack) > 0 {
		deleteAll(l.assignStack[len(l.assignStack)-1], loopFrame.symbols.stores)
	}
	return body
}

// invokeLoopFunc calls a recursive loop function with its parameters.
func invokeLoopFunc(cf *compiledFunc, parent *frameInst, reciter, lrf Value, depth int64,
	reciterRef, lrfRef, depthRef refKey) ([]Value, *Error) {
	out := []Value{}
	fr := &frameInst{level: cf.level, slots: map[string]Value{}, parent: parent, ctx: parent.ctx}
	for k, v := range cf.slots {
		fr.slots[k] = v
	}
	fr.slots[reciterRef.key] = reciter
	fr.slots[lrfRef.key] = lrf
	fr.slots[depthRef.key] = mkInt(big.NewInt(depth))
	for _, p := range cf.pre {
		if err := p(fr, &out); err != nil {
			if isFuncSignal(err) {
				return out, nil
			}
			return nil, err
		}
	}
	for _, st := range cf.body {
		if err := st(fr, &out); err != nil {
			if isFuncSignal(err) {
				return out, nil
			}
			return nil, err
		}
	}
	return out, nil
}
