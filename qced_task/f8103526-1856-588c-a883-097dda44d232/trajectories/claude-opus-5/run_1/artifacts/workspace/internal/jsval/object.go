package jsval

import (
	"sort"
	"strconv"
)

// Object is a JavaScript object. Its properties are enumerated the way
// JavaScript enumerates them: array index keys first, in ascending numeric
// order, then the remaining keys in insertion order.
type Object struct {
	props map[string]Value
	order []string
}

// NewObject returns an empty object.
func NewObject() *Object {
	return &Object{props: make(map[string]Value)}
}

// Len returns the number of own properties.
func (o *Object) Len() int { return len(o.order) }

// Has reports whether the object has an own property named key.
func (o *Object) Has(key string) bool {
	_, ok := o.props[key]
	return ok
}

// Get returns the value of the own property named key, or undefined.
func (o *Object) Get(key string) Value {
	if v, ok := o.props[key]; ok {
		return v
	}
	return Undefined
}

// Set stores val under key, keeping the position of an existing key.
func (o *Object) Set(key string, val Value) {
	if o.props == nil {
		o.props = make(map[string]Value)
	}
	if _, ok := o.props[key]; !ok {
		o.order = append(o.order, key)
	}
	o.props[key] = val
}

// Delete removes the property named key.
func (o *Object) Delete(key string) {
	if _, ok := o.props[key]; !ok {
		return
	}
	delete(o.props, key)
	for i, k := range o.order {
		if k == key {
			o.order = append(o.order[:i:i], o.order[i+1:]...)
			break
		}
	}
}

// Keys returns the own enumerable keys in JavaScript enumeration order.
func (o *Object) Keys() []string {
	var indexes []string
	var names []string
	for _, k := range o.order {
		if isArrayIndexKey(k) {
			indexes = append(indexes, k)
		} else {
			names = append(names, k)
		}
	}
	sort.Slice(indexes, func(i, j int) bool {
		a, _ := strconv.ParseUint(indexes[i], 10, 64)
		b, _ := strconv.ParseUint(indexes[j], 10, 64)
		return a < b
	})
	return append(indexes, names...)
}

// Values returns the property values in enumeration order.
func (o *Object) Values() []Value {
	keys := o.Keys()
	vals := make([]Value, len(keys))
	for i, k := range keys {
		vals[i] = o.props[k]
	}
	return vals
}

// Clone returns a shallow copy of the object.
func (o *Object) Clone() *Object {
	res := NewObject()
	for _, k := range o.Keys() {
		res.Set(k, o.props[k])
	}
	return res
}

// isArrayIndexKey reports whether key is a canonical array index, the keys
// JavaScript enumerates first and in numeric order.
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
	return err == nil && n < 1<<32-1
}
