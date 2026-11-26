package jinja

import "testing"

// Expectations below follow CPython 3.12's operator semantics, which
// the original reproduces, and cases from the original suite.

func TestArithmetic(t *testing.T) {
	cases := map[string]string{
		`{{ 1 + 2 }}|{{ 1.5 + 2 }}|{{ 1 + 2.5 }}`: "3|3.5|3.5",
		`{{ 7 - 3 }}|{{ 7 - 3.0 }}|{{ 3 - 7 }}`:   "4|4.0|-4",
		`{{ 3 * 4 }}|{{ 3 * 4.0 }}`:               "12|12.0",
		`{{ 7 / 2 }}|{{ 7 // 2 }}|{{ 7 % 2 }}`:    "3.5|3|1",
		`{{ 7 // 2.0 }}|{{ 7 % 2.0 }}`:            "3.0|1.0",
		`{{ -7 // 2 }}|{{ -7 % 2 }}`:              "-4|1",
		`{{ 7 // -2 }}|{{ 7 % -2 }}`:              "-4|-1",
		`{{ 10.5 // 3 }}|{{ -10.5 % 3 }}`:         "3.0|1.5",
		`{{ 2 ** 10 }}|{{ 2 ** 0.5 }}`:            "1024|1.4142135623730951",
		`{{ 10 ** 20 }}`:                          "100000000000000000000",
		`{{ (-1) ** 0.5 }}`:                       "(6.123233995736757e-17+1j)",
		`{{ true + 1 }}|{{ false * 3 }}`:          "2|0",
		`{{ 'a' ~ 1 ~ [1] }}|{{ none ~ none }}`:   "a1[1]|NoneNone",
		`{{ 'a' * 2 }}|{{ 2 * 'a' }}`:             "aa|aa",
		`{{ [1, 2] * 2 }}|{{ (1, 2) * 2 }}`:       "[1, 2, 1, 2]|(1, 2, 1, 2)",
		`{{ [1, 2] + [3] }}|{{ (1,) + (2,) }}`:    "[1, 2, 3]|(1, 2)",
		`{{ 0.1 + 0.2 }}`:                         "0.30000000000000004",
		`{{ 1.0e308 * 10 }}`:                      "inf",
		`{{ 100.0 }}|{{ 1e100 }}`:                 "100.0|1e+100",
		`{{ 1 / 3 }}`:                             "0.3333333333333333",
		`{{ 100000000000000000000 + 1 }}`:         "100000000000000000001",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}

func TestArithmeticErrors(t *testing.T) {
	cases := map[string]string{
		`{{ 1 / 0 }}`:      "ZeroDivisionError: division by zero",
		`{{ 1 // 0 }}`:     "ZeroDivisionError: integer division or modulo by zero",
		`{{ 1 % 0 }}`:      "ZeroDivisionError: integer division or modulo by zero",
		`{{ 1.0 / 0 }}`:    "ZeroDivisionError: float division by zero",
		`{{ 1.0 % 0 }}`:    "ZeroDivisionError: float modulo",
		`{{ 1.0 // 0 }}`:   "ZeroDivisionError: float floor division by zero",
		`{{ 'a' * 'b' }}`:  "TypeError: can't multiply sequence by non-int of type 'str'",
		`{{ 'a' * 1.5 }}`:  "TypeError: can't multiply sequence by non-int of type 'float'",
		`{{ 'a' + 1 }}`:    "TypeError: can only concatenate str (not \"int\") to str",
		`{{ 1 + 'a' }}`:    "TypeError: unsupported operand type(s) for +: 'int' and 'str'",
		`{{ 1 - '' }}`:     "TypeError: unsupported operand type(s) for -: 'int' and 'str'",
		`{{ none + 1 }}`:   "TypeError: unsupported operand type(s) for +: 'NoneType' and 'int'",
		`{{ 2 ** 'a' }}`:   "TypeError: unsupported operand type(s) for ** or pow(): 'int' and 'str'",
		`{{ [1] + 'a' }}`:  "TypeError: can only concatenate list (not \"str\") to list",
		`{{ (1,) + 'a' }}`: "TypeError: can only concatenate tuple (not \"str\") to tuple",
		`{{ -'a' }}`:       "TypeError: bad operand type for unary -: 'str'",
		`{{ +'a' }}`:       "TypeError: bad operand type for unary +: 'str'",
		`{{ 1 < 'a' }}`:    "TypeError: '<' not supported between instances of 'int' and 'str'",
		`{{ 'a' < 1 }}`:    "TypeError: '<' not supported between instances of 'str' and 'int'",
		`{{ 1 <= none }}`:  "TypeError: '<=' not supported between instances of 'int' and 'NoneType'",
	}
	for src, want := range cases {
		assertErrorStr(t, src, want)
	}
}

func TestComparisons(t *testing.T) {
	cases := map[string]string{
		`{{ 1 < 2 < 3 }}`:                           "True",
		`{{ 3 > 2 > 1 }}`:                           "True",
		`{{ 1 < 3 > 2 }}`:                           "True",
		`{{ 1 < 2 > 3 }}`:                           "False",
		`{{ 1 == 1.0 == true }}`:                    "True",
		`{{ 'a' == 'a' }}|{{ 'a' != 'b' }}`:         "True|True",
		`{{ [] == () }}|{{ [1] == [1] }}`:           "False|True",
		`{{ (1, 2) == (1, 2.0) }}`:                  "True",
		`{{ {'a': 1} == {'a': 1.0} }}`:              "True",
		`{{ 'a' == none }}|{{ none == none }}`:      "False|True",
		`{{ 1.0 < 2 }}|{{ 2 < 1.5 }}`:               "True|False",
		`{{ 'abc' < 'abd' }}|{{ 'b' > 'a' }}`:       "True|True",
		`{{ [1, 2] < [1, 3] }}`:                     "True",
		`{{ [1, 2] < [1, 2, 3] }}`:                  "True",
		`{{ true < 2 }}|{{ false < 1 }}`:            "True|True",
		`{{ 'a' in 'abc' }}|{{ 'd' not in 'abc' }}`: "True|True",
		`{{ 1 in [1, 2] }}|{{ 3 not in [1, 2] }}`:   "True|True",
		`{{ 1 in {1: 'a'} }}|{{ 1.0 in {1: 'a'} }}`: "True|True",
		`{{ 1 in (1, 2) }}|{{ 0 in range(3) }}`:     "True|True",
		`{{ none in [none] }}`:                      "True",
		`{{ 'a' in ['a'] }}|{{ 'A' in ['a'] }}`:     "True|False",
		`{{ 1 and 2 }}|{{ 0 and 2 }}`:               "2|0",
		`{{ 1 or 2 }}|{{ 0 or 2 }}`:                 "1|2",
		`{{ not 1 }}|{{ not 0 }}|{{ not none }}`:    "False|True|True",
		`{{ '' and 'b' }}|{{ 'a' and 'b' }}`:        "|b",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}

// assertErrorStr checks that a template fails with the original's
// exception, given as "Class: message".
func assertErrorStr(t *testing.T, src, want string) {
	t.Helper()
	got, err := renderT(t, Options{}, src, nil)
	if err == nil {
		t.Errorf("%s => expected error, got %q", src, got)
		return
	}
	full := err.Class + ": " + err.Message
	if full != want {
		t.Errorf("%s\n  got  %q\n  want %q", src, full, want)
	}
}
