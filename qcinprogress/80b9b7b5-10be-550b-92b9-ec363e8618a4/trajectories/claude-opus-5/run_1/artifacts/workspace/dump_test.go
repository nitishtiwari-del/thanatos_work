package yaml

import (
	"math"
	"math/big"
	"testing"
)

func TestDumpValues(t *testing.T) {
	shared := &List{Items: []any{big.NewInt(1)}}
	recursive := &List{}
	recursive.Items = append(recursive.Items, recursive)
	nested := NewDict()
	_ = nested.Set("b", big.NewInt(1))
	_ = nested.Set("a", &List{Items: []any{big.NewInt(1), big.NewInt(2)}})
	set := NewSet()
	_ = set.Add("a")
	_ = set.Add("b")

	cases := []struct {
		data any
		want string
	}{
		{"hello", "hello\n...\n"},
		{big.NewInt(1), "1\n...\n"},
		{nil, "null\n...\n"},
		{true, "true\n...\n"},
		{1.5, "1.5\n...\n"},
		{1e17, "1.0e+17\n...\n"},
		{math.Inf(1), ".inf\n...\n"},
		{math.Inf(-1), "-.inf\n...\n"},
		{math.NaN(), ".nan\n...\n"},
		{&List{}, "[]\n"},
		{NewDict(), "{}\n"},
		{&List{Items: []any{big.NewInt(1), big.NewInt(2)}}, "- 1\n- 2\n"},
		{nested, "a:\n- 1\n- 2\nb: 1\n"},
		{&List{Items: []any{shared, shared}}, "- &id001\n  - 1\n- *id001\n"},
		{recursive, "&id001\n- *id001\n"},
		{set, "!!set\na: null\nb: null\n"},
		{[]byte{0, 1, 2}, "!!binary |\n  AAEC\n"},
		{&Tuple{Items: []any{big.NewInt(1)}}, "!!python/tuple\n- 1\n"},
		{&Complex{Real: 1, Imag: 2}, "!!python/complex '1.0+2.0j'\n"},
		{&Date{Year: 2001, Month: 12, Day: 14}, "2001-12-14\n...\n"},
		{&DateTime{Year: 2001, Month: 12, Day: 14, Hour: 21, Minute: 59, Second: 43,
			Microsecond: 100000, TZ: &Timezone{OffsetMicroseconds: 3600000000}},
			"2001-12-14 21:59:43.100000+01:00\n...\n"},
		{&DateTime{Year: 2001, Month: 12, Day: 14}, "2001-12-14 00:00:00\n...\n"},
		{"é", "\"\\xE9\"\n"},
		{"a\nb", "'a\n\n  b'\n"},
		{"x: y", "'x: y'\n"},
		{"", "''\n"},
	}
	for _, test := range cases {
		out, err := Dump(test.data, NewDumpOptions())
		if err != nil {
			t.Errorf("Dump(%s): %v", repr(t, test.data), err)
			continue
		}
		if out != test.want {
			t.Errorf("Dump(%s):\n got %s\nwant %s", repr(t, test.data),
				repr(t, out), repr(t, test.want))
		}
	}
}

func TestDumpScalarStyles(t *testing.T) {
	cases := []struct {
		scalar string
		want   string
	}{
		{" x", "' x'\n"},
		{"x ", "'x '\n"},
		{"x\n", "'x\n\n  '\n"},
		{"a  b", "a  b\n...\n"},
		{"a\n\nb", "'a\n\n\n  b'\n"},
		{"-", "'-'\n"},
		{"- x", "'- x'\n"},
		{"? x", "'? x'\n"},
		{"#c", "'#c'\n"},
		{"x#c", "x#c\n...\n"},
		{"[x]", "'[x]'\n"},
		{"null", "'null'\n"},
		{"0x1f", "'0x1f'\n"},
		{"~", "'~'\n"},
		{"'x'", "'''x'''\n"},
		{"x'y", "x'y\n...\n"},
		{"\"x\"", "'\"x\"'\n"},
		{"a\tb", "\"a\\tb\"\n"},
		{"\x00", "\"\\0\"\n"},
		{"\x1b", "\"\\e\"\n"},
		{"--- x", "'--- x'\n"},
		{"a\u2028b", "\"a\\Lb\"\n"},
		{"\u00a0x", "\"\\_x\"\n"},
		{"\ufeff", "\"\\uFEFF\"\n"},
		{"a\rb", "\"a\\rb\"\n"},
		{pyString([]rune{0xd800}), "\"\\uD800\"\n"},
		{"\U0001F600", "\"\\U0001F600\"\n"},
	}
	for _, test := range cases {
		out, err := Dump(test.scalar, NewDumpOptions())
		if err != nil {
			t.Errorf("Dump(%q): %v", test.scalar, err)
			continue
		}
		if out != test.want {
			t.Errorf("Dump(%q):\n got %s\nwant %s", test.scalar, repr(t, out), repr(t, test.want))
		}
	}
}

func TestDumpAllowUnicode(t *testing.T) {
	cases := []struct {
		scalar string
		want   string
	}{
		{"é", "é\n...\n"},
		{"\u00a0x", "\u00a0x\n...\n"},
		{"\U0001F600", "\U0001F600\n...\n"},
		{"\ufeff", "\"\\uFEFF\"\n"},
		{pyString([]rune{0xd800}), "\"\\uD800\"\n"},
	}
	opts := NewDumpOptions()
	opts.AllowUnicode = true
	for _, test := range cases {
		out, err := Dump(test.scalar, opts)
		if err != nil {
			t.Errorf("Dump(%q): %v", test.scalar, err)
			continue
		}
		if out != test.want {
			t.Errorf("Dump(%q):\n got %s\nwant %s", test.scalar, repr(t, out), repr(t, test.want))
		}
	}
	// The writer of a double quoted scalar keeps no character above U+FFFD,
	// whatever allow_unicode says, and the analyzer calls U+10FFFF itself
	// special.
	quoted := opts
	quoted.DefaultStyle = "\""
	out, err := Dump("\U0001F600", quoted)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if want := "\"\\U0001F600\"\n"; out != want {
		t.Errorf("astral in a quoted scalar:\n got %s\nwant %s", repr(t, out), repr(t, want))
	}
	out, err = Dump("\U0010FFFF", opts)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if want := "\"\\U0010FFFF\"\n"; out != want {
		t.Errorf("the last code point:\n got %s\nwant %s", repr(t, out), repr(t, want))
	}
	withEncoding := opts
	withEncoding.Encoding = "utf-8"
	out, err = Dump("\U0001F600", withEncoding)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if got, want := string(out.([]byte)), "\xf0\x9f\x98\x80\n...\n"; got != want {
		t.Errorf("astral encoded: got %q, want %q", got, want)
	}
}

// documents is the pair of documents the option tests dump.
func documents(t *testing.T) []any {
	t.Helper()
	nested := NewDict()
	inner := NewDict()
	_ = inner.Set("x", big.NewInt(1))
	_ = inner.Set("y", &List{Items: []any{big.NewInt(1), big.NewInt(2)}})
	_ = nested.Set("key", inner)
	_ = nested.Set("list", &List{Items: []any{"a", "b"}})
	return []any{nested, "é\nlong text that goes on and on and on past the margin"}
}

func TestDumpOptions(t *testing.T) {
	const blockText = "key:\n  x: 1\n  y:\n  - 1\n  - 2\nlist:\n- a\n- b\n"
	const quoted = "\"\\xE9\\nlong text that goes on and on and on past the margin\"\n"
	cases := []struct {
		name  string
		apply func(*DumpOptions)
		want  string
	}{
		{"default", func(o *DumpOptions) {}, blockText + "--- " + quoted},
		{"canonical", func(o *DumpOptions) { o.Canonical = true },
			"---\n!!map {\n  ? !!str \"key\"\n  : !!map {\n    ? !!str \"x\"\n" +
				"    : !!int \"1\",\n    ? !!str \"y\"\n    : !!seq [\n      !!int \"1\",\n" +
				"      !!int \"2\",\n    ],\n  },\n  ? !!str \"list\"\n  : !!seq [\n" +
				"    !!str \"a\",\n    !!str \"b\",\n  ],\n}\n---\n!!str " + quoted},
		{"flow", func(o *DumpOptions) { flow := true; o.DefaultFlowStyle = &flow },
			"{key: {x: 1, y: [1, 2]}, list: [a, b]}\n--- " + quoted},
		{"flow-none", func(o *DumpOptions) { o.DefaultFlowStyle = nil },
			"key:\n  x: 1\n  y: [1, 2]\nlist: [a, b]\n--- " + quoted},
		{"indent-7", func(o *DumpOptions) { o.Indent = 7 },
			"key:\n       x: 1\n       y:\n       - 1\n       - 2\nlist:\n- a\n- b\n--- " + quoted},
		{"indent-out-of-range", func(o *DumpOptions) { o.Indent = 1 }, blockText + "--- " + quoted},
		{"width-20", func(o *DumpOptions) { o.Width = 20 },
			blockText + "--- \"\\xE9\\nlong text that\\\n  \\ goes on and on and\\\n" +
				"  \\ on past the margin\"\n"},
		{"width-out-of-range", func(o *DumpOptions) { o.Width = 1 }, blockText + "--- " + quoted},
		{"explicit", func(o *DumpOptions) { o.ExplicitStart = true; o.ExplicitEnd = true },
			"---\n" + blockText + "...\n--- " + quoted + "...\n"},
		{"version", func(o *DumpOptions) {
			o.Version = &Tuple{Items: []any{big.NewInt(1), big.NewInt(1)}}
		}, "%YAML 1.1\n---\n" + blockText + "%YAML 1.1\n--- " + quoted},
		{"tags", func(o *DumpOptions) { o.Tags = map[string]string{"!": "!foo!"} },
			"%TAG ! !foo!\n---\n" + blockText + "%TAG ! !foo!\n--- " + quoted},
		{"line-break", func(o *DumpOptions) { o.LineBreak = "\r\n" },
			"key:\r\n  x: 1\r\n  y:\r\n  - 1\r\n  - 2\r\nlist:\r\n- a\r\n- b\r\n--- " +
				"\"\\xE9\\nlong text that goes on and on and on past the margin\"\r\n"},
		{"default-style-literal", func(o *DumpOptions) { o.DefaultStyle = "|" },
			"\"key\":\n  \"x\": !!int |-\n    1\n  \"y\":\n  - !!int |-\n    1\n" +
				"  - !!int |-\n    2\n\"list\":\n- |-\n  a\n- |-\n  b\n--- " + quoted},
		{"default-style-quoted", func(o *DumpOptions) { o.DefaultStyle = "\"" },
			"\"key\":\n  \"x\": !!int \"1\"\n  \"y\":\n  - !!int \"1\"\n  - !!int \"2\"\n" +
				"\"list\":\n- \"a\"\n- \"b\"\n--- " + quoted},
		{"width-and-indent", func(o *DumpOptions) { o.Width = 12; o.Indent = 4 },
			"key:\n    x: 1\n    y:\n    - 1\n    - 2\nlist:\n- a\n- b\n" +
				"--- \"\\xE9\\nlong\\\n    \\ text that\\\n    \\ goes on\\\n" +
				"    \\ and on and\\\n    \\ on past\\\n    \\ the margin\"\n"},
	}
	for _, test := range cases {
		opts := NewDumpOptions()
		test.apply(&opts)
		out, err := DumpAll(documents(t), opts)
		if err != nil {
			t.Errorf("DumpAll(%s): %v", test.name, err)
			continue
		}
		if out != test.want {
			t.Errorf("DumpAll(%s):\n got %s\nwant %s", test.name, repr(t, out), repr(t, test.want))
		}
	}
}

func TestDumpEncoding(t *testing.T) {
	opts := NewDumpOptions()
	opts.Encoding = "utf-8"
	out, err := Dump("é", opts)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if got, want := out.([]byte), []byte("\"\\xE9\"\n"); string(got) != string(want) {
		t.Errorf("utf-8: got %q, want %q", got, want)
	}
	optsUni := opts
	optsUni.AllowUnicode = true
	out, err = Dump("é", optsUni)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if got, want := string(out.([]byte)), "\xc3\xa9\n...\n"; got != want {
		t.Errorf("utf-8 allow_unicode: got %q, want %q", got, want)
	}
	// Python's utf-16 codec writes a byte order mark on every call, so the
	// emitter's every write carries one.
	opts16 := NewDumpOptions()
	opts16.Encoding = "utf-16-le"
	out, err = Dump("ab", opts16)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	if got, want := string(out.([]byte)), "\xff\xfea\x00b\x00\n\x00.\x00.\x00.\x00\n\x00"; got != want {
		t.Errorf("utf-16-le: got %q, want %q", got, want)
	}
	opts16.Encoding = "utf-16"
	out, err = Dump("ab", opts16)
	if err != nil {
		t.Fatalf("Dump: %v", err)
	}
	want := "\xff\xfe\xff\xfe" + "\xff\xfea\x00b\x00" + "\xff\xfe\n\x00" +
		"\xff\xfe.\x00.\x00.\x00" + "\xff\xfe\n\x00"
	if got := string(out.([]byte)); got != want {
		t.Errorf("utf-16: got %q, want %q", got, want)
	}
}

func TestDumpErrors(t *testing.T) {
	if _, err := SafeDump(&Complex{Real: 1}, NewDumpOptions()); err == nil ||
		err.Error() != "('cannot represent an object', (1+0j))" {
		t.Errorf("safe dump of a complex: %v", err)
	}
	if _, err := Dump(&Timezone{}, NewDumpOptions()); err == nil ||
		err.Error() != "('cannot represent an object', datetime.timezone.utc)" {
		t.Errorf("dump of a timezone: %v", err)
	}
	huge := new(big.Int).Exp(big.NewInt(10), big.NewInt(4301), nil)
	if _, err := Dump(huge, NewDumpOptions()); err == nil ||
		err.Error() != "Exceeds the limit (4300 digits) for integer string conversion; "+
			"use sys.set_int_max_str_digits() to increase the limit" {
		t.Errorf("dump of a huge int: %v", err)
	}
	if _, err := SafeDump(&Complex{}, NewDumpOptions()); err == nil {
		t.Error("safe dump of a complex: expected an error")
	} else if yamlErr, ok := err.(*YAMLError); !ok || yamlErr.Class != classRepresenterError {
		t.Errorf("safe dump of a complex: got %T %v, want a RepresenterError", err, err)
	}
}

func TestEmitEvents(t *testing.T) {
	cases := []struct {
		name   string
		events []*Event
		want   string
		err    string
	}{
		{"empty document", []*Event{
			{Kind: StreamStartEvent}, {Kind: DocumentStartEvent},
			{Kind: ScalarEvent, Implicit: [2]bool{true, false}},
			{Kind: DocumentEndEvent}, {Kind: StreamEndEvent}}, "---\n...\n", ""},
		{"explicit document", []*Event{
			{Kind: StreamStartEvent}, {Kind: DocumentStartEvent, Explicit: true},
			{Kind: ScalarEvent, Value: "x", Tag: str("!foo"), Implicit: [2]bool{false, false}},
			{Kind: DocumentEndEvent, Explicit: true}, {Kind: StreamEndEvent}},
			"--- !foo 'x'\n...\n", ""},
		{"anchor and alias", []*Event{
			{Kind: StreamStartEvent}, {Kind: DocumentStartEvent},
			{Kind: SequenceStartEvent, Implicit: [2]bool{true}, Anchor: str("a")},
			{Kind: ScalarEvent, Value: "1", Implicit: [2]bool{true, false}},
			{Kind: AliasEvent, Anchor: str("a")},
			{Kind: SequenceEndEvent}, {Kind: DocumentEndEvent}, {Kind: StreamEndEvent}},
			"&a\n- 1\n- *a\n", ""},
		{"empty mapping", []*Event{
			{Kind: StreamStartEvent}, {Kind: DocumentStartEvent},
			{Kind: MappingStartEvent, Implicit: [2]bool{true}},
			{Kind: MappingEndEvent}, {Kind: DocumentEndEvent}, {Kind: StreamEndEvent}},
			"{}\n", ""},
		{"no stream start", []*Event{{Kind: ScalarEvent}}, "",
			"expected StreamStartEvent, but got " +
				"ScalarEvent(anchor=None, tag=None, implicit=(False, False), value='')"},
		{"alias without an anchor", []*Event{
			{Kind: StreamStartEvent}, {Kind: DocumentStartEvent}, {Kind: AliasEvent}},
			"", "anchor is not specified for alias"},
		{"tag not specified", []*Event{
			{Kind: StreamStartEvent}, {Kind: DocumentStartEvent},
			{Kind: ScalarEvent, Value: "x", Implicit: [2]bool{false, false}},
			{Kind: DocumentEndEvent}, {Kind: StreamEndEvent}}, "", "tag is not specified"},
		{"bad anchor", []*Event{
			{Kind: StreamStartEvent}, {Kind: DocumentStartEvent},
			{Kind: ScalarEvent, Value: "x", Anchor: str("a b"), Implicit: [2]bool{true, false}}},
			"", "invalid character ' ' in the anchor: 'a b'"},
		{"after the stream end", []*Event{
			{Kind: StreamStartEvent}, {Kind: StreamEndEvent}, {Kind: StreamEndEvent}},
			"", "expected nothing, but got StreamEndEvent()"},
		{"bytes into a text stream", []*Event{
			{Kind: StreamStartEvent, Encoding: str("utf-8")}, {Kind: DocumentStartEvent},
			{Kind: ScalarEvent, Value: "x", Implicit: [2]bool{true, false}},
			{Kind: DocumentEndEvent}, {Kind: StreamEndEvent}},
			"", "string argument expected, got 'bytes'"},
	}
	for _, test := range cases {
		text, err := Emit(test.events, NewDumpOptions())
		switch {
		case test.err != "":
			if err == nil || err.Error() != test.err {
				t.Errorf("Emit(%s): got %v, want %q", test.name, err, test.err)
			}
		case err != nil:
			t.Errorf("Emit(%s): %v", test.name, err)
		case text != test.want:
			t.Errorf("Emit(%s):\n got %s\nwant %s", test.name, repr(t, text), repr(t, test.want))
		}
	}
}

func TestSerializeNodes(t *testing.T) {
	leaf := &Node{Kind: ScalarNode, ID: "scalar", Tag: "tag:yaml.org,2002:int", Value: "1"}
	seq := &Node{Kind: SequenceNode, ID: "sequence", Tag: "tag:yaml.org,2002:seq",
		Items: []*Node{leaf, leaf}}
	seq.Items = append(seq.Items, seq)
	out, err := Serialize(seq, NewDumpOptions())
	if err != nil {
		t.Fatalf("Serialize: %v", err)
	}
	if want := "&id002\n- &id001 1\n- *id001\n- *id002\n"; out != want {
		t.Errorf("Serialize:\n got %s\nwant %s", repr(t, out), repr(t, want))
	}
	if got, want := repr(t, seq), "SequenceNode(tag='tag:yaml.org,2002:seq', "+
		"value=[ScalarNode(tag='tag:yaml.org,2002:int', value='1'), "+
		"ScalarNode(tag='tag:yaml.org,2002:int', value='1'), "+
		"SequenceNode(tag='tag:yaml.org,2002:seq', value=[...])])"; got != want {
		t.Errorf("node repr:\n got %s\nwant %s", got, want)
	}
	if _, err := Serialize(&Node{Kind: ScalarNode, Tag: ""}, NewDumpOptions()); err == nil ||
		err.Error() != "tag must not be empty" {
		t.Errorf("empty tag: %v", err)
	}
}

func TestDumpStreamStepByStep(t *testing.T) {
	stream := NewDumpStream(NewDumpOptions())
	if err := stream.Close(); err == nil || err.Error() != "serializer is not opened" {
		t.Errorf("close before open: %v", err)
	}
	if err := stream.Open(); err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := stream.Open(); err == nil || err.Error() != "serializer is already opened" {
		t.Errorf("open twice: %v", err)
	}
	if err := stream.Represent(big.NewInt(7)); err != nil {
		t.Fatalf("represent: %v", err)
	}
	if err := stream.Serialize(&Node{Kind: ScalarNode, ID: "scalar",
		Tag: "tag:yaml.org,2002:str", Value: "x"}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	if err := stream.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if err := stream.Serialize(&Node{Kind: ScalarNode, Tag: "tag:yaml.org,2002:str"}); err == nil ||
		err.Error() != "serializer is closed" {
		t.Errorf("serialize after close: %v", err)
	}
	if got, want := stream.Output(), "7\n--- x\n...\n"; got != want {
		t.Errorf("output:\n got %s\nwant %s", repr(t, got), repr(t, want))
	}
}

func TestRoundTrip(t *testing.T) {
	streams := []string{
		"a: 1\nb:\n- 1\n- 2\nc: {d: e}\n",
		"- 2001-12-14\n- !!binary aGk=\n- .inf\n- null\n- 'yes'\n",
		"&a [*a]\n",
		"!!set {a, b}\n",
		"!!omap [{a: 1}]\n",
		"key: |\n  literal\n  text\n",
	}
	for _, stream := range streams {
		docs, err := LoadAll(stream, FullLoader)
		if err != nil {
			t.Errorf("LoadAll(%q): %v", stream, err)
			continue
		}
		text, err := DumpAll(docs, NewDumpOptions())
		if err != nil {
			t.Errorf("DumpAll(%q): %v", stream, err)
			continue
		}
		again, err := LoadAll(text.(string), FullLoader)
		if err != nil {
			t.Errorf("LoadAll(dump of %q = %q): %v", stream, text, err)
			continue
		}
		if repr(t, &List{Items: docs}) != repr(t, &List{Items: again}) {
			t.Errorf("round trip of %q:\n got %s\nwant %s", stream,
				repr(t, &List{Items: again}), repr(t, &List{Items: docs}))
		}
	}
}
