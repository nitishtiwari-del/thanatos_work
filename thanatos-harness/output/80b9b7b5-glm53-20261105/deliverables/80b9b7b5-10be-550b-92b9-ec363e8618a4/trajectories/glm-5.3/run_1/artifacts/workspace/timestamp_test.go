package yaml

import (
	"strings"
	"testing"
)

// TestTimestamps checks that a timestamp loads to the original's date or
// datetime, with its fraction and its time zone, and that a value it refuses
// raises the original's exception.
func TestTimestamps(t *testing.T) {
	for _, tc := range []struct {
		stream string
		want   string
	}{
		{"2001-12-14\n", "datetime.date(2001, 12, 14)"},
		{"2001-12-14t21:59:43.10-05:00\n",
			"datetime.datetime(2001, 12, 14, 21, 59, 43, 100000, tzinfo=datetime.timezone(datetime.timedelta(days=-1, seconds=68400)))"},
		{"2001-12-14 21:59:43.10 -5\n",
			"datetime.datetime(2001, 12, 14, 21, 59, 43, 100000, tzinfo=datetime.timezone(datetime.timedelta(days=-1, seconds=68400)))"},
		{"2001-12-15 2:59:43.10\n", "datetime.datetime(2001, 12, 15, 2, 59, 43, 100000)"},
		{"2001-12-15T02:59:43.1Z\n",
			"datetime.datetime(2001, 12, 15, 2, 59, 43, 100000, tzinfo=datetime.timezone.utc)"},
		{"2002-12-14\n", "datetime.date(2002, 12, 14)"},
		{"2001-12-14 21:59:43.005\n", "datetime.datetime(2001, 12, 14, 21, 59, 43, 5000)"},
		// A date without a time is a date, even with the tag.
		{"!!timestamp '2001-12-15'\n", "datetime.date(2001, 12, 15)"},
	} {
		data, err := SafeLoad(tc.stream)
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
		// The value dumps back plainly: the resolver detects the timestamp
		// tag, so the emitter leaves the tag out.
		out, derr := SafeDump(data, NewDumpOptions())
		if derr != nil {
			t.Errorf("%q: dump: %v", tc.stream, derr)
			continue
		}
		text, _ := out.(string)
		if !strings.HasSuffix(text, "\n") || strings.HasPrefix(text, "!!") {
			t.Errorf("%q: dumped %q", tc.stream, text)
		}
		// And loads back to the same value.
		again, lerr := SafeLoad(text)
		if lerr != nil {
			t.Errorf("%q: reload: %v", tc.stream, lerr)
			continue
		}
		againRepr, _ := Repr(again)
		if againRepr != tc.want {
			t.Errorf("%q: reloaded\n got %s\nwant %s", tc.stream, againRepr, tc.want)
		}
	}
	// A value the timestamp constructor cannot parse raises the exception
	// the original raises, which comes from Python itself.
	for _, tc := range []struct {
		stream string
		class  string
		msg    string
	}{
		{"!!timestamp 'not a date'\n", "AttributeError", "'NoneType' object has no attribute 'groupdict'"},
		{"!!timestamp '2001-02-30'\n", "ValueError", "day is out of range for month"},
		{"!!timestamp '2001-12-15 02:59:60'\n", "ValueError", "second must be in 0..59"},
		{"!!timestamp '2001-13-01'\n", "ValueError", "month must be in 1..12"},
	} {
		_, err := SafeLoad(tc.stream)
		pyErr, ok := err.(*PyError)
		if !ok {
			t.Errorf("%q: got %T (%v)", tc.stream, err, err)
			continue
		}
		if pyErr.Class != tc.class || pyErr.Msg != tc.msg {
			t.Errorf("%q: got %s: %s, want %s: %s",
				tc.stream, pyErr.Class, pyErr.Msg, tc.class, tc.msg)
		}
	}
}

// TestBinary checks the !!binary tag: the bytes it builds, the text it dumps
// back and the values it refuses.
func TestBinary(t *testing.T) {
	// A plain value loads to bytes.
	data, err := SafeLoad("!!binary 'SGVsbG8='\n")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := Repr(data); got != "b'Hello'" {
		t.Errorf("got %s", got)
	}
	// And dumps back to base64 with the binary tag.
	out, derr := SafeDump([]byte("Hello"), NewDumpOptions())
	if derr != nil {
		t.Fatal(derr)
	}
	if out != "!!binary |\n  SGVsbG8=\n" {
		t.Errorf("got %q", out)
	}
	// Empty bytes: the emitter cannot use a block scalar for an empty value,
	// so it falls through to a double quoted one.
	out, derr = SafeDump([]byte{}, NewDumpOptions())
	if derr != nil {
		t.Fatal(derr)
	}
	if out != "!!binary \"\"\n" {
		t.Errorf("got %q", out)
	}
	// base64 skips characters outside its alphabet, so the original raises no
	// error for them; a data length it cannot take does raise one.
	data, err = SafeLoad("!!binary '!!!!'\n")
	if err != nil {
		t.Errorf("invalid characters: %v", err)
	} else if got, _ := Repr(data); got != "b''" {
		t.Errorf("got %s", got)
	}
	_, err = SafeLoad("!!binary 'binary data encoded'\n")
	marked, ok := err.(*MarkedError)
	if !ok {
		t.Fatalf("got %T (%v)", err, err)
	}
	if marked.Class != "ConstructorError" || !strings.HasPrefix(marked.Error(),
		"failed to decode base64 data: Invalid base64-encoded string: number of data characters (17) cannot be 1 more than a multiple of 4") {
		t.Errorf("got %s: %s", marked.Class, marked.Error())
	}
	// Data the codec cannot hold in ascii raises the constructor's error.
	_, err = SafeLoad("!!binary 'двоичные данные'\n")
	marked, ok = err.(*MarkedError)
	if !ok {
		t.Fatalf("got %T (%v)", err, err)
	}
	if marked.Class != "ConstructorError" ||
		!strings.HasPrefix(marked.Error(), "failed to convert base64 data into ascii: 'ascii' codec can't encode") {
		t.Errorf("got %s: %s", marked.Class, marked.Error())
	}
}
