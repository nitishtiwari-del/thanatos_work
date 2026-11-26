package nunjucks

// memberLookup implements runtime.memberLookup: method properties return bound
// functions, everything else returns the property value.
func memberLookup(obj, val Value) Value {
	key := keyOf(val)
	switch t := obj.(type) {
	case Undefined, Null:
		return Undefined{}
	case Str:
		if v, ok := stringMember(string(t), key); ok {
			return v
		}
		return Undefined{}
	case SafeStr:
		// SafeStrings inherit the string methods, but have no index
		// properties; length comes from their own property.
		if key == "length" {
			return Num(float64(jsStrLen(t.S)))
		}
		if idx := objKey(key); idx < 0 {
			// Only non index properties resolve: the string methods and the
			// own properties of the SafeString.
			if m, ok := stringMember(t.S, key); ok {
				return m
			}
		}
		if m, ok := safeStringMember(t, key); ok {
			return m
		}
		return Undefined{}
	case *Arr:
		return arrayMember(t, key)
	case *Obj:
		if v, ok := t.Get(key); ok {
			return v
		}
		if m, ok := objectMember(t, key); ok {
			return m
		}
		return Undefined{}
	case *RegExp:
		return regexpMember(t, key)
	case *Func:
		return Undefined{}
	}
	if isNumber(obj) {
		return numberMember(float64(obj.(Num)), key)
	}
	return Undefined{}
}

// safeStringMember returns the extra properties a SafeString has.
func safeStringMember(s SafeStr, key string) (Value, bool) {
	switch key {
	case "val":
		return Str(s.S), true
	case "toString", "valueOf":
		return newFunc(key, func(args []Value) (Value, *jsError) {
			return Str(s.S), nil
		}), true
	case "hasOwnProperty":
		return newFunc(key, func(args []Value) (Value, *jsError) {
			if len(args) == 0 {
				return Bool(false), nil
			}
			return Bool(keyOf(args[0]) == "val"), nil
		}), true
	case "propertyIsEnumerable":
		return newFunc(key, func(args []Value) (Value, *jsError) {
			if len(args) == 0 {
				return Bool(false), nil
			}
			return Bool(keyOf(args[0]) == "val"), nil
		}), true
	}
	return nil, false
}

// arrayMember returns a property of an array: an index, the length, or a bound
// Array.prototype method. With the jinja compatibility layer installed, the
// Python style array members take precedence.
func arrayMember(a *Arr, key string) Value {
	if jinjaCompatInstalled {
		if m, ok := jinjaArrayMember(a, key); ok {
			return m
		}
	}
	if idx := objKey(key); idx >= 0 {
		v, ok := a.Get(idx)
		if !ok {
			return Undefined{}
		}
		return v
	}
	if key == "length" {
		return Num(float64(len(a.Items)))
	}
	if key == "index" && a.execIndex != nil {
		return Num(float64(*a.execIndex))
	}
	if m, ok := arrayMembers[key]; ok {
		return newFunc(key, func(args []Value) (Value, *jsError) {
			return m(a, args)
		})
	}
	return Undefined{}
}

// objectMember returns a bound Object.prototype method of a plain object,
// which templates reach through a missing property.
func objectMember(o *Obj, key string) (Value, bool) {
	if jinjaCompatInstalled {
		if m, ok := jinjaObjectMember(o, key); ok {
			return m, true
		}
	}
	if m, ok := objectMembers[key]; ok {
		return newFunc(key, func(args []Value) (Value, *jsError) {
			return m(o, args)
		}), true
	}
	if isObjectPrototypeName(key) {
		return newFunc(key, func(args []Value) (Value, *jsError) {
			return Undefined{}, nil
		}), true
	}
	return nil, false
}

// numberMember returns a property of a number.
func numberMember(n float64, key string) Value {
	if m, ok := numberMethods(key); ok {
		return newFunc(key, func(args []Value) (Value, *jsError) {
			return m(n, args)
		})
	}
	return Undefined{}
}

// numberMethods returns the Number.prototype methods reachable from templates.
func numberMethods(key string) (func(float64, []Value) (Value, *jsError), bool) {
	methods := map[string]func(float64, []Value) (Value, *jsError){
		"toFixed": func(n float64, args []Value) (Value, *jsError) {
			digits := 0
			if len(args) > 0 && !isUndefined(args[0]) {
				digits = int(toNumeric(args[0]))
			}
			return Str(toFixed(n, digits)), nil
		},
		"toPrecision": func(n float64, args []Value) (Value, *jsError) {
			if len(args) == 0 || isUndefined(args[0]) {
				return Str(formatNum(n)), nil
			}
			return Str(toPrecision(n, int(toNumeric(args[0])))), nil
		},
		"toExponential": func(n float64, args []Value) (Value, *jsError) {
			if len(args) == 0 || isUndefined(args[0]) {
				return Str(toExponential(n, -1)), nil
			}
			return Str(toExponential(n, int(toNumeric(args[0])))), nil
		},
		"toString": func(n float64, args []Value) (Value, *jsError) {
			radix := 10
			if len(args) > 0 && !isUndefined(args[0]) {
				radix = int(toNumeric(args[0]))
			}
			if radix < 2 || radix > 36 {
				return nil, newTypeError("toString() radix must be between 2 and 36")
			}
			return Str(numToStringRadix(n, radix)), nil
		},
		"toLocaleString": func(n float64, args []Value) (Value, *jsError) {
			return Str(formatNum(n)), nil
		},
		"valueOf": func(n float64, args []Value) (Value, *jsError) {
			return Num(n), nil
		},
	}
	m, ok := methods[key]
	return m, ok
}

// regexpMember returns a property of a regular expression.
func regexpMember(re *RegExp, key string) Value {
	switch key {
	case "source":
		if re.source == "" {
			return Str("(?:)")
		}
		return Str(re.source)
	case "flags":
		return Str(re.flags)
	case "global", "ignoreCase", "multiline", "sticky", "dotAll", "unicode":
		return Bool(false)
	case "lastIndex":
		return Num(re.lastIndex)
	case "test":
		return newFunc(key, func(args []Value) (Value, *jsError) {
			if len(args) == 0 {
				return Bool(false), nil
			}
			return Bool(re.testString(toString(args[0]))), nil
		})
	case "exec":
		return newFunc(key, func(args []Value) (Value, *jsError) {
			if len(args) == 0 {
				return Null{}, nil
			}
			m, index, ok := re.exec(toString(args[0]))
			if !ok {
				return Null{}, nil
			}
			arr := &Arr{}
			for _, s := range m {
				arr.Items = append(arr.Items, Str(s))
			}
			arr.execIndex = &index
			return arr, nil
		})
	case "toString":
		return newFunc(key, func(args []Value) (Value, *jsError) {
			return Str(re.String()), nil
		})
	}
	return Undefined{}
}

// jinjaCompatInstalled records whether the jinja compatibility layer has been
// installed, which patches lookups process wide as the original does.
var jinjaCompatInstalled bool
