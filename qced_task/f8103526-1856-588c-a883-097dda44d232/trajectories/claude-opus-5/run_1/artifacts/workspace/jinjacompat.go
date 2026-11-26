package nunjucks

import (
	"math"

	"github.com/mozilla/nunjucks/internal/jserr"
	"github.com/mozilla/nunjucks/internal/jsval"
)

// This file holds the Jinja compatibility layer: the slice lookup and the
// Python methods of arrays and objects. The parts of the layer that change
// parsing live in the parser, and the True, False and None literals are
// handled where names are looked up.

// sliceLookup reads a slice of a sequence, the lookup a slice expression
// compiles to.
func sliceLookup(obj, start, stop, step jsval.Value) jsval.Value {
	if !jsval.ToBoolean(obj) {
		obj = jsval.NewArray()
	}
	length := jsval.GetProp(obj, "length")

	if jsval.IsNull(start) {
		if jsval.LessThan(step, float64(0)) {
			start = jsval.Sub(length, float64(1))
		} else {
			start = float64(0)
		}
	}
	if jsval.IsNull(stop) {
		if jsval.LessThan(step, float64(0)) {
			stop = float64(-1)
		} else {
			stop = length
		}
	} else if jsval.LessThan(stop, float64(0)) {
		stop = jsval.Add(stop, length)
	}
	if jsval.LessThan(start, float64(0)) {
		start = jsval.Add(start, length)
	}

	results := jsval.NewArray()
	for i := start; ; i = jsval.Add(i, step) {
		if jsval.LessThan(i, float64(0)) || jsval.GreaterThan(i, length) {
			break
		}
		if jsval.GreaterThan(step, float64(0)) && jsval.GreaterOrEqual(i, stop) {
			break
		}
		if jsval.LessThan(step, float64(0)) && jsval.LessOrEqual(i, stop) {
			break
		}
		if next := jsval.Add(i, step); jsval.StrictEquals(next, i) || math.IsNaN(jsval.ToNumber(next)) {
			// A step that does not move the index fills the array until it
			// reaches the length a JavaScript array may not pass.
			jserr.Throw(&jserr.Err{Name: "RangeError", Message: "Invalid array length"})
		}
		results.Push(jsval.GetMember(obj, i))
	}
	return results
}

// jinjaMember returns the Python method of an array or an object the
// compatibility layer adds. The second result is false when the name is not
// one of them.
func jinjaMember(obj, val jsval.Value) (jsval.Value, bool) {
	if !jsval.ToBoolean(obj) {
		obj = jsval.NewObject()
	}
	name := jsval.PropertyKey(val)

	if arr, ok := obj.(*jsval.Array); ok {
		if fn, found := arrayMember(arr, name); found {
			return fn, true
		}
		return nil, false
	}
	if o, ok := obj.(*jsval.Object); ok {
		if fn, found := objectMember(o, name); found {
			return fn, true
		}
	}
	return nil, false
}

// arrayMember returns one of the list methods of Python.
func arrayMember(arr *jsval.Array, name string) (jsval.Value, bool) {
	fn := func(f func(args []jsval.Value) jsval.Value) (jsval.Value, bool) {
		return jsval.NewFunction(name, func(_ jsval.Value, args []jsval.Value) jsval.Value {
			return f(args)
		}), true
	}

	switch name {
	case "pop":
		return fn(func(args []jsval.Value) jsval.Value {
			index := jsval.Arg(args, 0)
			if jsval.IsUndefined(index) {
				if len(arr.Items) == 0 {
					return jsval.Undefined
				}
				last := arr.Items[len(arr.Items)-1]
				arr.Items = arr.Items[:len(arr.Items)-1]
				return last
			}
			i := jsval.ToInteger(index)
			if i >= len(arr.Items) || i < 0 {
				jserr.Throwf("KeyError")
			}
			removed := jsval.NewArray(arr.Items[i])
			arr.Items = append(arr.Items[:i:i], arr.Items[i+1:]...)
			return removed
		})
	case "append":
		return fn(func(args []jsval.Value) jsval.Value {
			arr.Push(jsval.Arg(args, 0))
			return float64(len(arr.Items))
		})
	case "remove":
		return fn(func(args []jsval.Value) jsval.Value {
			element := jsval.Arg(args, 0)
			for i, item := range arr.Items {
				if jsval.StrictEquals(item, element) {
					removed := jsval.NewArray(item)
					arr.Items = append(arr.Items[:i:i], arr.Items[i+1:]...)
					return removed
				}
			}
			jserr.Throwf("ValueError")
			return nil
		})
	case "count":
		return fn(func(args []jsval.Value) jsval.Value {
			element := jsval.Arg(args, 0)
			count := 0
			for _, item := range arr.Items {
				if jsval.StrictEquals(item, element) {
					count++
				}
			}
			return float64(count)
		})
	case "index":
		return fn(func(args []jsval.Value) jsval.Value {
			i := jsval.IndexOfValue(arr.Items, jsval.Arg(args, 0), 0)
			if i == -1 {
				jserr.Throwf("ValueError")
			}
			return float64(i)
		})
	case "find":
		return fn(func(args []jsval.Value) jsval.Value {
			return float64(jsval.IndexOfValue(arr.Items, jsval.Arg(args, 0), 0))
		})
	case "insert":
		return fn(func(args []jsval.Value) jsval.Value {
			index := jsval.ToInteger(jsval.Arg(args, 0))
			if index < 0 {
				index += len(arr.Items)
			}
			index = clampIndex(float64(index), len(arr.Items))
			rest := append([]jsval.Value{jsval.Arg(args, 1)}, arr.Items[index:]...)
			arr.Items = append(arr.Items[:index:index], rest...)
			return jsval.NewArray()
		})
	}
	return nil, false
}

// objectMember returns one of the dictionary methods of Python.
func objectMember(obj *jsval.Object, name string) (jsval.Value, bool) {
	fn := func(f func(args []jsval.Value) jsval.Value) (jsval.Value, bool) {
		return jsval.NewFunction(name, func(_ jsval.Value, args []jsval.Value) jsval.Value {
			return f(args)
		}), true
	}

	switch name {
	case "items", "iteritems":
		return fn(func([]jsval.Value) jsval.Value {
			res := jsval.NewArray()
			for _, key := range obj.Keys() {
				res.Push(jsval.NewArray(key, obj.Get(key)))
			}
			return res
		})
	case "values", "itervalues":
		return fn(func([]jsval.Value) jsval.Value {
			return jsval.NewArray(obj.Values()...)
		})
	case "keys", "iterkeys":
		return fn(func([]jsval.Value) jsval.Value {
			res := jsval.NewArray()
			for _, key := range obj.Keys() {
				res.Push(key)
			}
			return res
		})
	case "get":
		return fn(func(args []jsval.Value) jsval.Value {
			out := obj.Get(jsval.PropertyKey(jsval.Arg(args, 0)))
			if jsval.IsUndefined(out) {
				return jsval.Arg(args, 1)
			}
			return out
		})
	case "has_key":
		return fn(func(args []jsval.Value) jsval.Value {
			return obj.Has(jsval.PropertyKey(jsval.Arg(args, 0)))
		})
	case "pop":
		return fn(func(args []jsval.Value) jsval.Value {
			key := jsval.PropertyKey(jsval.Arg(args, 0))
			def := jsval.Arg(args, 1)
			out := obj.Get(key)
			switch {
			case jsval.IsUndefined(out) && !jsval.IsUndefined(def):
				return def
			case jsval.IsUndefined(out):
				jserr.Throwf("KeyError")
			}
			obj.Delete(key)
			return out
		})
	case "popitem":
		return fn(func([]jsval.Value) jsval.Value {
			keys := obj.Keys()
			if len(keys) == 0 {
				jserr.Throwf("KeyError")
			}
			key := keys[0]
			val := obj.Get(key)
			obj.Delete(key)
			return jsval.NewArray(key, val)
		})
	case "setdefault":
		return fn(func(args []jsval.Value) jsval.Value {
			key := jsval.PropertyKey(jsval.Arg(args, 0))
			var def jsval.Value = jsval.Null
			if len(args) > 1 && !jsval.IsUndefined(args[1]) {
				def = args[1]
			}
			if !obj.Has(key) {
				obj.Set(key, def)
			}
			return obj.Get(key)
		})
	case "update":
		return fn(func(args []jsval.Value) jsval.Value {
			if other, ok := jsval.Arg(args, 0).(*jsval.Object); ok {
				for _, key := range other.Keys() {
					obj.Set(key, other.Get(key))
				}
			}
			return jsval.Null
		})
	}
	return nil, false
}
