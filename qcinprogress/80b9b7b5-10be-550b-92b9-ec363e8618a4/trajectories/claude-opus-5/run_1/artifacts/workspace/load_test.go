package yaml

import (
	"math/big"
	"testing"
)

// repr is Repr(v) for a test's message, failing the test if repr() raises.
func repr(t *testing.T, v any) string {
	t.Helper()
	text, err := Repr(v)
	if err != nil {
		t.Fatalf("Repr: %v", err)
	}
	return text
}

func TestLoadValues(t *testing.T) {
	cases := []struct {
		stream string
		loader Loader
		want   string
	}{
		{"a: 1\nb: [1, 2]\n", SafeLoader, "{'a': 1, 'b': [1, 2]}"},
		{"a: 1\nb: [1, 2]\n", BaseLoader, "{'a': '1', 'b': ['1', '2']}"},
		{"", SafeLoader, "None"},
		{"--- !!set\n? a\n? b\n", SafeLoader, "{'a', 'b'}"},
		{"--- !!set\n? a\n? b\n", BaseLoader, "{'a': '', 'b': ''}"},
		{"- &a x\n- *a\n", SafeLoader, "['x', 'x']"},
		{"!!binary \"aGVsbG8=\"", SafeLoader, "b'hello'"},
		{"!!binary \"aGVsbG8=\"", BaseLoader, "'aGVsbG8='"},
		{"canonical: 685230\ndecimal: +685_230\noctal: 02472256\n" +
			"hexadecimal: 0x_0A_74_AE\nbinary: 0b1010_0111_0100_1010_1110\n" +
			"sexagesimal: 190:20:30\n", SafeLoader,
			"{'canonical': 685230, 'decimal': 685230, 'octal': 685230, " +
				"'hexadecimal': 685230, 'binary': 685230, 'sexagesimal': 685230}"},
		{"- .inf\n- -.Inf\n- .NAN\n- 1_0.5\n- 190:20:30.15\n", SafeLoader,
			"[inf, -inf, nan, 10.5, 685230.15]"},
		{"[true, False, YES, off, ~, null, '']", SafeLoader,
			"[True, False, True, False, None, None, '']"},
		{"{1: a, 1.0: b, true: c}\n", SafeLoader, "{1: 'c'}"},
		{"{yes: 1, 'yes': 2}\n", SafeLoader, "{True: 1, 'yes': 2}"},
		{"!!omap\n- a: 1\n- b: 2\n", SafeLoader, "[('a', 1), ('b', 2)]"},
		{"!!pairs [{a: 1}, {a: 2}]\n", SafeLoader, "[('a', 1), ('a', 2)]"},
		{"!!set {a: 1, a: 2}\n", SafeLoader, "{'a'}"},
		{"2001-12-14", SafeLoader, "datetime.date(2001, 12, 14)"},
		{"2001-12-14 21:59:43", SafeLoader, "datetime.datetime(2001, 12, 14, 21, 59, 43)"},
		{"2001-12-14 21:59:43.10 -5:30", SafeLoader,
			"datetime.datetime(2001, 12, 14, 21, 59, 43, 100000, " +
				"tzinfo=datetime.timezone(datetime.timedelta(days=-1, seconds=66600)))"},
		{"2001-12-14t21:59:43.00000000001Z", SafeLoader,
			"datetime.datetime(2001, 12, 14, 21, 59, 43, tzinfo=datetime.timezone.utc)"},
		{"a: &x {k: 1, j: 2}\nb: {<<: *x, k: 3}\n", SafeLoader,
			"{'a': {'k': 1, 'j': 2}, 'b': {'k': 3, 'j': 2}}"},
		{"a: &x {key: 1}\nb: &y {key: 2}\nc: {<<: [*x, *y]}\n", SafeLoader,
			"{'a': {'key': 1}, 'b': {'key': 2}, 'c': {'key': 2}}"},
		{"a: &x {k: 1}\nb: {<<: [*x, *x]}\n", SafeLoader, "{'a': {'k': 1}, 'b': {'k': 1}}"},
		{"a: {=: v}\n", SafeLoader, "{'a': {'=': 'v'}}"},
		{"!!str {=: v}\n", SafeLoader, "'v'"},
		{"&a [*a]\n", SafeLoader, "[[...]]"},
		{"&a {k: *a}\n", SafeLoader, "{'k': {...}}"},
		{"!!python/complex (1+2j)", FullLoader, "(1+2j)"},
		{"!!python/complex nan", FullLoader, "(nan+0j)"},
		{"!!python/tuple [[1]]", FullLoader, "([1],)"},
		{"!!python/bytes aGk=", FullLoader, "b'hi'"},
		{"{!!python/tuple [1]: v}", FullLoader, "{(1,): 'v'}"},
		{"!!int '0x1f'", FullLoader, "31"},
		{"!!python/int 0x10", FullLoader, "16"},
	}
	for _, test := range cases {
		value, err := Load(test.stream, test.loader)
		if err != nil {
			t.Errorf("Load(%q): %v", test.stream, err)
			continue
		}
		if got := repr(t, value); got != test.want {
			t.Errorf("Load(%q):\n got %s\nwant %s", test.stream, got, test.want)
		}
	}
}

func TestLoadErrors(t *testing.T) {
	cases := []struct {
		stream string
		class  string
		want   string
	}{
		{"\tkey: value\n", classScannerError,
			"while scanning for the next token\nfound character '\\t' that cannot start any token\n" +
				"  in \"<unicode string>\", line 1, column 1:\n    \tkey: value\n    ^"},
		{"- [a, b\n", classParserError,
			"while parsing a flow sequence\n  in \"<unicode string>\", line 1, column 3:\n" +
				"    - [a, b\n      ^\nexpected ',' or ']', but got '<stream end>'\n" +
				"  in \"<unicode string>\", line 2, column 1:\n    \n    ^"},
		{"a: *missing\n", classComposerError,
			"found undefined alias 'missing'\n  in \"<unicode string>\", line 1, column 4:\n" +
				"    a: *missing\n       ^"},
		{"--- x\n--- y\n", classComposerError,
			"expected a single document in the stream\n  in \"<unicode string>\", line 1, column 5:\n" +
				"    --- x\n        ^\nbut found another document\n" +
				"  in \"<unicode string>\", line 2, column 1:\n    --- y\n    ^"},
		{"%YAML 2.0\n---\n", classParserError,
			"found incompatible YAML document (version 1.* is required)\n" +
				"  in \"<unicode string>\", line 1, column 1:\n    %YAML 2.0\n    ^"},
		{"!!int []\n", classConstructorError,
			"expected a scalar node, but found sequence\n" +
				"  in \"<unicode string>\", line 1, column 1:\n    !!int []\n    ^"},
		{"? {a: 1}\n: 2\n", classConstructorError,
			"while constructing a mapping\n  in \"<unicode string>\", line 1, column 1:\n" +
				"    ? {a: 1}\n    ^\nfound unhashable key\n" +
				"  in \"<unicode string>\", line 1, column 3:\n    ? {a: 1}\n      ^"},
		{"!unknown x\n", classConstructorError,
			"could not determine a constructor for the tag '!unknown'\n" +
				"  in \"<unicode string>\", line 1, column 1:\n    !unknown x\n    ^"},
		{"!!binary 'aGVsbG8'", classConstructorError,
			"failed to decode base64 data: Incorrect padding\n" +
				"  in \"<unicode string>\", line 1, column 1:\n    !!binary 'aGVsbG8'\n    ^"},
		{"!!binary 'a'", classConstructorError,
			"failed to decode base64 data: Invalid base64-encoded string: " +
				"number of data characters (1) cannot be 1 more than a multiple of 4\n" +
				"  in \"<unicode string>\", line 1, column 1:\n    !!binary 'a'\n    ^"},
		{"!!binary 'é'", classConstructorError,
			"failed to convert base64 data into ascii: 'ascii' codec can't encode " +
				"character '\\xe9' in position 0: ordinal not in range(128)\n" +
				"  in \"<unicode string>\", line 1, column 1:\n    !!binary 'é'\n    ^"},
		{"a: {<<: x}\n", classConstructorError,
			"while constructing a mapping\n  in \"<unicode string>\", line 1, column 4:\n" +
				"    a: {<<: x}\n       ^\nexpected a mapping or list of mappings for merging, " +
				"but found scalar\n  in \"<unicode string>\", line 1, column 9:\n" +
				"    a: {<<: x}\n            ^"},
		{"!!omap {a: 1}\n", classConstructorError,
			"while constructing an ordered map\nexpected a sequence, but found mapping\n" +
				"  in \"<unicode string>\", line 1, column 1:\n    !!omap {a: 1}\n    ^"},
	}
	for _, test := range cases {
		_, err := Load(test.stream, FullLoader)
		marked, ok := err.(*MarkedError)
		if !ok {
			t.Errorf("Load(%q): got %T %v, want a *MarkedError", test.stream, err, err)
			continue
		}
		if marked.Class != test.class {
			t.Errorf("Load(%q): class %s, want %s", test.stream, marked.Class, test.class)
		}
		if marked.Error() != test.want {
			t.Errorf("Load(%q):\n got %q\nwant %q", test.stream, marked.Error(), test.want)
		}
	}
}

func TestLoadPythonErrors(t *testing.T) {
	cases := []struct {
		stream string
		class  string
		want   string
	}{
		{"!!bool foo", "KeyError", "'foo'"},
		{"!!int abc", "ValueError", "invalid literal for int() with base 10: 'abc'"},
		{"!!float abc", "ValueError", "could not convert string to float: 'abc'"},
		{"!!int ''", "IndexError", "string index out of range"},
		{"!!timestamp x", "AttributeError", "'NoneType' object has no attribute 'groupdict'"},
		{"!!timestamp 2001-13-01", "ValueError", "month must be in 1..12"},
		{"!!timestamp 2001-02-30", "ValueError", "day is out of range for month"},
		{"!!timestamp 0000-12-14", "ValueError", "year 0 is out of range"},
		{"!!timestamp 2001-12-14 25:59:43", "ValueError", "hour must be in 0..23"},
		{"!!timestamp 2001-12-14 21:69:43", "ValueError", "minute must be in 0..59"},
		{"!!timestamp 2001-12-14 21:59:43 +25", "ValueError",
			"offset must be a timedelta strictly between -timedelta(hours=24) and " +
				"timedelta(hours=24), not datetime.timedelta(days=1, seconds=3600)."},
		{"!!python/complex x", "ValueError", "complex() arg is a malformed string"},
		{"{!!python/tuple [[1]]: v}", "TypeError", "unhashable type: 'list'"},
	}
	for _, test := range cases {
		_, err := Load(test.stream, FullLoader)
		pyErr, ok := err.(*PyError)
		if !ok {
			t.Errorf("Load(%q): got %T %v, want a *PyError", test.stream, err, err)
			continue
		}
		if pyErr.Class != test.class || pyErr.Error() != test.want {
			t.Errorf("Load(%q): got %s %q, want %s %q",
				test.stream, pyErr.Class, pyErr.Error(), test.class, test.want)
		}
	}
}

func TestReaderErrors(t *testing.T) {
	cases := []struct {
		stream any
		want   string
	}{
		{"a: \x01", "unacceptable character #x0001: special characters are not allowed\n" +
			"  in \"<unicode string>\", position 3"},
		{[]byte{'a', ':', ' ', 0xff}, "unacceptable character #x00ff: invalid start byte\n" +
			"  in \"<byte string>\", position 3"},
		{[]byte("a: \xc3"), "unacceptable character #x00c3: unexpected end of data\n" +
			"  in \"<byte string>\", position 3"},
		{[]byte("a: \xe0\x80\x80"), "unacceptable character #x00e0: invalid continuation byte\n" +
			"  in \"<byte string>\", position 3"},
		{[]byte{0xff, 0xfe, 'a'}, "unacceptable character #x0061: truncated data\n" +
			"  in \"<byte string>\", position 2"},
		{[]byte{0xff, 0xfe, 0x00, 0xd8}, "unacceptable character #x0000: unexpected end of data\n" +
			"  in \"<byte string>\", position 2"},
		{[]byte{0xff, 0xfe, 0x00, 0xdc, 0x00, 0xd8},
			"unacceptable character #x0000: illegal encoding\n" +
				"  in \"<byte string>\", position 2"},
		{[]byte{0xff, 0xfe, 0x00, 0x00},
			"unacceptable character #x0000: special characters are not allowed\n" +
				"  in \"<byte string>\", position 1"},
	}
	for _, test := range cases {
		_, err := SafeLoad(test.stream)
		readerErr, ok := err.(*ReaderError)
		if !ok {
			t.Errorf("SafeLoad(%q): got %T %v, want a *ReaderError", test.stream, err, err)
			continue
		}
		if readerErr.Error() != test.want {
			t.Errorf("SafeLoad(%q):\n got %q\nwant %q", test.stream, readerErr.Error(), test.want)
		}
	}
}

func TestReaderEncodings(t *testing.T) {
	cases := []struct {
		stream   any
		encoding string
		want     string
	}{
		{"a: 1\n", "", "{'a': 1}"},
		{[]byte("a: 1\n"), "utf-8", "{'a': 1}"},
		{[]byte("\xef\xbb\xbfa: 1\n"), "utf-8", "{'a': 1}"},
		{[]byte{0xff, 0xfe, 'a', 0, ':', 0, ' ', 0, '1', 0}, "utf-16-le", "{'a': 1}"},
		{[]byte{0xfe, 0xff, 0, 'a', 0, ':', 0, ' ', 0, '1'}, "utf-16-be", "{'a': 1}"},
	}
	for _, test := range cases {
		value, err := SafeLoad(test.stream)
		if err != nil {
			t.Errorf("SafeLoad(%q): %v", test.stream, err)
			continue
		}
		if got := repr(t, value); got != test.want {
			t.Errorf("SafeLoad(%q): got %s, want %s", test.stream, got, test.want)
		}
		tokens, err := Scan(test.stream)
		if err != nil {
			t.Errorf("Scan(%q): %v", test.stream, err)
			continue
		}
		start := tokens[0]
		switch {
		case test.encoding == "" && start.Encoding != nil:
			t.Errorf("Scan(%q): encoding %q, want None", test.stream, *start.Encoding)
		case test.encoding != "" && (start.Encoding == nil || *start.Encoding != test.encoding):
			t.Errorf("Scan(%q): encoding %v, want %q", test.stream, start.Encoding, test.encoding)
		}
	}
}

func TestLoadAllStopsAtTheError(t *testing.T) {
	docs, err := LoadAll("--- 1\n--- !unknown x\n--- 3\n", SafeLoader)
	if err == nil {
		t.Fatal("expected an error")
	}
	if got, want := repr(t, &List{Items: docs}), "[1]"; got != want {
		t.Errorf("documents before the error: got %s, want %s", got, want)
	}
}

func TestLoaderDifferences(t *testing.T) {
	stream := "--- !!int 1\n--- !!python/tuple [1]\n--- 2001-12-14\n"
	cases := []struct {
		loader Loader
		want   string
	}{
		{BaseLoader, "['1', ['1'], '2001-12-14']"},
		{FullLoader, "[1, (1,), datetime.date(2001, 12, 14)]"},
	}
	for _, test := range cases {
		docs, err := LoadAll(stream, test.loader)
		if err != nil {
			t.Errorf("LoadAll(%d): %v", test.loader, err)
			continue
		}
		if got := repr(t, &List{Items: docs}); got != test.want {
			t.Errorf("LoadAll(%d):\n got %s\nwant %s", test.loader, got, test.want)
		}
	}
	if _, err := LoadAll(stream, SafeLoader); err == nil {
		t.Error("SafeLoader: expected an error for !!python/tuple")
	}
}

func TestDictAndSet(t *testing.T) {
	d := NewDict()
	for _, key := range []any{big.NewInt(1), 1.0, true, "1"} {
		if err := d.Set(key, repr(t, key)); err != nil {
			t.Fatalf("Set(%v): %v", key, err)
		}
	}
	if d.Len() != 2 {
		t.Errorf("Len = %d, want 2", d.Len())
	}
	if got, want := repr(t, d), "{1: 'True', '1': \"'1'\"}"; got != want {
		t.Errorf("dict: got %s, want %s", got, want)
	}
	value, ok, err := d.Get(&Complex{Real: 1})
	if !ok || err != nil || value != "True" {
		t.Errorf("Get(complex(1)): %v %v %v", value, ok, err)
	}
	if _, _, err := d.Get(&List{}); err == nil || err.Error() != "unhashable type: 'list'" {
		t.Errorf("Get(list): %v", err)
	}
	if err := d.Set(&Tuple{Items: []any{&PySet{}}}, nil); err == nil ||
		err.Error() != "unhashable type: 'set'" {
		t.Errorf("Set(tuple of set): %v", err)
	}

	set := NewSet()
	for _, n := range []int64{3, 1, 2, 3} {
		if err := set.Add(big.NewInt(n)); err != nil {
			t.Fatalf("Add(%d): %v", n, err)
		}
	}
	if got, want := repr(t, set), "{1, 2, 3}"; got != want {
		t.Errorf("set: got %s, want %s", got, want)
	}
	if ok, err := set.Contains(2.0); !ok || err != nil {
		t.Errorf("Contains(2.0): %v %v", ok, err)
	}
	strings := NewSet()
	_ = strings.Add("b")
	_ = strings.Add("a")
	if got, want := repr(t, strings), "{'b', 'a'}"; got != want {
		t.Errorf("string set: got %s, want %s", got, want)
	}
}
