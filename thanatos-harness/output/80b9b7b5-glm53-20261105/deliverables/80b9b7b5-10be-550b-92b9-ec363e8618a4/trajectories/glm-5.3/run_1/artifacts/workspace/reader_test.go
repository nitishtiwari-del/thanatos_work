package yaml

import "testing"

// TestReaderDecoding checks that a str or a bytes stream is decoded, checked
// and positioned as the original decodes it: the byte order mark, the
// encodings it picks and the errors it raises.
func TestReaderDecoding(t *testing.T) {
	for _, tc := range []struct {
		stream any
		want   string
	}{
		// A UTF-8 byte order mark stays in the buffer as a code point, so
		// the character after it is at position 1.
		{[]byte{0xef, 0xbb, 0xbf, 0x01},
			"unacceptable character #x0001: special characters are not allowed\n" +
				"  in \"<byte string>\", position 1"},
		// A UTF-16 byte order mark picks the encoding, and the mark itself
		// is decoded as a code point.
		{[]byte{0xff, 0xfe, 0}, "unacceptable character #x0000: truncated data\n" +
			"  in \"<byte string>\", position 2"},
		{[]byte{0xfe, 0xff, 0}, "unacceptable character #x0000: truncated data\n" +
			"  in \"<byte string>\", position 2"},
		// A truncated UTF-8 sequence raises the codec's own error.
		{[]byte{'a', 0xc3}, "unacceptable character #x00c3: unexpected end of data\n" +
			"  in \"<byte string>\", position 1"},
		// A bad UTF-8 lead byte.
		{[]byte{0x28, 0x29, 0xff}, "unacceptable character #x00ff: invalid start byte\n" +
			"  in \"<byte string>\", position 2"},
		// A str stream is checked as it is given.
		{"\x01", "unacceptable character #x0001: special characters are not allowed\n" +
			"  in \"<unicode string>\", position 0"},
		// A byte order mark in a str stream is content the scanner skips.
		{"\ufeffa: 1\n", ""},
		{[]byte{0xef, 0xbb, 0xbf, 'a', ':', ' ', '1', '\n'}, ""},
	} {
		_, err := SafeLoad(tc.stream)
		if tc.want == "" {
			if err != nil {
				t.Errorf("%q: %v", tc.stream, err)
				continue
			}
			continue
		}
		readerErr, ok := err.(*ReaderError)
		if !ok {
			t.Errorf("%q: got %T (%v)", tc.stream, err, err)
			continue
		}
		if readerErr.Error() != tc.want {
			t.Errorf("%q:\n got %q\nwant %q", tc.stream, readerErr.Error(), tc.want)
		}
	}
	// A decoded stream with a byte order mark loads its document.
	data, err := SafeLoad([]byte{0xef, 0xbb, 0xbf, 'a', ':', ' ', '1', '\n'})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := Repr(data); got != "{'a': 1}" {
		t.Errorf("got %s", got)
	}
	// A UTF-16 stream with a byte order mark loads its document too.
	utf16 := []byte{0xff, 0xfe, 0x61, 0, 0x3a, 0, 0x20, 0, 0x31, 0, 0x0a, 0}
	data, err = SafeLoad(utf16)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := Repr(data); got != "{'a': 1}" {
		t.Errorf("got %s", got)
	}
}
