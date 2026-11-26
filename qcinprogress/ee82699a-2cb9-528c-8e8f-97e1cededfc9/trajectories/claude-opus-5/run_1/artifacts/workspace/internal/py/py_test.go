// Tests for the Go implementation of Chameleon. Written: 2026-11-01.

package py

import "testing"

func evalStr(t *testing.T, src string) string {
	t.Helper()
	e, err := ParseExpr(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	markBuiltins(e)
	f := NewFrame(NewScope())
	v, err := f.Eval(e)
	if err != nil {
		return "!" + err.Error()
	}
	s, err := Repr(v)
	if err != nil {
		return "!" + err.Error()
	}
	return s
}

// markBuiltins resolves names the way the template compiler does.
func markBuiltins(e Expr) {
	r := NewResolver()
	r.IsBuiltin = IsBuiltinName
	if err := r.ResolveExpr(e); err != nil {
		panic(err)
	}
}

func TestEvalExpressions(t *testing.T) {
	cases := []struct{ src, want string }{
		{"1 + 2", "3"},
		{"2 ** 100", "1267650600228229401496703205376"},
		{"7 // -2", "-4"},
		{"7 % -2", "-1"},
		{"-7 % 2", "1"},
		{"1 / 2", "0.5"},
		{"10 / 5", "2.0"},
		{"0.1 + 0.2", "0.30000000000000004"},
		{"1e16", "1e+16"},
		{"1e15", "1000000000000000.0"},
		{"'a' * 3", "'aaa'"},
		{"[1, 2] + [3]", "[1, 2, 3]"},
		{"(1,)", "(1,)"},
		{"{'a': 1, 'b': 2}", "{'a': 1, 'b': 2}"},
		{"{1, 2, 3}", "{1, 2, 3}"},
		{"len('hello')", "5"},
		{"sorted([3, 1, 2])", "[1, 2, 3]"},
		{"list(map(str, range(3)))", "['0', '1', '2']"},
		{"[x * 2 for x in range(4) if x]", "[2, 4, 6]"},
		{"list(x for x in 'ab')", "['a', 'b']"},
		{"'%s-%d' % ('a', 3)", "'a-3'"},
		{"'{0}:{1!r}'.format(1, 'x')", "\"1:'x'\""},
		{"f'{1+1:03d}'", "'002'"},
		{"'a,b'.split(',')", "['a', 'b']"},
		{"'  x '.strip()", "'x'"},
		{"True + True", "2"},
		{"True | False", "True"},
		{"divmod(7, 2)", "(3, 1)"},
		{"round(2.5)", "2"},
		{"round(0.5)", "0"},
		{"round(2.675, 2)", "2.67"},
		{"int('0x10', 16)", "16"},
		{"str(1.0)", "'1.0'"},
		{"repr('a\\nb')", "\"'a\\\\nb'\""},
		{"1 < 2 < 3", "True"},
		{"'a' in 'abc'", "True"},
		{"None is None", "True"},
		{"[i for i in range(3)][-1]", "2"},
		{"'abc'[1:]", "'bc'"},
		{"'abc'[::-1]", "'cba'"},
		{"(lambda x: x + 1)(2)", "3"},
		{"max([1, 5, 3])", "5"},
		{"abs(-2.5)", "2.5"},
		{"hex(255)", "'0xff'"},
		{"bool([])", "False"},
		{"1 + 'a'", "!TypeError: unsupported operand type(s) for +: 'int' and 'str'"},
		{"'a' + 1", "!TypeError: can only concatenate str (not \"int\") to str"},
		{"1 / 0", "!ZeroDivisionError: division by zero"},
		{"{}['x']", "!KeyError: 'x'"},
		{"[][0]", "!IndexError: list index out of range"},
		{"len(1, 2)", "!TypeError: len() takes exactly one argument (2 given)"},
		{"'a' < 1", "!TypeError: '<' not supported between instances of 'str' and 'int'"},
		{"undefined_name", "!NameError: undefined_name"},
		{"(1).bit_length()", "1"},
		{"format(3.14159, '.2f')", "'3.14'"},
		{"'%.3s' % 'abcdef'", "'abc'"},
		{"{'a': 1}.get('b', 2)", "2"},
		{"set([1, 2]) | set([3])", "{1, 2, 3}"},
		{"frozenset([1])", "frozenset({1})"},
		{"tuple('ab')", "('a', 'b')"},
		{"'x'.join(['a', 'b'])", "'axb'"},
		{"3 in range(5)", "True"},
	}
	for _, c := range cases {
		if got := evalStr(t, c.src); got != c.want {
			t.Errorf("%s = %s, want %s", c.src, got, c.want)
		}
	}
}

func TestExecStatements(t *testing.T) {
	src := "" +
		"total = 0\n" +
		"for i in range(5):\n" +
		"    if i % 2:\n" +
		"        continue\n" +
		"    total += i\n" +
		"def double(x, y=2):\n" +
		"    return x * y\n" +
		"result = double(total)\n"
	stmts, err := ParseStmts(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	r := NewResolver()
	r.IsBuiltin = IsBuiltinName
	if err := r.ResolveStmts(stmts); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	scope := NewScope()
	f := NewFrame(scope)
	if err := f.Exec(stmts); err != nil {
		t.Fatalf("exec: %v", err)
	}
	v, ok := scope.ScopeGet("result")
	if !ok {
		t.Fatal("result not set")
	}
	s, _ := Repr(v)
	if s != "12" {
		t.Errorf("result = %s, want 12", s)
	}
}
