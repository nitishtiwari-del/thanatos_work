package jinja

import (
	"math/big"
	"strings"
)

// Value is a Python value as a template sees it.
type Value interface {
	typeName() string
}

type noneVal struct{}

type boolVal bool

type intVal struct{ i *big.Int }

type floatVal float64

type complexVal complex128

type strVal struct {
	s    string
	html bool // a markupsafe.Markup instance
}

type listVal struct{ items []Value }

type tupleVal struct {
	items []Value
	group bool // a groupby result, which exposes grouper and list
}

func (noneVal) typeName() string    { return "NoneType" }
func (boolVal) typeName() string    { return "bool" }
func (intVal) typeName() string     { return "int" }
func (floatVal) typeName() string   { return "float" }
func (complexVal) typeName() string { return "complex" }
func (s strVal) typeName() string {
	if s.html {
		return "Markup"
	}
	return "str"
}
func (*listVal) typeName() string { return "list" }
func (t *tupleVal) typeName() string {
	if t.group {
		return "_GroupTuple"
	}
	return "tuple"
}
func (*Dict) typeName() string { return "dict" }

var (
	noneValue  = noneVal{}
	trueValue  = boolVal(true)
	falseValue = boolVal(false)
)

// None returns the Python “None“ value.
func None() Value { return noneValue }

// Bool returns a Python bool.
func Bool(b bool) Value { return boolVal(b) }

// Int returns a Python int.
func Int(i int64) Value { return intVal{big.NewInt(i)} }

// BigInt returns a Python int of arbitrary size.
func BigInt(i *big.Int) Value { return intVal{new(big.Int).Set(i)} }

// Float returns a Python float.
func Float(f float64) Value { return floatVal(f) }

// Str returns a Python str.
func Str(s string) Value { return strVal{s: s} }

// Markup returns a markupsafe.Markup holding the text as given.
func Markup(s string) Value { return strVal{s: s, html: true} }

// List returns a Python list.
func List(items ...Value) Value { return &listVal{items: items} }

// Tuple returns a Python tuple.
func Tuple(items ...Value) Value { return &tupleVal{items: items} }

func newList(items []Value) *listVal   { return &listVal{items: items} }
func newTuple(items []Value) *tupleVal { return &tupleVal{items: items} }

func intOf(i int) Value      { return intVal{big.NewInt(int64(i))} }
func bigOf(i *big.Int) Value { return intVal{i} }

// Dict is a Python dict preserving insertion order.
type Dict struct {
	keys   []Value
	values []Value
	index  map[string]int
}

// NewDict creates an empty dict.
func NewDict() *Dict { return &Dict{index: map[string]int{}} }

// Set stores a value under the given key, which must be hashable.
func (d *Dict) Set(key, value Value) error {
	h, err := hashKey(key)
	if err != nil {
		return err
	}
	if d.index == nil {
		d.index = map[string]int{}
	}
	if i, ok := d.index[h]; ok {
		d.values[i] = value
		return nil
	}
	d.index[h] = len(d.keys)
	d.keys = append(d.keys, key)
	d.values = append(d.values, value)
	return nil
}

// Len returns the number of items.
func (d *Dict) Len() int {
	if d == nil {
		return 0
	}
	return len(d.keys)
}

// Keys returns the keys in insertion order.
func (d *Dict) Keys() []Value {
	if d == nil {
		return nil
	}
	out := make([]Value, len(d.keys))
	copy(out, d.keys)
	return out
}

// Get looks a key up, reporting whether it was found.
func (d *Dict) Get(key Value) (Value, bool) {
	if d == nil {
		return nil, false
	}
	h, err := hashKey(key)
	if err != nil {
		return nil, false
	}
	if i, ok := d.index[h]; ok {
		return d.values[i], true
	}
	return nil, false
}

func (d *Dict) getStr(key string) (Value, bool) { return d.Get(Str(key)) }

func (d *Dict) setStr(key string, v Value) {
	_ = d.Set(Str(key), v)
}

func (d *Dict) delete(key Value) bool {
	h, err := hashKey(key)
	if err != nil {
		return false
	}
	i, ok := d.index[h]
	if !ok {
		return false
	}
	d.keys = append(d.keys[:i], d.keys[i+1:]...)
	d.values = append(d.values[:i], d.values[i+1:]...)
	delete(d.index, h)
	for k, j := range d.index {
		if j > i {
			d.index[k] = j - 1
		}
	}
	return true
}

func (d *Dict) clear() {
	d.keys = nil
	d.values = nil
	d.index = map[string]int{}
}

func (d *Dict) copy() *Dict {
	n := NewDict()
	if d == nil {
		return n
	}
	for i, k := range d.keys {
		_ = n.Set(k, d.values[i])
	}
	return n
}

func (d *Dict) items() []Value {
	out := make([]Value, 0, len(d.keys))
	for i, k := range d.keys {
		out = append(out, Tuple(k, d.values[i]))
	}
	return out
}

// hashKey maps a hashable value to a string that compares equal exactly when
// Python considers the values equal.
func hashKey(v Value) (string, error) {
	switch t := v.(type) {
	case noneVal:
		return "N", nil
	case boolVal:
		if t {
			return "i1", nil
		}
		return "i0", nil
	case intVal:
		return "i" + t.i.String(), nil
	case floatVal:
		f := float64(t)
		if f == float64(int64(f)) && !isInfOrNaN(f) {
			return "i" + big.NewInt(int64(f)).String(), nil
		}
		bf := new(big.Float).SetFloat64(f)
		if i, acc := bf.Int(nil); acc == big.Exact {
			return "i" + i.String(), nil
		}
		return "f" + formatFloatRepr(f), nil
	case strVal:
		return "s" + t.s, nil
	case *tupleVal:
		var b strings.Builder
		b.WriteString("t")
		for _, item := range t.items {
			h, err := hashKey(item)
			if err != nil {
				return "", err
			}
			b.WriteString(itoa(len(h)))
			b.WriteString(":")
			b.WriteString(h)
		}
		return b.String(), nil
	case *undefinedVal:
		if t.strict {
			return "", t.fail()
		}
		return "u" + t.className(), nil
	}
	if r, ok := v.(*rangeVal); ok {
		return "r" + itoa(int(r.start)) + ":" + itoa(int(r.stop)) + ":" + itoa(int(r.step)), nil
	}
	if isIdentityHashable(v) {
		return identityKey(v), nil
	}
	return "", typeErrorf("unhashable type: '%s'", v.typeName())
}

func isIdentityHashable(v Value) bool {
	switch v.(type) {
	case *funcVal, *macroVal, *nsVal, *cyclerVal, *joinerVal, *moduleVal, *typeVal,
		*boundMethod, *loopVal, *genVal, *viewVal:
		return true
	}
	return false
}

func isInfOrNaN(f float64) bool {
	return f != f || f > 1e308*1.7 || f < -1e308*1.7
}

// Truthy is Python bool().
func Truthy(v Value) (bool, error) {
	switch t := v.(type) {
	case noneVal:
		return false, nil
	case boolVal:
		return bool(t), nil
	case intVal:
		return t.i.Sign() != 0, nil
	case floatVal:
		return float64(t) != 0, nil
	case complexVal:
		return complex128(t) != 0, nil
	case strVal:
		return len(t.s) > 0, nil
	case *listVal:
		return len(t.items) > 0, nil
	case *tupleVal:
		return len(t.items) > 0, nil
	case *Dict:
		return t.Len() > 0, nil
	case *undefinedVal:
		if t.strict {
			return false, t.fail()
		}
		return false, nil
	case *rangeVal:
		return t.len() > 0, nil
	case *viewVal:
		return len(t.items) > 0, nil
	case *genVal:
		return true, nil
	case *loopVal:
		n, err := t.length()
		if err != nil {
			return false, err
		}
		return n > 0, nil
	case *moduleVal:
		return true, nil
	}
	return true, nil
}

// TypeName is type(value).__name__.
func TypeName(v Value) string {
	if v == nil {
		return "NoneType"
	}
	return v.typeName()
}

// objectTypeRepr mirrors jinja2.utils.object_type_repr.
func objectTypeRepr(v Value) string {
	switch t := v.(type) {
	case noneVal:
		return "None"
	case *undefinedVal:
		return "jinja2.runtime." + t.className() + " object"
	case *macroVal:
		return "jinja2.runtime.Macro object"
	case *loopVal:
		return "jinja2.runtime.LoopContext object"
	case *nsVal:
		return "jinja2.utils.Namespace object"
	case *cyclerVal:
		return "jinja2.utils.Cycler object"
	case *joinerVal:
		return "jinja2.utils.Joiner object"
	case *moduleVal:
		return "jinja2.environment.TemplateModule object"
	case *blockRefVal:
		return "jinja2.runtime.BlockReference object"
	case *selfRefVal:
		return "jinja2.runtime.TemplateReference object"
	case strVal:
		if t.html {
			return "markupsafe.Markup object"
		}
		return "str object"
	case *typeVal:
		return "type object"
	case *funcVal:
		if t.builtin {
			return "builtin_function_or_method object"
		}
		return "function object"
	case *boundMethod:
		return "builtin_function_or_method object"
	}
	return v.typeName() + " object"
}

func isMarkup(v Value) bool {
	s, ok := v.(strVal)
	return ok && s.html
}

func isString(v Value) bool {
	_, ok := v.(strVal)
	return ok
}

func asString(v Value) (string, bool) {
	s, ok := v.(strVal)
	if !ok {
		return "", false
	}
	return s.s, true
}

// softStr is markupsafe.soft_str: leaves str/Markup alone, else str().
func softStr(v Value) (Value, error) {
	if _, ok := v.(strVal); ok {
		return v, nil
	}
	s, err := ToString(v)
	if err != nil {
		return nil, err
	}
	return Str(s), nil
}
