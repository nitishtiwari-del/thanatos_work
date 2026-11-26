package yaml

import (
	"strings"
	"testing"
)

// TestCollections checks !!omap, !!pairs, !!set and the merge key: the values
// they build and the nodes they refuse.
func TestCollections(t *testing.T) {
	for _, tc := range []struct {
		stream string
		want   string
	}{
		// An omap is a list of pairs.
		{"!!omap [a: 1, b: 2]\n", "[('a', 1), ('b', 2)]"},
		{"!!omap\n- a: 1\n- b: 2\n", "[('a', 1), ('b', 2)]"},
		// A pairs node keeps duplicate keys.
		{"!!pairs [a: 1, a: 2]\n", "[('a', 1), ('a', 2)]"},
		// A set holds its members once.
		{"!!set {? a, ? b}\n", "{'a', 'b'}"},
		{"!!set {a, a, b}\n", "{'a', 'b'}"},
		// A merge key pulls in another mapping, or a list of them, with the
		// merged keys first and the mapping's own keys overriding them. The
		// mappings of a list are merged back to front, so the first of them
		// wins for a key they share.
		{"a: &x {k: 1}\nb:\n  <<: *x\n  k: 2\n", "{'a': {'k': 1}, 'b': {'k': 2}}"},
		{"a: &x {k: 1}\nb: &y {k: 3}\nc:\n  <<: [*x, *y]\n", "{'a': {'k': 1}, 'b': {'k': 3}, 'c': {'k': 1}}"},
		{"a: &x {k: 1}\nb:\n  <<: *x\n  j: 2\n", "{'a': {'k': 1}, 'b': {'k': 1, 'j': 2}}"},
		// A merge of a scalar is refused.
		{"<<: 1\n", ""},
		// The = key is a plain string key.
		{"= : 1\n", "{'=': 1}"},
	} {
		data, err := SafeLoad(tc.stream)
		if tc.want == "" {
			marked, ok := err.(*MarkedError)
			if !ok {
				t.Errorf("%q: got %T (%v)", tc.stream, err, err)
				continue
			}
			if marked.Class != "ConstructorError" {
				t.Errorf("%q: class %q", tc.stream, marked.Class)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", tc.stream, err)
			continue
		}
		got, rerr := Repr(data)
		if rerr != nil {
			t.Errorf("%q: repr: %v", tc.stream, rerr)
			continue
		}
		if got != tc.want {
			t.Errorf("%q:\n got %s\nwant %s", tc.stream, got, tc.want)
		}
	}
	// An omap of a mapping is refused, as is one with two items.
	for _, tc := range []struct {
		stream  string
		problem string
	}{
		{"!!omap {a: 1}\n", "expected a sequence, but found mapping"},
		{"!!omap [{a: 1, b: 2}]\n", "expected a single mapping item, but found 2 items"},
		{"!!omap [1]\n", "expected a mapping of length 1, but found scalar"},
		{"!!pairs {a: 1}\n", "expected a sequence, but found mapping"},
	} {
		_, err := SafeLoad(tc.stream)
		marked, ok := err.(*MarkedError)
		if !ok {
			t.Errorf("%q: got %T (%v)", tc.stream, err, err)
			continue
		}
		if marked.Class != "ConstructorError" {
			t.Errorf("%q: class %q", tc.stream, marked.Class)
			continue
		}
		if marked.Error() == "" || !strings.Contains(marked.Error(), tc.problem) {
			t.Errorf("%q: got %q", tc.stream, marked.Error())
		}
	}
	// A merge key with a list of scalars is refused.
	_, err := SafeLoad("a:\n  <<: [1]\n")
	marked, ok := err.(*MarkedError)
	if !ok {
		t.Fatalf("got %T (%v)", err, err)
	}
	if marked.Class != "ConstructorError" ||
		!strings.Contains(marked.Error(), "expected a mapping for merging, but found scalar") {
		t.Errorf("got %s: %s", marked.Class, marked.Error())
	}
	// An unhashable key is refused.
	_, err = SafeLoad("[1, 2]: value\n")
	marked, ok = err.(*MarkedError)
	if !ok {
		t.Fatalf("got %T (%v)", err, err)
	}
	if marked.Class != "ConstructorError" || !strings.Contains(marked.Error(), "found unhashable key") {
		t.Errorf("got %s: %s", marked.Class, marked.Error())
	}
}

// contains reports whether s holds substr, as strings.Contains does.
func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
