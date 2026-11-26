package jinja

import "testing"

// Methods of builtin values are builtin methods, and methods of the
// original's classes like LoopContext.cycle are bound methods; error
// messages name their types the way CPython does.

func TestMethodTypes(t *testing.T) {
	errCases := map[string]string{
		`{{ 'a'.upper + 1 }}`:      "TypeError: unsupported operand type(s) for +: 'builtin_function_or_method' and 'int'",
		`{{ [1].append + 1 }}`:     "TypeError: unsupported operand type(s) for +: 'builtin_function_or_method' and 'int'",
		`{{ {}.get + 1 }}`:         "TypeError: unsupported operand type(s) for +: 'builtin_function_or_method' and 'int'",
		`{{ range(3).count + 1 }}`: "TypeError: unsupported operand type(s) for +: 'builtin_function_or_method' and 'int'",
	}
	for src, want := range errCases {
		assertErrorStr(t, src, want)
	}
	// 'a'.upper is callable and calling it works
	assertRender(t, `{{ 'a'.upper() }}`, "A")
	assertRender(t, `{{ 'a'.upper is callable }}`, "True")
	// a missing attribute on a value becomes an undefined, like the
	// original's environment.getattr
	assertRender(t, `{{ 'a'.undefined_method }}`, "")
	assertRender(t, `{{ 1.5.as_integer_ratio }}`, "")
	// loop.cycle and Cycler.next are bound methods of plain classes
	assertRender(t, `{% for i in [1, 2] %}{{ loop.cycle('a', 'b') }}{% endfor %}`, "ab")
	assertErrorStr(t, `{% for i in [1] %}{{ loop.cycle + 1 }}{% endfor %}`,
		"TypeError: unsupported operand type(s) for +: 'method' and 'int'")
	assertErrorStr(t, `{{ cycler('a').next + 1 }}`,
		"TypeError: unsupported operand type(s) for +: 'method' and 'int'")
	// the class globals print like the original's classes
	assertRender(t, `{{ range }}`, "<class 'range'>")
	assertRender(t, `{{ dict }}`, "<class 'dict'>")
	assertRender(t, `{{ namespace }}`, "<class 'jinja2.runtime.Namespace'>")
	assertRender(t, `{{ cycler }}`, "<class 'jinja2.utils.Cycler'>")
	assertRender(t, `{{ joiner }}`, "<class 'jinja2.utils.Joiner'>")
	assertErrorStr(t, `{{ range + 1 }}`,
		"TypeError: unsupported operand type(s) for +: 'type' and 'int'")
	assertErrorStr(t, `{{ cycler() }}`,
		"RuntimeError: at least one item has to be provided")
	assertErrorStr(t, `{{ namespace(1) }}`,
		"TypeError: 'int' object is not a mapping")
	assertRender(t, `{% set j = joiner(',') %}{% for i in [1, 2, 3] %}{{ j() }}{{ i }}{% endfor %}`, "1,2,3")
}
