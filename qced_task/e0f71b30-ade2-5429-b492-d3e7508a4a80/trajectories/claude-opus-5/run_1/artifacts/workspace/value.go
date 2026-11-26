// Package jsonata implements the JSONata query and transformation language.
//
// The JSON values handled by the language are represented as follows:
//
//	undefined  Go nil
//	null       the value Null
//	boolean    bool
//	number     float64
//	string     string
//	array      *Array
//	object     *Object
//	function   a value implementing Callable
//
// Objects preserve the order in which their keys were created and arrays
// carry the flags that the language uses internally to distinguish
// sequences from constructed arrays, so that results print exactly as the
// reference implementation prints them.
package jsonata

import (
	"math"
	"sort"
	"strconv"
)

// nullValue is the type of Null, the JSON null value. It is distinct from a
// nil interface, which stands for the absence of a value (undefined).
type nullValue struct{}

// Null is the JSON null value.
var Null = nullValue{}

// Object is a JSON object: a map that remembers the order of its keys.
type Object struct {
	keys   []string
	values map[string]any
}

// NewObject returns an empty object.
func NewObject() *Object {
	return &Object{values: map[string]any{}}
}

// Get returns the value stored under key.
func (o *Object) Get(key string) (any, bool) {
	v, ok := o.values[key]
	return v, ok
}

// Lookup returns the value stored under key, or nil if there is none.
func (o *Object) Lookup(key string) any {
	return o.values[key]
}

// Has reports whether the object has a value under key.
func (o *Object) Has(key string) bool {
	_, ok := o.values[key]
	return ok
}

// Set stores value under key. A key that is already present keeps its
// position in the key order.
func (o *Object) Set(key string, value any) {
	if o.values == nil {
		o.values = map[string]any{}
	}
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

// Delete removes key from the object.
func (o *Object) Delete(key string) {
	if _, ok := o.values[key]; !ok {
		return
	}
	delete(o.values, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i:i], o.keys[i+1:]...)
			break
		}
	}
}

// Len returns the number of keys in the object.
func (o *Object) Len() int { return len(o.keys) }

// Keys returns the object's keys in JavaScript property order: keys that are
// canonical array indices come first, in ascending numeric order, followed by
// the remaining keys in creation order.
func (o *Object) Keys() []string {
	var indices []string
	var names []string
	for _, k := range o.keys {
		if isArrayIndexKey(k) {
			indices = append(indices, k)
		} else {
			names = append(names, k)
		}
	}
	if len(indices) == 0 {
		return names
	}
	sort.Slice(indices, func(i, j int) bool {
		a, _ := strconv.ParseUint(indices[i], 10, 64)
		b, _ := strconv.ParseUint(indices[j], 10, 64)
		return a < b
	})
	return append(indices, names...)
}

// isArrayIndexKey reports whether key is a canonical array index, which
// JavaScript enumerates before the other keys of an object.
func isArrayIndexKey(key string) bool {
	if key == "" || len(key) > 10 {
		return false
	}
	if key == "0" {
		return true
	}
	if key[0] < '1' || key[0] > '9' {
		return false
	}
	for i := 1; i < len(key); i++ {
		if key[i] < '0' || key[i] > '9' {
			return false
		}
	}
	n, err := strconv.ParseUint(key, 10, 64)
	return err == nil && n < math.MaxUint32
}

// Array is a JSON array. The flags record how the array came about; they
// mirror the properties that the reference implementation attaches to its
// arrays.
type Array struct {
	Items []any

	sequence      bool // created by the evaluator as a sequence
	keepSingleton bool // a singleton sequence that must stay an array
	cons          bool // built by an array constructor
	tupleStream   bool // the items are tuples of a tuple stream
	outerWrapper  bool // wraps an array input document
}

// NewArray returns an array holding the given items.
func NewArray(items ...any) *Array {
	return &Array{Items: items}
}

// Len returns the number of items in the array.
func (a *Array) Len() int { return len(a.Items) }

// Get returns the item at index i, or nil if i is out of range.
func (a *Array) Get(i int) any {
	if i < 0 || i >= len(a.Items) {
		return nil
	}
	return a.Items[i]
}

// Append adds items to the end of the array.
func (a *Array) Append(items ...any) {
	a.Items = append(a.Items, items...)
}

// Callable is implemented by the values of the language that can be invoked:
// lambdas defined in an expression and functions implemented in Go.
type Callable interface {
	// Arity reports the number of arguments the function declares.
	Arity() int
}

// isFunction reports whether v is a function value.
func isFunction(v any) bool {
	_, ok := v.(Callable)
	return ok
}

// isNumeric reports whether v is a number. Infinite values are rejected with
// error D1001, as they cannot be represented in JSON.
func isNumeric(v any) (bool, error) {
	n, ok := v.(float64)
	if !ok {
		return false, nil
	}
	if math.IsNaN(n) {
		return false, nil
	}
	if math.IsInf(n, 0) {
		return false, newError("D1001").withValue(n)
	}
	return true, nil
}

// isArrayOfStrings reports whether v is an array whose items are all strings.
func isArrayOfStrings(v any) bool {
	arr, ok := v.(*Array)
	if !ok {
		return false
	}
	for _, item := range arr.Items {
		if _, ok := item.(string); !ok {
			return false
		}
	}
	return true
}

// isArrayOfNumbers reports whether v is an array whose items are all numbers.
func isArrayOfNumbers(v any) (bool, error) {
	arr, ok := v.(*Array)
	if !ok {
		return false, nil
	}
	for _, item := range arr.Items {
		num, err := isNumeric(item)
		if err != nil {
			return false, err
		}
		if !num {
			return false, nil
		}
	}
	return true, nil
}

// deepEqual compares two values for equality, as the = operator does.
func deepEqual(lhs, rhs any) bool {
	switch l := lhs.(type) {
	case nil:
		return rhs == nil
	case nullValue:
		_, ok := rhs.(nullValue)
		return ok
	case bool:
		r, ok := rhs.(bool)
		return ok && l == r
	case float64:
		r, ok := rhs.(float64)
		return ok && l == r
	case string:
		r, ok := rhs.(string)
		return ok && l == r
	case *Array:
		r, ok := rhs.(*Array)
		if !ok || len(l.Items) != len(r.Items) {
			return false
		}
		for i := range l.Items {
			if !deepEqual(l.Items[i], r.Items[i]) {
				return false
			}
		}
		return true
	case *Object:
		r, ok := rhs.(*Object)
		if !ok || l.Len() != r.Len() {
			return false
		}
		for _, key := range l.keys {
			rv, ok := r.Get(key)
			if !ok {
				return false
			}
			lv, _ := l.Get(key)
			if !deepEqual(lv, rv) {
				return false
			}
		}
		return true
	default:
		// Functions, like any other reference value, are equal only to
		// themselves.
		return lhs == rhs
	}
}

// arity reports the number of arguments a function value declares.
func arity(v any) int {
	if c, ok := v.(Callable); ok {
		return c.Arity()
	}
	return 0
}
