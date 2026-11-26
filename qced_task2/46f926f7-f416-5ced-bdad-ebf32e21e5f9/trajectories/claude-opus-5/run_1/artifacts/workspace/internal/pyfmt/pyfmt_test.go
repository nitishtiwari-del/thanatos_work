package pyfmt

import (
	"errors"
	"testing"

	"github.com/phfaist/pylatexenc"
)

func dict(pairs ...string) *Dict {
	d := NewDict()
	for i := 0; i+1 < len(pairs); i += 2 {
		d.Set(pairs[i], pairs[i+1])
	}
	return d
}

func TestFormatTuple(t *testing.T) {
	cases := []struct {
		format string
		args   Tuple
		want   string
	}{
		{"%s", Tuple{"x"}, "x"},
		{"%s/%s", Tuple{"a", "b"}, "a/b"},
		{"100%% sure", Tuple{}, "100% sure"},
		{"%%", Tuple{}, "%"},
		{"%5s|", Tuple{"ab"}, "   ab|"},
		{"%-5s|", Tuple{"ab"}, "ab   |"},
		{"%.1s", Tuple{"abc"}, "a"},
		{"%r", Tuple{"a'b"}, `"a'b"`},
		{"no placeholder", Tuple{}, "no placeholder"},
	}
	for _, c := range cases {
		got, err := Format(c.format, c.args)
		if err != nil {
			t.Errorf("Format(%q, %v): %v", c.format, c.args, err)
			continue
		}
		if got != c.want {
			t.Errorf("Format(%q, %v) = %q, want %q", c.format, c.args, got, c.want)
		}
	}
}

func TestFormatDict(t *testing.T) {
	cases := []struct {
		format string
		args   *Dict
		want   string
	}{
		{"%(1)s", dict("1", "x"), "x"},
		{"%(2)s/%(1)s", dict("1", "a", "2", "b"), "b/a"},
		{"%(body)s", dict("body", "B"), "B"},
		{"%r", dict("1", "x"), "{'1': 'x'}"},
		{"%s", dict("1", "x"), "{'1': 'x'}"},
	}
	for _, c := range cases {
		got, err := Format(c.format, c.args)
		if err != nil {
			t.Errorf("Format(%q): %v", c.format, err)
			continue
		}
		if got != c.want {
			t.Errorf("Format(%q) = %q, want %q", c.format, got, c.want)
		}
	}
}

func TestFormatErrors(t *testing.T) {
	cases := []struct {
		format string
		args   Args
		class  string
	}{
		{"%s %s", Tuple{"a"}, "TypeError"},
		{"%s", Tuple{"a", "b"}, "TypeError"},
		{"%(3)s", dict("1", "x"), "KeyError"},
		{"%(1)s", Tuple{"x"}, "TypeError"},
		{"%d", Tuple{"x"}, "TypeError"},
		{"%f", Tuple{"x"}, "TypeError"},
		{"%q", Tuple{"x"}, "ValueError"},
		{"%", nil, "ValueError"},
	}
	for _, c := range cases {
		args := c.args
		if args == nil {
			args = Tuple{}
		}
		_, err := Format(c.format, args)
		var be *pylatexenc.BuiltinError
		if !errors.As(err, &be) {
			t.Errorf("Format(%q): expected a BuiltinError, got %v", c.format, err)
			continue
		}
		if be.Class != c.class {
			t.Errorf("Format(%q): error class %q, want %q (%s)", c.format, be.Class,
				c.class, be.Message)
		}
	}
}

func TestKeyErrorMessage(t *testing.T) {
	_, err := Format("%(3)s", dict("1", "x"))
	if err == nil {
		t.Fatal("expected an error")
	}
	if err.Error() != "KeyError: '3'" {
		t.Errorf("error = %q", err.Error())
	}
}
