package jsonata

import (
	"math"
	"testing"
)

func TestFormatNumberJS(t *testing.T) {
	cases := []struct {
		value    float64
		expected string
	}{
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{1, "1"},
		{-1, "-1"},
		{0.5, "0.5"},
		{1.0 / 3, "0.3333333333333333"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{1.5e21, "1.5e+21"},
		{1e-6, "0.000001"},
		{1e-7, "1e-7"},
		{1.5e-7, "1.5e-7"},
		{123456789012345678, "123456789012345680"},
		{math.MaxFloat64, "1.7976931348623157e+308"},
		{5e-324, "5e-324"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{math.NaN(), "NaN"},
	}
	for _, testcase := range cases {
		if got := formatNumberJS(testcase.value); got != testcase.expected {
			t.Errorf("expected %s, got %s", testcase.expected, got)
		}
	}
}

func TestObjectKeysAreInJavaScriptOrder(t *testing.T) {
	obj := NewObject()
	for _, key := range []string{"b", "2", "a", "10", "1", "x1", "01"} {
		obj.Set(key, true)
	}
	expected := []string{"1", "2", "10", "b", "a", "x1", "01"}
	keys := obj.Keys()
	if len(keys) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, keys)
	}
	for i, key := range keys {
		if key != expected[i] {
			t.Fatalf("expected %v, got %v", expected, keys)
		}
	}
}

func TestObjectKeepsThePositionOfAKeyThatIsSetAgain(t *testing.T) {
	obj := NewObject()
	obj.Set("a", float64(1))
	obj.Set("b", float64(2))
	obj.Set("a", float64(3))
	if got := describe(obj); got != `{"a":3,"b":2}` {
		t.Errorf("expected {\"a\":3,\"b\":2}, got %s", got)
	}
}

func TestMarshalAndUnmarshal(t *testing.T) {
	cases := []string{
		`{"a":1,"b":[1,2,{"c":null}],"d":"x"}`,
		`[]`,
		`{}`,
		`"text"`,
		`1.5`,
		`true`,
		`null`,
		`{"escaped":"\"\\\u0001\n"}`,
		`{"unicode":"héllo 😀"}`,
	}
	for _, text := range cases {
		value, err := Unmarshal([]byte(text))
		if err != nil {
			t.Fatalf("cannot read %s: %v", text, err)
		}
		if got := describe(value); got != text {
			t.Errorf("expected %s, got %s", text, got)
		}
	}
}

func TestUnmarshalRejectsMalformedJSON(t *testing.T) {
	for _, text := range []string{"", "{", "[1,]", `{"a"}`, "tru", "1 2", `"unterminated`} {
		if _, err := Unmarshal([]byte(text)); err == nil {
			t.Errorf("expected %q to be rejected", text)
		}
	}
}

func TestMarshalUndefined(t *testing.T) {
	text, defined, err := Marshal(nil)
	if err != nil {
		t.Fatal(err)
	}
	if defined || text != nil {
		t.Errorf("expected an undefined value to have no JSON form, got %q", text)
	}
}
