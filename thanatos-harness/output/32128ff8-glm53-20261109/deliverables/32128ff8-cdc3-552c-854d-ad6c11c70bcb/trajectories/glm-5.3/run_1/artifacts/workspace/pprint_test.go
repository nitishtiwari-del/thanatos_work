package jinja

import "testing"

// pprint.pformat's defaults the original's do_pprint calls: width 80,
// indent 1, sort_dicts True.

func TestPprint(t *testing.T) {
	cases := map[string]string{
		`{{ [1, 2]|pprint }}`: "[1, 2]",
		`{{ (1, 2)|pprint }}`: "(1, 2)",
		`{{ (1,)|pprint }}`:   "(1,)",
		`{{ []|pprint }}`:     "[]",
		`{{ ()|pprint }}`:     "()",
		`{{ {}|pprint }}`:     "{}",
		`{{ none|pprint }}`:   "None",
		`{{ 'x'|pprint }}`:    "'x'",
		`{{ 1.5|pprint }}`:    "1.5",
		`{{ [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30]|pprint }}`:        "[1,\n 2,\n 3,\n 4,\n 5,\n 6,\n 7,\n 8,\n 9,\n 10,\n 11,\n 12,\n 13,\n 14,\n 15,\n 16,\n 17,\n 18,\n 19,\n 20,\n 21,\n 22,\n 23,\n 24,\n 25,\n 26,\n 27,\n 28,\n 29,\n 30]",
		`{{ {'a': (1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30)}|pprint }}`: "{'a': (1,\n       2,\n       3,\n       4,\n       5,\n       6,\n       7,\n       8,\n       9,\n       10,\n       11,\n       12,\n       13,\n       14,\n       15,\n       16,\n       17,\n       18,\n       19,\n       20,\n       21,\n       22,\n       23,\n       24,\n       25,\n       26,\n       27,\n       28,\n       29,\n       30)}",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
	// sort_dicts sorts the keys of printed dicts
	assertRender(t, "{{ {'b': 1, 'a': 2, 'C': 3}|pprint }}", "{'C': 3, 'a': 2, 'b': 1}")
	// a cyclic list prints the recursion marker
	env, err := NewEnvironment(Options{Extensions: []string{"jinja2.ext.do"}})
	if err != nil {
		t.Fatal(err)
	}
	tpl, err := env.FromString("{% set l = [] %}{% do l.append(l) %}{{ l|pprint }}", nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := tpl.Render(nil)
	if err != nil {
		t.Fatal(err)
	}
	if out != "[<Recursion on list with id=...>]" {
		t.Errorf("cyclic pprint got %q", out)
	}
}
