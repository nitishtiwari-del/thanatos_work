package twig

import (
	"math"
	"testing"
)

func TestNumberToString(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{1, "1"},
		{-1, "-1"},
		{1.5, "1.5"},
		{0.1, "0.1"},
		{1.0 / 3.0, "0.3333333333333333"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{1.2e21, "1.2e+21"},
		{1e-6, "0.000001"},
		{1e-7, "1e-7"},
		{123456789012345678901234.0, "1.2345678901234569e+23"},
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{math.Copysign(0, -1), "0"},
	}

	for _, c := range cases {
		if got := numberToString(c.in); got != c.want {
			t.Errorf("numberToString(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestStringToNumber(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"", 0},
		{"  ", 0},
		{"1", 1},
		{" 2.5 ", 2.5},
		{"0x10", 16},
		{"1e3", 1000},
		{"Infinity", math.Inf(1)},
		{"-Infinity", math.Inf(-1)},
		{".5", 0.5},
		{"1.", 1},
	}

	for _, c := range cases {
		if got := stringToNumber(c.in); got != c.want {
			t.Errorf("stringToNumber(%q) = %v, want %v", c.in, got, c.want)
		}
	}

	for _, in := range []string{"abc", "1abc", "--1", "0x", "1 2"} {
		if got := stringToNumber(in); !math.IsNaN(got) {
			t.Errorf("stringToNumber(%q) = %v, want NaN", in, got)
		}
	}
}

func TestParseFloatString(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"1abc", 1},
		{" 2.5xyz", 2.5},
		{"1e3and", 1000},
		{".5.", 0.5},
		{"-3", -3},
	}

	for _, c := range cases {
		if got := parseFloatString(c.in); got != c.want {
			t.Errorf("parseFloatString(%q) = %v, want %v", c.in, got, c.want)
		}
	}
	if !math.IsNaN(parseFloatString("abc")) {
		t.Error("parseFloatString(\"abc\") is not NaN")
	}
}

func TestUTF16Helpers(t *testing.T) {
	const emoji = "a\U0001F600b"

	if got := utf16Len(emoji); got != 4 {
		t.Errorf("utf16Len = %d, want 4", got)
	}
	loneHigh := fromUTF16([]uint16{'a', 0xD83D})
	if got := utf16Slice(emoji, 0, 2); got != loneHigh {
		t.Errorf("utf16Slice kept %q", got)
	}
	if got := toWellFormed(utf16Slice(emoji, 0, 2)); got != "a\uFFFD" {
		t.Errorf("toWellFormed = %q", got)
	}
	if got := compareUTF16("\uFFFD", emoji); got <= 0 {
		t.Errorf("compareUTF16 = %d, want positive", got)
	}
	if got := compareUTF16("a", "b"); got != -1 {
		t.Errorf("compareUTF16(a, b) = %d", got)
	}
}

func TestCaseMapping(t *testing.T) {
	cases := []struct{ in, upper, lower string }{
		{"abc", "ABC", "abc"},
		{"ß", "SS", "ß"},
		{"ﬁ", "FI", "ﬁ"},
		{"İ", "İ", "i\u0307"},
		{"ΣΑΣ", "ΣΑΣ", "σας"},
		{"Σ", "Σ", "σ"},
	}

	for _, c := range cases {
		if got := jsToUpperCase(c.in); got != c.upper {
			t.Errorf("jsToUpperCase(%q) = %q, want %q", c.in, got, c.upper)
		}
		if got := jsToLowerCase(c.in); got != c.lower {
			t.Errorf("jsToLowerCase(%q) = %q, want %q", c.in, got, c.lower)
		}
	}
}

func TestObjectKeyOrder(t *testing.T) {
	o := newObj()
	o.Set("b", 1)
	o.Set("2", 2)
	o.Set("a", 3)
	o.Set("1", 4)

	want := []string{"1", "2", "b", "a"}
	got := o.Keys()
	if len(got) != len(want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("keys = %v, want %v", got, want)
		}
	}
}

func TestRegexpEngine(t *testing.T) {
	cases := []struct {
		pattern string
		input   string
		want    bool
	}{
		{"/^a/", "abc", true},
		{"/^b/", "abc", false},
		{"/b$/", "ab", true},
		{"/[0-9]+/", "x12", true},
		{`/^\d{3}$/`, "123", true},
		{`/^\d{3}$/`, "12", false},
		{"/a.c/", "abc", true},
		{"/a.c/", "a\nc", false},
		{"/a.c/s", "a\nc", true},
		{"/A/i", "a", true},
		{"/(a)\\1/", "aa", true},
		{"/(a)\\1/", "ab", false},
		{"/(?=a)a/", "a", true},
		{"/a(?!b)/", "ab", false},
		{"/(?<=a)b/", "ab", true},
		{`/\bword\b/`, "a word here", true},
		{"/^(?:ab)+$/", "abab", true},
		{"/a{2,3}/", "aa", true},
		{"/^[^a]/", "ba", true},
	}

	for _, c := range cases {
		re := parseRegexLiteral(c.pattern)
		if got := re.test(c.input); got != c.want {
			t.Errorf("%s.test(%q) = %v, want %v", c.pattern, c.input, got, c.want)
		}
	}
}

func TestJSONParse(t *testing.T) {
	v, err := jsonParse(`{"b":1,"a":[1,2,{"c":null}],"s":"x\u00e9","t":true}`)
	if err != nil {
		t.Fatal(err)
	}
	o, ok := v.(*jsObj)
	if !ok {
		t.Fatalf("parsed %T, want *jsObj", v)
	}
	if got := toStringValue(jsonEncode(o)); got != `{"b":1,"a":[1,2,{"c":null}],"s":"xé","t":true}` {
		t.Errorf("round trip = %s", got)
	}

	if _, err := jsonParse("{bad}"); err == nil {
		t.Error("invalid JSON accepted")
	}
}
