package jinja

import "testing"

// A generator from a filter must be iterable in a for loop the way the
// original's iterators are.

func TestGeneratorIteration(t *testing.T) {
	g := generatorOfSlice([]Value{mkStr("a"), mkStr("b")})
	it, err := iterOf(g)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for {
		v, done, e := it()
		if e != nil {
			t.Fatal(e)
		}
		if done {
			break
		}
		s, _ := ToString(v)
		got = append(got, s)
	}
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("iterOf over generator got %v", got)
	}
	// a generator is exhausted after one pass, like the original's
	v, done, e := it()
	if e != nil {
		t.Fatal(e)
	}
	if !done || v != nil {
		t.Fatalf("expected exhaustion, got %v %v", v, done)
	}
}

// for loops iterate filters that return generators, like d|items.

func TestForOverGenerator(t *testing.T) {
	assertVars(t, "{% for k, v in d|items %}[{{ k }}:{{ v }}]{% endfor %}",
		"[a:1][b:2]", "d", testValue(t, map[string]interface{}{"a": 1, "b": 2}))
	assertRender(t, "{% set g = {'x': 9}|items %}{% for i in g %}{{ i[0] }}{{ i[1] }}{% endfor %}", "x9")
}
