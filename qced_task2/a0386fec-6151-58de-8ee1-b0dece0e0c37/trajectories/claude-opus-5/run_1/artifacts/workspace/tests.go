package twig

import "math"

type testFn func(value jsValue, params jsValue) jsValue

var tests map[string]testFn

func init() {
	tests = map[string]testFn{
		"empty": func(value jsValue, params jsValue) jsValue {
			if b, ok := value.(bool); ok && b {
				return false
			}
			if isNullish(value) {
				return true
			}
			if _, ok := value.(float64); ok {
				return false
			}
			if n, ok := lengthOf(value); ok && n > 0 {
				return false
			}
			if len(jsObjectKeys(value)) > 0 {
				return false
			}
			return true
		},
		"odd": func(value jsValue, params jsValue) jsValue {
			return math.Mod(toNumber(value), 2) == 1
		},
		"even": func(value jsValue, params jsValue) jsValue {
			return math.Mod(toNumber(value), 2) == 0
		},
		"divisible by": func(value jsValue, params jsValue) jsValue {
			return math.Mod(toNumber(value), toNumber(pAt(params, 0))) == 0
		},
		"divisibleby": func(value jsValue, params jsValue) jsValue {
			return tests["divisible by"](value, params)
		},
		"defined": func(value jsValue, params jsValue) jsValue {
			return !isUndef(value)
		},
		"none": func(value jsValue, params jsValue) jsValue {
			return value == nil
		},
		"null": func(value jsValue, params jsValue) jsValue {
			return value == nil
		},
		"same as": func(value jsValue, params jsValue) jsValue {
			return strictEquals(value, pAt(params, 0))
		},
		"sameas": func(value jsValue, params jsValue) jsValue {
			return tests["same as"](value, params)
		},
		"iterable": func(value jsValue, params jsValue) jsValue {
			if !truthy(value) {
				return value
			}
			return isArrayValue(value) || isInstanceOfObject(value)
		},
	}
}

// runTest mirrors Twig.test.
func runTest(name string, value jsValue, params jsValue) jsValue {
	fn, ok := tests[name]
	if !ok {
		// The original calls Twig.Error without `new`, throwing undefined.
		panic(twigErrorNoNew())
	}
	return fn(value, params)
}
