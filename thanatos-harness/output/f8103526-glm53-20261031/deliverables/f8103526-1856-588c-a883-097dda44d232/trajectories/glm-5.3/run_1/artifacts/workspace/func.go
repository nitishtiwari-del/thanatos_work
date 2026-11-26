package nunjucks

// Func is a callable value: a filter, a test, a global function, a macro, or
// a method bound to a receiver such as a string method reached through an
// expression.
type Func struct {
	// Name appears in error messages and when the value is printed.
	Name string
	// Call runs the function. For macros it applies the argument shuffling
	// of runtime.makeMacro before running the body.
	Call func(args []Value) (Value, *jsError)
}

// newFunc builds a named function value.
func newFunc(name string, call func(args []Value) (Value, *jsError)) *Func {
	return &Func{Name: name, Call: call}
}

// newMacro builds the function value for a macro definition, reproducing
// runtime.makeMacro: keyword arguments fill named parameters, positional
// arguments overflow into the keyword parameter names, and the trailing
// keyword argument object is always passed to the body.
func newMacro(name string, argNames, kwargNames []string, body func(params []Value, kwargs *Obj) (Value, *jsError)) *Func {
	return newFunc(name, func(args []Value) (Value, *jsError) {
		positional, kwargs := splitMacroArgs(args)
		if kwargs == nil {
			kwargs = NewObj()
		}

		var params []Value
		switch {
		case len(positional) > len(argNames):
			params = append([]Value{}, positional[:len(argNames)]...)
			for i, v := range positional[len(argNames):] {
				if i < len(kwargNames) {
					kwargs.Set(kwargNames[i], v)
				}
			}
		case len(positional) < len(argNames):
			params = append([]Value{}, positional...)
			for _, arg := range argNames[len(positional):] {
				v, _ := kwargs.Get(arg)
				params = append(params, v)
				kwargs.Delete(arg)
			}
		default:
			params = positional
		}
		return body(params, kwargs)
	})
}

// splitMacroArgs separates positional arguments from a trailing keyword
// argument object, matching runtime.numArgs and runtime.getKeywordArgs.
func splitMacroArgs(args []Value) ([]Value, *Obj) {
	if len(args) > 0 {
		if kw, ok := args[len(args)-1].(*Obj); ok && isKeywordArgs(kw) {
			return args[:len(args)-1], kw
		}
	}
	return args, nil
}
