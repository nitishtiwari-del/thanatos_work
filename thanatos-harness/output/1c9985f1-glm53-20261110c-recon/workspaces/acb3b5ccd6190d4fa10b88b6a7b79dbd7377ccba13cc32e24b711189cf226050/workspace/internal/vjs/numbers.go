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
	"math"

	"github.com/validatorjs/validator/internal/jsnum"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// parseIntValue reads a value the way the language's parseInt does: the value
// is first a string, then read as a decimal integer.
func parseIntValue(v jsvalue.Value) float64 {
	return jsnum.ParseInt(jsStringOf(v), 10)
}

// parseFloatValue reads a value the way the language's parseFloat does.
func parseFloatValue(v jsvalue.Value) float64 {
	return jsnum.ParseFloat(jsStringOf(v))
}

// jsRemainder is the language's own remainder operation, which the library
// uses when it asks whether one number divides another.
func jsRemainder(a, b float64) float64 {
	if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || b == 0 {
		return math.NaN()
	}
	if math.IsInf(b, 0) {
		return a
	}
	if a == 0 {
		return a
	}
	return math.Mod(a, b)
}

// objectWith builds an object from a map of properties, in the order the
// library's own object literals are written.
func objectWith(props map[string]jsvalue.Value) *jsvalue.Object {
	o := jsvalue.NewObject()
	for _, k := range sortedProps(props) {
		o.SetStr(k, props[k])
	}
	return o
}

// sortedProps lists a map's keys in the order the library writes its own
// object literals, which matters for the messages that name a property.
func sortedProps(m map[string]jsvalue.Value) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
