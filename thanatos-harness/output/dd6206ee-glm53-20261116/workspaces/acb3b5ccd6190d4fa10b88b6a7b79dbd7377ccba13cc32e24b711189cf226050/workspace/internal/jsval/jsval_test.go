package jsval

import (
	"strings"
	"testing"
)

// corpus pairs JSON inputs with V8's own behaviour: either the exact error
// message JSON.parse reports, or "OK:" plus JSON.stringify(value, null, 1).
var corpus = []struct{ in, want string }{
	{"", "Unexpected end of JSON input"},
	{"  ", "Unexpected end of JSON input"},
	{"{", "Expected property name or '}' in JSON at position 1 (line 1 column 2)"},
	{"[", "Unexpected end of JSON input"},
	{"[1", "Expected ',' or ']' after array element in JSON at position 2 (line 1 column 3)"},
	{"{\"a\":1", "Expected ',' or '}' after property value in JSON at position 6 (line 1 column 7)"},
	{"{\"a\":1,", "Expected double-quoted property name in JSON at position 7 (line 1 column 8)"},
	{"{\"a\"", "Expected ':' after property name in JSON at position 4 (line 1 column 5)"},
	{"{}", "OK:{}"},
	{"[]", "OK:[]"},
	{"[1,]", "Unexpected token ']', \"[1,]\" is not valid JSON"},
	{"{,}", "Expected property name or '}' in JSON at position 1 (line 1 column 2)"},
	{"[,]", "Unexpected token ',', \"[,]\" is not valid JSON"},
	{"{\"a\":}", "Unexpected token '}', \"{\"a\":}\" is not valid JSON"},
	{"{\"name\": }\n", "Unexpected token '}', \"{\"name\": }\n\" is not valid JSON"},
	{"nul", "Unexpected end of JSON input"},
	{"null", "OK:null"},
	{"true", "OK:true"},
	{"false", "OK:false"},
	{"nulx", "Unexpected token 'x', \"nulx\" is not valid JSON"},
	{"tru", "Unexpected end of JSON input"},
	{"falsx", "Unexpected token 'x', \"falsx\" is not valid JSON"},
	{"nullx", "Unexpected non-whitespace character after JSON at position 4 (line 1 column 5)"},
	{"01", "Unexpected number in JSON at position 1 (line 1 column 2)"},
	{"{\"a\":01}", "Unexpected number in JSON at position 6 (line 1 column 7)"},
	{"-", "No number after minus sign in JSON at position 1 (line 1 column 2)"},
	{"{\"a\":-}", "No number after minus sign in JSON at position 6 (line 1 column 7)"},
	{"{\"a\":-x}", "No number after minus sign in JSON at position 6 (line 1 column 7)"},
	{"[-]", "No number after minus sign in JSON at position 2 (line 1 column 3)"},
	{"1.", "Unterminated fractional number in JSON at position 2 (line 1 column 3)"},
	{"1e", "Exponent part is missing a number in JSON at position 2 (line 1 column 3)"},
	{"1e+05", "OK:100000"},
	{"0.5e+3", "OK:500"},
	{"1E5", "OK:100000"},
	{"{\"a\":1e}", "Exponent part is missing a number in JSON at position 7 (line 1 column 8)"},
	{"{\"a\":1.2.3}", "Expected ',' or '}' after property value in JSON at position 8 (line 1 column 9)"},
	{"\"abc", "Unterminated string in JSON at position 4 (line 1 column 5)"},
	{"{\"a\":\"\\x\"}", "Bad escaped character in JSON at position 7 (line 1 column 8)"},
	{"{\"a\":\"\\u12\"}", "Bad Unicode escape in JSON at position 10 (line 1 column 11)"},
	{"[\"\\u00", "Bad Unicode escape in JSON at position 6 (line 1 column 7)"},
	{"[\"\\ud800x\"]", "OK:[\n \"\\ud800x\"\n]"},
	{"[\"\\uD800\\uDC00\"]", "OK:[\n \"\U00010000\"\n]"},
	{"{\"a\":\"b\u0001c\"}", "Bad control character in string literal in JSON at position 7 (line 1 column 8)"},
	{"[\"\\n\\t\\b\\f\\r\\/\"]", "OK:[\n \"\\n\\t\\b\\f\\r/\"\n]"},
	{"[1,2", "Expected ',' or ']' after array element in JSON at position 4 (line 1 column 5)"},
	{"[1 2]", "Expected ',' or ']' after array element in JSON at position 3 (line 1 column 4)"},
	{"[[]]", "OK:[\n []\n]"},
	{"{\"a\":1}}", "Unexpected non-whitespace character after JSON at position 7 (line 1 column 8)"},
	{"[1]x", "Unexpected non-whitespace character after JSON at position 3 (line 1 column 4)"},
	{"  {}  x", "Unexpected non-whitespace character after JSON at position 6 (line 1 column 7)"},
	{"{\"a\" 1}", "Expected ':' after property name in JSON at position 5 (line 1 column 6)"},
	{"{\"a\"::1}", "Unexpected token ':', \"{\"a\"::1}\" is not valid JSON"},
	{"{\"a\":nul}", "Unexpected token '}', \"{\"a\":nul}\" is not valid JSON"},
	{"{\"a\":tru}", "Unexpected token '}', \"{\"a\":tru}\" is not valid JSON"},
	{"{\"a\":1 null}", "Expected ',' or '}' after property value in JSON at position 7 (line 1 column 8)"},
	{"{\"a\":1,\"b\"}", "Expected ':' after property name in JSON at position 10 (line 1 column 11)"},
	{"[\"a\"\"b\"]", "Expected ',' or ']' after array element in JSON at position 4 (line 1 column 5)"},
	{"{\"a\":1\"b\":2}", "Expected ',' or '}' after property value in JSON at position 6 (line 1 column 7)"},
	{"{null}", "Expected property name or '}' in JSON at position 1 (line 1 column 2)"},
	{"{ }", "OK:{}"},
	{"[ ]", "OK:[]"},
	{"@", "Unexpected token '@', \"@\" is not valid JSON"},
	{"\u0000", "Unexpected token '\u0000', \"\u0000\" is not valid JSON"},
	{"{\"a\":\u0001}", "Unexpected token '\u0001', \"{\"a\":\u0001}\" is not valid JSON"},
	{"[1,\u0001]", "Unexpected token '\u0001', \"[1,\u0001]\" is not valid JSON"},
	{"[,\t]", "Unexpected token ',', \"[,\t]\" is not valid JSON"},
	{"x", "Unexpected token 'x', \"x\" is not valid JSON"},
	{"\ufeff{}", "Unexpected token '\ufeff', \"\ufeff{}\" is not valid JSON"},
	{"{\"a\":\\u0001}", "Unexpected token '\\', \"{\"a\":\\u0001}\" is not valid JSON"},
	{"{\"b\":\"\\u0001\"}", "OK:{\n \"b\": \"\\u0001\"\n}"},
	{"0.000001", "OK:0.000001"},
	{"1e-7", "OK:1e-7"},
	{"1e21", "OK:1e+21"},
	{"1e20", "OK:100000000000000000000"},
	{"123456789012345678901", "OK:123456789012345680000"},
	{"0.1", "OK:0.1"},
	{"0.30000000000000004", "OK:0.30000000000000004"},
	{"-0", "OK:0"},
	{"1e999", "OK:null"},
	{"-1e999", "OK:null"},
	{"{\"a\":1,\"b\":[1,2,{\"c\":null}]}", "OK:{\n \"a\": 1,\n \"b\": [\n  1,\n  2,\n  {\n   \"c\": null\n  }\n ]\n}"},
	{"{\"a\":\"\u4e2d\"}", "OK:{\n \"a\": \"\u4e2d\"\n}"},
	{"{\"\u00e9\":1}", "OK:{\n \"\u00e9\": 1\n}"},
	{"[\"\\u2028\"]", "OK:[\n \"\u2028\"\n]"},
	{"{\"a\":1e-7}", "OK:{\n \"a\": 1e-7\n}"},
	{"9007199254740993", "OK:9007199254740992"},
	{"{\"dup\":1,\"dup\":2}", "OK:{\n \"dup\": 2\n}"},
	{"  {\n  \"a\" : 1 ,\n  \"b\" : 2\n}", "OK:{\n \"a\": 1,\n \"b\": 2\n}"},
	{"[\"a\", \"b\\u00e9\"]", "OK:[\n \"a\",\n \"b\u00e9\"\n]"},
}

func TestParseMatchesV8(t *testing.T) {
	for _, tc := range corpus {
		v, err := Parse(tc.in)
		got := ""
		if err != nil {
			got = err.msg
		} else {
			s, serr := Stringify(v, 1)
			if serr != nil {
				t.Fatalf("Parse(%q): Stringify failed: %v", tc.in, serr)
			}
			got = "OK:" + s
		}
		if got != tc.want {
			t.Errorf("Parse(%q):\n got  %q\n want %q", tc.in, got, tc.want)
		}
	}
}

func TestStringifyNumberFormatting(t *testing.T) {
	cases := []struct {
		f    float64
		want string
	}{
		{0, "0"},
		{5, "5"},
		{-0, "0"},
		{0.5, "0.5"},
		{100000, "100000"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{1e-6, "0.000001"},
		{1e-7, "1e-7"},
		{123.456, "123.456"},
		{66.7, "66.7"},
		{0.30000000000000004, "0.30000000000000004"},
		{-42.25, "-42.25"},
	}
	for _, tc := range cases {
		if got := MustStringify(tc.f, 0); got != tc.want {
			t.Errorf("MustStringify(%v): got %q, want %q", tc.f, got, tc.want)
		}
	}
}

func TestU16LenAndClean(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"abc", 3},
		{"", 0},
		{"\u4e2d", 1},
		{"\U00010000", 2},
	}
	for _, tc := range cases {
		if got := U16Len(tc.in); got != tc.want {
			t.Errorf("U16Len(%q): got %d, want %d", tc.in, got, tc.want)
		}
	}
	if s := CleanUTF8("\U0001F600"); strings.ContainsRune(s, 0xFFFD) {
		t.Errorf("CleanUTF8 of an astral char changed it: %q", s)
	}
}

// TestStringifyCompact checks JSON.stringify's no-indent form.
func TestStringifyCompact(t *testing.T) {
	o := NewObj()
	o.Set("a", 1.0)
	o.Set("b", "x y")
	o.Set("c", &Arr{Items: []Value{true, nil}})
	inner := NewObj()
	o.Set("d", inner)
	got := MustStringify(o, 0)
	want := `{"a":1,"b":"x y","c":[true,null],"d":{}}`
	if got != want {
		t.Errorf("MustStringify compact: got %s, want %s", got, want)
	}
	if got := MustStringify(o, 1); got == want {
		t.Errorf("MustStringify indent 1 unexpectedly equals compact output")
	}
}

// TestObjectKeyOrderMatchesJavaScript checks that integer-like keys come
// first in ascending order, then the other keys in insertion order.
func TestObjectKeyOrderMatchesJavaScript(t *testing.T) {
	doc, err := Parse(`{"200":"a","default":"b","404":"c","01":"d","0":"e"}`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	obj := doc.(*Obj)
	want := `{"0":"e","200":"a","404":"c","default":"b","01":"d"}`
	if got := MustStringify(obj, 0); got != want {
		t.Fatalf("MustStringify: got %s, want %s", got, want)
	}
	var keys []string
	for _, e := range obj.Entries() {
		keys = append(keys, e.Key)
	}
	if strings.Join(keys, ",") != "0,200,404,default,01" {
		t.Fatalf("Entries keys: got %v, want [0 200 404 default 01]", keys)
	}
}
