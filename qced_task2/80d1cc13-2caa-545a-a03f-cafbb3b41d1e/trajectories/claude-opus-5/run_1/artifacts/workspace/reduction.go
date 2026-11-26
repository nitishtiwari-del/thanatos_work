package glom

var (
	clsFold    = newType("Fold", "glom.reduction", clsObject)
	clsSum     = newType("Sum", "glom.reduction", clsFold)
	clsCount   = newType("Count", "glom.reduction", clsFold)
	clsFlatten = newType("Flatten", "glom.reduction", clsFold)
	clsMerge   = newType("Merge", "glom.reduction", clsFold)
)

type foldSpec struct {
	cls     *pyType
	subspec Value
	init    Value
	op      Value
	lazy    bool
	// merge folds in place and ignores op's return value
	inPlace bool
}

func (f *foldSpec) typ() *pyType { return f.cls }

func newFold(cls *pyType, subspec, init, op Value) *foldSpec {
	f := &foldSpec{cls: cls, subspec: subspec, init: init, op: op}
	if !pyCallable(op) {
		raiseExc(typeErr("expected callable for %s op param, not: %s", cls.Name, pyRepr(op)))
	}
	if !pyCallable(init) {
		raiseExc(typeErr("expected callable for %s init param, not: %s", cls.Name, pyRepr(init)))
	}
	return f
}

// Fold is Fold(subspec, init, op=op); op nil is not passing it.
func Fold(subspec, init, op Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if op == nil {
		op = fnOpIAdd
	}
	return newFold(clsFold, subspec, init, op), nil
}

// Sum is Sum(subspec, init); nil is not passing one.
func Sum(subspec, init Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if subspec == nil {
		subspec = T
	}
	if init == nil {
		init = clsInt
	}
	return newFold(clsSum, subspec, init, fnOpIAdd), nil
}

// Flatten is Flatten(subspec, init); nil is not passing one (init may be
// String("lazy")).
func Flatten(subspec, init Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if subspec == nil {
		subspec = T
	}
	lazy := false
	if init == nil {
		init = clsList
	} else if pyEq(init, str("lazy")) {
		lazy = true
		init = clsList
	}
	f := newFold(clsFlatten, subspec, init, fnOpIAdd)
	f.lazy = lazy
	return f, nil
}

// Merge is Merge(subspec, init, op); nil is not passing one.
func Merge(subspec, init, op Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	if subspec == nil {
		subspec = T
	}
	if init == nil {
		init = clsDict
	}
	opName := "update"
	if op != nil {
		if s, ok := op.(*pyStr); ok {
			opName = s.s
		} else {
			opName = ""
		}
	}
	resolved := op
	if opName != "" {
		testInit := pyCall(init, nil, nil)
		if d := methodDescriptor(testInit.typ(), opName); d != nil {
			resolved = d
		} else {
			resolved = None()
		}
	}
	if !pyCallable(resolved) {
		raiseExc(valueErr("expected callable \"op\" arg or an \"init\" with an .update() method not %s and %s",
			pyRepr(resolved), pyRepr(init)))
	}
	f := newFold(clsMerge, subspec, init, resolved)
	f.inPlace = true
	return f, nil
}

func (f *foldSpec) glomit(target Value, scope *pyScope) Value {
	isAgg := false
	if scope.getItem(MODE) == Value(modeGroup) {
		if _, isNone := scope.get(sCurAgg, None()).(*pyNone); isNone {
			scope.setItem(sCurAgg, f)
			isAgg = true
		}
	}
	if !sameValue(f.subspec, T) {
		target = scopeGlom(scope)(target, f.subspec, scope)
	}
	if isAgg {
		return f.agg(target, scope.getItem(sAccTree).(*pyDict))
	}
	var ret Value
	e := catchPy(func() { ret = f.fold(targetIter(target, scope)) })
	if e != nil {
		if isExcInstance(e, clsUnregisteredTarget) {
			raiseExc(&pyExc{cls: clsFoldError, args: []Value{str("can only " + f.cls.Name +
				" on iterable targets, not " + target.typ().Name + " type (" + excStr(e) + ")")}})
		}
		raiseExc(e)
	}
	return ret
}

func (f *foldSpec) fold(it *pyIter) Value {
	if f.lazy {
		return chainFromIterable(it)
	}
	ret := pyCall(f.init, nil, nil)
	for {
		v, ok := it.next()
		if !ok {
			return ret
		}
		if f.inPlace {
			pyCall(f.op, []Value{ret, v}, nil)
			continue
		}
		ret = pyCall(f.op, []Value{ret, v}, nil)
	}
}

func (f *foldSpec) agg(target Value, tree *pyDict) Value {
	if f.inPlace {
		acc, ok := tree.getItemOK(f)
		if !ok {
			acc = pyCall(f.init, nil, nil)
			tree.setItem(f, acc)
		}
		pyCall(f.op, []Value{acc, target}, nil)
		return acc
	}
	if !tree.contains(f) {
		tree.setItem(f, pyCall(f.init, nil, nil))
	}
	cur, _ := tree.getItemOK(f)
	res := pyCall(f.op, []Value{cur, target}, nil)
	tree.setItem(f, res)
	return res
}

func (f *foldSpec) reprStr() string {
	switch f.cls {
	case clsSum:
		var args []Value
		if !sameValue(f.subspec, T) {
			args = []Value{f.subspec}
		}
		var kws []KW
		if !sameValue(f.init, clsInt) {
			kws = append(kws, KW{Name: "init", Value: f.init})
		}
		return formatInvocationSorted("Sum", args, kws)
	case clsCount:
		return "Count()"
	case clsFlatten:
		var args []Value
		if !sameValue(f.subspec, T) {
			args = []Value{f.subspec}
		}
		var kws []KW
		if f.lazy {
			kws = append(kws, KW{Name: "init", Value: str("lazy")})
		} else if !sameValue(f.init, clsList) {
			kws = append(kws, KW{Name: "init", Value: f.init})
		}
		return formatInvocationSorted("Flatten", args, kws)
	}
	kws := []KW{{Name: "init", Value: f.init}}
	if !sameValue(f.op, fnOpIAdd) {
		kws = append(kws, KW{Name: "op", Value: f.op})
	}
	return formatInvocationSorted(f.cls.Name, []Value{f.subspec}, kws)
}

// FlattenFn is the function flatten(target, spec=spec, init=init,
// levels=levels); nil is not passing one.
func FlattenFn(target, spec, init, levels Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	subspec := Value(T)
	if spec != nil {
		subspec = spec
	}
	initV := Value(clsList)
	if init != nil {
		initV = init
	}
	nLevels := Value(Int(1))
	if levels != nil {
		nLevels = levels
	}
	if pyEq(nLevels, Int(0)) {
		return target, nil
	}
	if pyLess(nLevels, Int(0)) {
		raiseExc(valueErr("expected levels >= 0, not %s", pyRepr(nLevels)))
	}
	steps := []Value{subspec}
	n := int(bigIntOf(toInt(nLevels)).Int64())
	for i := 0; i < n-1; i++ {
		lazy, e := Flatten(nil, str("lazy"))
		if e != nil {
			return nil, e
		}
		steps = append(steps, lazy)
	}
	last, e := Flatten(nil, initV)
	if e != nil {
		return nil, e
	}
	steps = append(steps, last)
	v, exc := glomRun(target, newTuple(steps), Options{}, nil)
	if exc != nil {
		return nil, excToError(exc)
	}
	return v, nil
}

// MergeFn is the function merge(target, spec=spec, init=init, op=op); nil is
// not passing one.
func MergeFn(target, spec, init, op Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	m, e := Merge(spec, init, op)
	if e != nil {
		return nil, e
	}
	v, exc := glomRun(target, m, Options{}, nil)
	if exc != nil {
		return nil, excToError(exc)
	}
	return v, nil
}
