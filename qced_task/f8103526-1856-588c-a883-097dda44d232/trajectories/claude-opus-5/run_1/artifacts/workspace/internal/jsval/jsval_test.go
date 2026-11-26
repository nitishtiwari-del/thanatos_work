package jsval

import (
	"math"
	"testing"
)

// These values are computed at run time, so that the arithmetic is the
// arithmetic of a float and not of an exact constant.
var (
	third              = 1.0 / float64(3)
	pointOne, pointTwo = 0.1, 0.2
)

func TestNumberToString(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{-0, "0"},
		{1, "1"},
		{1.5, "1.5"},
		{-1.5, "-1.5"},
		{100, "100"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{1e-6, "0.000001"},
		{1e-7, "1e-7"},
		{third, "0.3333333333333333"},
		{pointOne + pointTwo, "0.30000000000000004"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{math.NaN(), "NaN"},
		{123456789012345680000, "123456789012345680000"},
		{1.2345678901234568e+29, "1.2345678901234568e+29"},
	}
	for _, c := range cases {
		if got := NumberToString(c.in); got != c.want {
			t.Errorf("NumberToString(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestStringToNumber(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"", 0},
		{"  12  ", 12},
		{"1.5", 1.5},
		{"+1.5", 1.5},
		{"-1.5", -1.5},
		{".5", 0.5},
		{"5.", 5},
		{"1e3", 1000},
		{"0x1f", 31},
		{"0b101", 5},
		{"0o17", 15},
		{"Infinity", math.Inf(1)},
		{"-Infinity", math.Inf(-1)},
		{"123456789012345678901234567890", 1.2345678901234568e+29},
	}
	for _, c := range cases {
		if got := StringToNumber(c.in); got != c.want {
			t.Errorf("StringToNumber(%q) = %v, want %v", c.in, got, c.want)
		}
	}
	for _, in := range []string{"abc", "12abc", "1,5", "0x", "--1", "1e"} {
		if got := StringToNumber(in); !math.IsNaN(got) {
			t.Errorf("StringToNumber(%q) = %v, want NaN", in, got)
		}
	}
}

func TestToStringAndBoolean(t *testing.T) {
	cases := []struct {
		in    Value
		text  string
		truth bool
	}{
		{Undefined, "undefined", false},
		{Null, "null", false},
		{true, "true", true},
		{false, "false", false},
		{float64(0), "0", false},
		{float64(1), "1", true},
		{math.NaN(), "NaN", false},
		{"", "", false},
		{"x", "x", true},
		{NewSafeString(""), "", true},
		{NewArray(float64(1), float64(2)), "1,2", true},
		{NewArray(Null, Undefined, float64(3)), ",,3", true},
		{NewArray(), "", true},
		{NewObject(), "[object Object]", true},
	}
	for _, c := range cases {
		if got := ToString(c.in); got != c.text {
			t.Errorf("ToString(%v) = %q, want %q", c.in, got, c.text)
		}
		if got := ToBoolean(c.in); got != c.truth {
			t.Errorf("ToBoolean(%v) = %v, want %v", c.in, got, c.truth)
		}
	}
}

func TestOperators(t *testing.T) {
	if got := Add("a", float64(1)); got != "a1" {
		t.Errorf(`Add("a", 1) = %v`, got)
	}
	if got := Add(float64(1), float64(2)); got != float64(3) {
		t.Errorf("Add(1, 2) = %v", got)
	}
	if got := Add(true, true); got != float64(2) {
		t.Errorf("Add(true, true) = %v", got)
	}
	if got := Add(NewArray(float64(1)), "x"); got != "1x" {
		t.Errorf("Add([1], x) = %v", got)
	}
	if got := Mod(float64(-7), float64(3)); got != float64(-1) {
		t.Errorf("Mod(-7, 3) = %v", got)
	}
	if got := FloorDiv(float64(-7), float64(2)); got != float64(-4) {
		t.Errorf("FloorDiv(-7, 2) = %v", got)
	}
	if got := Pow(float64(1), math.Inf(1)); !math.IsNaN(got.(float64)) {
		t.Errorf("Pow(1, Infinity) = %v, want NaN", got)
	}

	if !LooseEquals(float64(1), "1") {
		t.Error("1 == '1' should hold")
	}
	if StrictEquals(float64(1), "1") {
		t.Error("1 === '1' should not hold")
	}
	if !LooseEquals(Null, Undefined) {
		t.Error("null == undefined should hold")
	}
	if StrictEquals(math.NaN(), math.NaN()) {
		t.Error("NaN === NaN should not hold")
	}
	if LessThan("2", "10") {
		t.Error("'2' < '10' should not hold, strings compare by code unit")
	}
	if !LessThan("10", "2") {
		t.Error("'10' < '2' should hold, strings compare by code unit")
	}
	if LessThan(float64(2), float64(10)) != true {
		t.Error("2 < 10 should hold")
	}
	if LessThan(math.NaN(), float64(1)) {
		t.Error("a comparison with NaN is false")
	}
}

func TestObjectKeyOrder(t *testing.T) {
	obj := NewObject()
	for _, key := range []string{"b", "2", "a", "1", "10", "x"} {
		obj.Set(key, key)
	}
	want := []string{"1", "2", "10", "b", "a", "x"}
	got := obj.Keys()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}

	obj.Delete("2")
	if obj.Has("2") || obj.Len() != 5 {
		t.Errorf("the key was not removed: %v", obj.Keys())
	}
}

func TestStringsAreCountedInCodeUnits(t *testing.T) {
	if got := U16Len("héllo"); got != 5 {
		t.Errorf("U16Len = %d, want 5", got)
	}
	if got := U16Len("\U0001F44D"); got != 2 {
		t.Errorf("U16Len of a surrogate pair = %d, want 2", got)
	}
	if got := U16Slice("héllo", 1, 3); got != "él" {
		t.Errorf("U16Slice = %q", got)
	}
	if got := U16IndexOf("héllo", "llo", 0); got != 2 {
		t.Errorf("U16IndexOf = %d, want 2", got)
	}
	if got := U16LastIndexOf("abcabc", "b", 4); got != 4 {
		t.Errorf("U16LastIndexOf = %d, want 4", got)
	}
	if got := GetProp("héllo", "length"); got != float64(5) {
		t.Errorf("length = %v, want 5", got)
	}
	if got := GetProp("héllo", "1"); got != "é" {
		t.Errorf("index 1 = %v", got)
	}
}

func TestParseJSONKeepsOrder(t *testing.T) {
	val, err := ParseJSON(`{"b": 1, "2": "two", "a": [1, {"c": null}], "1": true}`)
	if err != nil {
		t.Fatalf("ParseJSON: %v", err)
	}
	obj, ok := val.(*Object)
	if !ok {
		t.Fatalf("got %T", val)
	}
	got, _ := StringifyJSON(obj, "")
	want := `{"1":true,"2":"two","b":1,"a":[1,{"c":null}]}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestParseJSONRefusesWhatJSONRefuses(t *testing.T) {
	for _, text := range []string{
		"", "  ", "{", "}", "{a: 1}", "{'a': 1}", `{"a": 1,}`, `{"a": 00}`,
		`{"a": 1.}`, `{"a": .5}`, `{"a": +1}`, `{"a": 1e}`, `{"a": NaN}`,
		`{"a": Infinity}`, `{"a": 'x'}`, `{"a": 1} x`, "[1,]",
	} {
		if _, err := ParseJSON(text); err == nil {
			t.Errorf("ParseJSON(%q) was accepted", text)
		}
	}
	for _, text := range []string{
		"{}", "[]", "null", "true", "3", `"x"`, `{"a": [1, {"b": null}]}`,
		`{"a": -0.5e+10}`, `{"a": 1E5}`, `{"a": "\u00e9\n\t\"\\\/"}`,
	} {
		if _, err := ParseJSON(text); err != nil {
			t.Errorf("ParseJSON(%q): %v", text, err)
		}
	}
}

func TestParseJSONNumbersOutOfRange(t *testing.T) {
	val, err := ParseJSON(`{"big": 1e400, "neg": -1e400, "tiny": 1e-400}`)
	if err != nil {
		t.Fatalf("ParseJSON: %v", err)
	}
	obj := val.(*Object)
	if got := obj.Get("big"); got != math.Inf(1) {
		t.Errorf("big = %v, want Infinity", got)
	}
	if got := obj.Get("neg"); got != math.Inf(-1) {
		t.Errorf("neg = %v, want -Infinity", got)
	}
	if got := obj.Get("tiny"); got != float64(0) {
		t.Errorf("tiny = %v, want 0", got)
	}
}

func TestStringifyJSON(t *testing.T) {
	obj := NewObject()
	obj.Set("a", float64(1))
	obj.Set("b", Undefined)
	obj.Set("c", NewArray(Undefined, math.NaN()))
	obj.Set("d", "a\"b\n")

	got, ok := StringifyJSON(obj, "")
	if !ok {
		t.Fatal("the object has no JSON form")
	}
	want := `{"a":1,"c":[null,null],"d":"a\"b\n"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}

	got, _ = StringifyJSON(NewArray(float64(1), float64(2)), "  ")
	want = "[\n  1,\n  2\n]"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if _, ok := StringifyJSON(Undefined, ""); ok {
		t.Error("undefined has no JSON form")
	}
}

func TestSortIsStable(t *testing.T) {
	items := []Value{"b", "a", "c", "a"}
	Sort(items, func(a, b Value) float64 {
		return float64(compareStrings(ToString(a), ToString(b)))
	})
	want := []string{"a", "a", "b", "c"}
	for i, w := range want {
		if items[i] != w {
			t.Fatalf("got %v, want %v", items, want)
		}
	}

	// Undefined values sort last, without being compared.
	items = []Value{"b", Undefined, "a"}
	Sort(items, func(a, b Value) float64 {
		if IsUndefined(a) || IsUndefined(b) {
			t.Error("an undefined value was compared")
		}
		return float64(compareStrings(ToString(a), ToString(b)))
	})
	if items[0] != "a" || items[1] != "b" || !IsUndefined(items[2]) {
		t.Errorf("got %v", items)
	}
}

func TestRegExpTranslation(t *testing.T) {
	re := NewRegExp("a+b", "i")
	if !re.Test("AAB") {
		t.Error("the i flag was not applied")
	}
	if got := re.String(); got != "/a+b/i" {
		t.Errorf("got %q", got)
	}
	if got := NewRegExp("l", "g").ReplaceAllJS("hello", "L"); got != "heLLo" {
		t.Errorf("got %q", got)
	}
	if got := NewRegExp("l", "").ReplaceAllJS("hello", "L"); got != "heLlo" {
		t.Errorf("got %q", got)
	}
	if got := NewRegExp(`(l+)`, "").ReplaceAllJS("hello", "[$1]"); got != "he[ll]o" {
		t.Errorf("got %q", got)
	}
	// Whitespace matches the characters JavaScript counts as whitespace.
	if !NewRegExp(`^\s+$`, "").Test("\u00a0 \t") {
		t.Error("the non-breaking space is whitespace")
	}
}

func TestCaseMapping(t *testing.T) {
	if got := ToUpperJS("straße"); got != "STRASSE" {
		t.Errorf("got %q, want STRASSE", got)
	}
	if got := ToLowerJS("İ"); got != "i\u0307" {
		t.Errorf("got %q", got)
	}
	if got := ToLowerJS("ΑΣ"); got != "ας" {
		t.Errorf("got %q, want ας", got)
	}
	if got := ToLowerJS("ΣΑ"); got != "σα" {
		t.Errorf("got %q, want σα", got)
	}
}
