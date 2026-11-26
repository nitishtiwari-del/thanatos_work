package jinja

import "testing"

// The loop context follows the original's LoopContext: index and length
// attributes, previtem and nextitem as undefined at the boundaries,
// cycle, changed, the depth of recursive loops, and its repr.

func TestLoopContext(t *testing.T) {
	cases := map[string]string{
		"{% for i in 'abc' %}{{ loop.index }}:{{ loop.index0 }}:{{ loop.revindex }}:{{ loop.revindex0 }}:{{ loop.first }}:{{ loop.last }}:{{ loop.length }};{% endfor %}": "1:0:3:2:True:False:3;2:1:2:1:False:False:3;3:2:1:0:False:True:3;",
		"{% for i in 'ab' %}[{{ loop.previtem }}|{{ loop.nextitem }}]{% endfor %}":                                                                                        "[|b][a|]",
		"{% for i in 'ab' %}[{{ loop.previtem is defined }}|{{ loop.nextitem is defined }}]{% endfor %}":                                                                  "[False|True][True|False]",
		"{% for i in [1, 2, 3] %}{{ loop.cycle('x', 'y') }}{% endfor %}":                                                                                                  "xyx",
		"{% for i in [1, 2, 3] %}{{ loop.changed(i) }},{% endfor %}":                                                                                                      "True,True,True,",
		"{% for i in [1, 1, 1] %}{{ loop.changed(i) }},{% endfor %}":                                                                                                      "True,False,False,",
		// plain nested loops are each at depth 1; only recursive
		// loops increase the depth
		"{% for i in 'ab' %}{{ loop.depth }}{{ loop.depth0 }}{% endfor %}":                                "1010",
		"{% for i in 'ab' %}{% for j in 'xy' %}{{ loop.depth }}{{ loop.depth0 }}{% endfor %}{% endfor %}": "10101010",
		"{% for i in 'ab' %}{{ loop|string }}{% endfor %}":                                                "<LoopContext 1/2><LoopContext 2/2>",
		"{% for i in [] %}x{% else %}none{% endfor %}":                                                    "none",
		"{% for i in [1, 2, 3] %}{{ i }}{% endfor %}{{ loop is defined }}":                                "123False",
		"{% for k, v in d.items() %}{{ k }}={{ v }};{% endfor %}":                                         "a=1;b=2;",
	}
	vars := NewDict()
	d := NewDict()
	d.Set(Str("a"), Int(1))
	d.Set(Str("b"), Int(2))
	vars.Set(Str("d"), d)
	for src, want := range cases {
		got, err := renderT(t, Options{}, src, vars)
		if err != nil {
			t.Errorf("%s => error %v", src, err)
			continue
		}
		if got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
	errCases := map[string]string{
		"{% for i in 'ab' %}{{ loop() }}{% endfor %}":            "TypeError: __call__() missing 1 required positional argument: 'iterable'",
		"{% for i in 'ab' recursive %}{{ loop(i) }}{% endfor %}": "RecursionError: maximum recursion depth exceeded while calling a Python object",
	}
	for src, want := range errCases {
		_, err := renderT(t, Options{}, src, nil)
		if err == nil || err.Error() != want {
			t.Errorf("%s => %v, want %q", src, err, want)
		}
	}
	// a recursive loop renders nested trees with increasing depth
	tree := func(name string, children ...*Dict) *Dict {
		d := NewDict()
		d.Set(Str("name"), Str(name))
		items := make([]Value, 0, len(children))
		for _, c := range children {
			items = append(items, c)
		}
		d.Set(Str("children"), List(items...))
		return d
	}
	vars2 := NewDict()
	vars2.Set(Str("tree"), tree("root", tree("a", tree("a1"), tree("a2")), tree("b")))
	recursive := map[string]string{
		"{% for item in tree.children recursive %}[{{ item.name }}{% if item.children %}{{ loop(item.children) }}{% endif %}]{% endfor %}":                 "[a[a1][a2]][b]",
		"{% for item in tree.children recursive %}{{ loop.depth }}:{{ item.name }};{% if item.children %}{{ loop(item.children) }}{% endif %}{% endfor %}": "1:a;2:a1;2:a2;1:b;",
		"{% for item in tree.children recursive %}{{ loop(item.children) if item.children else 'L' }}{% endfor %}":                                         "LLL",
	}
	for src, want := range recursive {
		got, err := renderT(t, Options{}, src, vars2)
		if err != nil {
			t.Errorf("%s => error %v", src, err)
			continue
		}
		if got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
}
