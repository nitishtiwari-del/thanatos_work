package yaml

import (
	"math/big"
	"strings"
	"testing"
)

func TestLineBreaks(t *testing.T) {
	cases := []struct {
		stream string
		want   string
	}{
		{"a: 1\r\nb: 2\r\n", "{'a': 1, 'b': 2}"},
		{"a: 1\u0085b: 2\u0085", "{'a': 1, 'b': 2}"},
		{"a: 1\u2028b: 2\u2028", "{'a': 1, 'b': 2}"},
		{"- x\n\u2029- y\n", "['x', 'y']"},
		{"\"line\\\n  cont\"\n", "'linecont'"},
		{"a: >\r\n  x\r\n  y\r\n", "{'a': 'x y\\n'}"},
		{"a: |\u2028 x\u2028", "{'a': 'x\\u2028'}"},
		{"a: |\n  x\n  \n   y\n", "{'a': 'x\\n\\n y\\n'}"},
	}
	for _, test := range cases {
		value, err := SafeLoad(test.stream)
		if err != nil {
			t.Errorf("SafeLoad(%q): %v", test.stream, err)
			continue
		}
		if got := repr(t, value); got != test.want {
			t.Errorf("SafeLoad(%q):\n got %s\nwant %s", test.stream, got, test.want)
		}
	}
	// A line break counts as one line wherever it comes from.
	tokens, err := Scan("a: 1\r\nb: 2\r\n")
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if got := tokens[6].StartMark.Line; got != 1 {
		t.Errorf("the second key starts on line %d, want 1", got)
	}
}

func TestSerializeKeepsBlockStyles(t *testing.T) {
	cases := []struct {
		stream string
		width  int
		want   string
	}{
		{"- |\n  literal\n  text\n", 0, "- |\n  literal\n  text\n"},
		{"- |+\n  keep\n\n", 0, "- |+\n  keep\n\n...\n"},
		{"- |-\n  strip\n", 0, "- |-\n  strip\n"},
		{"- >\n  folded text\n  continues\n", 0, "- >\n  folded text continues\n"},
		{"- >\n  folded text\n  continues\n", 10, "- >\n  folded text\n  continues\n"},
		{"- >2\n   indented\n", 0, "- >2\n   indented\n"},
		{"key: 'single'\nother: \"double\"\n", 0, "key: 'single'\nother: \"double\"\n"},
		{"- | \n  tab\tinside\n", 0, "- \"tab\\tinside\\n\"\n"},
		{"a: >\n  folded with a\n\n  blank line\n", 10,
			"a: >\n  folded with\n  a\n\n  blank line\n"},
	}
	for _, test := range cases {
		node, err := Compose(test.stream, SafeLoader)
		if err != nil {
			t.Errorf("Compose(%q): %v", test.stream, err)
			continue
		}
		opts := NewDumpOptions()
		opts.Width = test.width
		out, err := Serialize(node, opts)
		if err != nil {
			t.Errorf("Serialize(%q): %v", test.stream, err)
			continue
		}
		if out != test.want {
			t.Errorf("Serialize(%q, width=%d):\n got %s\nwant %s", test.stream, test.width,
				repr(t, out), repr(t, test.want))
		}
	}
}

func TestDumpComplexKeys(t *testing.T) {
	long := NewDict()
	_ = long.Set(strings.Repeat("k", 130), big.NewInt(1))
	_ = long.Set("multi\nline", big.NewInt(2))
	want := "? " + strings.Repeat("k", 130) + "\n: 1\n? 'multi\n\n  line'\n: 2\n"
	out, err := Dump(long, NewDumpOptions())
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if out != want {
		t.Errorf("long and multiline keys:\n got %s\nwant %s", repr(t, out), repr(t, want))
	}

	tupleKey := NewDict()
	_ = tupleKey.Set(&Tuple{Items: []any{big.NewInt(1), big.NewInt(2)}}, "v")
	out, err = Dump(tupleKey, NewDumpOptions())
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if want := "? !!python/tuple\n- 1\n- 2\n: v\n"; out != want {
		t.Errorf("tuple key:\n got %s\nwant %s", repr(t, out), repr(t, want))
	}
	opts := NewDumpOptions()
	flow := true
	opts.DefaultFlowStyle = &flow
	out, err = Dump(tupleKey, opts)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if want := "{? !!python/tuple [1, 2] : v}\n"; out != want {
		t.Errorf("tuple key in flow style:\n got %s\nwant %s", repr(t, out), repr(t, want))
	}
}

func TestDumpFoldsPlainScalars(t *testing.T) {
	long := &List{Items: []any{
		"a long plain scalar that the emitter folds somewhere around the eightieth column of output",
		"short",
	}}
	cases := []struct {
		width, indent int
		want          string
	}{
		{0, 0, "- a long plain scalar that the emitter folds somewhere around the eightieth column\n" +
			"  of output\n- short\n"},
		{20, 0, "- a long plain scalar\n  that the emitter folds\n  somewhere around the\n" +
			"  eightieth column of\n  output\n- short\n"},
		{200, 0, "- a long plain scalar that the emitter folds somewhere around the eightieth " +
			"column of output\n- short\n"},
		{20, 9, "- a long plain scalar\n         that the emitter\n         folds somewhere\n" +
			"         around the eightieth\n         column of output\n- short\n"},
	}
	for _, test := range cases {
		opts := NewDumpOptions()
		opts.Width = test.width
		opts.Indent = test.indent
		out, err := Dump(long, opts)
		if err != nil {
			t.Errorf("Dump(width=%d): %v", test.width, err)
			continue
		}
		if out != test.want {
			t.Errorf("Dump(width=%d, indent=%d):\n got %s\nwant %s", test.width, test.indent,
				repr(t, out), repr(t, test.want))
		}
	}
}

func TestLoadMerges(t *testing.T) {
	cases := []struct {
		stream string
		want   string
	}{
		{"base: &b\n  - {a: 1}\n  - {b: 2}\nderived:\n  <<: *b\n  c: 3\n",
			"{'base': [{'a': 1}, {'b': 2}], 'derived': {'a': 1, 'b': 2, 'c': 3}}"},
		{"base: &b {a: 1}\nderived: {<<: *b}\n", "{'base': {'a': 1}, 'derived': {'a': 1}}"},
		{"a: &x {k: 1}\nb: {<<: *x, <<: *x}\n", "{'a': {'k': 1}, 'b': {'k': 1}}"},
	}
	for _, test := range cases {
		value, err := SafeLoad(test.stream)
		if err != nil {
			t.Errorf("SafeLoad(%q): %v", test.stream, err)
			continue
		}
		if got := repr(t, value); got != test.want {
			t.Errorf("SafeLoad(%q):\n got %s\nwant %s", test.stream, got, test.want)
		}
	}
}
