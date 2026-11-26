package glom

import "testing"

// tt unwraps a T-expression constructor; building one must not fail.
func tt(e *TExpr, err error) *TExpr {
	if err != nil {
		panic(err)
	}
	return e
}

// vv unwraps a spec constructor; building one must not fail.
func vv(v Value, err error) Value {
	if err != nil {
		panic(err)
	}
	return v
}

// pp unwraps a Path constructor; building one must not fail.
func pp(p *Path, err error) *Path {
	if err != nil {
		panic(err)
	}
	return p
}

func checkRepr(t *testing.T, v Value, want string) {
	t.Helper()
	got, err := Repr(v)
	if err != nil {
		t.Fatalf("repr raised %v", err)
	}
	if got != want {
		t.Errorf("repr = %s, want %s", got, want)
	}
}

func TestTAndPathReprs(t *testing.T) {
	ta := tt(tt(tt(tt(T.Item(String("a"))).Attr("b")).Attr("c")).Call(nil, nil))
	checkRepr(t, ta, "T['a'].b.c()")
	_ = ta
	sl := tt(T.Item(Slice(Int(1), None(), None())))
	checkRepr(t, sl, "T[1:]")
	multi := tt(T.Item(Tuple(
		Slice(None(), None(), Int(3)),
		Slice(Int(1), None(), None()),
		Slice(Int(1), Int(2), None()),
		Slice(None(), Int(2), Int(3)))))
	checkRepr(t, multi, "T[::3, 1:, 1:2, :2:3]")

	p := pp(NewPath(String("a"), Int(1), String("b.b"), Float(-1.0)))
	checkRepr(t, p, "Path('a', 1, 'b.b', -1.0)")

	tab := tt(tt(T.Item(String("a"))).Attr("b"))
	tde := tt(tt(T.Item(String("d"))).Attr("e"))
	p2 := pp(NewPath(tab, String("c"), tde))
	checkRepr(t, p2, "Path(T['a'].b, 'c', T['d'].e)")
	checkRepr(t, p2.pathT, "Path(T['a'].b, 'c', T['d'].e)")

	p3 := pp(NewPath(tab, tt(tt(T.Attr("c")).Call(nil, nil))))
	checkRepr(t, p3, "T['a'].b.c()")

	p4 := pp(NewPath(pp(NewPath(pp(NewPath(String("a")))))))
	checkRepr(t, p4, "Path('a')")

	lenFn := vv(Builtin("len"))
	checkRepr(t, tt(T.Item(lenFn)), "T[len]")
	sumFn := vv(Builtin("sum"))
	checkRepr(t, tt(tt(T.Attr("func")).Call([]Value{lenFn, sumFn}, nil)), "T.func(len, sum)")

	stars := tt(tt(T.Star()).StarStar())
	checkRepr(t, stars, "T.__star__().__starstar__()")
	checkRepr(t, pp(NewPath(String("a"), stars)), "Path('a', T.__star__().__starstar__())")
}

func TestTArithmeticReprs(t *testing.T) {
	checkRepr(t, tt(T.Add(T)), "T + T")
	inner := tt(tt(tt(T.TrueDiv(Int(2))).Mul(tt(T.Sub(Int(5))))).Mod(Int(4)))
	checkRepr(t, tt(T.Add(inner)), "T + (T / 2 * (T - 5) % 4)")
	left := tt(T.And(Int(7)))
	right := tt(T.Xor(Int(6)))
	checkRepr(t, tt(left.Or(right)), "T & 7 | (T ^ 6)")
	checkRepr(t, tt(tt(T.Invert()).Neg()), "-(~T)")
}

func TestTArithmetic(t *testing.T) {
	two := Int(2)
	checkGlom(t, two, tt(T.Add(T)), "4")
	checkGlom(t, two, tt(T.Mul(T)), "4")
	checkGlom(t, two, tt(T.Pow(T)), "4")
	checkGlom(t, two, tt(T.TrueDiv(Int(1))), "2.0")
	checkGlom(t, two, tt(T.Mod(Int(1))), "0")
	checkGlom(t, two, tt(T.Sub(Int(1))), "1")
	checkGlom(t, two, tt(T.And(T)), "2")
	checkGlom(t, two, tt(T.Or(Int(1))), "3")
	checkGlom(t, two, tt(T.Xor(T)), "0")
	checkGlom(t, two, tt(T.Invert()), "-3")
	checkGlom(t, two, tt(T.Neg()), "-2")
	// FloorDiv records an operation glom never evaluates
	checkGlom(t, two, tt(T.FloorDiv(Int(2))), "2")

	checkGlomErr(t, Int(0), tt(T.TrueDiv(Int(0))), "PathAccessError",
		"could not access 0, part 0 of T / 0, got error: ZeroDivisionError('division by zero')")
	checkGlomErr(t, None(), tt(T.TrueDiv(Int(2))), "PathAccessError",
		"could not access 2, part 0 of T / 2, got error: "+
			`TypeError("unsupported operand type(s) for /: 'NoneType' and 'int'")`)
}

func TestPathMethods(t *testing.T) {
	if n := pp(NewPath()).Len(); n != 0 {
		t.Errorf("len(Path()) = %d", n)
	}
	if n := pp(NewPath(String("a"), String("b"), String("c"))).Len(); n != 3 {
		t.Errorf("len = %d", n)
	}
	if n := PathFromText("1.2.3.4").Len(); n != 4 {
		t.Errorf("len = %d", n)
	}
	tabc := tt(tt(tt(T.Attr("a")).Attr("b")).Attr("c"))
	path := pp(NewPath(tabc))
	if n := path.Len(); n != 3 {
		t.Errorf("len = %d", n)
	}
	first := pp(path.Index(0))
	checkRepr(t, first, "T.a")
	last := pp(path.Index(-1))
	checkRepr(t, last, "T.c")
	if _, err := path.Index(3); err == nil {
		t.Error("expected IndexError")
	} else if err.(*Error).Message != "Path index 3 out of range for Path of length 3" {
		t.Errorf("got %q", err.(*Error).Message)
	}
	if _, err := path.Index(-14); err == nil {
		t.Error("expected IndexError")
	} else if err.(*Error).Message != "Path index -14 out of range for Path of length 3" {
		t.Errorf("got %q", err.(*Error).Message)
	}

	// slices
	tab := tt(tt(T.Attr("a")).Attr("b"))
	tcall := tt(T.Call(nil, []KW{{Name: "test", Value: String("yes")}}))
	p := pp(NewPath(tab, Int(1), Int(2), tcall))
	checkRepr(t, pp(p.Slice(Int(3), None(), None())), "Path(2, T(test='yes'))")
	checkRepr(t, pp(p.Slice(Int(1), Int(3), None())), "Path(T.b, 1)")
	checkRepr(t, pp(p.Slice(None(), Int(3), None())), "Path(T.a.b, 1)")
	checkRepr(t, pp(p.Slice(Int(2), Int(1), None())), "Path()")
	checkRepr(t, pp(p.Slice(Int(-1), None(), None())), "T(test='yes')")
	checkRepr(t, pp(p.Slice(None(), Int(-2), None())), "Path(T.a.b, 1)")
	checkRepr(t, pp(p.Slice(Int(-3), Int(-1), None())), "Path(1, 2)")
	checkRepr(t, pp(p.Slice(Int(-1), Int(-3), None())), "Path()")
	checkRepr(t, pp(p.Slice(Int(1), None(), Int(2))), "Path(T.b, 2)")

	// values and items
	checkRepr(t, p.Values(), "('a', 'b', 1, 2, ((), {'test': 'yes'}))")
	p2 := pp(NewPath(tt(T.Attr("a")), Int(1), Int(2), tcall))
	checkRepr(t, p2.Items(), "(('.', 'a'), ('P', 1), ('P', 2), ('(', ((), {'test': 'yes'})))")
	checkRepr(t, pp(NewPath()).Values(), "()")
	checkRepr(t, pp(NewPath()).Items(), "()")

	// startswith
	ref := tt(tt(tt(T.Attr("a")).Attr("b")).Item(Int(1)))
	for _, other := range []Value{T, tab, ref} {
		ok, err := pp(NewPath(ref)).StartsWith(other)
		if err != nil || !ok {
			t.Errorf("startswith failed: %v %v", ok, err)
		}
	}
	ok, err := pp(NewPath(ref)).StartsWith(tt(ref.Attr("c")))
	if err != nil || ok {
		t.Errorf("startswith = %v, %v", ok, err)
	}
	if _, err := PathFromText("a.b.c").StartsWith(None()); err == nil {
		t.Error("expected TypeError")
	}
}

func TestStarPaths(t *testing.T) {
	val := dict(String("a"), List(Int(1), Int(2), Int(3)))
	checkGlom(t, val, String("a.*"), "[1, 2, 3]")
	inner := List(dict(String("b"), Int(1)), dict(String("b"), Int(2)))
	val2 := dict(String("a"), inner)
	checkGlom(t, val2, String("a.*.b"), "[1, 2]")
	star := tt(tt(T.Item(String("a"))).Star())
	checkGlom(t, val2, tt(star.Item(String("b"))), "[1, 2]")
	checkGlom(t, val2, pp(NewPath(String("a"), tt(T.Star()), String("b"))), "[1, 2]")
	checkGlom(t, val2, pp(NewPath(String("a"), tt(T.Star()), tt(T.Attr("b")))), "[]")

	nested := List(List(List(Int(1))))
	checkGlom(t, nested, String("**"), "[[[[1]]], [[1]], [1], 1]")
	deep := dict(
		String("a"), List(dict(String("b"), List(
			dict(String("c"), Int(1)), dict(String("c"), Int(2)),
			dict(String("d"), dict(String("c"), Int(3)))))),
		String("c"), Int(4))
	checkGlom(t, deep, String("**.c"), "[4, 1, 2, 3]")
	checkGlom(t, deep, String("a.**.c"), "[1, 2, 3]")
	checkGlom(t, deep, String("a.*.b.*.c"), "[[1, 2]]")

	obj := NewObject("A", []string{"a", "b"}, []Value{Int(1), dict(String("c"), Int(2))})
	checkGlom(t, obj, String("*"), "[1, {'c': 2}]")
	checkGlom(t, obj, String("**"), "[A(a=1, b={'c': 2}), 1, {'c': 2}, 2]")

	// star broadcast
	bc := tt(PathFromText("a.*").pathT.Add(Int(1)))
	checkGlom(t, val, bc, "[2, 3, 4]")
}

func TestScopeAndVars(t *testing.T) {
	// S magic
	res, err := Glom(None(), tt(S.Attr("test")), Options{Scope: dict(String("test"), String("value"))})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	checkRepr(t, res, "'value'")
	checkGlomErr(t, Int(1), tt(S.Attr("a")), "PathAccessError",
		"could not access 'a', part 0 of T.a, got error: KeyError('a')")

	// A assignment
	spec := Tuple(tt(A.Attr("x")), dict(String("v"), tt(S.Attr("x"))))
	checkGlom(t, Int(5), spec, "{'v': 5}")

	// S(var=spec)
	sCall := tt(S.Call(nil, []KW{{Name: "v", Value: tt(T.Item(String("a")))}}))
	checkGlom(t, dict(String("a"), Int(7)), Tuple(sCall, dict(String("out"), tt(S.Attr("v")))),
		"{'out': 7}")

	// Vars
	vars := vv(Vars(nil, []KW{{Name: "n", Value: Int(0)}}))
	checkRepr(t, vars, "Vars(n=0)")

	// A() is forbidden
	if _, err := A.Call(nil, nil); err == nil {
		t.Error("expected BadSpec from A()")
	}
	checkGlomErr(t, Int(1), A, "BadSpec", "cannot assign without destination")
}

func TestDictListTupleSpecs(t *testing.T) {
	target := dict(String("a"), dict(String("b"), String("c")), String("d"), String("e"))
	checkGlom(t, target, dict(String("x"), String("a.b"), String("y"), String("d")),
		"{'x': 'c', 'y': 'e'}")
	checkGlom(t, dict(String("a"), String("A")), dict(tt(T.Item(String("a"))), String("a")),
		"{'A': 'A'}")
	checkGlom(t, List(Int(1), Int(2)), Tuple(List(T), vv(Builtin("len"))), "2")
	checkGlom(t, Int(1), Val(String("x")), "'x'")
	checkGlom(t, Int(1), Pipe(Val(List(Int(3), Int(1))), vv(Builtin("sorted"))), "[1, 3]")
	checkGlomErr(t, Int(1), List(), "GlomError.wrap(IndexError)", "list index out of range")
	checkGlomErr(t, String("kurt"), List(T), "UnregisteredTarget",
		"target type 'str' not registered for 'iterate', expected one of registered types:"+
			" (OrderedDict, _AbstractIterable, dict, list, tuple)")
	s, _ := NewSet(Int(1))
	checkGlomErr(t, Int(1), s, "GlomError.wrap(TypeError)",
		"expected spec to be dict, list, tuple, callable, string, or other Spec-like type, not: {1}")
}

func TestCoalesce(t *testing.T) {
	target := dict(String("c"), String("d"))
	co := vv(Coalesce([]Value{String("a"), String("b"), String("c")}, CoalesceOptions{}))
	checkGlom(t, target, co, "'d'")
	checkRepr(t, co, "Coalesce('a', 'b', 'c')")

	co2 := vv(Coalesce([]Value{String("a"), String("b")}, CoalesceOptions{Default: String("z")}))
	checkGlom(t, dict(), co2, "'z'")
	checkRepr(t, co2, "Coalesce('a', 'b', default='z')")

	co3 := vv(Coalesce([]Value{String("a"), String("b")}, CoalesceOptions{}))
	checkGlomErr(t, dict(), co3, "CoalesceError",
		"no valid values found. Tried ('a', 'b') and got (PathAccessError, PathAccessError) (at path [])")

	// skip
	co4 := vv(Coalesce([]Value{String("a"), String("b")}, CoalesceOptions{Skip: Int(0)}))
	checkGlom(t, dict(String("a"), Int(0), String("b"), Int(2)), co4, "2")

	// default option on glom()
	res, err := Glom(dict(), String("a.b"), Options{Default: String("nada")})
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	checkRepr(t, res, "'nada'")
}

func TestGlommer(t *testing.T) {
	g := NewGlommer(true)
	res, err := g.Glom(dict(String("a"), Int(1)), String("a"), Options{})
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	checkRepr(t, res, "1")

	bare := NewGlommer(false)
	_, err = bare.Glom(dict(String("a"), Int(1)), String("a"), Options{})
	if err == nil {
		t.Fatal("expected UnregisteredTarget")
	}
	e := err.(*Error)
	want := "glom() called without registering any types for operation 'get'." +
		" see glom.register() or Glommer's constructor for details."
	if e.Class != "UnregisteredTarget" || e.Message != want {
		t.Errorf("got %s: %s", e.Class, e.Message)
	}
}

func TestCallAndInvoke(t *testing.T) {
	lenFn := vv(Builtin("len"))
	call := vv(Call(lenFn, Tuple(T), nil))
	checkGlom(t, List(Int(1), Int(2)), call, "2")
	checkRepr(t, call, "Call(len, args=(T,), kwargs={})")

	inv := vv(func() (Value, error) { i, e := NewInvoke(lenFn); return i, e }())
	iv := inv.(*Invoke).Specs([]Value{T}, nil)
	checkGlom(t, List(Int(1)), iv, "1")
	checkRepr(t, iv, "Invoke(len).specs(T)")

	sortedFn := vv(Builtin("sorted"))
	i2, err := NewInvoke(sortedFn)
	if err != nil {
		t.Fatal(err)
	}
	spec := i2.Specs([]Value{T}, nil).Constants(nil, []KW{{Name: "reverse", Value: Bool(true)}})
	checkGlom(t, List(Int(1), Int(3), Int(2)), spec, "[3, 2, 1]")
	checkRepr(t, spec, "Invoke(sorted).specs(T).constants(reverse=True)")

	// a callable that fails reports CPython's message
	checkGlomErr(t, Int(1), lenFn, "GlomError.wrap(TypeError)", "object of type 'int' has no len()")
}

func TestBBRepr(t *testing.T) {
	cases := []struct {
		v    Value
		want string
	}{
		{String("a"), "'a'"},
		{Int(5), "5"},
		{vv(Builtin("len")), "len"},
		{vv(Builtin("int")), "int"},
		{vv(Builtin("KeyError")), "KeyError"},
		{vv(Builtin("operator.add")), "<built-in function add>"},
		{vv(Builtin("str.upper")), "<method 'upper' of 'str' objects>"},
		{vv(Builtin("glom.PathAccessError")), "<class 'glom.core.PathAccessError'>"},
		{dict(String("b"), Int(1), String("a"), Int(2)), "{'a': 2, 'b': 1}"},
		{List(Int(2), Int(1)), "[2, 1]"},
		{T, "T"},
	}
	for _, c := range cases {
		got, err := BBRepr(c.v)
		if err != nil {
			t.Fatalf("bbrepr raised %v", err)
		}
		if got != c.want {
			t.Errorf("bbrepr = %s, want %s", got, c.want)
		}
	}
}

func TestMatchBasics(t *testing.T) {
	intType := vv(Builtin("int"))
	strType := vv(Builtin("str"))
	m := NewMatch(intType, nil)
	ok, err := m.Matches(Float(-1))
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("Match(int).matches(-1.0) should be False")
	}
	res, err := m.Verify(Int(3))
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "3")
	_, err = NewMatch(strType, nil).Verify(Int(1))
	if err == nil {
		t.Fatal("expected TypeMatchError")
	}
	if err.(*Error).Class != "TypeMatchError" || err.(*Error).Message != "expected type str, not int" {
		t.Errorf("got %s: %s", err.(*Error).Class, err.(*Error).Message)
	}
	checkRepr(t, NewMatch(intType, nil), "Match(int)")

	// dict pattern
	spec := NewMatch(dict(String("id"), intType), nil)
	target := dict(String("id"), Int(1))
	res, err = spec.Verify(target)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "{'id': 1}")
	_, err = spec.Verify(dict(Int(123), String("a")))
	if err == nil || err.(*Error).Message != "key 123 didn't match any of ['id']" {
		t.Errorf("got %v", err)
	}
}

func TestMExpressions(t *testing.T) {
	gt0 := vv(MCompare(M, ">", Int(0)))
	checkGlom(t, Int(1), gt0, "1")
	checkRepr(t, gt0, "M > 0")
	eq := vv(MCompare(M, "==", Int(0)))
	checkGlom(t, Int(0), eq, "0")
	checkGlomErr(t, Int(1), eq, "MatchError", "1 == 0")

	// M | Val(None)
	or := vv(BitOr(M, Val(None())))
	checkGlom(t, List(Int(0), Bool(false), String(""), None()), List(or), "[None, None, None, None]")
	checkRepr(t, or, "M | Val(None)")

	notM := vv(Invert(M))
	checkRepr(t, notM, "~M")
	checkGlom(t, Int(0), notM, "0")
}

func TestSwitchAndCheck(t *testing.T) {
	cases := List(
		Tuple(vv(Or([]Value{String("a"), String("e")}, nil)), Val(String("vowel"))),
		Tuple(vv(Builtin("str")), Val(String("other"))))
	sw := vv(Switch(cases, nil))
	checkGlom(t, String("a"), NewMatch(sw, nil), "'vowel'")
	checkGlom(t, String("z"), NewMatch(sw, nil), "'other'")
	_, err := Glom(Int(3), NewMatch(sw, nil), Options{})
	if err == nil || err.(*Error).Message != "no matches for target in Switch" {
		t.Errorf("got %v", err)
	}

	chk := vv(Check(nil, CheckOptions{Type: vv(Builtin("int"))}))
	checkGlom(t, Int(1), chk, "1")
	checkRepr(t, chk, "Check(type=int)")
	_, err = Glom(String("a"), chk, Options{})
	if err == nil {
		t.Fatal("expected CheckError")
	}
	want := `target at path [] failed check, got error: "expected type to be 'int', found type 'str'"`
	if err.(*Error).Message != want {
		t.Errorf("got %q want %q", err.(*Error).Message, want)
	}
}

func TestRegexSpec(t *testing.T) {
	re := vv(Regex("[^@]+@[^@]+", 0, ""))
	checkGlom(t, String("a@b"), re, "'a@b'")
	checkRepr(t, re, "Regex('[^@]+@[^@]+')")
	_, err := Glom(String("ab"), re, Options{})
	if err == nil || err.(*Error).Message != "target did not match pattern '[^@]+@[^@]+'" {
		t.Errorf("got %v", err)
	}
	named := vv(Regex("(?P<name>[a-z]+)", 0, "match"))
	spec := Tuple(named, dict(String("n"), tt(S.Attr("name"))))
	checkGlom(t, String("abc"), spec, "{'n': 'abc'}")

	if _, err := Regex("(", 0, ""); err == nil {
		t.Error("expected re.error")
	} else if err.(*Error).Message != "missing ), unterminated subpattern at position 0" {
		t.Errorf("got %q", err.(*Error).Message)
	}
}

func TestAssignDelete(t *testing.T) {
	target := dict(String("a"), dict())
	res, err := AssignFn(target, String("a.b"), String("value"), nil)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "{'a': {'b': 'value'}}")

	t2 := dict()
	dictType := vv(Builtin("dict"))
	res, err = AssignFn(t2, String("a.b.c"), String("hi"), dictType)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "{'a': {'b': {'c': 'hi'}}}")

	t3 := dict(String("dict"), dict(String("x"), List(Int(5), Int(6), Int(7))))
	res, err = DeleteFn(t3, String("dict.x.1"), false)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "{'dict': {'x': [5, 7]}}")
	_, err = DeleteFn(t3, String("nope"), false)
	if err == nil {
		t.Fatal("expected PathAccessError")
	}
	res, err = DeleteFn(t3, String("nope"), true)
	if err != nil {
		t.Fatal(err)
	}

	as := vv(Assign(String("a.b"), String("v"), nil))
	checkRepr(t, as, "Assign(Path('a', 'b'), 'v')")
	de := vv(Delete(String("a.b"), false))
	checkRepr(t, de, "Delete(Path('a', 'b'))")
}

func TestIterSpec(t *testing.T) {
	it := NewIter(nil, nil)
	checkGlom(t, List(Int(1), Int(2)), it.All(), "[1, 2]")
	checkRepr(t, it.All(), "Pipe(Iter(), list)")
	intType := vv(Builtin("int"))
	chain := NewIter(nil, nil).Map(intType).Unique(nil)
	checkGlom(t, List(String("1"), String("2"), String("1")), Tuple(chain, vv(Builtin("tuple"))),
		"(1, 2)")
	checkRepr(t, chain, "Iter().map(int).unique(T)")
	target := List(Int(1), Int(2), None(), None(), Int(3), None(), Int(4), None())
	checkGlom(t, target, Tuple(NewIter(nil, nil).Split(nil, nil), vv(Builtin("list"))),
		"[[1, 2], [3], [4]]")
	checkRepr(t, NewIter(nil, nil).Split(nil, nil), "Iter().split(sep=None, maxsplit=None)")
	checkGlom(t, List(Int(0), Int(1), Int(2), Int(3)),
		Tuple(NewIter(nil, nil).Windowed(Int(2)), vv(Builtin("list"))),
		"[(0, 1), (1, 2), (2, 3)]")
	checkGlom(t, List(Int(0), Int(1), Int(2)),
		Tuple(NewIter(nil, nil).Chunked(Int(2), None()), vv(Builtin("list"))),
		"[[0, 1], [2, None]]")
	first := NewIter(nil, nil).First(nil, nil)
	checkGlom(t, List(Bool(false), Int(1), Int(2)), first, "1")
}

func TestReductionSpecs(t *testing.T) {
	sum := vv(Sum(nil, nil))
	checkGlom(t, List(Int(1), Int(2), Int(3)), sum, "6")
	checkRepr(t, sum, "Sum()")
	fl := vv(Flatten(nil, nil))
	checkGlom(t, List(List(Int(1)), List(Int(2), Int(3))), fl, "[1, 2, 3]")
	checkRepr(t, fl, "Flatten()")
	checkGlomErr(t, Int(2), fl, "FoldError",
		"can only Flatten on iterable targets, not int type (target type 'int' not registered for"+
			" 'iterate', expected one of registered types: (OrderedDict, _AbstractIterable, dict, list, tuple))")

	merged, err := MergeFn(List(dict(String("a"), String("alpha")), dict(String("b"), String("B")),
		dict(String("a"), String("A"))), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, merged, "{'a': 'A', 'b': 'B'}")

	flat, err := FlattenFn(List(List(Int(1), Int(2)), List(Int(3))), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, flat, "[1, 2, 3]")

	intType := vv(Builtin("int"))
	flat2, err := FlattenFn(List(List(Int(1), Int(2)), List(Int(3))), nil, intType, Int(2))
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, flat2, "6")
}

func TestGroupSpecs(t *testing.T) {
	rng := List(Int(0), Int(1), Int(2), Int(3), Int(4), Int(5), Int(6), Int(7), Int(8), Int(9))
	mod2 := tt(T.Mod(Int(2)))
	g := Group(dict(mod2, T))
	checkGlom(t, rng, g, "{0: 8, 1: 9}")
	g2 := Group(dict(mod2, List(T)))
	checkGlom(t, rng, g2, "{0: [0, 2, 4, 6, 8], 1: [1, 3, 5, 7, 9]}")
	checkGlom(t, List(Int(1), Int(2), Int(3)), Group(GroupFirst()), "1")
	checkGlom(t, List(Int(1), Int(2), Int(3)), Group(Avg()), "2.0")
	checkGlom(t, List(Int(1), Int(2), Int(3)), Group(Max()), "3")
	checkGlom(t, List(Int(1), Int(2), Int(3)), Group(Min()), "1")
	checkGlom(t, List(Int(1), Int(2), Int(3)), Group(Limit(Int(2), nil)), "[1, 2]")
	checkRepr(t, Group(Limit(Int(2), nil)), "Group(Limit(2, [T]))")
}

func TestTraceBranching(t *testing.T) {
	ta := tt(T.Attr("a"))
	cases := List(
		Tuple(Int(1), Int(1)),
		Tuple(String("a"), String("a")),
		Tuple(ta, ta))
	sw := vv(Switch(cases, nil))
	_, err := Glom(List(None()), NewMatch(sw, nil), Options{})
	if err == nil {
		t.Fatal("expected MatchError")
	}
	want := `error raised while processing, details below.
 Target-spec trace (most recent last):
 - Target: [None]
 - Spec: Match(Switch([(1, 1), ('a', 'a'), (T.a, T.a)]))
 + Spec: Switch([(1, 1), ('a', 'a'), (T.a, T.a)])
 |\ Spec: 1
 |X glom.matching.MatchError: [None] does not match 1
 |\ Spec: 'a'
 |X glom.matching.MatchError: [None] does not match 'a'
 |\ Spec: T.a
 |X glom.core.PathAccessError: could not access 'a', part 0 of T.a, got error: AttributeError("'list' object has no attribute 'a'")
glom.matching.MatchError: no matches for target in Switch`
	if err.(*Error).Str != want {
		t.Errorf("trace mismatch:\ngot:\n%s\nwant:\n%s", err.(*Error).Str, want)
	}
}

func TestTraceNesting(t *testing.T) {
	target := dict(String("a"), dict(String("b"), dict()))
	_, err := Glom(target, Tuple(String("a"), String("b"), String("c")), Options{})
	if err == nil {
		t.Fatal("expected error")
	}
	want := `error raised while processing, details below.
 Target-spec trace (most recent last):
 - Target: {'a': {'b': {}}}
 - Spec: ('a', 'b', 'c')
 - Spec: 'a'
 - Target: {'b': {}}
 - Spec: 'b'
 - Target: {}
 - Spec: 'c'
glom.core.PathAccessError: could not access 'c', part 0 of Path('c'), got error: KeyError('c')`
	if err.(*Error).Str != want {
		t.Errorf("trace mismatch:\ngot:\n%s\nwant:\n%s", err.(*Error).Str, want)
	}
}

func TestCoalesceTrace(t *testing.T) {
	val := dict(
		String("a"), dict(String("b"), String("c")),
		String("d"), dict(String("e"), List(String("f")), String("g"), String("h")),
		String("i"), List(dict(String("j"), String("k"), String("l"), String("m"))),
		String("n"), String("o"))
	co := vv(Coalesce([]Value{String("xxx"), String("yyy")}, CoalesceOptions{}))
	_, err := Glom(val, co, Options{})
	if err == nil {
		t.Fatal("expected CoalesceError")
	}
	want := `error raised while processing, details below.
 Target-spec trace (most recent last):
 - Target: {'a': {'b': 'c'}, 'd': {'e': ['f'], 'g': 'h'}, 'i': [{'j... (len=4)
 + Spec: Coalesce('xxx', 'yyy')
 |\ Spec: 'xxx'
 |X glom.core.PathAccessError: could not access 'xxx', part 0 of Path('xxx'), got error: KeyError('xxx')
 |\ Spec: 'yyy'
 |X glom.core.PathAccessError: could not access 'yyy', part 0 of Path('yyy'), got error: KeyError('yyy')
glom.core.CoalesceError: no valid values found. Tried ('xxx', 'yyy') and got (PathAccessError, PathAccessError) (at path [])`
	if err.(*Error).Str != want {
		t.Errorf("trace mismatch:\ngot:\n%s\nwant:\n%s", err.(*Error).Str, want)
	}
}
