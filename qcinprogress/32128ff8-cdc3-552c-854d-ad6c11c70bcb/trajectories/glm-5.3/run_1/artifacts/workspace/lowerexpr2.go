package jinja

// lowerFilterApply mirrors visit_Filter.  When node.target is nil the
// filter applies to the current buffer (filter blocks and set blocks).
func (l *lowerer) lowerFilterApply(node *Filter, f *frame, ff *frame) valFn {
	if node.target != nil {
		return l.lowerFilterNode(node, f, ff)
	}
	bufKey := f.bufferRef
	fn := l.lowerFilterCall(node, f, ff, nil)
	return func(fr *frameInst) (Value, *Error) {
		return fn(fr, func() (Value, *Error) {
			s := concatItems(readBuffer(fr, bufKey))
			if fr.ctx.evalCtx.autoescape() {
				return mkMk(s), nil
			}
			return mkStr(s), nil
		})
	}
}

// lowerFilterNode lowers a filter applied to a value.
func (l *lowerer) lowerFilterNode(node *Filter, f *frame, ff *frame) valFn {
	target := l.lowerExpr(node.target, f, ff)
	fn := l.lowerFilterCall(node, f, ff, nil)
	return func(fr *frameInst) (Value, *Error) {
		return fn(fr, func() (Value, *Error) { return target(fr) })
	}
}

// lowerFilterCall builds the call to a filter.
func (l *lowerer) lowerFilterCall(node *Filter, f *frame, ff *frame,
	extra []extraKwarg) func(*frameInst, func() (Value, *Error)) (Value, *Error) {
	// The filter is bound at compile time the way pull_dependencies
	// binds it; inside soft frames a missing filter only fails when
	// the call actually happens.
	filter, haveFilter := l.env.filters[node.name]
	if !haveFilter {
		if !f.softFrame {
			l.fail("No filter named "+quoteStr(node.name)+".", node.lineno)
			return nil
		}
	}
	argList := l.lowerArgList(node.args, node.kwargs, node.dynArgs, node.dynKwargs, f, ff)
	name := node.name
	return func(fr *frameInst, target func() (Value, *Error)) (Value, *Error) {
		if !haveFilter {
			return nil, exc("TemplateRuntimeError", "No filter named %s found.", quoteStr(name))
		}
		args, err := argList(fr)
		if err != nil {
			return nil, err
		}
		tv, err := target()
		if err != nil {
			return nil, err
		}
		pos := append([]Value{tv}, args.pos...)
		kw := args.kwargs
		for _, e := range extra {
			kw.Set(mkStr(e.key), e.value(fr))
		}
		if args.dynArgs != nil {
			items, ok, gerr := iterableItems(args.dynArgs, true)
			if gerr != nil {
				return nil, gerr
			}
			if !ok {
				return nil, typeError("argument after * must be an iterable, not %s", TypeName(args.dynArgs))
			}
			pos = append(pos, items...)
		}
		if args.dynKwargs != nil {
			d, ok := args.dynKwargs.(*Dict)
			if !ok {
				return nil, typeError("%s argument must be a mapping, not %s", "**", TypeName(args.dynKwargs))
			}
			for _, e := range d.entries {
				kw.Set(e.key, e.val)
			}
		}
		return callCallable(fr.ctx, filter, pos, kw)
	}
}

// lowerTest mirrors visit_Test.
func (l *lowerer) lowerTest(node *Test, f *frame, ff *frame) valFn {
	test, haveTest := l.env.tests[node.name]
	if !haveTest {
		if !f.softFrame {
			l.fail("No test named "+quoteStr(node.name)+".", node.lineno)
			return nil
		}
	}
	target := l.lowerExpr(node.target, f, ff)
	argList := l.lowerArgList(node.args, node.kwargs, node.dynArgs, node.dynKwargs, f, ff)
	name := node.name
	return func(fr *frameInst) (Value, *Error) {
		if !haveTest {
			return nil, exc("TemplateRuntimeError", "No test named %s found.", quoteStr(name))
		}
		tv, err := target(fr)
		if err != nil {
			return nil, err
		}
		args, err := argList(fr)
		if err != nil {
			return nil, err
		}
		pos := append([]Value{tv}, args.pos...)
		kw := args.kwargs
		if args.dynArgs != nil {
			items, ok, gerr := iterableItems(args.dynArgs, true)
			if gerr != nil {
				return nil, gerr
			}
			if !ok {
				return nil, typeError("argument after * must be an iterable, not %s", TypeName(args.dynArgs))
			}
			pos = append(pos, items...)
		}
		if args.dynKwargs != nil {
			d, ok := args.dynKwargs.(*Dict)
			if !ok {
				return nil, typeError("arguments must be a mapping, not %s", TypeName(args.dynKwargs))
			}
			for _, e := range d.entries {
				kw.Set(e.key, e.val)
			}
		}
		return callCallable(fr.ctx, test, pos, kw)
	}
}

// lowerCallExpr mirrors visit_Call.
func (l *lowerer) lowerCallExpr(node *CallNode, f *frame, ff *frame, forwardCaller bool,
	callerSlot refKey) valFn {
	callee := l.lowerExpr(node.target, f, ff)
	var extra []extraKwarg
	if forwardCaller {
		extra = append(extra, extraKwarg{key: "caller", value: func(fr *frameInst) Value {
			return slotGet(fr, callerSlot)
		}})
	}
	argList := l.lowerArgList(node.args, node.kwargs, node.dynArgs, node.dynKwargs, f, ff)
	loopVars, blockVars := l.loopVarsSlot(f, ff), l.blockVarsSlot(f, ff)
	hasLoop := loopVars.key != ""
	hasBlock := blockVars.key != ""
	sandboxed := l.env.sandboxed
	return func(fr *frameInst) (Value, *Error) {
		fn, err := callee(fr)
		if err != nil {
			return nil, err
		}
		args, err := argList(fr)
		if err != nil {
			return nil, err
		}
		pos := args.pos
		kw := args.kwargs
		if hasLoop {
			if b, ok := slotGet(fr, loopVars).(*Dict); ok {
				kw.Set(mkStr("_loop_vars"), b)
			}
		}
		if hasBlock {
			if b, ok := slotGet(fr, blockVars).(*Dict); ok {
				kw.Set(mkStr("_block_vars"), b)
			}
		}
		for _, e := range extra {
			kw.Set(mkStr(e.key), e.value(fr))
		}
		if args.dynArgs != nil {
			items, ok, gerr := iterableItems(args.dynArgs, true)
			if gerr != nil {
				return nil, gerr
			}
			if !ok {
				return nil, typeError("argument after * must be an iterable, not %s", TypeName(args.dynArgs))
			}
			pos = append(pos, items...)
		}
		if args.dynKwargs != nil {
			d, ok := args.dynKwargs.(*Dict)
			if !ok {
				return nil, typeError("%s argument must be a mapping, not %s", "**", TypeName(args.dynKwargs))
			}
			for _, e := range d.entries {
				kw.Set(e.key, e.val)
			}
		}
		if sandboxed {
			return sandboxCall(fr.ctx, fn, pos, kw)
		}
		return callValueCtx(fr.ctx, fn, pos, kw)
	}
}

type extraKwarg struct {
	key   string
	value func(*frameInst) Value
}
