package pytextwrap

import "testing"

func TestFill(t *testing.T) {
	cases := []struct {
		text   string
		width  int
		indent int
		want   string
	}{
		{"one two three four five six", 10, 0, "one two\nthree four\nfive six"},
		{"Look, goof-ball -- use the -b option!", 20, 0,
			"Look, goof-ball --\nuse the -b option!"},
		{"averyveryverylongword", 8, 0, "averyver\nyverylon\ngword"},
		{"well-known-thing here", 8, 0, "well-\nknown-\nthing\nhere"},
		{"", 10, 0, ""},
		{"   ", 10, 0, ""},
		{"a\tb", 10, 0, "a       b"},
		{"one two three", 10, 3, "XXXone two\nthree"},
		{"hello world", 70, 0, "hello world"},
	}
	for _, c := range cases {
		indent := ""
		for i := 0; i < c.indent; i++ {
			indent += "X"
		}
		got, err := Fill(c.text, c.width, indent)
		if err != nil {
			t.Errorf("Fill(%q, %d): %v", c.text, c.width, err)
			continue
		}
		if got != c.want {
			t.Errorf("Fill(%q, %d, %q):\n got %q\nwant %q", c.text, c.width, indent,
				got, c.want)
		}
	}
}

func TestFillInvalidWidth(t *testing.T) {
	_, err := Fill("x", 0, "")
	if err == nil {
		t.Fatal("expected an error for width 0")
	}
	if err.Error() != "ValueError: invalid width 0 (must be > 0)" {
		t.Errorf("unexpected error %v", err)
	}
}
