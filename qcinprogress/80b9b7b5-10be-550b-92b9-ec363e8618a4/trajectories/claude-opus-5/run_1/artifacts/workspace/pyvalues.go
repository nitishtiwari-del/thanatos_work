package yaml

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
)

// List is a Python list. A *List has identity: two pointers to one List are one object.
type List struct {
	Items []any
}

// Tuple is a Python tuple. A *Tuple has identity.
type Tuple struct {
	Items []any
}

// Complex is a Python complex. A *Complex has identity.
type Complex struct {
	Real float64
	Imag float64
}

// Date is a datetime.date. A *Date has identity.
type Date struct {
	Year  int
	Month int
	Day   int
}

// Timezone is a datetime.timezone with a fixed offset from UTC; a zero offset is
// datetime.timezone.utc.
type Timezone struct {
	OffsetMicroseconds int64
}

// DateTime is a datetime.datetime; TZ is nil for a naive one. A *DateTime has identity.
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

// Dict is a Python dict: insertion-ordered, with Python's key equality. The zero value is empty and
// ready to use. A *Dict has identity.
type Dict struct {
	keys  []any
	vals  []any
	index map[string]int
}

// NewDict returns an empty dict.
func NewDict() *Dict { return &Dict{} }

// Set is d[key] = value: a key equal to an existing one keeps the existing key object and replaces
// its value. An unhashable key gives TypeError as a *PyError.
func (d *Dict) Set(key, value any) error {
	h, err := pyHash(key)
	if err != nil {
		return err
	}
	if slot, ok := d.index[h]; ok {
		d.vals[slot] = value
		return nil
	}
	if d.index == nil {
		d.index = map[string]int{}
	}
	d.index[h] = len(d.keys)
	d.keys = append(d.keys, key)
	d.vals = append(d.vals, value)
	return nil
}

// Get is d.get(key): the value, whether the key is present, and TypeError for an unhashable key.
func (d *Dict) Get(key any) (any, bool, error) {
	h, err := pyHash(key)
	if err != nil {
		return nil, false, err
	}
	slot, ok := d.index[h]
	if !ok {
		return nil, false, nil
	}
	return d.vals[slot], true, nil
}

// Len is len(d).
func (d *Dict) Len() int { return len(d.keys) }

// Keys returns the key objects in insertion order.
func (d *Dict) Keys() []any { return d.keys }

// Values returns the values in insertion order.
func (d *Dict) Values() []any { return d.vals }

// setItem is d[key] = value for internal use, where the key has already been
// checked or the exception is raised.
func (d *Dict) setItem(key, value any) {
	if err := d.Set(key, value); err != nil {
		raise(err)
	}
}

// PySet is a Python set: elements with Python's key equality, the first equal element kept. The zero
// value is empty and ready to use. A *PySet has identity.
type PySet struct {
	items []any
	index map[string]int
}

// NewSet returns an empty set.
func NewSet() *PySet { return &PySet{} }

// Add is s.add(item); an unhashable item gives TypeError as a *PyError.
func (s *PySet) Add(item any) error {
	h, err := pyHash(item)
	if err != nil {
		return err
	}
	if _, ok := s.index[h]; ok {
		return nil
	}
	if s.index == nil {
		s.index = map[string]int{}
	}
	s.index[h] = len(s.items)
	s.items = append(s.items, item)
	return nil
}

// Contains is item in s.
func (s *PySet) Contains(item any) (bool, error) {
	h, err := pyHash(item)
	if err != nil {
		return false, err
	}
	_, ok := s.index[h]
	return ok, nil
}

// Len is len(s).
func (s *PySet) Len() int { return len(s.items) }

// Items returns the elements in the order Python iterates them where that order is defined here: a
// set of integers ascending, any other set in insertion order.
func (s *PySet) Items() []any {
	allInts := len(s.items) > 0
	for _, it := range s.items {
		if _, ok := it.(*big.Int); !ok {
			allInts = false
			break
		}
	}
	out := make([]any, len(s.items))
	copy(out, s.items)
	if allInts {
		sort.SliceStable(out, func(i, j int) bool {
			return out[i].(*big.Int).Cmp(out[j].(*big.Int)) < 0
		})
	}
	return out
}

// pyTypeName is type(v).__name__ as the messages Python raises spell it.
func pyTypeName(v any) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case string:
		return "str"
	case *big.Int:
		return "int"
	case float64:
		return "float"
	case bool:
		return "bool"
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
	case *Node:
		return "Node"
	case *Token:
		return "Token"
	case *Event:
		return "Event"
	}
	return fmt.Sprintf("%T", v)
}

// pyIsHashable is isinstance(v, collections.abc.Hashable): a list, a dict and a
// set are not, and a tuple is, whatever it holds.
func pyIsHashable(v any) bool {
	switch v.(type) {
	case *List, *Dict, *PySet:
		return false
	}
	return true
}

// pyHash is a key that two Python objects share exactly when they are equal and
// hash alike, so that 1, 1.0 and True are one key.
func pyHash(v any) (string, *PyError) {
	switch t := v.(type) {
	case nil:
		return "N", nil
	case string:
		return "s" + t, nil
	case []byte:
		return "y" + string(t), nil
	case bool:
		if t {
			return "i1", nil
		}
		return "i0", nil
	case *big.Int:
		return "i" + t.String(), nil
	case float64:
		return numericHash(t), nil
	case *Complex:
		if t.Imag == 0 {
			return numericHash(t.Real), nil
		}
		return "c" + numericHash(t.Real) + "," + numericHash(t.Imag), nil
	case *Date:
		return fmt.Sprintf("D%d-%d-%d", t.Year, t.Month, t.Day), nil
	case *DateTime:
		if t.TZ == nil {
			return fmt.Sprintf("Tn%d-%d-%d-%d-%d-%d-%d",
				t.Year, t.Month, t.Day, t.Hour, t.Minute, t.Second, t.Microsecond), nil
		}
		return fmt.Sprintf("Ta%d", t.microsecondsSinceEpoch()-t.TZ.OffsetMicroseconds), nil
	case *Timezone:
		return fmt.Sprintf("Z%d", t.OffsetMicroseconds), nil
	case *Tuple:
		key := "("
		for _, item := range t.Items {
			h, err := pyHash(item)
			if err != nil {
				return "", err
			}
			key += h + ","
		}
		return key + ")", nil
	case *List, *Dict, *PySet:
		return "", &PyError{Class: "TypeError", Msg: "unhashable type: '" + pyTypeName(v) + "'"}
	}
	return fmt.Sprintf("p%T%p", v, v), nil
}

func numericHash(f float64) string {
	if math.IsNaN(f) {
		return "fnan"
	}
	if math.IsInf(f, 1) {
		return "finf"
	}
	if math.IsInf(f, -1) {
		return "f-inf"
	}
	if f == math.Trunc(f) {
		i, _ := big.NewFloat(f).Int(nil)
		return "i" + i.String()
	}
	return "f" + strconv.FormatFloat(f, 'b', -1, 64)
}

// pyEqual is v == w for the values that can be dict keys or sequence items. A
// dict and a set compare by identity here; the library never compares two of
// them for equality.
func pyEqual(v, w any) bool {
	if a, ok := v.(*List); ok {
		b, ok := w.(*List)
		return ok && listsEqual(a, b)
	}
	switch v.(type) {
	case *Dict, *PySet:
		return v == w
	}
	hv, errv := pyHash(v)
	hw, errw := pyHash(w)
	if errv != nil || errw != nil {
		return false
	}
	return hv == hw
}

func listsEqual(a, b *List) bool {
	if a == b {
		return true
	}
	if len(a.Items) != len(b.Items) {
		return false
	}
	for i := range a.Items {
		if !pyEqual(a.Items[i], b.Items[i]) {
			return false
		}
	}
	return true
}

// microsecondsSinceEpoch counts microseconds from the proleptic Gregorian
// calendar's day zero, for comparing two aware datetimes.
func (dt *DateTime) microsecondsSinceEpoch() int64 {
	days := int64(daysBeforeDate(dt.Year, dt.Month, dt.Day))
	secs := days*86400 + int64(dt.Hour)*3600 + int64(dt.Minute)*60 + int64(dt.Second)
	return secs*1000000 + int64(dt.Microsecond)
}

func daysBeforeYear(year int) int {
	y := year - 1
	return y*365 + y/4 - y/100 + y/400
}

var daysInMonthTable = [13]int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

func daysInMonth(year, month int) int {
	if month == 2 && isLeapYear(year) {
		return 29
	}
	return daysInMonthTable[month]
}

func daysBeforeDate(year, month, day int) int {
	days := daysBeforeYear(year)
	for m := 1; m < month; m++ {
		days += daysInMonth(year, m)
	}
	return days + day - 1
}

// pyLess is v < w, reporting whether the comparison is supported at all; an
// unsupported one is the TypeError Python raises.
func pyLess(v, w any) (bool, bool) {
	if nv, ok := numericValue(v); ok {
		if nw, ok := numericValue(w); ok {
			return nv.less(nw), true
		}
		return false, false
	}
	switch a := v.(type) {
	case string:
		if b, ok := w.(string); ok {
			return a < b, true
		}
	case []byte:
		if b, ok := w.([]byte); ok {
			return string(a) < string(b), true
		}
	case *Tuple:
		if b, ok := w.(*Tuple); ok {
			return sequenceLess(a.Items, b.Items)
		}
	case *List:
		if b, ok := w.(*List); ok {
			return sequenceLess(a.Items, b.Items)
		}
	case *DateTime:
		if b, ok := w.(*DateTime); ok {
			if (a.TZ == nil) != (b.TZ == nil) {
				return false, false
			}
			if a.TZ == nil {
				return a.microsecondsSinceEpoch() < b.microsecondsSinceEpoch(), true
			}
			return a.microsecondsSinceEpoch()-a.TZ.OffsetMicroseconds <
				b.microsecondsSinceEpoch()-b.TZ.OffsetMicroseconds, true
		}
	case *Date:
		if _, ok := w.(*DateTime); ok {
			return false, false
		}
		if b, ok := w.(*Date); ok {
			return daysBeforeDate(a.Year, a.Month, a.Day) < daysBeforeDate(b.Year, b.Month, b.Day), true
		}
	}
	return false, false
}

func sequenceLess(a, b []any) (bool, bool) {
	for i := 0; i < len(a) && i < len(b); i++ {
		if pyEqual(a[i], b[i]) {
			continue
		}
		return pyLess(a[i], b[i])
	}
	return len(a) < len(b), true
}

// numeric is an int, a float or a bool seen as a number.
type numeric struct {
	isInt bool
	i     *big.Int
	f     float64
}

func (n numeric) less(m numeric) bool {
	switch {
	case n.isInt && m.isInt:
		return n.i.Cmp(m.i) < 0
	case n.isInt:
		switch {
		case math.IsNaN(m.f):
			return false
		case math.IsInf(m.f, 1):
			return true
		case math.IsInf(m.f, -1):
			return false
		}
		return new(big.Float).SetInt(n.i).Cmp(big.NewFloat(m.f)) < 0
	case m.isInt:
		switch {
		case math.IsNaN(n.f):
			return false
		case math.IsInf(n.f, 1):
			return false
		case math.IsInf(n.f, -1):
			return true
		}
		return big.NewFloat(n.f).Cmp(new(big.Float).SetInt(m.i)) < 0
	}
	return n.f < m.f
}

func numericValue(v any) (numeric, bool) {
	switch t := v.(type) {
	case *big.Int:
		return numeric{isInt: true, i: t}, true
	case bool:
		i := big.NewInt(0)
		if t {
			i = big.NewInt(1)
		}
		return numeric{isInt: true, i: i}, true
	case float64:
		return numeric{f: t}, true
	}
	return numeric{}, false
}

// sortPairs is sorted(mapping) over (key, value) pairs, reporting whether the
// comparison Python needs is supported; when it is not, the caller keeps the
// original order, as the representer does.
func sortPairs(pairs [][2]any) bool {
	ok := true
	out := make([][2]any, len(pairs))
	copy(out, pairs)
	sort.SliceStable(out, func(i, j int) bool {
		if !ok {
			return false
		}
		less, supported := pyLess(out[i][0], out[j][0])
		if !supported {
			ok = false
			return false
		}
		return less
	})
	if ok {
		copy(pairs, out)
	}
	return ok
}

// infValue is the representer's and the constructor's float infinity.
var infValue = math.Inf(1)

// nanValue is the constructor's quiet NaN.
var nanValue = math.NaN()
