package yaml

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

func TestScanTokens(t *testing.T) {
	stream := "%YAML 1.1\n--- !!str &anchor >-\n  folded\n...\n"
	want := []string{
		"StreamStartToken(encoding=None) 0:0 0:0",
		"DirectiveToken(name='YAML', value=(1, 1)) 0:0 0:9",
		"DocumentStartToken() 1:0 1:3",
		"TagToken(value=('!!', 'str')) 1:4 1:9",
		"AnchorToken(value='anchor') 1:10 1:17",
		"ScalarToken(plain=False, style='>', value='folded') 1:18 3:0",
		"DocumentEndToken() 3:0 3:3",
		"StreamEndToken() 4:0 4:0",
	}
	tokens, err := Scan(stream)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	var got []string
	for _, token := range tokens {
		got = append(got, token.repr()+" "+markPos(token.StartMark)+" "+markPos(token.EndMark))
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("tokens:\n got %s\nwant %s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, token := range tokens {
		if token.ID != tokenIDs[token.Kind] {
			t.Errorf("%s: id %q, want %q", token.Kind, token.ID, tokenIDs[token.Kind])
		}
	}
}

func markPos(mark *Mark) string {
	return itoa(mark.Line) + ":" + itoa(mark.Column)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

func TestScanAlsoReturnsTheTokensBeforeTheError(t *testing.T) {
	tokens, err := Scan("- a\n- @b\n")
	if err == nil {
		t.Fatal("expected an error")
	}
	marked, ok := err.(*MarkedError)
	if !ok || marked.Class != classScannerError {
		t.Fatalf("got %T %v, want a ScannerError", err, err)
	}
	want := "while scanning for the next token\nfound character '@' that cannot start any token\n" +
		"  in \"<unicode string>\", line 2, column 3:\n    - @b\n      ^"
	if marked.Error() != want {
		t.Errorf("error:\n got %q\nwant %q", marked.Error(), want)
	}
	if *marked.Context != "while scanning for the next token" {
		t.Errorf("context: %q", *marked.Context)
	}
	if marked.ContextMark != nil {
		t.Errorf("context mark: %v", marked.ContextMark)
	}
	if marked.ProblemMark.Line != 1 || marked.ProblemMark.Column != 2 {
		t.Errorf("problem mark: %d:%d", marked.ProblemMark.Line, marked.ProblemMark.Column)
	}
	var kinds []string
	for _, token := range tokens {
		kinds = append(kinds, token.Kind)
	}
	want = "StreamStartToken BlockSequenceStartToken BlockEntryToken ScalarToken BlockEntryToken"
	if got := strings.Join(kinds, " "); got != want {
		t.Errorf("tokens before the error:\n got %s\nwant %s", got, want)
	}
}

func TestParseEvents(t *testing.T) {
	stream := "%TAG !e! tag:example.com,2000:\n--- &a !e!foo\n- *a\n- {k: 1}\n"
	want := []string{
		"StreamStartEvent()",
		"DocumentStartEvent()",
		"SequenceStartEvent(anchor='a', tag='tag:example.com,2000:foo', implicit=False)",
		"AliasEvent(anchor='a')",
		"MappingStartEvent(anchor=None, tag=None, implicit=True)",
		"ScalarEvent(anchor=None, tag=None, implicit=(True, False), value='k')",
		"ScalarEvent(anchor=None, tag=None, implicit=(True, False), value='1')",
		"MappingEndEvent()",
		"SequenceEndEvent()",
		"DocumentEndEvent()",
		"StreamEndEvent()",
	}
	events, err := Parse(stream)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var got []string
	for _, event := range events {
		got = append(got, event.repr())
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("events:\n got %s\nwant %s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	start := events[1]
	if !start.Explicit || start.Version != nil || start.Tags == nil ||
		start.Tags["!e!"] != "tag:example.com,2000:" {
		t.Errorf("document start: explicit=%v version=%v tags=%v",
			start.Explicit, start.Version, start.Tags)
	}
	if events[2].FlowStyle == nil || *events[2].FlowStyle {
		t.Errorf("sequence flow style: %v", events[2].FlowStyle)
	}
	if events[4].FlowStyle == nil || !*events[4].FlowStyle {
		t.Errorf("mapping flow style: %v", events[4].FlowStyle)
	}
}

func TestParseReturnsTheEventsBeforeTheError(t *testing.T) {
	events, err := Parse("- a\n- [b\n")
	if err == nil {
		t.Fatal("expected an error")
	}
	if marked, ok := err.(*MarkedError); !ok || marked.Class != classParserError {
		t.Fatalf("got %T %v, want a ParserError", err, err)
	}
	var kinds []string
	for _, event := range events {
		kinds = append(kinds, event.Kind)
	}
	want := "StreamStartEvent DocumentStartEvent SequenceStartEvent ScalarEvent " +
		"SequenceStartEvent ScalarEvent"
	if got := strings.Join(kinds, " "); got != want {
		t.Errorf("events before the error:\n got %s\nwant %s", got, want)
	}
}

func TestComposeSharesAliasedNodes(t *testing.T) {
	node, err := Compose("- &a [1]\n- *a\n", SafeLoader)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if node.Items[0] != node.Items[1] {
		t.Error("an alias must compose to the same node")
	}
	if got, want := repr(t, node), "SequenceNode(tag='tag:yaml.org,2002:seq', "+
		"value=[SequenceNode(tag='tag:yaml.org,2002:seq', "+
		"value=[ScalarNode(tag='tag:yaml.org,2002:int', value='1')]), "+
		"SequenceNode(tag='tag:yaml.org,2002:seq', "+
		"value=[ScalarNode(tag='tag:yaml.org,2002:int', value='1')])])"; got != want {
		t.Errorf("node:\n got %s\nwant %s", got, want)
	}
	if node.StartMark.Line != 0 || node.EndMark.Line != 2 {
		t.Errorf("marks: %d %d", node.StartMark.Line, node.EndMark.Line)
	}
	if _, err := Compose("- &a x\n- &a y\n", SafeLoader); err == nil {
		t.Error("expected a duplicate anchor error")
	} else if want := "found duplicate anchor 'a'; first occurrence\n" +
		"  in \"<unicode string>\", line 1, column 3:\n    - &a x\n      ^\n" +
		"second occurrence\n  in \"<unicode string>\", line 2, column 3:\n" +
		"    - &a y\n      ^"; err.Error() != want {
		t.Errorf("duplicate anchor:\n got %q\nwant %q", err.Error(), want)
	}
	nodes, err := ComposeAll("--- a\n--- b\n", SafeLoader)
	if err != nil {
		t.Fatalf("ComposeAll: %v", err)
	}
	if len(nodes) != 2 || nodes[0].Value != "a" || nodes[1].Value != "b" {
		t.Errorf("ComposeAll: %v", nodes)
	}
	empty, err := Compose("", SafeLoader)
	if err != nil || empty != nil {
		t.Errorf("Compose(\"\"): %v %v", empty, err)
	}
}

func TestResolveImplicitTags(t *testing.T) {
	cases := []struct {
		scalar string
		tag    string
	}{
		{"yes", "tag:yaml.org,2002:bool"},
		{"Off", "tag:yaml.org,2002:bool"},
		{"onn", "tag:yaml.org,2002:str"},
		{"1", "tag:yaml.org,2002:int"},
		{"-0b101", "tag:yaml.org,2002:int"},
		{"1:30", "tag:yaml.org,2002:int"},
		{"0o17", "tag:yaml.org,2002:str"},
		{"1.", "tag:yaml.org,2002:float"},
		{".5", "tag:yaml.org,2002:float"},
		{"1e3", "tag:yaml.org,2002:str"},
		{"1.0e+3", "tag:yaml.org,2002:float"},
		{"-.INF", "tag:yaml.org,2002:float"},
		{".NaN", "tag:yaml.org,2002:float"},
		{"~", "tag:yaml.org,2002:null"},
		{"NULL", "tag:yaml.org,2002:null"},
		{"2001-12-14", "tag:yaml.org,2002:timestamp"},
		{"2001-12-14 21:59:43.10 -5", "tag:yaml.org,2002:timestamp"},
		{"=", "tag:yaml.org,2002:value"},
		{"text", "tag:yaml.org,2002:str"},
	}
	for _, test := range cases {
		node, err := Compose("- "+test.scalar+"\n", SafeLoader)
		if err != nil {
			t.Errorf("Compose(%q): %v", test.scalar, err)
			continue
		}
		if got := node.Items[0].Tag; got != test.tag {
			t.Errorf("%q resolved to %s, want %s", test.scalar, got, test.tag)
		}
	}
	// An empty value and a merge key resolve too.
	node, err := Compose("{a: , <<: x}\n", SafeLoader)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if got := node.Pairs[0][1].Tag; got != "tag:yaml.org,2002:null" {
		t.Errorf("empty value resolved to %s", got)
	}
	if got := node.Pairs[1][0].Tag; got != "tag:yaml.org,2002:merge" {
		t.Errorf("merge key resolved to %s", got)
	}
}

func TestMarks(t *testing.T) {
	tokens, err := Scan("key: " + strings.Repeat("0123456789", 9) + "\n")
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	mark := tokens[5].StartMark
	if mark.Name != "<unicode string>" || mark.Index != 5 || mark.Line != 0 || mark.Column != 5 {
		t.Errorf("mark: %+v", *mark)
	}
	cases := []struct {
		indent, maxLength int
		want              string
	}{
		{4, 75, "    key: 01234567890123456789012345678901 ... \n         ^"},
		{0, 20, "key: 01234 ... \n     ^"},
		{2, 0, "   ...  ... \n   ^"},
	}
	for _, test := range cases {
		if got := mark.Snippet(test.indent, test.maxLength); got != test.want {
			t.Errorf("Snippet(%d, %d):\n got %q\nwant %q",
				test.indent, test.maxLength, got, test.want)
		}
	}
	want := "  in \"<unicode string>\", line 1, column 6:\n" +
		"    key: 01234567890123456789012345678901 ... \n         ^"
	if got := mark.String(); got != want {
		t.Errorf("String():\n got %q\nwant %q", got, want)
	}
	bare := &Mark{Name: "<unicode string>"}
	if got, want := bare.String(), "  in \"<unicode string>\", line 1, column 1"; got != want {
		t.Errorf("bare mark: got %q, want %q", got, want)
	}
}

func TestRepr(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{nil, "None"},
		{true, "True"},
		{"it's", "\"it's\""},
		{"a'b\"c", "'a\\'b\"c'"},
		{"\x00\x1f\x7f", "'\\x00\\x1f\\x7f'"},
		{pyString([]rune{0xd800}), "'\\ud800'"},
		{"\U0001F600", "'\U0001F600'"},
		{"\u200b", "'\\u200b'"},
		{1.0, "1.0"},
		{1e16, "1e+16"},
		{1e15, "1000000000000000.0"},
		{1e-5, "1e-05"},
		{0.0001, "0.0001"},
		{math.Copysign(0, -1), "-0.0"},
		{math.Inf(-1), "-inf"},
		{math.NaN(), "nan"},
		{bigInt("-5"), "-5"},
		{bigInt("123456789012345678901234567890"), "123456789012345678901234567890"},
		{&Complex{Real: 1, Imag: 2}, "(1+2j)"},
		{&Complex{Imag: -1}, "-1j"},
		{&Complex{Real: 1.5, Imag: math.NaN()}, "(1.5+nanj)"},
		{&Tuple{}, "()"},
		{&Tuple{Items: []any{nil}}, "(None,)"},
		{&Tuple{Items: []any{big.NewInt(1), big.NewInt(2)}}, "(1, 2)"},
		{&List{}, "[]"},
		{NewDict(), "{}"},
		{NewSet(), "set()"},
		{[]byte("a'b\nc\xff"), "b\"a'b\\nc\\xff\""},
		{&Date{Year: 2001, Month: 2, Day: 3}, "datetime.date(2001, 2, 3)"},
		{&DateTime{Year: 1, Month: 1, Day: 1}, "datetime.datetime(1, 1, 1, 0, 0)"},
		{&DateTime{Year: 2001, Month: 2, Day: 3, Hour: 4, Minute: 5, Second: 6},
			"datetime.datetime(2001, 2, 3, 4, 5, 6)"},
		{&Timezone{}, "datetime.timezone.utc"},
		{&Timezone{OffsetMicroseconds: -5400000000},
			"datetime.timezone(datetime.timedelta(days=-1, seconds=81000))"},
		{&Timezone{OffsetMicroseconds: 1},
			"datetime.timezone(datetime.timedelta(microseconds=1))"},
	}
	for _, test := range cases {
		got, err := Repr(test.value)
		if err != nil {
			t.Errorf("Repr(%v): %v", test.value, err)
			continue
		}
		if got != test.want {
			t.Errorf("Repr: got %s, want %s", got, test.want)
		}
	}
	huge := new(big.Int).Exp(big.NewInt(10), big.NewInt(4301), nil)
	_, err := Repr(huge)
	if err == nil || err.Error() != "Exceeds the limit (4300 digits) for integer string "+
		"conversion; use sys.set_int_max_str_digits() to increase the limit" {
		t.Errorf("Repr of a huge int: %v", err)
	}
}

func bigInt(text string) *big.Int {
	value, ok := new(big.Int).SetString(text, 10)
	if !ok {
		panic("bad integer in a test")
	}
	return value
}
