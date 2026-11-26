package jinja

import "testing"

// Expectations below follow CPython 3.12's printf-style formatting and
// the format filter, verified against the original.

func TestPercentFormat(t *testing.T) {
	cases := map[string]string{
		`{{ '%s %s!'|format('Hello', 'World') }}`:                                       "Hello World!",
		`{{ '%(name)s is %(age)d'|format(name='Bob', age=42) }}`:                        "Bob is 42",
		`{{ '%d %s %g %x %o %f %e %c %%'|format(42, 'x', 1.5, 255, 8, 1.5, 1.5, 65) }}`: "42 x 1.5 ff 10 1.500000 1.500000e+00 A %",
		`{{ '%.2f'|format(1.005) }}`:                                                    "1.00",
		`{{ '%10.2f|%-10d| %+d| % d'|format(1.5, 42, 42, 42) }}`:                        "      1.50|42        | +42|  42",
		`{{ '%#x %#o'|format(255, 8) }}`:                                                "0xff 010",
		`{{ '%08.3f'|format(1.5) }}`:                                                    "0001.500",
		`{{ '%a'|format('x') }}`:                                                        "'x'",
		`{{ '%s'|format(1.0) }}`:                                                        "1.0",
		`{{ '%r'|format(1.0) }}`:                                                        "1.0",
		`{{ '%.3s'|format('abcdef') }}`:                                                 "abc",
		`{{ '%-8s|'|format('ab') }}`:                                                    "ab      |",
		`{{ '%*d'|format(5, 42) }}`:                                                     "   42",
		`{{ 'a' % 2 }}`:                                                                 "a",
		`{{ '%%s' % 1 }}`:                                                               "%s",
		`{{ '%s' % [1,2] }}`:                                                            "[1, 2]",
		`{{ '%s' % {'a': 1} }}`:                                                         "{'a': 1}",
		`{{ '%(a)s %s' % {'a': 1} }}`:                                                   "1 {'a': 1}",
		`{{ '%(a)s %(b)s' % {'a': 1, 'b': 2} }}`:                                        "1 2",
		`{{ '%s' % (1,) }}`:                                                             "1",
		`{{ '%d' % true }}`:                                                             "1",
		`{{ '%x' % true }}`:                                                             "1",
		`{{ '%s' % 2.0 }}`:                                                              "2.0",
		`{{ '%g' % 0.00001 }}`:                                                          "1e-05",
		`{{ '%e' % 0.00001 }}`:                                                          "1.000000e-05",
		`{{ '%.3g' % 1234.5678 }}`:                                                      "1.23e+03",
		`{{ '%5s|' % 'ab' }}`:                                                           "   ab|",
		`{{ '%-5s|' % 'ab' }}`:                                                          "ab   |",
		`{{ '%.2s' % 'abcdef' }}`:                                                       "ab",
		`{{ '%c' % 'A' }}|{{ '%c' % 65 }}`:                                              "A|A",
		`{{ '%r' % 'ab' }}`:                                                             "'ab'",
		`{{ '%i' % -5 }}`:                                                               "-5",
		`{{ '%u' % 5 }}`:                                                                "5",
		`{{ '%s' % true }}`:                                                             "True",
		`{{ '%d' % -7 }}`:                                                               "-7",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}

func TestPercentFormatErrors(t *testing.T) {
	cases := map[string]string{
		`{{ '%b'|format(5) }}`:     "ValueError: unsupported format character 'b'",
		`{{ '%(a)s' % 1 }}`:        "TypeError: format requires a mapping",
		`{{ '%s %s' % (1,) }}`:     "TypeError: not enough arguments for format string",
		`{{ '%s' % (1, 2) }}`:      "TypeError: not all arguments converted during string formatting",
		`{{ '%s %s' % {'a': 1} }}`: "TypeError: not enough arguments for format string",
		`{{ '%d' % 'x' }}`:         "TypeError: %d format: a number is required, not str",
		`{{ '%d' % 2.0 }}`:         "TypeError: %d format: a real number is required, not float",
		`{{ '%x' % 2.0 }}`:         "TypeError: %x format: an integer is required, not float",
		`{{ '%x' % 'x' }}`:         "TypeError: %x format: an integer is required, not str",
	}
	for src, want := range cases {
		assertErrorStr(t, src, want)
	}
}
