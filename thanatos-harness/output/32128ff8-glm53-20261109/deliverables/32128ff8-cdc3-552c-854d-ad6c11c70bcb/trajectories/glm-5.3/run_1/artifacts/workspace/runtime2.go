package jinja

import (
	"math/big"
	"strings"
)

// iteratorFn yields items until done.  Errors carry Python exceptions.
type iteratorFn func() (Value, bool, *Error)

// iterOf creates an iterator over an iterable value, or an error when
// the value is not iterable.
func iterOf(v Value) (iteratorFn, *Error) {
	switch x := v.(type) {
	case *listT:
		i := 0
		return func() (Value, bool, *Error) {
			if i < len(x.items) {
				v := x.items[i]
				i++
				return v, false, nil
			}
			return nil, true, nil
		}, nil
	case tupleT:
		items := x.items
		i := 0
		return func() (Value, bool, *Error) {
			if i < len(items) {
				v := items[i]
				i++
				return v, false, nil
			}
			return nil, true, nil
		}, nil
	case strT:
		runes := []rune(x.s)
		i := 0
		return func() (Value, bool, *Error) {
			if i < len(runes) {
				v := mkStr(string(runes[i]))
				i++
				return v, false, nil
			}
			return nil, true, nil
		}, nil
	case *Dict:
		keys := x.Keys()
		size := len(keys)
		i := 0
		return func() (Value, bool, *Error) {
			if x.Len() != size {
				return nil, false, runtimeError("dictionary changed size during iteration")
			}
			if i < len(keys) {
				v := keys[i]
				i++
				return v, false, nil
			}
			return nil, true, nil
		}, nil
	case rangeT:
		n := x.length()
		i := int64(0)
		return func() (Value, bool, *Error) {
			if i < n {
				v := mkInt(big.NewInt(x.start + i*x.step))
				i++
				return v, false, nil
			}
			return nil, true, nil
		}, nil
	case viewT:
		items := x.items()
		i := 0
		return func() (Value, bool, *Error) {
			if i < len(items) {
				v := items[i]
				i++
				return v, false, nil
			}
			return nil, true, nil
		}, nil
	case *genT:
		done := false
		return func() (Value, bool, *Error) {
			if done {
				return nil, true, nil
			}
			v, exhausted, err := x.next()
			if err != nil {
				done = true
				return nil, false, err
			}
			if exhausted {
				done = true
				return nil, true, nil
			}
			return v, false, nil
		}, nil
	case *loopT:
		// LoopContext is its own iterator yielding (item, loop).
		return func() (Value, bool, *Error) {
			v, ok, err := x.nextItem()
			if err != nil {
				return nil, false, err
			}
			if !ok {
				return nil, true, nil
			}
			return tupleT{items: []Value{v, x}}, false, nil
		}, nil
	case *groupTupleT:
		// _GroupTuple is a sequence of (grouper, list), iterable as
		// often as its caller likes.
		items := []Value{x.grouper, x.list}
		i := 0
		return func() (Value, bool, *Error) {
			if i < len(items) {
				v := items[i]
				i++
				return v, false, nil
			}
			return nil, true, nil
		}, nil
	case *undefinedT:
		if x.cls == "StrictUndefined" {
			return nil, x.fail(nil)
		}
		return func() (Value, bool, *Error) { return nil, true, nil }, nil
	}
	return nil, typeError("'%s' object is not iterable", TypeName(v))
}

// hasLength reports whether the value has a len().
func hasLength(v Value) bool {
	switch v.(type) {
	case *listT, tupleT, strT, *Dict, rangeT, viewT:
		return true
	}
	return false
}

// lengthOf implements len() or its TypeError.
func lengthOf(v Value) (int64, *Error) {
	switch x := v.(type) {
	case *listT:
		return int64(len(x.items)), nil
	case tupleT:
		return int64(len(x.items)), nil
	case strT:
		return int64(len([]rune(x.s))), nil
	case *Dict:
		return int64(x.Len()), nil
	case rangeT:
		return x.length(), nil
	case viewT:
		return int64(len(x.items())), nil
	case *groupTupleT:
		return 2, nil
	case *undefinedT:
		if x.cls == "StrictUndefined" {
			return 0, x.fail(nil)
		}
		return 0, nil
	case *loopT:
		n, err := x.length()
		return n, err
	case *lazyJoinT:
		return 0, typeError("object of type 'str' has no len()")
	}
	return 0, typeError("object of type '%s' has no len()", TypeName(v))
}

// loopT mirrors runtime.LoopContext.
type loopT struct {
	iterable    Value
	it          iteratorFn
	undefinedC  string
	recurse     func(reciter Value, lrf Value, depth int64) ([]Value, *Error)
	depth0      int64
	index0      int64
	lengthKnown bool
	lengthV     int64
	after       Value
	current     Value
	before      Value
	lastChanged Value
}

func (*loopT) value() {}

func newLoopT(iterable Value, it iteratorFn, undefClass string,
	recurse func(reciter Value, lrf Value, depth int64) ([]Value, *Error), depth0 int64) (*loopT, *Error) {
	return &loopT{
		iterable:    iterable,
		it:          it,
		undefinedC:  undefClass,
		recurse:     recurse,
		depth0:      depth0,
		index0:      -1,
		after:       missingV,
		current:     missingV,
		before:      missingV,
		lastChanged: missingV,
	}, nil
}

// nextItem implements LoopContext.__next__.
func (l *loopT) nextItem() (Value, bool, *Error) {
	if debugLoop {
		println("debugLoop: nextItem index0=", l.index0)
	}
	var rv Value
	if l.after != missingV && l.after != nil {
		rv = l.after
		l.after = missingV
	} else {
		v, done, err := l.it()
		if err != nil {
			return nil, false, err
		}
		if done {
			return nil, true, nil
		}
		rv = v
	}
	l.index0++
	l.before = l.current
	l.current = rv
	return rv, false, nil
}

// peekNext implements LoopContext._peek_next.
func (l *loopT) peekNext() (Value, bool, *Error) {
	if l.after != missingV && l.after != nil {
		return l.after, true, nil
	}
	v, done, err := l.it()
	if err != nil {
		return nil, false, err
	}
	if done {
		return missingV, false, nil
	}
	l.after = v
	return v, true, nil
}

// length implements LoopContext.length.
func (l *loopT) length() (int64, *Error) {
	if l.lengthKnown {
		return l.lengthV, nil
	}
	if hasLength(l.iterable) {
		n, err := lengthOf(l.iterable)
		if err != nil {
			return 0, err
		}
		l.lengthV = n
		l.lengthKnown = true
		return n, nil
	}
	var items []Value
	for {
		v, done, err := l.it()
		if err != nil {
			return 0, err
		}
		if done {
			break
		}
		items = append(items, v)
	}
	i := 0
	it := func() (Value, bool, *Error) {
		if i < len(items) {
			v := items[i]
			i++
			return v, false, nil
		}
		return nil, true, nil
	}
	l.it = it
	extra := int64(0)
	if l.after != missingV && l.after != nil {
		extra = 1
	}
	l.lengthV = int64(len(items)) + l.index0 + 1 + extra
	l.lengthKnown = true
	return l.lengthV, nil
}

func (l *loopT) index() int64 { return l.index0 + 1 }
func (l *loopT) revindex0() (int64, *Error) {
	n, err := l.length()
	return n - l.index(), err
}
func (l *loopT) revindex() (int64, *Error) {
	n, err := l.length()
	return n - l.index0, err
}
func (l *loopT) first() bool { return l.index0 == 0 }
func (l *loopT) last() (bool, *Error) {
	_, ok, err := l.peekNext()
	if err != nil {
		return false, err
	}
	return !ok, nil
}
func (l *loopT) depth() int64 { return l.depth0 + 1 }

func (l *loopT) previtem() (Value, *Error) {
	if l.first() {
		return undefinedForClass(l.undefinedC, "there is no previous item", "", true), nil
	}
	return l.before, nil
}

func (l *loopT) nextitem() (Value, *Error) {
	rv, ok, err := l.peekNext()
	if err != nil {
		return nil, err
	}
	if !ok {
		return undefinedForClass(l.undefinedC, "there is no next item", "", true), nil
	}
	return rv, nil
}

func (l *loopT) cycle(args []Value) (Value, *Error) {
	if len(args) == 0 {
		return nil, typeError("no items for cycling given")
	}
	if l.index0 < 0 {
		l.index0 = 0
	}
	return args[l.index0%int64(len(args))], nil
}

func (l *loopT) changed(args []Value) bool {
	if l.lastChanged == missingV || !eqValues(l.lastChanged, tupleT{items: args}) {
		l.lastChanged = tupleT{items: args}
		return true
	}
	return false
}

// callRecursive implements LoopContext.__call__.
func (l *loopT) callRecursive(iterable Value) (Value, *Error) {
	if l.recurse == nil {
		return nil, typeError("The loop must have the 'recursive' marker to be called recursively.")
	}
	items, err := l.recurse(iterable, l, l.depth())
	if err != nil {
		return nil, err
	}
	return mkStr(concatItems(items)), nil
}

// undefinedForClass builds an undefined of the given class.
func undefinedForClass(cls, hint string, name string, hasHint bool) Value {
	u := &undefinedT{cls: cls}
	if hasHint {
		u.hint = hint
	} else {
		u.name = name
	}
	return u
}

// macroT mirrors runtime.Macro.
type macroT struct {
	env           *Environment
	mfn           *macroFn
	fr            *frameInst
	argumentCount int
	name          string
	// the macro of a call block has no name, which the original
	// passes to Macro as None
	nameNone          bool
	arguments         []string
	catchKwargs       bool
	catchVarargs      bool
	caller            bool
	explicitCaller    bool
	defaultAutoescape bool
}

// macroNameRepr gives the macro name the way repr() formats it.
func macroNameRepr(m *macroT) string {
	if m.nameNone {
		return "None"
	}
	return quoteStr(m.name)
}

func (*macroT) value() {}

// call mirrors Macro.__call__.
func (m *macroT) call(evalCtx *EvalContext, args []Value, kwargs *Dict) (Value, *Error) {
	autoescape := false
	if evalCtx != nil {
		autoescape = evalCtx.autoescape()
	} else {
		autoescape = m.defaultAutoescape
	}
	arguments := make([]Value, 0, len(m.arguments)+4)
	for _, a := range args {
		if int(len(arguments)) < m.argumentCount {
			arguments = append(arguments, a)
		}
	}
	off := len(arguments)
	if len(args) < m.argumentCount {
		off = len(args)
	}
	foundCaller := false
	if off != m.argumentCount {
		for _, name := range m.arguments[off:] {
			var value Value = missingV
			if kwargs != nil {
				if v, ok := popKwarg(kwargs, name); ok {
					value = v
				}
			}
			if name == "caller" {
				foundCaller = true
			}
			arguments = append(arguments, value)
		}
	} else {
		foundCaller = m.explicitCaller
	}
	if m.caller && !foundCaller {
		caller := Value(nil)
		if kwargs != nil {
			if v, ok := popKwarg(kwargs, "caller"); ok {
				caller = v
			}
		}
		if caller == nil {
			caller = m.env.undefined2("No caller defined", nil, false, nil)
		}
		arguments = append(arguments, caller)
	}
	if m.catchKwargs {
		kw := NewDict()
		if kwargs != nil {
			for _, e := range kwargs.entries {
				kw.Set(e.key, e.val)
			}
		}
		arguments = append(arguments, kw)
	} else if kwargs != nil && kwargs.Len() > 0 {
		if _, ok := kwargs.Get(mkStr("caller")); ok {
			return nil, typeError(
				"macro %s was invoked with two values for the special caller argument. This is most likely a bug.",
				macroNameRepr(m))
		}
		first := kwargs.entries[0].key
		return nil, typeError("macro %s takes no keyword argument %s",
			macroNameRepr(m), reprOf(first))
	}
	if m.catchVarargs {
		if len(args) > m.argumentCount {
			rest := args[m.argumentCount:]
			if rest == nil {
				rest = []Value{}
			}
			arguments = append(arguments, tupleT{items: append([]Value{}, rest...)})
		} else {
			arguments = append(arguments, tupleT{items: []Value{}})
		}
	} else if len(args) > m.argumentCount {
		return nil, typeError("macro %s takes not more than %d argument(s)",
			macroNameRepr(m), len(m.arguments))
	}
	rv, err := m.invoke(arguments)
	if err != nil {
		return nil, err
	}
	if autoescape {
		if s, ok := rv.(strT); ok {
			return mkMk(s.s), nil
		}
	}
	return rv, nil
}

func (m *macroT) invoke(arguments []Value) (Value, *Error) {
	fn := m.mfn
	items, err := invokeWithParams(fn.fn, m.fr, fn.paramSlots, arguments)
	if err != nil {
		return nil, err
	}
	return mkStr(concatItems(items)), nil
}

// invokeWithParams runs a compiled function with its parameters bound.
func invokeWithParams(cf *compiledFunc, parent *frameInst, paramSlots []refKey,
	arguments []Value) ([]Value, *Error) {
	out := []Value{}
	fr := &frameInst{level: cf.level, slots: map[string]Value{}, parent: parent, ctx: parent.ctx}
	for k, v := range cf.slots {
		fr.slots[k] = v
	}
	for i, slot := range paramSlots {
		if i < len(arguments) {
			fr.slots[slot.key] = arguments[i]
		}
	}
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

// callValueCtx mirrors Context.call for any callable value.
func callValueCtx(ctx *Context, obj Value, args []Value, kwargs *Dict) (Value, *Error) {
	if kwargs != nil {
		delKwarg(kwargs, "_block_vars")
		delKwarg(kwargs, "_loop_vars")
	}
	return callValue(ctx, obj, args, kwargs)
}

// callValue dispatches a call to a callable value.
func callValue(ctx *Context, obj Value, args []Value, kwargs *Dict) (Value, *Error) {
	var ec *EvalContext
	if ctx != nil {
		ec = ctx.evalCtx
	}
	switch fn := obj.(type) {
	case *pyFuncT:
		return callPyFuncBody(ctx, fn, args, kwargs)
	case *macroT:
		if ctx != nil {
			if err := ctx.enterCall(); err != nil {
				return nil, err
			}
			defer func() { ctx.depth-- }()
		}
		return fn.call(ec, args, kwargs)
	case *blockRefT:
		return fn.call()
	case *classT:
		return fn.construct(args, kwargs)
	case *joinerT:
		if len(args) != 0 || (kwargs != nil && kwargs.Len() != 0) {
			return nil, typeError("Joiner() takes no arguments")
		}
		return mkStr(fn.call()), nil
	case *cyclerT:
		return nil, typeError("'Cycler' object is not callable")
	case *loopT:
		if len(args) == 0 {
			return nil, typeError("__call__() missing 1 required positional argument: 'iterable'")
		}
		if len(args) > 1 {
			return nil, typeError("__call__() takes 1 positional argument but %d were given", len(args))
		}
		if ctx != nil {
			if err := ctx.enterCall(); err != nil {
				return nil, err
			}
			defer func() { ctx.depth-- }()
		}
		return fn.callRecursive(args[0])
	case *undefinedT:
		return nil, fn.fail(nil)
	case *moduleT:
		return nil, typeError("'TemplateModule' object is not callable")
	case *boundMethodT:
		return fn.fn(args, kwargs)
	case *genT:
		return nil, typeError("'%s' object is not callable", TypeName(obj))
	case callable:
		return fn.call(ctx, args, kwargs)
	}
	return nil, typeError("'%s' object is not callable", TypeName(obj))
}

func argsToValue(args []Value) Value {
	if len(args) == 0 {
		return tupleT{items: []Value{}}
	}
	return tupleT{items: append([]Value{}, args...)}
}

// pyFuncT wraps a Go callable as a Python callable value.
type pyFuncT struct {
	name    string
	builtin bool
	fn      Func
	sig     *pySignature
	passArg int
}

func (*pyFuncT) value() {}

// callPyFuncBody invokes a Go-defined function after argument checking
// that reproduces the original TypeError messages.
func callPyFuncBody(c *Context, fn *pyFuncT, args []Value, kwargs *Dict) (Value, *Error) {
	if fn.sig != nil {
		if err := checkCallArgs(fn.sig, args, kwargs); err != nil {
			return nil, err
		}
	}
	if kwargs == nil {
		kwargs = NewDict()
	}
	v, err := fn.fn(args, kwargs)
	if err != nil {
		return nil, err2Error(err)
	}
	return v, nil
}

// classT represents a callable class (range, dict, cycler, joiner, namespace).
type classT struct {
	name   string
	module string
	kind   string
}

func (*classT) value() {}

// construct implements calling the class.
func (cl *classT) construct(args []Value, kwargs *Dict) (Value, *Error) {
	switch cl.kind {
	case "range":
		return makeRange(args)
	case "safe_range":
		r, err := makeRange(args)
		if err != nil {
			return nil, err
		}
		if r.(rangeT).length() > maxRange {
			return nil, overflowError("Range too big. The sandbox blocks ranges larger than MAX_RANGE (%d).", maxRange)
		}
		return r, nil
	case "dict":
		return makeDictCall(args, kwargs)
	case "cycler":
		if len(args) == 0 {
			return nil, runtimeError("at least one item has to be provided")
		}
		return newCycler(args), nil
	case "joiner":
		sep := ", "
		if len(args) > 0 {
			s, err := strOfErr(args[0])
			if err != nil {
				return nil, err
			}
			sep = s
		}
		if kwargs != nil {
			if v, ok := kwargs.Get(mkStr("sep")); ok {
				s, err := strOfErr(v)
				if err != nil {
					return nil, err
				}
				sep = s
			}
		}
		return &joinerT{sep: sep}, nil
	case "namespace":
		ns := &namespaceT{attrs: NewDict()}
		if len(args) > 0 {
			if d, ok := args[0].(*Dict); ok {
				for _, e := range d.entries {
					ns.attrs.Set(e.key, e.val)
				}
			} else {
				return nil, typeError("'%.200s' object is not a mapping", TypeName(args[0]))
			}
			if len(args) > 1 {
				return nil, typeError("dict expected at most 1 argument, got %d", len(args))
			}
		}
		if kwargs != nil {
			for _, e := range kwargs.entries {
				ns.attrs.Set(e.key, e.val)
			}
		}
		return ns, nil
	}
	return nil, typeError("cannot construct %s", cl.name)
}

func makeRange(args []Value) (Value, *Error) {
	start, stop, step := int64(0), int64(0), int64(1)
	switch len(args) {
	case 0:
		return nil, typeError("range expected 1 argument, got 0")
	case 1:
		i, err := toIndex(args[0])
		if err != nil {
			return nil, err
		}
		stop = int64(i)
	case 2, 3:
		i, err := toIndex(args[0])
		if err != nil {
			return nil, err
		}
		start = int64(i)
		i, err = toIndex(args[1])
		if err != nil {
			return nil, err
		}
		stop = int64(i)
		if len(args) == 3 {
			i, err = toIndex(args[2])
			if err != nil {
				return nil, err
			}
			step = int64(i)
		}
	default:
		return nil, typeError("range expected at most 3 arguments, got %d", len(args))
	}
	if step == 0 {
		return nil, valueError("range() arg 3 must not be zero")
	}
	return rangeT{start: start, stop: stop, step: step}, nil
}

func makeDictCall(args []Value, kwargs *Dict) (Value, *Error) {
	d := NewDict()
	if len(args) > 0 {
		if src, ok := args[0].(*Dict); ok {
			for _, e := range src.entries {
				d.Set(e.key, e.val)
			}
		} else {
			items, ok, gerr := iterableItems(args[0], true)
			if gerr != nil {
				return nil, gerr
			}
			if !ok {
				if u, isU := args[0].(*undefinedT); isU {
					if u.cls == "StrictUndefined" {
						return nil, u.fail(nil)
					}
					return d, nil
				}
				return nil, typeError("'%s' object is not iterable", TypeName(args[0]))
			}
			for i, it := range items {
				pair, isPair := it.(tupleT)
				if !isPair || len(pair.items) != 2 {
					return nil, typeError("cannot convert dictionary update sequence element #%d to a sequence", i)
				}
				if err := d.Set(pair.items[0], pair.items[1]); err != nil {
					return nil, err2Error(err)
				}
			}
		}
		if len(args) > 1 {
			return nil, typeError("dict expected at most 1 argument, got %d", len(args))
		}
	}
	if kwargs != nil {
		for _, e := range kwargs.entries {
			d.Set(e.key, e.val)
		}
	}
	return d, nil
}

// getattrValue implements environment.getattr: the attribute first,
// the subscript as a fallback, an undefined value last.
func (e *Environment) getattrValue(obj Value, attribute string) (Value, *Error) {
	if e.sandboxed {
		return e.sandboxGetattr(obj, attribute)
	}
	v, ok, err := builtinGetattr(obj, attribute)
	if err != nil {
		return nil, err
	}
	if ok {
		return v, nil
	}
	if v, err := builtinGetitem(obj, mkStr(attribute)); err == nil {
		return v, nil
	} else if !isAccessFallbackErr(err) {
		return nil, err
	}
	return e.undefined2("", obj, true, mkStr(attribute)), nil
}

// getItemValue implements environment.getitem: the subscript first,
// the attribute as a fallback, an undefined value last.
func (e *Environment) getItemValue(obj Value, arg Value) (Value, *Error) {
	if e.sandboxed {
		return e.sandboxGetitem(obj, arg)
	}
	if v, err := builtinGetitem(obj, arg); err == nil {
		return v, nil
	} else if !isAccessFallbackErr(err) {
		return nil, err
	}
	if s, ok := arg.(strT); ok {
		if v, ok2, err2 := builtinGetattr(obj, s.s); err2 != nil {
			return nil, err2
		} else if ok2 {
			return v, nil
		}
	}
	return e.undefined2("", obj, true, arg), nil
}

// isAccessFallbackErr reports whether the error is one environment
// getattr/getitem swallow while falling back, like the original only
// catches TypeError and LookupError there.
func isAccessFallbackErr(err *Error) bool {
	if err == nil {
		return false
	}
	switch err.Class {
	case "TypeError", "LookupError", "IndexError", "KeyError":
		return true
	}
	return false
}

func keyNameOf(arg Value) string {
	if s, ok := arg.(strT); ok {
		return s.s
	}
	if u, ok := arg.(*undefinedT); ok {
		u.fail(nil)
		return ""
	}
	return reprOf(arg)
}

// builtinGetattr resolves the attribute names the builtins support.
func builtinGetattr(obj Value, name string) (Value, bool, *Error) {
	switch x := obj.(type) {
	case strT:
		if v, ok := strMethod(x, name); ok {
			return v, true, nil
		}
	case *listT:
		if v, ok := listMethod(x, name); ok {
			return v, true, nil
		}
	case tupleT:
		if v, ok := listMethod(&listT{items: x.items}, name); ok {
			if name == "count" || name == "index" {
				return v, true, nil
			}
		}
		v, ok := boundSeqMethod(x.items, name)
		return v, ok, nil
	case *Dict:
		if v, ok := dictMethod(x, name); ok {
			return v, true, nil
		}
	case intT:
		if v, ok := intMethod(x, name); ok {
			return v, true, nil
		}
	case boolT:
		if v, ok := intMethod(intT{n: big.NewInt(b2i(bool(x)))}, name); ok {
			return v, true, nil
		}
	case floatT:
		if v, ok := floatMethod(x, name); ok {
			return v, true, nil
		}
	case rangeT:
		if v, ok := rangeMethod(x, name); ok {
			return v, true, nil
		}
	case *loopT:
		if v, ok := loopMethod(x, name); ok {
			return v, true, nil
		}
		if v, ok, err := loopAttr(x, name); err != nil || ok {
			return v, ok, err
		}
	case *namespaceT:
		if v, ok := x.attrs.Get(mkStr(name)); ok {
			return v, true, nil
		}
	case *macroT:
		switch name {
		case "name":
			if x.nameNone {
				return noneV, true, nil
			}
			return mkStr(x.name), true, nil
		case "arguments":
			out := make([]Value, 0, len(x.arguments))
			for _, a := range x.arguments {
				out = append(out, mkStr(a))
			}
			return tupleT{items: out}, true, nil
		case "catch_kwargs":
			return Bool(x.catchKwargs), true, nil
		case "catch_varargs":
			return Bool(x.catchVarargs), true, nil
		case "caller":
			return Bool(x.caller), true, nil
		}
	case *moduleT:
		if v, ok := x.exported[name]; ok {
			return v, true, nil
		}
	case *cyclerT:
		switch name {
		case "current":
			return x.current, true, nil
		case "next":
			// Cycler is a plain class, so its bound methods have
			// the type name "method".
			return methodValueBound("jinja2.utils.Cycler", name, pyMethod(func(args []Value, kwargs *Dict) (Value, *Error) {
				return x.nextItem()
			})), true, nil
		case "reset":
			return methodValueBound("jinja2.utils.Cycler", name, pyMethod(func(args []Value, kwargs *Dict) (Value, *Error) {
				if err := x.reset(); err != nil {
					return nil, err
				}
				return noneV, nil
			})), true, nil
		}
	case *groupTupleT:
		// _GroupTuple exposes its namedtuple fields as attributes.
		switch name {
		case "grouper":
			return x.grouper, true, nil
		case "list":
			return x.list, true, nil
		}
	case *undefinedT:
		// Undefined.__getattr__ raises AttributeError for dunder names
		// (the getitem fallback then fails with the undefined's own
		// error); other names fail directly.  ChainableUndefined
		// returns another undefined instead.
		if x.cls == "ChainableUndefined" {
			return x, true, nil
		}
		if len(name) >= 4 && strings.HasPrefix(name, "__") && strings.HasSuffix(name, "__") {
			return nil, false, nil
		}
		return nil, false, x.fail(nil)
	case *blockRefT:
		if name == "super" {
			return x.superRef(), true, nil
		}
	case *templateRefT:
		if blocks, ok := x.ctx.blocks[name]; ok {
			return &blockRefT{name: name, ctx: x.ctx, stack: blocks, depth: 0}, true, nil
		}
	}
	return nil, false, nil
}

// loopAttr implements the LoopContext properties.
func loopAttr(x *loopT, name string) (Value, bool, *Error) {
	switch name {
	case "index":
		return newInt(x.index0 + 1), true, nil
	case "index0":
		return newInt(x.index0), true, nil
	case "revindex":
		n, err := x.length()
		if err != nil {
			return nil, true, err
		}
		return newInt(n - x.index0), true, nil
	case "revindex0":
		n, err := x.length()
		if err != nil {
			return nil, true, err
		}
		return newInt(n - x.index0 - 1), true, nil
	case "first":
		return boolT(x.index0 == 0), true, nil
	case "last":
		_, ok, err := x.peekNext()
		if err != nil {
			return nil, true, err
		}
		return boolT(!ok), true, nil
	case "length":
		n, err := x.length()
		if err != nil {
			return nil, true, err
		}
		return newInt(n), true, nil
	case "depth":
		return newInt(x.depth0 + 1), true, nil
	case "depth0":
		return newInt(x.depth0), true, nil
	case "previtem":
		if x.before == missingV || x.before == nil {
			u := &undefinedT{cls: x.undefinedC, hint: "there is no previous item"}
			return u, true, nil
		}
		return x.before, true, nil
	case "nextitem":
		v, ok, err := x.peekNext()
		if err != nil {
			return nil, true, err
		}
		if !ok {
			u := &undefinedT{cls: x.undefinedC, hint: "there is no next item"}
			return u, true, nil
		}
		return v, true, nil
	}
	return nil, false, nil
}

// builtinGetitem implements Python subscript access.
func builtinGetitem(obj Value, arg Value) (Value, *Error) {
	switch x := obj.(type) {
	case strT:
		return strGetitem(x, arg)
	case *listT:
		return seqGetitem(x.items, "list", arg)
	case tupleT:
		return seqGetitem(x.items, "tuple", arg)
	case *groupTupleT:
		return seqGetitem([]Value{x.grouper, x.list}, "tuple", arg)
	case *Dict:
		return x.getitem(arg)
	case rangeT:
		if sl, ok := arg.(sliceValue); ok {
			return rangeSlice(x, sl), nil
		}
		i, err := toIndex(arg)
		if err != nil {
			return nil, err
		}
		return x.getitem(int64(i))
	}
	if sl, ok := arg.(sliceValue); ok {
		return sliceValueOp(obj, sl)
	}
	if isUndefined(obj) {
		u := obj.(*undefinedT)
		if u.cls == "ChainableUndefined" {
			return u, nil
		}
		return nil, u.fail(nil)
	}
	return nil, typeError("'%s' object is not subscriptable", TypeName(obj))
}

// sliceValue is the runtime form of a slice.
type sliceValue struct {
	start, stop, step Value // nil for absent
}

func (sliceValue) value() {}

// sliceIndices computes Python slice bounds.
func sliceIndices(sl sliceValue, n int64) (int64, int64, int64, *Error) {
	step := int64(1)
	if sl.step != nil {
		i, err := toIndex(sl.step)
		if err != nil {
			return 0, 0, 0, err
		}
		step = int64(i)
	}
	if step == 0 {
		return 0, 0, 0, valueError("slice step cannot be zero")
	}
	var start, stop int64
	if sl.start != nil {
		i, err := toIndex(sl.start)
		if err != nil {
			return 0, 0, 0, err
		}
		start = int64(i)
	} else if step > 0 {
		start = 0
	} else {
		start = n - 1
	}
	if sl.stop != nil {
		i, err := toIndex(sl.stop)
		if err != nil {
			return 0, 0, 0, err
		}
		stop = int64(i)
	} else if step > 0 {
		stop = n
	} else {
		stop = -n - 1
	}
	if start < 0 {
		start += n
		if start < 0 {
			if step > 0 {
				start = 0
			} else {
				start = -1
			}
		}
	} else if start >= n {
		if step > 0 {
			start = n
		} else {
			start = n - 1
		}
	}
	if stop < 0 {
		stop += n
		if stop < 0 {
			if step > 0 {
				stop = 0
			} else {
				stop = -1
			}
		}
	} else if stop >= n {
		if step > 0 {
			stop = n
		} else {
			stop = n - 1
		}
	}
	return start, stop, step, nil
}

func sliceRange(sl sliceValue, n int64) []int64 {
	start, stop, step, err := sliceIndices(sl, n)
	if err != nil || step == 0 {
		return nil
	}
	var out []int64
	if step > 0 {
		for i := start; i < stop; i += step {
			out = append(out, i)
		}
	} else {
		for i := start; i > stop; i += step {
			out = append(out, i)
		}
	}
	return out
}

func seqGetitem(items []Value, typ string, arg Value) (Value, *Error) {
	if sl, ok := arg.(sliceValue); ok {
		idx := sliceRange(sl, int64(len(items)))
		out := make([]Value, 0, len(idx))
		for _, i := range idx {
			out = append(out, items[i])
		}
		if typ == "list" {
			return &listT{items: out}, nil
		}
		return tupleT{items: out}, nil
	}
	i, err := toIndex(arg)
	if err != nil {
		return nil, err
	}
	ii := int64(i)
	if ii < 0 {
		ii += int64(len(items))
	}
	if ii < 0 || ii >= int64(len(items)) {
		return nil, indexError("%s index out of range", typ)
	}
	return items[ii], nil
}

func strGetitem(x strT, arg Value) (Value, *Error) {
	runes := []rune(x.s)
	if sl, ok := arg.(sliceValue); ok {
		idx := sliceRange(sl, int64(len(runes)))
		var b strings.Builder
		for _, i := range idx {
			b.WriteRune(runes[i])
		}
		return mkStr2(b.String(), x.esc), nil
	}
	i, err := toIndex(arg)
	if err != nil {
		return nil, err
	}
	ii := int64(i)
	if ii < 0 {
		ii += int64(len(runes))
	}
	if ii < 0 || ii >= int64(len(runes)) {
		return nil, indexError("string index out of range")
	}
	return mkStr2(string(runes[ii]), x.esc), nil
}

func rangeSlice(x rangeT, sl sliceValue) Value {
	n := x.length()
	idx := sliceRange(sl, n)
	if len(idx) == 0 {
		return rangeT{start: 0, stop: 0, step: x.step}
	}
	return rangeT{start: x.index(idx[0]), stop: x.index(idx[len(idx)-1]) + x.step, step: x.step}
}

func sliceValueOp(obj Value, sl sliceValue) (Value, *Error) {
	return nil, typeError("'%s' object is not subscriptable", TypeName(obj))
}

func mkStr2(s string, esc bool) Value {
	if esc {
		return mkMk(s)
	}
	return mkStr(s)
}
