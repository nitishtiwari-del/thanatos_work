package nunjucks

import (
	"strings"

	"github.com/mozilla/nunjucks/internal/jserr"
	"github.com/mozilla/nunjucks/internal/jsval"
)

// frame keeps track of the variables a template introduces while it runs.
// Block tags and loops push a frame of their own.
type frame struct {
	variables map[string]jsval.Value
	parent    *frame
	topLevel  bool
	// isolateWrites stops writes from reaching the parent frame, though reads
	// still do.
	isolateWrites bool
}

// newFrame returns an empty top frame.
func newFrame() *frame {
	return &frame{variables: make(map[string]jsval.Value)}
}

// Set stores val under name. A name with dots creates the nested objects it
// needs. When resolveUp is true the write goes to the frame that already
// holds the first part of the name.
func (f *frame) Set(name string, val jsval.Value, resolveUp bool) {
	parts := strings.Split(name, ".")

	if resolveUp {
		if frame := f.Resolve(parts[0], true); frame != nil {
			frame.Set(name, val, false)
			return
		}
	}

	if len(parts) == 1 {
		f.variables[name] = val
		return
	}

	// Walk down the nested objects, creating the ones that are missing.
	cur, ok := f.variables[parts[0]]
	if !ok || !jsval.ToBoolean(cur) {
		cur = jsval.NewObject()
		f.variables[parts[0]] = cur
	}
	for i := 1; i < len(parts)-1; i++ {
		next := jsval.GetProp(cur, parts[i])
		if !jsval.ToBoolean(next) {
			next = jsval.NewObject()
			jsval.SetProp(cur, parts[i], next)
		}
		cur = next
	}
	jsval.SetProp(cur, parts[len(parts)-1], val)
}

// Lookup returns the value of name in this frame or in one of its parents, or
// undefined.
func (f *frame) Lookup(name string) jsval.Value {
	for frame := f; frame != nil; frame = frame.parent {
		if val, ok := frame.variables[name]; ok && !jsval.IsUndefined(val) {
			return val
		}
	}
	return jsval.Undefined
}

// Resolve returns the frame that holds name. A write does not look past a
// frame that isolates writes.
func (f *frame) Resolve(name string, forWrite bool) *frame {
	if val, ok := f.variables[name]; ok && !jsval.IsUndefined(val) {
		return f
	}
	if forWrite && f.isolateWrites {
		return nil
	}
	if f.parent == nil {
		return nil
	}
	return f.parent.Resolve(name, false)
}

// Push returns a new frame whose parent is this one.
func (f *frame) Push(isolateWrites bool) *frame {
	return &frame{
		variables:     make(map[string]jsval.Value),
		parent:        f,
		isolateWrites: isolateWrites,
	}
}

// Pop returns the parent frame.
func (f *frame) Pop() *frame { return f.parent }

// escapeMap holds the characters autoescaping replaces.
var escapeReplacer = strings.NewReplacer(
	"&", "&amp;",
	"\"", "&quot;",
	"'", "&#39;",
	"<", "&lt;",
	">", "&gt;",
	"\\", "&#92;",
)

// escapeString escapes the characters the escape filter and autoescaping
// replace.
func escapeString(s string) string { return escapeReplacer.Replace(s) }

// suppressValue prepares a value for the output: empty values become the empty
// string and, when autoescaping, everything but a SafeString is escaped.
func suppressValue(val jsval.Value, autoescape bool) jsval.Value {
	if jsval.IsNullish(val) {
		val = ""
	}
	if _, safe := val.(*jsval.SafeString); autoescape && !safe {
		return escapeString(toStringMethod(val))
	}
	return val
}

// ensureDefined raises an error for the values the throwOnUndefined option
// rejects.
func ensureDefined(val jsval.Value, lineno, colno int) jsval.Value {
	if jsval.IsNullish(val) {
		jserr.Throw(jserr.Template("attempted to output null or undefined value", lineno+1, colno+1))
	}
	return val
}

// markSafe marks a string, or the string results of a function, as safe.
func markSafe(val jsval.Value) jsval.Value {
	switch v := val.(type) {
	case string:
		return jsval.NewSafeString(v)
	case *jsval.Function:
		return jsval.NewFunction(v.Name, func(this jsval.Value, args []jsval.Value) jsval.Value {
			ret := v.Fn(this, args)
			if s, ok := ret.(string); ok {
				return jsval.NewSafeString(s)
			}
			return ret
		})
	}
	return val
}

// copySafeness returns target as a SafeString when dest is one, mirroring the
// runtime helper of the same name.
func copySafeness(dest, target jsval.Value) jsval.Value {
	if _, ok := dest.(*jsval.SafeString); ok {
		if s, isString := target.(string); isString {
			return jsval.NewSafeString(s)
		}
		// The SafeString constructor returns values that are not strings
		// unchanged.
		return target
	}
	return toStringMethod(target)
}

// toStringMethod converts a value with its toString method, which fails for
// null and undefined the way JavaScript does.
func toStringMethod(val jsval.Value) string {
	if jsval.IsUndefined(val) {
		jserr.ThrowType("Cannot read properties of undefined (reading 'toString')")
	}
	if jsval.IsNull(val) {
		jserr.ThrowType("Cannot read properties of null (reading 'toString')")
	}
	return jsval.ToString(val)
}

// callWrap calls a value, reporting the name of the expression that produced
// it when it turns out not to be callable.
func callWrap(obj jsval.Value, name string, this jsval.Value, args []jsval.Value) jsval.Value {
	if !jsval.ToBoolean(obj) {
		jserr.Throwf("Unable to call `%s`, which is undefined or falsey", name)
	}
	fn, ok := obj.(*jsval.Function)
	if !ok {
		jserr.Throwf("Unable to call `%s`, which is not a function", name)
	}
	return fn.Fn(this, args)
}

// keywordArgsKey is the property the runtime adds to the object that carries
// the keyword arguments of a call.
const keywordArgsKey = "__keywords"

// makeKeywordArgs marks an object as holding keyword arguments.
func makeKeywordArgs(obj *jsval.Object) *jsval.Object {
	obj.Set(keywordArgsKey, true)
	return obj
}

// isKeywordArgs reports whether a value carries keyword arguments.
func isKeywordArgs(val jsval.Value) bool {
	obj, ok := val.(*jsval.Object)
	return ok && obj.Has(keywordArgsKey)
}

// getKeywordArgs returns the keyword arguments of a call, or an empty object.
func getKeywordArgs(args []jsval.Value) *jsval.Object {
	if len(args) > 0 {
		if obj, ok := args[len(args)-1].(*jsval.Object); ok && obj.Has(keywordArgsKey) {
			return obj
		}
	}
	return jsval.NewObject()
}

// numArgs returns the number of positional arguments of a call.
func numArgs(args []jsval.Value) int {
	if len(args) == 0 {
		return 0
	}
	if isKeywordArgs(args[len(args)-1]) {
		return len(args) - 1
	}
	return len(args)
}

// makeMacro adapts a call to a function that takes positional arguments
// followed by an object of keyword arguments: extra positional arguments
// become keyword arguments and keyword arguments named like a positional one
// are passed in its place.
func makeMacro(argNames, kwargNames []string, fn func(args []jsval.Value, kwargs *jsval.Object) jsval.Value) *jsval.Function {
	// The function the original compiles takes one parameter per declared
	// argument plus the object of keyword arguments.
	return jsval.NewFunctionOfLength("macro", len(argNames)+1, func(_ jsval.Value, macroArgs []jsval.Value) jsval.Value {
		argCount := numArgs(macroArgs)
		kwargs := getKeywordArgs(macroArgs)
		var args []jsval.Value

		switch {
		case argCount > len(argNames):
			args = append(args, macroArgs[:len(argNames)]...)
			// Positional arguments beyond the declared ones fill the keyword
			// arguments, in order.
			for i, val := range macroArgs[len(args):argCount] {
				if i < len(kwargNames) {
					kwargs.Set(kwargNames[i], val)
				}
			}
		case argCount < len(argNames):
			args = append(args, macroArgs[:argCount]...)
			for i := argCount; i < len(argNames); i++ {
				// Keyword arguments that name a positional argument are passed
				// in its place.
				args = append(args, kwargs.Get(argNames[i]))
				kwargs.Delete(argNames[i])
			}
		default:
			args = append(args, macroArgs[:argCount]...)
		}
		return fn(args, kwargs)
	})
}

// fromIterator mirrors the runtime helper: objects that are iterable become
// arrays, everything else is returned unchanged. Of the values a template can
// hold only a SafeString, which inherits the string iterator, is iterable.
func fromIterator(val jsval.Value) jsval.Value {
	if safe, ok := val.(*jsval.SafeString); ok {
		items := jsval.NewArray()
		for _, r := range safe.Val {
			items.Push(string(r))
		}
		return items
	}
	return val
}

// forInKeys returns the keys a JavaScript for-in loop would visit.
func forInKeys(val jsval.Value) []string {
	switch v := val.(type) {
	case *jsval.Object:
		return v.Keys()
	case *jsval.Array:
		keys := make([]string, len(v.Items))
		for i := range v.Items {
			keys[i] = jsval.NumberToString(float64(i))
		}
		return keys
	case string:
		n := jsval.U16Len(v)
		keys := make([]string, n)
		for i := 0; i < n; i++ {
			keys[i] = jsval.NumberToString(float64(i))
		}
		return keys
	case *jsval.SafeString:
		return []string{"val", "length"}
	}
	return nil
}
