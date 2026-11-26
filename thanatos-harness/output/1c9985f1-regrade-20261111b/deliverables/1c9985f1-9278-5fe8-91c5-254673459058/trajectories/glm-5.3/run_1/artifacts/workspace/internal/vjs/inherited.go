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
	"github.com/validatorjs/validator/internal/jsregexp"
	"github.com/validatorjs/validator/internal/jsvalue"
)

// The library's own code reads its locale tables with the language's own `in`
// operator and indexing, which find the members every ordinary object inherits
// from its prototype. The members are part of the library's observable
// behaviour: a pattern table's `.test` call on one of them fails, a function
// table's call answers as the member does, and a mark table hands the member to
// a template literal, which renders its string form.

// tablePattern finds the pattern a locale names in one of the library's own
// pattern tables. A key that names an inherited member gives the error the
// library's own `.test` call raises, which names the library's source text.
func tablePattern(patterns map[string]*jsregexp.RegExp, name, source string) (*jsregexp.RegExp, *jsvalue.Thrown) {
	if p, ok := patterns[name]; ok {
		return p, nil
	}
	if jsvalue.IsInheritedMember(name) {
		return nil, jsvalue.TypeErrorf("%s.test is not a function", source)
	}
	return nil, nil
}

// tableMark finds the decimal mark a locale names in the library's own mark
// table, as the library's own template literal renders it: an inherited member
// renders as its own string form, and a name the table does not know renders
// as the undefined value does.
func tableMark(marks map[string]string, name string) (string, bool) {
	if m, ok := marks[name]; ok {
		return m, true
	}
	if m, ok := jsvalue.PrototypeMember(name, jsvalue.UndefinedValue); ok {
		return jsvalue.ToString(jsvalue.ValueToString(m)), true
	}
	return "", false
}

// tableIn reports whether the language's own `in` operator finds the key in
// one of the library's own pattern tables, which it does for the members
// every ordinary object inherits.
func tableIn(patterns map[string]*jsregexp.RegExp, name string) bool {
	if _, ok := patterns[name]; ok {
		return true
	}
	return jsvalue.IsInheritedMember(name)
}

// tableKey builds the object form of one of the library's own function tables,
// with the table's own validators as functions named as the language names
// them, which the inherited valueOf hands back and the command line prints.
func tableKey(order []string, call func(locale string, args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown)) *jsvalue.Object {
	o := jsvalue.NewObject()
	for _, key := range order {
		locale := key
		o.SetStr(key, jsvalue.FunctionValue(key, func(args []jsvalue.Value) (jsvalue.Value, *jsvalue.Thrown) {
			return call(locale, args)
		}))
	}
	return o
}

// callTable calls the validator a locale names in one of the library's own
// function tables, the way the library's own call does: an own key gives the
// table's own validator, an inherited key gives the member the language's own
// property lookup finds on the table, and a member that is not callable raises
// the runtime's own error for the call.
func callTable(table jsvalue.Value, name string, args []jsvalue.Value, source string) (jsvalue.Value, bool, *jsvalue.Thrown) {
	if table.Kind == jsvalue.PlainObject {
		if v, ok := table.Obj.GetStr(name); ok {
			v, t := callMember(v, args, source)
			return v, true, t
		}
	}
	if m, ok := jsvalue.PrototypeMember(name, table); ok {
		v, t := callMember(m, args, source)
		return v, true, t
	}
	return jsvalue.Value{}, false, nil
}

// callMember calls a value the library's own code calls, raising the runtime's
// own error when the value is not a function.
func callMember(v jsvalue.Value, args []jsvalue.Value, source string) (jsvalue.Value, *jsvalue.Thrown) {
	if v.Kind != jsvalue.Function {
		return jsvalue.Value{}, jsvalue.TypeErrorf("%s is not a function", source)
	}
	return v.Fn.Call(args)
}

// destructure reads one property of an option object the way the language's
// own binding pattern does, which raises the runtime's own error for null and
// undefined and reads the property of every other value.
func destructure(options jsvalue.Value, name string) (jsvalue.Value, *jsvalue.Thrown) {
	switch options.Kind {
	case jsvalue.Null:
		return jsvalue.Value{}, jsvalue.TypeErrorf("Cannot destructure property '%s' of 'options' as it is null.", name)
	case jsvalue.Undefined:
		return jsvalue.Value{}, jsvalue.TypeErrorf("Cannot destructure property '%s' of 'options' as it is undefined.", name)
	}
	v, _ := propOf(options, name)
	return v, nil
}

// hasOwn reports whether the options object has the property of its own, as
// the library's own hasOwnProperty call does. An option object that carries
// a property of that name shadows the method the call would use, which makes
// the call fail.
func hasOwn(options jsvalue.Value, name string) (bool, *jsvalue.Thrown) {
	if options.Kind == jsvalue.PlainObject {
		if _, ok := options.Obj.GetStr("hasOwnProperty"); ok {
			return false, jsvalue.TypeErrorf("options.hasOwnProperty is not a function")
		}
	}
	_, ok := propOf(options, name)
	return ok, nil
}
