package nunjucks

import (
	"github.com/mozilla/nunjucks/internal/jsval"
)

// builtinGlobals returns the values every template can read: range, cycler
// and joiner.
func builtinGlobals() *jsval.Object {
	globals := jsval.NewObject()

	globals.Set("range", jsval.NewFunctionOfLength("range", 3, func(_ jsval.Value, args []jsval.Value) jsval.Value {
		start := jsval.Arg(args, 0)
		stop := jsval.Arg(args, 1)
		step := jsval.Arg(args, 2)

		if jsval.IsUndefined(stop) {
			stop = start
			start = float64(0)
			step = float64(1)
		} else if !jsval.ToBoolean(step) {
			step = float64(1)
		}

		items := jsval.NewArray()
		if jsval.GreaterThan(step, float64(0)) {
			for i := start; jsval.LessThan(i, stop); i = jsval.Add(i, step) {
				items.Push(i)
			}
		} else {
			for i := start; jsval.GreaterThan(i, stop); i = jsval.Add(i, step) {
				items.Push(i)
			}
		}
		return items
	}))

	globals.Set("cycler", jsval.NewFunction("cycler", func(_ jsval.Value, args []jsval.Value) jsval.Value {
		return makeCycler(args)
	}))

	globals.Set("joiner", jsval.NewFunctionOfLength("joiner", 1, func(_ jsval.Value, args []jsval.Value) jsval.Value {
		sep := jsval.Arg(args, 0)
		if !jsval.ToBoolean(sep) {
			sep = ","
		}
		first := true
		return jsval.NewFunction("joiner", func(jsval.Value, []jsval.Value) jsval.Value {
			if first {
				first = false
				return ""
			}
			return sep
		})
	}))

	return globals
}

// makeCycler returns an object that walks over the items again and again.
func makeCycler(items []jsval.Value) *jsval.Object {
	obj := jsval.NewObject()
	index := -1

	obj.Set("current", jsval.Null)
	obj.Set("reset", jsval.NewFunction("reset", func(jsval.Value, []jsval.Value) jsval.Value {
		index = -1
		obj.Set("current", jsval.Null)
		return jsval.Undefined
	}))
	obj.Set("next", jsval.NewFunction("next", func(jsval.Value, []jsval.Value) jsval.Value {
		index++
		if index >= len(items) {
			index = 0
		}
		current := jsval.Arg(items, index)
		obj.Set("current", current)
		return current
	}))

	return obj
}
