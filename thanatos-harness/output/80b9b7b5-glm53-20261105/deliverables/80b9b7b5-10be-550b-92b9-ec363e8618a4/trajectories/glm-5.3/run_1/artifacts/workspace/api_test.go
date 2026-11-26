package yaml

import (
	"math/big"
	"strings"
	"testing"
)

// TestMarkStringAndSnippet checks str(mark) and get_snippet, which clips both
// ends of the line the pointer is on.
func TestMarkStringAndSnippet(t *testing.T) {
	tokens, err := Scan("a: 1\nb: [2, 3]\n")
	if err != nil {
		t.Fatal(err)
	}
	var mark *Mark
	for _, tok := range tokens {
		if tok.Kind == ScalarToken && tok.Value == "b" {
			mark = tok.StartMark
		}
	}
	if mark == nil {
		t.Fatal("no mark found")
	}
	if mark.Name != "<unicode string>" || mark.Line != 1 || mark.Column != 0 ||
		mark.Pointer != 5 {
		t.Errorf("mark = %+v", *mark)
	}
	// The buffer holds the stream with its trailing NUL.
	if string(mark.Buffer) != "a: 1\nb: [2, 3]\n\x00" {
		t.Errorf("buffer %q", mark.Buffer)
	}
	want := "  in \"<unicode string>\", line 2, column 1:\n    b: [2, 3]\n    ^"
	if got := mark.String(); got != want {
		t.Errorf("String:\n got %q\nwant %q", got, want)
	}
	// A small max_length clips both ends, leaving no text at all.
	want = "   ... \n  ^"
	if got := mark.Snippet(2, 10); got != want {
		t.Errorf("Snippet(2, 10):\n got %q\nwant %q", got, want)
	}
	// A mark without a buffer has no snippet, the way a stream has none.
	noBuffer := &Mark{Name: "<file>", Index: 0, Line: 0, Column: 0}
	if got := noBuffer.String(); got != "  in \"<file>\", line 1, column 1" {
		t.Errorf("got %q", got)
	}
}

// TestDumpStreamStepByStep drives a dumper the way the original's Dumper
// object is driven: open, serialize, close.
func TestDumpStreamStepByStep(t *testing.T) {
	value := NewDict()
	_ = value.Set("a", big.NewInt(1))
	d := NewDumpStream(NewDumpOptions())
	if err := d.Open(); err != nil {
		t.Fatal(err)
	}
	if err := d.Represent(value); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if got := d.Output(); got != "a: 1\n" {
		t.Errorf("got %q", got)
	}
	// A root-level plain scalar leaves the document open ended, so the
	// stream ends with an explicit document end indicator.
	node := &Node{Kind: ScalarNode, ID: "scalar", Tag: "tag:yaml.org,2002:str", Value: "x"}
	d2 := NewDumpStream(NewDumpOptions())
	if err := d2.Open(); err != nil {
		t.Fatal(err)
	}
	if err := d2.Serialize(node); err != nil {
		t.Fatal(err)
	}
	if err := d2.Close(); err != nil {
		t.Fatal(err)
	}
	if got := d2.Output(); got != "x\n...\n" {
		t.Errorf("got %q", got)
	}
	// Emitting an event stream through the same object.
	d3 := NewDumpStream(NewDumpOptions())
	empty := ""
	if err := d3.EmitEvent(&Event{Kind: StreamStartEvent, Encoding: &empty}); err != nil {
		t.Fatal(err)
	}
	if err := d3.EmitEvent(&Event{Kind: DocumentStartEvent}); err != nil {
		t.Fatal(err)
	}
	if err := d3.EmitEvent(&Event{Kind: ScalarEvent, Implicit: [2]bool{true, true}, Value: "hi"}); err != nil {
		t.Fatal(err)
	}
	if err := d3.EmitEvent(&Event{Kind: DocumentEndEvent}); err != nil {
		t.Fatal(err)
	}
	if err := d3.EmitEvent(&Event{Kind: StreamEndEvent}); err != nil {
		t.Fatal(err)
	}
	if got := d3.Output(); got != "hi\n...\n" {
		t.Errorf("got %q", got)
	}
	// Two documents in one stream.
	d4 := NewDumpStream(NewDumpOptions())
	if err := d4.Open(); err != nil {
		t.Fatal(err)
	}
	if err := d4.Represent(big.NewInt(1)); err != nil {
		t.Fatal(err)
	}
	if err := d4.Represent(big.NewInt(2)); err != nil {
		t.Fatal(err)
	}
	if err := d4.Close(); err != nil {
		t.Fatal(err)
	}
	if got := d4.Output(); got != "1\n--- 2\n...\n" {
		t.Errorf("got %q", got)
	}
}

// TestDumpDirectivesAndIndicators checks the document indicators, the version
// and tag directives and the line breaks the emitter writes.
func TestDumpDirectivesAndIndicators(t *testing.T) {
	value := NewDict()
	_ = value.Set("a", big.NewInt(1))
	opts := NewDumpOptions()
	opts.ExplicitStart = true
	opts.ExplicitEnd = true
	opts.Version = &Tuple{Items: []any{big.NewInt(1), big.NewInt(1)}}
	opts.Tags = map[string]string{"!e!": "tag:example.com,2000:app/"}
	out, err := Dump(value, opts)
	if err != nil {
		t.Fatal(err)
	}
	want := "%YAML 1.1\n%TAG !e! tag:example.com,2000:app/\n---\na: 1\n...\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
	// A mapping is implicit, so no start indicator is written on its own.
	out, err = Dump(value, NewDumpOptions())
	if err != nil {
		t.Fatal(err)
	}
	if out != "a: 1\n" {
		t.Errorf("got %q", out)
	}
	// Only a few line breaks are supported; the rest fall back to a newline,
	// and a root scalar ends the stream with an explicit document end.
	for _, br := range []struct {
		opt  string
		want string
	}{
		{"", "\n"},
		{"\n", "\n"},
		{"\r", "\r"},
		{"\r\n", "\r\n"},
		{"\x85", "\n"},
		{"\u2028", "\n"},
		{"\u2029", "\n"},
		{"nope", "\n"},
	} {
		o := NewDumpOptions()
		o.LineBreak = br.opt
		got, err := Dump(&List{Items: []any{big.NewInt(1)}}, o)
		if err != nil {
			t.Fatal(err)
		}
		if got != "- 1"+br.want {
			t.Errorf("line break %q: got %q", br.opt, got)
		}
	}
}

// TestDumpEncodings checks the bytes an encoded stream holds, including the
// byte order mark a UTF-16 stream starts with.
func TestDumpEncodings(t *testing.T) {
	for _, enc := range []struct {
		name string
		want []byte
	}{
		{"utf-8", []byte("a: 1\n")},
		{"utf-16-le", []byte{0xff, 0xfe, 'a', 0, ':', 0, ' ', 0, '1', 0, '\n', 0}},
		{"utf-16-be", []byte{0xfe, 0xff, 0, 'a', 0, ':', 0, ' ', 0, '1', 0, '\n'}},
	} {
		value := NewDict()
		_ = value.Set("a", big.NewInt(1))
		opts := NewDumpOptions()
		opts.Encoding = enc.name
		out, err := Dump(value, opts)
		if err != nil {
			t.Fatal(err)
		}
		b, ok := out.([]byte)
		if !ok {
			t.Fatalf("%s: got %T", enc.name, out)
		}
		if string(b) != string(enc.want) {
			t.Errorf("%s: got %q, want %q", enc.name, b, enc.want)
		}
		// The same bytes load back.
		loaded, loadErr := SafeLoad(b)
		if loadErr != nil {
			t.Fatalf("%s: load error: %v", enc.name, loadErr)
		}
		if r, _ := Repr(loaded); r != "{'a': 1}" {
			t.Errorf("%s: loaded %s", enc.name, r)
		}
	}
	// A character the encoding cannot hold never reaches it: the emitter
	// escapes it, so the text stays ASCII.
	opts := NewDumpOptions()
	opts.Encoding = "ascii"
	out, err := Dump("héllo", opts)
	if err != nil {
		t.Fatal(err)
	}
	if b, ok := out.([]byte); !ok || string(b) != "\"h\\xE9llo\"\n" {
		t.Errorf("got %#v", out)
	}
	// A character the encoding cannot hold is refused when the emitter
	// writes it as it is, which allow_unicode asks for.
	opts = NewDumpOptions()
	opts.Encoding = "ascii"
	opts.AllowUnicode = true
	_, err = Dump("héllo", opts)
	pyErr, ok := err.(*PyError)
	if !ok {
		t.Fatalf("got %T (%v)", err, err)
	}
	if pyErr.Class != "UnicodeEncodeError" || !strings.HasPrefix(pyErr.Msg, "'ascii' codec can't encode character") {
		t.Errorf("got %s: %s", pyErr.Class, pyErr.Msg)
	}
}

// TestDumpWidthAndIndent checks the line breaking and the indentation for
// widths and indents in and out of the emitter's supported range.
func TestDumpWidthAndIndent(t *testing.T) {
	value := NewDict()
	_ = value.Set("key", "a fairly long value that has to be broken")
	for _, tc := range []struct {
		width  int
		indent int
		want   string
	}{
		{0, 0, "key: a fairly long value that has to be broken\n"},
		{20, 0, "key: a fairly long value\n  that has to be broken\n"},
		{20, 4, "key: a fairly long value\n    that has to be broken\n"},
		{20, 9, "key: a fairly long value\n         that has to be\n         broken\n"},
		{20, 10, "key: a fairly long value\n  that has to be broken\n"},
		{20, 11, "key: a fairly long value\n  that has to be broken\n"},
		{21, 10, "key: a fairly long value\n  that has to be broken\n"},
		{22, 2, "key: a fairly long value\n  that has to be broken\n"},
	} {
		opts := NewDumpOptions()
		opts.Width = tc.width
		opts.Indent = tc.indent
		out, err := Dump(value, opts)
		if err != nil {
			t.Fatal(err)
		}
		if out != tc.want {
			t.Errorf("width=%d indent=%d: got %q, want %q", tc.width, tc.indent, out, tc.want)
		}
	}
}

// TestErrorClasses checks that every kind of refusal carries its class and
// renders as the original's str(exc) does.
func TestErrorClasses(t *testing.T) {
	// A scanner error, with its context, its problem and both marks.
	_, err := Scan("a: 'unterminated\n")
	marked, ok := err.(*MarkedError)
	if !ok {
		t.Fatalf("got %T", err)
	}
	if marked.Class != "ScannerError" {
		t.Errorf("class %q", marked.Class)
	}
	want := "while scanning a quoted scalar\n" +
		"  in \"<unicode string>\", line 1, column 4:\n" +
		"    a: 'unterminated\n" +
		"       ^\n" +
		"found unexpected end of stream\n" +
		"  in \"<unicode string>\", line 2, column 1:\n" +
		"    \n" +
		"    ^"
	if marked.Error() != want {
		t.Errorf("got %q\nwant %q", marked.Error(), want)
	}
	// A parser error.
	_, err = Parse("[a, b")
	marked, ok = err.(*MarkedError)
	if !ok {
		t.Fatalf("got %T", err)
	}
	if marked.Class != "ParserError" {
		t.Errorf("class %q", marked.Class)
	}
	if !strings.Contains(marked.Error(), "expected ',' or ']'") {
		t.Errorf("got %q", marked.Error())
	}
	// A reader error for a byte the codec refuses; the original indexes the
	// bytes object, so the character prints as a code point.
	_, err = Load([]byte{0x28, 0x29, 0xff}, SafeLoader)
	readerErr, ok := err.(*ReaderError)
	if !ok {
		t.Fatalf("got %T", err)
	}
	if readerErr.Error() != "unacceptable character #x00ff: invalid start byte\n"+
		"  in \"<byte string>\", position 2" {
		t.Errorf("got %q", readerErr.Error())
	}
	// A reader error for a character the reader refuses in a str stream.
	_, err = Load("\x01", SafeLoader)
	readerErr, ok = err.(*ReaderError)
	if !ok {
		t.Fatalf("got %T", err)
	}
	if readerErr.Error() != "unacceptable character #x0001: special characters are not allowed\n"+
		"  in \"<unicode string>\", position 0" {
		t.Errorf("got %q", readerErr.Error())
	}
	// A representer error for a value it cannot represent; the original
	// passes two arguments to the exception, so str() is a tuple's repr.
	_, err = SafeDump(make(chan int), NewDumpOptions())
	pyErr, ok := err.(*YAMLError)
	if !ok {
		t.Fatalf("got %T", err)
	}
	if pyErr.Class != "RepresenterError" {
		t.Errorf("class %q", pyErr.Class)
	}
	if !strings.HasPrefix(pyErr.Error(), "('cannot represent an object', ") {
		t.Errorf("got %q", pyErr.Error())
	}
}

// TestDumpTagEscaping checks the escapes a tag suffix and a tag directive
// prefix are written with: two hex digits a byte, and the escaped character
// only once.
func TestDumpTagEscaping(t *testing.T) {
	for _, tc := range []struct {
		tag  string
		want string
	}{
		// A value the resolver itself gives the str tag is implicit, so the
		// tag is left out and the scalar stays plain.
		{"tag:yaml.org,2002:str", "x\n...\n"},
		{"tag:example.com,2024:x", "!<tag:example.com,2024:x> 'x'\n"},
		{"tag:café,2024:x", "!<tag:caf%C3%A9,2024:x> 'x'\n"},
		{"tag:\x01example,2024:x", "!<tag:%01example,2024:x> 'x'\n"},
		// The non-specific tag is written as it is.
		{"!", "! 'x'\n"},
		// An exclamation mark after the non-specific handle is escaped, and
		// the handle is still written.
		{"!!x", "!%21x 'x'\n"},
		{"!!", "!%21 'x'\n"},
	} {
		node := &Node{Kind: ScalarNode, ID: "scalar", Value: "x", Tag: tc.tag}
		out, err := Serialize(node, NewDumpOptions())
		if err != nil {
			t.Errorf("%q: %v", tc.tag, err)
			continue
		}
		if out != tc.want {
			t.Errorf("%q:\n got %q\nwant %q", tc.tag, out, tc.want)
		}
	}
	// A tag directive escapes its prefix the same way.
	value := NewDict()
	_ = value.Set("a", "b")
	opts := NewDumpOptions()
	opts.Tags = map[string]string{"!e!": "tag:café,2024:app/"}
	out, err := Dump(value, opts)
	if err != nil {
		t.Fatal(err)
	}
	want := "%TAG !e! tag:caf%C3%A9,2024:app/\n---\na: b\n"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

// TestMappingKeyComparison checks the keys a mapping collapses: numbers and
// booleans that are one value are one key, and a NaN is never another NaN's
// equal, so no two NaN keys collapse.
func TestMappingKeyComparison(t *testing.T) {
	for _, tc := range []struct {
		doc  string
		want string
	}{
		{"1: a\n1.0: b\ntrue: c\n", "{1: 'c'}"},
		{"{.nan: 1, .nan: 2}", "{nan: 1, nan: 2}"},
		{".nan: 1\n.nan: 2\n", "{nan: 1, nan: 2}"},
		{"!!set { .nan, .nan, 1 }\n", "{nan, nan, 1}"},
		{"a: 1\nb: 2\n? 1\n: x\n", "{'a': 1, 'b': 2, 1: 'x'}"},
		{"0x10: a\n16: b\n", "{16: 'b'}"},
		// "1e1" is not a float the resolver knows: no dot, and the exponent
		// needs a sign, so it stays a string.
		{"1e1: a\n10.0: b\n", "{'1e1': 'a', 10.0: 'b'}"},
		{"null: a\n~: b\n", "{None: 'b'}"},
	} {
		data, err := SafeLoad(tc.doc)
		if err != nil {
			t.Errorf("%q: %v", tc.doc, err)
			continue
		}
		got, _ := Repr(data)
		if got != tc.want {
			t.Errorf("%q:\n got %s\nwant %s", tc.doc, got, tc.want)
		}
	}
}

func TestScanMarkPositions(t *testing.T) {
	tokens, err := Scan("héllo: wörld\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range tokens {
		if tok.Kind == ScalarToken && tok.Value == "héllo" {
			if tok.StartMark.Index != 0 || tok.EndMark.Index != 5 {
				t.Errorf("indexes %d..%d", tok.StartMark.Index, tok.EndMark.Index)
			}
		}
		if tok.Kind == ScalarToken && tok.Value == "wörld" {
			if tok.StartMark.Index != 7 || tok.StartMark.Column != 7 {
				t.Errorf("value mark %d/%d", tok.StartMark.Index, tok.StartMark.Column)
			}
		}
	}
}
