// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Package jsvalue models the JavaScript values the validator library works
// with: the booleans, numbers, strings, regular expressions, dates, arrays and
// objects that the original library receives as arguments and hands back as
// results.
//
// The type follows ECMAScript's own semantics rather than Go's: strings are
// sequences of UTF-16 code units, numbers are float64 with the IEEE 754
// distinctions the language keeps (NaN, the two zeros and the two
// infinities), and objects have their properties in the order they were
// created.
package jsvalue

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"

	"github.com/validatorjs/validator/internal/jsregexp"
)

// Kind identifies the ECMAScript data type of a Value.
type Kind int

// The ECMAScript language types, plus the function and error shapes the
// command line needs to print.
const (
	Undefined Kind = iota
	Null
	Boolean
	Number
	String
	BigInt
	Symbol
	RegExp
	Date
	Array
	PlainObject
	Function
	Err
)

// Property is one key-value pair of an object, in creation order.
type Property struct {
	Key []uint16
	Val Value
}

// Object holds an object's own properties in the order ECMAScript enumerates
// them: integer-like keys ascending first, then the remaining keys in the
// order they were created.
type Object struct {
	Props []Property
}

// NewObject returns an object without properties.
func NewObject() *Object { return &Object{} }

// Get returns the value of the named property. The name is compared as UTF-16
// code units, like JavaScript property keys.
func (o *Object) Get(key []uint16) (Value, bool) {
	for _, p := range o.Props {
		if codeUnitsEqual(p.Key, key) {
			return p.Val, true
		}
	}
	return Value{}, false
}

// GetStr is Get with a Go string key.
func (o *Object) GetStr(key string) (Value, bool) {
	return o.Get(ToUnits(key))
}

// Set replaces the property with that key, or appends it.
func (o *Object) Set(key []uint16, v Value) {
	for i := range o.Props {
		if codeUnitsEqual(o.Props[i].Key, key) {
			o.Props[i].Val = v
			return
		}
	}
	o.Props = append(o.Props, Property{Key: append([]uint16(nil), key...), Val: v})
}

// SetStr is Set with a Go string key.
func (o *Object) SetStr(key string, v Value) { o.Set(ToUnits(key), v) }

// Keys returns the property names in enumeration order.
func (o *Object) Keys() [][]uint16 {
	out := make([][]uint16, 0, len(o.Props))
	var rest [][]uint16
	for _, p := range o.Props {
		if idx, ok := arrayIndex(p.Key); ok {
			_ = idx
			out = append(out, p.Key)
		} else {
			rest = append(rest, p.Key)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, _ := arrayIndex(out[i])
		b, _ := arrayIndex(out[j])
		return a < b
	})
	return append(out, rest...)
}

// arrayIndex reports whether key is an array index in the language's sense:
// a canonical decimal for a number from 0 to 2^32-2.
func arrayIndex(key []uint16) (uint32, bool) {
	if len(key) == 0 || len(key) > 10 {
		return 0, false
	}
	if len(key) > 1 && key[0] == '0' {
		return 0, false
	}
	var v uint64
	for _, c := range key {
		if c < '0' || c > '9' {
			return 0, false
		}
		v = v*10 + uint64(c-'0')
	}
	if v >= 4294967295 || (len(key) > 1 && key[0] == '0') {
		return 0, false
	}
	return uint32(v), true
}

// Func is a callable the command line can print and, for the library's own
// functions, call.
type Func struct {
	Name []uint16
	Call func(args []Value) (Value, *Thrown)
}

// Thrown is a value a library function raised instead of returning. Name and
// Message carry the error's own name and message, exactly as the runtime
// reports them.
type Thrown struct {
	Name    []uint16
	Message []uint16
	Value   Value // set when something that is not an Error was thrown
	IsValue bool
}

// Errorf builds a Thrown Error with the given name.
func Errorf(name string, format string, args ...any) *Thrown {
	return &Thrown{Name: ToUnits(name), Message: ToUnits(fmt.Sprintf(format, args...))}
}

// TypeErrorf builds a Thrown TypeError, the error the library raises for
// arguments of the wrong type.
func TypeErrorf(format string, args ...any) *Thrown {
	return Errorf("TypeError", format, args...)
}

// ErrorfUnits builds a Thrown Error whose message is already in UTF-16 units.
// TypeErrorfUnits builds a Thrown TypeError whose message is already in
// UTF-16 units.
func TypeErrorfUnits(message []uint16) *Thrown {
	return ErrorfUnits("TypeError", message)
}

func ErrorfUnits(name string, message []uint16) *Thrown {
	return &Thrown{Name: ToUnits(name), Message: message}
}

// RangeErrorf builds a Thrown RangeError.
func RangeErrorf(format string, args ...any) *Thrown {
	return Errorf("RangeError", format, args...)
}

// ErrorValue throws a value that is not an Error.
func ErrorValue(v Value) *Thrown {
	return &Thrown{Name: ToUnits("Error"), Value: v, IsValue: true}
}

// Value is one JavaScript value.
type Value struct {
	Kind Kind

	Bool   bool
	Num    float64
	Str    []uint16
	Big    *big.Int
	Re     *jsregexp.RegExp
	Time   float64 // a Date's time value; NaN is the invalid date
	Fn     *Func
	Arr    []Value
	Obj    *Object
	Thrown *Thrown // for Kind == Error

	// Name is the function's name for Kind == Function.
	Name []uint16
}

// UndefinedValue is the undefined value.
var UndefinedValue = Value{Kind: Undefined}

// NullValue is the null value.
var NullValue = Value{Kind: Null}

// BoolValue returns a boolean Value.
func BoolValue(b bool) Value { return Value{Kind: Boolean, Bool: b} }

// True and False are the two boolean values.
var (
	True  = BoolValue(true)
	False = BoolValue(false)
)

// NumberValue returns a number Value, keeping NaN and the signed zeros.
func NumberValue(f float64) Value { return Value{Kind: Number, Num: f} }

// StringValue returns a string Value from UTF-16 code units.
func StringValue(us []uint16) Value { return Value{Kind: String, Str: append([]uint16(nil), us...)} }

// StringValueStr returns a string Value from a Go string.
func StringValueStr(s string) Value { return StringValue(ToUnits(s)) }

// BigIntValue returns a bigint Value.
func BigIntValue(b *big.Int) Value { return Value{Kind: BigInt, Big: b} }

// RegexpValue returns a RegExp Value.
func RegexpValue(r *jsregexp.RegExp) Value { return Value{Kind: RegExp, Re: r} }

// DateValue returns a Date Value with the given time value.
func DateValue(t float64) Value { return Value{Kind: Date, Time: t} }

// ArrayValue returns an array Value.
func ArrayValue(items []Value) Value { return Value{Kind: Array, Arr: items} }

// ObjectValue returns an object Value.
func ObjectValue(o *Object) Value { return Value{Kind: PlainObject, Obj: o} }

// FunctionValue returns a function Value.
func FunctionValue(name string, call func(args []Value) (Value, *Thrown)) Value {
	return Value{Kind: Function, Fn: &Func{Name: ToUnits(name), Call: call}}
}

// Error makes a Thrown an error value, so the library's own errors can be
// returned as Go errors.
func (t *Thrown) Error() string { return ToString(t.Name) + ": " + ToString(t.Message) }

// ErrorValue returns an Error Value.
func ErrorValueOf(t *Thrown) Value { return Value{Kind: Err, Thrown: t} }

// IsUndefined reports whether v is undefined.
func (v Value) IsUndefined() bool { return v.Kind == Undefined }

// IsNull reports whether v is null.
func (v Value) IsNull() bool { return v.Kind == Null }

// IsNullOrUndefined reports whether v is null or undefined.
func (v Value) IsNullOrUndefined() bool { return v.Kind == Null || v.Kind == Undefined }

// KindName is the language's own name for the value's type: the word the
// typeof operator reports.
func (v Value) KindName() string {
	switch v.Kind {
	case Undefined:
		return "undefined"
	case Null:
		return "null"
	case Boolean:
		return "boolean"
	case Number:
		return "number"
	case String:
		return "string"
	case BigInt:
		return "bigint"
	case Symbol:
		return "symbol"
	case RegExp, Date, Array, PlainObject, Err:
		return "object"
	case Function:
		return "function"
	}
	return "undefined"
}

// IsNumber reports whether v is a number.
func (v Value) IsNumber() bool { return v.Kind == Number }

// IsString reports whether v is a string.
func (v Value) IsString() bool { return v.Kind == String }

// IsArray reports whether v is an array.
func (v Value) IsArray() bool { return v.Kind == Array }

// IsObject reports whether v is a plain object.
func (v Value) IsObject() bool { return v.Kind == PlainObject }

// IsFunction reports whether v is a function.
func (v Value) IsFunction() bool { return v.Kind == Function }

// IsNaN reports whether v is the NaN number.
func (v Value) IsNaN() bool { return v.Kind == Number && math.IsNaN(v.Num) }

// codeUnitsEqual compares two UTF-16 sequences.
func codeUnitsEqual(a, b []uint16) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Equals is the strict equality comparison of the language: two values are
// equal when they have the same type and the same contents.
func (a Value) Equals(b Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case Undefined, Null:
		return true
	case Boolean:
		return a.Bool == b.Bool
	case Number:
		if math.IsNaN(a.Num) || math.IsNaN(b.Num) {
			return false
		}
		return a.Num == b.Num
	case String:
		return codeUnitsEqual(a.Str, b.Str)
	case BigInt:
		return a.Big.Cmp(b.Big) == 0
	case RegExp:
		return a.Re == b.Re
	case Date:
		return a.Time == b.Time
	case Array:
		if len(a.Arr) != len(b.Arr) {
			return false
		}
		for i := range a.Arr {
			if !a.Arr[i].Equals(b.Arr[i]) {
				return false
			}
		}
		return true
	case PlainObject:
		if len(a.Obj.Props) != len(b.Obj.Props) {
			return false
		}
		for i := range a.Obj.Props {
			if !codeUnitsEqual(a.Obj.Props[i].Key, b.Obj.Props[i].Key) {
				return false
			}
			if !a.Obj.Props[i].Val.Equals(b.Obj.Props[i].Val) {
				return false
			}
		}
		return true
	case Function:
		return a.Fn == b.Fn
	case Err:
		return a.Thrown == b.Thrown
	}
	return false
}

// Concat returns the concatenation of two strings, as a new string Value.
func Concat(a, b Value) Value {
	out := make([]uint16, 0, len(a.Str)+len(b.Str))
	out = append(out, a.Str...)
	out = append(out, b.Str...)
	return StringValue(out)
}

// ToUnits converts a Go string to UTF-16 code units.
func ToUnits(s string) []uint16 {
	us := make([]uint16, 0, len(s))
	for _, r := range s {
		if r > 0xFFFF {
			r -= 0x10000
			us = append(us, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		} else {
			us = append(us, uint16(r))
		}
	}
	return us
}

// ToString converts UTF-16 code units to a Go string, replacing unpaired
// surrogates the way the language does.
func ToString(us []uint16) string {
	var b strings.Builder
	b.Grow(len(us))
	for i := 0; i < len(us); i++ {
		c := us[i]
		if c >= 0xD800 && c <= 0xDBFF && i+1 < len(us) {
			c2 := us[i+1]
			if c2 >= 0xDC00 && c2 <= 0xDFFF {
				b.WriteRune(rune(0x10000 + (uint32(c)-0xD800)<<10 + (uint32(c2) - 0xDC00)))
				i++
				continue
			}
		}
		if c >= 0xD800 && c <= 0xDFFF {
			b.WriteRune(0xFFFD)
			continue
		}
		b.WriteRune(rune(c))
	}
	return b.String()
}
