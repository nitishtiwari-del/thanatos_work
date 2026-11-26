package jinja

import "testing"

// The numeric filters follow the original's do_int, do_float, do_round,
// do_abs, do_sum, do_min and do_max, including Python's banker's
// rounding and the TypeError of mixed type sums.

func TestNumericFilters(t *testing.T) {
	cases := map[string]string{
		`{{ '42'|int }}`:                                 "42",
		`{{ '42.9'|int }}`:                               "42",
		`{{ 42.9|int }}`:                                 "42",
		`{{ 'x'|int }}`:                                  "0",
		`{{ 'x'|int(5) }}`:                               "5",
		`{{ '0x1f'|int(base=16) }}`:                      "31",
		`{{ 'Z'|int(0, 36) }}`:                           "35",
		`{{ '1_000'|int }}`:                              "1000",
		`{{ ' 42 '|int }}`:                               "42",
		`{{ '+42'|int }}`:                                "42",
		`{{ '-42'|int }}`:                                "-42",
		`{{ '1e3'|float }}`:                              "1000.0",
		`{{ 'x'|float }}`:                                "0.0",
		`{{ 'x'|float(2.5) }}`:                           "2.5",
		`{{ 1|float }}`:                                  "1.0",
		`{{ none|float }}`:                               "0.0",
		`{{ 42.5|round }}`:                               "42.0",
		`{{ 42.5|round(0, 'ceil') }}`:                    "43.0",
		`{{ 42.5|round(0, 'floor') }}`:                   "42.0",
		`{{ 42.55|round(1) }}`:                           "42.5",
		`{{ 0.125|round(2) }}`:                           "0.12",
		`{{ 0.135|round(2) }}`:                           "0.14",
		`{{ 100|round(-1) }}`:                            "100",
		`{{ 15|round(-1) }}`:                             "20",
		`{{ 25|round }}`:                                 "25",
		`{{ 3.5|round }}`:                                "4.0",
		`{{ 2.5|round }}`:                                "2.0",
		`{{ -2.5|round }}`:                               "-2.0",
		`{{ -3.5|round }}`:                               "-4.0",
		`{{ [3, 1, 2]|sort }}`:                           "[1, 2, 3]",
		`{{ ['b', 'A', 'c']|sort }}`:                     "['A', 'b', 'c']",
		`{{ ['b', 'A', 'c']|sort(true) }}`:               "['c', 'b', 'A']",
		`{{ [3, 1, 2]|sort(reverse=true) }}`:             "[3, 2, 1]",
		`{{ [{'n': 2}, {'n': 1}]|sort(attribute='n') }}`: "[{'n': 1}, {'n': 2}]",
		`{{ {'b': 1, 'a': 2}|dictsort }}`:                "[('a', 2), ('b', 1)]",
		`{{ {'b': 1, 'a': 2}|dictsort(by='value') }}`:    "[('b', 1), ('a', 2)]",
		`{{ [1, 2, 3]|sum }}`:                            "6",
		`{{ []|sum }}`:                                   "0",
		`{{ [1.5, 2]|sum }}`:                             "3.5",
		`{{ [{'v': 1}, {'v': 2}]|sum(attribute='v') }}`:  "3",
		`{{ [1, 2]|sum(start=10) }}`:                     "13",
		`{{ [3, 1]|min }}`:                               "1",
		`{{ ['a']|max }}`:                                "a",
		`{{ []|min }}`:                                   "",
		`{{ []|max }}`:                                   "",
		`{{ []|min(5) }}`:                                "",
		`{{ []|min is defined }}`:                        "False",
		`{{ -1|abs }}`:                                   "1",
		`{{ -1.5|abs }}`:                                 "1.5",
		`{{ 1|abs }}`:                                    "1",
		`{{ {'a': 1}|sort }}`:                            "['a']",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
	errCases := map[string]string{
		`{{ ['a', 'b']|sum }}`: "TypeError: unsupported operand type(s) for +: 'int' and 'str'",
		`{{ [1, 'a']|max }}`:   "TypeError: '>' not supported between instances of 'str' and 'int'",
		`{{ 'x'|round }}`:      "TypeError: type str doesn't define __round__ method",
		`{{ 'x'|abs }}`:        "TypeError: bad operand type for abs(): 'str'",
	}
	for src, want := range errCases {
		assertErrorStr(t, src, want)
	}
	// a strict environment raises on the empty sequence undefined
	assertVarsErrorT(t, Options{Undefined: StrictUndefined}, `{{ []|min }}`,
		"UndefinedError", "No aggregated item, sequence was empty.")
}
