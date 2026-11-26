// Package jsval implements the JavaScript value semantics that nunjucks
// templates observe: the set of value types, their conversions, operators,
// property access and the key order of objects.
//
// A Value is one of:
//
//	Undefined          the JavaScript undefined value
//	Null               the JavaScript null value
//	bool               a boolean
//	float64            a number
//	string             a string (UTF-8 encoded, measured in UTF-16 code units)
//	*SafeString        a string that must not be autoescaped
//	*Array             an array
//	*Object            an object with JavaScript key order
//	*Function          a callable
//	*RegExp            a regular expression
package jsval

import "fmt"

// Value is any JavaScript value.
type Value = any

type undefinedType struct{}

type nullType struct{}

// Undefined and Null are the two JavaScript empty values.
var (
	Undefined Value = undefinedType{}
	Null      Value = nullType{}
)

// IsUndefined reports whether v is the undefined value.
func IsUndefined(v Value) bool {
	_, ok := v.(undefinedType)
	return ok
}

// IsNull reports whether v is the null value.
func IsNull(v Value) bool {
	_, ok := v.(nullType)
	return ok
}

// IsNullish reports whether v is null or undefined.
func IsNullish(v Value) bool {
	return IsUndefined(v) || IsNull(v)
}

// SafeString is a string that is already safe for output; autoescaping skips
// it. It mirrors the SafeString object of the JavaScript runtime, which is an
// object and therefore always truthy.
type SafeString struct {
	Val string
}

// NewSafeString returns a SafeString holding val.
func NewSafeString(val string) *SafeString {
	return &SafeString{Val: val}
}

// String returns the wrapped string.
func (s *SafeString) String() string { return s.Val }

// Array is a JavaScript array.
type Array struct {
	Items []Value
}

// NewArray returns an array holding items.
func NewArray(items ...Value) *Array {
	if items == nil {
		items = []Value{}
	}
	return &Array{Items: items}
}

// Len returns the number of elements of the array.
func (a *Array) Len() int { return len(a.Items) }

// Get returns the element at index i, or undefined when i is out of range.
func (a *Array) Get(i int) Value {
	if i < 0 || i >= len(a.Items) {
		return Undefined
	}
	return a.Items[i]
}

// Push appends values to the array.
func (a *Array) Push(vals ...Value) {
	a.Items = append(a.Items, vals...)
}

// Function is a callable JavaScript value. Fn receives the value of "this" and
// the call arguments.
type Function struct {
	// Name is the function name, used when a function is converted to a string.
	Name string
	// Length is the number of arguments the function declares, the value of
	// its length property.
	Length int
	// Fn performs the call.
	Fn func(this Value, args []Value) Value
}

// NewFunction returns a function value with the given name.
func NewFunction(name string, fn func(this Value, args []Value) Value) *Function {
	return &Function{Name: name, Fn: fn}
}

// NewFunctionOfLength returns a function value that announces the number of
// arguments it declares.
func NewFunctionOfLength(name string, length int, fn func(this Value, args []Value) Value) *Function {
	return &Function{Name: name, Length: length, Fn: fn}
}

// Call invokes the function.
func (f *Function) Call(this Value, args ...Value) Value {
	return f.Fn(this, args)
}

// Arg returns the i'th argument or undefined when it was not passed.
func Arg(args []Value, i int) Value {
	if i < 0 || i >= len(args) {
		return Undefined
	}
	return args[i]
}

// Typeof implements the JavaScript typeof operator.
func Typeof(v Value) string {
	switch v.(type) {
	case undefinedType:
		return "undefined"
	case nullType:
		return "object"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case *Function:
		return "function"
	case *SafeString, *Array, *Object, *RegExp:
		return "object"
	}
	panic(fmt.Sprintf("jsval: unknown value type %T", v))
}

// IsArray reports whether v is an array, like lib.isArray does.
func IsArray(v Value) bool {
	_, ok := v.(*Array)
	return ok
}

// IsString reports whether v is a primitive string, like lib.isString does.
func IsString(v Value) bool {
	_, ok := v.(string)
	return ok
}

// IsPlainObject reports whether v is an object, like lib.isObject does: it is
// true for objects but not for arrays, functions or SafeStrings.
func IsPlainObject(v Value) bool {
	_, ok := v.(*Object)
	return ok
}

// IsFunction reports whether v is callable, like lib.isFunction does.
func IsFunction(v Value) bool {
	_, ok := v.(*Function)
	return ok
}
