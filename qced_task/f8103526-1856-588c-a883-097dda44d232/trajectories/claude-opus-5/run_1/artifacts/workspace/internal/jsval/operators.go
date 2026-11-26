package jsval

import (
	"math"

	"github.com/mozilla/nunjucks/internal/jserr"
)

// Add implements the JavaScript + operator: when either operand becomes a
// string the result is a concatenation, otherwise the operands are added as
// numbers.
func Add(a, b Value) Value {
	pa, pb := ToPrimitive(a), ToPrimitive(b)
	sa, aIsStr := pa.(string)
	sb, bIsStr := pb.(string)
	if aIsStr || bIsStr {
		if !aIsStr {
			sa = ToString(pa)
		}
		if !bIsStr {
			sb = ToString(pb)
		}
		return sa + sb
	}
	return ToNumber(pa) + ToNumber(pb)
}

// Sub implements the - operator.
func Sub(a, b Value) Value { return ToNumber(a) - ToNumber(b) }

// Mul implements the * operator.
func Mul(a, b Value) Value { return ToNumber(a) * ToNumber(b) }

// Div implements the / operator.
func Div(a, b Value) Value { return ToNumber(a) / ToNumber(b) }

// Mod implements the % operator, whose result takes the sign of the dividend.
func Mod(a, b Value) Value { return math.Mod(ToNumber(a), ToNumber(b)) }

// FloorDiv implements Math.floor(a / b), the // operator of the templates.
func FloorDiv(a, b Value) Value { return math.Floor(ToNumber(a) / ToNumber(b)) }

// Pow implements Math.pow, the ** operator of the templates.
func Pow(a, b Value) Value {
	base, exp := ToNumber(a), ToNumber(b)
	if math.IsInf(exp, 0) && (base == 1 || base == -1) {
		return math.NaN()
	}
	return math.Pow(base, exp)
}

// Neg implements unary minus.
func Neg(a Value) Value { return -ToNumber(a) }

// Pos implements unary plus.
func Pos(a Value) Value { return ToNumber(a) }

// Concat implements the ~ operator, which forces a string concatenation.
func Concat(a, b Value) Value { return ToString(a) + "" + ToString(b) }

// compareStrings compares two strings by UTF-16 code unit, the order the
// relational operators use.
func compareStrings(a, b string) int {
	if isASCII(a) && isASCII(b) {
		switch {
		case a < b:
			return -1
		case a > b:
			return 1
		}
		return 0
	}
	ua, ub := u16Units(a), u16Units(b)
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			if ua[i] < ub[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(ua) < len(ub):
		return -1
	case len(ua) > len(ub):
		return 1
	}
	return 0
}

// localeCompare orders two strings the way String.prototype.localeCompare
// does: letters are ordered by their lower case form first, and a lower case
// letter comes before the same letter in upper case.
func localeCompare(a, b string) int {
	if c := compareStrings(ToLowerJS(a), ToLowerJS(b)); c != 0 {
		return c
	}
	return -compareStrings(a, b)
}

// relational applies one of <, >, <= and >= to two values.
func relational(a, b Value, op string) bool {
	pa, pb := ToPrimitive(a), ToPrimitive(b)
	if sa, ok := pa.(string); ok {
		if sb, ok2 := pb.(string); ok2 {
			c := compareStrings(sa, sb)
			switch op {
			case "<":
				return c < 0
			case ">":
				return c > 0
			case "<=":
				return c <= 0
			default:
				return c >= 0
			}
		}
	}
	na, nb := ToNumber(pa), ToNumber(pb)
	if math.IsNaN(na) || math.IsNaN(nb) {
		return false
	}
	switch op {
	case "<":
		return na < nb
	case ">":
		return na > nb
	case "<=":
		return na <= nb
	default:
		return na >= nb
	}
}

// LessThan implements the < operator.
func LessThan(a, b Value) bool { return relational(a, b, "<") }

// GreaterThan implements the > operator.
func GreaterThan(a, b Value) bool { return relational(a, b, ">") }

// LessOrEqual implements the <= operator.
func LessOrEqual(a, b Value) bool { return relational(a, b, "<=") }

// GreaterOrEqual implements the >= operator.
func GreaterOrEqual(a, b Value) bool { return relational(a, b, ">=") }

// StrictEquals implements the === operator.
func StrictEquals(a, b Value) bool {
	switch x := a.(type) {
	case undefinedType:
		return IsUndefined(b)
	case nullType:
		return IsNull(b)
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case float64:
		y, ok := b.(float64)
		return ok && x == y
	case string:
		y, ok := b.(string)
		return ok && x == y
	}
	return a == b
}

// LooseEquals implements the == operator.
func LooseEquals(a, b Value) bool {
	for {
		ta, tb := valueClass(a), valueClass(b)
		if ta == tb {
			return StrictEquals(a, b)
		}
		switch {
		case ta == classNull && tb == classUndefined, ta == classUndefined && tb == classNull:
			return true
		case ta == classNumber && tb == classString:
			b = ToNumber(b)
		case ta == classString && tb == classNumber:
			a = ToNumber(a)
		case ta == classBool:
			a = ToNumber(a)
		case tb == classBool:
			b = ToNumber(b)
		case ta == classObject && (tb == classNumber || tb == classString):
			a = ToPrimitive(a)
		case tb == classObject && (ta == classNumber || ta == classString):
			b = ToPrimitive(b)
		default:
			return false
		}
	}
}

type valueKind int

const (
	classUndefined valueKind = iota
	classNull
	classBool
	classNumber
	classString
	classObject
)

func valueClass(v Value) valueKind {
	switch v.(type) {
	case undefinedType:
		return classUndefined
	case nullType:
		return classNull
	case bool:
		return classBool
	case float64:
		return classNumber
	case string:
		return classString
	}
	return classObject
}

// InOperator implements the "in" operator of the templates.
func InOperator(key, val Value) Value {
	switch v := val.(type) {
	case *Array:
		return IndexOfValue(v.Items, key, 0) != -1
	case string:
		return U16IndexOf(v, ToString(key), 0) != -1
	case *Object:
		return v.Has(PropertyKey(key))
	}
	jserr.Throwf("Cannot use \"in\" operator to search for \"%s\" in unexpected types.", ToString(key))
	return nil
}

// IndexOfValue returns the index of the first element strictly equal to
// search, starting at from, or -1.
func IndexOfValue(items []Value, search Value, from int) int {
	if from < 0 {
		from += len(items)
		if from < 0 {
			from = 0
		}
	}
	for i := from; i < len(items); i++ {
		if StrictEquals(items[i], search) {
			return i
		}
	}
	return -1
}
