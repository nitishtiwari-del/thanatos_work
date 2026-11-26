// Package jsval provides a JavaScript-shaped JSON value model: objects preserve
// insertion order, numbers follow ECMAScript formatting, strings may hold lone
// UTF-16 surrogates (stored as WTF-8), and JSON parsing reproduces V8's messages.
package jsval

import (
	"fmt"
	"sort"
)

// Value is one of: nil (JSON null), bool, float64, string, *Obj, *Arr.
// Integer Go types are converted with V.
type Value = any

// Entry is one key/value pair of an object.
type Entry struct {
	Key string
	Val Value
}

// Obj is a JSON object that preserves insertion order, like a JavaScript object.
// Assigning to an existing key keeps its position, matching JavaScript assignment.
type Obj struct {
	entries []Entry
	index   map[string]int
}

// NewObj returns an empty ordered object.
func NewObj() *Obj { return &Obj{index: map[string]int{}} }

// Set stores key, replacing the value in place when the key already exists.
func (o *Obj) Set(key string, val Value) *Obj {
	if o.index == nil {
		o.index = map[string]int{}
	}
	if i, ok := o.index[key]; ok {
		o.entries[i].Val = val
		return o
	}
	o.index[key] = len(o.entries)
	o.entries = append(o.entries, Entry{key, val})
	return o
}

// SetObj merges every entry of other into o, keeping positions of existing keys.
func (o *Obj) SetObj(other *Obj) *Obj {
	if other == nil {
		return o
	}
	for _, e := range other.entries {
		o.Set(e.Key, e.Val)
	}
	return o
}

// Get returns the value stored under key.
func (o *Obj) Get(key string) (Value, bool) {
	if o == nil || o.index == nil {
		return nil, false
	}
	i, ok := o.index[key]
	if !ok {
		return nil, false
	}
	return o.entries[i].Val, true
}

// MustGet returns the value for key, or nil when absent.
func (o *Obj) MustGet(key string) Value {
	if v, ok := o.Get(key); ok {
		return v
	}
	return nil
}

// GetString returns the value as a string when it is one.
func (o *Obj) GetString(key string) (string, bool) {
	v, ok := o.Get(key)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// GetNumber returns the value as a float64 when it is a number.
func (o *Obj) GetBool(key string) (bool, bool) {
	v, ok := o.Get(key)
	if !ok {
		return false, false
	}
	b, isBool := v.(bool)
	return b, isBool
}

func (o *Obj) GetNumber(key string) (float64, bool) {
	v, ok := o.Get(key)
	if !ok {
		return 0, false
	}
	n, ok := v.(float64)
	return n, ok
}

// Has reports whether the object contains the key.
func (o *Obj) Has(key string) bool {
	if o == nil || o.index == nil {
		return false
	}
	_, ok := o.index[key]
	return ok
}

// Delete removes the key, keeping the order of the remaining entries.
func (o *Obj) Delete(key string) {
	if o == nil || o.index == nil {
		return
	}
	i, ok := o.index[key]
	if !ok {
		return
	}
	o.entries = append(o.entries[:i], o.entries[i+1:]...)
	delete(o.index, key)
	for j := i; j < len(o.entries); j++ {
		o.index[o.entries[j].Key] = j
	}
}

// Len returns the number of entries.
func (o *Obj) Len() int {
	if o == nil {
		return 0
	}
	return len(o.entries)
}

// Keys returns the keys in the order JavaScript enumerates them: array-index
// keys ascending first, then the rest in insertion order.
func (o *Obj) Keys() []string {
	if o == nil {
		return nil
	}
	keys := make([]string, 0, len(o.entries))
	for _, e := range o.jsEntries() {
		keys = append(keys, e.Key)
	}
	return keys
}

// Entries returns the entries in the order JavaScript enumerates them:
// array-index keys ascending first, then the rest in insertion order.
func (o *Obj) Entries() []Entry {
	if o == nil {
		return nil
	}
	return o.jsEntries()
}

// jsEntries orders the entries the way JavaScript's own property keys come:
// canonical array indexes in ascending numeric order, then every other key in
// insertion order.
func (o *Obj) jsEntries() []Entry {
	hasIndex := false
	for _, e := range o.entries {
		if arrayIndex(e.Key) >= 0 {
			hasIndex = true
			break
		}
	}
	if !hasIndex {
		return o.entries
	}
	ordered := make([]Entry, 0, len(o.entries))
	indexes := map[int]Entry{}
	for _, e := range o.entries {
		if i := arrayIndex(e.Key); i >= 0 {
			indexes[i] = e
		} else {
			ordered = append(ordered, e)
		}
	}
	keys := make([]int, 0, len(indexes))
	for i := range indexes {
		keys = append(keys, i)
	}
	sort.Ints(keys)
	out := make([]Entry, 0, len(o.entries))
	for _, i := range keys {
		out = append(out, indexes[i])
	}
	return append(out, ordered...)
}

// arrayIndex reports a key that JavaScript treats as an array index: the
// canonical decimal spelling of an integer from 0 up to 2^32-2, so "0" and
// "200" count, while "01", "-1" and "1e3" do not.
func arrayIndex(key string) int {
	if key == "" || len(key) > 10 {
		return -1
	}
	value := 0
	for i := 0; i < len(key); i++ {
		if key[i] < '0' || key[i] > '9' {
			return -1
		}
		value = value*10 + int(key[i]-'0')
	}
	if key[0] == '0' && len(key) > 1 {
		return -1
	}
	if value > 4294967294 {
		return -1
	}
	return value
}

// Clone returns a shallow copy of the object.
func (o *Obj) Clone() *Obj {
	out := NewObj()
	if o == nil {
		return out
	}
	for _, e := range o.entries {
		out.Set(e.Key, e.Val)
	}
	return out
}

// Arr is a JSON array.
type Arr struct{ Items []Value }

// NewArr returns an array holding items.
func NewArr(items ...Value) *Arr { return &Arr{Items: items} }

// NewArrOf returns an array from a slice of values.
func NewArrOf(items []Value) *Arr { return &Arr{Items: items} }

// Len returns the number of items.
func (a *Arr) Len() int {
	if a == nil {
		return 0
	}
	return len(a.Items)
}

// Append adds values to the array.
func (a *Arr) Append(vals ...Value) *Arr {
	a.Items = append(a.Items, vals...)
	return a
}

// Get returns the item at index i, or nil when out of range.
func (a *Arr) Get(i int) Value {
	if a == nil || i < 0 || i >= len(a.Items) {
		return nil
	}
	return a.Items[i]
}

// V converts common Go values to the Value model.
func V(x any) Value {
	switch v := x.(type) {
	case nil:
		return nil
	case bool:
		return v
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	case string:
		return v
	case *Obj:
		return v
	case *Arr:
		return v
	case []Value:
		return NewArrOf(v)
	case []string:
		items := make([]Value, len(v))
		for i, s := range v {
			items[i] = s
		}
		return NewArrOf(items)
	case []int:
		items := make([]Value, len(v))
		for i, n := range v {
			items[i] = float64(n)
		}
		return NewArrOf(items)
	default:
		panic(fmt.Sprintf("jsval: unsupported value %T", x))
	}
}

// BoolOf returns the value as a bool when it is one.
func BoolOf(v Value) (bool, bool) {
	b, ok := v.(bool)
	return b, ok
}

// StringOf returns the value as a string when it is one.
func StringOf(v Value) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

// NumberOf returns the value as a float64 when it is a number.
func NumberOf(v Value) (float64, bool) {
	n, ok := v.(float64)
	return n, ok
}

// ObjOf returns the value as an ordered object when it is one.
func ObjOf(v Value) (*Obj, bool) {
	o, ok := v.(*Obj)
	return o, ok
}

// ArrOf returns the value as an array when it is one.
func ArrOf(v Value) (*Arr, bool) {
	a, ok := v.(*Arr)
	return a, ok
}
