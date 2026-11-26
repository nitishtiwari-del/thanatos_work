package glom

import "strings"

var (
	clsIter        = newType("Iter", "glom.streaming", clsObject)
	clsStreamFirst = newType("First", "glom.streaming", clsObject)
)

type iterStep struct {
	name     string
	args     []Value
	callback func(it *pyIter, scope *pyScope) *pyIter
}

// Iter is glom's Iter.
type Iter struct {
	subspec  Value
	stack    []iterStep
	sentinel Value
}

func (i *Iter) typ() *pyType { return clsIter }

// NewIter is Iter(subspec, sentinel=sentinel); nil is not passing one.
func NewIter(subspec, sentinel Value) *Iter {
	it := &Iter{subspec: T, sentinel: STOP}
	if subspec != nil {
		it.subspec = subspec
	}
	if sentinel != nil {
		it.sentinel = sentinel
	}
	return it
}

// addOp returns a new Iter with the given step appended to the chain.
func (i *Iter) addOp(name string, args []Value, cb func(*pyIter, *pyScope) *pyIter) *Iter {
	ret := &Iter{subspec: i.subspec, sentinel: STOP}
	ret.stack = append(append([]iterStep(nil), i.stack...), iterStep{name: name, args: args, callback: cb})
	return ret
}

// iterArgNames mirrors the argument names Iter's repr reads off its methods.
var iterArgNames = map[string][]string{
	"map":       {"subspec"},
	"filter":    {"key"},
	"chunked":   {"size", "fill"},
	"windowed":  {"size"},
	"split":     {"sep", "maxsplit"},
	"flatten":   {},
	"unique":    {"key"},
	"slice":     {},
	"limit":     {"count"},
	"takewhile": {"key"},
	"dropwhile": {"key"},
}

func (i *Iter) reprStr() string {
	var baseArgs []Value
	if !pyEq(i.subspec, T) {
		baseArgs = []Value{i.subspec}
	}
	chunks := []string{formatInvocation("Iter", baseArgs, nil)}
	for _, step := range i.stack {
		names := iterArgNames[step.name]
		args := step.args
		var kws []KW
		if len(args) > 1 && len(names) > 0 {
			for k, a := range args {
				if k < len(names) {
					kws = append(kws, KW{Name: names[k], Value: a})
				}
			}
			args = nil
		}
		chunks = append(chunks, "."+formatInvocation(step.name, args, kws))
	}
	return strings.Join(chunks, "")
}

func (i *Iter) glomit(target Value, scope *pyScope) Value {
	iterator := i.iterate(target, scope)
	for _, step := range i.stack {
		iterator = step.callback(iterator, scope)
	}
	return iterator
}

func (i *Iter) iterate(target Value, scope *pyScope) *pyIter {
	iterate := registryOf(scope).getHandler("iterate", target, scope.getItem(clsPath), true)
	var iterator Value
	e := catchPy(func() { iterator = pyCall(iterate, []Value{target}, nil) })
	if e != nil {
		raiseExc(typeErr("failed to iterate on instance of type %s at %s (got %s)",
			strRepr(target.typ().Name), pyRepr(newPath(listItems(scope.getItem(clsPath))...)), pyRepr(e)))
	}
	src := pyIterate(iterator)
	basePath := scope.getItem(clsPath)
	idx := 0
	done := false
	return newIter(func() (Value, bool) {
		if done {
			return nil, false
		}
		for {
			t, ok := src.next()
			if !ok {
				done = true
				return nil, false
			}
			scope.setItem(clsPath, pyAdd(basePath, newList([]Value{Int(int64(idx))})))
			idx++
			yld := t
			if !sameValue(i.subspec, T) {
				yld = scopeGlom(scope)(t, i.subspec, scope)
			}
			if yld == SKIP {
				continue
			}
			if yld == i.sentinel || yld == STOP {
				done = true
				return nil, false
			}
			return yld, true
		}
	})
}

func sameValue(a, b Value) bool { return a == b }

// Map is iter.map(subspec).
func (i *Iter) Map(subspec Value) *Iter {
	return i.addOp("map", []Value{subspec}, func(it *pyIter, scope *pyScope) *pyIter {
		return mapIter(it, func(t Value) Value { return scopeGlom(scope)(t, subspec, scope) })
	})
}

// Filter is iter.filter(key); nil is filter().
func (i *Iter) Filter(key Value) *Iter {
	if key == nil {
		key = T
	}
	checkSpecV := key
	if _, ok := key.(*checkSpec); !ok {
		c, err := Check(key, CheckOptions{Default: SKIP})
		if err != nil {
			// Check() only fails on invalid options, which cannot happen here
			checkSpecV = key
		} else {
			checkSpecV = c
		}
	}
	return i.addOp("filter", []Value{key}, func(it *pyIter, scope *pyScope) *pyIter {
		return filterIter(it, func(t Value) bool {
			return scopeGlom(scope)(t, checkSpecV, scope) != SKIP
		})
	})
}

// Chunked is iter.chunked(size, fill=fill); fill nil is not passing it.
func (i *Iter) Chunked(size, fill Value) *Iter {
	args := []Value{size}
	hasFill := fill != nil
	if hasFill {
		args = append(args, fill)
	}
	return i.addOp("chunked", args, func(it *pyIter, scope *pyScope) *pyIter {
		return chunkedIter(it, size, fill, hasFill)
	})
}

// Windowed is iter.windowed(size).
func (i *Iter) Windowed(size Value) *Iter {
	return i.addOp("windowed", []Value{size}, func(it *pyIter, scope *pyScope) *pyIter {
		return windowedIter(it, size)
	})
}

// Split is iter.split(sep, maxsplit); nil is None.
func (i *Iter) Split(sep, maxsplit Value) *Iter {
	if sep == nil {
		sep = None()
	}
	if maxsplit == nil {
		maxsplit = None()
	}
	return i.addOp("split", []Value{sep, maxsplit}, func(it *pyIter, scope *pyScope) *pyIter {
		return splitIter(it, sep, maxsplit)
	})
}

// Flatten is iter.flatten().
func (i *Iter) Flatten() *Iter {
	return i.addOp("flatten", nil, func(it *pyIter, scope *pyScope) *pyIter {
		return chainFromIterable(it)
	})
}

// Unique is iter.unique(key); nil is unique().
func (i *Iter) Unique(key Value) *Iter {
	if key == nil {
		key = T
	}
	return i.addOp("unique", []Value{key}, func(it *pyIter, scope *pyScope) *pyIter {
		return uniqueIter(it, func(t Value) Value { return scopeGlom(scope)(t, key, scope) })
	})
}

// Slice is iter.slice(*args).
func (i *Iter) Slice(args ...Value) (res *Iter, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	e := catchPy(func() { isliceArgs(args) })
	if e != nil {
		if isExcInstance(e, clsTypeError) {
			raiseExc(typeErr("invalid slice arguments: %s", pyRepr(newTuple(args))))
		}
		raiseExc(e)
	}
	sliceArgs := append([]Value(nil), args...)
	return i.addOp("slice", sliceArgs, func(it *pyIter, scope *pyScope) *pyIter {
		return isliceIter(it, sliceArgs)
	}), nil
}

// Limit is iter.limit(count).
func (i *Iter) Limit(count Value) *Iter {
	return i.addOp("limit", []Value{count}, func(it *pyIter, scope *pyScope) *pyIter {
		return isliceIter(it, []Value{count})
	})
}

// Takewhile is iter.takewhile(key); nil is takewhile().
func (i *Iter) Takewhile(key Value) *Iter {
	if key == nil {
		key = T
	}
	return i.addOp("takewhile", []Value{key}, func(it *pyIter, scope *pyScope) *pyIter {
		return takeWhileIter(it, func(t Value) bool {
			return pyTruth(scopeGlom(scope)(t, key, scope))
		})
	})
}

// Dropwhile is iter.dropwhile(key); nil is dropwhile().
func (i *Iter) Dropwhile(key Value) *Iter {
	if key == nil {
		key = T
	}
	return i.addOp("dropwhile", []Value{key}, func(it *pyIter, scope *pyScope) *pyIter {
		return dropWhileIter(it, func(t Value) bool {
			return pyTruth(scopeGlom(scope)(t, key, scope))
		})
	})
}

// All is iter.all().
func (i *Iter) All() Value { return Pipe(i, clsList) }

// First is iter.first(key, default=defaultValue); nil is not passing one.
func (i *Iter) First(key, defaultValue Value) Value {
	return newTuple([]Value{i, IterFirst(key, defaultValue)})
}

// streamFirst is glom.streaming.First.
type streamFirst struct {
	spec       Value
	defaultVal Value
	first      *callSpecT
}

func (*streamFirst) typ() *pyType { return clsStreamFirst }

// IterFirst is glom.streaming.First(key, default=defaultValue); nil is not
// passing one.
func IterFirst(key, defaultValue Value) Value {
	f := &streamFirst{spec: T, defaultVal: None()}
	if key != nil {
		f.spec = key
	}
	if defaultValue != nil {
		f.defaultVal = defaultValue
	}
	specGlomPartial := Spec(newCall(fnPartial,
		newTuple([]Value{&boundSpecGlom{spec: &specSpec{spec: f.spec, scope: newDict()}}}),
		kwargsDict([]KW{{Name: "scope", Value: S}})), nil)
	f.first = newCall(fnFirst, newTuple([]Value{T}), kwargsDict([]KW{
		{Name: "default", Value: f.defaultVal},
		{Name: "key", Value: specGlomPartial},
	}))
	return f
}

func (f *streamFirst) glomit(target Value, scope *pyScope) Value {
	return f.first.glomit(target, scope)
}

func (f *streamFirst) reprStr() string {
	if _, isNone := f.defaultVal.(*pyNone); isNone {
		return "First(" + bbrepr(f.spec) + ")"
	}
	return "First(" + bbrepr(f.spec) + ", default=" + bbrepr(f.defaultVal) + ")"
}

// boundSpecGlom is the bound method Spec(...).glom, which First partials.
type boundSpecGlom struct{ spec *specSpec }

func (*boundSpecGlom) typ() *pyType { return clsBoundMethod }

func (b *boundSpecGlom) reprStr() string { return "<bound method Spec.glom>" }

func (b *boundSpecGlom) callSpec(args []Value, kw []KW) Value {
	if len(args) != 1 {
		raiseExc(typeErr("glom() takes 2 positional arguments but %d were given", len(args)+1))
	}
	var scopeArg Value
	for _, k := range kw {
		if k.Name == "scope" {
			scopeArg = k.Value
		}
	}
	return b.spec.specGlom(args[0], scopeArg)
}

// fnPartial is functools.partial.
var fnPartial = &pyFunc{name: "partial", kind: kindBuiltin, module: "functools",
	fn: func(_ Value, args []Value, kw []KW) Value {
		if len(args) == 0 {
			raiseExc(typeErr("partial expected at least 1 argument, got 0"))
		}
		return &partialObj{fn: args[0], args: args[1:], kw: kw}
	}}

type partialObj struct {
	fn   Value
	args []Value
	kw   []KW
}

func (*partialObj) typ() *pyType { return clsPartial }

var clsPartial = newType("partial", "functools", clsObject)

var clsBoundMethod = newType("method", "builtins", clsObject)

func (p *partialObj) callSpec(args []Value, kw []KW) Value {
	allArgs := append(append([]Value(nil), p.args...), args...)
	allKW := append(append([]KW(nil), p.kw...), kw...)
	return pyCall(p.fn, allArgs, allKW)
}

func (p *partialObj) reprStr() string {
	return "functools.partial(" + bbrepr(p.fn) + ")"
}

// fnFirst is boltons.iterutils.first.
var fnFirst = &pyFunc{name: "first", kind: kindBuiltin, module: "boltons.iterutils",
	fn: func(_ Value, args []Value, kw []KW) Value {
		if len(args) < 1 {
			raiseExc(typeErr("first() missing 1 required positional argument: 'iterable'"))
		}
		var def Value = None()
		var key Value
		if len(args) > 1 {
			def = args[1]
		}
		if len(args) > 2 {
			key = args[2]
		}
		for _, k := range kw {
			switch k.Name {
			case "default":
				def = k.Value
			case "key":
				key = k.Value
			}
		}
		return firstOf(pyIterate(args[0]), def, key)
	}}
