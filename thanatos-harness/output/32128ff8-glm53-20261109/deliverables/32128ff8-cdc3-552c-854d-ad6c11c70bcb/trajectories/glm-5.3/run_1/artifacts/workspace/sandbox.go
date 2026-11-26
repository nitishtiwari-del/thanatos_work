package jinja

import (
	"math/big"
	"strings"
)

// maxRange is sandbox.MAX_RANGE.
const maxRange = 100000

// applySandboxDefaults installs the sandbox's globals.
func applySandboxDefaults(e *Environment) {
	e.globals["range"] = &classT{name: "range", kind: "safe_range"}
}

// wrapStrFormat implements SandboxedEnvironment.wrap_str_format: it
// replaces the format and format_map methods of strings with a
// sandboxing wrapper.
func (e *Environment) wrapStrFormat(obj Value, v Value, name string) Value {
	self, isStr := obj.(strT)
	if !isStr || name != "format" && name != "format_map" {
		return nil
	}
	return &sandboxFormatT{env: e, self: self, isFormatMap: name == "format_map"}
}

// sandboxFormatT is the wrapped str.format or str.format_map method.
type sandboxFormatT struct {
	env         *Environment
	self        strT
	isFormatMap bool
}

// sandboxFormatName gives the method name the wrapper carries.
func sandboxFormatName(f *sandboxFormatT) string {
	if f.isFormatMap {
		return "format_map"
	}
	return "format"
}

func (*sandboxFormatT) value() {}

func (f *sandboxFormatT) call(c *Context, args []Value, kw *Dict) (Value, *Error) {
	if f.isFormatMap {
		if kw != nil && kw.Len() > 0 {
			return nil, typeError("format_map() takes no keyword arguments")
		}
		if len(args) != 1 {
			return nil, typeError("format_map() takes exactly one argument (%d given)", len(args))
		}
		s, err := strFormatMap(f.self.s, args[0], f.env)
		if err != nil {
			return nil, err
		}
		return strWrap(f.self.esc, s), nil
	}
	s, err := strFormat(f.self.s, f.self.esc, args, kw, f.env)
	if err != nil {
		return nil, err
	}
	return strWrap(f.self.esc, s), nil
}

// sandboxIsSafeAttribute implements SandboxedEnvironment.is_safe_attribute.
func (e *Environment) sandboxIsSafeAttribute(obj Value, attr string) bool {
	if attr != "" && attr[0] == '_' {
		return false
	}
	if e.isImmutable && modifiesKnownMutable(obj, attr) {
		return false
	}
	return true
}

// modifiesKnownMutable implements sandbox.modifies_known_mutable.
func modifiesKnownMutable(obj Value, attr string) bool {
	switch obj.(type) {
	case *Dict:
		switch attr {
		case "clear", "pop", "popitem", "setdefault", "update":
			return true
		}
		return false
	case *listT:
		switch attr {
		case "append", "clear", "pop", "reverse", "insert", "sort", "extend", "remove":
			return true
		}
		return false
	}
	return false
}

// sandboxUnsafeUndefined builds the undefined an unsafe attribute gives.
func (e *Environment) sandboxUnsafeUndefined(obj Value, attribute string) *undefinedT {
	u := &undefinedT{cls: e.undefinedClassName(), obj: obj, name: attribute,
		exc: "SecurityError",
		hint: "access to attribute " + quoteStr(attribute) + " of " +
			quoteStr(TypeName(obj)) + " object is unsafe."}
	return u
}

// sandboxDunder returns true for the double underscore attribute names
// Python values always have, so the sandbox reports them as unsafe even
// when the builtin lookup does not model them.
func sandboxDunder(attribute string) bool {
	return len(attribute) > 4 && strings.HasPrefix(attribute, "__") &&
		strings.HasSuffix(attribute, "__")
}

// sandboxGetattr implements SandboxedEnvironment.getattr.
func (e *Environment) sandboxGetattr(obj Value, attribute string) (Value, *Error) {
	v, ok, err := builtinGetattr(obj, attribute)
	if err != nil {
		return nil, err
	}
	if ok {
		if fn := e.wrapStrFormat(obj, v, attribute); fn != nil {
			return fn, nil
		}
		if e.sandboxIsSafeAttribute(obj, attribute) {
			return v, nil
		}
		return e.sandboxUnsafeUndefined(obj, attribute), nil
	}
	if sandboxDunder(attribute) && isBuiltinLike(obj) {
		return e.sandboxUnsafeUndefined(obj, attribute), nil
	}
	if v2, gerr := builtinGetitem(obj, mkStr(attribute)); gerr == nil {
		return v2, nil
	} else if !isAccessFallbackErr(gerr) {
		return nil, gerr
	}
	return e.undefined2("", obj, true, mkStr(attribute)), nil
}

// sandboxGetitem implements SandboxedEnvironment.getitem.
func (e *Environment) sandboxGetitem(obj Value, arg Value) (Value, *Error) {
	v, err := builtinGetitem(obj, arg)
	if err == nil {
		return v, nil
	} else if !isAccessFallbackErr(err) {
		return nil, err
	}
	if s, ok := arg.(strT); ok {
		if v2, ok2, err2 := builtinGetattr(obj, s.s); err2 != nil {
			return nil, err2
		} else if ok2 {
			if fn := e.wrapStrFormat(obj, v2, s.s); fn != nil {
				return fn, nil
			}
			if e.sandboxIsSafeAttribute(obj, s.s) {
				return v2, nil
			}
			return e.sandboxUnsafeUndefined(obj, s.s), nil
		}
		if sandboxDunder(s.s) && isBuiltinLike(obj) {
			return e.sandboxUnsafeUndefined(obj, s.s), nil
		}
	}
	return e.undefined2("", obj, true, arg), nil
}

// sandboxCall implements SandboxedEnvironment.call.
func sandboxCall(c *Context, fn Value, pos []Value, kw *Dict) (Value, *Error) {
	// is_safe_callable reads unsafe_callable and alters_data; on an
	// undefined the lookup itself fails with the undefined's error,
	// like the original's getattr does.
	if u, ok := fn.(*undefinedT); ok && u.cls != "ChainableUndefined" {
		if _, _, err := builtinGetattr(fn, "unsafe_callable"); err != nil {
			return nil, err
		}
	}
	if !isCallableValue(fn) {
		return nil, typeError("'%s' object is not callable", TypeName(fn))
	}
	return callValueCtx(c, fn, pos, kw)
}

// sandboxRangeGuard reports whether a range exceeds MAX_RANGE.
func sandboxRangeGuard(n int64) *Error {
	if n > maxRange {
		return overflowError("Range too big. The sandbox blocks ranges larger than MAX_RANGE (%d).", maxRange)
	}
	return nil
}

var _ = big.NewInt

// isBuiltinLike reports whether the value is one of the Python builtin
// values, which always carry the standard dunder attributes.
func isBuiltinLike(obj Value) bool {
	switch obj.(type) {
	case noneT, boolT, intT, floatT, complexT, strT, bytesT, *listT, tupleT,
		*Dict, rangeT, setT:
		return true
	}
	return false
}
