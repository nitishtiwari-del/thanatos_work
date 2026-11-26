package glom

import "testing"

func TestPathAccessErrorMessages(t *testing.T) {
	cases := []struct {
		target, spec Value
		msg          string
	}{
		{dict(String("a"), List(Int(1))), String("a.b"),
			`could not access 'b', part 1 of Path('a', 'b'), got error: ` +
				`ValueError("invalid literal for int() with base 10: 'b'")`},
		{String("abc"), String("x"),
			`could not access 'x', part 0 of Path('x'), got error: ` +
				`AttributeError("'str' object has no attribute 'x'")`},
		{Int(5), String("x"),
			`could not access 'x', part 0 of Path('x'), got error: ` +
				`AttributeError("'int' object has no attribute 'x'")`},
		{dict(String("a"), Int(1)), String("a.b"),
			`could not access 'b', part 1 of Path('a', 'b'), got error: ` +
				`AttributeError("'int' object has no attribute 'b'")`},
		{List(Int(1)), String("5"),
			`could not access '5', part 0 of Path('5'), got error: IndexError('list index out of range')`},
		{Tuple(Int(9), Int(8)), String("fun"),
			`could not access 'fun', part 0 of Path('fun'), got error: ` +
				`ValueError("invalid literal for int() with base 10: 'fun'")`},
		{dict(), String("a"),
			`could not access 'a', part 0 of Path('a'), got error: KeyError('a')`},
	}
	for _, c := range cases {
		checkGlomErr(t, c.target, c.spec, "PathAccessError", c.msg)
	}

	// T-style access has its own messages
	checkGlomErr(t, List(Int(1)), tt(T.Item(String("a"))), "PathAccessError",
		`could not access 'a', part 0 of T['a'], got error: `+
			`TypeError('list indices must be integers or slices, not str')`)
	checkGlomErr(t, Int(1), tt(T.Item(Int(0))), "PathAccessError",
		`could not access 0, part 0 of T[0], got error: TypeError("'int' object is not subscriptable")`)
	checkGlomErr(t, String("ab"), tt(T.Item(Int(5))), "PathAccessError",
		`could not access 5, part 0 of T[5], got error: IndexError('string index out of range')`)
	checkGlomErr(t, dict(), tt(T.Item(String("x"))), "PathAccessError",
		`could not access 'x', part 0 of T['x'], got error: KeyError('x')`)
}

func TestTargetTypeAccess(t *testing.T) {
	// sequences accept negative indexes through string paths
	checkGlom(t, dict(String("items"), List(Int(0), Int(1), Int(2), Int(3))), String("items.1"), "1")
	checkGlom(t, dict(String("items"), Tuple(Int(9), Int(8), Int(7), Int(6))), String("items.-3"), "8")
	// dicts prefer item access, objects attribute access
	obj := NewObject("Rec", []string{"a"}, []Value{Int(2)})
	checkGlom(t, obj, String("a"), "2")
	checkGlom(t, dict(String("a"), Int(1)), String("a"), "1")
	// a str target uses attribute access
	checkGlom(t, String("Ab"), tt(tt(T.Attr("lower")).Call(nil, nil)), "'ab'")
	// slices
	checkGlom(t, List(Int(1), Int(2), Int(3)), tt(T.Item(Slice(Int(1), None(), None()))), "[2, 3]")
	checkGlom(t, String("abcd"), tt(T.Item(Slice(None(), Int(2), None()))), "'ab'")
	// dict methods
	d := dict(String("a"), Int(1))
	checkGlom(t, d, tt(tt(T.Attr("keys")).Call(nil, nil)), "dict_keys(['a'])")
	checkGlom(t, d, Tuple(tt(tt(T.Attr("items")).Call(nil, nil)), vv(Builtin("list"))),
		"[('a', 1)]")
	getCall := tt(tt(T.Attr("get")).Call([]Value{String("z"), Int(0)}, nil))
	checkGlom(t, d, getCall, "0")
	// int methods and properties
	checkGlom(t, Int(8), tt(tt(T.Attr("bit_length")).Call(nil, nil)), "4")
	checkGlom(t, Int(8), tt(T.Attr("numerator")), "8")
	checkGlom(t, Bool(true), tt(T.Attr("real")), "1")
	checkGlom(t, Float(2.0), tt(tt(T.Attr("is_integer")).Call(nil, nil)), "True")
	// __class__ and dunder access
	checkGlom(t, Int(1), tt(T.Dunder("class__")), "<class 'int'>")
	if _, err := T.Attr("__name__"); err == nil {
		t.Error("expected AttributeError for a dunder attribute")
	} else if !contains(err.(*Error).Message, `use T.__("name__")`) {
		t.Errorf("got %q", err.(*Error).Message)
	}
	checkGlom(t, Int(1), Pipe(String("__class__"), String("__name__"), vv(Builtin("str.upper"))), "'INT'")
}

func TestReprLimits(t *testing.T) {
	// an int of more than 4300 digits cannot be printed
	big := Int(10)
	for i := 0; i < 13; i++ {
		b, err := Glom(big, tt(T.Mul(big)), Options{})
		if err != nil {
			t.Fatal(err)
		}
		big = b
	}
	if _, err := Repr(big); err == nil {
		t.Error("expected ValueError for a huge int")
	} else if !contains(err.(*Error).Message, "Exceeds the limit (4300 digits)") {
		t.Errorf("got %q", err.(*Error).Message)
	}
}

func TestSkipExcOption(t *testing.T) {
	zde := vv(Builtin("ZeroDivisionError"))
	div := tt(T.TrueDiv(Int(0)))
	// skip_exc alone defaults to a None default
	res, err := Glom(Int(1), div, Options{SkipExc: vv(Builtin("glom.GlomError"))})
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "None")
	// a bad skip_exc is only reported when an error happens
	res, err = Glom(dict(String("a"), Int(1)), String("a"), Options{SkipExc: Int(5)})
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "1")
	_, err = Glom(dict(), String("a"), Options{SkipExc: Int(5)})
	if err == nil {
		t.Fatal("expected TypeError")
	}
	if err.(*Error).Class != "GlomError.wrap(TypeError)" {
		t.Errorf("got %s", err.(*Error).Class)
	}
	if err.(*Error).Message != "catching classes that do not inherit from BaseException is not allowed" {
		t.Errorf("got %q", err.(*Error).Message)
	}
	// Coalesce skip_exc: PathAccessError is a KeyError, so it is caught
	keyErr := vv(Builtin("KeyError"))
	co := vv(Coalesce([]Value{String("x"), String("a")}, CoalesceOptions{SkipExc: keyErr}))
	checkGlom(t, dict(String("a"), Int(3)), co, "3")
	checkRepr(t, co, "Coalesce('x', 'a', skip_exc=KeyError)")
	// but a ZeroDivisionError does not match the PathAccessError glom raises
	co2 := vv(Coalesce([]Value{div, String("a")}, CoalesceOptions{SkipExc: zde}))
	checkGlomErr(t, Int(1), co2, "PathAccessError",
		"could not access 0, part 0 of T / 0, got error: ZeroDivisionError('division by zero')")
}
