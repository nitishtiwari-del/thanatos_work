package jinja

// registerBuiltinTests installs the built-in tests the way defaults.py
// builds the TESTS mapping.
func registerBuiltinTests(e *Environment) {
	t := func(name string, impl func(c *Context, pos []Value, kw *Dict) (Value, *Error), sig *pySignature) {
		e.tests[name] = &builtinFunc{name: name, impl: impl, sig: sig}
	}
	t("odd", testOdd, sig("test_odd", required("value")))
	t("even", testEven, sig("test_even", required("value")))
	t("divisibleby", testDivisibleby, sig("test_divisibleby", required("value"), required("num")))
	t("defined", testDefined, sig("test_defined", required("value")))
	t("undefined", testUndefined, sig("test_undefined", required("value")))
	t("filter", testFilter, sigI("test_filter", "env", required("value")))
	t("test", testTest, sigI("test_test", "env", required("value")))
	t("none", testNone, sig("test_none", required("value")))
	t("boolean", testBoolean, sig("test_boolean", required("value")))
	t("false", testFalse, sig("test_false", required("value")))
	t("true", testTrue, sig("test_true", required("value")))
	t("integer", testInteger, sig("test_integer", required("value")))
	t("float", testFloatT, sig("test_float", required("value")))
	t("lower", testLowerT, sig("test_lower", required("value")))
	t("upper", testUpperT, sig("test_upper", required("value")))
	t("string", testStringT, sig("test_string", required("value")))
	t("mapping", testMapping, sig("test_mapping", required("value")))
	t("number", testNumber, sig("test_number", required("value")))
	t("sequence", testSequence, sig("test_sequence", required("value")))
	t("iterable", testIterable, sig("test_iterable", required("value")))
	t("callable", testCallable, cSig("callable", "onearg", required("value")))
	t("sameas", testSameas, sig("test_sameas", required("value"), required("other")))
	t("escaped", testEscaped, sig("test_escaped", required("value")))
	t("in", testIn, sig("test_in", required("value"), required("seq")))
	for _, name := range []string{"==", "eq", "equalto"} {
		t(name, testEq, cSig("eq", "exact", required("value"), required("other")))
	}
	for _, name := range []string{"!=", "ne"} {
		t(name, testNe, cSig("ne", "exact", required("value"), required("other")))
	}
	for _, name := range []string{">", "gt", "greaterthan"} {
		t(name, testGt, cSig("gt", "exact", required("value"), required("other")))
	}
	for _, name := range []string{">=", "ge"} {
		t(name, testGe, cSig("ge", "exact", required("value"), required("other")))
	}
	for _, name := range []string{"<", "lt", "lessthan"} {
		t(name, testLt, cSig("lt", "exact", required("value"), required("other")))
	}
	for _, name := range []string{"<=", "le"} {
		t(name, testLe, cSig("le", "exact", required("value"), required("other")))
	}
}

// cSig builds the signature of a C function that takes a fixed
// number of positional arguments; positional-only ones, so no keyword
// argument is ever accepted.
func cSig(name, style string, params ...paramSpec) *pySignature {
	return &pySignature{name: name, cStyle: style, params: params}
}

// sig builds a signature from its parameters.
func sig(name string, params ...paramSpec) *pySignature {
	return &pySignature{name: name, params: params}
}

func testOdd(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	m, err := modOp(pos[0], newInt(2))
	if err != nil {
		return nil, err
	}
	return cmpTest(m, "eq", newInt(1))
}

func testEven(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	m, err := modOp(pos[0], newInt(2))
	if err != nil {
		return nil, err
	}
	return cmpTest(m, "eq", newInt(0))
}

func testDivisibleby(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	num, _ := kw.Get(mkStr("num"))
	m, err := modOp(pos[0], num)
	if err != nil {
		return nil, err
	}
	return cmpTest(m, "eq", newInt(0))
}

// cmpTest compares two values with one of eq, ne, gt, ge, lt or le.
func cmpTest(a Value, op string, b Value) (Value, *Error) {
	switch op {
	case "eq":
		return boolT(eqValues(a, b)), nil
	case "ne":
		return boolT(!eqValues(a, b)), nil
	}
	cmp, ok, err := cmpValues(a, b)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, typeError("'%s' not supported between instances of '%s' and '%s'",
			opText(op), TypeName(a), TypeName(b))
	}
	return boolT(cmpResult(op, cmp)), nil
}

// opText renders an operator for TypeError messages.
func opText(op string) string {
	switch op {
	case "eq":
		return "=="
	case "ne":
		return "!="
	case "gt":
		return ">"
	case "gteq", "ge":
		return ">="
	case "lt":
		return "<"
	}
	return "<="
}

func testDefined(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return boolT(!isUndefined(pos[0])), nil
}

func testUndefined(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return boolT(isUndefined(pos[0])), nil
}

func testFilter(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	ok, err := nameInRegistry(pos[0], c.env.filters)
	if err != nil {
		return nil, err
	}
	return boolT(ok), nil
}

func testTest(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	ok, err := nameInRegistry(pos[0], c.env.tests)
	if err != nil {
		return nil, err
	}
	return boolT(ok), nil
}

// nameInRegistry mirrors `value in env.filters`, a dict membership test
// on a mapping keyed by names.
func nameInRegistry(v Value, reg map[string]callable) (bool, *Error) {
	switch x := v.(type) {
	case strT:
		_, ok := reg[x.s]
		return ok, nil
	case noneT, boolT, intT, floatT, *undefinedT:
		return false, nil
	case tupleT:
		return false, nil
	}
	return false, typeError("unhashable type: '%s'", TypeName(v))
}

func testNone(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	_, ok := pos[0].(noneT)
	return boolT(ok), nil
}

func testBoolean(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	_, ok := pos[0].(boolT)
	return boolT(ok), nil
}

func testFalse(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	b, ok := pos[0].(boolT)
	return boolT(ok && !bool(b)), nil
}

func testTrue(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	b, ok := pos[0].(boolT)
	return boolT(ok && bool(b)), nil
}

func testInteger(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	_, isInt := pos[0].(intT)
	return boolT(isInt), nil
}

func testFloatT(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	_, ok := pos[0].(floatT)
	return boolT(ok), nil
}

func testLowerT(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := strOfTest(pos[0])
	if err != nil {
		return nil, err
	}
	return boolT(strIsLower(s)), nil
}

func testUpperT(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := strOfTest(pos[0])
	if err != nil {
		return nil, err
	}
	return boolT(strIsUpper(s)), nil
}

// strOfTest applies str() the way the lower and upper tests do.
func strOfTest(v Value) (string, *Error) {
	s, err := strOfErr(v)
	if err != nil {
		return "", err
	}
	return s, nil
}

func testStringT(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	_, ok := pos[0].(strT)
	return boolT(ok), nil
}

func testMapping(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	_, ok := pos[0].(*Dict)
	return boolT(ok), nil
}

func testNumber(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return boolT(isNumber(pos[0])), nil
}

func testSequence(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	switch pos[0].(type) {
	case *listT, tupleT, strT, *Dict, rangeT, viewT:
		return boolT(true), nil
	case *undefinedT:
		// Undefined defines __len__ (0) and __getitem__, so it passes
		// the sequence test; only the strict undefined fails there.
		if pos[0].(*undefinedT).cls == "StrictUndefined" {
			return boolT(false), nil
		}
		return boolT(true), nil
	}
	_, err := lengthOf(pos[0])
	if err != nil {
		return boolT(false), nil
	}
	if !hasGetItem(pos[0]) {
		return boolT(false), nil
	}
	return boolT(true), nil
}

func hasGetItem(v Value) bool {
	switch v.(type) {
	case *listT, tupleT, strT, *Dict, rangeT, viewT:
		return true
	}
	return false
}

func testIterable(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	_, err := iterOf(pos[0])
	if err != nil {
		// The test only swallows TypeError; every other error, such
		// as the undefined error of a strict undefined, propagates.
		if err.Class == "TypeError" {
			return boolT(false), nil
		}
		return nil, err
	}
	return boolT(true), nil
}

func testCallable(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return boolT(isCallableValue(pos[0])), nil
}

func testSameas(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	other, _ := kw.Get(mkStr("other"))
	return boolT(sameIdentity(pos[0], other)), nil
}

func testEscaped(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return boolT(hasHTML(pos[0])), nil
}

func testIn(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	seq, _ := kw.Get(mkStr("seq"))
	ok, err := pyContains(pos[0], seq)
	if err != nil {
		return nil, err
	}
	return boolT(ok), nil
}

func testEq(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	other, _ := kw.Get(mkStr("other"))
	return boolT(eqValues(pos[0], other)), nil
}

func testNe(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	other, _ := kw.Get(mkStr("other"))
	return boolT(!eqValues(pos[0], other)), nil
}

func testGt(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	other, _ := kw.Get(mkStr("other"))
	return cmpTest(pos[0], "gt", other)
}

func testGe(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	other, _ := kw.Get(mkStr("other"))
	return cmpTest(pos[0], "gteq", other)
}

func testLt(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	other, _ := kw.Get(mkStr("other"))
	return cmpTest(pos[0], "lt", other)
}

func testLe(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	other, _ := kw.Get(mkStr("other"))
	return cmpTest(pos[0], "lteq", other)
}

// isCallableValue mirrors Python callable().
func isCallableValue(v Value) bool {
	switch v.(type) {
	case *macroT, *pyFuncT, *classT, *blockRefT, *loopT, *joinerT, *boundMethodT,
		*sandboxFormatT:
		return true
	}
	if _, ok := v.(callable); ok {
		return true
	}
	return false
}

// sameIdentity mirrors the is operator.
func sameIdentity(a, b Value) bool {
	if a == nil || b == nil {
		return a == b
	}
	switch x := a.(type) {
	case noneT, boolT:
		return eqValues(a, b)
	case intT:
		if y, ok := b.(intT); ok {
			return x.n == y.n
		}
		return false
	case floatT:
		if y, ok := b.(floatT); ok {
			return x == y
		}
		return false
	case strT:
		if y, ok := b.(strT); ok {
			return x.s == y.s && x.esc == y.esc
		}
		return false
	}
	return a == b
}
