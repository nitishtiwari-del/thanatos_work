package glom

import (
	"math/big"
	"sync"
)

// Value is a Python value: data, a spec, a callable, a class or a sentinel.
// It is implemented only by the values this package creates.
type Value interface {
	typ() *pyType
}

// pyType is a Python type. Types are values too.
type pyType struct {
	Name   string
	Module string
	Bases  []*pyType

	ancestors map[*pyType]bool
	// instCheck overrides isinstance() for this type (ABC behaviour).
	instCheck func(v Value) bool
	// subCheck overrides issubclass() for this type (__subclasshook__).
	subCheck func(c *pyType) bool
	// call implements the type when it is used as a callable.
	call func(args []Value, kw []KW) Value

	// capabilities the target registry's auto-discovery looks for
	hasIter      bool
	hasSetItem   bool
	hasDelItem   bool
	hasIndexMeth bool
	unassignable bool
}

func (c *pyType) typ() *pyType { return clsType }

func newType(name, module string, bases ...*pyType) *pyType {
	c := &pyType{Name: name, Module: module, Bases: bases}
	c.ancestors = map[*pyType]bool{c: true}
	for _, b := range bases {
		for a := range b.ancestors {
			c.ancestors[a] = true
		}
	}
	return c
}

// isSubclassOf is issubclass() without ABC hooks.
func (c *pyType) isSubclassOf(other *pyType) bool { return c.ancestors[other] }

func isInstance(v Value, c *pyType) bool {
	if c.instCheck != nil {
		return c.instCheck(v)
	}
	if c.subCheck != nil {
		return c.subCheck(v.typ())
	}
	return v.typ().isSubclassOf(c)
}

// qualName is the name traceback uses for an exception's class.
func (c *pyType) qualName() string {
	if c.Module == "builtins" || c.Module == "__main__" || c.Module == "" {
		return c.Name
	}
	return c.Module + "." + c.Name
}

var (
	clsObject = newType("object", "builtins")
	clsType   = newType("type", "builtins", clsObject)

	clsNoneType = newType("NoneType", "builtins", clsObject)
	clsInt      = newType("int", "builtins", clsObject)
	clsBool     = newType("bool", "builtins", clsInt)
	clsFloat    = newType("float", "builtins", clsObject)
	clsStr      = newType("str", "builtins", clsObject)
	clsBytes    = newType("bytes", "builtins", clsObject)
	clsList     = newType("list", "builtins", clsObject)
	clsTuple    = newType("tuple", "builtins", clsObject)
	clsDict     = newType("dict", "builtins", clsObject)
	clsSet      = newType("set", "builtins", clsObject)
	clsFrozen   = newType("frozenset", "builtins", clsObject)
	clsSlice    = newType("slice", "builtins", clsObject)

	clsOrderedDict = newType("OrderedDict", "collections", clsDict)

	clsBuiltinFunc = newType("builtin_function_or_method", "builtins", clsObject)
	clsMethodDescr = newType("method_descriptor", "builtins", clsObject)
	clsFunction    = newType("function", "builtins", clsObject)
	clsGenerator   = newType("generator", "builtins", clsObject)

	clsDictKeys   = newType("dict_keys", "builtins", clsObject)
	clsDictValues = newType("dict_values", "builtins", clsObject)
	clsDictItems  = newType("dict_items", "builtins", clsObject)

	clsChainMap  = newType("ChainMap", "collections", clsObject)
	clsZip       = newType("zip", "builtins", clsObject)
	clsScopeVars = newType("ScopeVars", "glom.core", clsObject)
)

func init() {
	for _, c := range []*pyType{clsStr, clsBytes, clsList, clsTuple, clsDict, clsSet, clsFrozen,
		clsOrderedDict, clsGenerator, clsDictKeys, clsDictValues, clsDictItems, clsChainMap, clsZip} {
		c.hasIter = true
	}
	for _, c := range []*pyType{clsInt, clsBool, clsFloat, clsStr, clsBytes, clsTuple, clsSet,
		clsFrozen, clsSlice, clsZip} {
		c.unassignable = true
	}
	for _, c := range []*pyType{clsDict, clsOrderedDict, clsList, clsChainMap} {
		c.hasSetItem = true
		c.hasDelItem = true
	}
	clsList.hasIndexMeth = true
}

// ---------------------------------------------------------------- identity

var (
	idMu    sync.Mutex
	idTable = map[Value]int64{}
	idNext  = int64(0x7f1b2c3d4000)
)

// objID stands in for CPython's id(): a stable, unique, address-like number.
func objID(v Value) int64 {
	idMu.Lock()
	defer idMu.Unlock()
	if id, ok := idTable[v]; ok {
		return id
	}
	idNext += 48
	idTable[v] = idNext
	return idNext
}

// ---------------------------------------------------------------- scalars

type pyNone struct{}

func (*pyNone) typ() *pyType { return clsNoneType }

var noneSingleton = &pyNone{}

// None returns Python's None.
func None() Value { return noneSingleton }

type pyBool struct{ b bool }

func (*pyBool) typ() *pyType { return clsBool }

var trueSingleton = &pyBool{true}
var falseSingleton = &pyBool{false}

// Bool returns True or False.
func Bool(b bool) Value {
	if b {
		return trueSingleton
	}
	return falseSingleton
}

type pyInt struct{ v *big.Int }

func (*pyInt) typ() *pyType { return clsInt }

var smallInts = func() []*pyInt {
	s := make([]*pyInt, 262)
	for i := range s {
		s[i] = &pyInt{big.NewInt(int64(i - 5))}
	}
	return s
}()

func intFromBig(i *big.Int) Value {
	if i.IsInt64() {
		v := i.Int64()
		if v >= -5 && v <= 256 {
			return smallInts[v+5]
		}
	}
	return &pyInt{new(big.Int).Set(i)}
}

// Int returns an int.
func Int(i int64) Value {
	if i >= -5 && i <= 256 {
		return smallInts[i+5]
	}
	return &pyInt{big.NewInt(i)}
}

// BigInt returns an int of any size. The argument is copied.
func BigInt(i *big.Int) Value { return intFromBig(i) }

type pyFloat struct{ v float64 }

func (*pyFloat) typ() *pyType { return clsFloat }

// Float returns a float.
func Float(f float64) Value { return &pyFloat{f} }

type pyStr struct {
	s     string
	runes []rune // nil when s is all-ASCII
}

func (*pyStr) typ() *pyType { return clsStr }

var internedStr = map[string]*pyStr{}

func init() {
	internedStr[""] = &pyStr{s: ""}
	for r := rune(0); r < 0x100; r++ {
		s := string(r)
		internedStr[s] = newStr(s)
	}
}

func newStr(s string) *pyStr {
	v := &pyStr{s: s}
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			v.runes = []rune(s)
			break
		}
	}
	return v
}

func str(s string) Value {
	if v, ok := internedStr[s]; ok {
		return v
	}
	return newStr(s)
}

// String returns a str holding s, which must be valid UTF-8.
func String(s string) Value { return str(s) }

func (s *pyStr) length() int {
	if s.runes != nil {
		return len(s.runes)
	}
	return len(s.s)
}

func (s *pyStr) slice(lo, hi int) string {
	if s.runes != nil {
		return string(s.runes[lo:hi])
	}
	return s.s[lo:hi]
}

type pyBytes struct{ b []byte }

func (*pyBytes) typ() *pyType { return clsBytes }

// Bytes returns a bytes object. The argument is copied.
func Bytes(b []byte) Value {
	c := make([]byte, len(b))
	copy(c, b)
	return &pyBytes{c}
}

// ---------------------------------------------------------------- sequences

type pyList struct{ items []Value }

func (*pyList) typ() *pyType { return clsList }

// List returns a new list holding the items.
func List(items ...Value) Value {
	c := make([]Value, len(items))
	copy(c, items)
	return &pyList{c}
}

func newList(items []Value) *pyList { return &pyList{items} }

type pyTuple struct{ items []Value }

func (*pyTuple) typ() *pyType { return clsTuple }

var emptyTuple = &pyTuple{}

// Tuple returns a tuple holding the items.
func Tuple(items ...Value) Value {
	if len(items) == 0 {
		return emptyTuple
	}
	c := make([]Value, len(items))
	copy(c, items)
	return &pyTuple{c}
}

func newTuple(items []Value) *pyTuple {
	if len(items) == 0 {
		return emptyTuple
	}
	return &pyTuple{items}
}

type pySlice struct{ start, stop, step Value }

func (*pySlice) typ() *pyType { return clsSlice }

// Slice returns slice(start, stop, step); pass None() for an omitted part.
func Slice(start, stop, step Value) Value {
	if start == nil {
		start = None()
	}
	if stop == nil {
		stop = None()
	}
	if step == nil {
		step = None()
	}
	return &pySlice{start, stop, step}
}

// ---------------------------------------------------------------- objects

type pyObj struct {
	cls  *pyType
	dict *pyDict
}

func (o *pyObj) typ() *pyType { return o.cls }

var objClasses = map[string]*pyType{}

// NewObject returns an instance of the Object class named class (one class
// per name) with the given attributes, in order.
func NewObject(class string, names []string, values []Value) Value {
	cls, ok := objClasses[class]
	if !ok {
		cls = newType(class, "objects", clsObject)
		objClasses[class] = cls
	}
	d := newDict()
	for i, n := range names {
		var v Value = None()
		if i < len(values) {
			v = values[i]
		}
		d.setItem(str(n), v)
	}
	return &pyObj{cls: cls, dict: d}
}

// ---------------------------------------------------------------- sentinel

type pySentinel struct {
	name string
	cls  *pyType
	dict *pyDict
}

func (s *pySentinel) typ() *pyType { return s.cls }

func makeSentinel(name string) *pySentinel {
	s := &pySentinel{name: name, cls: newType("Sentinel", "boltons.typeutils", clsObject)}
	s.dict = newDict()
	s.dict.setItem(str("name"), str(name))
	s.dict.setItem(str("var_name"), None())
	return s
}

// Sentinels: glom's SKIP, STOP, UP, ROOT and MODE.
var (
	SKIP Value = makeSentinel("SKIP")
	STOP Value = makeSentinel("STOP")
	UP   Value = makeSentinel("UP")
	ROOT Value = makeSentinel("ROOT")
	MODE Value = makeSentinel("MODE")
)

var (
	sMISSING        = makeSentinel("_MISSING")
	sLastChildScope = makeSentinel("LAST_CHILD_SCOPE")
	sNoPyframe      = makeSentinel("NO_PYFRAME")
	sMinMode        = makeSentinel("MIN_MODE")
	sChildErrors    = makeSentinel("CHILD_ERRORS")
	sCurError       = makeSentinel("CUR_ERROR")
	sAccTree        = makeSentinel("ACC_TREE")
	sCurAgg         = makeSentinel("CUR_AGG")
	sRaise          = makeSentinel("RAISE")
)

// ---------------------------------------------------------------- views

type pyDictView struct {
	d    *pyDict
	kind int // 0 keys, 1 values, 2 items
}

func (v *pyDictView) typ() *pyType {
	switch v.kind {
	case 1:
		return clsDictValues
	case 2:
		return clsDictItems
	}
	return clsDictKeys
}

func (v *pyDictView) list() []Value {
	out := []Value{}
	for _, e := range v.d.items() {
		switch v.kind {
		case 1:
			out = append(out, e.val)
		case 2:
			out = append(out, newTuple([]Value{e.key, e.val}))
		default:
			out = append(out, e.key)
		}
	}
	return out
}

// ---------------------------------------------------------------- iterators

// pyIter wraps a Go closure as a Python iterator.
type pyIter struct {
	cls  *pyType
	next func() (Value, bool)
}

func (i *pyIter) typ() *pyType {
	if i.cls == nil {
		return clsGenerator
	}
	return i.cls
}

func newIter(next func() (Value, bool)) *pyIter { return &pyIter{next: next} }

func iterOf(items []Value) *pyIter {
	i := 0
	return newIter(func() (Value, bool) {
		if i >= len(items) {
			return nil, false
		}
		v := items[i]
		i++
		return v, true
	})
}

// ---------------------------------------------------------------- misc

func pyTruth(v Value) bool {
	switch t := v.(type) {
	case *pyNone:
		return false
	case *pyBool:
		return t.b
	case *pyInt:
		return t.v.Sign() != 0
	case *pyFloat:
		return t.v != 0
	case *pyStr:
		return t.s != ""
	case *pyBytes:
		return len(t.b) != 0
	case *pyList:
		return len(t.items) != 0
	case *pyTuple:
		return len(t.items) != 0
	case *pyDict:
		return t.len() != 0
	case *pySet:
		return t.used != 0
	case *pySentinel:
		return false
	case *pyDictView:
		return len(t.list()) != 0
	}
	return true
}

func pyLen(v Value) (int, bool) {
	switch t := v.(type) {
	case *pyStr:
		return t.length(), true
	case *pyBytes:
		return len(t.b), true
	case *pyList:
		return len(t.items), true
	case *pyTuple:
		return len(t.items), true
	case *pyDict:
		return t.len(), true
	case *pySet:
		return t.used, true
	case *pyDictView:
		return len(t.list()), true
	case *pyScopeVars:
		return t.dict.len(), true
	}
	return 0, false
}

type pyScopeVars struct{ dict *pyDict }

func (*pyScopeVars) typ() *pyType { return clsScopeVars }
