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

import (
	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// jsCompare performs the language's own relational comparison, the way the
// library's own `>=`, `<`, `>` and `<=` do. The operator is one of "<", "<=",
// ">", ">=".
func jsCompare(a, b jsvalue.Value, op string) bool {
	// Both strings compare by code unit.
	if a.Kind == jsvalue.String && b.Kind == jsvalue.String {
		switch op {
		case "<":
			return jsLess(a.Str, b.Str)
		case "<=":
			return !jsLess(b.Str, a.Str)
		case ">":
			return jsLess(b.Str, a.Str)
		case ">=":
			return !jsLess(a.Str, b.Str)
		}
		return false
	}
	// Otherwise both sides are numbers, and a comparison with a value that is
	// not a number at all is false.
	x, okX := toComparisonNumber(a)
	y, okY := toComparisonNumber(b)
	if !okX || !okY {
		return false
	}
	switch op {
	case "<":
		return x < y
	case "<=":
		return x <= y
	case ">":
		return x > y
	case ">=":
		return x >= y
	}
	return false
}

// jsLess reports whether one string sorts before another, by code unit.
func jsLess(a, b []uint16) bool {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return len(a) < len(b)
}

// toComparisonNumber converts a value to the number the language compares,
// reporting false for the not-a-number that makes every comparison false.
func toComparisonNumber(v jsvalue.Value) (float64, bool) {
	switch v.Kind {
	case jsvalue.Number:
		return v.Num, true
	case jsvalue.String:
		return jsnum.ToNumber(v.Str), true
	case jsvalue.Boolean:
		if v.Bool {
			return 1, true
		}
		return 0, true
	case jsvalue.Null:
		return 0, true
	case jsvalue.Undefined:
		return nan64(), false
	case jsvalue.Array, jsvalue.PlainObject, jsvalue.Date, jsvalue.RegExp, jsvalue.Err, jsvalue.Function, jsvalue.BigInt, jsvalue.Symbol:
		return jsnum.ToNumber(jsStringOf(v)), true
	}
	return nan64(), false
}

// nan64 is the not-a-number value.
func nan64() float64 {
	var f float64
	return f / f
}

// strictEquals reports whether two values are the same value in the
// language's strictest sense, which the library's includes relies on.
func strictEquals(a, b jsvalue.Value) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case jsvalue.Undefined, jsvalue.Null:
		return true
	case jsvalue.Number:
		return a.Num == b.Num
	case jsvalue.String:
		return jsstr.Equal(a.Str, b.Str)
	case jsvalue.Boolean:
		return a.Bool == b.Bool
	}
	return false
}
