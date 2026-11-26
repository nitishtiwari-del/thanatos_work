package nunjucks

import (
	"strings"
)

// Frame keeps track of scoping at run time. Variables may be named with dots,
// in which case the frame stores nested objects, as the original does.
type Frame struct {
	variables map[string]Value
	parent    *Frame
	// topLevel marks the frame a render starts from, which controls whether
	// set writes reach the context.
	topLevel bool
	// isolateWrites stops set from propagating upwards past this frame.
	isolateWrites bool
}

// NewFrame builds a root frame.
func NewFrame() *Frame {
	return &Frame{variables: make(map[string]Value)}
}

// Push builds a child frame.
func (f *Frame) Push(isolateWrites bool) *Frame {
	return &Frame{variables: make(map[string]Value), parent: f, isolateWrites: isolateWrites}
}

// Pop returns the parent frame.
func (f *Frame) Pop() *Frame { return f.parent }

// Set stores a variable. With resolveUp, the value goes to the nearest frame
// that already holds the first path segment, like the original's set.
func (f *Frame) Set(name string, val Value, resolveUp bool) {
	if resolveUp {
		if target := f.resolve(firstSegment(name), true); target != nil {
			target.Set(name, val, false)
			return
		}
	}
	parts := strings.Split(name, ".")
	obj := f.variables
	for i := 0; i < len(parts)-1; i++ {
		next, ok := obj[parts[i]]
		if !ok || !isObjectLike(next) {
			next = objValue()
			obj[parts[i]] = next
		}
		obj = next.(*Obj).values
	}
	obj[parts[len(parts)-1]] = val
}

// objValue builds an empty object for nested frame variables.
func objValue() Value { return NewObj() }

// firstSegment returns the part of name before the first dot.
func firstSegment(name string) string {
	if i := strings.IndexByte(name, '.'); i >= 0 {
		return name[:i]
	}
	return name
}

// Get returns the value of a variable, or undefined.
func (f *Frame) Get(name string) Value {
	if v, ok := f.variables[name]; ok {
		return v
	}
	return Undefined{}
}

// Lookup finds a variable in this frame or a parent, or undefined.
func (f *Frame) Lookup(name string) Value {
	if v, ok := f.variables[name]; ok {
		return v
	}
	if f.parent != nil {
		return f.parent.Lookup(name)
	}
	return Undefined{}
}

// resolve returns the frame holding name, for writes.
func (f *Frame) resolve(name string, forWrite bool) *Frame {
	parent := f.parent
	if forWrite && f.isolateWrites {
		parent = nil
	}
	if _, ok := f.variables[name]; ok {
		return f
	}
	if parent != nil {
		return parent.resolve(name, forWrite)
	}
	return nil
}

// safeString wraps a string so autoescaping leaves it alone.
func safeString(s string) Value { return SafeStr{S: s} }

// isSafeString reports whether the value is a SafeString.
func isSafeString(v Value) bool {
	_, ok := v.(SafeStr)
	return ok
}

// suppressValue renders a value for output, escaping it when autoescape is on
// and the value is not a SafeString.
func suppressValue(val Value, autoescape bool) Value {
	if isNullOrUndefined(val) {
		return Str("")
	}
	if autoescape && !isSafeString(val) {
		return Str(escapeHTML(toString(val)))
	}
	return val
}

// escapeHTML applies the escaping table of the original, which also escapes
// backslashes.
func escapeHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b.WriteString("&amp;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '\\':
			b.WriteString("&#92;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// markSafe marks a value as safe, wrapping strings in a SafeString and
// wrapping functions so their string results are safe.
func markSafe(val Value) Value {
	switch t := val.(type) {
	case Str:
		return safeString(string(t))
	case *Func:
		return newFunc(t.Name, func(args []Value) (Value, *jsError) {
			res, err := t.Call(args)
			if err != nil {
				return nil, err
			}
			if s, ok := res.(Str); ok {
				return safeString(string(s)), nil
			}
			return res, nil
		})
	}
	return val
}

// copySafeness makes target carry the safeness of dest, as the filters do:
// the result is a SafeString when the input was one, and a plain string
// otherwise.
func copySafeness(dest Value, target string) Value {
	if isSafeString(dest) {
		return safeString(target)
	}
	return Str(target)
}

// ensureDefined implements runtime.ensureDefined, used with the
// throwOnUndefined option.
func ensureDefined(val Value, lineno, colno int) (Value, *jsError) {
	if isNullOrUndefined(val) {
		return nil, newTemplateError("attempted to output null or undefined value",
			numVal(lineno+1), numVal(colno+1))
	}
	return val, nil
}

// numVal builds a number value.
func numVal(i int) Value { return Num(float64(i)) }

// contextOrFrameLookup finds a variable in the frame, then in the context. With
// the jinja compatibility layer installed, True, False and None resolve too.
func contextOrFrameLookup(ctx *Context, frame *Frame, name string) Value {
	val := frame.Lookup(name)
	if !isUndefined(val) {
		return val
	}
	result := ctx.lookup(name)
	if jinjaCompatInstalled && isUndefined(result) {
		switch name {
		case "True":
			return Bool(true)
		case "False":
			return Bool(false)
		case "None":
			return Null{}
		}
	}
	return result
}

// fromIterator implements runtime.fromIterator: arrays and primitives pass
// through, other objects are iterated as key/value pairs by the caller.
func fromIterator(v Value) Value {
	if isObjectLike(v) {
		return v
	}
	return v
}

// callWrap implements runtime.callWrap, which produces the friendly errors for
// calling something that is not callable.
func callWrap(obj Value, name string, ctx *Context, args []Value) (Value, *jsError) {
	if isNullOrUndefined(obj) || !truthy(obj) {
		return nil, newJSError("Error", "Unable to call `"+name+"`, which is undefined or falsey")
	}
	fn, ok := obj.(*Func)
	if !ok {
		return nil, newJSError("Error", "Unable to call `"+name+"`, which is not a function")
	}
	return fn.Call(args)
}
