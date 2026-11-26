package jinja

// callFilter implements Environment.call_filter.
func (e *Environment) callFilter(c *Context, name string, value Value, args []Value, kw *Dict) (Value, *Error) {
	fn, ok := e.filters[name]
	if !ok {
		return nil, exc("TemplateRuntimeError", "No filter named %s.", quoteStr(name))
	}
	pos := append([]Value{value}, args...)
	if kw == nil {
		kw = NewDict()
	}
	return fn.call(c, pos, kw)
}

// callTest implements Environment.call_test.
func (e *Environment) callTest(c *Context, name string, value Value, args []Value, kw *Dict) (Value, *Error) {
	fn, ok := e.tests[name]
	if !ok {
		return nil, exc("TemplateRuntimeError", "No test named %s.", quoteStr(name))
	}
	pos := append([]Value{value}, args...)
	if kw == nil {
		kw = NewDict()
	}
	return fn.call(c, pos, kw)
}
