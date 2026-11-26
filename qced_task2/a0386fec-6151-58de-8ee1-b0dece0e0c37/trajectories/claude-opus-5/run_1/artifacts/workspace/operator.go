package twig

import (
	"math"
	"strings"
)

// operatorLookup fills in the precedence and associativity of an operator.
func operatorLookup(operator string, token *exprToken) *exprToken {
	switch operator {
	case "..":
		token.precedence = 20
		token.assoc = assocLeftToRight
	case ",":
		token.precedence = 18
		token.assoc = assocLeftToRight
	case "?:", "?", ":":
		token.precedence = 16
		token.assoc = assocRightToLeft
	case "??":
		token.precedence = 15
		token.assoc = assocRightToLeft
	case "or":
		token.precedence = 14
		token.assoc = assocLeftToRight
	case "and":
		token.precedence = 13
		token.assoc = assocLeftToRight
	case "b-or":
		token.precedence = 12
		token.assoc = assocLeftToRight
	case "b-xor":
		token.precedence = 11
		token.assoc = assocLeftToRight
	case "b-and":
		token.precedence = 10
		token.assoc = assocLeftToRight
	case "==", "!=", "<=>":
		token.precedence = 9
		token.assoc = assocLeftToRight
	case "<", "<=", ">", ">=", "not in", "in", "matches", "starts with", "ends with":
		token.precedence = 8
		token.assoc = assocLeftToRight
	case "~", "+", "-":
		token.precedence = 6
		token.assoc = assocLeftToRight
	case "//", "**", "*", "/", "%":
		token.precedence = 5
		token.assoc = assocLeftToRight
	case "not":
		token.precedence = 3
		token.assoc = assocRightToLeft
	default:
		throwTwig("Failed to lookup operator: " + operator + " is an unknown operator.")
	}

	token.operator = operator
	return token
}

// operatorParse applies an operator to the top of the value stack.
func operatorParse(st *parseState, operator string, stack *[]jsValue) {
	var a, b, c jsValue
	a, b, c = undefined, undefined, undefined

	if operator == "?" {
		c = popValue(stack)
	}

	b = popValue(stack)
	if operator != "not" {
		a = popValue(stack)
	}

	if operator != "in" && operator != "not in" && operator != "??" {
		if truthy(a) {
			if arr, ok := a.(*jsArr); ok {
				a = float64(arr.Len())
			}
		}
		if operator != "?" && truthy(b) {
			if arr, ok := b.(*jsArr); ok {
				b = float64(arr.Len())
			}
		}
	}

	var re *jsRegexp
	if operator == "matches" {
		if s, ok := b.(string); ok && s != "" {
			re = parseRegexLiteral(s)
		}
	}

	switch operator {
	case ":":
		// Ignored.

	case "??":
		if isUndef(a) {
			a = b
			b = c
			c = undefined
		}
		if !isNullish(a) {
			*stack = append(*stack, a)
		} else {
			*stack = append(*stack, b)
		}

	case "?:":
		if boolval(a) {
			*stack = append(*stack, a)
		} else {
			*stack = append(*stack, b)
		}

	case "?":
		if isUndef(a) {
			a = b
			b = c
			c = undefined
		}
		if boolval(a) {
			*stack = append(*stack, b)
		} else {
			*stack = append(*stack, c)
		}

	case "+":
		*stack = append(*stack, jsParseFloat(a)+jsParseFloat(b))
	case "-":
		*stack = append(*stack, jsParseFloat(a)-jsParseFloat(b))
	case "*":
		*stack = append(*stack, jsParseFloat(a)*jsParseFloat(b))
	case "/":
		*stack = append(*stack, jsParseFloat(a)/jsParseFloat(b))
	case "//":
		*stack = append(*stack, math.Floor(jsParseFloat(a)/jsParseFloat(b)))
	case "%":
		*stack = append(*stack, math.Mod(jsParseFloat(a), jsParseFloat(b)))

	case "~":
		left := ""
		if !isNullish(a) {
			left = toStringValue(a)
		}
		right := ""
		if !isNullish(b) {
			right = toStringValue(b)
		}
		*stack = append(*stack, left+right)

	case "not", "!":
		*stack = append(*stack, !boolval(b))

	case "<=>":
		switch {
		case strictEquals(a, b):
			*stack = append(*stack, float64(0))
		case jsLess(a, b):
			*stack = append(*stack, float64(-1))
		default:
			*stack = append(*stack, float64(1))
		}

	case "<":
		*stack = append(*stack, jsLess(a, b))
	case "<=":
		*stack = append(*stack, jsLessEqual(a, b))
	case ">":
		*stack = append(*stack, jsGreater(a, b))
	case ">=":
		*stack = append(*stack, jsGreaterEqual(a, b))
	case "===":
		*stack = append(*stack, strictEquals(a, b))
	case "==":
		*stack = append(*stack, looseEquals(a, b))
	case "!==":
		*stack = append(*stack, !strictEquals(a, b))
	case "!=":
		*stack = append(*stack, !looseEquals(a, b))

	case "or":
		*stack = append(*stack, boolval(a) || boolval(b))
	case "and":
		*stack = append(*stack, boolval(a) && boolval(b))
	case "b-or":
		*stack = append(*stack, float64(toInt32(a)|toInt32(b)))
	case "b-xor":
		*stack = append(*stack, float64(toInt32(a)^toInt32(b)))
	case "b-and":
		*stack = append(*stack, float64(toInt32(a)&toInt32(b)))

	case "**":
		*stack = append(*stack, ieee754Pow(toNumber(a), toNumber(b)))

	case "not in":
		*stack = append(*stack, notContainment(containment(a, b)))
	case "in":
		*stack = append(*stack, containment(a, b))

	case "matches":
		if re == nil {
			switch b.(type) {
			case nil:
				panic(typeError("Cannot read properties of null (reading 'test')"))
			case undefinedT:
				panic(typeError("Cannot read properties of undefined (reading 'test')"))
			}
			panic(typeError("b.test is not a function"))
		}
		*stack = append(*stack, re.test(toStringValue(a)))

	case "starts with":
		s, ok := a.(string)
		*stack = append(*stack, ok && strings.HasPrefix(s, toStringValue(b)))

	case "ends with":
		s, ok := a.(string)
		if !ok {
			*stack = append(*stack, false)
			break
		}
		// The position argument reads b.length, which fails for null and
		// undefined and is NaN for values without a length.
		blen := lengthOfOrThrow(b)
		pos := 0
		if !math.IsNaN(blen) {
			pos = utf16Len(s) - int(blen)
			if pos < 0 {
				pos = 0
			}
		}
		*stack = append(*stack, stringIncludesFrom(s, toStringValue(b), pos))

	case "..":
		*stack = append(*stack, functionRange(a, b, undefined))

	default:
		throwTwig("Failed to parse operator: " + operator + " is an unknown operator.")
	}
}

// containment implements the `in` operator.
func containment(a, b jsValue) jsValue {
	if isNullish(b) {
		return nil
	}

	if hasIndexOf(b) {
		if !(strictEquals(a, b) || !strictEquals(a, "")) {
			return false
		}
		switch t := b.(type) {
		case string:
			return strings.Contains(t, toStringValue(a))
		case *jsMarkup:
			return strings.Contains(t.s, toStringValue(a))
		case *jsArr:
			for _, item := range t.items {
				if sameValueZero(item, a) {
					return true
				}
			}
			return false
		}
		return false
	}

	for _, key := range jsObjectKeys(b) {
		v, _ := getMember(b, key)
		if strictEquals(v, a) {
			return true
		}
	}
	return false
}

func notContainment(v jsValue) jsValue {
	return !truthy(v)
}

func hasIndexOf(v jsValue) bool {
	switch v.(type) {
	case string, *jsMarkup, *jsArr:
		return true
	}
	return false
}

func sameValueZero(a, b jsValue) bool {
	an, aIsNum := a.(float64)
	bn, bIsNum := b.(float64)
	if aIsNum && bIsNum && math.IsNaN(an) && math.IsNaN(bn) {
		return true
	}
	return strictEquals(a, b)
}

// lengthOfOrThrow reads the `length` property of a value, failing for null and
// undefined and returning NaN for values that have no length.
func lengthOfOrThrow(v jsValue) float64 {
	switch v.(type) {
	case nil:
		panic(typeError("Cannot read properties of null (reading 'length')"))
	case undefinedT:
		panic(typeError("Cannot read properties of undefined (reading 'length')"))
	}
	if n, ok := lengthOf(v); ok {
		return float64(n)
	}
	return math.NaN()
}

// lengthOf returns the `length` property of a value when it has one.
func lengthOf(v jsValue) (int, bool) {
	switch t := v.(type) {
	case string:
		return utf16Len(t), true
	case *jsMarkup:
		return utf16Len(t.s), true
	case *jsArr:
		return t.Len(), true
	}
	return 0, false
}

// stringIncludesFrom implements String.prototype.includes with a position.
func stringIncludesFrom(s, search string, pos int) bool {
	units := utf16Len(s)
	if pos > units {
		pos = units
	}
	if pos < 0 {
		pos = 0
	}
	return strings.Contains(utf16Slice(s, pos, units), search)
}

// boolval implements the PHP boolval function from locutus.
func boolval(v jsValue) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		if t == 0 {
			return false
		}
		return true
	case string:
		if t == "" || t == "0" {
			return false
		}
		return true
	case nil:
		return false
	case undefinedT:
		return false
	case *jsArr:
		if t.Len() == 0 {
			return false
		}
		return true
	}
	return true
}
