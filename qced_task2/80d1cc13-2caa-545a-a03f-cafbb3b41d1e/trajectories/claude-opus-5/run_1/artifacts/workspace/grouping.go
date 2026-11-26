package glom

var (
	clsGroup      = newType("Group", "glom.grouping", clsObject)
	clsGroupFirst = newType("First", "glom.grouping", clsObject)
	clsAvg        = newType("Avg", "glom.grouping", clsObject)
	clsMax        = newType("Max", "glom.grouping", clsObject)
	clsMin        = newType("Min", "glom.grouping", clsObject)
	clsLimit      = newType("Limit", "glom.grouping", clsObject)
	modeGroup     = &pyFunc{name: "GROUP", kind: kindNative, module: "glom.grouping", native: groupMode}
)

// aggregator is implemented by the values with an agg() method.
type aggregator interface {
	Value
	agg(target Value, tree *pyDict) Value
}

// targetIter is glom.grouping.target_iter.
func targetIter(target Value, scope *pyScope) *pyIter {
	iterate := registryOf(scope).getHandler("iterate", target, scope.getItem(clsPath), true)
	var iterator Value
	e := catchPy(func() { iterator = pyCall(iterate, []Value{target}, nil) })
	if e != nil {
		raiseExc(typeErr("failed to iterate on instance of type %s at %s (got %s)",
			strRepr(target.typ().Name), pyRepr(newPath(listItems(scope.getItem(clsPath))...)), pyRepr(e)))
	}
	return pyIterate(iterator)
}

type groupSpec struct{ spec Value }

func (*groupSpec) typ() *pyType { return clsGroup }

// Group is glom.grouping.Group(spec).
func Group(spec Value) Value { return &groupSpec{spec: spec} }

func (g *groupSpec) glomit(target Value, scope *pyScope) Value {
	scope.setItem(MODE, modeGroup)
	scope.setItem(sCurAgg, None())
	scope.setItem(sAccTree, newDict())

	var ret Value = None()
	switch s := g.spec.(type) {
	case *pyDict:
		d := newDict()
		d.cls = s.cls
		ret = d
	case *pyList:
		ret = newList(nil)
	}
	it := targetIter(target, scope)
	for {
		t, ok := it.next()
		if !ok {
			break
		}
		last := ret
		ret = scopeGlom(scope)(t, g.spec, scope)
		if ret == STOP {
			return last
		}
	}
	return ret
}

func (g *groupSpec) reprStr() string { return "Group(" + pyRepr(g.spec) + ")" }

func groupMode(target, spec Value, scope *pyScope) Value {
	recurse := func(s Value) Value { return scopeGlom(scope)(target, s, scope) }
	tree := scope.getItem(sAccTree).(*pyDict)
	if a, ok := spec.(aggregator); ok {
		return a.agg(target, tree)
	}
	if pyCallable(spec) {
		return pyCall(spec, []Value{target}, nil)
	}
	switch sp := spec.(type) {
	case *pyDict:
		specID := Int(objID(spec))
		acc, ok := tree.getItemOK(specID)
		if !ok {
			d := newDict()
			d.cls = sp.cls
			acc = d
			tree.setItem(specID, acc)
		}
		accDict := acc.(*pyDict)
		done := true
		for _, e := range sp.items() {
			keyspec, valspec := e.key, e.val
			if v, ok := tree.getItemOK(keyspec); ok && v == STOP {
				continue
			}
			key := recurse(keyspec)
			if key == SKIP {
				done = false
				continue
			}
			if key == STOP {
				tree.setItem(keyspec, STOP)
				continue
			}
			if !accDict.contains(key) {
				tree.setItem(key, newDict())
			}
			sub, _ := tree.getItemOK(key)
			scope.setItem(sAccTree, sub)
			result := recurse(valspec)
			if result == STOP {
				tree.setItem(keyspec, STOP)
				continue
			}
			done = false
			if result != SKIP {
				accDict.setItem(key, result)
			}
		}
		if done {
			return STOP
		}
		return accDict
	case *pyList:
		specID := Int(objID(spec))
		acc, ok := tree.getItemOK(specID)
		if !ok {
			acc = newList(nil)
			tree.setItem(specID, acc)
		}
		accList := acc.(*pyList)
		for _, valspec := range sp.items {
			if _, isDict := valspec.(*pyDict); isDict {
				raiseExc(&pyExc{cls: clsBadSpec, args: []Value{
					str("dicts within lists are not allowed while in Group mode: " + pyRepr(spec))}})
			}
			result := recurse(valspec)
			if result == STOP {
				return STOP
			}
			if result != SKIP {
				accList.items = append(accList.items, result)
			}
		}
		return accList
	}
	raiseExc(&pyExc{cls: clsBadSpec, args: []Value{
		str("Group mode expected dict, list, callable, or aggregator, not: " + pyRepr(spec))}})
	return nil
}

// ---------------------------------------------------------------- aggregators

type groupFirst struct{}

func (*groupFirst) typ() *pyType { return clsGroupFirst }

// GroupFirst is glom.grouping.First().
func GroupFirst() Value { return &groupFirst{} }

func (f *groupFirst) agg(target Value, tree *pyDict) Value {
	if !tree.contains(f) {
		tree.setItem(f, STOP)
		return target
	}
	return STOP
}

func (f *groupFirst) reprStr() string { return "First()" }

type avgAgg struct{}

func (*avgAgg) typ() *pyType { return clsAvg }

// Avg is glom.grouping.Avg().
func Avg() Value { return &avgAgg{} }

func (a *avgAgg) agg(target Value, tree *pyDict) Value {
	accV, ok := tree.getItemOK(a)
	if !ok {
		accV = newList([]Value{Float(0), Int(0)})
		tree.setItem(a, accV)
	}
	acc := accV.(*pyList)
	acc.items[0] = pyIAdd(acc.items[0], target)
	acc.items[1] = pyIAdd(acc.items[1], Int(1))
	return pyTrueDiv(acc.items[0], acc.items[1])
}

func (a *avgAgg) reprStr() string { return "Avg()" }

type maxAgg struct{}

func (*maxAgg) typ() *pyType { return clsMax }

// Max is glom.grouping.Max().
func Max() Value { return &maxAgg{} }

func (m *maxAgg) agg(target Value, tree *pyDict) Value {
	cur, ok := tree.getItemOK(m)
	if !ok || pyGreater(target, cur) {
		tree.setItem(m, target)
	}
	v, _ := tree.getItemOK(m)
	return v
}

func (m *maxAgg) reprStr() string { return "Max()" }

type minAgg struct{}

func (*minAgg) typ() *pyType { return clsMin }

// Min is glom.grouping.Min().
func Min() Value { return &minAgg{} }

func (m *minAgg) agg(target Value, tree *pyDict) Value {
	cur, ok := tree.getItemOK(m)
	if !ok || pyLess(target, cur) {
		tree.setItem(m, target)
	}
	v, _ := tree.getItemOK(m)
	return v
}

func (m *minAgg) reprStr() string { return "Min()" }

type limitSpec struct {
	n       Value
	subspec Value
}

func (*limitSpec) typ() *pyType { return clsLimit }

// Limit is glom.grouping.Limit(n, subspec); subspec nil is not passing it.
func Limit(n, subspec Value) Value {
	if subspec == nil {
		subspec = newList([]Value{T})
	}
	return &limitSpec{n: n, subspec: subspec}
}

func (l *limitSpec) glomit(target Value, scope *pyScope) Value {
	if scope.getItem(MODE) != Value(modeGroup) {
		raiseExc(&pyExc{cls: clsBadSpec, args: []Value{str("Limit() only valid in Group mode")}})
	}
	tree := scope.getItem(sAccTree).(*pyDict)
	if !tree.contains(l) {
		tree.setItem(l, newList([]Value{Int(0), newDict()}))
	}
	entry, _ := tree.getItemOK(l)
	el := entry.(*pyList)
	scope.setItem(sAccTree, el.items[1])
	el.items[0] = pyIAdd(el.items[0], Int(1))
	if pyGreater(el.items[0], l.n) {
		return STOP
	}
	return scopeGlom(scope)(target, l.subspec, scope)
}

func (l *limitSpec) reprStr() string {
	return "Limit(" + pyRepr(l.n) + ", " + pyRepr(l.subspec) + ")"
}
