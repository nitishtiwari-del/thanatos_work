package jinja

// lowerExpr lowers an expression node.
func (l *lowerer) lowerExpr(n Expr, f *frame, ff *frame) valFn {
	switch x := n.(type) {
	case *Const:
		v := x.value
		return func(fr *frameInst) (Value, *Error) { return v, nil }
	case *TemplateData:
		data := x.data
		return func(fr *frameInst) (Value, *Error) {
			if fr.ctx.evalCtx.autoescape() {
				return mkMk(data), nil
			}
			return mkStr(data), nil
		}
	case *Name:
		return l.lowerName(x, f, ff)
	case *NSRef:
		ref := f.symbols.ref(x.name)
		attr := x.attr
		return func(fr *frameInst) (Value, *Error) {
			v := slotGet(fr, ref)
			if v == missingV {
				return l.env.undefined2("", nil, false, mkStr(x.name)), nil
			}
			return l.env.getItemValue(v, mkStr(attr))
		}
	case *TupleNode:
		items := make([]valFn, 0, len(x.items))
		for _, item := range x.items {
			items = append(items, l.lowerExpr(item, f, ff))
		}
		n := len(items)
		return func(fr *frameInst) (Value, *Error) {
			out := make([]Value, 0, n)
			for _, it := range items {
				v, err := it(fr)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
			return tupleT{items: out}, nil
		}
	case *ListNode:
		items := make([]valFn, 0, len(x.items))
		for _, item := range x.items {
			items = append(items, l.lowerExpr(item, f, ff))
		}
		n := len(items)
		return func(fr *frameInst) (Value, *Error) {
			out := make([]Value, 0, n)
			for _, it := range items {
				v, err := it(fr)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
			return &listT{items: out}, nil
		}
	case *DictLit:
		pairs := make([]struct {
			k valFn
			v valFn
		}, 0, len(x.items))
		for _, pair := range x.items {
			pairs = append(pairs, struct {
				k valFn
				v valFn
			}{l.lowerExpr(pair.key, f, ff), l.lowerExpr(pair.value, f, ff)})
		}
		return func(fr *frameInst) (Value, *Error) {
			d := NewDict()
			for _, pair := range pairs {
				k, err := pair.k(fr)
				if err != nil {
					return nil, err
				}
				v, err := pair.v(fr)
				if err != nil {
					return nil, err
				}
				if err := d.Set(k, v); err != nil {
					return nil, err2Error(err)
				}
			}
			return d, nil
		}
	case *BinExpr:
		left := l.lowerExpr(x.left, f, ff)
		right := l.lowerExpr(x.right, f, ff)
		op := x.op
		if op == "and" || op == "or" {
			return func(fr *frameInst) (Value, *Error) {
				a, err := left(fr)
				if err != nil {
					return nil, err
				}
				t, terr := Truthy(a)
				if terr != nil {
					return nil, typeErrOf(terr)
				}
				if op == "and" && !t {
					return a, nil
				}
				if op == "or" && t {
					return a, nil
				}
				return right(fr)
			}
		}
		return func(fr *frameInst) (Value, *Error) {
			a, err := left(fr)
			if err != nil {
				return nil, err
			}
			b, err := right(fr)
			if err != nil {
				return nil, err
			}
			return binOp(op, a, b)
		}
	case *UnaryExpr:
		node := l.lowerExpr(x.target, f, ff)
		op := x.op
		return func(fr *frameInst) (Value, *Error) {
			v, err := node(fr)
			if err != nil {
				return nil, err
			}
			return unaryOp(op, v)
		}
	case *Concat:
		items := make([]valFn, 0, len(x.nodes))
		for _, item := range x.nodes {
			items = append(items, l.lowerExpr(item, f, ff))
		}
		return func(fr *frameInst) (Value, *Error) {
			vals := make([]Value, 0, len(items))
			for _, it := range items {
				v, err := it(fr)
				if err != nil {
					return nil, err
				}
				vals = append(vals, v)
			}
			if fr.ctx.evalCtx.autoescape() {
				return markupJoin(vals), nil
			}
			return strJoin(vals), nil
		}
	case *Compare:
		return l.lowerCompare(x, f, ff)
	case *Getattr:
		node := l.lowerExpr(x.target, f, ff)
		attr := x.attr
		return func(fr *frameInst) (Value, *Error) {
			v, err := node(fr)
			if err != nil {
				return nil, err
			}
			return l.env.getattrValue(v, attr)
		}
	case *Getitem:
		return l.lowerGetitem(x, f, ff)
	case *Slice:
		var start, stop, step valFn
		if x.start != nil {
			start = l.lowerExpr(x.start, f, ff)
		}
		if x.stop != nil {
			stop = l.lowerExpr(x.stop, f, ff)
		}
		if x.step != nil {
			step = l.lowerExpr(x.step, f, ff)
		}
		return func(fr *frameInst) (Value, *Error) {
			sv := sliceValue{}
			if start != nil {
				v, err := start(fr)
				if err != nil {
					return nil, err
				}
				sv.start = v
			}
			if stop != nil {
				v, err := stop(fr)
				if err != nil {
					return nil, err
				}
				sv.stop = v
			}
			if step != nil {
				v, err := step(fr)
				if err != nil {
					return nil, err
				}
				sv.step = v
			}
			return sv, nil
		}
	case *Filter:
		return l.lowerFilterApply(x, f, ff)
	case *Test:
		return l.lowerTest(x, f, ff)
	case *CondExpr:
		ifFrame := l.softOf(f)
		test := l.lowerExpr(x.test, ifFrame, ff)
		expr1 := l.lowerExpr(x.expr1, ifFrame, ff)
		var expr2 valFn
		if x.expr2 != nil {
			expr2 = l.lowerExpr(x.expr2, ifFrame, ff)
		}
		lineno := x.lineno
		position := l.position(lineno)
		return func(fr *frameInst) (Value, *Error) {
			tv, err := test(fr)
			if err != nil {
				return nil, err
			}
			b, err2 := Truthy(tv)
			if err2 != nil {
				return nil, err2Error(err2)
			}
			if b {
				return expr1(fr)
			}
			if expr2 != nil {
				return expr2(fr)
			}
			return undefinedForClass("Undefined",
				"the inline if-expression on "+position+
					" evaluated to false and no else section was defined.", "", true), nil
		}
	case *CallNode:
		return l.lowerCallExpr(x, f, ff, false, refKey{})
	case *MarkSafe:
		node := l.lowerExpr(x.target, f, ff)
		return func(fr *frameInst) (Value, *Error) {
			v, err := node(fr)
			if err != nil {
				return nil, err
			}
			if s, ok := v.(strT); ok {
				return mkMk(s.s), nil
			}
			return mkMk(strOf(v)), nil
		}
	case *MarkSafeIfAutoescape:
		node := l.lowerExpr(x.target, f, ff)
		return func(fr *frameInst) (Value, *Error) {
			v, err := node(fr)
			if err != nil {
				return nil, err
			}
			if fr.ctx.evalCtx.autoescape() {
				if s, ok := v.(strT); ok {
					return mkMk(s.s), nil
				}
				return mkMk(strOf(v)), nil
			}
			return v, nil
		}
	case *ContextReference:
		return func(fr *frameInst) (Value, *Error) { return fr.ctx, nil }
	case *DerivedContextReference:
		derived := l.contextDerived(f)
		return func(fr *frameInst) (Value, *Error) {
			return derived(fr)
		}
	}
	return func(fr *frameInst) (Value, *Error) {
		l.fail("internal compiler error: unknown expression "+nodeTypeName(n), linenoOf(n))
		return nil, l.failErr
	}
}

// position mirrors CodeGenerator.position.
func (l *lowerer) position(lineno int) string {
	rv := "line " + itoa(lineno)
	if l.name != "" {
		rv = rv + " in " + quoteStr(l.name)
	}
	return rv
}

// lowerName mirrors visit_Name.
func (l *lowerer) lowerName(x *Name, f *frame, ff *frame) valFn {
	ref := f.symbols.ref(x.name)
	if x.ctx == "store" {
		if len(l.assignStack) > 0 && (f.toplevel || f.loopFrame || f.blockFrame) {
			l.assignStack[len(l.assignStack)-1][x.name] = true
		}
	}
	if x.ctx != "load" {
		return func(fr *frameInst) (Value, *Error) {
			return slotGet(fr, ref), nil
		}
	}
	// parameters are always defined; skip the undefined check for them
	load, isParam := f.symbols.findLoad(ref)
	if isParam && load.action == varLoadParameter && !l.parameterIsUndeclared(ref.key) {
		return func(fr *frameInst) (Value, *Error) {
			return slotGet(fr, ref), nil
		}
	}
	name := x.name
	return func(fr *frameInst) (Value, *Error) {
		v := slotGet(fr, ref)
		if v == missingV || v == nil {
			return l.env.undefined2("", nil, false, mkStr(name)), nil
		}
		return v, nil
	}
}

// parameterIsUndeclared mirrors parameter_is_undeclared.
func (l *lowerer) parameterIsUndeclared(target string) bool {
	if len(l.paramDefBlock) == 0 {
		return false
	}
	return l.paramDefBlock[len(l.paramDefBlock)-1][target]
}

// lowerCompare mirrors visit_Compare.
func (l *lowerer) lowerCompare(x *Compare, f *frame, ff *frame) valFn {
	first := l.lowerExpr(x.first, f, ff)
	type operand struct {
		op  string
		val valFn
	}
	ops := make([]operand, 0, len(x.ops))
	for _, o := range x.ops {
		ops = append(ops, operand{op: o.op, val: l.lowerExpr(o.operand, f, ff)})
	}
	return func(fr *frameInst) (Value, *Error) {
		left, err := first(fr)
		if err != nil {
			return nil, err
		}
		for _, o := range ops {
			right, err := o.val(fr)
			if err != nil {
				return nil, err
			}
			v, err := pyCmp(o.op, left, right)
			if err != nil {
				return nil, err
			}
			b, ok := v.(boolT)
			if !ok || !bool(b) {
				return boolT(false), nil
			}
			left = right
		}
		return boolT(true), nil
	}
}

// lowerGetitem mirrors visit_Getitem.
func (l *lowerer) lowerGetitem(x *Getitem, f *frame, ff *frame) valFn {
	node := l.lowerExpr(x.target, f, ff)
	arg := l.lowerExpr(x.arg, f, ff)
	return func(fr *frameInst) (Value, *Error) {
		v, err := node(fr)
		if err != nil {
			return nil, err
		}
		a, err2 := arg(fr)
		if err2 != nil {
			return nil, err2
		}
		if _, isSlice := a.(sliceValue); isSlice {
			return builtinGetitem(v, a)
		}
		return l.env.getItemValue(v, a)
	}
}

// builtinGetitemSlice applies a slice to a value.
func builtinGetitemSlice(v Value, sl sliceValue) (Value, *Error) {
	return builtinGetitem(v, sl)
}

// callArgsValue evaluates the call arguments of a call-like node.
type callArgsValue struct {
	pos       []Value
	kwargs    *Dict
	dynArgs   Value
	dynKwargs Value
}

func (l *lowerer) lowerArgList(args []Expr, kwargs []*Keyword, dynArgs, dynKwargs Expr,
	f *frame, ff *frame) func(*frameInst) (*callArgsValue, *Error) {
	argFns := make([]valFn, 0, len(args))
	for _, a := range args {
		argFns = append(argFns, l.lowerExpr(a, f, ff))
	}
	kwFns := make([]struct {
		key string
		val valFn
	}, 0, len(kwargs))
	for _, kw := range kwargs {
		kwFns = append(kwFns, struct {
			key string
			val valFn
		}{kw.key, l.lowerExpr(kw.value, f, ff)})
	}
	var dynArgFn, dynKwFn valFn
	if dynArgs != nil {
		dynArgFn = l.lowerExpr(dynArgs, f, ff)
	}
	if dynKwargs != nil {
		dynKwFn = l.lowerExpr(dynKwargs, f, ff)
	}
	return func(fr *frameInst) (*callArgsValue, *Error) {
		rv := &callArgsValue{kwargs: NewDict()}
		rv.pos = make([]Value, 0, len(argFns))
		for _, a := range argFns {
			v, err := a(fr)
			if err != nil {
				return nil, err
			}
			rv.pos = append(rv.pos, v)
		}
		for _, k := range kwFns {
			v, err := k.val(fr)
			if err != nil {
				return nil, err
			}
			rv.kwargs.Set(mkStr(k.key), v)
		}
		if dynArgFn != nil {
			v, err := dynArgFn(fr)
			if err != nil {
				return nil, err
			}
			rv.dynArgs = v
		}
		if dynKwFn != nil {
			v, err := dynKwFn(fr)
			if err != nil {
				return nil, err
			}
			rv.dynKwargs = v
		}
		return rv, nil
	}
}
