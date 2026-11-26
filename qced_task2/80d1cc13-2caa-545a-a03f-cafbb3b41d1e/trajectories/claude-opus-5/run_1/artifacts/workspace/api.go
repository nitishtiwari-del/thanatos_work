package glom

import (
	"fmt"
	"strings"
)

// Error is an exception raised by glom or by a spec constructor.
type Error struct {
	// Class is the name of the exception's class, type(exc).__name__, such
	// as "PathAccessError" or "GlomError.wrap(ValueError)".
	Class string
	// Message is the exception's message before glom() adds its trace:
	// str() of the exception glom copied or wrapped, or str(exc) for one
	// glom did not raise.
	Message string
	// Str is str(exc), the whole text.
	Str string
}

// Error returns Str.
func (e *Error) Error() string { return e.Str }

// KW is a keyword argument.
type KW struct {
	Name  string
	Value Value
}

func excToError(v Value) *Error {
	e, ok := v.(*pyExc)
	if !ok {
		s := pyStrOf(v)
		return &Error{Class: v.typ().Name, Message: s, Str: s}
	}
	return &Error{Class: e.cls.Name, Message: excMessage(e), Str: excStr(e)}
}

func panicToError(r any) error {
	if p, ok := r.(pyPanic); ok {
		return excToError(p.exc)
	}
	msg := fmt.Sprintf("internal error: %v", r)
	return &Error{Class: "RuntimeError", Message: msg, Str: msg}
}

// capture runs fn, turning a Python exception into an *Error.
func capture(fn func() Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return fn(), nil
}

func captureT(fn func() *TExpr) (res *TExpr, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return fn(), nil
}

// Repr returns repr(v), or the exception repr() raises (a ValueError for an
// int of more than 4300 digits).
func Repr(v Value) (s string, err error) {
	defer func() {
		if r := recover(); r != nil {
			s, err = "", panicToError(r)
		}
	}()
	return pyRepr(v), nil
}

// BBRepr returns glom.core.bbrepr(v), or the exception it raises.
func BBRepr(v Value) (s string, err error) {
	defer func() {
		if r := recover(); r != nil {
			s, err = "", panicToError(r)
		}
	}()
	return bbrepr(v), nil
}

// ---------------------------------------------------------------- T, S, A

// Attr is t.name.
func (t *TExpr) Attr(name string) (*TExpr, error) {
	return captureT(func() *TExpr {
		if strings.HasPrefix(name, "__") {
			raiseExc(newExc(clsAttrError, fmt.Sprintf("T instances reserve dunder attributes."+
				" To access the \"%s\" attribute, use T.__(\"%s\")", name, name[2:])))
		}
		return tChild(t, ".", str(name))
	})
}

// Dunder is t.__(name), the attribute "__" + name.
func (t *TExpr) Dunder(name string) (*TExpr, error) {
	return captureT(func() *TExpr { return tChild(t, ".", str("__"+name)) })
}

// Item is t[key].
func (t *TExpr) Item(key Value) (*TExpr, error) {
	return captureT(func() *TExpr { return tChild(t, "[", key) })
}

// Call is t(*args, **kwargs).
func (t *TExpr) Call(args []Value, kwargs []KW) (*TExpr, error) {
	return captureT(func() *TExpr {
		if t == S {
			if len(args) > 0 {
				raiseExc(typeErr("S() takes no positional arguments, got: %s", pyRepr(newTuple(args))))
			}
			if len(kwargs) == 0 {
				raiseExc(typeErr("S() expected at least one kwarg, got none"))
			}
		}
		return tChild(t, "(", newTuple([]Value{newTuple(args), kwargsDict(kwargs)}))
	})
}

// Star is t.__star__().
func (t *TExpr) Star() (*TExpr, error) {
	return captureT(func() *TExpr { return tChild(t, "x", None()) })
}

// StarStar is t.__starstar__().
func (t *TExpr) StarStar() (*TExpr, error) {
	return captureT(func() *TExpr { return tChild(t, "X", None()) })
}

func (t *TExpr) binOp(op string, v Value) (*TExpr, error) {
	return captureT(func() *TExpr { return tChild(t, op, v) })
}

// Add is t + v.
func (t *TExpr) Add(v Value) (*TExpr, error) { return t.binOp("+", v) }

// Sub is t - v.
func (t *TExpr) Sub(v Value) (*TExpr, error) { return t.binOp("-", v) }

// Mul is t * v.
func (t *TExpr) Mul(v Value) (*TExpr, error) { return t.binOp("*", v) }

// FloorDiv is t // v.
func (t *TExpr) FloorDiv(v Value) (*TExpr, error) { return t.binOp("#", v) }

// TrueDiv is t / v.
func (t *TExpr) TrueDiv(v Value) (*TExpr, error) { return t.binOp("/", v) }

// Mod is t % v.
func (t *TExpr) Mod(v Value) (*TExpr, error) { return t.binOp("%", v) }

// Pow is t ** v.
func (t *TExpr) Pow(v Value) (*TExpr, error) { return t.binOp(":", v) }

// And is t & v.
func (t *TExpr) And(v Value) (*TExpr, error) { return t.binOp("&", v) }

// Or is t | v.
func (t *TExpr) Or(v Value) (*TExpr, error) { return t.binOp("|", v) }

// Xor is t ^ v.
func (t *TExpr) Xor(v Value) (*TExpr, error) { return t.binOp("^", v) }

// Invert is ~t.
func (t *TExpr) Invert() (*TExpr, error) {
	return captureT(func() *TExpr { return tChild(t, "~", None()) })
}

// Neg is -t.
func (t *TExpr) Neg() (*TExpr, error) {
	return captureT(func() *TExpr { return tChild(t, "_", None()) })
}

// ---------------------------------------------------------------- Path

// NewPath is Path(*parts).
func NewPath(parts ...Value) (p *Path, err error) {
	defer func() {
		if r := recover(); r != nil {
			p, err = nil, panicToError(r)
		}
	}()
	return newPath(parts...), nil
}

// PathFromText is Path.from_text(text).
func PathFromText(text string) *Path { return pathFromText(text) }

// Values is path.values().
func (p *Path) Values() Value { return p.values() }

// Items is path.items().
func (p *Path) Items() Value { return p.itemsTuple() }

// Index is path[i].
func (p *Path) Index(i int) (res *Path, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return p.index(i), nil
}

// Slice is path[start:stop:step]; pass None() for an omitted part.
func (p *Path) Slice(start, stop, step Value) (res *Path, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return p.sliceRange(start, stop, step), nil
}

// StartsWith is path.startswith(other).
func (p *Path) StartsWith(other Value) (res bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = false, panicToError(r)
		}
	}()
	return p.startsWith(other), nil
}

// FromT is path.from_t().
func (p *Path) FromT() *Path { return p.fromT() }

// ---------------------------------------------------------------- specs

// Spec is Spec(spec, scope=scope); scope nil is not passing it.
func Spec(spec Value, scope Value) Value {
	d := newDict()
	if scope != nil && pyTruth(scope) {
		d.update(scope)
	}
	return &specSpec{spec: spec, scope: d}
}

// Val is Val(value).
func Val(value Value) Value { return &valSpec{value: value} }

// Vars is Vars(base, **kwargs); base nil is not passing it.
func Vars(base Value, kwargs []KW) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if base == nil {
		base = emptyTuple
	}
	// Vars() runs dict(base) to validate its argument
	d := newDict()
	d.update(base)
	return &varsSpec{base: base, defaults: kwargs}, nil
}

// Ref is Ref(name, subspec); subspec nil is not passing it.
func Ref(name string, subspec Value) Value {
	var sub Value = sMISSING
	if subspec != nil {
		sub = subspec
	}
	return &refSpec{name: str(name), subspec: sub}
}

// Auto is Auto(spec); spec nil is Auto().
func Auto(spec Value) Value {
	if spec == nil {
		spec = None()
	}
	return &autoSpec{spec: spec}
}

// Fill is Fill(spec); spec nil is Fill().
func Fill(spec Value) Value {
	if spec == nil {
		spec = None()
	}
	return &fillSpec{spec: spec}
}

// Pipe is Pipe(*steps).
func Pipe(steps ...Value) Value {
	return &pipeSpec{steps: newTuple(append([]Value(nil), steps...))}
}

// Call is Call(func, args, kwargs); a nil argument is not passing it.
func Call(fn, args, kwargs Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return newCall(fn, args, kwargs), nil
}

// ---------------------------------------------------------------- Invoke

type invokeStep struct {
	op     string // "C", "S" or "*"
	args   []Value
	kwargs *pyDict
	// star arguments
	starArgs   Value
	starKwargs Value
}

// Invoke is glom's Invoke.
type Invoke struct {
	fn        Value
	steps     []invokeStep
	curKwargs map[string]*pyDict
}

func (i *Invoke) typ() *pyType { return clsInvoke }

// NewInvoke is Invoke(func).
func NewInvoke(fn Value) (res *Invoke, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if !pyCallable(fn) {
		if _, ok := fn.(*specSpec); !ok {
			raiseExc(typeErr("expected func to be a callable or Spec instance, not: %s", pyRepr(fn)))
		}
	}
	return &Invoke{fn: fn, curKwargs: map[string]*pyDict{}}, nil
}

// InvokeSpecfunc is Invoke.specfunc(spec).
func InvokeSpecfunc(spec Value) *Invoke {
	return &Invoke{fn: Spec(spec, nil), curKwargs: map[string]*pyDict{}}
}

func (i *Invoke) with(step invokeStep) *Invoke {
	ret := &Invoke{fn: i.fn, curKwargs: map[string]*pyDict{}}
	ret.steps = append(append([]invokeStep(nil), i.steps...), step)
	for k, v := range i.curKwargs {
		ret.curKwargs[k] = v
	}
	if step.kwargs != nil {
		for _, e := range step.kwargs.items() {
			if ks, ok := e.key.(*pyStr); ok {
				ret.curKwargs[ks.s] = step.kwargs
			}
		}
	}
	return ret
}

// Constants is invoke.constants(*args, **kwargs).
func (i *Invoke) Constants(args []Value, kwargs []KW) *Invoke {
	return i.with(invokeStep{op: "C", args: args, kwargs: kwargsDict(kwargs)})
}

// Specs is invoke.specs(*args, **kwargs).
func (i *Invoke) Specs(args []Value, kwargs []KW) *Invoke {
	return i.with(invokeStep{op: "S", args: args, kwargs: kwargsDict(kwargs)})
}

// Star is invoke.star(args=args, kwargs=kwargs); nil is not passing one.
func (i *Invoke) Star(args, kwargs Value) (res *Invoke, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if args == nil && kwargs == nil {
		raiseExc(typeErr("expected one or both of args/kwargs to be passed"))
	}
	return i.with(invokeStep{op: "*", starArgs: args, starKwargs: kwargs}), nil
}

func (i *Invoke) reprStr() string {
	baseName := "Invoke"
	var args []Value
	if s, ok := i.fn.(*specSpec); ok {
		baseName += ".specfunc"
		args = []Value{s.spec}
	} else {
		args = []Value{i.fn}
	}
	chunks := []string{formatInvocation(baseName, args, nil)}
	fnameMap := map[string]string{"C": "constants", "S": "specs", "*": "star"}
	for _, step := range i.steps {
		fname := fnameMap[step.op]
		var stepArgs []Value
		var kws []KW
		if step.op == "C" || step.op == "S" {
			stepArgs = step.args
			for _, e := range step.kwargs.items() {
				ks, _ := e.key.(*pyStr)
				if ks != nil && i.curKwargs[ks.s] == step.kwargs {
					kws = append(kws, KW{Name: ks.s, Value: e.val})
				}
			}
			chunks = append(chunks, "."+formatInvocation(fname, stepArgs, kws))
			continue
		}
		if step.starArgs != nil {
			kws = append(kws, KW{Name: "args", Value: step.starArgs})
		}
		if step.starKwargs != nil {
			kws = append(kws, KW{Name: "kwargs", Value: step.starKwargs})
		}
		chunks = append(chunks, "."+formatInvocationSorted(fname, nil, kws))
	}
	return strings.Join(chunks, "")
}

func (i *Invoke) glomit(target Value, scope *pyScope) Value {
	var allArgs []Value
	allKwargs := newDict()
	recurse := func(spec Value) Value { return scopeGlom(scope)(target, spec, scope) }
	fn := i.fn
	if _, ok := i.fn.(*specSpec); ok {
		fn = recurse(i.fn)
	}
	for _, step := range i.steps {
		switch step.op {
		case "C":
			allArgs = append(allArgs, step.args...)
			for _, e := range step.kwargs.items() {
				if ks, ok := e.key.(*pyStr); ok && i.curKwargs[ks.s] == step.kwargs {
					allKwargs.setItem(e.key, e.val)
				}
			}
		case "S":
			for _, a := range step.args {
				allArgs = append(allArgs, recurse(a))
			}
			for _, e := range step.kwargs.items() {
				if ks, ok := e.key.(*pyStr); ok && i.curKwargs[ks.s] == step.kwargs {
					allKwargs.setItem(e.key, recurse(e.val))
				}
			}
		case "*":
			if step.starArgs != nil {
				allArgs = append(allArgs, iterableItems(recurse(step.starArgs), "Invoke.star")...)
			}
			if step.starKwargs != nil {
				allKwargs.update(recurse(step.starKwargs))
			}
		}
	}
	var kws []KW
	for _, e := range allKwargs.items() {
		ks, ok := e.key.(*pyStr)
		if !ok {
			raiseExc(typeErr("keywords must be strings"))
		}
		kws = append(kws, KW{Name: ks.s, Value: e.val})
	}
	return pyCall(fn, allArgs, kws)
}

// ---------------------------------------------------------------- Coalesce

// CoalesceOptions are Coalesce's keyword arguments; nil fields are not
// passed.
type CoalesceOptions struct {
	Default        Value
	DefaultFactory Value
	Skip           Value
	SkipExc        Value
}

// Coalesce is Coalesce(*subspecs, **options).
func Coalesce(subspecs []Value, opts CoalesceOptions) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	c := &coalesceSpec{subspecs: append([]Value(nil), subspecs...)}
	if opts.Default != nil {
		c.origKwargs = append(c.origKwargs, KW{Name: "default", Value: opts.Default})
	}
	if opts.DefaultFactory != nil {
		c.origKwargs = append(c.origKwargs, KW{Name: "default_factory", Value: opts.DefaultFactory})
	}
	if opts.Skip != nil {
		c.origKwargs = append(c.origKwargs, KW{Name: "skip", Value: opts.Skip})
	}
	if opts.SkipExc != nil {
		c.origKwargs = append(c.origKwargs, KW{Name: "skip_exc", Value: opts.SkipExc})
	}
	c.defaultVal = sMISSING
	if opts.Default != nil {
		c.defaultVal = opts.Default
	}
	c.defaultFactory = sMISSING
	if opts.DefaultFactory != nil {
		c.defaultFactory = opts.DefaultFactory
	}
	if c.defaultVal != Value(sMISSING) && c.defaultFactory != Value(sMISSING) &&
		pyTruth(c.defaultVal) && pyTruth(c.defaultFactory) {
		raiseExc(valueErr("expected one of \"default\" or \"default_factory\", not both"))
	}
	c.skip = sMISSING
	if opts.Skip != nil {
		c.skip = opts.Skip
	}
	switch {
	case c.skip == Value(sMISSING):
		c.skipFunc = func(v Value) bool { return false }
	case pyCallable(c.skip):
		skip := c.skip
		c.skipFunc = func(v Value) bool { return pyTruth(pyCall(skip, []Value{v}, nil)) }
	default:
		if tup, ok := c.skip.(*pyTuple); ok {
			c.skipFunc = func(v Value) bool { return pyContains(tup, v) }
		} else {
			skip := c.skip
			c.skipFunc = func(v Value) bool { return pyEq(v, skip) }
		}
	}
	c.skipExc = clsGlomError
	if opts.SkipExc != nil {
		c.skipExc = opts.SkipExc
	}
	return c, nil
}
