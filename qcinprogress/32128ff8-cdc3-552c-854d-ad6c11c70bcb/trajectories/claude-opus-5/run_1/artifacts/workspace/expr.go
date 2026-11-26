package jinja

func (st *state) eval(fr *frame, n node) (Value, error) {
	switch t := n.(type) {
	case *nConst:
		return t.value, nil
	case *nTemplateData:
		if st.ctx.evalCtx.autoescape {
			return Markup(t.data), nil
		}
		return Str(t.data), nil
	case *nName:
		return st.loadName(fr, t.name)
	case *nNSRef:
		v, err := st.loadName(fr, t.name)
		if err != nil {
			return nil, err
		}
		return st.env.envGetItem(v, Str(t.attr))
	case *nTuple:
		items, err := st.evalList(fr, t.items)
		if err != nil {
			return nil, err
		}
		return newTuple(items), nil
	case *nList:
		items, err := st.evalList(fr, t.items)
		if err != nil {
			return nil, err
		}
		return newList(items), nil
	case *nDictLit:
		d := NewDict()
		for _, pair := range t.items {
			k, err := st.eval(fr, pair.key)
			if err != nil {
				return nil, err
			}
			v, err := st.eval(fr, pair.value)
			if err != nil {
				return nil, err
			}
			if err := d.Set(k, v); err != nil {
				return nil, err
			}
		}
		return d, nil
	case *nCondExpr:
		test, err := st.eval(fr, t.test)
		if err != nil {
			return nil, err
		}
		ok, err := Truthy(test)
		if err != nil {
			return nil, err
		}
		if ok {
			return st.eval(fr, t.expr1)
		}
		if t.expr2 != nil {
			return st.eval(fr, t.expr2)
		}
		position := "line " + itoa(t.lineno())
		if st.tmpl.name != "" {
			position += " in " + reprStr(st.tmpl.name)
		}
		return newUndefined(DefaultUndefined, "the inline if-expression on "+position+
			" evaluated to false and no else section was defined.", true, nil, false, nil, false), nil
	case *nBinOp:
		return st.evalBinOp(fr, t)
	case *nUnaryOp:
		return st.evalUnaryOp(fr, t)
	case *nConcat:
		items, err := st.evalList(fr, t.nodes)
		if err != nil {
			return nil, err
		}
		if st.ctx.evalCtx.autoescape {
			return markupJoin(items)
		}
		return strJoin(items)
	case *nCompare:
		return st.evalCompare(fr, t)
	case *nGetattr:
		obj, err := st.eval(fr, t.node)
		if err != nil {
			return nil, err
		}
		return st.env.envGetAttr(obj, t.attr)
	case *nGetitem:
		obj, err := st.eval(fr, t.node)
		if err != nil {
			return nil, err
		}
		if sl, ok := t.arg.(*nSlice); ok {
			s, err := st.evalSlice(fr, sl)
			if err != nil {
				return nil, err
			}
			return pyGetItem(obj, s)
		}
		arg, err := st.eval(fr, t.arg)
		if err != nil {
			return nil, err
		}
		return st.env.envGetItem(obj, arg)
	case *nSlice:
		return st.evalSlice(fr, t)
	case *nFilter:
		var input Value
		if t.node != nil {
			v, err := st.eval(fr, t.node)
			if err != nil {
				return nil, err
			}
			input = v
		}
		return st.callFilterNode(fr, t, input)
	case *nTest:
		return st.callTestNode(fr, t)
	case *nCall:
		return st.evalCall(fr, t, nil)
	case *nMarkSafeIfAutoescape:
		v, err := st.eval(fr, t.expr)
		if err != nil {
			return nil, err
		}
		if !st.ctx.evalCtx.autoescape {
			return v, nil
		}
		s, err := ToString(v)
		if err != nil {
			return nil, err
		}
		return Markup(s), nil
	}
	return nil, runtimeErrorf("unknown expression")
}

func (st *state) evalList(fr *frame, nodes []node) ([]Value, error) {
	out := make([]Value, 0, len(nodes))
	for _, n := range nodes {
		v, err := st.eval(fr, n)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (st *state) evalSlice(fr *frame, n *nSlice) (Value, error) {
	s := &sliceVal{}
	var err error
	if n.start != nil {
		if s.start, err = st.eval(fr, n.start); err != nil {
			return nil, err
		}
	}
	if n.stop != nil {
		if s.stop, err = st.eval(fr, n.stop); err != nil {
			return nil, err
		}
	}
	if n.step != nil {
		if s.step, err = st.eval(fr, n.step); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (st *state) loadName(fr *frame, name string) (Value, error) {
	ident, ok := fr.syms.findRef(name)
	if !ok {
		return st.contextRef(fr).resolve(name), nil
	}
	v, found := fr.lookupIdent(ident)
	if !found || v == nil {
		return st.env.undefined("", false, nil, false, Str(name), true), nil
	}
	return v, nil
}

func (st *state) evalBinOp(fr *frame, n *nBinOp) (Value, error) {
	switch n.op {
	case "and":
		left, err := st.eval(fr, n.left)
		if err != nil {
			return nil, err
		}
		ok, err := Truthy(left)
		if err != nil {
			return nil, err
		}
		if !ok {
			return left, nil
		}
		return st.eval(fr, n.right)
	case "or":
		left, err := st.eval(fr, n.left)
		if err != nil {
			return nil, err
		}
		ok, err := Truthy(left)
		if err != nil {
			return nil, err
		}
		if ok {
			return left, nil
		}
		return st.eval(fr, n.right)
	}
	left, err := st.eval(fr, n.left)
	if err != nil {
		return nil, err
	}
	right, err := st.eval(fr, n.right)
	if err != nil {
		return nil, err
	}
	switch n.op {
	case "add":
		return binAdd(left, right)
	case "sub":
		return binSub(left, right)
	case "mul":
		return binMul(left, right)
	case "div":
		return binDiv(left, right)
	case "floordiv":
		return binFloorDiv(left, right)
	case "mod":
		return binMod(left, right)
	case "pow":
		return binPow(left, right)
	}
	return nil, runtimeErrorf("unknown operator %s", n.op)
}

func (st *state) evalUnaryOp(fr *frame, n *nUnaryOp) (Value, error) {
	v, err := st.eval(fr, n.node)
	if err != nil {
		return nil, err
	}
	switch n.op {
	case "not":
		ok, err := Truthy(v)
		if err != nil {
			return nil, err
		}
		return Bool(!ok), nil
	case "neg", "pos":
		if n.op == "neg" {
			return unaryNeg(v)
		}
		return unaryPos(v)
	}
	return nil, runtimeErrorf("unknown operator %s", n.op)
}

func (st *state) evalCompare(fr *frame, n *nCompare) (Value, error) {
	left, err := st.eval(fr, n.expr)
	if err != nil {
		return nil, err
	}
	for _, op := range n.ops {
		right, err := st.eval(fr, op.expr)
		if err != nil {
			return nil, err
		}
		res, err := compareOp(op.op, left, right)
		if err != nil {
			return nil, err
		}
		ok, err := Truthy(res)
		if err != nil {
			return nil, err
		}
		if !ok {
			return Bool(false), nil
		}
		left = right
	}
	return Bool(true), nil
}

// evalArgs evaluates call arguments.
func (st *state) evalArgs(fr *frame, ca callArgs) ([]Value, *Dict, error) {
	args, err := st.evalList(fr, ca.args)
	if err != nil {
		return nil, nil, err
	}
	kwargs := NewDict()
	for _, kw := range ca.kwargs {
		v, err := st.eval(fr, kw.value)
		if err != nil {
			return nil, nil, err
		}
		kwargs.setStr(kw.key, v)
	}
	if ca.dynArgs != nil {
		v, err := st.eval(fr, ca.dynArgs)
		if err != nil {
			return nil, nil, err
		}
		items, err := iterate(v)
		if err != nil {
			if u, ok := v.(*undefinedVal); ok {
				return nil, nil, u.fail()
			}
			return nil, nil, typeErrorf("argument after * must be an iterable, not %s", TypeName(v))
		}
		args = append(args, items...)
	}
	if ca.dynKwargs != nil {
		v, err := st.eval(fr, ca.dynKwargs)
		if err != nil {
			return nil, nil, err
		}
		d, ok := v.(*Dict)
		if !ok {
			if u, isU := v.(*undefinedVal); isU {
				return nil, nil, u.fail()
			}
			return nil, nil, typeErrorf("argument after ** must be a mapping, not %s", TypeName(v))
		}
		for i, k := range d.keys {
			s, ok := asString(k)
			if !ok {
				return nil, nil, typeErrorf("keywords must be strings")
			}
			kwargs.setStr(s, d.values[i])
		}
	}
	return args, kwargs, nil
}

func (st *state) evalCall(fr *frame, n *nCall, caller Value) (Value, error) {
	fn, err := st.eval(fr, n.node)
	if err != nil {
		return nil, err
	}
	args, kwargs, err := st.evalArgs(fr, n.callArgs)
	if err != nil {
		return nil, err
	}
	if caller != nil {
		kwargs.setStr("caller", caller)
	}
	return st.callValue(fr, fn, args, kwargs)
}

// callValue performs a call like Context.call does.
func (st *state) callValue(fr *frame, fn Value, args []Value, kwargs *Dict) (Value, error) {
	switch t := fn.(type) {
	case *funcVal:
		if t.ctxFn != nil {
			fc := st.filterCtx(fr)
			if fr.loopVars != nil && fr.loopVars.Len() > 0 {
				fc.ctx = fc.ctx.derived(fr.loopVars)
			}
			if fr.blockVars != nil && fr.blockVars.Len() > 0 {
				fc.ctx = fc.ctx.derived(fr.blockVars)
			}
			return t.ctxFn(fc, args, kwargs)
		}
		return t.fn(args, kwargs)
	case *macroVal:
		return t.call(args, kwargs, st.ctx.evalCtx.autoescape, true)
	}
	return callValueGeneric(st, fn, args, kwargs)
}

func callValueGeneric(st *state, fn Value, args []Value, kwargs *Dict) (Value, error) {
	switch t := fn.(type) {
	case *typeVal:
		return t.fn(args, kwargs)
	case *boundMethod:
		return t.fn(args, kwargs)
	case *funcVal:
		if t.ctxFn != nil {
			return nil, runtimeErrorf("Attempted to invoke a context function without context.")
		}
		return t.fn(args, kwargs)
	case *macroVal:
		return t.call(args, kwargs, false, false)
	case *joinerVal:
		if len(args) > 0 || kwargs.Len() > 0 {
			return nil, typeErrorf("Joiner.__call__() takes 1 positional argument but %d were given", len(args)+1)
		}
		if !t.used {
			t.used = true
			return Str(""), nil
		}
		return Str(t.sep), nil
	case *loopVal:
		if t.recurse == nil {
			return nil, typeErrorf("The loop must have the 'recursive' marker to be called recursively.")
		}
		if len(args) != 1 {
			return nil, typeErrorf("LoopContext.__call__() takes 2 positional arguments but %d were given", len(args)+1)
		}
		return t.recurse(args[0], t.depth0+1)
	case *blockRefVal:
		s, err := t.render()
		if err != nil {
			return nil, err
		}
		if t.ctx.evalCtx.autoescape {
			return Markup(s), nil
		}
		return Str(s), nil
	case *undefinedVal:
		return nil, t.fail()
	}
	return nil, typeErrorf("'%s' object is not callable", TypeName(fn))
}

// callValueSimple calls a callable without an active template context.
func callValueSimple(fn Value, args []Value, kwargs *Dict) (Value, error) {
	if kwargs == nil {
		kwargs = NewDict()
	}
	return callValueGeneric(nil, fn, args, kwargs)
}

// Call calls a callable value from Go, as Python code calling it would.
func Call(fn Value, args []Value, kwargs *Dict) (Value, error) {
	if kwargs == nil {
		kwargs = NewDict()
	}
	return callValueGeneric(nil, fn, args, kwargs)
}

func (st *state) callFilterNode(fr *frame, n *nFilter, input Value) (Value, error) {
	fn, ok := st.env.filters[n.name]
	if !ok {
		return nil, runtimeErrorf("No filter named %s found.", reprStr(n.name))
	}
	args, kwargs, err := st.evalArgs(fr, n.callArgs)
	if err != nil {
		return nil, err
	}
	all := append([]Value{input}, args...)
	return fn(st.filterCtx(fr), all, kwargs)
}

func (st *state) callTestNode(fr *frame, n *nTest) (Value, error) {
	fn, ok := st.env.tests[n.name]
	if !ok {
		return nil, runtimeErrorf("No test named %s found.", reprStr(n.name))
	}
	input, err := st.eval(fr, n.node)
	if err != nil {
		return nil, err
	}
	args, kwargs, err := st.evalArgs(fr, n.callArgs)
	if err != nil {
		return nil, err
	}
	all := append([]Value{input}, args...)
	return fn(st.filterCtx(fr), all, kwargs)
}

func (st *state) filterCtx(fr *frame) *fctx {
	return &fctx{env: st.env, st: st, fr: fr, ctx: st.contextRef(fr), evalCtx: st.ctx.evalCtx}
}
