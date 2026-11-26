package nunjucks

// builtinTests returns every test of the original, including the aliases.
func builtinTests() []filterEntry {
	entries := []filterEntry{
		{"callable", testCallable},
		{"defined", testDefined},
		{"undefined", testUndefined},
		{"divisibleby", testDivisibleby},
		{"escaped", testEscaped},
		{"equalto", testEqualto},
		{"eq", testEqualto},
		{"sameas", testEqualto},
		{"even", testEven},
		{"falsy", testFalsy},
		{"ge", testGe},
		{"greaterthan", testGreaterthan},
		{"gt", testGreaterthan},
		{"le", testLe},
		{"lessthan", testLessthan},
		{"lt", testLessthan},
		{"lower", testLower},
		{"ne", testNe},
		{"null", testNull},
		{"number", testNumber},
		{"odd", testOdd},
		{"string", testString},
		{"truthy", testTruthy},
		{"upper", testUpper},
		{"iterable", testIterable},
		{"mapping", testMapping},
	}
	return entries
}

// testArgs returns the first and second arguments of a test.
func testArgs(args []Value) (Value, Value) {
	var first Value = Undefined{}
	if len(args) > 0 {
		first = args[0]
	}
	var second Value = Undefined{}
	if len(args) > 1 {
		second = args[1]
	}
	return first, second
}

// testCallable reports whether a value is callable.
func testCallable(ctx *Context, args []Value) (Value, *jsError) {
	_, isFn := testArgs(args)
	_ = isFn
	first, _ := testArgs(args)
	_, ok := first.(*Func)
	return Bool(ok), nil
}

// testDefined reports whether a value is not undefined.
func testDefined(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	return Bool(!isUndefined(first)), nil
}

// testUndefined reports whether a value is undefined.
func testUndefined(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	return Bool(isUndefined(first)), nil
}

// testDivisibleby reports whether one value is divisible by another.
func testDivisibleby(ctx *Context, args []Value) (Value, *jsError) {
	first, second := testArgs(args)
	a, _ := toNumber(first)
	b, _ := toNumber(second)
	return Bool(jsMod(a, b) == 0), nil
}

// testEscaped reports whether a value is a SafeString.
func testEscaped(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	return Bool(isSafeString(first)), nil
}

// testEqualto reports whether two values are strictly equal.
func testEqualto(ctx *Context, args []Value) (Value, *jsError) {
	first, second := testArgs(args)
	return Bool(strictEqual(first, second)), nil
}

// testEven reports whether a value is even.
func testEven(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	n, _ := toNumber(first)
	return Bool(jsMod(n, 2) == 0), nil
}

// testFalsy reports whether a value is falsy.
func testFalsy(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	return Bool(!truthy(first)), nil
}

// testGe reports whether one value is greater than or equal to another.
func testGe(ctx *Context, args []Value) (Value, *jsError) {
	first, second := testArgs(args)
	res, err := compareValues(first, second, ">=")
	if err != nil {
		return nil, err
	}
	return Bool(res), nil
}

// testGreaterthan reports whether one value is greater than another.
func testGreaterthan(ctx *Context, args []Value) (Value, *jsError) {
	first, second := testArgs(args)
	res, err := compareValues(first, second, ">")
	if err != nil {
		return nil, err
	}
	return Bool(res), nil
}

// testLe reports whether one value is less than or equal to another.
func testLe(ctx *Context, args []Value) (Value, *jsError) {
	first, second := testArgs(args)
	res, err := compareValues(first, second, "<=")
	if err != nil {
		return nil, err
	}
	return Bool(res), nil
}

// testLessthan reports whether one value is less than another.
func testLessthan(ctx *Context, args []Value) (Value, *jsError) {
	first, second := testArgs(args)
	res, err := compareValues(first, second, "<")
	if err != nil {
		return nil, err
	}
	return Bool(res), nil
}

// testLower reports whether a string is already lowercased.
func testLower(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	return Bool(toString(first) == toLowerJS(toString(first))), nil
}

// testNe reports whether two values are not strictly equal.
func testNe(ctx *Context, args []Value) (Value, *jsError) {
	first, second := testArgs(args)
	return Bool(!strictEqual(first, second)), nil
}

// testNull reports whether a value is null.
func testNull(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	return Bool(isNull(first)), nil
}

// testNumber reports whether a value is a number.
func testNumber(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	_, ok := first.(Num)
	return Bool(ok), nil
}

// testOdd reports whether a value is odd.
func testOdd(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	n, _ := toNumber(first)
	return Bool(jsMod(n, 2) == 1), nil
}

// testString reports whether a value is a primitive string.
func testString(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	_, ok := first.(Str)
	return Bool(ok), nil
}

// testTruthy reports whether a value is truthy.
func testTruthy(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	return Bool(truthy(first)), nil
}

// testUpper reports whether a string is already uppercased.
func testUpper(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	return Bool(toString(first) == toUpperJS(toString(first))), nil
}

// testIterable reports whether a value can be iterated, which for the values
// templates can build means arrays and strings.
func testIterable(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	switch first.(type) {
	case *Arr, Str:
		return Bool(true), nil
	}
	return Bool(false), nil
}

// testMapping reports whether a value is an object hash, which excludes
// arrays and SafeStrings.
func testMapping(ctx *Context, args []Value) (Value, *jsError) {
	first, _ := testArgs(args)
	switch first.(type) {
	case Null, Undefined:
		return Bool(false), nil
	case *Obj:
		return Bool(true), nil
	}
	return Bool(false), nil
}
