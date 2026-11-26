// Package nunjucks implements the nunjucks template engine, a rich
// jinja2-inspired templating language for Go.
//
// The package mirrors the semantics of the original JavaScript
// implementation, including the parts of JavaScript value semantics that are
// visible from templates: number formatting and coercion, loose and strict
// equality, truthiness, strings as sequences of UTF-16 code units, the methods
// of strings, arrays and objects, and the insertion order of object keys.
package nunjucks

// Value is a JavaScript value as seen by templates. It is one of Undefined,
// Null, Bool, Num, Str, SafeStr, *Arr, *Obj, *Func or *RegExp.
type Value interface {
	// typeName reports the JavaScript type name used by the typeof operator.
	typeName() string
}

// Undefined is the JavaScript undefined value.
type Undefined struct{}

// Null is the JavaScript null value.
type Null struct{}

// Bool is a JavaScript boolean.
type Bool bool

// Num is a JavaScript number.
type Num float64

// Str is a JavaScript primitive string.
type Str string

// SafeStr is a nunjucks runtime.SafeString: an object wrapping a string that
// autoescaping must leave alone. It behaves like a string for most purposes,
// but is an object to typeof and has no index properties.
type SafeStr struct{ S string }

func (Undefined) typeName() string { return "undefined" }
func (Null) typeName() string      { return "object" }
func (Bool) typeName() string      { return "boolean" }
func (Num) typeName() string       { return "number" }
func (Str) typeName() string       { return "string" }
func (SafeStr) typeName() string   { return "object" }
func (*Arr) typeName() string      { return "object" }
func (*Obj) typeName() string      { return "object" }
func (*Func) typeName() string     { return "function" }
func (*RegExp) typeName() string   { return "object" }

// The undefined and null singletons.
var (
	Undef = Undefined{}
	Nul   = Null{}
)

// isUndefined reports whether v is undefined.
func isUndefined(v Value) bool {
	_, ok := v.(Undefined)
	return ok
}

// isNull reports whether v is null.
func isNull(v Value) bool {
	_, ok := v.(Null)
	return ok
}

// isNullOrUndefined reports whether v is null or undefined.
func isNullOrUndefined(v Value) bool {
	switch v.(type) {
	case Null, Undefined:
		return true
	}
	return false
}

// isStringLike reports whether v is a string or a SafeString, matching
// lib.isString in the original (which uses Object.prototype.toString).
func isStringLike(v Value) bool {
	switch v.(type) {
	case Str, SafeStr:
		return true
	}
	return false
}

// isNumber reports whether v is a number.
func isNumber(v Value) bool {
	_, ok := v.(Num)
	return ok
}

// isBool reports whether v is a boolean.
func isBool(v Value) bool {
	_, ok := v.(Bool)
	return ok
}

// isObjectLike reports whether v is a plain object, matching lib.isObject.
func isObjectLike(v Value) bool {
	_, ok := v.(*Obj)
	return ok
}

// isArrayLike reports whether v is an array, matching lib.isArray.
func isArrayLike(v Value) bool {
	_, ok := v.(*Arr)
	return ok
}

// truthy applies the JavaScript truthiness rules to v. A nil value is
// undefined, which is falsy.
func truthy(v Value) bool {
	switch t := v.(type) {
	case nil:
		return false
	case Undefined:
		return false
	case Null:
		return false
	case Bool:
		return bool(t)
	case Num:
		n := float64(t)
		return n != 0 && n == n
	case Str:
		return len(t) > 0
	default:
		return true
	}
}

// strictEqual implements the JavaScript === operator.
func strictEqual(a, b Value) bool {
	switch x := a.(type) {
	case Undefined:
		_, ok := b.(Undefined)
		return ok
	case Null:
		_, ok := b.(Null)
		return ok
	case Bool:
		y, ok := b.(Bool)
		return ok && x == y
	case Num:
		y, ok := b.(Num)
		return ok && x == y
	case Str:
		y, ok := b.(Str)
		return ok && x == y
	default:
		if y, ok := b.(SafeStr); ok {
			z, ok := a.(SafeStr)
			return ok && z.S == y.S
		}
		return a == b
	}
}

// looseEqual implements the JavaScript == operator.
func looseEqual(a, b Value) bool {
	ta, tb := jsTypeOf(a), jsTypeOf(b)
	if ta == tb {
		return strictEqual(a, b)
	}
	if (ta == typeNull && tb == typeUndefined) || (ta == typeUndefined && tb == typeNull) {
		return true
	}
	switch {
	case ta == typeNumber && tb == typeString:
		return numEqString(float64(a.(Num)), b.(Str))
	case ta == typeString && tb == typeNumber:
		return numEqString(float64(b.(Num)), a.(Str))
	case ta == typeBoolean:
		return looseEqual(Num(boolToNum(a.(Bool))), b)
	case tb == typeBoolean:
		return looseEqual(a, Num(boolToNum(b.(Bool))))
	case ta == typeObject || ta == typeFunction:
		return looseEqual(toPrimitive(a), b)
	case tb == typeObject || tb == typeFunction:
		return looseEqual(a, toPrimitive(b))
	}
	return false
}

// numEqString compares a number with a string by converting the string.
func numEqString(n float64, s Str) bool {
	m, _ := toNumber(s)
	return n == m
}

// toPrimitive converts objects to their primitive value, which for templates
// means the string form of arrays, objects and SafeStrings.
func toPrimitive(v Value) Value {
	switch t := v.(type) {
	case *Arr:
		if len(t.Items) == 0 {
			return Str("")
		}
		if len(t.Items) == 1 {
			return toPrimitive(t.Items[0])
		}
		return Str(toString(t))
	case *Obj:
		return Str("[object Object]")
	case SafeStr:
		return Str(t.S)
	case *RegExp:
		return Str(t.String())
	case *Func:
		return Str(toString(t))
	default:
		return v
	}
}
