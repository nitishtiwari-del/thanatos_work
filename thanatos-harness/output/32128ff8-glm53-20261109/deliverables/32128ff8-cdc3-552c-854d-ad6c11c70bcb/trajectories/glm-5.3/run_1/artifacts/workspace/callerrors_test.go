package jinja

import "testing"

// Wrong-argument errors carry the original's exception class and
// message, naming the Python function the environment registered.

func TestFilterWrongArguments(t *testing.T) {
	cases := map[string]string{
		`{{ 'a'|upper(1) }}`:                    "TypeError: do_upper() takes 1 positional argument but 2 were given",
		`{{ 'a'|title(1,2) }}`:                  "TypeError: do_title() takes 1 positional argument but 3 were given",
		`{{ [1]|sort(1,2,3,4,5) }}`:             "TypeError: do_sort() takes from 2 to 5 positional arguments but 7 were given",
		`{{ [1]|groupby }}`:                     "TypeError: sync_do_groupby() missing 1 required positional argument: 'attribute'",
		`{{ 'a'|wordcount(1,2) }}`:              "TypeError: do_wordcount() takes 1 positional argument but 3 were given",
		`{{ [1]|sum(1,2,3,4) }}`:                "TypeError: sync_do_sum() takes from 2 to 4 positional arguments but 6 were given",
		`{{ [1,2]|join(1,2,3) }}`:               "TypeError: sync_do_join() takes from 2 to 4 positional arguments but 5 were given",
		`{{ 'a'|truncate(1,2,3,4,5,6) }}`:       "TypeError: do_truncate() takes from 2 to 6 positional arguments but 8 were given",
		`{{ 'a'|wordwrap(1,2,3,4,5,6,7) }}`:     "TypeError: do_wordwrap() takes from 2 to 6 positional arguments but 9 were given",
		`{{ 'a'|replace(1) }}`:                  "TypeError: do_replace() missing 1 required positional argument: 'new'",
		`{{ 'a'|center(1,2) }}`:                 "TypeError: do_center() takes from 1 to 2 positional arguments but 3 were given",
		`{{ 1|abs(1) }}`:                        "TypeError: abs() takes exactly one argument (2 given)",
		`{{ 1|length(1) }}`:                     "TypeError: len() takes exactly one argument (2 given)",
		`{{ 1|count(1) }}`:                      "TypeError: len() takes exactly one argument (2 given)",
		`{{ 'a'|upper(bogus=1) }}`:              "TypeError: do_upper() got an unexpected keyword argument 'bogus'",
		`{{ 'a'|truncate(length=3, s='abc') }}`: "TypeError: do_truncate() got multiple values for argument 's'",
	}
	for src, want := range cases {
		if want == "" {
			assertRender(t, src, want)
			continue
		}
		assertErrorStr(t, src, want)
	}
}

func TestTestWrongArguments(t *testing.T) {
	cases := map[string]string{
		`{{ 1 is odd(1) }}`:       "TypeError: test_odd() takes 1 positional argument but 2 were given",
		`{{ 1 is sameas }}`:       "TypeError: test_sameas() missing 1 required positional argument: 'other'",
		`{{ 1 is divisibleby }}`:  "TypeError: test_divisibleby() missing 1 required positional argument: 'num'",
		`{{ 1 is eq }}`:           "TypeError: eq expected 2 arguments, got 1",
		`{{ 1 is gt(1,2,3) }}`:    "TypeError: gt expected 2 arguments, got 4",
		`{{ 1 is eq(other=2) }}`:  "TypeError: eq() takes no keyword arguments",
		`{{ 1 is callable(1) }}`:  "TypeError: callable() takes exactly one argument (2 given)",
		`{{ 1 is odd(bogus=1) }}`: "TypeError: test_odd() got an unexpected keyword argument 'bogus'",
		`{{ 1 is filter(1) }}`:    "TypeError: test_filter() takes 2 positional arguments but 3 were given",
	}
	for src, want := range cases {
		assertErrorStr(t, src, want)
	}
}

func TestMacroWrongArguments(t *testing.T) {
	cases := map[string]string{
		"{% macro m(a, b) %}{{ a }}{{ b }}{% endmacro %}{{ m(1,2,3) }}": "TypeError: macro 'm' takes not more than 2 argument(s)",
		"{% macro m(a) %}{{ a }}{% endmacro %}{{ m(b=1) }}":             "TypeError: macro 'm' takes no keyword argument 'b'",
		"{% macro m(a) %}{{ a + 1 }}{% endmacro %}{{ m() }}":            "UndefinedError: parameter 'a' was not provided",
		"{% macro m(a) %}{{ a }}{% endmacro %}{{ m() }}":                "",
	}
	for src, want := range cases {
		if want == "" {
			assertRender(t, src, want)
			continue
		}
		assertErrorStr(t, src, want)
	}
}
