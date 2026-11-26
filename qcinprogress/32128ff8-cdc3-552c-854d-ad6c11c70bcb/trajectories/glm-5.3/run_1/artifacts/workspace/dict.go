package jinja

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Dict is a Python dict with insertion order preserved.
type Dict struct {
	entries []dictEntry
	index   map[string][]int
}

type dictEntry struct {
	key, val Value
}

func (*Dict) value() {}

// NewDict creates an empty dict.
func NewDict() *Dict { return &Dict{} }

func (d *Dict) rebuild() {
	d.index = make(map[string][]int, len(d.entries))
	for i := range d.entries {
		if h, ok := hashKey(d.entries[i].key); ok {
			d.index[h] = append(d.index[h], i)
		}
	}
}

// Set maps key to value, inserting or updating.
func (d *Dict) Set(key, value Value) error {
	h, ok := hashKey(key)
	if !ok {
		return typeError("unhashable type: '%s'", TypeName(key))
	}
	for _, i := range d.buckets(h) {
		e := &d.entries[i]
		if e.key == key || eqValues(e.key, key) {
			e.val = value
			return nil
		}
	}
	d.entries = append(d.entries, dictEntry{key: key, val: value})
	if d.index == nil {
		d.index = make(map[string][]int, 8)
	}
	d.index[h] = append(d.index[h], len(d.entries)-1)
	return nil
}

func (d *Dict) buckets(h string) []int {
	if d.index == nil {
		return nil
	}
	return d.index[h]
}

// Len returns the number of items.
func (d *Dict) Len() int { return len(d.entries) }

// Keys returns the keys in insertion order.
func (d *Dict) Keys() []Value {
	keys := make([]Value, len(d.entries))
	for i, e := range d.entries {
		keys[i] = e.key
	}
	return keys
}

// Get looks up a key.
func (d *Dict) Get(key Value) (Value, bool) {
	if v, ok := d.get(key); ok {
		return v, true
	}
	return nil, false
}

func (d *Dict) get(key Value) (Value, bool) {
	h, ok := hashKey(key)
	if !ok {
		return nil, false
	}
	for _, i := range d.buckets(h) {
		e := &d.entries[i]
		if e.key == key || eqValues(e.key, key) {
			return e.val, true
		}
	}
	return nil, false
}

// getitem implements d[key] with Python error semantics.
func (d *Dict) getitem(key Value) (Value, *Error) {
	if err := d.checkHashable(key); err != nil {
		return nil, err
	}
	if v, ok := d.get(key); ok {
		return v, nil
	}
	return nil, keyError(key)
}

func (d *Dict) checkHashable(key Value) *Error {
	if _, ok := hashKey(key); !ok {
		return typeError("unhashable type: '%s'", TypeName(key))
	}
	return nil
}

// popKey removes and returns the value for key.
func (d *Dict) popKey(key Value, def Value, hasDef bool) (Value, *Error) {
	if err := d.checkHashable(key); err != nil {
		return nil, err
	}
	if v, ok := d.get(key); ok {
		d.delKey(key)
		return v, nil
	}
	if hasDef {
		return def, nil
	}
	return nil, keyError(key)
}

func (d *Dict) delKey(key Value) bool {
	for i := range d.entries {
		if d.entries[i].key == key || eqValues(d.entries[i].key, key) {
			d.entries = append(d.entries[:i], d.entries[i+1:]...)
			d.rebuild()
			return true
		}
	}
	return false
}

// values returns the values in insertion order.
func (d *Dict) values() []Value {
	vals := make([]Value, len(d.entries))
	for i, e := range d.entries {
		vals[i] = e.val
	}
	return vals
}

func (d *Dict) pairs() []dictEntry { return d.entries }

// copyDict returns a shallow copy in insertion order.
func (d *Dict) copyDict() *Dict {
	c := &Dict{entries: make([]dictEntry, len(d.entries))}
	copy(c.entries, d.entries)
	return c
}

// updateDict merges another mapping or an iterable of pairs.
func (d *Dict) updateDict(src Value) *Error {
	switch s := src.(type) {
	case *Dict:
		for _, e := range s.entries {
			if err := d.Set(e.key, e.val); err != nil {
				return typeErrOf(err)
			}
		}
		return nil
	}
	items, ok, gerr := iterableItems(src, true)
	if gerr != nil {
		return gerr
	}
	if !ok {
		return typeError("'%s' object is not iterable", TypeName(src))
	}
	for i, item := range items {
		pair, ok, gerr := iterableItems(item, false)
		if gerr != nil {
			return gerr
		}
		if !ok || len(pair) != 2 {
			if ok && len(pair) != 2 {
				return valueError("dictionary update sequence element #%d has length %d; 2 is required", i, len(pair))
			}
			return typeError("cannot convert dictionary update sequence element #%d to a sequence", i)
		}
		if err := d.Set(pair[0], pair[1]); err != nil {
			return typeErrOf(err)
		}
	}
	return nil
}

// iterableItems collects the items of a concrete sequence value, or the
// pending items of an iterator.  It does not validate iterability of
// arbitrary objects; the caller handles that.
func iterableItems(v Value, eager bool) ([]Value, bool, *Error) {
	switch x := v.(type) {
	case *listT:
		return x.items, true, nil
	case tupleT:
		return x.items, true, nil
	case rangeT:
		return x.items(), true, nil
	case *Dict:
		return x.Keys(), true, nil
	case viewT:
		return x.items(), true, nil
	case strT:
		r := []rune(x.s)
		out := make([]Value, 0, len(r))
		for _, c := range r {
			out = append(out, mkStr(string(c)))
		}
		return out, true, nil
	case *groupTupleT:
		return []Value{x.grouper, x.list}, true, nil
	case *genT:
		if eager {
			var out []Value
			for {
				nv, done, err := x.next()
				if err != nil {
					return nil, true, err
				}
				if done {
					return out, true, nil
				}
				out = append(out, nv)
			}
		}
		return nil, false, nil
	}
	return nil, false, nil
}

// hashKey encodes a value into a canonical bucket key.  It returns
// false for unhashable values.
func hashKey(v Value) (string, bool) {
	switch x := v.(type) {
	case noneT:
		return "n", true
	case boolT:
		if x {
			return "i1", true
		}
		return "i0", true
	case intT:
		return "i" + x.n.String(), true
	case floatT:
		f := float64(x)
		if math.IsNaN(f) {
			return "fnan", true
		}
		if floatIsInt(f) {
			bi, _ := big.NewFloat(f).Int(nil)
			return "i" + bi.String(), true
		}
		return "f" + strconv.FormatUint(math.Float64bits(f), 16), true
	case strT:
		return "s" + x.s, true
	case tupleT:
		var b strings.Builder
		b.WriteString("t")
		if !hashKeyTuple(&b, x.items) {
			return "", false
		}
		return b.String(), true
	}
	return "", false
}

func hashKeyTuple(b *strings.Builder, items []Value) bool {
	for _, it := range items {
		h, ok := hashKey(it)
		if !ok {
			return false
		}
		b.WriteString(strconv.Itoa(len(h)))
		b.WriteByte(':')
		b.WriteString(h)
		b.WriteByte(';')
	}
	return true
}

// dictFromPairs builds a dict literal from evaluated key/value pairs.
func dictFromPairs(pairs []dictEntry) (Value, *Error) {
	d := &Dict{}
	for _, e := range pairs {
		if err := d.Set(e.key, e.val); err != nil {
			return nil, typeErrOf(err)
		}
	}
	return d, nil
}
