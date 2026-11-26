package jinja

import (
	"math"
	"math/big"
)

// Value is a Python value as templates see it.
type Value interface{ value() }

type noneT struct{}
type boolT bool
type intT struct{ n *big.Int }
type floatT float64
type complexT struct{ re, im float64 }
type strT struct {
	s   string
	esc bool // Markup: has __html__
}
type listT struct{ items []Value }
type tupleT struct{ items []Value }
type bytesT struct{ b string }
type setT struct{ items []Value }

func (noneT) value()    {}
func (boolT) value()    {}
func (intT) value()     {}
func (floatT) value()   {}
func (complexT) value() {}
func (strT) value()     {}
func (bytesT) value()   {}
func (setT) value()     {}
func (*listT) value()   {}
func (tupleT) value()   {}

// missing is the internal sentinel for "not present".
type missingT struct{}

func (missingT) value() {}

var (
	noneV    = noneT{}
	missingV = Value(missingT{})
	falsV    = Value(boolT(false))
	truV     = Value(boolT(true))
)

// None returns the Python None value.
func None() Value { return noneV }

// Bool returns a Python bool.
func Bool(b bool) Value { return boolT(b) }

// Int returns a Python int.
func Int(i int64) Value {
	return intT{n: big.NewInt(i)}
}

// BigInt returns a Python int with an arbitrary magnitude.
func BigInt(i *big.Int) Value { return intT{n: i} }

// Float returns a Python float.
func Float(f float64) Value { return floatT(f) }

// Str returns a Python str.
func Str(s string) Value { return strT{s: s} }

// Markup returns a Markup value holding the text as given.
func Markup(s string) Value { return strT{s: s, esc: true} }

// List returns a Python list.
func List(items ...Value) Value {
	l := &listT{items: make([]Value, len(items))}
	copy(l.items, items)
	return l
}

// Tuple returns a Python tuple.
func Tuple(items ...Value) Value {
	t := tupleT{items: make([]Value, len(items))}
	copy(t.items, items)
	return t
}

func mkStr(s string) Value     { return strT{s: s} }
func mkMk(s string) Value      { return strT{s: s, esc: true} }
func mkInt(n *big.Int) Value   { return intT{n: n} }
func newInt(i int64) Value     { return intT{n: big.NewInt(i)} }
func intFromBool(b bool) Value { return newInt(b2i(b)) }

// isNone reports whether the value is None.
func isNone(v Value) bool {
	if v == nil {
		return true
	}
	_, ok := v.(noneT)
	return ok
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// smallIntCache caches small integers the way CPython does.
var smallIntCache [257]intT

func init() {
	for i := 0; i <= 256; i++ {
		smallIntCache[i] = intT{n: big.NewInt(int64(i))}
	}
}

func smallInt(i int64) Value {
	if i >= 0 && i <= 256 {
		return smallIntCache[i]
	}
	return intT{n: big.NewInt(i)}
}

// TypeName returns type(value).__name__.
func TypeName(v Value) string {
	switch x := v.(type) {
	case noneT:
		return "NoneType"
	case boolT:
		return "bool"
	case intT:
		return "int"
	case floatT:
		return "float"
	case complexT:
		return "complex"
	case strT:
		if x.esc {
			return "Markup"
		}
		return "str"
	case *listT:
		return "list"
	case tupleT:
		return "tuple"
	case bytesT:
		return "bytes"
	case setT:
		return "set"
	case *Dict:
		return "dict"
	case *undefinedT:
		return x.cls
	case *macroT:
		return "Macro"
	case *loopT:
		return "LoopContext"
	case *namespaceT:
		return "Namespace"
	case *cyclerT:
		return "Cycler"
	case *joinerT:
		return "Joiner"
	case *moduleT:
		return "TemplateModule"
	case rangeT:
		return "range"
	case viewT:
		return x.typeName
	case *genT:
		return x.typeName
	case *classT:
		return "type"
	case *blockRefT:
		return "BlockReference"
	case *templateRefT:
		return "TemplateReference"
	case *pyFuncT:
		if x.builtin {
			return "builtin_function_or_method"
		}
		return "function"
	case *lazyJoinT:
		return "str"
	case *sandboxFormatT:
		// the sandbox wraps str.format in a plain function
		return "function"
	case *boundMethodT:
		// a method bound to a value: builtin values like str.upper
		// have builtin methods, plain classes like LoopContext have
		// bound methods
		if x.bound {
			return "method"
		}
		return "builtin_function_or_method"
	case *groupTupleT:
		return "_GroupTuple"
	}
	return "object"
}

// typeRepr implements jinja's object_type_repr: for recognized
// singletons the name, otherwise "module.Name object".
func typeRepr(v Value) string {
	switch v.(type) {
	case noneT:
		return "None"
	}
	name := TypeName(v)
	switch TypeName(v) {
	case "bool", "int", "float", "complex", "str", "list", "tuple", "dict", "range",
		"NoneType", "dict_items", "dict_keys", "dict_values", "generator",
		"list_reverseiterator":
		return name + " object"
	}
	switch v.(type) {
	case *macroT:
		return "jinja2.runtime.Macro object"
	case *loopT:
		return "jinja2.runtime.LoopContext object"
	case *namespaceT:
		return "jinja2.utils.Namespace object"
	case *cyclerT:
		return "jinja2.utils.Cycler object"
	case *joinerT:
		return "jinja2.utils.Joiner object"
	case *moduleT:
		return "jinja2.environment.TemplateModule object"
	case *blockRefT:
		return "jinja2.runtime.BlockReference object"
	case *templateRefT:
		return "jinja2.runtime.TemplateReference object"
	}
	return name + " object"
}

// Truthy implements Python's bool().
func Truthy(v Value) (bool, error) {
	switch x := v.(type) {
	case noneT:
		return false, nil
	case boolT:
		return bool(x), nil
	case intT:
		return x.n.Sign() != 0, nil
	case floatT:
		return x != 0 && !math.IsNaN(float64(x)), nil
	case complexT:
		return x.re != 0 || x.im != 0, nil
	case strT:
		return x.s != "", nil
	case *listT:
		return len(x.items) != 0, nil
	case tupleT:
		return len(x.items) != 0, nil
	case *Dict:
		return x.Len() != 0, nil
	case *undefinedT:
		return false, x.strictFail()
	case rangeT:
		return x.length() != 0, nil
	case *loopT:
		return true, nil
	case viewT:
		return len(x.items()) != 0, nil
	case *macroT, *namespaceT, *cyclerT, *joinerT, *moduleT, *genT,
		*classT, *pyFuncT, *blockRefT, *templateRefT, *lazyJoinT:
		return true, nil
	}
	return true, nil
}

// isNumber reports whether the value is part of the numeric tower
// (bool/int/float/complex).
func isNumber(v Value) bool {
	switch v.(type) {
	case boolT, intT, floatT, complexT:
		return true
	}
	return false
}

func isUndefined(v Value) bool {
	_, ok := v.(*undefinedT)
	return ok
}

func isStr(v Value) bool {
	_, ok := v.(strT)
	return ok
}

// asBig extracts an integer value from bool/int, or an integral float.
func asBig(v Value) (*big.Int, bool) {
	switch x := v.(type) {
	case boolT:
		return big.NewInt(b2i(bool(x))), true
	case intT:
		return x.n, true
	case floatT:
		if f := float64(x); f == math.Trunc(f) && !math.IsInf(f, 0) && !math.IsNaN(f) {
			bi, _ := big.NewFloat(f).Int(nil)
			return bi, true
		}
	}
	return nil, false
}

// asIntBig reads an int or bool operand.  Python's arithmetic treats a
// float as a float even when its value is integral, so operators pick
// their int paths by type, never by value.
func asIntBig(v Value) (*big.Int, bool) {
	switch x := v.(type) {
	case boolT:
		return big.NewInt(b2i(bool(x))), true
	case intT:
		return x.n, true
	}
	return nil, false
}

func asFloat(v Value) (float64, bool) {
	switch x := v.(type) {
	case boolT:
		return float64(b2i(bool(x))), true
	case intT:
		f, ok := bigToFloat(x.n)
		return f, ok
	case floatT:
		return float64(x), true
	}
	return 0, false
}

func bigToFloat(n *big.Int) (float64, bool) {
	f, acc := big.NewFloat(0).SetInt(n).Float64()
	if acc == big.Below || acc == big.Above {
		return 0, false
	}
	return f, true
}

// cmpIntFloat compares an arbitrary precision integer with a float
// exactly the way CPython does.
func cmpIntFloat(x *big.Int, f float64) (int, bool) {
	if math.IsNaN(f) {
		return 0, false
	}
	if math.IsInf(f, 1) {
		return -1, true
	}
	if math.IsInf(f, -1) {
		return 1, true
	}
	mant := math.Float64bits(f)
	exp := int(mant&0x7ff0000000000000>>52) - 1075
	mant &= 0x000fffffffffffff
	if exp == -1075 { // subnormal or zero
		if mant == 0 {
			return x.Sign(), true
		}
	} else {
		mant |= 0x0010000000000000
	}
	var m big.Int
	m.SetUint64(mant)
	if exp >= 0 {
		var scaled big.Int
		scaled.Lsh(&m, uint(exp))
		return x.Cmp(&scaled), true
	}
	var xs big.Int
	xs.Lsh(x, uint(-exp))
	return xs.Cmp(&m), true
}

// intToFloat converts an int to float, raising OverflowError when too big.
func intToFloat(n *big.Int) (float64, *Error) {
	f, acc := big.NewFloat(0).SetInt(n).Float64()
	if acc == big.Below || acc == big.Above {
		return 0, overflowError("int too large to convert to float")
	}
	return f, nil
}

// floatIsInt reports whether f is a finite integral value.
func floatIsInt(f float64) bool {
	return !math.IsInf(f, 0) && !math.IsNaN(f) && f == math.Trunc(f)
}
