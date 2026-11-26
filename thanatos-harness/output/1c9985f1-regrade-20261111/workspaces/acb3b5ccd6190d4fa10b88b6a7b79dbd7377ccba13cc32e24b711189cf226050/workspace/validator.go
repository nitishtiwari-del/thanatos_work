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

// Package validator is the Go port of validator.js, a library of string
// validators and sanitizers. It validates and sanitizes strings only, and it
// keeps the original library's behaviour exactly, including the behaviour the
// original inherits from JavaScript itself: strings are sequences of UTF-16
// code units, numbers are IEEE-754 doubles printed the way JavaScript prints
// them, and dates are parsed by the grammar JavaScript's own Date uses.
//
// The package offers two ways to reach the library.
//
// The typed functions, one for every validator and sanitizer, take a string
// and the options the original takes, and return a Go value:
//
//	validator.IsEmail("foo@bar.com")                                   // true
//	validator.IsURL("https://example.com/path", validator.RequireTLD(false))
//	validator.NormalizeEmail("FOO@GMAIL.COM")                          // "foo@gmail.com", true
//
// The options of a function are set with Option values. Only the keys an
// Option sets are sent to the validator, so the library's own defaults apply
// to every option left out, exactly as they do for an option object without
// those keys.
//
// The dynamic interface, Call, Get and Names, reaches the library the way the
// original's own command line does: by property name, with arguments and
// results as Values. It is the interface the cmd/validator command is built
// over, and it is the one to use for the parts of the library a Go signature
// cannot spell, such as an option object that is not an object at all.
package validator

import (
	"math"
	"math/big"

	"github.com/validatorjs/validator/internal/jsvalue"
	"github.com/validatorjs/validator/internal/vjs"
)

// Version is the library's version, the same string the original exports.
const Version = vjs.Version

// Value is a value of the library's own world: the undefined and null of the
// original's language, its booleans, numbers, strings, big integers, dates,
// regular expressions, arrays, plain objects, functions and thrown errors.
//
// The Kind field says which of those a Value is, and the field holding its
// content depends on the kind:
//
//	Undefined, Null                 nothing
//	Boolean                         Bool
//	Number                          Num
//	String                          Str, the UTF-16 code units
//	BigInt                          Big
//	Date                            Time, the milliseconds since the epoch
//	RegExp                          Re
//	Array                           Arr
//	PlainObject                     Obj
//	Function                        Fn
//	Err                             Thrown
type Value = jsvalue.Value

// Kind is the kind of a Value.
type Kind = jsvalue.Kind

// The kinds of Value.
const (
	Undefined   = jsvalue.Undefined
	Null        = jsvalue.Null
	Boolean     = jsvalue.Boolean
	Number      = jsvalue.Number
	String      = jsvalue.String
	BigInt      = jsvalue.BigInt
	Symbol      = jsvalue.Symbol
	RegExp      = jsvalue.RegExp
	Date        = jsvalue.Date
	Array       = jsvalue.Array
	PlainObject = jsvalue.PlainObject
	Function    = jsvalue.Function
	Err         = jsvalue.Err
)

// Thrown is a value the library raises instead of returning one, the way the
// original throws: a name and a message, character for character as the
// original writes them. It is also a Go error.
type Thrown = jsvalue.Thrown

// Names returns the library's property names, in the order the library
// exports them: every validator, every sanitizer, the locale lists and the
// version.
func Names() []string { return vjs.PropertyNames() }

// Get returns the value of the library's property named name, which is not a
// function: the version string, a locale list, or the alias of a function.
// It reports whether the library has the property.
func Get(name string) (Value, error) { return vjs.Lookup(name) }

// Call calls the library's function named name with the arguments given, the
// way the original's own validator[name](...args) does.
//
// The arguments are Values; the constructors of this package (StringValue,
// NumberValue, …) build them, and the result is a Value of the same world. A
// value the library raises comes back as a *Thrown, which is also a Go error,
// and a name the library does not have as an error naming it.
func Call(name string, args ...Value) (Value, error) { return vjs.Call(name, args) }

// The constructors of Value. Each builds the value of the original's language
// its name says.

// UndefinedValue is the original's undefined.
func UndefinedValue() Value { return Value{Kind: Undefined} }

// NullValue is the original's null.
func NullValue() Value { return Value{Kind: Null} }

// BoolValue is a boolean of the original's language.
func BoolValue(b bool) Value { return jsvalue.BoolValue(b) }

// NumberValue is a number of the original's language: an IEEE-754 double,
// which also holds NaN and the infinities.
func NumberValue(f float64) Value { return jsvalue.NumberValue(f) }

// StringValue is a string of the original's language, given as UTF-8 text
// and held as its UTF-16 code units.
func StringValue(s string) Value { return jsvalue.StringValueStr(s) }

// BigIntValue is a BigInt of the original's language.
func BigIntValue(i *big.Int) Value { return jsvalue.BigIntValue(i) }

// DateValue is a date of the original's language, given as the milliseconds
// since the epoch; a NaN is the Invalid Date.
func DateValue(ms float64) Value { return jsvalue.DateValue(ms) }

// RegexpValue is a regular expression of the original's language. Its
// pattern is parsed by the dialect the original's own regular expressions
// use; an error reports a pattern or a flag the dialect rejects, with the
// message the original's runtime writes.
func RegexpValue(source, flags string) (Value, error) {
	r, err := jsvalue.NewRegexp(jsvalue.ToUnits(source), jsvalue.ToUnits(flags))
	if err != nil {
		return Value{}, err
	}
	return jsvalue.RegexpValue(r), nil
}

// ArrayValue is an array of the original's language.
func ArrayValue(items []Value) Value { return jsvalue.ArrayValue(items) }

// ObjectValue is a plain object of the original's language, built from the
// keys and values given, in the order given, which is the order the original
// enumerates them in.
func ObjectValue(keys []string, values []Value) Value {
	o := jsvalue.NewObject()
	for i, k := range keys {
		o.SetStr(k, values[i])
	}
	return jsvalue.ObjectValue(o)
}

// NaN is the number the original calls NaN.
func NaN() Value { return jsvalue.NumberValue(math.NaN()) }

// Infinity is the number the original calls Infinity.
func Infinity() Value { return jsvalue.NumberValue(math.Inf(1)) }

// NegativeInfinity is the number the original calls -Infinity.
func NegativeInfinity() Value { return jsvalue.NumberValue(math.Inf(-1)) }

// NegativeZero is the number the original calls -0.
func NegativeZero() Value { return jsvalue.NumberValue(math.Copysign(0, -1)) }

// ValueString returns the string a Value holds, or "" when it holds none.
func ValueString(v Value) string { return jsvalue.ToString(v.Str) }

// ValueNumber returns the number a Value holds, with the NaN of the original's
// language for a value that is not a number.
func ValueNumber(v Value) float64 {
	if v.Kind != Number {
		return math.NaN()
	}
	return v.Num
}

// ValueBool returns the boolean a Value holds, or false when it holds none.
func ValueBool(v Value) bool { return v.Kind == Boolean && v.Bool }

// Object is a plain object of the original's language: keys in the order they
// were added, the order the original enumerates them in.
type Object = jsvalue.Object

// NewObject returns an empty object.
func NewObject() *Object { return jsvalue.NewObject() }

// Option sets keys of the option object of a validator or a sanitizer. The
// library applies its own default to every key an option object does not
// have, so only the keys an Option sets are written: a function called with
// no Option at all is a function called with an option object with no keys.
type Option func(o *Object)

// Set sets one option key to any value of the original's language, for the
// options a typed setter does not spell: an array of regular expressions for
// a host list, for instance.
func Set(key string, v Value) Option {
	return func(o *Object) { o.SetStr(key, v) }
}

// SetBool sets one option key to a boolean.
func SetBool(key string, v bool) Option {
	return func(o *Object) { o.SetStr(key, jsvalue.BoolValue(v)) }
}

// SetString sets one option key to a string.
func SetString(key string, v string) Option {
	return func(o *Object) { o.SetStr(key, jsvalue.StringValueStr(v)) }
}

// SetNumber sets one option key to a number.
func SetNumber(key string, v float64) Option {
	return func(o *Object) { o.SetStr(key, jsvalue.NumberValue(v)) }
}

// SetStrings sets one option key to an array of strings.
func SetStrings(key string, v ...string) Option {
	items := make([]Value, 0, len(v))
	for _, s := range v {
		items = append(items, jsvalue.StringValueStr(s))
	}
	return func(o *Object) { o.SetStr(key, jsvalue.ArrayValue(items)) }
}

// options builds the option object the Options given describe, or returns nil
// for none, which is an option object the library does not have at all.
func options(opts []Option) *Object {
	if len(opts) == 0 {
		return nil
	}
	o := jsvalue.NewObject()
	for _, opt := range opts {
		opt(o)
	}
	return o
}

// optionValue returns the value of the option object built from opts, which
// is undefined when no option is given.
func optionValue(opts []Option) Value {
	if len(opts) == 0 {
		return Value{Kind: Undefined}
	}
	return jsvalue.ObjectValue(options(opts))
}

// callString calls the library's function named name with the string s and
// the option object the Options build, and reports the boolean it returns.
func callString(name, s string, opts []Option) bool {
	result, err := Call(name, jsvalue.StringValueStr(s), optionValue(opts))
	if err != nil {
		return false
	}
	return result.Kind == Boolean && result.Bool
}

// callStringArg calls the library's function named name with the string s
// and a second string argument, which is undefined when the caller gave
// none, and reports the boolean it returns.
func callStringArg(name, s, arg string, has bool) bool {
	second := UndefinedValue()
	if has {
		second = jsvalue.StringValueStr(arg)
	}
	result, err := Call(name, jsvalue.StringValueStr(s), second)
	if err != nil {
		return false
	}
	return result.Kind == Boolean && result.Bool
}

// callLocale calls the library's function named name with the string s, the
// locale and the option object the Options build, and reports the boolean it
// returns.
func callLocale(name, s, locale string, opts []Option) bool {
	result, err := Call(name, jsvalue.StringValueStr(s), jsvalue.StringValueStr(locale), optionValue(opts))
	if err != nil {
		return false
	}
	return result.Kind == Boolean && result.Bool
}

// callList calls the library's function named name with the arguments given,
// and reports the boolean it returns.
func callList(name string, args []jsvalue.Value) bool {
	result, err := Call(name, args...)
	if err != nil {
		return false
	}
	return result.Kind == Boolean && result.Bool
}

// callTwo calls the library's function named name with the two values given
// and reports the boolean it returns.
func callTwo(name string, a, b jsvalue.Value) bool {
	result, err := Call(name, a, b)
	if err != nil {
		return false
	}
	return result.Kind == Boolean && result.Bool
}

// firstString reports the first string of the list and whether it is there.
func firstString(v []string) (string, bool) {
	if len(v) == 0 {
		return "", false
	}
	return v[0], true
}
