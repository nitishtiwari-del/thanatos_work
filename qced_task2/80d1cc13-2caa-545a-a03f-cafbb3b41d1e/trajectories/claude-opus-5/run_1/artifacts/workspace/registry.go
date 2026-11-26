package glom

import "sort"

var (
	clsTargetRegistry    = newType("TargetRegistry", "glom.core", clsObject)
	clsAbstractIterable  = newType("_AbstractIterable", "glom.core", clsObject)
	clsObjStyleKeys      = newType("_ObjStyleKeys", "glom.core", clsObject)
	clsAbstractIterBase  = newType("_AbstractIterableBase", "glom.core", clsObject)
	fnGetSequenceItem    *pyFunc
	fnSetSequenceItem    *pyFunc
	fnDelSequenceItem    *pyFunc
	fnObjStyleKeysGetter *pyFunc
)

func init() {
	clsAbstractIterable.Bases = []*pyType{clsAbstractIterBase}
	clsAbstractIterable.subCheck = func(c *pyType) bool {
		if c == clsStr || c == clsBytes {
			return false
		}
		return c.hasIter
	}
	clsObjStyleKeys.instCheck = func(v Value) bool { return hasDict(v) }

	fnGetSequenceItem = &pyFunc{name: "_get_sequence_item", kind: kindNative, module: "glom.core",
		fn: func(_ Value, args []Value, kw []KW) Value {
			a, b := twoArgs("_get_sequence_item", args, kw)
			return pyGetItem(a, toInt(b))
		}}
	fnSetSequenceItem = &pyFunc{name: "_set_sequence_item", kind: kindNative, module: "glom.mutation",
		fn: func(_ Value, args []Value, kw []KW) Value {
			if len(args) != 3 {
				raiseExc(typeErr("_set_sequence_item expected 3 arguments, got %d", len(args)))
			}
			pySetItem(args[0], toInt(args[1]), args[2])
			return None()
		}}
	fnDelSequenceItem = &pyFunc{name: "_del_sequence_item", kind: kindNative, module: "glom.mutation",
		fn: func(_ Value, args []Value, kw []KW) Value {
			a, b := twoArgs("_del_sequence_item", args, kw)
			pyDelItem(a, toInt(b))
			return None()
		}}
	fnObjStyleKeysGetter = &pyFunc{name: "_ObjStyleKeys.get_keys", kind: kindNative, module: "glom.core",
		fn: func(_ Value, args []Value, kw []KW) Value {
			v := exactlyOne("get_keys", args, kw)
			if !hasDict(v) {
				raiseExc(attrError(v, "__dict__"))
			}
			return &pyDictView{d: instanceDict(v), kind: 0}
		}}
}

// handlerMap is an OrderedDict of type to handler.
type handlerMap struct {
	keys []*pyType
	vals map[*pyType]Value
}

func (m *handlerMap) typ() *pyType { return clsOrderedDict }

func (m *handlerMap) reprStr() string {
	parts := make([]string, 0, len(m.keys))
	for _, k := range m.keys {
		v, _ := m.get(k)
		parts = append(parts, pyRepr(k)+": "+pyRepr(v))
	}
	return "OrderedDict({" + joinComma(parts) + "})"
}

func newHandlerMap() *handlerMap {
	return &handlerMap{vals: map[*pyType]Value{}}
}

func (m *handlerMap) get(t *pyType) (Value, bool) {
	v, ok := m.vals[t]
	return v, ok
}

func (m *handlerMap) set(t *pyType, v Value) {
	if _, ok := m.vals[t]; !ok {
		m.keys = append(m.keys, t)
	}
	m.vals[t] = v
}

func (m *handlerMap) len() int { return len(m.keys) }

// typeTree is the registry's "fuzzy type" tree.
type typeTree struct {
	keys []*pyType
	sub  map[*pyType]*typeTree
}

func newTypeTree() *typeTree { return &typeTree{sub: map[*pyType]*typeTree{}} }

func (t *typeTree) get(k *pyType) (*typeTree, bool) {
	v, ok := t.sub[k]
	return v, ok
}

func (t *typeTree) set(k *pyType, v *typeTree) {
	if _, ok := t.sub[k]; !ok {
		t.keys = append(t.keys, k)
	}
	t.sub[k] = v
}

func (t *typeTree) pop(k *pyType) *typeTree {
	v := t.sub[k]
	delete(t.sub, k)
	for i, kk := range t.keys {
		if kk == k {
			t.keys = append(t.keys[:i], t.keys[i+1:]...)
			break
		}
	}
	return v
}

type autoFunc struct {
	name string
	fn   func(t *pyType) Value
}

// targetRegistry is glom.core.TargetRegistry.
type targetRegistry struct {
	opTypeMap  map[string]*handlerMap
	opTypeTree map[string]*typeTree
	typeCache  map[string]map[*pyType]Value
	opAutoMap  []autoFunc
}

func (r *targetRegistry) typ() *pyType { return clsTargetRegistry }

func newTargetRegistry(registerDefaultTypes bool) *targetRegistry {
	r := &targetRegistry{
		opTypeMap:  map[string]*handlerMap{},
		opTypeTree: map[string]*typeTree{},
		typeCache:  map[string]map[*pyType]Value{},
	}
	r.registerOp("iterate", func(t *pyType) Value {
		if t.hasIter {
			return fnIter
		}
		return falseSingleton
	}, false)
	r.registerOp("get", func(t *pyType) Value { return fnGetattr }, false)
	if registerDefaultTypes {
		r.registerDefaultTypes()
	}
	return r
}

func (r *targetRegistry) registerDefaultTypes() {
	r.register(clsObject, false, nil)
	r.register(clsDict, false, []KW{{Name: "get", Value: fnOpGetitem}})
	r.register(clsDict, false, []KW{{Name: "keys", Value: methodDescriptor(clsDict, "keys")}})
	r.register(clsList, false, []KW{{Name: "get", Value: fnGetSequenceItem}})
	r.register(clsTuple, false, []KW{{Name: "get", Value: fnGetSequenceItem}})
	r.register(clsOrderedDict, false, []KW{{Name: "get", Value: fnOpGetitem}})
	r.register(clsOrderedDict, false, []KW{{Name: "keys", Value: methodDescriptor(clsDict, "keys")}})
	r.register(clsAbstractIterable, false, []KW{{Name: "iterate", Value: fnIter}})
	r.register(clsObjStyleKeys, false, []KW{{Name: "keys", Value: fnObjStyleKeysGetter}})
}

func (r *targetRegistry) getTypeMap(op string) *handlerMap {
	if m, ok := r.opTypeMap[op]; ok {
		return m
	}
	return newHandlerMap()
}

// getHandler returns the handler for op on obj, nil standing for False.
func (r *targetRegistry) getHandler(op string, obj Value, path Value, raiseOnMissing bool) Value {
	objType := obj.typ()
	cache, ok := r.typeCache[op]
	if !ok {
		cache = map[*pyType]Value{}
		r.typeCache[op] = cache
	}
	if v, found := cache[objType]; found {
		if v == Value(falseSingleton) {
			return nil
		}
		return v
	}
	var ret Value = falseSingleton
	typeMap := r.getTypeMap(op)
	if typeMap.len() > 0 {
		if h, found := typeMap.get(objType); found {
			ret = h
		} else {
			tree, ok := r.opTypeTree[op]
			if !ok {
				tree = newTypeTree()
			}
			closest := r.closestType(obj, tree)
			if closest == nil {
				ret = falseSingleton
			} else {
				ret, _ = typeMap.get(closest)
			}
		}
	}
	if ret == Value(falseSingleton) && raiseOnMissing {
		raiseExc(newUnregisteredTarget(op, objType, typeMap, path))
	}
	cache[objType] = ret
	if ret == Value(falseSingleton) {
		return nil
	}
	return ret
}

func (r *targetRegistry) closestType(obj Value, tree *typeTree) *pyType {
	for _, curType := range tree.keys {
		if isInstance(obj, curType) {
			subTree, _ := tree.get(curType)
			sub := r.closestType(obj, subTree)
			if sub == nil {
				return curType
			}
			return sub
		}
	}
	return nil
}

func (r *targetRegistry) registerFuzzyType(op string, newT *pyType, tree *typeTree) *typeTree {
	if tree == nil {
		t, ok := r.opTypeTree[op]
		if !ok {
			t = newTypeTree()
			r.opTypeTree[op] = t
		}
		tree = t
	}
	registered := false
	for _, curType := range append([]*pyType(nil), tree.keys...) {
		switch {
		case isSubclass(curType, newT):
			subTree := tree.pop(curType)
			if existing, ok := tree.get(newT); ok {
				existing.set(curType, subTree)
			} else {
				nt := newTypeTree()
				nt.set(curType, subTree)
				tree.set(newT, nt)
			}
			registered = true
		case isSubclass(newT, curType):
			sub, _ := tree.get(curType)
			tree.set(curType, r.registerFuzzyType(op, newT, sub))
			registered = true
		}
	}
	if !registered {
		tree.set(newT, newTypeTree())
	}
	return tree
}

func isSubclass(a, b *pyType) bool {
	if b.subCheck != nil {
		return b.subCheck(a)
	}
	return a.isSubclassOf(b)
}

func (r *targetRegistry) autoFor(op string) (func(*pyType) Value, bool) {
	for _, a := range r.opAutoMap {
		if a.name == op {
			return a.fn, true
		}
	}
	return nil, false
}

func (r *targetRegistry) register(targetType *pyType, exact bool, kwargs []KW) {
	newOpMap := map[string]Value{}
	var newOpOrder []string
	for _, kw := range kwargs {
		if _, ok := newOpMap[kw.Name]; !ok {
			newOpOrder = append(newOpOrder, kw.Name)
		}
		newOpMap[kw.Name] = kw.Value
	}
	names := map[string]bool{}
	for _, a := range r.opAutoMap {
		names[a.name] = true
	}
	for n := range newOpMap {
		names[n] = true
	}
	sortedNames := make([]string, 0, len(names))
	for n := range names {
		sortedNames = append(sortedNames, n)
	}
	sort.Strings(sortedNames)
	for _, opName := range sortedNames {
		curTypeMap, ok := r.opTypeMap[opName]
		if !ok {
			curTypeMap = newHandlerMap()
			r.opTypeMap[opName] = curTypeMap
		}
		var handler Value
		if h, ok := newOpMap[opName]; ok {
			handler = h
		} else if h, ok := curTypeMap.get(targetType); ok {
			handler = h
		} else {
			auto, found := r.autoFor(opName)
			if !found {
				continue
			}
			handler = auto(targetType)
		}
		if _, ok := newOpMap[opName]; !ok {
			newOpOrder = append(newOpOrder, opName)
		}
		newOpMap[opName] = handler
	}
	for _, opName := range newOpOrder {
		r.opTypeMap[opName].set(targetType, newOpMap[opName])
	}
	if !exact {
		for _, opName := range newOpOrder {
			r.registerFuzzyType(opName, targetType, nil)
		}
	}
	r.typeCache = map[string]map[*pyType]Value{}
}

func (r *targetRegistry) registerOp(opName string, autoFn func(*pyType) Value, exact bool) {
	knownTypes := map[*pyType]bool{}
	for _, m := range r.opTypeMap {
		for _, t := range m.keys {
			knownTypes[t] = true
		}
	}
	typeMap, ok := r.opTypeMap[opName]
	if !ok {
		typeMap = newHandlerMap()
	}
	tree, ok := r.opTypeTree[opName]
	if !ok {
		tree = newTypeTree()
	}
	sortedTypes := make([]*pyType, 0, len(knownTypes))
	for t := range knownTypes {
		sortedTypes = append(sortedTypes, t)
	}
	sort.SliceStable(sortedTypes, func(i, j int) bool { return sortedTypes[i].Name < sortedTypes[j].Name })
	for _, t := range sortedTypes {
		if _, found := typeMap.get(t); found {
			continue
		}
		typeMap.set(t, autoFn(t))
	}
	if !exact {
		for t := range knownTypes {
			r.registerFuzzyType(opName, t, tree)
		}
	}
	r.opTypeMap[opName] = typeMap
	r.opTypeTree[opName] = tree
	r.opAutoMap = append(r.opAutoMap, autoFunc{name: opName, fn: autoFn})
}

// registerMutationOps adds the "assign" and "delete" operations that
// importing glom.mutation registers on the module-level registry.
func (r *targetRegistry) registerMutationOps() {
	r.registerOp("assign", func(t *pyType) Value {
		if t.unassignable {
			return falseSingleton
		}
		if t.hasSetItem {
			if t.hasIndexMeth {
				return fnSetSequenceItem
			}
			return fnOpSetitem
		}
		return fnSetattr
	}, false)
	r.registerOp("delete", func(t *pyType) Value {
		if t.unassignable {
			return falseSingleton
		}
		if t.hasDelItem {
			if t.hasIndexMeth {
				return fnDelSequenceItem
			}
			return fnOpDelitem
		}
		return fnDelattr
	}, false)
}

func newUnregisteredTarget(op string, targetType *pyType, typeMap *handlerMap, path Value) *pyExc {
	if path == nil {
		path = None()
	}
	e := &pyExc{cls: clsUnregisteredTarget, args: []Value{str(op), targetType, typeMap, path}}
	e.path = path
	e.getMessage = func() string {
		if typeMap == nil || typeMap.len() == 0 {
			return "glom() called without registering any types for operation '" + op +
				"'. see glom.register() or Glommer's constructor for details."
		}
		var regTypes []string
		for _, t := range typeMap.keys {
			h, _ := typeMap.get(t)
			if h != nil && pyTruth(h) {
				regTypes = append(regTypes, t.Name)
			}
		}
		sort.Strings(regTypes)
		regTypesStr := "()"
		if len(regTypes) > 0 {
			regTypesStr = "(" + joinComma(regTypes) + ")"
		}
		msg := "target type " + strRepr(targetType.Name) + " not registered for '" + op +
			"', expected one of registered types: " + regTypesStr
		if path != nil && pyTruth(path) {
			msg += " (at " + pyRepr(path) + ")"
		}
		return msg
	}
	return e
}

func joinComma(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ", "
		}
		out += p
	}
	return out
}
