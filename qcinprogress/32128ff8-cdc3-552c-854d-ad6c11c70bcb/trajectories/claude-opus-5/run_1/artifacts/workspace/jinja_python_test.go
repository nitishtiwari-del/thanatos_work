package jinja

import "testing"

// TestPythonSemantics pins down results that follow from CPython's behaviour.
func TestPythonSemantics(t *testing.T) {
	e := mustEnv(t, Options{})
	checkRenders(t, e, []renderCase{
		{"{{ 1000000000000000000000 }}", "1000000000000000000000"},
		{"{{ 3 % -2 }}", "-1"},
		{"{{ -3 % 2 }}", "1"},
		{"{{ 7.5 // 2 }}", "3.0"},
		{"{{ 7.5 % 2 }}", "1.5"},
		{"{{ 2 ** -1 }}", "0.5"},
		{"{{ 10 ** 20 }}", "100000000000000000000"},
		{"{{ 1.0 }}", "1.0"},
		{"{{ 100.0 / 3 }}", "33.333333333333336"},
		{"{{ 5 // 2.0 }}", "2.0"},
		{"{{ 1 == true }}", "True"},
		{"{{ [1] == [1.0] }}", "True"},
		{"{{ none == false }}", "False"},
		{"{{ {} == [] }}", "False"},
		{"{{ (1,) < (1, 2) }}", "True"},
		{"{{ 'B' < 'a' }}", "True"},
		{"{{ 0.1 + 0.2 == 0.3 }}", "False"},
		{"{{ '%d%%' % 5 }}", "5%"},
		{"{{ '{:.3}'.format(1.23456) }}", "1.23"},
		{"{{ '{:^7}'.format('ab') }}", "  ab   "},
		{"{{ '{!r}'.format('a') }}", "'a'"},
		{"{{ 1.23456|round(3) }}", "1.235"},
		{"{{ 255|string }}", "255"},
		{"{{ 'ß'|upper }}", "SS"},
		{"{{ 'Ünïcødé'|upper }}", "ÜNÏCØDÉ"},
		{"{{ 'abc'|truncate(2, true, '') }}", "abc"},
		{"{{ [1, 2, 3]|batch(2, 'x')|list }}", "[[1, 2], [3, 'x']]"},
		{"{{ [1, 2, 3]|slice(2, 'x')|list }}", "[[1, 2], [3, 'x']]"},
		{"{{ {'a': 1, 'b': 2}|dictsort|first }}", "('a', 1)"},
		{"{{ ''|wordcount }}", "0"},
		{"{{ [[1, 2], [3]]|sum(start=[]) }}", "[1, 2, 3]"},
		{"{{ 'x'|list|join }}", "x"},
		{"{{ 1|string|length }}", "1"},
		{"{{ 'a'|center(4)|length }}", "4"},
		{"{{ 'aaa'|replace('a', 'b', 2) }}", "bba"},
		{"{{ 'a,b,c'.split(',', 1) }}", "['a', 'b,c']"},
		{"{{ 'a,b,c'.rsplit(',', 1) }}", "['a,b', 'c']"},
		{"{{ ' a b '.split() }}", "['a', 'b']"},
		{"{{ 'a\\nb'.splitlines() }}", "['a', 'b']"},
		{"{{ 'ab'.partition('b') }}", "('a', 'b', '')"},
		{"{{ 'ab'.removeprefix('a') }}", "b"},
		{"{{ 'a\\tb'.expandtabs(4) }}", "a   b"},
		{"{{ '-'.join(['a', 'b']) }}", "a-b"},
		{"{{ 'abc'.index('b') }}", "1"},
		{"{{ 'abc'.count('') }}", "4"},
		{"{{ 'Hello'.swapcase() }}", "hELLO"},
		{"{{ \"they're\".title() }}", "They'Re"},
		{"{{ 'a-b c'|title }}", "A-B C"},
		{"{{ '12'.isdigit() }}{{ '1a'.isalnum() }}{{ ' '.isspace() }}", "TrueTrueTrue"},
		{"{{ [3, 1, 2]|sort|join(',') }}", "1,2,3"},
		{"{{ (1).numerator }}{{ (1).denominator }}", "11"},
		{"{{ 2.0.is_integer() }}", "True"},
		{"{{ {'a': 1}.get('b', 2) }}", "2"},
		{"{{ {'a': 1}.setdefault('b', 3) }}", "3"},
		{"{{ [1, 2].index(2) }}", "1"},
	}, NewDict())

	errCases := []struct {
		source string
		class  string
		msg    string
	}{
		{"{{ '%s' % (1, 2) }}", "TypeError", "not all arguments converted during string formatting"},
		{"{{ '%d' % 'a' }}", "TypeError", "%d format: a real number is required, not str"},
		{"{{ '{:d}'.format(1.5) }}", "ValueError", "Unknown format code 'd' for object of type 'float'"},
		{"{{ [1, 2].remove(3) }}", "ValueError", "list.remove(x): x not in list"},
		{"{{ [].pop() }}", "IndexError", "pop from empty list"},
		{"{{ {}.popitem() }}", "KeyError", "'popitem(): dictionary is empty'"},
		{"{{ [1, 2].index(3) }}", "ValueError", "3 is not in list"},
		{"{{ 'abc'.index('x') }}", "ValueError", "substring not found"},
		{"{{ 'abc'.upper(1) }}", "TypeError", "str.upper() takes no arguments (1 given)"},
		{"{{ ''.join([1]) }}", "TypeError", "sequence item 0: expected str instance, int found"},
		{"{{ {'a': 1} > {'b': 2} }}", "TypeError",
			"'>' not supported between instances of 'dict' and 'dict'"},
		{"{{ [1, 2] * 'a' }}", "TypeError", "can't multiply sequence by non-int of type 'str'"},
		{"{{ undefined_value|int }}", "UndefinedError", "'undefined_value' is undefined"},
		{"{{ undefined_value|float }}", "UndefinedError", "'undefined_value' is undefined"},
	}
	for _, c := range errCases {
		_, err := render(t, e, c.source, NewDict())
		if err == nil {
			t.Errorf("%q: expected error", c.source)
			continue
		}
		je, ok := err.(*Error)
		if !ok {
			t.Errorf("%q: not a jinja error: %v", c.source, err)
			continue
		}
		if je.Class != c.class || je.Message != c.msg {
			t.Errorf("%q: got %s: %s, want %s: %s", c.source, je.Class, je.Message, c.class, c.msg)
		}
	}
}
