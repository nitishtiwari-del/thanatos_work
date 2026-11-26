package pystr

import "testing"

func TestNFC(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"abc", "abc"},
		{"e\u0301", "\u00e9"},
		{"\u00e9", "\u00e9"},
		{"a\u0308\u0301", "\u00e4\u0301"},
		// Canonical ordering is applied before composing.
		{"q\u0301\u0323", "q\u0323\u0301"},
		// Hangul is composed algorithmically.
		{"\u1100\u1161", "\uac00"},
		{"\u1100\u1161\u11a8", "\uac01"},
		{"\uac00\u11a8", "\uac01"},
		// A singleton decomposition is replaced by its canonical equivalent.
		{"\u212b", "\u00c5"},
		{"\u2126", "\u03a9"},
		// Composition exclusions are decomposed and not recomposed.
		{"\u0958", "\u0915\u093c"},
		{"\u0915\u093c", "\u0915\u093c"},
		{"\u2adc", "\u2add\u0338"},
		// A pair whose members both have combining class zero.
		{"\u0cc6\u0cd5", "\u0cc7"},
	}
	for _, c := range cases {
		if got := NFC(c.in); got != c.want {
			t.Errorf("NFC(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestUpper(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"abc", "ABC"},
		{"", ""},
		// Python's str.upper() applies the full mapping.
		{"\u00df", "SS"},
		{"\ufb00", "FF"},
		{"\u0130", "\u0130"},
		{"\u0131", "I"},
		{"\u1e9e", "\u1e9e"},
		{"caf\u00e9", "CAF\u00c9"},
	}
	for _, c := range cases {
		if got := Upper(c.in); got != c.want {
			t.Errorf("Upper(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRepr(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"abc", "'abc'"},
		{"it's", `"it's"`},
		{`it's "x"`, `'it\'s "x"'`},
		{"a\nb", `'a\nb'`},
		{"a\tb\rc", `'a\tb\rc'`},
		{"\\", `'\\'`},
		{"\x00", `'\x00'`},
		{"\x7f", `'\x7f'`},
		{"caf\u00e9", "'caf\u00e9'"},
		{"\u00ad", `'\xad'`},
		{"\u200b", `'\u200b'`},
	}
	for _, c := range cases {
		if got := Repr(c.in); got != c.want {
			t.Errorf("Repr(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestIsSpaceAndIsAlpha(t *testing.T) {
	// CPython treats these as whitespace even though they are not in Go's
	// unicode.White_Space.
	for _, r := range []rune{0x1c, 0x1d, 0x1e, 0x1f, 0x85} {
		if !IsSpace(r) {
			t.Errorf("IsSpace(%#x) = false, want true", r)
		}
	}
	for _, r := range []rune{'a', '0', '_'} {
		if IsSpace(r) {
			t.Errorf("IsSpace(%q) = true, want false", r)
		}
	}
	if !IsAlpha('a') || IsAlpha('1') || IsAlpha('_') {
		t.Error("IsAlpha is wrong for ASCII")
	}
	if !IsAlphaStr("abc") || IsAlphaStr("") || IsAlphaStr("ab1") {
		t.Error("IsAlphaStr is wrong")
	}
}

func TestExpandTabs(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"a\tb", "a       b"},
		{"\t", "        "},
		{"ab\tc", "ab      c"},
		{"a\nb\tc", "a\nb       c"},
	}
	for _, c := range cases {
		if got := ExpandTabs(c.in, 8); got != c.want {
			t.Errorf("ExpandTabs(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRjustAndRuneLen(t *testing.T) {
	if got := Rjust("ab", 5, ' '); got != "   ab" {
		t.Errorf("Rjust = %q", got)
	}
	if got := Rjust("abcdef", 3, ' '); got != "abcdef" {
		t.Errorf("Rjust = %q", got)
	}
	if got := RuneLen("caf\u00e9"); got != 4 {
		t.Errorf("RuneLen = %d, want 4", got)
	}
}
