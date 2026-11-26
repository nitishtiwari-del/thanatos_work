// Package jsval holds a JSON value model with the ordering and formatting rules of
// JavaScript objects, so that tool results keep the key and array order of the originals.
package jsval

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// Kind is the type of a Value.
type Kind int

// The kinds a Value can have. Undefined marks an absent value, which JSON.stringify drops.
const (
	Undefined Kind = iota
	Null
	Bool
	Number
	String
	Array
	Object
)

// Value is a JSON value. The zero Value is undefined.
type Value struct {
	kind Kind
	b    bool
	num  float64
	str  string
	arr  []Value
	obj  *Obj
}

// Obj is a JSON object that remembers the order its keys were inserted in.
type Obj struct {
	keys []string
	m    map[string]Value
}

// Pair is one key and value of an object literal.
type Pair struct {
	Key   string
	Value Value
}

// Undef returns the undefined value.
func Undef() Value { return Value{kind: Undefined} }

// NullValue returns the JSON null value.
func NullValue() Value { return Value{kind: Null} }

// B returns a boolean value.
func B(v bool) Value { return Value{kind: Bool, b: v} }

// N returns a number value.
func N(v float64) Value { return Value{kind: Number, num: v} }

// I returns a number value from an int.
func I(v int) Value { return Value{kind: Number, num: float64(v)} }

// S returns a string value.
func S(v string) Value { return Value{kind: String, str: v} }

// A returns an array value.
func A(items ...Value) Value {
	if items == nil {
		items = []Value{}
	}
	return Value{kind: Array, arr: items}
}

// Strings returns an array of string values.
func Strings(items []string) Value {
	out := make([]Value, 0, len(items))
	for _, s := range items {
		out = append(out, S(s))
	}
	return A(out...)
}

// Numbers returns an array of number values.
func Numbers(items []int) Value {
	out := make([]Value, 0, len(items))
	for _, n := range items {
		out = append(out, I(n))
	}
	return A(out...)
}

// P returns one object pair.
func P(key string, value Value) Pair { return Pair{Key: key, Value: value} }

// O returns an object value with the given pairs in order. Undefined values are skipped,
// which mirrors how the originals spread optional fields into an object literal.
func O(pairs ...Pair) Value {
	o := NewObj()
	for _, p := range pairs {
		if p.Value.kind == Undefined {
			continue
		}
		o.Set(p.Key, p.Value)
	}
	return o.Value()
}

// NewObj returns an empty object.
func NewObj() *Obj {
	return &Obj{m: map[string]Value{}}
}

// Set inserts or replaces a key, keeping the insertion order of new keys.
func (o *Obj) Set(key string, v Value) {
	if _, ok := o.m[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.m[key] = v
}

// Get returns the value for key, or undefined when the key is absent.
func (o *Obj) Get(key string) Value {
	if o == nil {
		return Undef()
	}
	v, ok := o.m[key]
	if !ok {
		return Undef()
	}
	return v
}

// Has reports whether the key is present.
func (o *Obj) Has(key string) bool {
	if o == nil {
		return false
	}
	_, ok := o.m[key]
	return ok
}

// Len returns the number of keys.
func (o *Obj) Len() int {
	if o == nil {
		return 0
	}
	return len(o.keys)
}

// Keys returns the keys in JavaScript property order: canonical array indices in ascending
// numeric order first, then the remaining keys in insertion order.
func (o *Obj) Keys() []string {
	if o == nil {
		return nil
	}
	indices := make([]string, 0, len(o.keys))
	rest := make([]string, 0, len(o.keys))
	for _, k := range o.keys {
		if isArrayIndex(k) {
			indices = append(indices, k)
		} else {
			rest = append(rest, k)
		}
	}
	sort.Slice(indices, func(i, j int) bool {
		a, _ := strconv.ParseUint(indices[i], 10, 64)
		b, _ := strconv.ParseUint(indices[j], 10, 64)
		return a < b
	})
	return append(indices, rest...)
}

// Value wraps the object in a Value.
func (o *Obj) Value() Value { return Value{kind: Object, obj: o} }

func isArrayIndex(k string) bool {
	if k == "" || len(k) > 10 {
		return false
	}
	if k == "0" {
		return true
	}
	if k[0] == '0' {
		return false
	}
	for i := 0; i < len(k); i++ {
		if k[i] < '0' || k[i] > '9' {
			return false
		}
	}
	n, err := strconv.ParseUint(k, 10, 64)
	return err == nil && n < math.MaxUint32
}

// Kind returns the kind of the value.
func (v Value) Kind() Kind { return v.kind }

// IsUndefined reports whether the value is absent.
func (v Value) IsUndefined() bool { return v.kind == Undefined }

// IsNull reports whether the value is JSON null.
func (v Value) IsNull() bool { return v.kind == Null }

// IsObject reports whether the value is a JSON object.
func (v Value) IsObject() bool { return v.kind == Object }

// IsArray reports whether the value is a JSON array.
func (v Value) IsArray() bool { return v.kind == Array }

// IsString reports whether the value is a string.
func (v Value) IsString() bool { return v.kind == String }

// IsNumber reports whether the value is a number.
func (v Value) IsNumber() bool { return v.kind == Number }

// IsBool reports whether the value is a boolean.
func (v Value) IsBool() bool { return v.kind == Bool }

// Str returns the string, or "" for other kinds.
func (v Value) Str() string { return v.str }

// Num returns the number, or 0 for other kinds.
func (v Value) Num() float64 { return v.num }

// Bool returns the boolean, or false for other kinds.
func (v Value) Bool() bool { return v.b }

// Items returns the array elements, or nil for other kinds.
func (v Value) Items() []Value { return v.arr }

// Object returns the object, or nil for other kinds.
func (v Value) Object() *Obj { return v.obj }

// Get looks up a key when the value is an object.
func (v Value) Get(key string) Value {
	if v.kind != Object {
		return Undef()
	}
	return v.obj.Get(key)
}

// Has reports whether an object value has the key.
func (v Value) Has(key string) bool {
	return v.kind == Object && v.obj.Has(key)
}

// Keys returns an object value's keys in property order.
func (v Value) Keys() []string {
	if v.kind != Object {
		return nil
	}
	return v.obj.Keys()
}

// Equal reports whether two values are the same JSON, which is what the originals'
// JSON.stringify comparisons test.
func Equal(a, b Value) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case Undefined, Null:
		return true
	case Bool:
		return a.b == b.b
	case Number:
		return a.num == b.num
	case String:
		return a.str == b.str
	case Array:
		if len(a.arr) != len(b.arr) {
			return false
		}
		for i := range a.arr {
			if !Equal(a.arr[i], b.arr[i]) {
				return false
			}
		}
		return true
	default:
		ak, bk := a.Keys(), b.Keys()
		if len(ak) != len(bk) {
			return false
		}
		for i := range ak {
			if ak[i] != bk[i] || !Equal(a.obj.Get(ak[i]), b.obj.Get(bk[i])) {
				return false
			}
		}
		return true
	}
}

// Stringify renders the value the way JSON.stringify(value, null, indent) does.
// Undefined values become "null" inside arrays and are dropped from objects.
func (v Value) Stringify(indent int) string {
	var sb strings.Builder
	v.write(&sb, indent, 0)
	return sb.String()
}

func (v Value) write(sb *strings.Builder, indent, depth int) {
	switch v.kind {
	case Undefined, Null:
		sb.WriteString("null")
	case Bool:
		if v.b {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
	case Number:
		sb.WriteString(NumberString(v.num))
	case String:
		WriteQuoted(sb, v.str)
	case Array:
		if len(v.arr) == 0 {
			sb.WriteString("[]")
			return
		}
		sb.WriteString("[")
		for i, item := range v.arr {
			if i > 0 {
				sb.WriteString(",")
			}
			newline(sb, indent, depth+1)
			item.write(sb, indent, depth+1)
		}
		newline(sb, indent, depth)
		sb.WriteString("]")
	case Object:
		keys := v.Keys()
		present := make([]string, 0, len(keys))
		for _, k := range keys {
			if v.obj.m[k].kind != Undefined {
				present = append(present, k)
			}
		}
		if len(present) == 0 {
			sb.WriteString("{}")
			return
		}
		sb.WriteString("{")
		for i, k := range present {
			if i > 0 {
				sb.WriteString(",")
			}
			newline(sb, indent, depth+1)
			WriteQuoted(sb, k)
			sb.WriteString(":")
			if indent > 0 {
				sb.WriteString(" ")
			}
			v.obj.m[k].write(sb, indent, depth+1)
		}
		newline(sb, indent, depth)
		sb.WriteString("}")
	}
}

func newline(sb *strings.Builder, indent, depth int) {
	if indent <= 0 {
		return
	}
	sb.WriteString("\n")
	sb.WriteString(strings.Repeat(" ", indent*depth))
}

const hexDigits = "0123456789abcdef"

// WriteQuoted writes s as a JSON string literal, escaping exactly what JSON.stringify escapes.
func WriteQuoted(sb *strings.Builder, s string) {
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\b':
			sb.WriteString(`\b`)
		case '\f':
			sb.WriteString(`\f`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if r < 0x20 {
				sb.WriteString(`\u00`)
				sb.WriteByte(hexDigits[(r>>4)&0xf])
				sb.WriteByte(hexDigits[r&0xf])
				continue
			}
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
}

// Quote returns s as a JSON string literal, like JSON.stringify(s).
func Quote(s string) string {
	var sb strings.Builder
	WriteQuoted(&sb, s)
	return sb.String()
}

// NumberString formats a float the way JavaScript's Number::toString does, which is also
// what JSON.stringify writes.
func NumberString(f float64) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "null"
	}
	if f == 0 {
		return "0"
	}
	sign := ""
	if f < 0 {
		sign = "-"
		f = -f
	}
	// Shortest round-trip digits and the decimal exponent, as in ECMA-262 Number::toString.
	mantissa := strconv.FormatFloat(f, 'e', -1, 64)
	ePos := strings.IndexByte(mantissa, 'e')
	exp, err := strconv.Atoi(mantissa[ePos+1:])
	if err != nil {
		return sign + mantissa
	}
	digits := strings.Replace(mantissa[:ePos], ".", "", 1)
	k := len(digits)
	n := exp + 1
	switch {
	case k <= n && n <= 21:
		return sign + digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return sign + digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return sign + "0." + strings.Repeat("0", -n) + digits
	default:
		e := n - 1
		es := "+"
		if e < 0 {
			es = "-"
			e = -e
		}
		if k == 1 {
			return sign + digits + "e" + es + strconv.Itoa(e)
		}
		return sign + digits[:1] + "." + digits[1:] + "e" + es + strconv.Itoa(e)
	}
}
