package jinja

import "testing"

// str.format follows CPython's field parsing: automatic numbering starts
// at 0, zero padding pads after the sign, and strings reject the "="
// alignment the zero flag stands for.

func TestStrFormat(t *testing.T) {
	cases := map[string]string{
		`{{ '{} {}!'.format('a', 'b') }}`:    "a b!",
		`{{ '{0}{1}{0}'.format('a', 'b') }}`: "aba",
		`{{ '{name}'.format(name='Bob') }}`:  "Bob",
		`{{ '{:>10}'.format('x') }}`:         "         x",
		`{{ '{:^10}'.format('x') }}`:         "    x     ",
		`{{ '{:+.2f}'.format(3.14159) }}`:    "+3.14",
		`{{ '{:,}'.format(1234567) }}`:       "1,234,567",
		`{{ '{:b}'.format(5) }}`:             "101",
		`{{ '{:#o}'.format(8) }}`:            "0o10",
		`{{ '{:#x}'.format(255) }}`:          "0xff",
		`{{ '{:%}'.format(0.25) }}`:          "25.000000%",
		`{{ '{:.3%}'.format(0.25) }}`:        "25.000%",
		`{{ '{!r}'.format('a') }}`:           "'a'",
		`{{ '{:*^7s}'.format('ab') }}`:       "**ab***",
		`{{ '{:c}'.format(65) }}`:            "A",
		`{{ '{:05d}'.format(-42) }}`:         "-0042",
		`{{ '{:05d}'.format(42) }}`:          "00042",
		`{{ '{:+05d}'.format(42) }}`:         "+0042",
		`{{ '{:07.2f}'.format(-3.14159) }}`:  "-003.14",
		`{{ '{:#06x}'.format(255) }}`:        "000xff",
		`{{ '{:05x}'.format(255) }}`:         "000ff",
		`{{ '{:.0f}'.format(2.5) }}`:         "2",
		`{{ '{:.0f}'.format(3.5) }}`:         "4",
		`{{ '{:.3g}'.format(1234.5) }}`:      "1.23e+03",
		`{{ '{:g}'.format(0.00001) }}`:       "1e-05",
		`{{ '{:G}'.format(1e100) }}`:         "1E+100",
		`{{ '{0[1]}'.format(['a','b']) }}`:   "b",
		`{{ '{{}}'.format() }}`:              "{}",
		`{{ 'a%s'.format() }}`:               "a%s",
		`{{ '{0}{}'.format('a','b') }}`:      "ValueError: cannot switch from manual field specification to automatic field numbering",
		`{{ '{} {0}'.format('a','b') }}`:     "ValueError: cannot switch from automatic field numbering to manual field specification",
		`{{ '{}'.format() }}`:                "IndexError: Replacement index 0 out of range for positional args tuple",
		`{{ '{2}'.format('a','b') }}`:        "IndexError: Replacement index 2 out of range for positional args tuple",
		`{{ '{:s}'.format(42) }}`:            "ValueError: Unknown format code 's' for object of type 'int'",
		`{{ '{:d}'.format('x') }}`:           "ValueError: Unknown format code 'd' for object of type 'str'",
		`{{ '{:z}'.format(1) }}`:             "ValueError: Unknown format code 'z' for object of type 'int'",
		`{{ '{0}{1'.format(1,2) }}`:          "ValueError: expected '}' before end of string",
		`{{ '{!x}'.format('a') }}`:           "ValueError: Invalid conversion character",
		`{{ '{:05s}'.format('x') }}`:         "ValueError: '=' alignment not allowed in string format specifier",
		`{{ '{:=5s}'.format('x') }}`:         "ValueError: '=' alignment not allowed in string format specifier",
		`{{ '{:-1}'.format('a') }}`:          "ValueError: Sign not allowed in string format specifier",
		`{{ '{:+5s}'.format('x') }}`:         "ValueError: Sign not allowed in string format specifier",
		`{{ '{:#5s}'.format('x') }}`:         "ValueError: Alternate form (#) not allowed with string type",
	}
	for src, want := range cases {
		if isErrExpect(want) {
			assertErrorStr(t, src, want)
		} else {
			assertRender(t, src, want)
		}
	}
}

func TestStrSplit(t *testing.T) {
	cases := map[string]string{
		`{{ 'a b  c'.split(' ')|list }}`:    "['a', 'b', '', 'c']",
		`{{ 'a-b-c'.split('-')|list }}`:     "['a', 'b', 'c']",
		`{{ ',a,'.split(',')|list }}`:       "['', 'a', '']",
		`{{ 'ab'.split('ab')|list }}`:       "['', '']",
		`{{ 'a b  c'.split()|list }}`:       "['a', 'b', 'c']",
		`{{ 'a-b-c'.split('-', 1)|list }}`:  "['a', 'b-c']",
		`{{ 'a-b-c'.rsplit('-', 1)|list }}`: "['a-b', 'c']",
		`{{ 'abc'.split('') }}`:             "ValueError: empty separator",
	}
	for src, want := range cases {
		if isErrExpect(want) {
			assertErrorStr(t, src, want)
		} else {
			assertRender(t, src, want)
		}
	}
}

// isErrExpect reports whether the expectation names an exception.
func isErrExpect(want string) bool {
	return len(want) > 3 && (len(want) > 16 &&
		(want[:6] == "ValueE" || want[:6] == "TypeEr" || want[:6] == "IndexE" ||
			want[:6] == "KeyErr" || want[:6] == "ZeroDi" || want[:6] == "Unde")) ||
		len(want) > 16 && want[:6] == "Attrib"
}
