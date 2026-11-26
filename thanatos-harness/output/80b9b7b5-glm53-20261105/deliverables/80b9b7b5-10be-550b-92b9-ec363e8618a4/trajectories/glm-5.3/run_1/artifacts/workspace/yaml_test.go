package yaml

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

// wantRepr loads a document with the safe loader and compares repr(data).
func wantLoad(t *testing.T, stream, want string) {
	t.Helper()
	data, err := SafeLoad(stream)
	if err != nil {
		t.Fatalf("SafeLoad(%q) error: %v", stream, err)
	}
	got, rerr := Repr(data)
	if rerr != nil {
		t.Fatalf("Repr error: %v", rerr)
	}
	if got != want {
		t.Errorf("SafeLoad(%q):\n got %s\nwant %s", stream, got, want)
	}
}

func TestLoadScalars(t *testing.T) {
	cases := []struct{ stream, want string }{
		{"a: 1", "{'a': 1}"},
		{"a: 1.5", "{'a': 1.5}"},
		{"a: 'x'", "{'a': 'x'}"},
		{"a: [1, 2, 3]", "{'a': [1, 2, 3]}"},
		{"a: {b: c}", "{'a': {'b': 'c'}}"},
		{"- 1\n- 2\n", "[1, 2]"},
		{"a: null", "{'a': None}"},
		{"a:", "{'a': None}"},
		{"a: ~", "{'a': None}"},
		{"a: true", "{'a': True}"},
		{"a: True", "{'a': True}"},
		{"a: yes", "{'a': True}"},
		{"a: no", "{'a': False}"},
		{"a: on", "{'a': True}"},
		{"a: .inf", "{'a': inf}"},
		{"a: -.inf", "{'a': -inf}"},
		{"a: .nan", "{'a': nan}"},
		{"a: 0x1A", "{'a': 26}"},
		// 0o is not a prefix the resolver knows, and a float needs a dot.
		{"a: 0o17", "{'a': '0o17'}"},
		{"a: 1e3", "{'a': '1e3'}"},
		{"a: 0b101", "{'a': 5}"},
		{"a: 1_000", "{'a': 1000}"},
		{"a: 12:30", "{'a': 750}"},
		{"a: 1:2:3", "{'a': 3723}"},
		{"a: 1900-07-13", "{'a': datetime.date(1900, 7, 13)}"},
		{"a: 2001-12-14t21:59:43.10-05:00", "{'a': datetime.datetime(2001, 12, 14, 21, 59, 43, 100000, tzinfo=datetime.timezone(datetime.timedelta(days=-1, seconds=68400)))}"},
		{"a: !!binary aGVsbG8=\n", "{'a': b'hello'}"},
		{"a: !!set {x, y}", "{'a': {'x', 'y'}}"},
		{"a: !!str 12", "{'a': '12'}"},
		{"a: !!int '12'", "{'a': 12}"},
		{"a: 2001-12-14 21:59:43.10 -5", "{'a': datetime.datetime(2001, 12, 14, 21, 59, 43, 100000, tzinfo=datetime.timezone(datetime.timedelta(days=-1, seconds=68400)))}"},
		{"a: 2001-12-14 21:59:43", "{'a': datetime.datetime(2001, 12, 14, 21, 59, 43)}"},
		{"[]", "[]"},
		{"{}", "{}"},
		{"", "None"},
		{"a: &x 1\nb: *x", "{'a': 1, 'b': 1}"},
	}
	for _, c := range cases {
		wantLoad(t, c.stream, c.want)
	}
}

func TestUnhashableKey(t *testing.T) {
	// A sequence key is refused by the constructor.
	_, err := SafeLoad("? - a\n: - b\n")
	if err == nil {
		t.Fatal("expected an error")
	}
	merr, ok := err.(*MarkedError)
	if !ok {
		t.Fatalf("expected *MarkedError, got %T: %v", err, err)
	}
	if merr.Class != "ConstructorError" {
		t.Errorf("class: %s", merr.Class)
	}
	want := "while constructing a mapping\n" +
		"  in \"<unicode string>\", line 1, column 1:\n" +
		"    ? - a\n" +
		"    ^\n" +
		"found unhashable key\n" +
		"  in \"<unicode string>\", line 1, column 3:\n" +
		"    ? - a\n" +
		"      ^"
	if merr.Error() != want {
		t.Errorf("got:\n%q\nwant:\n%q", merr.Error(), want)
	}
}

func TestPythonTags(t *testing.T) {
	cases := []struct{ stream, want string }{
		{"!!python/none x", "None"},
		{"!!python/none ''", "None"},
		{"!!python/bool 'true'", "True"},
		{"!!python/str 'x'", "'x'"},
		{"!!python/bytes 'aGVsbG8='", "b'hello'"},
		{"!!python/int '12'", "12"},
		{"!!python/long '12'", "12"},
		{"!!python/float '1.5'", "1.5"},
		{"!!python/complex '1+2j'", "(1+2j)"},
		{"!!python/list [1, 2]", "[1, 2]"},
		{"!!python/tuple [1, 2]", "(1, 2)"},
		{"!!python/dict {a: 1}", "{'a': 1}"},
	}
	for _, c := range cases {
		data, err := FullLoad(c.stream)
		if err != nil {
			t.Errorf("FullLoad(%q) error: %v", c.stream, err)
			continue
		}
		got, rerr := Repr(data)
		if rerr != nil {
			t.Errorf("Repr error: %v", rerr)
			continue
		}
		if got != c.want {
			t.Errorf("FullLoad(%q) = %s, want %s", c.stream, got, c.want)
		}
	}
	// The safe loader refuses the python tags.
	_, err := SafeLoad("!!python/str 'x'")
	if err == nil {
		t.Fatal("expected an error for a python tag under the safe loader")
	}
	merr, ok := err.(*MarkedError)
	if !ok {
		t.Fatalf("expected *MarkedError, got %T: %v", err, err)
	}
	if !strings.Contains(merr.Error(), "could not determine a constructor for the tag 'tag:yaml.org,2002:python/str'") {
		t.Errorf("error: %q", merr.Error())
	}
}

func TestLoadAliasesAndCycles(t *testing.T) {
	// Two aliases to one anchor are the same object.
	data, err := SafeLoad("a: &x [1]\nb: *x\n")
	if err != nil {
		t.Fatal(err)
	}
	d := data.(*Dict)
	a, _, _ := d.Get("a")
	b, _, _ := d.Get("b")
	if a != b {
		t.Errorf("alias did not load to the same object: %v %v", a, b)
	}
	// A cyclic document loads.
	data, err = SafeLoad("&a [*a]\n")
	if err != nil {
		t.Fatalf("cyclic document: %v", err)
	}
	l := data.(*List)
	if l.Items[0] != any(l) {
		t.Errorf("cyclic document did not load to a cycle")
	}
	got, rerr := Repr(data)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if got != "[[...]]" {
		t.Errorf("repr of cyclic: got %q", got)
	}
	// A cyclic mapping loads, prints and dumps back with a generated anchor.
	data, err = SafeLoad("&m {a: *m}\n")
	if err != nil {
		t.Fatalf("cyclic mapping: %v", err)
	}
	got, rerr = Repr(data)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if got != "{'a': {...}}" {
		t.Errorf("repr of cyclic mapping: got %q", got)
	}
	out, derr := Dump(data, NewDumpOptions())
	if derr != nil {
		t.Fatal(derr)
	}
	if out != "&id001\na: *id001\n" {
		t.Errorf("dump of cyclic mapping: got %q", out)
	}
}

func TestDictKeyRules(t *testing.T) {
	d := NewDict()
	if err := d.Set(big.NewInt(1), "int"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set(1.0, "float"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set(true, "bool"); err != nil {
		t.Fatal(err)
	}
	if d.Len() != 1 {
		t.Errorf("1, 1.0 and True are one key, got %d", d.Len())
	}
	if err := d.Set(false, "false"); err != nil {
		t.Fatal(err)
	}
	if d.Len() != 2 {
		t.Errorf("expected 2 keys, got %d", d.Len())
	}
	// The first key object stays and the last value wins.
	if err := d.Set(big.NewInt(1), "again"); err != nil {
		t.Fatal(err)
	}
	keys := d.Keys()
	if len(keys) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(keys))
	}
	if _, ok := keys[0].(*big.Int); !ok {
		t.Errorf("the first key object is kept, got %T", keys[0])
	}
	v, _, _ := d.Get(true)
	if v != "again" {
		t.Errorf("the last value assigned wins, got %v", v)
	}
	// An unhashable key raises TypeError.
	err := d.Set(&List{}, "x")
	if err == nil {
		t.Fatal("expected TypeError for a list key")
	}
	perr, ok := err.(*PyError)
	if !ok {
		t.Fatalf("expected *PyError, got %T", err)
	}
	if perr.Class != "TypeError" || perr.Msg != "unhashable type: 'list'" {
		t.Errorf("got %s: %s", perr.Class, perr.Msg)
	}
	// 1e100 and 10**100 are different keys, the float's exact value rules.
	if err := d.Set(1e100, "f"); err != nil {
		t.Fatal(err)
	}
	if err := d.Set(new(big.Int).Exp(big.NewInt(10), big.NewInt(100), nil), "i"); err != nil {
		t.Fatal(err)
	}
	if d.Len() != 4 {
		t.Errorf("1e100 and 10**100 are different keys, got %d keys", d.Len())
	}
}

func TestSetRules(t *testing.T) {
	s := NewSet()
	if err := s.Add(big.NewInt(2)); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(big.NewInt(1)); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(big.NewInt(1)); err != nil {
		t.Fatal(err)
	}
	if s.Len() != 2 {
		t.Fatalf("expected 2 items, got %d", s.Len())
	}
	items := s.Items()
	if len(items) != 2 || items[0].(*big.Int).Cmp(big.NewInt(1)) != 0 {
		t.Errorf("a set of integers is ascending, got %v", items)
	}
	got, err := Repr(s)
	if err != nil {
		t.Fatal(err)
	}
	if got != "{1, 2}" {
		t.Errorf("repr of set: got %q", got)
	}
	if err := s.Add(&List{}); err == nil {
		t.Error("expected TypeError for an unhashable item")
	}
	// A set of anything but integers keeps the order it was given.
	s2 := NewSet()
	_ = s2.Add("b")
	_ = s2.Add("a")
	if got, _ := Repr(s2); got != "{'b', 'a'}" {
		t.Errorf("repr of a string set: got %q", got)
	}
	// 1, 1.0 and True are one element, and the first added is kept.
	s3 := NewSet()
	_ = s3.Add(big.NewInt(1))
	_ = s3.Add(1.0)
	_ = s3.Add(true)
	if s3.Len() != 1 {
		t.Errorf("expected one element, got %d", s3.Len())
	}
	items3 := s3.Items()
	if len(items3) != 1 {
		t.Fatalf("expected one item, got %v", items3)
	}
	if _, ok := items3[0].(*big.Int); !ok {
		t.Errorf("the first key added is kept, got %T", items3[0])
	}
	if got, _ := Repr(s3); got != "{1}" {
		t.Errorf("repr of one-key set: got %q", got)
	}
}

func TestScanTokens(t *testing.T) {
	tokens, err := Scan("a: 1\n")
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, tok := range tokens {
		kinds = append(kinds, tok.Kind)
	}
	want := []string{StreamStartToken, BlockMappingStartToken, KeyToken,
		ScalarToken, ValueToken, ScalarToken, BlockEndToken, StreamEndToken}
	if len(kinds) != len(want) {
		t.Fatalf("got %v", kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("got %v", kinds)
		}
	}
	// Token repr with its marks.
	got := pyRepr(tokens[0])
	if got != "StreamStartToken(encoding=None)" {
		t.Errorf("repr of the stream start token: got %q", got)
	}
	got = pyRepr(tokens[3])
	if got != "ScalarToken(plain=True, style=None, value='a')" {
		t.Errorf("repr of a scalar token: got %q", got)
	}
	if tokens[3].StartMark.Line != 0 || tokens[3].StartMark.Column != 0 {
		t.Errorf("start mark of the first scalar: %v", tokens[3].StartMark)
	}
	if tokens[3].EndMark.Index != 1 {
		t.Errorf("end mark index: %v", tokens[3].EndMark.Index)
	}
}

func TestParseEvents(t *testing.T) {
	events, err := Parse("a: 1\n")
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, e := range events {
		kinds = append(kinds, e.Kind)
	}
	want := []string{StreamStartEvent, DocumentStartEvent, MappingStartEvent,
		ScalarEvent, ScalarEvent, MappingEndEvent, DocumentEndEvent, StreamEndEvent}
	if len(kinds) != len(want) {
		t.Fatalf("got %v", kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("got %v", kinds)
		}
	}
	if events[2].Anchor != nil {
		t.Errorf("mapping anchor: %v", events[2].Anchor)
	}
	if events[3].Value != "a" || events[3].Implicit != [2]bool{true, false} {
		t.Errorf("key event: %+v", events[3])
	}
}

func TestComposeNodes(t *testing.T) {
	node, err := Compose("a: 1\n", SafeLoader)
	if err != nil {
		t.Fatal(err)
	}
	if node.Kind != MappingNode || node.Tag != "tag:yaml.org,2002:map" {
		t.Errorf("root node: %v %v", node.Kind, node.Tag)
	}
	if node.Pairs[0][0].Value != "a" || node.Pairs[0][0].Tag != "tag:yaml.org,2002:str" {
		t.Errorf("key node: %v %v", node.Pairs[0][0].Value, node.Pairs[0][0].Tag)
	}
	if node.Pairs[0][1].Tag != "tag:yaml.org,2002:int" {
		t.Errorf("value node tag: %v", node.Pairs[0][1].Tag)
	}
	// An empty stream composes to no node.
	node, err = Compose("", SafeLoader)
	if err != nil || node != nil {
		t.Errorf("compose of an empty stream: %v %v", node, err)
	}
}

func TestScannerError(t *testing.T) {
	tokens, err := Scan("a: 'unterminated\n")
	if err == nil {
		t.Fatal("expected an error")
	}
	merr, ok := err.(*MarkedError)
	if !ok {
		t.Fatalf("expected *MarkedError, got %T", err)
	}
	if merr.Class != "ScannerError" {
		t.Errorf("class: %s", merr.Class)
	}
	if !strings.Contains(merr.Error(), "found unexpected end of stream") {
		t.Errorf("problem: %q", merr.Error())
	}
	// The tokens produced before the error are the ones the original yields.
	wantKinds := []string{StreamStartToken, BlockMappingStartToken, KeyToken,
		ScalarToken, ValueToken}
	if len(tokens) != len(wantKinds) {
		t.Fatalf("tokens before the error: %d", len(tokens))
	}
	for i := range wantKinds {
		if tokens[i].Kind != wantKinds[i] {
			t.Fatalf("tokens before the error: %v", tokens)
		}
	}
}

func TestReaderErrors(t *testing.T) {
	_, err := SafeLoad([]byte{'\377'})
	rerr, ok := err.(*ReaderError)
	if !ok {
		t.Fatalf("expected *ReaderError, got %T: %v", err, err)
	}
	if rerr.Reason != "invalid start byte" || rerr.Character != 0xFF || rerr.Position != 0 {
		t.Errorf("got %+v", rerr)
	}
	want := "unacceptable character #x00ff: invalid start byte\n  in \"<byte string>\", position 0"
	if rerr.Error() != want {
		t.Errorf("got %q want %q", rerr.Error(), want)
	}
	// A control character in a str stream is refused.
	_, err = SafeLoad("a: \x01\n")
	if _, ok := err.(*ReaderError); !ok {
		t.Fatalf("expected *ReaderError, got %T: %v", err, err)
	}
	if err.Error() != "unacceptable character #x0001: special characters are not allowed\n  in \"<unicode string>\", position 3" {
		t.Errorf("got %q", err.Error())
	}
}

func TestDumpBasics(t *testing.T) {
	// A Go map is not a Python dict, which the API replaces with *Dict.
	d := NewDict()
	if err := d.Set("a", big.NewInt(1)); err != nil {
		t.Fatal(err)
	}
	out, err := Dump(d, NewDumpOptions())
	if err != nil {
		t.Fatal(err)
	}
	if out != "a: 1\n" {
		t.Errorf("got %q", out)
	}
	// sort_keys orders a mapping's keys.
	d = NewDict()
	_ = d.Set("b", big.NewInt(2))
	_ = d.Set("a", big.NewInt(1))
	out, err = Dump(d, NewDumpOptions())
	if err != nil {
		t.Fatal(err)
	}
	if out != "a: 1\nb: 2\n" {
		t.Errorf("got %q", out)
	}
	l := &List{Items: []any{big.NewInt(1), big.NewInt(2)}}
	out, err = Dump(l, NewDumpOptions())
	if err != nil {
		t.Fatal(err)
	}
	if out != "- 1\n- 2\n" {
		t.Errorf("got %q", out)
	}
	// Flow style.
	flow := true
	opts := NewDumpOptions()
	opts.DefaultFlowStyle = &flow
	out, err = Dump(d, opts)
	if err != nil {
		t.Fatal(err)
	}
	if out != "{a: 1, b: 2}\n" {
		t.Errorf("got %q", out)
	}
}

func TestDumpEscapes(t *testing.T) {
	opts := NewDumpOptions()
	out, err := Dump("a\tb", opts)
	if err != nil {
		t.Fatal(err)
	}
	if out != "\"a\\tb\"\n" {
		t.Errorf("got %q", out)
	}
	out, err = Dump("\u00e9", opts)
	if err != nil {
		t.Fatal(err)
	}
	if out != "\"\\xE9\"\n" {
		t.Errorf("got %q", out)
	}
	opts.AllowUnicode = true
	out, err = Dump("\u00e9", opts)
	if err != nil {
		t.Fatal(err)
	}
	if out != "\u00e9\n...\n" {
		t.Errorf("got %q", out)
	}
	opts = NewDumpOptions()
	// A leading quote needs single quoting with the quotes doubled.
	out, err = Dump("'quoted'", opts)
	if err != nil {
		t.Fatal(err)
	}
	if out != "'''quoted'''\n" {
		t.Errorf("got %q", out)
	}
}

func TestDumpErrors(t *testing.T) {
	// The Representer writes a complex as !!python/complex, with %r of its
	// parts, which the emitter single-quotes as the tag is not implicit.
	out, err := Dump(&Complex{Real: 1, Imag: 2}, NewDumpOptions())
	if err != nil {
		t.Fatal(err)
	}
	if out != "!!python/complex '1.0+2.0j'\n" {
		t.Errorf("got %q", out)
	}
	// The SafeRepresenter cannot represent one.
	_, err = SafeDump(&Complex{Real: 1, Imag: 2}, NewDumpOptions())
	if err == nil {
		t.Fatal("expected an error for a complex value")
	}
	yerr, ok := err.(*YAMLError)
	if !ok {
		t.Fatalf("expected *YAMLError, got %T", err)
	}
	if yerr.Class != "RepresenterError" {
		t.Errorf("class: %s", yerr.Class)
	}
	if yerr.Msg != "('cannot represent an object', (1+2j))" {
		t.Errorf("msg: %q", yerr.Msg)
	}
}

func TestEmitStream(t *testing.T) {
	events := []*Event{
		{Kind: StreamStartEvent},
		{Kind: DocumentStartEvent},
		{Kind: ScalarEvent, Implicit: [2]bool{true, false}, Value: "a"},
		{Kind: DocumentEndEvent},
		{Kind: StreamEndEvent},
	}
	text, err := Emit(events, NewDumpOptions())
	if err != nil {
		t.Fatal(err)
	}
	// A plain scalar at the document root leaves the stream open ended, so
	// the stream end writes the document end indicator.
	if text != "a\n...\n" {
		t.Errorf("got %q", text)
	}
}

func TestRoundTrip(t *testing.T) {
	// A block sequence in a mapping is indentless in the original's output.
	stream := "a: 1\nb:\n- x\n- y\nc:\n  d: 2\n"
	data, err := SafeLoad(stream)
	if err != nil {
		t.Fatal(err)
	}
	out, err := Dump(data, NewDumpOptions())
	if err != nil {
		t.Fatal(err)
	}
	if out != stream {
		t.Errorf("round trip:\n got %q\nwant %q", out, stream)
	}
}

func TestReprNumbers(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{big.NewInt(100), "100"},
		{big.NewInt(-100), "-100"},
		{float64(1.5), "1.5"},
		{float64(0.1), "0.1"},
		{float64(100000000000000000000.0), "1e+20"},
		{float64(0.000001), "1e-06"},
		{float64(math.Inf(1)), "inf"},
		{float64(math.Inf(-1)), "-inf"},
		{[]byte("hi"), "b'hi'"},
		{[]byte{0x00, 0x01}, "b'\\x00\\x01'"},
		{&Complex{Real: 1, Imag: 2}, "(1+2j)"},
		{&Complex{Imag: 2}, "2j"},
		{&Complex{Real: 1, Imag: -2}, "(1-2j)"},
		{&Date{Year: 2001, Month: 1, Day: 2}, "datetime.date(2001, 1, 2)"},
		{&List{}, "[]"},
		{&Tuple{}, "()"},
		{&Tuple{Items: []any{big.NewInt(1)}}, "(1,)"},
		{NewDict(), "{}"},
		{NewSet(), "set()"},
	}
	for _, c := range cases {
		got, err := Repr(c.v)
		if err != nil {
			t.Errorf("Repr(%v) error: %v", c.v, err)
			continue
		}
		if got != c.want {
			t.Errorf("Repr(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

func TestReprStrings(t *testing.T) {
	cases := []struct{ v, want string }{
		{"x", "'x'"},
		{"'x'", "\"'x'\""},
		{"\"x\"", "'\"x\"'"},
		{"a\nb", "'a\\nb'"},
		{"\x00", "'\\x00'"},
		{"\x7f", "'\\x7f'"},
		{"\u0080", "'\\x80'"},
		{"\u00ff", "'ÿ'"},
		{"\u0100", "'Ā'"},
		{"\U0001F600", "'\U0001F600'"},
		{encodePyRunes([]rune{0xD800}), "'\\ud800'"},
		{"\\", "'\\\\'"},
	}
	for _, c := range cases {
		got, err := Repr(c.v)
		if err != nil {
			t.Errorf("Repr(%q) error: %v", c.v, err)
			continue
		}
		if got != c.want {
			t.Errorf("Repr(%q) = %q, want %q", c.v, got, c.want)
		}
	}
}
