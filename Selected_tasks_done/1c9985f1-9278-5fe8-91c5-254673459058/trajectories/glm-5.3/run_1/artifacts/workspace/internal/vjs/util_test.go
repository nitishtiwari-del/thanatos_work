// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package vjs

// This file is the port of the original library's own util tests: the facts
// its suite asserts about the two utilities every validator and sanitizer
// starts with — the type name typeOf reads off a value, and the TypeError
// assertString raises for an argument that is not a string.

import (
	"math"
	"testing"

	"github.com/validatorjs/validator/internal/jsvalue"
)

// TestUtilTypeOf ports the suite's Util block: typeOf must read the type name
// off a value, and must not call an array an object.
func TestUtilTypeOf(t *testing.T) {
	tests := []struct {
		name string
		arg  jsvalue.Value
		want string
	}{
		{"array", jsvalue.ArrayValue(nil), "array"},
		{"null", jsvalue.Value{Kind: jsvalue.Null}, "null"},
		{"object", jsvalue.ObjectValue(jsvalue.NewObject()), "object"},
		{"date", jsvalue.DateValue(0), "date"},
		{"string", jsvalue.StringValueStr("ezkemboi"), "string"},
		{"string from String()", jsvalue.StringValueStr("kemboi"), "string"},
		{"undefined", jsvalue.Value{}, "undefined"},
		{"number", jsvalue.NumberValue(2021), "number"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := typeOf(tt.arg); got != tt.want {
				t.Errorf("typeOf(%s): got %q, expected %q", tt.name, got, tt.want)
			}
		})
	}
	if got := typeOf(jsvalue.ArrayValue(nil)); got == "object" {
		t.Error(`typeOf([]): got "object", expected it not to be`)
	}
}

// TestUtilAssertString ports the suite's assertString block: an argument that
// is not a string must raise a TypeError, and a string must not, empty or
// not.
func TestUtilAssertString(t *testing.T) {
	throws := []struct {
		name string
		arg  jsvalue.Value
	}{
		{"undefined", jsvalue.Value{}},
		{"null", jsvalue.Value{Kind: jsvalue.Null}},
		{"Boolean", jsvalue.BoolValue(true)},
		{"Date", jsvalue.DateValue(0)},
		{"Number(NaN)", jsvalue.NumberValue(math.NaN())},
		{"Number", jsvalue.NumberValue(2024)},
		{"Object", jsvalue.ObjectValue(jsvalue.NewObject())},
		{"Array", jsvalue.ArrayValue(nil)},
	}
	for _, tt := range throws {
		t.Run(tt.name, func(t *testing.T) {
			_, thrown := assertString(tt.arg, "test")
			if thrown == nil {
				t.Fatalf("assertString(%s): passed, expected it to raise", tt.name)
			}
			if got := jsvalue.ToString(thrown.Name); got != "TypeError" {
				t.Errorf("assertString(%s): raised %s, expected TypeError", tt.name, got)
			}
		})
	}
	doesNotThrow := []struct {
		name string
		arg  jsvalue.Value
	}{
		{"empty string", jsvalue.StringValueStr("")},
		{"string", jsvalue.StringValueStr("antidisestablishmentarianism")},
	}
	for _, tt := range doesNotThrow {
		t.Run(tt.name, func(t *testing.T) {
			units, thrown := assertString(tt.arg, "test")
			if thrown != nil {
				t.Fatalf("assertString(%s): raised %s: %s", tt.name,
					jsvalue.ToString(thrown.Name), jsvalue.ToString(thrown.Message))
			}
			if got := jsvalue.ToString(units); got != jsvalue.ToString(tt.arg.Str) {
				t.Errorf("assertString(%s): got %q, expected %q", tt.name, got, jsvalue.ToString(tt.arg.Str))
			}
		})
	}
}
