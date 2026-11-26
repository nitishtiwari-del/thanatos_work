package jinja

import "testing"

// Recursive loops render nested data, loop(item) rejects scalars the
// way the original does, and runaway recursion fails with the
// recursion error instead of exhausting the stack.

func TestRecursiveLoops(t *testing.T) {
	cases := map[string]string{
		`{% for item in [1,[2,3],4] recursive %}{{ item }}{% if item is not number %}({{ loop(item) }}){% endif %}{% endfor %}`:                "1[2, 3](23)4",
		`{% for item in [1,[2,3],4] recursive %}{{ loop.depth }}:{{ item }}{% if item is iterable %}({{ loop(item) }}){% endif %}{% endfor %}`: "1:11:[2, 3](2:22:3)1:4",
		`{% for i in [1,2] recursive %}{{ loop.index0 }}{{ i }}{% if loop.depth == 0 %}{{ loop([3]) }}{% endif %}{% endfor %}`:                 "0112",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
	assertErrorStr(t, `{% for item in [1,2,3] recursive %}{{ loop(item) }}{% endfor %}`,
		"TypeError: 'int' object is not iterable")
	assertErrorStr(t, `{% for i in [1,2] recursive %}{{ loop([3,4]) }}{% endfor %}`,
		"RecursionError: maximum recursion depth exceeded while calling a Python object")
}

func TestLoopControls(t *testing.T) {
	env, err := NewEnvironment(Options{Extensions: []string{"jinja2.ext.loopcontrols"}})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	cases := map[string]string{
		"{% for i in [1,2,3,4,5] %}{% if i == 2 %}{% continue %}{% endif %}{{ i }}{% endfor %}":                                                                                     "1345",
		"{% for i in [1,2,3,4,5] %}{% if i == 3 %}{% break %}{% endif %}{{ i }}{% endfor %}":                                                                                        "12",
		"{% for i in [1,2,3,4] if i != 2 %}{% if i == 3 %}{% continue %}{% endif %}{{ i }}{% endfor %}":                                                                             "14",
		"{% for i in [1,2,3,4] if i != 2 %}{% if i == 3 %}{% break %}{% endif %}{{ i }}{% endfor %}":                                                                                "1",
		"{% for i in [1,2,3] %}{{ i }}{% for j in [1,2,3] %}{% if j == 2 %}{% break %}{% endif %}{{ i }}{{ j }}{% endfor %}{% endfor %}":                                            "111221331",
		"{% for i in [1,2,3] %}{% if i == 2 %}{% continue %}{% endif %}{{ i }}{% for j in [1,2,3] %}{% if j == 2 %}{% continue %}{% endif %}{{ i }}{{ j }}{% endfor %}{% endfor %}": "1111333133",
		`{% for item in [1,2,3] recursive %}{% if item == 2 %}{% continue %}{% endif %}{{ item }}{% endfor %}`:                                                                      "13",
	}
	for src, want := range cases {
		tpl, err := env.FromString(src, nil)
		if err != nil {
			t.Errorf("%s => parse error %v", src, err)
			continue
		}
		out, rerr := tpl.Render(nil)
		if rerr != nil {
			t.Errorf("%s => error %v", src, rerr)
			continue
		}
		if out != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, out, want)
		}
	}
}
