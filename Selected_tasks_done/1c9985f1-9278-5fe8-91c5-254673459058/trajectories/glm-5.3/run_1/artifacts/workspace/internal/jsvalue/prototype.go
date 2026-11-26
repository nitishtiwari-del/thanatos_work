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

package jsvalue

// inheritedMembers lists the members of Object.prototype that an ordinary
// object inherits, which the language's own `in` operator finds in every
// table. Their behaviour is part of the library's own observable surface:
// looking a name up in one of its tables finds them.
var inheritedMembers = map[string]bool{
	"constructor":          true,
	"hasOwnProperty":       true,
	"isPrototypeOf":        true,
	"propertyIsEnumerable": true,
	"toLocaleString":       true,
	"toString":             true,
	"valueOf":              true,
	"__defineGetter__":     true,
	"__defineSetter__":     true,
	"__lookupGetter__":     true,
	"__lookupSetter__":     true,
	"__proto__":            true,
}

// IsInheritedMember reports whether an ordinary object of the language
// inherits a member under this key, which the `in` operator finds even though
// the object has no own property of that name.
func IsInheritedMember(name string) bool { return inheritedMembers[name] }

// PrototypeMember returns the member an ordinary object with the given
// receiver inherits under this key, which the language's own property lookup
// finds: the eleven functions of Object.prototype, and for __proto__ the
// prototype object itself. Called as a method of the receiver, the functions
// answer as the language's own do.
func PrototypeMember(name string, receiver Value) (Value, bool) {
	if !inheritedMembers[name] {
		return Value{}, false
	}
	if name == "__proto__" {
		return PrototypeObject(), true
	}
	return FunctionValue(name, func(args []Value) (Value, *Thrown) {
		switch name {
		case "toString", "toLocaleString":
			return StringValueStr("[object Object]"), nil
		case "valueOf":
			return receiver, nil
		case "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable":
			return False, nil
		case "__lookupGetter__", "__lookupSetter__":
			return UndefinedValue, nil
		case "constructor":
			// The Object constructor wraps the value it is called on, and the
			// wrapper's own enumerable properties are the indices of the
			// string it wraps.
			obj := NewObject()
			if len(args) > 0 && args[0].Kind == String {
				for i, c := range args[0].Str {
					obj.Set(indexKey(i), StringValue([]uint16{c}))
				}
			}
			return ObjectValue(obj), nil
		case "__defineGetter__":
			return Value{}, TypeErrorf("Object.prototype.__defineGetter__: Expecting function")
		case "__defineSetter__":
			return Value{}, TypeErrorf("Object.prototype.__defineSetter__: Expecting function")
		}
		return UndefinedValue, nil
	}), true
}

// indexKey renders an array index as a property key, which the language keeps
// in ascending order among an object's own properties.
func indexKey(i int) []uint16 {
	if i < 10 {
		return []uint16{uint16('0' + i)}
	}
	digits := []uint16{}
	for n := i; n > 0; n /= 10 {
		digits = append([]uint16{uint16('0' + n%10)}, digits...)
	}
	return digits
}

// prototypeObject is the object every ordinary object inherits from, with the
// members the language gives it.
var prototypeObject = func() Value {
	o := NewObject()
	for _, name := range []string{
		"constructor", "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable",
		"toLocaleString", "toString", "valueOf", "__defineGetter__",
		"__defineSetter__", "__lookupGetter__", "__lookupSetter__",
	} {
		o.Set(ToUnits(name), placeholderMember(name))
	}
	return ObjectValue(o)
}()

// placeholderMember stands in for one of the prototype's members inside the
// prototype object itself, where the library's own tables never look.
func placeholderMember(name string) Value {
	return FunctionValue(name, func(args []Value) (Value, *Thrown) {
		return UndefinedValue, nil
	})
}

// PrototypeObject returns the object ordinary objects inherit from, which
// the language's own property lookup finds under __proto__.
func PrototypeObject() Value { return prototypeObject }
