package jinja

import "strings"

// maxRange is the sandbox's limit on range().
const maxRange = 100000

var mutableListMethods = map[string]bool{
	"append": true, "clear": true, "pop": true, "reverse": true, "insert": true,
	"sort": true, "extend": true, "remove": true,
}

var mutableDictMethods = map[string]bool{
	"clear": true, "pop": true, "popitem": true, "setdefault": true, "update": true,
}

// isSafeAttribute mirrors SandboxedEnvironment.is_safe_attribute.
func (e *Environment) isSafeAttribute(obj Value, attr string) bool {
	if strings.HasPrefix(attr, "_") {
		return false
	}
	if _, ok := obj.(*typeVal); ok && attr == "mro" {
		return false
	}
	if e.immutable {
		switch obj.(type) {
		case *listVal:
			if mutableListMethods[attr] {
				return false
			}
		case *Dict:
			if mutableDictMethods[attr] {
				return false
			}
		}
	}
	return true
}

// unsafeUndefined is the undefined returned for unsafe attribute access.
func (e *Environment) unsafeUndefined(obj Value, attr string) *undefinedVal {
	u := newUndefined(e.undefinedKind,
		"access to attribute "+reprStr(attr)+" of "+reprStr(TypeName(obj))+" object is unsafe.",
		true, obj, true, Str(attr), true)
	u.excClass = "SecurityError"
	return u
}

// sandboxFormatMethod returns a str.format method that resolves fields through
// the sandboxed attribute access.
func (e *Environment) sandboxFormatMethod(recv strVal, name string) Value {
	return method(recv, name, func(args []Value, kwargs *Dict) (Value, error) {
		var fargs []Value
		var fkwargs *Dict
		if name == "format" {
			fargs, fkwargs = args, kwargs
		} else {
			if kwargs != nil && kwargs.Len() > 0 {
				return nil, typeErrorf("format_map() takes no keyword arguments")
			}
			if len(args) != 1 {
				return nil, typeErrorf("format_map() takes exactly one argument (%d given)", len(args))
			}
			d, ok := args[0].(*Dict)
			if !ok {
				return nil, typeErrorf("argument of type '%s' is not a mapping", TypeName(args[0]))
			}
			fkwargs = d
		}
		out, err := strFormat(recv.s, fargs, fkwargs, recv.html,
			func(v, k Value) (Value, error) { return e.envGetItem(v, k) },
			func(v Value, n string) (Value, error) { return e.envGetAttr(v, n) })
		if err != nil {
			return nil, err
		}
		if recv.html {
			return Markup(out), nil
		}
		return Str(out), nil
	})
}

// safeRange is the sandbox's range().
func safeRange(args []Value, kwargs *Dict) (Value, error) {
	v, err := builtinRange(args, kwargs)
	if err != nil {
		return nil, err
	}
	r := v.(*rangeVal)
	if r.len() > maxRange {
		return nil, overflowErrorf("Range too big. The sandbox blocks ranges larger than MAX_RANGE (%d).", maxRange)
	}
	return r, nil
}
