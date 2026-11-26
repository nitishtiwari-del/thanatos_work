package yaml

import (
	"math"
	"math/big"
	"sort"
	"strconv"
	"sync/atomic"
)

// List is a Python list.
type List struct {
	Items []any
}

// Tuple is a Python tuple.
type Tuple struct {
	Items []any
}

// Complex is a Python complex number.
type Complex struct {
	Real float64
	Imag float64
}

// Date is a datetime.date.
type Date struct {
	Year  int
	Month int
	Day   int
}

// Timezone is a datetime.timezone with a fixed offset from UTC.
type Timezone struct {
	OffsetMicroseconds int64
}

// DateTime is a datetime.datetime.
type DateTime struct {
	Year        int
	Month       int
	Day         int
	Hour        int
	Minute      int
	Second      int
	Microsecond int
	TZ          *Timezone
}

var nanKeyCounter uint64

// freshNaNKey gives every NaN its own key: NaN is not equal to itself, so no
// two NaNs are the same key, as with two distinct float objects.
func freshNaNKey() string {
	return "fNaN" + strconv.FormatUint(atomic.AddUint64(&nanKeyCounter, 1), 10)
}

func canonicalFloat(f float64) string {
	if math.IsNaN(f) {
		return freshNaNKey()
	}
	if math.IsInf(f, 0) {
		if f > 0 {
			return "F+inf"
		}
		return "F-inf"
	}
	// Python compares a float by its exact value, and an integral float is
	// equal to the integer of that value, so the exact expansion is the key.
	bf := new(big.Float).SetFloat64(f)
	if bf.IsInt() {
		i, _ := bf.Int(nil)
		return "i" + i.String()
	}
	return "F" + bf.Text('f', -1)
}

// pyTypeName is the name of the Python type a Go value stands for.
func pyTypeName(v any) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case string:
		return "str"
	case *big.Int:
		return "int"
	case float64:
		return "float"
	case []byte:
		return "bytes"
	case *List:
		return "list"
	case *Tuple:
		return "tuple"
	case *Dict:
		return "dict"
	case *PySet:
		return "set"
	case *Complex:
		return "complex"
	case *Date:
		return "datetime.date"
	case *DateTime:
		return "datetime.datetime"
	case *Timezone:
		return "datetime.timezone"
	}
	return "object"
}

// canonicalKey identifies a Python value by its equality class.
func canonicalKey(k any) (string, error) {
	switch x := k.(type) {
	case nil:
		return "N", nil
	case bool:
		if x {
			return "i1", nil
		}
		return "i0", nil
	case string:
		return "S" + x, nil
	case []byte:
		return "B" + string(x), nil
	case *big.Int:
		return "i" + x.String(), nil
	case float64:
		return canonicalFloat(x), nil
	case *Complex:
		if math.IsNaN(x.Real) || math.IsNaN(x.Imag) {
			return freshNaNKey(), nil
		}
		if x.Imag == 0 {
			return canonicalFloat(x.Real), nil
		}
		return "C" + canonicalFloat(x.Real) + "|" + canonicalFloat(x.Imag), nil
	case *Tuple:
		var b string
		b = "T("
		for _, item := range x.Items {
			c, err := canonicalKey(item)
			if err != nil {
				return "", err
			}
			b += c + ","
		}
		return b + ")", nil
	case *Date:
		return "D" + strconv.Itoa(x.Year) + "-" + strconv.Itoa(x.Month) + "-" + strconv.Itoa(x.Day), nil
	case *DateTime:
		s := "t" + strconv.Itoa(x.Year) + "-" + strconv.Itoa(x.Month) + "-" + strconv.Itoa(x.Day) +
			" " + strconv.Itoa(x.Hour) + ":" + strconv.Itoa(x.Minute) + ":" + strconv.Itoa(x.Second) +
			"." + strconv.Itoa(x.Microsecond)
		if x.TZ != nil {
			s += "@" + strconv.FormatInt(x.TZ.OffsetMicroseconds, 10)
		}
		return s, nil
	case *Timezone:
		return "Z" + strconv.FormatInt(x.OffsetMicroseconds, 10), nil
	}
	return "", &PyError{Class: "TypeError", Msg: "unhashable type: '" + pyTypeName(k) + "'"}
}

type dictEntry struct {
	key   any
	value any
}

// Dict is a Python dict.
type Dict struct {
	entries []dictEntry
	index   map[string]int
}

// NewDict returns an empty dict.
func NewDict() *Dict { return &Dict{} }

func (d *Dict) ensure() {
	if d.index == nil {
		d.index = make(map[string]int)
	}
}

// Set is d[key] = value.
func (d *Dict) Set(key, value any) error {
	c, err := canonicalKey(key)
	if err != nil {
		return err
	}
	d.ensure()
	if i, ok := d.index[c]; ok {
		d.entries[i].value = value
		return nil
	}
	d.entries = append(d.entries, dictEntry{key: key, value: value})
	d.index[c] = len(d.entries) - 1
	return nil
}

// Get is d.get(key).
func (d *Dict) Get(key any) (any, bool, error) {
	c, err := canonicalKey(key)
	if err != nil {
		return nil, false, err
	}
	if d.index == nil {
		return nil, false, nil
	}
	if i, ok := d.index[c]; ok {
		return d.entries[i].value, true, nil
	}
	return nil, false, nil
}

// Len is len(d).
func (d *Dict) Len() int { return len(d.entries) }

// Keys returns the key objects in insertion order.
func (d *Dict) Keys() []any {
	keys := make([]any, len(d.entries))
	for i, e := range d.entries {
		keys[i] = e.key
	}
	return keys
}

// Values returns the values in insertion order.
func (d *Dict) Values() []any {
	values := make([]any, len(d.entries))
	for i, e := range d.entries {
		values[i] = e.value
	}
	return values
}

// pySetItem is one element of a set with its canonical key.
type pySetItem struct {
	key  string
	item any
}

// PySet is a Python set.
type PySet struct {
	items []pySetItem
	index map[string]int
}

// NewSet returns an empty set.
func NewSet() *PySet { return &PySet{} }

func (s *PySet) ensure() {
	if s.index == nil {
		s.index = make(map[string]int)
	}
}

// Add is s.add(item).
func (s *PySet) Add(item any) error {
	c, err := canonicalKey(item)
	if err != nil {
		return err
	}
	s.ensure()
	if _, ok := s.index[c]; ok {
		return nil
	}
	s.items = append(s.items, pySetItem{key: c, item: item})
	s.index[c] = len(s.items) - 1
	return nil
}

// Contains is item in s.
func (s *PySet) Contains(item any) (bool, error) {
	c, err := canonicalKey(item)
	if err != nil {
		return false, err
	}
	if s.index == nil {
		return false, nil
	}
	_, ok := s.index[c]
	return ok, nil
}

// Len is len(s).
func (s *PySet) Len() int { return len(s.items) }

// Items returns the elements in the order Python iterates them.
func (s *PySet) Items() []any {
	allInts := true
	for _, it := range s.items {
		switch it.item.(type) {
		case *big.Int, bool:
		default:
			allInts = false
		}
	}
	if !allInts {
		out := make([]any, len(s.items))
		for i, it := range s.items {
			out[i] = it.item
		}
		return out
	}
	out := make([]any, 0, len(s.items))
	for _, it := range s.items {
		out = append(out, it.item)
	}
	sort.SliceStable(out, func(i, j int) bool { return pyLess(out[i], out[j]) == pyLessYes })
	return out
}
