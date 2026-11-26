/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// Undefined is the value of an expression that produces no result. It is
// distinct from nil, which is the JSON null value.
type Undefined struct{}

// Value is a JSONata value: Undefined, nil (null), bool, float64, string,
// *Array, *Object or *Function.
type Value = any

// Array is a JSONata array. Arrays created while evaluating a path expression
// are marked as sequences; sequences are flattened into their parent context
// unless they are explicitly kept. The remaining fields mirror the flags the
// original implementation attaches to arrays as it evaluates an expression.
type Array struct {
	Items []Value

	// Sequence marks an array as a sequence of values gathered by an
	// expression, as opposed to an array found in the input document.
	Sequence bool
	// KeepSingleton keeps a single-element sequence as an array in the result.
	KeepSingleton bool
	// TupleStream marks an array of tuples (name/value bindings) gathered
	// while evaluating a path that binds context, index or parent variables.
	TupleStream bool
	// OuterWrapper marks the sequence that wraps a top-level array input
	// document so that it is treated as a single value.
	OuterWrapper bool
	// Cons marks an array built by the array constructor [...] so that it is
	// not flattened into a surrounding sequence.
	Cons bool
	// limit is the maximum length of a sequence, or 0 for no limit. It is set
	// on the sequences that the evaluator creates, and not on the arrays that
	// come from the input document.
	limit int
}

// NewArray returns an array containing items.
func NewArray(items []Value) *Array {
	return &Array{Items: items}
}

// NewSequence returns an empty sequence.
func NewSequence() *Array {
	return &Array{Sequence: true}
}

// Len returns the number of items in the array.
func (a *Array) Len() int {
	if a == nil {
		return 0
	}
	return len(a.Items)
}

// push appends a value to the array, reporting an error if the array is a
// sequence whose maximum length would be exceeded.
func (a *Array) push(v Value) error {
	if a.limit > 0 && a.Len()+1 > a.limit {
		err := newError("D2015")
		err.set("value", float64(a.limit))
		return err
	}
	a.Items = append(a.Items, v)
	return nil
}

// Clone returns a shallow copy of the array, without any of its flags.
func (a *Array) Clone() *Array {
	items := make([]Value, len(a.Items))
	copy(items, a.Items)
	return &Array{Items: items}
}

// Object is a JSONata object. Keys are enumerated in the order that
// ECMAScript enumerates them: array index keys first in ascending numeric
// order, followed by the remaining keys in the order they were added.
type Object struct {
	keys []string
	vals map[string]Value
}

// NewObject returns an empty object.
func NewObject() *Object {
	return &Object{vals: map[string]Value{}}
}

// Len returns the number of members in the object.
func (o *Object) Len() int {
	if o == nil {
		return 0
	}
	return len(o.keys)
}

// Has reports whether the object has a member with the given key.
func (o *Object) Has(key string) bool {
	if o == nil {
		return false
	}
	_, ok := o.vals[key]
	return ok
}

// Get returns the value of a member.
func (o *Object) Get(key string) (Value, bool) {
	if o == nil {
		return nil, false
	}
	v, ok := o.vals[key]
	return v, ok
}

// Set adds or replaces a member. Replacing a member keeps its position.
func (o *Object) Set(key string, value Value) {
	if o.vals == nil {
		o.vals = map[string]Value{}
	}
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = value
}

// Delete removes a member.
func (o *Object) Delete(key string) {
	if o == nil {
		return
	}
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

// Keys returns the object's keys, array index keys first.
func (o *Object) Keys() []string {
	if o == nil {
		return nil
	}
	var indices []string
	var names []string
	for _, k := range o.keys {
		if isArrayIndex(k) {
			indices = append(indices, k)
		} else {
			names = append(names, k)
		}
	}
	sortNumeric(indices)
	return append(indices, names...)
}

// Clone returns a shallow copy of the object.
func (o *Object) Clone() *Object {
	c := NewObject()
	for _, k := range o.keys {
		c.Set(k, o.vals[k])
	}
	return c
}

// isArrayIndex reports whether key is an ECMAScript array index: a canonical
// decimal integer in the range 0 to 2^32-2.
func isArrayIndex(key string) bool {
	if len(key) == 0 || len(key) > 10 {
		return false
	}
	if len(key) > 1 && key[0] == '0' {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < '0' || key[i] > '9' {
			return false
		}
	}
	n, err := strconv.ParseUint(key, 10, 64)
	return err == nil && n <= 4294967294
}

// sortNumeric sorts an array of canonical decimal integer strings in
// ascending numeric order.
func sortNumeric(keys []string) {
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && numericLess(keys[j], keys[j-1]); j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
}

func numericLess(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

// Function is a JSONata function value: either a built-in (native) function
// or a lambda. Signature, if present, validates the arguments of every call.
type Function struct {
	// Name is the function name, used in error messages.
	Name string
	// Signature validates arguments.
	Signature *Signature
	// Implementation invokes a built-in function.
	Implementation func(focus *Focus, args []Value) (Value, error)
	// Lambda is set for functions written in JSONata.
	Lambda *Lambda
	// Params are the names of the function's parameters, which partial
	// application binds. Their number is the function's arity.
	Params []string
	// Arity is the number of arguments the function takes; it is set from the
	// function's parameters, or from the parameters of the lambda it wraps.
	Arity int
	// Token and Position record where the function was invoked, for error
	// reporting.
	Token    string
	Position int
}

// Lambda is the definition of a function written in JSONata.
type Lambda struct {
	// Arguments are the parameter names.
	Arguments []string
	// Body is the body expression (nil if Native is set).
	Body *Node
	// Native is the implementation of a built-in function that has been
	// partially applied.
	Native func(focus *Focus, args []Value) (Value, error)
	// NativeParams are the names of the parameters of a partially applied
	// built-in function, which the invocation looks up in the environment.
	NativeParams []string
	// Thunk marks a tail call, which is evaluated by a trampoline loop.
	Thunk bool
	// Input is the context the lambda closes over.
	Input Value
	// Env is the environment the lambda closes over.
	Env *Frame
}

// Focus is the context in which a built-in function is invoked: the value the
// original implementation passes as the function's `this`.
type Focus struct {
	// Env is the environment of the invocation.
	Env *Frame
	// Input is the input document of the invocation.
	Input Value
	// Options are the evaluation options.
	Options *Options
	// ev is the evaluator of the invocation, with which a function value is
	// invoked.
	ev *evaluator
}

// invoke invokes a function with the given arguments, as the original
// implementation invokes a function value that it holds: a lambda is applied
// with the environment of the invocation, and a built-in function is called
// with its arguments validated against its signature.
func (f *Focus) invoke(fn *Function, args []Value) (Value, error) {
	if fn == nil {
		return nil, newError("T1006")
	}
	if fn.Lambda != nil {
		if f.ev == nil {
			return nil, newError("T1006")
		}
		return f.ev.apply(fn, args, fn.Lambda.Input, f.Env, "", 0)
	}
	if fn.Implementation == nil {
		return nil, newError("T1006")
	}
	if fn.Signature != nil {
		validated, err := fn.Signature.validate(args, f.Input)
		if err != nil {
			return nil, err
		}
		args = validated
	}
	return fn.Implementation(f, args)
}

// isUndefined reports whether v is undefined.
func isUndefined(v Value) bool {
	_, ok := v.(Undefined)
	return ok
}

// isNumber reports whether v is a number (including infinity and NaN).
func isNumber(v Value) bool {
	_, ok := v.(float64)
	return ok
}

// isString reports whether v is a string.
func isString(v Value) bool {
	_, ok := v.(string)
	return ok
}

// isBool reports whether v is a boolean.
func isBool(v Value) bool {
	_, ok := v.(bool)
	return ok
}

// isArray reports whether v is an array (or sequence).
func isArray(v Value) bool {
	_, ok := v.(*Array)
	return ok
}

// isObject reports whether v is a JSON object, excluding arrays and
// functions. This mirrors the JavaScript test
// `arg !== null && typeof arg === 'object' && !isFunction(arg)`.
func isObject(v Value) bool {
	_, ok := v.(*Object)
	return ok
}

// isFunction reports whether v is a function value.
func isFunction(v Value) bool {
	_, ok := v.(*Function)
	return ok
}

// isNumeric reports whether v is a number. It reports an error if the number
// is not finite; the original throws error D1001 for such values.
func isNumeric(v Value) (bool, error) {
	if n, ok := v.(float64); ok {
		if math.IsNaN(n) {
			return false, nil
		}
		if math.IsInf(n, 0) {
			err := newError("D1001")
			err.set("value", n)
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// isSequence reports whether v is a sequence.
func isSequence(v Value) bool {
	a, ok := v.(*Array)
	return ok && a.Sequence
}

// isArrayOfStrings reports whether v is an array in which every item is a
// string.
func isArrayOfStrings(v Value) bool {
	a, ok := v.(*Array)
	if !ok {
		return false
	}
	for _, item := range a.Items {
		if !isString(item) {
			return false
		}
	}
	return true
}

// isArrayOfNumbers reports whether v is an array in which every item is a
// finite number.
func isArrayOfNumbers(v Value) bool {
	a, ok := v.(*Array)
	if !ok {
		return false
	}
	for _, item := range a.Items {
		ok, err := isNumeric(item)
		if err != nil {
			return false
		}
		if !ok {
			return false
		}
	}
	return true
}

// keys returns the keys of an object, or of an array (its index strings). It
// mirrors Object.keys, which returns the keys of any object, arrays included.
func keys(v Value) []string {
	switch t := v.(type) {
	case *Object:
		return t.Keys()
	case *Array:
		indices := make([]string, len(t.Items))
		for i := range t.Items {
			indices[i] = strconv.Itoa(i)
		}
		return indices
	}
	return nil
}

// stringToArray converts a string to an array of its characters. The original
// iterates by code point, so astral plane characters are kept whole.
func stringToArray(s string) []string {
	var out []string
	for _, r := range s {
		out = append(out, string(r))
	}
	return out
}

// isDeepEqual compares two values for deep equality, following the original
// implementation, which compares arrays and objects structurally and values
// with the JavaScript === operator.
func isDeepEqual(lhs, rhs Value) bool {
	if lhs == rhs {
		return true
	}
	switch l := lhs.(type) {
	case *Object:
		r, ok := rhs.(*Object)
		if !ok {
			return false
		}
		lk, rk := l.Keys(), r.Keys()
		if len(lk) != len(rk) {
			return false
		}
		// the keys must be the same set, in any order
		sort.Strings(lk)
		sort.Strings(rk)
		for i := range lk {
			if lk[i] != rk[i] {
				return false
			}
		}
		for _, k := range lk {
			if !isDeepEqual(l.vals[k], r.vals[k]) {
				return false
			}
		}
		return true
	case *Array:
		r, ok := rhs.(*Array)
		if !ok {
			return false
		}
		if len(l.Items) != len(r.Items) {
			return false
		}
		for i := range l.Items {
			if !isDeepEqual(l.Items[i], r.Items[i]) {
				return false
			}
		}
		return true
	case float64:
		// NaN !== NaN in JavaScript
		if r, ok := rhs.(float64); ok {
			return l == r || (math.IsNaN(l) && math.IsNaN(r))
		}
		return false
	}
	return false
}

// compareValues compares two values of the same type (string or number) as the
// comparison operators do.
func compareValues(a, b Value) (int, bool) {
	switch x := a.(type) {
	case float64:
		if y, ok := b.(float64); ok {
			switch {
			case x < y:
				return -1, true
			case x > y:
				return 1, true
			default:
				return 0, true
			}
		}
	case string:
		if y, ok := b.(string); ok {
			return strings.Compare(x, y), true
		}
	}
	return 0, false
}
