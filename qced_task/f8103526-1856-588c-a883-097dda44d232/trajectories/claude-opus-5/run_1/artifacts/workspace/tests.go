package nunjucks

import (
	"github.com/mozilla/nunjucks/internal/jserr"
	"github.com/mozilla/nunjucks/internal/jsval"
)

// addBuiltinTests registers the tests of the original.
func (e *Env) addBuiltinTests() {
	add := func(name string, fn func(args []jsval.Value) jsval.Value) {
		e.tests[name] = jsval.NewFunction(name, func(_ jsval.Value, args []jsval.Value) jsval.Value {
			return fn(args)
		})
	}
	arg := jsval.Arg

	add("callable", func(args []jsval.Value) jsval.Value {
		return jsval.IsFunction(arg(args, 0))
	})

	add("defined", func(args []jsval.Value) jsval.Value {
		return !jsval.IsUndefined(arg(args, 0))
	})

	add("divisibleby", func(args []jsval.Value) jsval.Value {
		return jsval.StrictEquals(jsval.Mod(arg(args, 0), arg(args, 1)), float64(0))
	})

	add("escaped", func(args []jsval.Value) jsval.Value {
		_, ok := arg(args, 0).(*jsval.SafeString)
		return ok
	})

	equalto := func(args []jsval.Value) jsval.Value {
		return jsval.StrictEquals(arg(args, 0), arg(args, 1))
	}
	add("equalto", equalto)
	add("eq", equalto)
	add("sameas", equalto)

	add("even", func(args []jsval.Value) jsval.Value {
		return jsval.StrictEquals(jsval.Mod(arg(args, 0), float64(2)), float64(0))
	})

	add("odd", func(args []jsval.Value) jsval.Value {
		return jsval.StrictEquals(jsval.Mod(arg(args, 0), float64(2)), float64(1))
	})

	add("falsy", func(args []jsval.Value) jsval.Value {
		return !jsval.ToBoolean(arg(args, 0))
	})

	add("truthy", func(args []jsval.Value) jsval.Value {
		return jsval.ToBoolean(arg(args, 0))
	})

	ge := func(args []jsval.Value) jsval.Value {
		return jsval.GreaterOrEqual(arg(args, 0), arg(args, 1))
	}
	add("ge", ge)

	greaterthan := func(args []jsval.Value) jsval.Value {
		return jsval.GreaterThan(arg(args, 0), arg(args, 1))
	}
	add("greaterthan", greaterthan)
	add("gt", greaterthan)

	le := func(args []jsval.Value) jsval.Value {
		return jsval.LessOrEqual(arg(args, 0), arg(args, 1))
	}
	add("le", le)

	lessthan := func(args []jsval.Value) jsval.Value {
		return jsval.LessThan(arg(args, 0), arg(args, 1))
	}
	add("lessthan", lessthan)
	add("lt", lessthan)

	add("ne", func(args []jsval.Value) jsval.Value {
		return !jsval.StrictEquals(arg(args, 0), arg(args, 1))
	})

	add("lower", func(args []jsval.Value) jsval.Value {
		val := arg(args, 0)
		return jsval.StrictEquals(jsval.ToLowerJS(text(val, "value", "toLowerCase")), val)
	})

	add("upper", func(args []jsval.Value) jsval.Value {
		val := arg(args, 0)
		return jsval.StrictEquals(jsval.ToUpperJS(text(val, "value", "toUpperCase")), val)
	})

	add("null", func(args []jsval.Value) jsval.Value {
		return jsval.IsNull(arg(args, 0))
	})

	add("number", func(args []jsval.Value) jsval.Value {
		return jsval.Typeof(arg(args, 0)) == "number"
	})

	add("string", func(args []jsval.Value) jsval.Value {
		return jsval.IsString(arg(args, 0))
	})

	add("undefined", func(args []jsval.Value) jsval.Value {
		return jsval.IsUndefined(arg(args, 0))
	})

	add("iterable", func(args []jsval.Value) jsval.Value {
		val := arg(args, 0)
		if jsval.IsUndefined(val) {
			jserr.ThrowType("undefined is not iterable (cannot read property Symbol(Symbol.iterator))")
		}
		if jsval.IsNull(val) {
			jserr.ThrowType("object null is not iterable (cannot read property Symbol(Symbol.iterator))")
		}
		switch val.(type) {
		case string, *jsval.Array, *jsval.SafeString:
			return true
		}
		return false
	})

	add("mapping", func(args []jsval.Value) jsval.Value {
		// Every object but an array, which is what the original tests for.
		switch arg(args, 0).(type) {
		case *jsval.Object, *jsval.SafeString, *jsval.RegExp:
			return true
		}
		return false
	})
}
