package jinja

import "math/big"

func installTests(e *Environment) {
	t := e.tests

	oneArg := func(fname string, fn func(fc *fctx, v Value) (Value, error)) filterFunc {
		return func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
			b, err := params{fname: fname, names: []string{"value"}, required: 1}.bind(args, kwargs)
			if err != nil {
				return nil, err
			}
			return fn(fc, b.get(0))
		}
	}
	twoArg := func(fname, second string, inject int, fn func(fc *fctx, a, b Value) (Value, error)) filterFunc {
		return func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
			b, err := params{fname: fname, inject: inject, names: []string{"value", second}, required: 2}.bind(args, kwargs)
			if err != nil {
				return nil, err
			}
			return fn(fc, b.get(0), b.get(1))
		}
	}

	t["odd"] = oneArg("test_odd", func(fc *fctx, v Value) (Value, error) {
		m, err := binMod(v, intOf(2))
		if err != nil {
			return nil, err
		}
		return compareOp("eq", m, intOf(1))
	})
	t["even"] = oneArg("test_even", func(fc *fctx, v Value) (Value, error) {
		m, err := binMod(v, intOf(2))
		if err != nil {
			return nil, err
		}
		return compareOp("eq", m, intOf(0))
	})
	t["divisibleby"] = twoArg("test_divisibleby", "num", 0, func(fc *fctx, a, b Value) (Value, error) {
		m, err := binMod(a, b)
		if err != nil {
			return nil, err
		}
		return compareOp("eq", m, intOf(0))
	})
	t["defined"] = oneArg("test_defined", func(fc *fctx, v Value) (Value, error) {
		_, isU := v.(*undefinedVal)
		return Bool(!isU), nil
	})
	t["undefined"] = oneArg("test_undefined", func(fc *fctx, v Value) (Value, error) {
		_, isU := v.(*undefinedVal)
		return Bool(isU), nil
	})
	t["filter"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "test_filter", inject: 1, names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		name, ok := asString(b.get(0))
		if !ok {
			if _, err := hashKey(b.get(0)); err != nil {
				return nil, err
			}
			return Bool(false), nil
		}
		_, exists := fc.env.filters[name]
		return Bool(exists), nil
	}
	t["test"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "test_test", inject: 1, names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		name, ok := asString(b.get(0))
		if !ok {
			if _, err := hashKey(b.get(0)); err != nil {
				return nil, err
			}
			return Bool(false), nil
		}
		_, exists := fc.env.tests[name]
		return Bool(exists), nil
	}
	t["none"] = oneArg("test_none", func(fc *fctx, v Value) (Value, error) {
		_, isNone := v.(noneVal)
		return Bool(isNone), nil
	})
	t["boolean"] = oneArg("test_boolean", func(fc *fctx, v Value) (Value, error) {
		_, isBool := v.(boolVal)
		return Bool(isBool), nil
	})
	t["false"] = oneArg("test_false", func(fc *fctx, v Value) (Value, error) {
		b, isBool := v.(boolVal)
		return Bool(isBool && !bool(b)), nil
	})
	t["true"] = oneArg("test_true", func(fc *fctx, v Value) (Value, error) {
		b, isBool := v.(boolVal)
		return Bool(isBool && bool(b)), nil
	})
	t["integer"] = oneArg("test_integer", func(fc *fctx, v Value) (Value, error) {
		_, isInt := v.(intVal)
		return Bool(isInt), nil
	})
	t["float"] = oneArg("test_float", func(fc *fctx, v Value) (Value, error) {
		_, isFloat := v.(floatVal)
		return Bool(isFloat), nil
	})
	t["lower"] = oneArg("test_lower", func(fc *fctx, v Value) (Value, error) {
		s, err := ToString(v)
		if err != nil {
			return nil, err
		}
		return Bool(strPredicate("islower", s)), nil
	})
	t["upper"] = oneArg("test_upper", func(fc *fctx, v Value) (Value, error) {
		s, err := ToString(v)
		if err != nil {
			return nil, err
		}
		return Bool(strPredicate("isupper", s)), nil
	})
	t["string"] = oneArg("test_string", func(fc *fctx, v Value) (Value, error) {
		return Bool(isString(v)), nil
	})
	t["mapping"] = oneArg("test_mapping", func(fc *fctx, v Value) (Value, error) {
		_, isDict := v.(*Dict)
		return Bool(isDict), nil
	})
	t["number"] = oneArg("test_number", func(fc *fctx, v Value) (Value, error) {
		return Bool(isNumber(v)), nil
	})
	t["sequence"] = oneArg("test_sequence", func(fc *fctx, v Value) (Value, error) {
		switch tv := v.(type) {
		case strVal, *listVal, *tupleVal, *Dict, *rangeVal:
			return Bool(true), nil
		case *undefinedVal:
			if tv.strict {
				return Bool(false), nil
			}
			return Bool(true), nil
		}
		return Bool(false), nil
	})
	t["iterable"] = oneArg("test_iterable", func(fc *fctx, v Value) (Value, error) {
		if _, isU := v.(*undefinedVal); isU {
			return Bool(true), nil
		}
		return Bool(isIterable(v)), nil
	})
	t["callable"] = oneArg("callable", func(fc *fctx, v Value) (Value, error) {
		switch v.(type) {
		case *funcVal, *typeVal, *boundMethod, *macroVal, *joinerVal, *loopVal,
			*blockRefVal, *undefinedVal:
			return Bool(true), nil
		}
		return Bool(false), nil
	})
	t["sameas"] = twoArg("test_sameas", "other", 0, func(fc *fctx, a, b Value) (Value, error) {
		return Bool(sameAs(a, b)), nil
	})
	t["escaped"] = oneArg("test_escaped", func(fc *fctx, v Value) (Value, error) {
		if isMarkup(v) {
			return Bool(true), nil
		}
		switch tv := v.(type) {
		case *moduleVal:
			return Bool(true), nil
		case *undefinedVal:
			return Bool(tv.kind == ChainableUndefined), nil
		}
		return Bool(false), nil
	})
	t["in"] = twoArg("test_in", "seq", 0, func(fc *fctx, a, b Value) (Value, error) {
		return compareOp("in", a, b)
	})
	cmpTest := func(name, op string) filterFunc {
		return func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
			if kwargs.Len() > 0 {
				return nil, typeErrorf("%s() takes no keyword arguments", name)
			}
			if len(args) != 2 {
				return nil, typeErrorf("%s expected 2 arguments, got %d", name, len(args))
			}
			return compareOp(op, args[0], args[1])
		}
	}
	t["=="] = cmpTest("eq", "eq")
	t["eq"] = cmpTest("eq", "eq")
	t["equalto"] = cmpTest("eq", "eq")
	t["!="] = cmpTest("ne", "ne")
	t["ne"] = cmpTest("ne", "ne")
	t[">"] = cmpTest("gt", "gt")
	t["gt"] = cmpTest("gt", "gt")
	t["greaterthan"] = cmpTest("gt", "gt")
	t["ge"] = cmpTest("ge", "gteq")
	t[">="] = cmpTest("ge", "gteq")
	t["<"] = cmpTest("lt", "lt")
	t["lt"] = cmpTest("lt", "lt")
	t["lessthan"] = cmpTest("lt", "lt")
	t["<="] = cmpTest("le", "lteq")
	t["le"] = cmpTest("le", "lteq")
}

// sameAs approximates Python's “is“ for the values a template sees.
func sameAs(a, b Value) bool {
	switch at := a.(type) {
	case noneVal:
		_, ok := b.(noneVal)
		return ok
	case boolVal:
		bt, ok := b.(boolVal)
		return ok && at == bt
	case intVal:
		bt, ok := b.(intVal)
		if !ok {
			return false
		}
		// CPython caches small integers, so equal small ints are identical.
		if at.i.Cmp(big.NewInt(-5)) >= 0 && at.i.Cmp(big.NewInt(256)) <= 0 {
			return at.i.Cmp(bt.i) == 0
		}
		return a == b
	case strVal:
		bt, ok := b.(strVal)
		return ok && at.html == bt.html && at.s == bt.s
	}
	return a == b
}
