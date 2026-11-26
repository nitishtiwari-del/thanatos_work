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
	"github.com/validatorjs/validator/internal/jsvalue"
)

// Version is the library's own version string.
const Version = "13.15.35"

// entry is one property of the library, in the order the library exports it.
type entry struct {
	name  string
	value jsvalue.Value
}

// registry holds the library's properties in export order.
var registry []entry

// index maps a property name to its position in the registry.
var index = map[string]int{}

// add registers a property in the export order.
func add(name string, v jsvalue.Value) {
	if _, ok := index[name]; ok {
		panic("duplicate property " + name)
	}
	index[name] = len(registry)
	registry = append(registry, entry{name: name, value: v})
}

// fn registers a function property.
func fn(name string, call func(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown)) {
	add(name, jsvalue.FunctionValue(name, call))
}

// alias registers a property that names the same function value as an earlier
// property, the way the library exports a function under two names. The value
// keeps the function's own name, which is the name the language prints for it.
func alias(name, canonical string) {
	i, ok := index[canonical]
	if !ok {
		panic("alias of unknown property " + canonical)
	}
	add(name, registry[i].value)
}

// str registers a string property.
func str(name, value string) {
	add(name, jsvalue.StringValueStr(value))
}

// list registers an array of strings, the locale lists the library exports.
func list(name string, items []string) {
	vals := make([]jsvalue.Value, 0, len(items))
	for _, s := range items {
		vals = append(vals, jsvalue.StringValueStr(s))
	}
	add(name, jsvalue.ArrayValue(vals))
}

// PropertyNames returns the library's property names in export order.
func PropertyNames() []string {
	out := make([]string, 0, len(registry))
	for _, e := range registry {
		out = append(out, e.name)
	}
	return out
}

// Lookup returns the value of a property by name, or false when the library
// has no such property.
func Lookup(name string) (jsvalue.Value, error) {
	i, ok := index[name]
	if !ok {
		return jsvalue.Value{}, errUnknownName(name)
	}
	return registry[i].value, nil
}

// Call calls a library function by name with the given arguments. It
// returns the error the function raises, or a plain error when the name is
// not a function.
func Call(name string, args []jsvalue.Value) (jsvalue.Value, error) {
	i, ok := index[name]
	if !ok {
		return jsvalue.Value{}, errUnknownName(name)
	}
	v := registry[i].value
	if v.Kind != jsvalue.Function {
		return jsvalue.Value{}, &notFunction{name: name}
	}
	result, thrown := v.Fn.Call(args)
	if thrown != nil {
		return jsvalue.Value{}, thrown
	}
	return result, nil
}

// notFunction reports a property that is not a function.
type notFunction struct{ name string }

func (e *notFunction) Error() string { return "'" + e.name + "' is not a function" }

// unknownName reports a property the library does not have.
type unknownName struct{ name string }

func (e *unknownName) Error() string { return "unknown name '" + e.name + "'" }

func errUnknownName(name string) error { return &unknownName{name: name} }
