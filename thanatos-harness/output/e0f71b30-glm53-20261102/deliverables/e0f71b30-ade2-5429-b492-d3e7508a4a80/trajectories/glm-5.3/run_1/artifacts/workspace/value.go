package jsonata

import (
	"strings"
)

// Kind identifies the JSON/JSONata type of a Value. The kinds mirror the
// JavaScript types that the language operates on, including the two kinds of
// function value and the (rare) undefined value.
type Kind uint8

const (
	KindUndefined Kind = iota
	KindNull
	KindBool
	KindNumber
	KindString
	KindRegex
	KindArray
	KindObject
	KindFunc
)

// Value is a JSONata value. Undefined, null, booleans, numbers and strings
// are held by value; arrays, objects and functions are shared references, as
// they are in JavaScript.
type Value struct {
	Kind Kind
	B    bool
	N    float64
	S    string
	R    *Regex
	A    *Array
	O    *Object
	F    *Func
}

// Undefined is the undefined value.
func Undefined() Value { return Value{} }

// Null returns the null value.
func Null() Value { return Value{Kind: KindNull} }

// Bool returns a boolean value.
func Bool(b bool) Value { return Value{Kind: KindBool, B: b} }

// Num returns a number value.
func Num(n float64) Value { return Value{Kind: KindNumber, N: n} }

// Str returns a string value.
func Str(s string) Value { return Value{Kind: KindString, S: s} }

// Arr returns an array value.
func Arr(a *Array) Value { return Value{Kind: KindArray, A: a} }

// Obj returns an object value.
func Obj(o *Object) Value { return Value{Kind: KindObject, O: o} }

// FuncVal returns a function value.
func FuncVal(f *Func) Value { return Value{Kind: KindFunc, F: f} }

// RegexVal returns the value of a regular expression literal. Like a RegExp
// in JavaScript, such a value is a function to the type system.
func RegexVal(r *Regex) Value { return Value{Kind: KindRegex, R: r} }

// IsUndefined reports whether the value is undefined.
func (v Value) IsUndefined() bool { return v.Kind == KindUndefined }

// IsNull reports whether the value is null.
func (v Value) IsNull() bool { return v.Kind == KindNull }

// IsArray reports whether the value is an array or sequence.
func (v Value) IsArray() bool { return v.Kind == KindArray }

// IsObject reports whether the value is a plain object.
func (v Value) IsObject() bool { return v.Kind == KindObject }

// IsString reports whether the value is a string.
func (v Value) IsString() bool { return v.Kind == KindString }

// IsNumber reports whether the value is a number, following JavaScript's
// typeof: NaN and Infinity are numbers too.
func (v Value) IsNumber() bool { return v.Kind == KindNumber }

// IsBool reports whether the value is a boolean.
func (v Value) IsBool() bool { return v.Kind == KindBool }

// IsFunction reports whether the value can be invoked. In JavaScript a
// regular expression is a function object, and JSONata treats it as such.
func (v Value) IsFunction() bool { return v.Kind == KindFunc || v.Kind == KindRegex }

// Array returns the value as an array, or nil when it is not one.
func (v Value) Array() *Array {
	if v.Kind != KindArray {
		return nil
	}
	return v.A
}

// Object returns the value as an object, or nil when it is not one.
func (v Value) Object() *Object {
	if v.Kind != KindObject {
		return nil
	}
	return v.O
}

// String renders the value as JSON, the way the command prints a result.
// Undefined, which is not representable in JSON, renders as the empty string.
func (v Value) String() string {
	s, ok, err := Stringify(v)
	if err != nil || !ok {
		return ""
	}
	return s
}

// StringValue returns the value as a string, or the empty string when it is
// not one.
func (v Value) StringValue() string {
	if v.Kind != KindString {
		return ""
	}
	return v.S
}

// NumberValue returns the value as a number, or zero when it is not one.
func (v Value) NumberValue() float64 {
	if v.Kind != KindNumber {
		return 0
	}
	return v.N
}

// BooleanValue returns the value as a boolean, or false when it is not one.
func (v Value) BooleanValue() bool {
	if v.Kind != KindBool {
		return false
	}
	return v.B
}

// TypeOf returns the JavaScript typeof string for the value.
func (v Value) TypeOf() string {
	switch v.Kind {
	case KindUndefined:
		return "undefined"
	case KindBool:
		return "boolean"
	case KindNumber:
		return "number"
	case KindString:
		return "string"
	case KindFunc, KindRegex:
		return "function"
	default:
		return "object"
	}
}

// Array is a JSONata array. A sequence is an array with Sequence set; the
// remaining flags correspond to the non-enumerable properties that the
// reference implementation attaches to arrays while it evaluates an
// expression.
type Array struct {
	Items         []Value
	Sequence      bool
	Cons          bool // the array was constructed by [ ... ]
	OuterWrapper  bool // wraps the input document
	TupleStream   bool // the items are tuple bindings
	KeepSingleton bool
	Limit         float64 // 0 means no limit on the sequence length
}

// Push appends an item, enforcing the maximum sequence length that the
// expression was compiled with, if any.
func (a *Array) Push(items ...Value) error {
	if a.Limit > 0 && float64(len(a.Items)+len(items)) > a.Limit {
		return &Error{Code: "D2015", Value: Num(a.Limit)}
	}
	a.Items = append(a.Items, items...)
	return nil
}

// Get returns the item at the given index, or the undefined value.
func (a *Array) Get(i int) Value {
	if i < 0 || i >= len(a.Items) {
		return Undefined()
	}
	return a.Items[i]
}

// NewArray returns a plain (non-sequence) array holding the items.
func NewArray(items ...Value) *Array {
	return &Array{Items: items}
}

// NewSequence returns an empty sequence.
func NewSequence() *Array {
	return &Array{Sequence: true}
}

// Object is a JSONata object. Properties keep their insertion order, and are
// enumerated the way JavaScript enumerates them: array index properties in
// ascending order first, then everything else in insertion order.
type Object struct {
	keys []string
	vals map[string]Value
}

// NewObject returns an empty object.
func NewObject() *Object {
	return &Object{vals: make(map[string]Value)}
}

// Len returns the number of properties.
func (o *Object) Len() int { return len(o.keys) }

// Has reports whether the object has the property.
func (o *Object) Has(key string) bool {
	_, ok := o.vals[key]
	return ok
}

// Get returns the property value, or the undefined value.
func (o *Object) Get(key string) Value {
	v, ok := o.vals[key]
	if !ok {
		return Undefined()
	}
	return v
}

// Set adds or replaces a property. Replacing keeps the position that the
// property was first inserted at, as JavaScript does.
func (o *Object) Set(key string, v Value) {
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	if o.vals == nil {
		o.vals = make(map[string]Value)
	}
	o.vals[key] = v
}

// Delete removes a property, if present.
func (o *Object) Delete(key string) {
	if _, ok := o.vals[key]; !ok {
		return
	}
	delete(o.vals, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			break
		}
	}
}

// Keys returns the property names in JavaScript enumeration order.
func (o *Object) Keys() []string {
	var indices []string
	var rest []string
	for _, k := range o.keys {
		if isArrayIndex(k) {
			indices = append(indices, k)
		} else {
			rest = append(rest, k)
		}
	}
	sortNumericStrings(indices)
	return append(indices, rest...)
}

// isArrayIndex reports whether a property name is an array index, that is, a
// canonical numeric string in the range 0 to 2^32-2.
func isArrayIndex(s string) bool {
	if len(s) == 0 || len(s) > 10 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	if s[0] == '0' {
		return len(s) == 1
	}
	if len(s) == 10 && strings.Compare(s, "4294967294") > 0 {
		return false
	}
	return true
}

// sortNumericStrings sorts an array of canonical decimal strings in place.
func sortNumericStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && compareNumeric(s[j-1], s[j]) > 0; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

// compareNumeric compares two canonical decimal strings numerically.
func compareNumeric(a, b string) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

// isSequence reports whether the value is a sequence (a marked array).
func isSequence(v Value) bool {
	return v.Kind == KindArray && v.A != nil && v.A.Sequence
}

// isFunction reports whether the value is a function of any kind.
func isFunction(v Value) bool {
	return v.Kind == KindFunc || v.Kind == KindRegex
}

// isLambda reports whether the value is a lambda function value.
func isLambda(v Value) bool {
	return v.Kind == KindFunc && v.F != nil && v.F.Lambda != nil
}

// getFunctionArity returns the number of arguments that the function expects.
func getFunctionArity(v Value) int {
	switch v.Kind {
	case KindRegex:
		// The matcher closure produced by a regex literal takes two arguments.
		return 2
	case KindFunc:
		f := v.F
		if f.Closure {
			return f.Arity
		}
		if f.Lambda != nil {
			return len(f.Lambda.Params)
		}
		if f.Native != nil {
			return f.Native.Arity
		}
	}
	return 0
}

// isDeepEqual compares two values the way the reference implementation does.
// Arrays and objects are compared by their own property names, which for an
// array are its indices, its length and the flags that the evaluator attaches
// to it (this is how a sequence is never equal to a plain array).
func isDeepEqual(lhs, rhs Value) bool {
	if lhs.Kind != rhs.Kind {
		return false
	}
	switch lhs.Kind {
	case KindUndefined, KindNull:
		return true
	case KindBool:
		return lhs.B == rhs.B
	case KindNumber:
		return lhs.N == rhs.N
	case KindString:
		return lhs.S == rhs.S
	case KindArray, KindObject:
		lk := ownProps(lhs)
		rk := ownProps(rhs)
		if len(lk) != len(rk) {
			return false
		}
		sortStrings(lk)
		sortStrings(rk)
		for i := range lk {
			if lk[i] != rk[i] {
				return false
			}
		}
		for _, k := range lk {
			if !isDeepEqual(ownGet(lhs, k), ownGet(rhs, k)) {
				return false
			}
		}
		return true
	}
	// Function values compare by reference in JavaScript.
	if lhs.F != nil || rhs.F != nil {
		return lhs.F == rhs.F
	}
	if lhs.R != nil || rhs.R != nil {
		return lhs.R == rhs.R
	}
	return lhs == rhs
}

// ownProps returns the own property names of an array or object value, as
// Object.getOwnPropertyNames does in JavaScript.
func ownProps(v Value) []string {
	switch v.Kind {
	case KindArray:
		a := v.A
		props := make([]string, 0, len(a.Items)+6)
		for i := range a.Items {
			props = append(props, itoa(i))
		}
		props = append(props, "length")
		if a.Sequence {
			props = append(props, "sequence")
		}
		if a.Cons {
			props = append(props, "cons")
		}
		if a.OuterWrapper {
			props = append(props, "outerWrapper")
		}
		if a.TupleStream {
			props = append(props, "tupleStream")
		}
		if a.KeepSingleton {
			props = append(props, "keepSingleton")
		}
		return props
	case KindObject:
		return append([]string(nil), v.O.keys...)
	}
	return nil
}

// ownGet returns the value of an own property of an array or object value.
func ownGet(v Value, key string) Value {
	switch v.Kind {
	case KindArray:
		a := v.A
		if key == "length" {
			return Num(float64(len(a.Items)))
		}
		if idx, ok := atoi(key); ok && idx >= 0 && idx < len(a.Items) {
			return a.Items[idx]
		}
		switch key {
		case "sequence":
			if a.Sequence {
				return Bool(true)
			}
		case "cons":
			if a.Cons {
				return Bool(true)
			}
		case "outerWrapper":
			if a.OuterWrapper {
				return Bool(true)
			}
		case "tupleStream":
			if a.TupleStream {
				return Bool(true)
			}
		case "keepSingleton":
			if a.KeepSingleton {
				return Bool(true)
			}
		}
		return Undefined()
	case KindObject:
		return v.O.Get(key)
	}
	return Undefined()
}

// sortStrings sorts a slice of strings in place using UTF-16 code unit order,
// which is what JavaScript's default sort does for strings.
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && compareJS(s[j-1], s[j]) > 0; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

// compareJS compares two strings by UTF-16 code units, as JavaScript does.
func compareJS(a, b string) int {
	au, bu := toUnits(a), toUnits(b)
	for i := 0; i < len(au) && i < len(bu); i++ {
		if au[i] != bu[i] {
			if au[i] < bu[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(au) < len(bu):
		return -1
	case len(au) > len(bu):
		return 1
	}
	return 0
}
