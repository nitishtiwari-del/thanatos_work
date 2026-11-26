package glom

import (
	"strings"
	"sync"
)

// traceWidth is glom's TRACE_WIDTH: face.get_wrap_width(max_width=110) with
// no terminal, floored at 50.
const traceWidth = 78

var (
	clsSpec     = newType("Spec", "glom.core", clsObject)
	clsInspect  = newType("Inspect", "glom.core", clsObject)
	clsCoalesce = newType("Coalesce", "glom.core", clsObject)
	clsCall     = newType("Call", "glom.core", clsObject)
	clsInvoke   = newType("Invoke", "glom.core", clsObject)
	clsRef      = newType("Ref", "glom.core", clsObject)
	clsVal      = newType("Val", "glom.core", clsObject)
	clsVars     = newType("Vars", "glom.core", clsObject)
	clsAuto     = newType("Auto", "glom.core", clsObject)
	clsFill     = newType("Fill", "glom.core", clsObject)
	clsPipe     = newType("Pipe", "glom.core", clsObject)
	clsGlommer  = newType("Glommer", "glom.core", clsObject)
)

// glomSpec is implemented by every value with a glomit() method.
type glomSpec interface {
	Value
	glomit(target Value, scope *pyScope) Value
}

// fnGlomKey is the module-level glom function, used as a scope key.
var fnGlomKey = &pyFunc{name: "glom", kind: kindNative, module: "glom.core"}

// fnGlomImpl is glom.core._glom, the value stored under fnGlomKey.
var fnGlomImpl = &pyFunc{name: "_glom", kind: kindNative, module: "glom.core", native: glomInner}

var modeAuto = &pyFunc{name: "AUTO", kind: kindNative, module: "glom.core", native: autoMode}
var modeFill = &pyFunc{name: "FILL", kind: kindNative, module: "glom.core", native: fillMode}

var defaultScopeOnce sync.Once
var defaultScopeVal *pyScope

// defaultScope is glom.core._DEFAULT_SCOPE, with the operations the
// mutation module registers when it is imported.
func defaultScope() *pyScope {
	defaultScopeOnce.Do(func() {
		s := newScope(newDict())
		s.setItem(fnGlomKey, fnGlomImpl)
		reg := newTargetRegistry(true)
		reg.registerMutationOps()
		s.setItem(clsTargetRegistry, reg)
		defaultScopeVal = s
	})
	return defaultScopeVal
}

func registryOf(scope *pyScope) *targetRegistry {
	v := scope.getItem(clsTargetRegistry)
	r, ok := v.(*targetRegistry)
	if !ok {
		raiseExc(typeErr("'%s' object is not a TargetRegistry", v.typ().Name))
	}
	return r
}

func scopeGlom(scope *pyScope) func(Value, Value, *pyScope) Value {
	f := scope.getItem(fnGlomKey)
	if pf, ok := f.(*pyFunc); ok && pf.native != nil {
		return pf.native
	}
	return func(t, s Value, sc *pyScope) Value { return pyCall(f, []Value{t, s, sc}, nil) }
}

func hasCallableGlomit(v Value) bool {
	if _, isType := v.(*pyType); isType {
		return false
	}
	_, ok := v.(glomSpec)
	return ok
}

// ---------------------------------------------------------------- _glom

func glomInner(target, spec Value, scope *pyScope) Value {
	parent := scope
	pmap := parent.maps[0]
	childMap := newDict()
	childMap.setItem(T, target)
	childMap.setItem(clsSpec, spec)
	childMap.setItem(UP, parent)
	childMap.setItem(sChildErrors, newList(nil))
	childMap.setItem(MODE, pmap.getItem(MODE))
	childMap.setItem(sMinMode, pmap.getItem(sMinMode))
	cur := parent.newChild(childMap)
	pmap.setItem(sLastChildScope, cur)

	var res Value
	e := catchPy(func() {
		if t, ok := spec.(*TExpr); ok {
			cur.setItem(sMinMode, None())
			res = tEval(target, t, cur)
			return
		}
		if hasCallableGlomit(spec) {
			cur.setItem(sMinMode, None())
			res = spec.(glomSpec).glomit(target, cur)
			return
		}
		mode := cur.maps[0].getItem(sMinMode)
		if !pyTruth(mode) {
			mode = cur.maps[0].getItem(MODE)
		}
		res = callMode(mode, target, spec, cur)
	})
	if e != nil {
		errs := cur.maps[1].getItem(sChildErrors).(*pyList)
		errs.items = append(errs.items, cur)
		cur.maps[0].setItem(sCurError, e)
		if cur.maps[1].contains(sNoPyframe) {
			curScope := cur.getItem(UP).(*pyScope)
			for curScope.maps[0].contains(sNoPyframe) {
				pErrs := curScope.maps[1].getItem(sChildErrors).(*pyList)
				pErrs.items = append(pErrs.items, curScope)
				curScope.maps[0].setItem(sCurError, e)
				curScope = curScope.getItem(UP).(*pyScope)
			}
		}
		raiseExc(e)
	}
	return res
}

func callMode(mode Value, target, spec Value, scope *pyScope) Value {
	if pf, ok := mode.(*pyFunc); ok && pf.native != nil {
		return pf.native(target, spec, scope)
	}
	return pyCall(mode, []Value{target, spec, scope}, nil)
}

// ---------------------------------------------------------------- modes

func autoMode(target, spec Value, scope *pyScope) Value {
	if s, ok := spec.(*pyStr); ok {
		return tEval(target, pathFromText(s.s).pathT, scope)
	}
	switch sp := spec.(type) {
	case *pyDict:
		return handleDict(target, sp, scope)
	case *pyList:
		return handleList(target, sp, scope)
	case *pyTuple:
		return handleTuple(target, sp.items, scope)
	}
	if pyCallable(spec) {
		return pyCall(spec, []Value{target}, nil)
	}
	raiseExc(typeErr("expected spec to be dict, list, tuple, callable, string,"+
		" or other Spec-like type, not: %s", pyRepr(spec)))
	return nil
}

func fillMode(target, spec Value, scope *pyScope) Value {
	recurse := func(v Value) Value { return scopeGlom(scope)(target, v, scope) }
	switch sp := spec.(type) {
	case *pyDict:
		out := newDict()
		for _, e := range sp.items() {
			out.setItem(recurse(e.key), recurse(e.val))
		}
		return out
	case *pyList:
		out := make([]Value, 0, len(sp.items))
		for _, v := range sp.items {
			out = append(out, recurse(v))
		}
		return newList(out)
	case *pyTuple:
		out := make([]Value, 0, len(sp.items))
		for _, v := range sp.items {
			out = append(out, recurse(v))
		}
		return newTuple(out)
	case *pySet:
		out := newSet(sp.frozen)
		for _, v := range sp.elems() {
			out.add(recurse(v))
		}
		return out
	}
	if pyCallable(spec) {
		return pyCall(spec, []Value{target}, nil)
	}
	return spec
}

// argValuator is glom.core._ArgValuator.
type argValuator struct {
	cache map[int64]Value
}

func (a *argValuator) mode(target, spec Value, scope *pyScope) Value {
	recur := func(v Value) Value { return scopeGlom(scope)(target, v, scope) }
	switch sp := spec.(type) {
	case *pyList:
		if v, ok := a.cache[objID(spec)]; ok {
			return v
		}
		result := newList(nil)
		a.cache[objID(spec)] = result
		for _, v := range sp.items {
			result.items = append(result.items, recur(v))
		}
		return result
	case *pyDict:
		if v, ok := a.cache[objID(spec)]; ok {
			return v
		}
		result := newDict()
		a.cache[objID(spec)] = result
		for _, e := range sp.items() {
			result.setItem(recur(e.key), recur(e.val))
		}
		return result
	case *pyTuple:
		out := make([]Value, 0, len(sp.items))
		for _, v := range sp.items {
			out = append(out, recur(v))
		}
		return newTuple(out)
	case *pySet:
		out := newSet(sp.frozen)
		for _, v := range sp.elems() {
			out.add(recur(v))
		}
		return out
	}
	return spec
}

// argVal is glom.core.arg_val.
func argVal(target, arg Value, scope *pyScope) Value {
	mode := scope.getItem(sMinMode)
	av := &argValuator{cache: map[int64]Value{}}
	avFunc := &pyFunc{name: "mode", kind: kindNative, module: "glom.core", native: av.mode}
	scope.setItem(sMinMode, avFunc)
	result := scopeGlom(scope)(target, arg, scope)
	scope.setItem(sMinMode, mode)
	return result
}

// ---------------------------------------------------------------- handlers

func handleDict(target Value, spec *pyDict, scope *pyScope) Value {
	ret := newDict()
	ret.cls = spec.cls
	for _, e := range spec.items() {
		val := scopeGlom(scope)(target, e.val, scope)
		if val == SKIP {
			continue
		}
		field := e.key
		switch field.(type) {
		case *specSpec, *TExpr:
			field = scopeGlom(scope)(target, field, scope)
		}
		ret.setItem(field, val)
	}
	return ret
}

func handleList(target Value, spec *pyList, scope *pyScope) Value {
	if len(spec.items) == 0 {
		raiseExc(newExc(clsIndexError, "list index out of range"))
	}
	subspec := spec.items[0]
	iterate := registryOf(scope).getHandler("iterate", target, scope.getItem(clsPath), true)
	var iterator Value
	e := catchPy(func() { iterator = pyCall(iterate, []Value{target}, nil) })
	if e != nil {
		raiseExc(typeErr("failed to iterate on instance of type %s at %s (got %s)",
			strRepr(target.typ().Name), pyRepr(newPath(listItems(scope.getItem(clsPath))...)), pyRepr(e)))
	}
	ret := []Value{}
	basePath := scope.getItem(clsPath)
	it := pyIterate(iterator)
	i := 0
	for {
		t, ok := it.next()
		if !ok {
			break
		}
		scope.setItem(clsPath, pyAdd(basePath, newList([]Value{Int(int64(i))})))
		val := scopeGlom(scope)(t, subspec, scope)
		i++
		if val == SKIP {
			continue
		}
		if val == STOP {
			break
		}
		ret = append(ret, val)
	}
	return newList(ret)
}

func handleTuple(target Value, steps []Value, scope *pyScope) Value {
	res := target
	for _, subspec := range steps {
		scope = chainChild(scope)
		nxt := scopeGlom(scope)(res, subspec, scope)
		if nxt == SKIP {
			continue
		}
		if nxt == STOP {
			break
		}
		res = nxt
		if _, isList := subspec.(*pyList); !isList {
			name := subspec
			if v, ok := pyGetAttrOK(subspec, "__name__"); ok {
				name = v
			}
			pathList := scope.getItem(clsPath).(*pyList)
			pathList.items = append(pathList.items, name)
			scope.setItem(clsPath, pathList)
		}
	}
	return res
}

func listItems(v Value) []Value {
	if l, ok := v.(*pyList); ok {
		return l.items
	}
	if t, ok := v.(*pyTuple); ok {
		return t.items
	}
	return nil
}

// chainChild is glom.core.chain_child.
func chainChild(scope *pyScope) *pyScope {
	if !scope.maps[0].contains(sLastChildScope) {
		return scope
	}
	nxt := scope.maps[0].getItem(sLastChildScope).(*pyScope)
	nxt.maps[0].setItem(sNoPyframe, Bool(true))
	errs := nxt.maps[0].getItem(sChildErrors).(*pyList)
	errs.items = nil
	return nxt
}

// ---------------------------------------------------------------- Spec

type specSpec struct {
	spec  Value
	scope *pyDict
}

func (s *specSpec) typ() *pyType { return clsSpec }

func (s *specSpec) glomit(target Value, scope *pyScope) Value {
	scope.update(s.scope)
	return scopeGlom(scope)(target, s.spec, scope)
}

func (s *specSpec) reprStr() string {
	if s.scope.len() > 0 {
		return "Spec(" + bbrepr(s.spec) + ", scope=" + pyRepr(s.scope) + ")"
	}
	return "Spec(" + bbrepr(s.spec) + ")"
}

// specGlom is Spec.glom(target, **kw).
func (s *specSpec) specGlom(target Value, scope Value) Value {
	sc := s.scope.copy()
	if scope != nil {
		sc.update(scope)
	}
	chain := newScope(sc)
	if g, ok := sc.getItemOK(fnGlomKey); ok {
		if pf, ok := g.(*pyFunc); ok && pf.native != nil {
			return pf.native(target, s.spec, chain)
		}
		return pyCall(g, []Value{target, s.spec, chain}, nil)
	}
	return glomRaise(target, s.spec, Options{Scope: chain})
}

// glomRaise is glom() for internal callers: it re-raises as a Python
// exception instead of returning an error.
func glomRaise(target, spec Value, opts Options) Value {
	res, exc := glomRun(target, spec, opts, nil)
	if exc != nil {
		raiseExc(exc)
	}
	return res
}

// ---------------------------------------------------------------- Val

type valSpec struct{ value Value }

func (v *valSpec) typ() *pyType { return clsVal }

func (v *valSpec) glomit(target Value, scope *pyScope) Value { return v.value }

func (v *valSpec) reprStr() string { return "Val(" + bbrepr(v.value) + ")" }

// ---------------------------------------------------------------- Vars

type varsSpec struct {
	base     Value
	defaults []KW
}

func (v *varsSpec) typ() *pyType { return clsVars }

func (v *varsSpec) glomit(target Value, scope *pyScope) Value {
	d := newDict()
	d.update(v.base)
	for _, kw := range v.defaults {
		d.setItem(str(kw.Name), kw.Value)
	}
	return &pyScopeVars{dict: d}
}

func (v *varsSpec) reprStr() string {
	var args []Value
	if pyTruth(v.base) {
		args = append(args, v.base)
	}
	return formatInvocationSorted("Vars", args, v.defaults)
}

// ---------------------------------------------------------------- Ref

type refSpec struct {
	name    Value
	subspec Value
}

func (r *refSpec) typ() *pyType { return clsRef }

func (r *refSpec) glomit(target Value, scope *pyScope) Value {
	subspec := r.subspec
	scopeKey := newTuple([]Value{clsRef, r.name})
	if subspec == Value(sMISSING) {
		subspec = scope.getItem(scopeKey)
	} else {
		scope.setItem(scopeKey, subspec)
	}
	return scopeGlom(scope)(target, subspec, scope)
}

func (r *refSpec) reprStr() string {
	if r.subspec == Value(sMISSING) {
		return "Ref(" + bbrepr(r.name) + ")"
	}
	inner := bbrepr(newTuple([]Value{r.name, r.subspec}))
	return "Ref(" + inner[1:len(inner)-1] + ")"
}

// ---------------------------------------------------------------- Auto/Fill

type autoSpec struct{ spec Value }

func (a *autoSpec) typ() *pyType { return clsAuto }

func (a *autoSpec) glomit(target Value, scope *pyScope) Value {
	scope.setItem(MODE, modeAuto)
	return scopeGlom(scope)(target, a.spec, scope)
}

func (a *autoSpec) reprStr() string {
	if _, isNone := a.spec.(*pyNone); isNone {
		return "Auto()"
	}
	return "Auto(" + bbrepr(a.spec) + ")"
}

type fillSpec struct{ spec Value }

func (f *fillSpec) typ() *pyType { return clsFill }

func (f *fillSpec) glomit(target Value, scope *pyScope) Value {
	scope.setItem(MODE, modeFill)
	return scopeGlom(scope)(target, f.spec, scope)
}

func (f *fillSpec) reprStr() string {
	if _, isNone := f.spec.(*pyNone); isNone {
		return "Fill()"
	}
	return "Fill(" + bbrepr(f.spec) + ")"
}

// ---------------------------------------------------------------- Pipe

type pipeSpec struct{ steps *pyTuple }

func (p *pipeSpec) typ() *pyType { return clsPipe }

func (p *pipeSpec) glomit(target Value, scope *pyScope) Value {
	return handleTuple(target, p.steps.items, scope)
}

func (p *pipeSpec) reprStr() string { return "Pipe" + bbrepr(p.steps) }

// ---------------------------------------------------------------- Call

type callSpecT struct {
	fn     Value
	args   Value
	kwargs Value
}

func (c *callSpecT) typ() *pyType { return clsCall }

func newCall(fn, args, kwargs Value) *callSpecT {
	if fn == nil || fn == Value(None()) {
		fn = T
	}
	if args == nil {
		args = emptyTuple
	}
	if kwargs == nil {
		kwargs = newDict()
	}
	if !pyCallable(fn) {
		if _, ok := fn.(*specSpec); !ok {
			if _, ok := fn.(*TExpr); !ok {
				raiseExc(typeErr("expected func to be a callable or T expression, not: %s", pyRepr(fn)))
			}
		}
	}
	return &callSpecT{fn: fn, args: args, kwargs: kwargs}
}

func (c *callSpecT) glomit(target Value, scope *pyScope) Value {
	r := func(spec Value) Value { return argVal(target, spec, scope) }
	fn := r(c.fn)
	args := r(c.args)
	kwargs := r(c.kwargs)
	var argList []Value
	switch a := args.(type) {
	case *pyTuple:
		argList = a.items
	case *pyList:
		argList = a.items
	default:
		raiseExc(typeErr("glom.core.Call() argument after * must be an iterable, not %s", args.typ().Name))
	}
	var kws []KW
	kd, ok := kwargs.(*pyDict)
	if !ok {
		raiseExc(typeErr("glom.core.Call() argument after ** must be a mapping, not %s", kwargs.typ().Name))
	}
	for _, e := range kd.items() {
		ks, ok := e.key.(*pyStr)
		if !ok {
			raiseExc(typeErr("keywords must be strings"))
		}
		kws = append(kws, KW{Name: ks.s, Value: e.val})
	}
	return pyCall(fn, argList, kws)
}

func (c *callSpecT) reprStr() string {
	return "Call(" + bbrepr(c.fn) + ", args=" + pyRepr(c.args) + ", kwargs=" + pyRepr(c.kwargs) + ")"
}

// ---------------------------------------------------------------- Coalesce

type coalesceSpec struct {
	subspecs       []Value
	origKwargs     []KW
	defaultVal     Value
	defaultFactory Value
	skip           Value
	skipExc        Value
	skipFunc       func(v Value) bool
}

func (c *coalesceSpec) typ() *pyType { return clsCoalesce }

func (c *coalesceSpec) glomit(target Value, scope *pyScope) Value {
	var skipped []Value
	var ret Value
	found := false
	for _, subspec := range c.subspecs {
		var res Value
		e := catchPy(func() { res = scopeGlom(scope)(target, subspec, scope) })
		if e != nil {
			checkExcSpec(c.skipExc)
			if !excMatches(e, c.skipExc) {
				raiseExc(e)
			}
			skipped = append(skipped, e)
			continue
		}
		if !c.skipFunc(res) {
			ret = res
			found = true
			break
		}
		skipped = append(skipped, res)
	}
	if !found {
		if c.defaultVal != Value(sMISSING) {
			ret = argVal(target, c.defaultVal, scope)
		} else if c.defaultFactory != Value(sMISSING) {
			ret = pyCall(c.defaultFactory, nil, nil)
		} else {
			raiseExc(newCoalesceError(c, skipped, scope.getItem(clsPath)))
		}
	}
	return ret
}

func (c *coalesceSpec) reprStr() string {
	return formatInvocationSorted("Coalesce", c.subspecs, c.origKwargs)
}

func newCoalesceError(c *coalesceSpec, skipped []Value, path Value) *pyExc {
	e := &pyExc{cls: clsCoalesceError, args: []Value{c, newList(skipped), path}, path: path}
	e.getMessage = func() string {
		missedSpecs := newTuple(c.subspecs)
		var skippedVals []string
		for _, v := range skipped {
			if excMatches(v, c.skipExc) {
				skippedVals = append(skippedVals, v.typ().Name)
			} else {
				skippedVals = append(skippedVals, "<skipped "+v.typ().Name+">")
			}
		}
		msg := "no valid values found. Tried " + pyRepr(missedSpecs) +
			" and got (" + strings.Join(skippedVals, ", ") + ")"
		if c.skip != Value(sMISSING) {
			msg += ", skip set to " + pyRepr(c.skip)
		}
		if c.skipExc != Value(clsGlomError) {
			msg += ", skip_exc set to " + pyRepr(c.skipExc)
		}
		if _, isNone := path.(*pyNone); !isNone && path != nil {
			msg += " (at path " + pyRepr(path) + ")"
		}
		return msg
	}
	e.reprFn = func() string {
		return "CoalesceError(" + pyRepr(c) + ", " + pyRepr(newList(skipped)) + ", " + pyRepr(path) + ")"
	}
	return e
}

// excMatches reports whether exc would be caught by `except spec`.
func excMatches(exc Value, spec Value) bool {
	switch s := spec.(type) {
	case *pyType:
		return isExcInstance(exc, s)
	case *pyTuple:
		for _, item := range s.items {
			if excMatches(exc, item) {
				return true
			}
		}
	}
	return false
}

func checkExcSpec(spec Value) {
	switch s := spec.(type) {
	case *pyType:
		if !s.isSubclassOf(clsBaseException) {
			raiseExc(typeErr("catching classes that do not inherit from BaseException is not allowed"))
		}
	case *pyTuple:
		for _, item := range s.items {
			checkExcSpec(item)
		}
	default:
		raiseExc(typeErr("catching classes that do not inherit from BaseException is not allowed"))
	}
}

// ---------------------------------------------------------------- errors

func newPathAccessError(exc Value, path Value, partIdx int) *pyExc {
	e := &pyExc{cls: clsPathAccessError, args: []Value{exc, path, Int(int64(partIdx))},
		path: path, partIdx: partIdx, inner: exc, gkind: "access"}
	e.getMessage = func() string {
		var pathPart Value
		if p, ok := path.(*Path); ok {
			vals := p.values()
			idx := partIdx
			if idx < 0 || idx >= len(vals.items) {
				pathPart = path
			} else {
				pathPart = vals.items[idx]
			}
		} else {
			pathPart = path
		}
		return "could not access " + pyRepr(pathPart) + ", part " + pyRepr(Int(int64(partIdx))) +
			" of " + pyRepr(path) + ", got error: " + pyRepr(exc)
	}
	e.reprFn = func() string {
		return "PathAccessError(" + pyRepr(exc) + ", " + pyRepr(path) + ", " + pyRepr(Int(int64(partIdx))) + ")"
	}
	return e
}

func newPathAssignError(exc Value, path Value, destName Value, isDelete bool) *pyExc {
	cls := clsPathAssignError
	name := "PathAssignError"
	verb := "assign"
	if isDelete {
		cls = clsPathDeleteError
		name = "PathDeleteError"
		verb = "delete"
	}
	e := &pyExc{cls: cls, args: []Value{exc, path, destName}, path: path, inner: exc}
	e.getMessage = func() string {
		return "could not " + verb + " " + pyRepr(destName) + " on object at " + pyRepr(path) +
			", got error: " + pyRepr(exc)
	}
	e.reprFn = func() string {
		return name + "(" + pyRepr(exc) + ", " + pyRepr(path) + ", " + pyRepr(destName) + ")"
	}
	return e
}

// ---------------------------------------------------------------- glom()

// Options are glom()'s keyword arguments; nil fields are not passed.
type Options struct {
	Default Value
	SkipExc Value
	Scope   Value
}

// Glom is glom(target, spec, **options).
func Glom(target, spec Value, opts Options) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	v, exc := glomRun(target, spec, opts, nil)
	if exc != nil {
		return nil, excToError(exc)
	}
	return v, nil
}

// glomRun is glom(); it returns the exception glom would raise.
func glomRun(target, spec Value, opts Options, baseScope *pyScope) (Value, Value) {
	var defaultVal Value = sMISSING
	if opts.Default != nil {
		defaultVal = opts.Default
	} else if opts.SkipExc != nil {
		defaultVal = None()
	}
	var skipExc Value = emptyTuple
	if opts.SkipExc != nil {
		skipExc = opts.SkipExc
	} else if defaultVal != Value(sMISSING) {
		skipExc = clsGlomError
	}

	base := defaultScope()
	if baseScope != nil {
		base = baseScope
	}
	top := newDict()
	top.setItem(clsPath, newList(nil))
	top.setItem(clsInspect, None())
	top.setItem(MODE, modeAuto)
	top.setItem(sMinMode, None())
	top.setItem(sChildErrors, newList(nil))
	top.setItem(str("globals"), &pyScopeVars{dict: newDict()})
	scope := base.newChild(top)
	scope.setItem(UP, scope)
	scope.setItem(ROOT, scope)
	scope.setItem(T, target)
	if opts.Scope != nil {
		scope.update(opts.Scope)
	}

	var ret Value
	var finalErr Value
	outer := catchPy(func() {
		e := catchPy(func() { ret = glomInner(target, spec, scope) })
		if e != nil {
			// `except skip_exc` validates its operand only when an
			// exception reaches it
			checkExcSpec(skipExc)
			if !excMatches(e, skipExc) {
				raiseExc(e)
			}
			if defaultVal == Value(sMISSING) {
				raiseExc(e)
			}
			ret = defaultVal
		}
	})
	if outer != nil {
		var errExc *pyExc
		if isExcInstance(outer, clsGlomError) {
			ec := excCopy(outer.(*pyExc))
			ec.wrapped = outer
			errExc = ec
		} else {
			w := wrapGlomError(outer)
			we, ok := w.(*pyExc)
			if !ok || !we.cls.isSubclassOf(clsGlomError) {
				return nil, outer
			}
			errExc = we
		}
		lcs, ok := scope.getOK(sLastChildScope)
		if !ok {
			return nil, outer
		}
		errExc.tbLines = splitLines(formatExcOnly(outer))
		errExc.scope = lcs.(*pyScope)
		finalErr = errExc
	}
	if finalErr != nil {
		return nil, finalErr
	}
	return ret, nil
}

func splitLines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// ---------------------------------------------------------------- Glommer

// Glommer is glom's Glommer.
type Glommer struct {
	scope *pyScope
}

// NewGlommer is Glommer(register_default_types=registerDefaultTypes).
func NewGlommer(registerDefaultTypes bool) *Glommer {
	s := newScope(defaultScope().flatten())
	s.setItem(clsTargetRegistry, newTargetRegistry(registerDefaultTypes))
	return &Glommer{scope: s}
}

// Glom is glommer.glom(target, spec, **options).
func (g *Glommer) Glom(target, spec Value, opts Options) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	o := opts
	if o.Scope == nil {
		o.Scope = g.scope
	} else {
		d := g.scope.flatten()
		d.update(o.Scope)
		o.Scope = d
	}
	v, exc := glomRun(target, spec, o, nil)
	if exc != nil {
		return nil, excToError(exc)
	}
	return v, nil
}

// ---------------------------------------------------------------- trace

type stackFrame struct {
	scope    *pyDict
	spec     Value
	target   Value
	err      Value
	branches []Value
}

func unpackStack(scope *pyScope, onlyErrors bool) []*stackFrame {
	var stack []*stackFrame
	cur := scope.maps[0]
	broke := false
	for cur.contains(sLastChildScope) {
		child := cur.getItem(sLastChildScope).(*pyScope)
		branchesV := cur.getItem(sChildErrors).(*pyList)
		branches := append([]Value(nil), branchesV.items...)
		if len(branches) == 1 && pyEq(branches[0], child) {
			branches = nil
		}
		stack = append(stack, &stackFrame{
			scope:    cur,
			spec:     cur.getItem(clsSpec),
			target:   cur.getItem(T),
			err:      dictGetOrNil(cur, sCurError),
			branches: branches,
		})
		isCovered := false
		for _, b := range branches {
			if b == Value(child) {
				isCovered = true
				break
			}
		}
		if isCovered {
			broke = true
			break
		}
		cur = child.maps[0]
	}
	if !broke {
		stack = append(stack, &stackFrame{
			scope:  cur,
			spec:   cur.getItem(clsSpec),
			target: cur.getItem(T),
			err:    dictGetOrNil(cur, sCurError),
		})
	}
	for i := 0; i < len(stack)-1; i++ {
		if excEqual(stack[i].err, stack[i+1].err) {
			stack[i].err = nil
		}
	}
	if onlyErrors {
		for len(stack) > 1 && stack[len(stack)-1].err == nil {
			stack = stack[:len(stack)-1]
		}
	}
	return stack
}

func excEqual(a, b Value) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a == b
}

func dictGetOrNil(d *pyDict, key Value) Value {
	if v, ok := d.getItemOK(key); ok {
		return v
	}
	return nil
}

func formatTraceValue(value Value, maxlen int) string {
	s := strings.ReplaceAll(bbrepr(value), "\\'", "'")
	if len([]rune(s)) > maxlen {
		suffix := "..."
		if n, ok := pyLen(value); ok {
			suffix = "... (len=" + itoa(n) + ")"
		}
		rs := []rune(s)
		cut := maxlen - len([]rune(suffix))
		if cut < 0 {
			cut = 0
		}
		if cut > len(rs) {
			cut = len(rs)
		}
		s = string(rs[:cut]) + suffix
	}
	return s
}

func formatTargetSpecTrace(scope *pyScope, rootError Value, width, depth int, prevTarget Value, lastBranch bool) string {
	var segments []string
	indent := " " + strings.Repeat("|", depth)
	tick := "- "
	if depth > 0 {
		tick = "| "
	}
	mkFmt := func(label, t string) func(Value) string {
		if t == "" {
			t = tick
		}
		pre := indent + t + label + ": "
		fmtWidth := width - len(pre)
		return func(v Value) string { return pre + formatTraceValue(v, fmtWidth) }
	}
	fmtT := mkFmt("Target", "")
	fmtS := mkFmt("Spec", "")
	fmtB := mkFmt("Spec", "+ ")
	fmtE := func(e Value) string {
		line := formatExcOnly(e)
		return indent + tick + strings.TrimSuffix(line, "\n")
	}
	lastLineError := false
	for _, frame := range unpackStack(scope, true) {
		if frame.target != prevTarget {
			segments = append(segments, fmtT(frame.target))
		}
		prevTarget = frame.target
		if len(frame.branches) > 0 {
			segments = append(segments, fmtB(frame.spec))
			for i, b := range frame.branches {
				last := false
				if i == len(frame.branches)-1 {
					last = lastBranch
				}
				segments = append(segments,
					formatTargetSpecTrace(b.(*pyScope), rootError, width, depth+1, prevTarget, last))
			}
		} else {
			segments = append(segments, fmtS(frame.spec))
		}
		if frame.err != nil && frame.err != rootError {
			lastLineError = true
			segments = append(segments, fmtE(frame.err))
		} else {
			lastLineError = false
		}
	}
	if depth > 0 && len(segments) > 0 {
		remark := func(s, m string) string {
			rs := []rune(s)
			if len(rs) < depth+2 {
				return s + m
			}
			return string(rs[:depth+1]) + m + string(rs[depth+2:])
		}
		segments[0] = remark(segments[0], "\\")
		if !lastBranch || lastLineError {
			segments[len(segments)-1] = remark(segments[len(segments)-1], "X")
		}
	}
	return strings.Join(segments, "\n")
}
