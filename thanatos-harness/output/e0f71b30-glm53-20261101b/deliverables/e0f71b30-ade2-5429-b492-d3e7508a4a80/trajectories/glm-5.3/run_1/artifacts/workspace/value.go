// Package jsonata is a Go implementation of the JSONata query and
// transformation language (https://jsonata.org).
//
// The package mirrors the behaviour of the language's reference
// implementation: expressions are compiled into a syntax tree which can be
// inspected with Expression.AST, and evaluated against an input document with
// optional variable bindings.  Errors are reported as *Error values carrying a
// machine readable code together with the position, token and value that
// identify the offending part of the expression.
package jsonata

import (
	"math"
	"sort"
)

// Value is any JSONata value.  The dynamic value space is:
//
//	nil         the undefined value
//	Null        the JSON null value
//	bool        a boolean
//	float64     a number
//	string      a string
//	*Object     an object (or an internal tuple)
//	*Sequence   an array or sequence
//	*Func       a built-in function
//	*Lambda     a lambda (user defined) function
type Value interface{}

// Null is the JSON null value.  It is a distinct type so that null can be
// distinguished from the undefined value (represented by nil).
type Null struct{}

// Object is a JSON object.  Keys are stored in insertion order and reported in
// JavaScript property enumeration order: keys that are canonical array indices
// (ascending) are enumerated first, followed by the remaining keys in the order
// they were added.
type Object struct {
	keys   []string
	values map[string]Value
}

// NewObject returns an empty object.
func NewObject() *Object {
	return &Object{values: make(map[string]Value, 8)}
}

// Get returns the value stored under key, and whether it exists.
func (o *Object) Get(key string) (Value, bool) {
	v, ok := o.values[key]
	return v, ok
}

// Set stores value under key, adding the key at the end of the key order if it
// is not already present.
func (o *Object) Set(key string, value Value) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

// Has reports whether the object contains key.
func (o *Object) Has(key string) bool {
	_, ok := o.values[key]
	return ok
}

// Delete removes key from the object.
func (o *Object) Delete(key string) {
	if _, ok := o.values[key]; !ok {
		return
	}
	delete(o.values, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			break
		}
	}
}

// Keys returns the object's keys in JavaScript property enumeration order.
func (o *Object) Keys() []string {
	var ints []string
	var rest []string
	for _, k := range o.keys {
		if isArrayIndex(k) {
			ints = append(ints, k)
		} else {
			rest = append(rest, k)
		}
	}
	if ints == nil {
		return rest
	}
	sort.Slice(ints, func(i, j int) bool {
		a, _ := parseIndex(ints[i])
		b, _ := parseIndex(ints[j])
		return a < b
	})
	return append(ints, rest...)
}

// Len returns the number of keys in the object.
func (o *Object) Len() int {
	return len(o.keys)
}

// Clone returns a shallow copy of the object.
func (o *Object) Clone() *Object {
	c := NewObject()
	for _, k := range o.keys {
		c.Set(k, o.values[k])
	}
	return c
}

// isArrayIndex reports whether key is a canonical array index as defined by
// JavaScript: an integer in the range 0 to 2^32-2 written in its canonical
// decimal form.
func isArrayIndex(key string) bool {
	_, ok := parseIndex(key)
	return ok
}

// parseIndex parses a canonical array index.
func parseIndex(key string) (uint32, bool) {
	if key == "" || len(key) > 10 {
		return 0, false
	}
	var n uint64
	for i := 0; i < len(key); i++ {
		c := key[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + uint64(c-'0')
		if n >= 1<<32 {
			return 0, false
		}
	}
	if len(key) > 1 && key[0] == '0' {
		return 0, false
	}
	if n >= 1<<32-1 {
		return 0, false
	}
	return uint32(n), true
}

// Sequence is an array.  JSONata marks the arrays it creates as *sequences*
// and decorates them with a handful of internal flags; a plain array (from the
// input document or an array constructor) has none of these flags set.
type Sequence struct {
	Items []Value

	// Sequence is true for arrays created by createSequence.
	Sequence bool
	// Cons marks an array that was explicitly constructed in the expression.
	Cons bool
	// OuterWrapper marks the singleton sequence that wraps an input array.
	OuterWrapper bool
	// TupleStream is true for sequences of tuples produced by tuple steps.
	TupleStream bool
	// KeepSingleton prevents a singleton sequence from being collapsed.
	KeepSingleton bool
}

// NewSequence returns an empty sequence.
func NewSequence() *Sequence {
	return &Sequence{Sequence: true}
}

// Seq returns a sequence holding the single value.
func Seq(v Value) *Sequence {
	s := &Sequence{Sequence: true, Items: []Value{v}}
	return s
}

// Len returns the number of items in the sequence.
func (s *Sequence) Len() int {
	return len(s.Items)
}

// At returns the item at index i, or nil if i is out of range.
func (s *Sequence) At(i int) Value {
	if i < 0 || i >= len(s.Items) {
		return nil
	}
	return s.Items[i]
}

// Push appends items to the sequence.
func (s *Sequence) Push(items ...Value) {
	s.Items = append(s.Items, items...)
}

// IsArray reports whether v is an array or a sequence.
func IsArray(v Value) bool {
	_, ok := v.(*Sequence)
	return ok
}

// AsArray returns v as a sequence.  It reports false if v is not an array.
func AsArray(v Value) (*Sequence, bool) {
	s, ok := v.(*Sequence)
	return s, ok
}

// IsSequence reports whether v is an array marked as a sequence.
func IsSequence(v Value) bool {
	s, ok := v.(*Sequence)
	return ok && s.Sequence
}

// IsNull reports whether v is the JSON null value.
func IsNull(v Value) bool {
	_, ok := v.(Null)
	return ok
}

// ToFloat returns v as a number.  It reports false if v is not a number.
func ToFloat(v Value) (float64, bool) {
	f, ok := v.(float64)
	return f, ok
}

// jsTypeOf returns the JavaScript typeof string for v.
func jsTypeOf(v Value) string {
	switch v.(type) {
	case nil:
		return "undefined"
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case Null:
		return "object"
	case *Object, *Sequence, *Func, *Lambda:
		return "object"
	}
	return "undefined"
}

// getSymbol returns the single character type symbol used by function
// signatures for v.
func getSymbol(value Value) byte {
	switch value.(type) {
	case nil:
		return 'm'
	case string:
		return 's'
	case float64:
		return 'n'
	case bool:
		return 'b'
	case *Func:
		return 'f'
	case *Lambda:
		return 'f'
	case *Object:
		return 'o'
	case *Sequence:
		return 'a'
	case Null:
		return 'l'
	}
	return 'm'
}

// isNumeric reports whether v is a finite number.  Following the reference
// implementation, an infinite number is a JSONata error rather than a false
// result.
func isNumeric(v Value) (bool, *Error) {
	f, ok := v.(float64)
	if !ok {
		return false, nil
	}
	if math.IsNaN(f) {
		return false, nil
	}
	if math.IsInf(f, 0) {
		return false, newError("D1001").withValue(v)
	}
	return true, nil
}

// isArrayOfStrings reports whether arg is an array in which every item is a
// string.
func isArrayOfStrings(arg Value) bool {
	s, ok := arg.(*Sequence)
	if !ok {
		return false
	}
	for _, item := range s.Items {
		if _, ok := item.(string); !ok {
			return false
		}
	}
	return true
}

// isArrayOfNumbers reports whether arg is an array in which every item is a
// finite number.
func isArrayOfNumbers(arg Value) bool {
	s, ok := arg.(*Sequence)
	if !ok {
		return false
	}
	for _, item := range s.Items {
		ok, err := isNumeric(item)
		if err != nil || !ok {
			return false
		}
	}
	return true
}

// isDeepEqual compares two values using the semantics of the reference
// implementation's isDeepEqual.
func isDeepEqual(lhs, rhs Value) bool {
	if lhs == rhs {
		// identical values (including NaN, which is not equal to itself, and
		// identical object references)
		if f, ok := lhs.(float64); ok {
			if math.IsNaN(f) {
				return false
			}
		}
		return true
	}
	switch l := lhs.(type) {
	case *Sequence:
		r, ok := rhs.(*Sequence)
		if !ok {
			return false
		}
		if l.Len() != r.Len() {
			return false
		}
		for i := range l.Items {
			if !isDeepEqual(l.Items[i], r.Items[i]) {
				return false
			}
		}
		return true
	case *Object:
		r, ok := rhs.(*Object)
		if !ok {
			return false
		}
		if l.Len() != r.Len() {
			return false
		}
		lkeys := append([]string(nil), l.keys...)
		rkeys := append([]string(nil), r.keys...)
		sort.Strings(lkeys)
		sort.Strings(rkeys)
		for i := range lkeys {
			if lkeys[i] != rkeys[i] {
				return false
			}
		}
		for _, k := range lkeys {
			lv, _ := l.Get(k)
			rv, _ := r.Get(k)
			if !isDeepEqual(lv, rv) {
				return false
			}
		}
		return true
	}
	return false
}
