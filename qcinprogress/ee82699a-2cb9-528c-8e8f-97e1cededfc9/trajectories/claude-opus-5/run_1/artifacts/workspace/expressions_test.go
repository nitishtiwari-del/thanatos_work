// Tests for the Go implementation of Chameleon. Written: 2026-11-01.

package chameleon_test

import (
	"testing"

	chameleon "github.com/malthe/chameleon"
)

// evalText renders one expression in a text template, where no escaping
// applies, so that the value semantics show through.
func evalText(t *testing.T, expr string, vars ...chameleon.Var) string {
	t.Helper()
	tpl, err := chameleon.NewPageTextTemplate("${"+expr+"}", chameleon.Options{})
	if err != nil {
		e := err.(*chameleon.Error)
		return "!" + e.Class + ": " + e.Message
	}
	out, err := tpl.Render(vars...)
	if err != nil {
		e := err.(*chameleon.Error)
		return "!" + e.Class + ": " + e.Message
	}
	return out
}

func checkAll(t *testing.T, cases [][2]string) {
	t.Helper()
	for _, c := range cases {
		if got := evalText(t, c[0]); got != c[1] {
			t.Errorf("${%s} = %q, want %q", c[0], got, c[1])
		}
	}
}

func TestReprAndStr(t *testing.T) {
	checkAll(t, [][2]string{
		{"repr(None)", "None"},
		{"repr(True)", "True"},
		{"repr('a')", "'a'"},
		{"repr(\"it's\")", `"it's"`},
		{"repr('a\\nb')", `'a\nb'`},
		{"repr(b'ab')", "b'ab'"},
		{"repr([1, 'a', None])", "[1, 'a', None]"},
		{"repr((1,))", "(1,)"},
		{"repr({'a': [1, 2]})", "{'a': [1, 2]}"},
		{"repr({1, 2, 3})", "{1, 2, 3}"},
		{"repr(frozenset())", "frozenset()"},
		{"repr(range(3))", "range(0, 3)"},
		{"repr(range(0, 10, 2))", "range(0, 10, 2)"},
		{"repr(slice(1, 2))", "slice(1, 2, None)"},
		{"repr(int)", "<class 'int'>"},
		{"repr(1.0)", "1.0"},
		{"repr(0.1)", "0.1"},
		{"repr(1e100)", "1e+100"},
		{"repr(1e-5)", "1e-05"},
		{"repr(float('inf'))", "inf"},
		{"repr(-0.0)", "-0.0"},
		{"repr(1000000.0)", "1000000.0"},
		{"repr(10 ** 20)", "100000000000000000000"},
		{"str(3.0 / 2)", "1.5"},
		{"str([1, 2])", "[1, 2]"},
		{"str(None)", "None"},
		{"str(b'x')", "b'x'"},
		{"repr('\\u00e6')", "'æ'"},
		{"repr('\\x00')", `'\x00'`},
		{"repr(dict(a=1))", "{'a': 1}"},
		{"repr(tuple())", "()"},
		{"repr([])", "[]"},
		{"repr({})", "{}"},
		{"repr(set())", "set()"},
	})
}

func TestNumbers(t *testing.T) {
	checkAll(t, [][2]string{
		{"1 + 2 * 3", "7"},
		{"2 ** 10", "1024"},
		{"2 ** 0.5", "1.4142135623730951"},
		{"7 / 2", "3.5"},
		{"7 // 2", "3"},
		{"-7 // 2", "-4"},
		{"7 % 3", "1"},
		{"-7 % 3", "2"},
		{"7.5 % 2", "1.5"},
		{"divmod(-7, 2)", "(-4, 1)"},
		{"abs(-3)", "3"},
		{"round(1.5)", "2"},
		{"round(2.5)", "2"},
		{"round(-1.5)", "-2"},
		{"round(1.23456, 3)", "1.235"},
		{"int('42')", "42"},
		{"int(' 42 ')", "42"},
		{"int('ff', 16)", "255"},
		{"int(3.99)", "3"},
		{"int(-3.99)", "-3"},
		{"float('1e3')", "1000.0"},
		{"float('nan') != float('nan')", "True"},
		{"bin(10)", "0b1010"},
		{"oct(8)", "0o10"},
		{"hex(255)", "0xff"},
		{"hex(-255)", "-0xff"},
		{"10 ** -2", "0.01"},
		{"1 == 1.0", "True"},
		{"1 < 1.5 < 2", "True"},
		{"3 * 10 ** 18 + 1", "3000000000000000001"},
		{"(10 ** 30) // (10 ** 10)", "100000000000000000000"},
		{"5 & 3", "1"},
		// A bare "|" is the TALES fallback operator and must be escaped.
		{`5 \| 3`, "7"},
		{"5 | 3", "5"},
		{"5 ^ 3", "6"},
		{"~5", "-6"},
		{"1 << 10", "1024"},
		{"-1 >> 1", "-1"},
		{"True + 1", "2"},
		{"max(1, 2.5)", "2.5"},
		{"min([3, 1, 2])", "1"},
		{"sum([1, 2, 3])", "6"},
		{"sum([1.5, 1])", "2.5"},
		{"pow(2, 10, 1000)", "24"},
		{"float(10 ** 400) if False else 'skip'", "skip"},
	})
}

func TestFormatting(t *testing.T) {
	checkAll(t, [][2]string{
		{"'%s' % 1", "1"},
		{"'%d' % 3.7", "3"},
		{"'%05.2f' % 3.14159", "03.14"},
		{"'%x' % 255", "ff"},
		{"'%#x' % 255", "0xff"},
		{"'%r' % 'a'", "'a'"},
		{"'%s and %s' % ('a', 'b')", "a and b"},
		{"'%(x)s' % {'x': 1}", "1"},
		{"'%%'", "%%"},
		{"'%%' % ()", "%"},
		{"'%c' % 65", "A"},
		{`'%-5d\|' % 42`, "42   |"},
		{"'%+d' % 42", "+42"},
		{"'%.3s' % 'abcdef'", "abc"},
		{"'%e' % 1234.5678", "1.234568e+03"},
		{"'%g' % 1234.5678", "1234.57"},
		{"format(3.14159, '.3f')", "3.142"},
		{"format(42, '05d')", "00042"},
		{"format(42, 'x')", "2a"},
		{"format(42, '#b')", "0b101010"},
		{"format('x', '>5')", "    x"},
		{"format('x', '^5')", "  x  "},
		{"format(1234567, ',')", "1,234,567"},
		{"format(0.5, '%')", "50.000000%"},
		{"format(1.5, 'e')", "1.500000e+00"},
		{"'{}-{}'.format(1, 2)", "1-2"},
		{"'{1}{0}'.format('a', 'b')", "ba"},
		{"'{x!r}'.format(x='a')", "'a'"},
		{"'{0[1]}'.format(['a', 'b'])", "b"},
		{"'{:>4}'.format('x')", "   x"},
		{"'{:{}}'.format('x', '>4')", "   x"},
		{"'{{}}'.format()", "{}"},
		{"f'{1 + 1}'", "2"},
		{"f'{\"a\" + \"b\"}'", "ab"},
		{"f'{3.14159:.2f}'", "3.14"},
		{"f'{42:>5}'", "   42"},
		{"'{0:.2%}'.format(0.1234)", "12.34%"},
	})
}

func TestTruthAndFallback(t *testing.T) {
	checkAll(t, [][2]string{
		{"bool(0)", "False"},
		{"bool('')", "False"},
		{"bool([])", "False"},
		{"bool({})", "False"},
		{"bool(None)", "False"},
		{"bool(0.0)", "False"},
		{"bool(' ')", "True"},
		{"not: 1", "False"},
		{"not: 0", "True"},
		{"exists: nothing", "1"},
		{"exists: undefined_name", "0"},
		{"undefined_name | 'fallback'", "fallback"},
		{"undefined_name | nothing", ""},
		{"1 if True else 2", "1"},
		{"None or 'x'", "x"},
		{"'' and 'x'", ""},
		// The fallback only catches AttributeError, NameError, LookupError,
		// TypeError and ValueError.
		{"{}['a'] | 'fallback'", "fallback"},
		{"int('x') | 'fallback'", "fallback"},
		{"None.x | 'fallback'", "fallback"},
		{`1 / 0 \| 'fallback'`, "!ZeroDivisionError: division by zero"},
		{"exists: 1 / 0", "!ZeroDivisionError: division by zero"},
		{"exists: {}['a']", "0"},
		{"not: undefined_name", "!NameError: undefined_name"},
		{"structure: 1", "1"},
		{"default", "!NameError: default"},
		{"nothing | 'x'", ""},
	})
}

func TestSequences(t *testing.T) {
	checkAll(t, [][2]string{
		{"'abcdef'[1:3]", "bc"},
		{"'abcdef'[::2]", "ace"},
		{"'abcdef'[-2:]", "ef"},
		{"[1, 2, 3][::-1]", "[3, 2, 1]"},
		{"(1, 2, 3)[1:]", "(2, 3)"},
		{"list(range(3))", "[0, 1, 2]"},
		{"len({'a': 1})", "1"},
		{"'a,b,c'.split(',')", "['a', 'b', 'c']"},
		{"'-'.join(['a', 'b'])", "a-b"},
		{"'Hello'.upper()", "HELLO"},
		{"'Hello'.lower()", "hello"},
		{"'hello'.capitalize()", "Hello"},
		{"'a b'.title()", "A B"},
		{"'  x  '.strip()", "x"},
		{"'xxyxx'.strip('x')", "y"},
		{"'abc'.replace('b', 'B')", "aBc"},
		{"'abc'.find('c')", "2"},
		{"'abc'.index('b')", "1"},
		{"'abc'.startswith('ab')", "True"},
		{"'abc'.endswith(('x', 'c'))", "True"},
		{"'a1'.isalnum()", "True"},
		{"'%s' % 'abc'.center(7, '-')", "--abc--"},
		{"'7'.zfill(3)", "007"},
		{"'a\\nb'.splitlines()", "['a', 'b']"},
		{"'a'.ljust(3, '.')", "a.."},
		{"sorted(['b', 'a'])", "['a', 'b']"},
		{"sorted([2, 1], reverse=True)", "[2, 1]"},
		{"sorted(['bb', 'a'], key=len)", "['a', 'bb']"},
		{"[x * x for x in range(4)]", "[0, 1, 4, 9]"},
		{"{k: v for k, v in [('a', 1)]}", "{'a': 1}"},
		{"{x % 3 for x in range(6)}", "{0, 1, 2}"},
		{"list(zip([1, 2], 'ab'))", "[(1, 'a'), (2, 'b')]"},
		{"list(enumerate('ab'))", "[(0, 'a'), (1, 'b')]"},
		{"list(filter(None, [0, 1, 2]))", "[1, 2]"},
		{"list(reversed([1, 2]))", "[2, 1]"},
		{"dict(a=1)['a']", "1"},
		{"repr({'a': 1}.get('b'))", "None"},
		{"list({'a': 1}.items())", "[('a', 1)]"},
		{"[1, 2].index(2)", "1"},
		{"tuple('ab')", "('a', 'b')"},
		{"all([True, 1])", "True"},
		{"any([])", "False"},
		{"next(iter([5]))", "5"},
		{"'x' in {'x': 1}", "True"},
		{"3 in range(10)", "True"},
	})
}

func TestErrorMessages(t *testing.T) {
	checkAll(t, [][2]string{
		{"1 + 'a'", "!TypeError: unsupported operand type(s) for +: 'int' and 'str'"},
		{"'a' + 1", `!TypeError: can only concatenate str (not "int") to str`},
		{"[] + ()", `!TypeError: can only concatenate list (not "tuple") to list`},
		{"1 / 0", "!ZeroDivisionError: division by zero"},
		{"1 // 0", "!ZeroDivisionError: integer division or modulo by zero"},
		{"1 % 0", "!ZeroDivisionError: integer modulo by zero"},
		{"1.0 / 0", "!ZeroDivisionError: float division by zero"},
		{"{}['a']", "!KeyError: 'a'"},
		{"[][1]", "!IndexError: list index out of range"},
		{"'a'[1]", "!IndexError: string index out of range"},
		{"(1,)[1]", "!IndexError: tuple index out of range"},
		{"None.x", "!AttributeError: 'NoneType' object has no attribute 'x'"},
		{"(1).x", "!AttributeError: 'int' object has no attribute 'x'"},
		{"len(1)", "!TypeError: object of type 'int' has no len()"},
		{"'a' < 1", "!TypeError: '<' not supported between instances of 'str' and 'int'"},
		{"None < None", "!TypeError: '<' not supported between instances of 'NoneType' and 'NoneType'"},
		{"int('x')", "!ValueError: invalid literal for int() with base 10: 'x'"},
		{"float('x')", "!ValueError: could not convert string to float: 'x'"},
		{"chr(-1)", "!ValueError: chr() arg not in range(0x110000)"},
		{"[1][None]", "!TypeError: list indices must be integers or slices, not NoneType"},
		{"'a' * 'b'", "!TypeError: can't multiply sequence by non-int of type 'str'"},
		{"[1, 2].remove(3)", "!ValueError: list.remove(x): x not in list"},
		{"'abc'.index('z')", "!ValueError: substring not found"},
		{"(1)(2)", "!TypeError: 'int' object is not callable"},
		{"1 in 2", "!TypeError: argument of type 'int' is not iterable"},
		{"iter(1)", "!TypeError: 'int' object is not iterable"},
		{"{}[[]]", "!TypeError: unhashable type: 'list'"},
	})
}

func TestAttributeLookup(t *testing.T) {
	obj := &chameleon.Object{
		Class: "Thing",
		Attrs: map[string]chameleon.Value{
			"name": chameleon.String("thing"),
		},
	}
	cases := [][2]string{
		{"obj.name", "thing"},
		{"d.a", "1"},
		{"d.missing | 'none'", "none"},
		{"s.upper()", "ABC"},
	}
	d, err := chameleon.NewDict([]chameleon.Value{chameleon.String("a")},
		[]chameleon.Value{chameleon.Int(1)})
	if err != nil {
		t.Fatal(err)
	}
	vars := []chameleon.Var{
		{Name: "obj", Value: obj},
		{Name: "d", Value: d},
		{Name: "s", Value: chameleon.String("abc")},
	}
	for _, c := range cases {
		if got := evalText(t, c[0], vars...); got != c[1] {
			t.Errorf("${%s} = %q, want %q", c[0], got, c[1])
		}
	}
}

func TestRepeatVariables(t *testing.T) {
	body := `<ul><li tal:repeat="i ('a', 'b', 'c')">` +
		`${repeat.i.index}/${repeat.i.number}/${repeat.i.even}/${repeat.i.odd}` +
		`/${repeat.i.parity}/${repeat.i.start}/${repeat.i.end}/${repeat.i.length}` +
		`/${repeat.i.letter}/${repeat.i.Letter}/${repeat.i.roman}/${repeat.i.Roman}` +
		`</li></ul>`
	want := "<ul><li>0/1/even//even/1/0/3/a/A/i/I</li>\n" +
		"<li>1/2//odd/odd/0/0/3/b/B/ii/II</li>\n" +
		"<li>2/3/even//even/0/1/3/c/C/iii/III</li></ul>"
	if got := render(t, body); got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
