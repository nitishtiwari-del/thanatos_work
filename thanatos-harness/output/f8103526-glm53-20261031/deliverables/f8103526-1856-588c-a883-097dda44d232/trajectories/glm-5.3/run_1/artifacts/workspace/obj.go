package nunjucks

import (
	"sort"
	"strconv"
	"strings"
)

// Obj is a JavaScript object. Keys keep the order JavaScript uses: keys that
// are canonical array indexes come first in ascending numeric order, then the
// remaining keys in the order they were added.
type Obj struct {
	values    map[string]Value
	indexKeys []uint32 // sorted
	strKeys   []string // insertion order
}

// NewObj returns an empty object.
func NewObj() *Obj {
	return &Obj{values: make(map[string]Value)}
}

// objKey is an array index key, or -1 for ordinary keys.
func objKey(key string) int {
	if key == "" {
		return -1
	}
	// "0" is the only index that may start with a zero.
	if len(key) > 1 && key[0] == '0' {
		return -1
	}
	if key == "0" {
		return 0
	}
	for i := 0; i < len(key); i++ {
		if key[i] < '0' || key[i] > '9' {
			return -1
		}
	}
	n, err := strconv.Atoi(key)
	if err != nil || n < 0 || n >= maxArrayIndex {
		return -1
	}
	return n
}

// maxArrayIndex is one past the largest array index JavaScript allows.
const maxArrayIndex = 4294967295

// Get returns the value stored at key, or nil if the key is absent.
func (o *Obj) Get(key string) (Value, bool) {
	if o == nil {
		return nil, false
	}
	v, ok := o.values[key]
	return v, ok
}

// Set stores a value at key, preserving JavaScript key ordering.
func (o *Obj) Set(key string, val Value) {
	if o.values == nil {
		o.values = make(map[string]Value)
	}
	if _, exists := o.values[key]; !exists {
		if idx := objKey(key); idx >= 0 {
			o.insertIndexKey(uint32(idx))
		} else {
			o.strKeys = append(o.strKeys, key)
		}
	}
	o.values[key] = val
}

// insertIndexKey adds an array index key in ascending position.
func (o *Obj) insertIndexKey(idx uint32) {
	i := sort.Search(len(o.indexKeys), func(i int) bool { return o.indexKeys[i] >= idx })
	if i < len(o.indexKeys) && o.indexKeys[i] == idx {
		return
	}
	o.indexKeys = append(o.indexKeys, 0)
	copy(o.indexKeys[i+1:], o.indexKeys[i:])
	o.indexKeys[i] = idx
}

// Delete removes a key. It reports whether the key was present.
func (o *Obj) Delete(key string) bool {
	if o == nil {
		return false
	}
	if _, ok := o.values[key]; !ok {
		return false
	}
	delete(o.values, key)
	if idx := objKey(key); idx >= 0 {
		for i, k := range o.indexKeys {
			if int(k) == idx {
				o.indexKeys = append(o.indexKeys[:i], o.indexKeys[i+1:]...)
				break
			}
		}
		return true
	}
	for i, k := range o.strKeys {
		if k == key {
			o.strKeys = append(o.strKeys[:i], o.strKeys[i+1:]...)
			break
		}
	}
	return true
}

// Has reports whether the object has an own property with the given key.
func (o *Obj) Has(key string) bool {
	if o == nil {
		return false
	}
	_, ok := o.values[key]
	return ok
}

// Keys returns the object's own keys in JavaScript order.
func (o *Obj) Keys() []string {
	if o == nil {
		return nil
	}
	keys := make([]string, 0, len(o.values))
	for _, k := range o.indexKeys {
		keys = append(keys, strconv.FormatUint(uint64(k), 10))
	}
	return append(keys, o.strKeys...)
}

// Len returns the number of own keys.
func (o *Obj) Len() int {
	if o == nil {
		return 0
	}
	return len(o.values)
}

// Clone copies the object, preserving key order.
func (o *Obj) Clone() *Obj {
	out := NewObj()
	if o == nil {
		return out
	}
	for _, k := range o.Keys() {
		out.Set(k, o.values[k])
	}
	return out
}

// Entries returns the object's key/value pairs in JavaScript order.
func (o *Obj) Entries() [][2]Value {
	var out [][2]Value
	for _, k := range o.Keys() {
		out = append(out, [2]Value{Str(k), o.values[k]})
	}
	return out
}

// keywordArgs builds the object the runtime passes to macros for keyword
// arguments, which is how the original marks such objects.
func keywordArgs(o *Obj) *Obj {
	o.Set("__keywords", Bool(true))
	return o
}

// isKeywordArgs reports whether the object carries the keyword argument marker.
func isKeywordArgs(v Value) bool {
	o, ok := v.(*Obj)
	if !ok {
		return false
	}
	if kw, present := o.Get("__keywords"); present && !isUndefined(kw) {
		return true
	}
	return false
}

// objectMembers holds the methods of Object.prototype that templates can
// reach through a plain object.
var objectMembers = map[string]func(recv *Obj, args []Value) (Value, *jsError){
	"hasOwnProperty":       objHasOwnProperty,
	"toString":             objToString,
	"toLocaleString":       objToString,
	"isPrototypeOf":        objIsPrototypeOf,
	"propertyIsEnumerable": objPropertyIsEnumerable,
	"valueOf":              objValueOf,
}

func objHasOwnProperty(recv *Obj, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Bool(false), nil
	}
	return Bool(recv.Has(keyOf(args[0]))), nil
}

func objToString(recv *Obj, args []Value) (Value, *jsError) {
	return Str("[object Object]"), nil
}

func objValueOf(recv *Obj, args []Value) (Value, *jsError) {
	return recv, nil
}

func objIsPrototypeOf(recv *Obj, args []Value) (Value, *jsError) {
	return Bool(false), nil
}

func objPropertyIsEnumerable(recv *Obj, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Bool(false), nil
	}
	return Bool(recv.Has(keyOf(args[0]))), nil
}

// keyOf converts a value to the property key JavaScript would use.
func keyOf(v Value) string {
	switch t := v.(type) {
	case Str:
		return string(t)
	case Num:
		return formatNum(float64(t))
	case SafeStr:
		return t.S
	case Undefined:
		return "undefined"
	case Null:
		return "null"
	case Bool:
		if t {
			return "true"
		}
		return "false"
	}
	return toString(v)
}

// inOperator implements the "in" operator used by the language.
func inOperator(key Value, val Value) (Value, *jsError) {
	switch t := val.(type) {
	case Str:
		return Bool(strings.Contains(string(t), keyOf(key))), nil
	case *Arr:
		for _, item := range t.Items {
			if looseEqual(item, key) {
				return Bool(true), nil
			}
		}
		return Bool(false), nil
	case SafeStr:
		// SafeStrings are objects, so Python style lookup does not apply.
		return Bool(false), nil
	case *Obj:
		k := keyOf(key)
		return Bool(t.Has(k) || objectMembers[k] != nil), nil
	}
	return nil, newJSError("Error", "Cannot use \"in\" operator to search for \""+toString(key)+"\" in unexpected types.")
}
