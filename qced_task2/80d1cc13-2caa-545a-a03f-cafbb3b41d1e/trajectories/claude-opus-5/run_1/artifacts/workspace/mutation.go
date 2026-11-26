package glom

var (
	clsAssign = newType("Assign", "glom.mutation", clsObject)
	clsDelete = newType("Delete", "glom.mutation", clsObject)
)

func pathArg(path Value) *Path {
	switch p := path.(type) {
	case *pyStr:
		return pathFromText(p.s)
	case *TExpr:
		return newPath(p)
	case *Path:
		return p
	}
	raiseExc(typeErr("path argument must be a .-delimited string, Path, T, or S"))
	return nil
}

// applyForEach is glom.mutation._apply_for_each.
func applyForEach(fn func(Value), path *Path, val Value) {
	layers := path.pathT.stars()
	if layers > 0 {
		for i := 0; i < layers-1; i++ {
			val = pyCall(fnSum, []Value{val, newList(nil)}, nil)
		}
		for _, inner := range iterableItems(val, "apply") {
			fn(inner)
		}
		return
	}
	fn(val)
}

type assignSpec struct {
	op       string
	arg      Value
	origPath *Path
	path     *Path
	val      Value
	missing  Value
}

func (*assignSpec) typ() *pyType { return clsAssign }

// Assign is Assign(path, val, missing=missing); missing nil is not passing it.
func Assign(path, val, missing Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return newAssign(path, val, missing), nil
}

func newAssign(path, val, missing Value) *assignSpec {
	p := pathArg(path)
	items := p.itemsTuple()
	if len(items.items) == 0 {
		raiseExc(valueErr("path must have at least one element"))
	}
	last := items.items[len(items.items)-1].(*pyTuple)
	a := &assignSpec{origPath: p, val: val}
	opStr, ok := last.items[0].(*pyStr)
	if !ok {
		raiseExc(typeErr("'in <string>' requires string as left operand, not %s", last.items[0].typ().Name))
	}
	a.op = opStr.s
	a.arg = last.items[1]
	a.path = p.sliceRange(None(), Int(-1), None())
	if a.op != "[" && a.op != "." && a.op != "P" {
		raiseExc(valueErr("last part of path must be setattr or setitem"))
	}
	if missing != nil {
		if _, isNone := missing.(*pyNone); !isNone {
			if !pyCallable(missing) {
				raiseExc(typeErr("expected missing to be callable, not %s", pyRepr(missing)))
			}
			a.missing = missing
		}
	}
	return a
}

func (a *assignSpec) glomit(target Value, scope *pyScope) Value {
	val := argVal(target, a.val, scope)
	op, arg, path := a.op, a.arg, a.path
	var destTarget Value
	var destPath Value
	if a.path.startsWith(S) {
		destTarget = scope.getItem(UP)
		destPath = a.path.fromT()
	} else {
		destTarget = target
		destPath = a.path
	}
	var dest Value
	e := catchPy(func() { dest = scopeGlom(scope)(destTarget, destPath, scope) })
	if e != nil {
		if !isExcInstance(e, clsPathAccessError) || a.missing == nil {
			raiseExc(e)
		}
		pae := e.(*pyExc)
		remainingPath := a.origPath.sliceRange(Int(int64(pae.partIdx+1)), None(), None())
		val = scopeGlom(scope)(pyCall(a.missing, nil, nil),
			newAssign(remainingPath, val, a.missing), scope)
		items := a.origPath.itemsTuple()
		if pae.partIdx >= len(items.items) {
			raiseExc(newExc(clsIndexError, "tuple index out of range"))
		}
		pair := items.items[pae.partIdx].(*pyTuple)
		op = pair.items[0].(*pyStr).s
		arg = pair.items[1]
		path = a.origPath.sliceRange(None(), Int(int64(pae.partIdx)), None())
		dest = scopeGlom(scope)(destTarget, path, scope)
	}
	applyForEach(func(d Value) {
		assignOp(d, op, arg, val, path, scope)
	}, path, dest)
	return target
}

func (a *assignSpec) reprStr() string {
	if a.missing == nil {
		return "Assign(" + pyRepr(a.origPath) + ", " + pyRepr(a.val) + ")"
	}
	return "Assign(" + pyRepr(a.origPath) + ", " + pyRepr(a.val) + ", missing=" + bbrepr(a.missing) + ")"
}

// AssignFn is the function assign(obj, path, val, missing=missing).
func AssignFn(obj, path, val, missing Value) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	spec := newAssign(path, val, missing)
	v, exc := glomRun(obj, spec, Options{}, nil)
	if exc != nil {
		return nil, excToError(exc)
	}
	return v, nil
}

type deleteSpec struct {
	op            string
	arg           Value
	origPath      *Path
	path          *Path
	ignoreMissing bool
}

func (*deleteSpec) typ() *pyType { return clsDelete }

// Delete is Delete(path, ignore_missing=ignoreMissing).
func Delete(path Value, ignoreMissing bool) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	return newDelete(path, ignoreMissing), nil
}

func newDelete(path Value, ignoreMissing bool) *deleteSpec {
	p := pathArg(path)
	items := p.itemsTuple()
	if len(items.items) == 0 {
		raiseExc(valueErr("path must have at least one element"))
	}
	last := items.items[len(items.items)-1].(*pyTuple)
	d := &deleteSpec{origPath: p, ignoreMissing: ignoreMissing}
	opStr, ok := last.items[0].(*pyStr)
	if !ok {
		raiseExc(typeErr("'in <string>' requires string as left operand, not %s", last.items[0].typ().Name))
	}
	d.op = opStr.s
	d.arg = last.items[1]
	d.path = p.sliceRange(None(), Int(-1), None())
	if d.op != "[" && d.op != "." && d.op != "P" {
		raiseExc(valueErr("last part of path must be an attribute or index"))
	}
	return d
}

func (d *deleteSpec) delOne(dest Value, op string, arg Value, scope *pyScope) {
	switch op {
	case "[":
		e := catchPy(func() { pyDelItem(dest, arg) })
		if e != nil {
			if isExcInstance(e, clsIndexError) {
				if !d.ignoreMissing {
					raiseExc(newPathAssignError(e, d.path, arg, true))
				}
				return
			}
			raiseExc(e)
		}
	case ".":
		name, ok := arg.(*pyStr)
		if !ok {
			raiseExc(typeErr("attribute name must be string, not '%s'", arg.typ().Name))
		}
		e := catchPy(func() { pyDelAttr(dest, name.s) })
		if e != nil {
			if isExcInstance(e, clsAttrError) {
				if !d.ignoreMissing {
					raiseExc(newPathAssignError(e, d.path, arg, true))
				}
				return
			}
			raiseExc(e)
		}
	case "P":
		del := registryOf(scope).getHandler("delete", dest, nil, true)
		e := catchPy(func() { pyCall(del, []Value{dest, arg}, nil) })
		if e != nil && !d.ignoreMissing {
			raiseExc(newPathAssignError(e, d.path, arg, true))
		}
	}
}

func (d *deleteSpec) glomit(target Value, scope *pyScope) Value {
	op, arg, path := d.op, d.arg, d.path
	var destTarget Value
	var destPath Value
	if d.path.startsWith(S) {
		destTarget = scope.getItem(UP)
		destPath = d.path.fromT()
	} else {
		destTarget = target
		destPath = d.path
	}
	var dest Value
	e := catchPy(func() { dest = scopeGlom(scope)(destTarget, destPath, scope) })
	if e != nil {
		if !isExcInstance(e, clsPathAccessError) || !d.ignoreMissing {
			raiseExc(e)
		}
		return target
	}
	applyForEach(func(dd Value) { d.delOne(dd, op, arg, scope) }, path, dest)
	return target
}

func (d *deleteSpec) reprStr() string { return "Delete(" + pyRepr(d.origPath) + ")" }

// DeleteFn is the function delete(obj, path, ignore_missing=ignoreMissing).
func DeleteFn(obj, path Value, ignoreMissing bool) (res Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = nil, panicToError(r)
		}
	}()
	spec := newDelete(path, ignoreMissing)
	v, exc := glomRun(obj, spec, Options{}, nil)
	if exc != nil {
		return nil, excToError(exc)
	}
	return v, nil
}
