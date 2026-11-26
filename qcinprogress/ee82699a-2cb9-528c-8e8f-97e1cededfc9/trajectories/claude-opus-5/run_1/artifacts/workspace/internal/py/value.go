// Package py implements the subset of the Python 3.12 object model, runtime
// and language needed by the Chameleon template engine.
//
// Ported to Go from the CPython behaviour relied upon by the original
// Chameleon Python implementation. Modified: 2026-11-01.
package py

import (
	"math"
	"math/big"
	"sort"
	"unicode/utf8"
)

// Value is a Python value.
type Value interface {
	pyval()
}

// Host is embedded by types outside this package that act as Python values.
type Host struct{}

func (Host) pyval() {}

// host is embedded by the value types of this package, so that they expose no
// extra exported field.
type host struct{}

func (host) pyval() {}

// HostObject is implemented by host values that take part in the object
// protocol.
type HostObject interface {
	Value
	PyTypeName() string
	PyGetAttr(name string) (Value, bool, error)
	PyGetItem(key Value) (Value, error)
	PyCall(args []Value, kwargs []Keyword) (Value, error)
	PyRepr() string
}

// Keyword is one keyword argument of a call.
type Keyword struct {
	Name  string
	Value Value
}

// Type is a Python type object.
type Type struct {
	Host
	Name  string
	Base  *Type
	IsExc bool
	// New constructs an instance when the type is called.
	New func(t *Type, args []Value, kwargs []Keyword) (Value, error)
}

func (t *Type) PyTypeName() string { return "type" }
func (t *Type) PyRepr() string     { return "<class '" + t.Name + "'>" }
func (t *Type) PyGetAttr(name string) (Value, bool, error) {
	switch name {
	case "__name__":
		return NewStr(t.Name), true, nil
	}
	return nil, false, nil
}
func (t *Type) PyGetItem(key Value) (Value, error) { return nil, notSubscriptable(t) }
func (t *Type) PyCall(args []Value, kwargs []Keyword) (Value, error) {
	if t.IsExc {
		return newExcInstance(t, args, kwargs)
	}
	if t.New == nil {
		return nil, TypeErrorf("cannot create '%s' instances", t.Name)
	}
	return t.New(t, args, kwargs)
}

// IsSubtype reports whether t is a subtype of other.
func (t *Type) IsSubtype(other *Type) bool {
	for c := t; c != nil; c = c.Base {
		if c == other {
			return true
		}
	}
	return false
}

// Core type objects.
var (
	ObjectType    = &Type{Name: "object"}
	TypeType      = &Type{Name: "type", Base: ObjectType}
	NoneTypeType  = &Type{Name: "NoneType", Base: ObjectType}
	BoolType      = &Type{Name: "bool", Base: nil}
	IntType       = &Type{Name: "int", Base: ObjectType}
	FloatType     = &Type{Name: "float", Base: ObjectType}
	ComplexType   = &Type{Name: "complex", Base: ObjectType}
	StrType       = &Type{Name: "str", Base: ObjectType}
	BytesType     = &Type{Name: "bytes", Base: ObjectType}
	ByteArrayType = &Type{Name: "bytearray", Base: ObjectType}
	ListType      = &Type{Name: "list", Base: ObjectType}
	TupleType     = &Type{Name: "tuple", Base: ObjectType}
	DictType      = &Type{Name: "dict", Base: ObjectType}
	SetType       = &Type{Name: "set", Base: ObjectType}
	FrozenSetType = &Type{Name: "frozenset", Base: ObjectType}
	RangeType     = &Type{Name: "range", Base: ObjectType}
	SliceType     = &Type{Name: "slice", Base: ObjectType}
	FunctionType  = &Type{Name: "function", Base: ObjectType}
	BuiltinType   = &Type{Name: "builtin_function_or_method", Base: ObjectType}
	MethodType    = &Type{Name: "method", Base: ObjectType}
	GeneratorType = &Type{Name: "generator", Base: ObjectType}
	EllipsisType  = &Type{Name: "ellipsis", Base: ObjectType}
	NotImplType   = &Type{Name: "NotImplementedType", Base: ObjectType}

	// Subclasses used by the template engine.
	MarkupType       = &Type{Name: "Markup", Base: StrType}
	CallableStrType  = &Type{Name: "callablestr", Base: StrType}
	CallableIntType  = &Type{Name: "callableint", Base: IntType}
	TokenType        = &Type{Name: "Token", Base: StrType}
	ScopeType        = &Type{Name: "Scope", Base: DictType}
	ListIteratorType = &Type{Name: "list_iterator", Base: ObjectType}
)

func init() {
	BoolType.Base = IntType
}

// ---------------------------------------------------------------------------
// None, NotImplemented, Ellipsis

type noneType struct{ Host }

// None is Python's None.
var None Value = &noneType{}

type notImplementedType struct{ Host }

// NotImplemented is Python's NotImplemented.
var NotImplemented Value = &notImplementedType{}

type ellipsisType struct{ Host }

// Ellipsis is Python's Ellipsis.
var Ellipsis Value = &ellipsisType{}

// ---------------------------------------------------------------------------
// bool

type boolVal struct {
	Host
	b bool
}

// True and False are the Python bool singletons.
var (
	True  Value = &boolVal{b: true}
	False Value = &boolVal{b: false}
)

// NewBool returns True or False.
func NewBool(b bool) Value {
	if b {
		return True
	}
	return False
}

// ---------------------------------------------------------------------------
// int

// Int is a Python int.
type Int struct {
	Host
	i   *big.Int
	cls *Type
}

// NewInt returns an int from an int64.
func NewInt(i int64) *Int {
	if i >= -5 && i <= 256 {
		return smallInts[i+5]
	}
	return &Int{i: big.NewInt(i)}
}

// NewBigInt returns an int from a big integer; the value is not copied.
func NewBigInt(i *big.Int) *Int { return &Int{i: i} }

// NewCallableInt returns a callableint, an int that may also be called.
func NewCallableInt(i int64) *Int { return &Int{i: big.NewInt(i), cls: CallableIntType} }

// Big returns the integer value.
func (i *Int) Big() *big.Int { return i.i }

// Int64 returns the value as an int64 and whether it fits.
func (i *Int) Int64() (int64, bool) {
	if i.i.IsInt64() {
		return i.i.Int64(), true
	}
	return 0, false
}

// Float is a Python float.
type Float struct {
	Host
	f float64
}

// NewFloat returns a float.
func NewFloat(f float64) *Float { return &Float{f: f} }

// F returns the float value.
func (f *Float) F() float64 { return f.f }

// ---------------------------------------------------------------------------
// str

// Str is a Python str.
type Str struct {
	Host
	s   string
	rs  []rune
	cls *Type
	// Token data
	pos      int
	source   *string
	filename string
}

// NewStr returns a str.
func NewStr(s string) *Str { return &Str{s: s} }

// NewStrSub returns an instance of a str subclass.
func NewStrSub(s string, cls *Type) *Str { return &Str{s: s, cls: cls} }

// NewMarkup returns a Markup instance (a str that renders as structure).
func NewMarkup(s string) *Str { return &Str{s: s, cls: MarkupType} }

// S returns the string value.
func (s *Str) S() string { return s.s }

// Runes returns the code points of the string.
func (s *Str) Runes() []rune {
	if s.rs == nil {
		s.rs = []rune(s.s)
	}
	return s.rs
}

// Len returns the number of code points.
func (s *Str) Len() int {
	if len(s.s) == len(s.rs) || isASCII(s.s) {
		return len(s.s)
	}
	return len(s.Runes())
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// IsMarkup reports whether the string carries an __html__ method.
func (s *Str) IsMarkup() bool { return s.cls == MarkupType }

// ---------------------------------------------------------------------------
// bytes

// Bytes is a Python bytes object.
type Bytes struct {
	Host
	b   []byte
	cls *Type
}

// NewBytes returns a bytes object; the slice is not copied.
func NewBytes(b []byte) *Bytes { return &Bytes{b: b} }

// B returns the bytes.
func (b *Bytes) B() []byte { return b.b }

// ---------------------------------------------------------------------------
// list, tuple

// List is a Python list.
type List struct {
	Host
	items []Value
}

// NewList returns a list holding items (the slice is adopted).
func NewList(items ...Value) *List { return &List{items: items} }

// Items returns the list contents.
func (l *List) Items() []Value { return l.items }

// Tuple is a Python tuple.
type Tuple struct {
	Host
	items []Value
}

// NewTuple returns a tuple holding items (the slice is adopted).
func NewTuple(items ...Value) *Tuple { return &Tuple{items: items} }

// Items returns the tuple contents.
func (t *Tuple) Items() []Value { return t.items }

// ---------------------------------------------------------------------------
// dict

type dentry struct {
	key  Value
	val  Value
	hash int64
}

// Dict is a Python dict. It is also the base of Scope.
type Dict struct {
	Host
	entries []dentry
	cls     *Type
	root    *Dict
}

// NewEmptyDict returns an empty dict.
func NewEmptyDict() *Dict { return &Dict{} }

// Len returns the number of items.
func (d *Dict) Len() int { return len(d.entries) }

// Keys returns the keys in insertion order.
func (d *Dict) Keys() []Value {
	out := make([]Value, len(d.entries))
	for i, e := range d.entries {
		out[i] = e.key
	}
	return out
}

// Values returns the values in insertion order.
func (d *Dict) Values() []Value {
	out := make([]Value, len(d.entries))
	for i, e := range d.entries {
		out[i] = e.val
	}
	return out
}

func (d *Dict) find(key Value, hash int64) int {
	for i := range d.entries {
		if d.entries[i].hash != hash {
			continue
		}
		eq, err := valueEqual(d.entries[i].key, key)
		if err == nil && eq {
			return i
		}
	}
	return -1
}

// GetItem looks a key up, returning whether it was found.
func (d *Dict) GetItem(key Value) (Value, bool, error) {
	h, err := Hash(key)
	if err != nil {
		return nil, false, err
	}
	i := d.find(key, h)
	if i < 0 {
		return nil, false, nil
	}
	return d.entries[i].val, true, nil
}

// SetItem stores a key.
func (d *Dict) SetItem(key, val Value) error {
	h, err := Hash(key)
	if err != nil {
		return err
	}
	i := d.find(key, h)
	if i < 0 {
		d.entries = append(d.entries, dentry{key: key, val: val, hash: h})
		return nil
	}
	d.entries[i].val = val
	return nil
}

// DelItem removes a key, reporting whether it was present.
func (d *Dict) DelItem(key Value) (bool, error) {
	h, err := Hash(key)
	if err != nil {
		return false, err
	}
	i := d.find(key, h)
	if i < 0 {
		return false, nil
	}
	d.entries = append(d.entries[:i], d.entries[i+1:]...)
	return true, nil
}

// Copy returns a shallow copy of the dict.
func (d *Dict) Copy() *Dict {
	out := &Dict{entries: make([]dentry, len(d.entries))}
	copy(out.entries, d.entries)
	return out
}

// NewDict builds a dict from parallel key and value slices.
func NewDict(keys, values []Value) (*Dict, error) {
	d := &Dict{}
	n := len(keys)
	if len(values) < n {
		n = len(values)
	}
	for i := 0; i < n; i++ {
		if err := d.SetItem(keys[i], values[i]); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// ---------------------------------------------------------------------------
// Scope

// NewScope returns an empty scope.
func NewScope() *Dict { return &Dict{cls: ScopeType} }

// IsScope reports whether the dict is a scope.
func (d *Dict) IsScope() bool { return d.cls == ScopeType }

// ScopeGet implements Scope.get.
func (d *Dict) ScopeGet(name string) (Value, bool) {
	key := NewStr(name)
	h, _ := Hash(key)
	if i := d.find(key, h); i >= 0 {
		return d.entries[i].val, true
	}
	if d.root != nil {
		if i := d.root.find(key, h); i >= 0 {
			return d.root.entries[i].val, true
		}
	}
	return nil, false
}

// ScopeSetLocal sets a name in the scope itself.
func (d *Dict) ScopeSetLocal(name string, v Value) {
	_ = d.SetItem(NewStr(name), v)
}

// ScopeSetGlobal sets a name in the scope root.
func (d *Dict) ScopeSetGlobal(name string, v Value) {
	root := d.root
	if root == nil {
		root = d
	}
	_ = root.SetItem(NewStr(name), v)
}

// ScopeDelete removes a name from the scope itself.
func (d *Dict) ScopeDelete(name string) bool {
	ok, _ := d.DelItem(NewStr(name))
	return ok
}

// ScopeCopy implements Scope.copy.
func (d *Dict) ScopeCopy() *Dict {
	out := &Dict{cls: ScopeType, entries: make([]dentry, len(d.entries))}
	copy(out.entries, d.entries)
	if d.root != nil {
		out.root = d.root
	} else {
		out.root = d
	}
	return out
}

// ScopeUpdate copies all items of other into the scope.
func (d *Dict) ScopeUpdate(other *Dict) {
	for _, e := range other.entries {
		_ = d.SetItem(e.key, e.val)
	}
}

// ScopeKeys returns the scope keys in iteration order.
func (d *Dict) ScopeKeys() []Value {
	out := d.Keys()
	if d.root != nil {
		for _, e := range d.root.entries {
			h, _ := Hash(e.key)
			if d.find(e.key, h) < 0 {
				out = append(out, e.key)
			}
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// range, slice

// Range is a Python range.
type Range struct {
	Host
	start, stop, step *big.Int
}

// NewRange returns a range object.
func NewRange(start, stop, step *big.Int) *Range {
	return &Range{start: start, stop: stop, step: step}
}

// RangeLen returns the number of items in the range.
func (r *Range) RangeLen() *big.Int {
	// n = max(0, ceil((stop - start) / step))
	diff := new(big.Int).Sub(r.stop, r.start)
	if r.step.Sign() > 0 {
		diff.Sub(diff, big.NewInt(1))
		diff.Add(diff, r.step)
		diff.Div(diff, r.step)
	} else {
		diff.Add(diff, big.NewInt(1))
		diff.Add(diff, r.step)
		diff.Div(diff, r.step)
	}
	if diff.Sign() < 0 {
		return big.NewInt(0)
	}
	return diff
}

// Index returns the i'th item of the range.
func (r *Range) Index(i *big.Int) *big.Int {
	v := new(big.Int).Mul(r.step, i)
	return v.Add(v, r.start)
}

// Slice is a Python slice.
type Slice struct {
	Host
	start, stop, step Value
}

// NewSlice returns a slice object.
func NewSlice(start, stop, step Value) *Slice {
	return &Slice{start: start, stop: stop, step: step}
}

// ---------------------------------------------------------------------------
// Object (host-defined class instances)

// Object is an instance of a class defined by the calling program.
type Object struct {
	host
	Class   string
	Attrs   map[string]Value
	Str     func() (string, error)
	Repr    func() (string, error)
	Call    func(args []Value, kwargs []Keyword) (Value, error)
	GetItem func(key Value) (Value, error)
	Bool    func() (bool, error)
	Len     func() (int, error)
	Iter    func() ([]Value, error)

	cls *Type
}

func (o *Object) typeObject() *Type {
	if o.cls == nil {
		o.cls = &Type{Name: o.Class, Base: ObjectType}
	}
	return o.cls
}

// ---------------------------------------------------------------------------
// functions

// Func is a Python function.
type Func struct {
	Host
	Name string
	// Builtin implementations.
	Go func(args []Value, kwargs []Keyword) (Value, error)
	// Interpreted functions.
	Def   *FuncDef
	Frame *Frame
	// Bound receiver for builtin methods.
	Self    Value
	Builtin bool
}

// NewFunc returns a function with a Go implementation.
func NewFunc(name string, fn func(args []Value, kwargs []Keyword) (Value, error)) *Func {
	return &Func{Name: name, Go: fn}
}

func newBuiltin(name string, fn func(args []Value, kwargs []Keyword) (Value, error)) *Func {
	return &Func{Name: name, Go: fn, Builtin: true}
}

func newMethod(name string, self Value, fn func(args []Value, kwargs []Keyword) (Value, error)) *Func {
	return &Func{Name: name, Go: fn, Self: self, Builtin: true}
}

// Iterator is a Python iterator.
type Iterator struct {
	Host
	name string
	next func() (Value, error)
	// lengthHint, when non-nil, reports the remaining item count.
	lengthHint func() int
}

// NewIterator returns an iterator calling next until it returns StopIteration.
func NewIterator(name string, next func() (Value, error)) *Iterator {
	return &Iterator{name: name, next: next}
}

// DictView is a dict keys/values/items view.
type DictView struct {
	Host
	d    *Dict
	kind int // 0 keys, 1 values, 2 items
}

const (
	viewKeys = iota
	viewValues
	viewItems
)

func (v *DictView) typeName() string {
	switch v.kind {
	case viewValues:
		return "dict_values"
	case viewItems:
		return "dict_items"
	}
	return "dict_keys"
}

func (v *DictView) list() []Value {
	out := make([]Value, 0, len(v.d.entries))
	for _, e := range v.d.entries {
		switch v.kind {
		case viewKeys:
			out = append(out, e.key)
		case viewValues:
			out = append(out, e.val)
		default:
			out = append(out, NewTuple(e.key, e.val))
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Marker values used by the template engine

// Marker is a sentinel object with a fixed repr.
type Marker struct {
	Host
	Name string
}

// ---------------------------------------------------------------------------
// type inspection

// TypeOf returns the type object of a value.
func TypeOf(v Value) *Type {
	switch t := v.(type) {
	case *noneType:
		return NoneTypeType
	case *notImplementedType:
		return NotImplType
	case *ellipsisType:
		return EllipsisType
	case *boolVal:
		return BoolType
	case *Int:
		if t.cls != nil {
			return t.cls
		}
		return IntType
	case *Float:
		return FloatType
	case *Complex:
		return ComplexType
	case *Str:
		if t.cls != nil {
			return t.cls
		}
		return StrType
	case *Bytes:
		if t.cls != nil {
			return t.cls
		}
		return BytesType
	case *List:
		return ListType
	case *Tuple:
		return TupleType
	case *Dict:
		if t.cls != nil {
			return t.cls
		}
		return DictType
	case *Set:
		if t.frozen {
			return FrozenSetType
		}
		return SetType
	case *Range:
		return RangeType
	case *Slice:
		return SliceType
	case *Type:
		return TypeType
	case *Func:
		if t.Builtin {
			if t.Self != nil {
				return BuiltinType
			}
			return BuiltinType
		}
		return FunctionType
	case *Iterator:
		return &Type{Name: t.name, Base: ObjectType}
	case *DictView:
		return &Type{Name: t.typeName(), Base: ObjectType}
	case *Object:
		return t.typeObject()
	case *Exc:
		return t.cls
	case *Marker:
		return &Type{Name: "ImportableMarker", Base: ObjectType}
	case HostObject:
		return &Type{Name: t.PyTypeName(), Base: ObjectType}
	}
	return ObjectType
}

// TypeName returns type(v).__name__.
func TypeName(v Value) string { return TypeOf(v).Name }

// ---------------------------------------------------------------------------
// truth

// Truth returns the truth value of v.
func Truth(v Value) (bool, error) {
	switch t := v.(type) {
	case *noneType:
		return false, nil
	case *boolVal:
		return t.b, nil
	case *Int:
		return t.i.Sign() != 0, nil
	case *Float:
		return t.f != 0, nil
	case *Complex:
		return t.re != 0 || t.im != 0, nil
	case *Str:
		return len(t.s) > 0, nil
	case *Bytes:
		return len(t.b) > 0, nil
	case *List:
		return len(t.items) > 0, nil
	case *Tuple:
		return len(t.items) > 0, nil
	case *Dict:
		if t.IsScope() {
			return len(t.ScopeKeys()) > 0, nil
		}
		return len(t.entries) > 0, nil
	case *Set:
		return t.Len() > 0, nil
	case *Range:
		return t.RangeLen().Sign() != 0, nil
	case *DictView:
		return len(t.list()) > 0, nil
	case *Object:
		if t.Bool != nil {
			b, err := t.Bool()
			return b, err
		}
		if t.Len != nil {
			n, err := t.Len()
			return n != 0, err
		}
		return true, nil
	}
	return true, nil
}

// ---------------------------------------------------------------------------
// hashing

const hashModulus = int64((1 << 61) - 1)

// Hash returns Python's hash of a value.
func Hash(v Value) (int64, error) {
	switch t := v.(type) {
	case *noneType:
		return 0xDEADBEEF, nil
	case *boolVal:
		if t.b {
			return 1, nil
		}
		return 0, nil
	case *Int:
		return hashBig(t.i), nil
	case *Float:
		return hashFloat(t.f), nil
	case *Str:
		return hashString(t.s), nil
	case *Bytes:
		return hashString(string(t.b)), nil
	case *Tuple:
		return hashTuple(t.items)
	case *Set:
		if t.frozen {
			return t.hashValue()
		}
		return 0, TypeErrorf("unhashable type: 'set'")
	case *Type:
		return hashString("type:" + t.Name), nil
	case *Range:
		return 0, TypeErrorf("unhashable type: 'range'")
	case *List:
		return 0, TypeErrorf("unhashable type: 'list'")
	case *Dict:
		return 0, TypeErrorf("unhashable type: '%s'", TypeName(v))
	case *Slice:
		return 0, TypeErrorf("unhashable type: 'slice'")
	case *Func:
		return int64(identity(v)), nil
	case *Object:
		return int64(identity(v)), nil
	case *Exc:
		return int64(identity(v)), nil
	case *Marker:
		return int64(identity(v)), nil
	}
	return int64(identity(v)), nil
}

func hashBig(i *big.Int) int64 {
	m := big.NewInt(hashModulus)
	r := new(big.Int).Mod(new(big.Int).Abs(i), m)
	h := r.Int64()
	if i.Sign() < 0 {
		h = -h
		if h == -1 {
			h = -2
		}
	}
	return h
}

func hashFloat(f float64) int64 {
	if math.IsInf(f, 1) {
		return 314159
	}
	if math.IsInf(f, -1) {
		return -314159
	}
	if math.IsNaN(f) {
		return 0
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e18 {
		return hashBig(big.NewInt(int64(f)))
	}
	// CPython's algorithm for non-integral floats.
	frac, expo := math.Frexp(f)
	sign := int64(1)
	if frac < 0 {
		sign = -1
		frac = -frac
	}
	var x uint64
	for frac != 0 {
		x = ((x << 28) & uint64(hashModulus)) | x>>33
		frac *= 268435456.0 // 2**28
		expo -= 28
		hipart := int64(frac)
		frac -= float64(hipart)
		x += uint64(hipart)
		if x >= uint64(hashModulus) {
			x -= uint64(hashModulus)
		}
	}
	if expo >= 0 {
		expo = expo % 61
	} else {
		expo = 61 - ((-expo) % 61)
	}
	x = ((x << uint(expo)) & uint64(hashModulus)) | x>>uint(61-expo)
	h := int64(x) * sign
	if h == -1 {
		h = -2
	}
	return h
}

func hashString(s string) int64 {
	// Stable, non-randomised string hash. Only bucket assignment depends on
	// it; iteration order of str-keyed containers is insertion order.
	var h uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	v := int64(h & uint64(hashModulus))
	if v == -1 {
		v = -2
	}
	return v
}

func hashTuple(items []Value) (int64, error) {
	var acc uint64 = 2870177450012600261
	for _, it := range items {
		h, err := Hash(it)
		if err != nil {
			return 0, err
		}
		acc += uint64(h) * 14029467366897019727
		acc = acc<<31 | acc>>33
		acc *= 11400714785074694791
	}
	v := int64(acc & uint64(hashModulus))
	if v == -1 {
		v = -2
	}
	return v, nil
}

var idCounter uintptr = 0x7f0000000000

var idTable = map[Value]uintptr{}

// identity returns a stable synthetic id for a value.
func identity(v Value) uintptr {
	if id, ok := idTable[v]; ok {
		return id
	}
	idCounter += 0x30
	idTable[v] = idCounter
	return idCounter
}

// ID returns Python's id() of a value.
func ID(v Value) uintptr {
	switch t := v.(type) {
	case *noneType:
		return 0x7f1000000010
	case *boolVal:
		if t.b {
			return 0x7f1000000020
		}
		return 0x7f1000000030
	}
	return identity(v)
}

// SortValues sorts a slice of values using Python's comparison.
func SortValues(items []Value, key func(Value) (Value, error), reverse bool) error {
	var outer error
	decorated := make([][2]Value, len(items))
	for i, it := range items {
		k := it
		if key != nil {
			var err error
			k, err = key(it)
			if err != nil {
				return err
			}
		}
		decorated[i] = [2]Value{k, it}
	}
	sort.SliceStable(decorated, func(i, j int) bool {
		if outer != nil {
			return false
		}
		lt, err := Compare(decorated[i][0], decorated[j][0], "<")
		if err != nil {
			outer = err
			return false
		}
		b, err := Truth(lt)
		if err != nil {
			outer = err
			return false
		}
		return b
	})
	if outer != nil {
		return outer
	}
	if reverse {
		for i, j := 0, len(decorated)-1; i < j; i, j = i+1, j-1 {
			decorated[i], decorated[j] = decorated[j], decorated[i]
		}
	}
	for i := range decorated {
		items[i] = decorated[i][1]
	}
	return nil
}

// Complex is a Python complex number.
type Complex struct {
	Host
	re, im float64
}

// NewComplex returns a complex value.
func NewComplex(re, im float64) *Complex { return &Complex{re: re, im: im} }
