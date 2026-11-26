package glom

import "testing"

func rangeList(n int) Value {
	items := make([]Value, n)
	for i := range items {
		items[i] = Int(int64(i))
	}
	return List(items...)
}

func TestIterMethods(t *testing.T) {
	intType := vv(Builtin("int"))
	setType := vv(Builtin("set"))
	tupleType := vv(Builtin("tuple"))
	listType := vv(Builtin("list"))

	checkGlom(t, List(String("1"), String("2"), String("1"), String("3")),
		Tuple(NewIter(intType, nil), setType, tupleType), "(1, 2, 3)")
	islower := tt(tt(T.Attr("islower")).Call(nil, nil))
	checkGlom(t, List(String("a"), String("B"), String("C")),
		NewIter(nil, nil).Map(islower).All(), "[True, False, False]")
	bitLength := tt(tt(T.Attr("bit_length")).Call(nil, nil))
	chk := vv(Check(bitLength, CheckOptions{OneOf: Tuple(Int(2), Int(4)), Default: SKIP}))
	checkGlom(t, rangeList(9), NewIter(nil, nil).Filter(chk).All(), "[2, 3, 8]")
	checkGlom(t, rangeList(10), Tuple(NewIter(nil, nil).Chunked(Int(3), nil), listType),
		"[[0, 1, 2], [3, 4, 5], [6, 7, 8], [9]]")
	checkGlom(t, rangeList(10), Tuple(NewIter(nil, nil).Chunked(Int(3), None()), listType),
		"[[0, 1, 2], [3, 4, 5], [6, 7, 8], [9, None, None]]")
	target := List(Int(1), Int(2), None(), None(), Int(3), None(), Int(4), None())
	checkGlom(t, target, Tuple(NewIter(nil, nil).Split(List(None()), nil), listType),
		"[[1, 2], [], [3], [4], []]")
	checkGlom(t, target, Tuple(NewIter(nil, nil).Split(nil, Int(2)), listType),
		"[[1, 2], [3], [4, None]]")
	checkGlom(t, List(List(Int(1), Int(2)), List(Int(3), Int(4)), List(Int(5))),
		Tuple(NewIter(nil, nil).Flatten(), listType), "[1, 2, 3, 4, 5]")
	lower := tt(tt(T.Attr("lower")).Call(nil, nil))
	word := List(String("g"), String("l"), String("o"), String("M"), String("o"),
		String("l"), String("I"), String("c"), String("i"), String("o"), String("u"), String("s"))
	checkGlom(t, word, NewIter(nil, nil).Unique(lower).All(),
		"['g', 'l', 'o', 'M', 'I', 'c', 'u', 's']")
	sliced, sErr := NewIter(nil, nil).Slice(Int(3))
	if sErr != nil {
		t.Fatal(sErr)
	}
	checkGlom(t, rangeList(6), sliced.All(), "[0, 1, 2]")
	sliced2, s2Err := NewIter(nil, nil).Slice(Int(2), Int(4))
	if s2Err != nil {
		t.Fatal(s2Err)
	}
	checkGlom(t, rangeList(6), sliced2.All(), "[2, 3]")
	checkGlom(t, rangeList(6), NewIter(nil, nil).Limit(Int(2)).All(), "[0, 1]")
	checkGlom(t, List(Int(3), Int(2), Int(0), Int(1)), NewIter(nil, nil).Takewhile(nil).All(), "[3, 2]")
	// a spec which returns True for falsy items, like `lambda t: t < 1`
	notFn, err := NewInvoke(vv(Builtin("operator.not_")))
	if err != nil {
		t.Fatal(err)
	}
	isFalsy := notFn.Specs([]Value{T}, nil)
	checkGlom(t, List(Int(0), Int(0), Int(3), Int(2), Int(0)),
		NewIter(nil, nil).Dropwhile(isFalsy).All(), "[3, 2, 0]")
	isOdd := tt(T.Mod(Int(2)))
	checkGlom(t, List(Int(0), Int(1), Int(2), Int(3)), IterFirst(isOdd, nil), "1")
	checkGlom(t, List(Int(0), Int(2), Int(4)), IterFirst(isOdd, Bool(false)), "False")
	checkRepr(t, IterFirst(isOdd, nil), "First(T % 2)")

	// islice validates with a ValueError, which Iter.slice() does not wrap
	if _, err := NewIter(nil, nil).Slice(String("a")); err == nil {
		t.Error("expected ValueError for invalid slice args")
	} else if err.(*Error).Message !=
		"Stop argument for islice() must be None or an integer: 0 <= x <= sys.maxsize." {
		t.Errorf("got %q", err.(*Error).Message)
	}
	// but a TypeError from islice is wrapped
	if _, err := NewIter(nil, nil).Slice(Int(1), Int(2), Int(1), Int(4)); err == nil {
		t.Error("expected TypeError for too many slice args")
	} else if err.(*Error).Message != "invalid slice arguments: (1, 2, 1, 4)" {
		t.Errorf("got %q", err.(*Error).Message)
	}
}

func TestIterStringTypeHelper(t *testing.T) {
	// a str spec is a path, so the empty-string spec is a no-op path lookup
	checkGlomErr(t, dict(), String("x"), "PathAccessError",
		"could not access 'x', part 0 of Path('x'), got error: KeyError('x')")
}

func TestAssignErrors(t *testing.T) {
	short := List(String("short"), String("list"))
	p5 := pp(NewPath(Int(5)))
	_, err := AssignFn(short, p5, String("too far"), nil)
	if err == nil {
		t.Fatal("expected PathAssignError")
	}
	want := "could not assign 5 on object at Path(), got error: IndexError('list assignment index out of range')"
	if err.(*Error).Class != "PathAssignError" || err.(*Error).Message != want {
		t.Errorf("got %s: %s", err.(*Error).Class, err.(*Error).Message)
	}

	_, err = DeleteFn(short, p5, false)
	if err == nil {
		t.Fatal("expected PathDeleteError")
	}
	want = "could not delete 5 on object at Path(), got error: IndexError('list assignment index out of range')"
	if err.(*Error).Class != "PathDeleteError" || err.(*Error).Message != want {
		t.Errorf("got %s: %s", err.(*Error).Class, err.(*Error).Message)
	}

	obj := vv(Builtin("object"))
	_, err = Glom(pyCall(obj, nil, nil), vv(Assign(String("a"), String("b"), nil)), Options{})
	if err == nil || err.(*Error).Class != "PathAssignError" {
		t.Errorf("got %v", err)
	}
	_, err = Glom(pyCall(obj, nil, nil), vv(Delete(String("a"), false)), Options{})
	if err == nil || err.(*Error).Class != "PathDeleteError" {
		t.Errorf("got %v", err)
	}
}

func TestAssignObjectsAndStars(t *testing.T) {
	o := NewObject("Rec", []string{"a"}, []Value{Int(1)})
	res, err := AssignFn(o, String("a"), Int(2), nil)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "Rec(a=2)")

	// star assignment hits every child
	rows := List(dict(String("v"), Int(1)), dict(String("v"), Int(2)))
	star := tt(T.Star())
	p := pp(NewPath(star, String("v")))
	res, err = AssignFn(rows, p, Int(9), nil)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "[{'v': 9}, {'v': 9}]")

	// deleting through a star path
	res, err = DeleteFn(rows, p, false)
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "[{}, {}]")
}

func TestAssignScopePaths(t *testing.T) {
	// assigning with an S path setattrs on the scope's ChainMap, which item
	// access does not see
	sPath := pp(NewPath(S, String("v")))
	checkGlom(t, None(), vv(Assign(sPath, Val(Int(3)), nil)), "None")
	spec := Tuple(vv(Assign(sPath, Val(Int(3)), nil)), tt(S.Attr("v")))
	checkGlomErr(t, None(), spec, "PathAccessError",
		"could not access 'v', part 0 of T.v, got error: KeyError('v')")

	// A assigns into the scope itself
	checkGlom(t, Int(5), Tuple(tt(A.Attr("x")), tt(S.Attr("x"))), "5")
	// and A can reach the globals ScopeVars
	globals := tt(tt(A.Attr("globals")).Attr("y"))
	readBack := tt(tt(S.Attr("globals")).Attr("y"))
	checkGlom(t, Int(6), Tuple(globals, readBack), "6")
}

func TestFoldAndMerge(t *testing.T) {
	frozen := vv(Builtin("frozenset"))
	union := vv(Builtin("frozenset.union"))
	fold := vv(Fold(T, frozen, union))
	s1, _ := NewSet(Int(1), Int(2))
	s2, _ := NewSet(Int(3))
	s3, _ := NewSet(Int(2), Int(4))
	checkGlom(t, List(s1, s2, s3), fold, "frozenset({1, 2, 3, 4})")
	checkRepr(t, fold, "Fold(T, init=frozenset, op=<method 'union' of 'frozenset' objects>)")

	sumInit := vv(Sum(nil, nil))
	checkGlom(t, rangeList(5), sumInit, "10")
	merge := vv(Merge(nil, nil, nil))
	checkRepr(t, merge, "Merge(T, init=dict, op=<method 'update' of 'dict' objects>)")
	checkGlom(t, List(dict(String("a"), Int(1)), dict(String("b"), Int(2))), merge,
		"{'a': 1, 'b': 2}")

	// Flatten lazily returns an iterator that list() consumes
	lazy := vv(Flatten(nil, String("lazy")))
	checkRepr(t, lazy, "Flatten(init='lazy')")
	listType := vv(Builtin("list"))
	checkGlom(t, List(List(Int(1)), List(Int(2))), Tuple(lazy, listType), "[1, 2]")

	if _, err := Fold(T, Int(1), nil); err == nil {
		t.Error("expected TypeError for non-callable init")
	}
	if _, err := Merge(nil, vv(Builtin("list")), nil); err == nil {
		t.Error("expected ValueError for init without update()")
	}
}

func TestGroupAggregators(t *testing.T) {
	mod2 := tt(T.Mod(Int(2)))
	limited := Group(Limit(Int(3), dict(mod2, List(T))))
	checkGlom(t, rangeList(10), limited, "{0: [0, 2], 1: [1]}")
	nested := Group(Limit(Int(5), dict(mod2, Limit(Int(2), nil))))
	checkGlom(t, rangeList(10), nested, "{0: [0, 2], 1: [1, 3]}")
	checkGlom(t, rangeList(10), Group(dict(mod2, vv(Sum(nil, nil)))), "{0: 20, 1: 25}")

	// bad specs
	checkGlomErr(t, rangeList(5), Group(List(dict(T, T))), "BadSpec",
		"dicts within lists are not allowed while in Group mode: [{T: T}]")
	checkGlomErr(t, rangeList(5), Group(String("a")), "BadSpec",
		"Group mode expected dict, list, callable, or aggregator, not: 'a'")
	checkGlomErr(t, rangeList(5), Limit(Int(2), nil), "BadSpec", "Limit() only valid in Group mode")
}

func TestCheckOptions(t *testing.T) {
	// validate
	isLower := tt(tt(T.Attr("islower")).Call(nil, nil))
	chk := vv(Check(isLower, CheckOptions{}))
	checkGlom(t, String("abc"), chk, "'abc'")
	_, err := Glom(String("ABC"), chk, Options{})
	if err == nil {
		t.Fatal("expected CheckError")
	}
	want := `target at path ['islower', ((), {})] failed check, subtarget at T.islower() got error: "expected 'truthy' check to validate target"`
	if err.(*Error).Message != want {
		t.Errorf("got %q", err.(*Error).Message)
	}

	// one_of
	oneOf := vv(Check(nil, CheckOptions{OneOf: Tuple(Int(1), Int(2))}))
	checkGlom(t, Int(1), oneOf, "1")
	_, err = Glom(Int(3), oneOf, Options{})
	if err == nil {
		t.Fatal("expected CheckError")
	}
	want = `target at path [] failed check, got error: 'expected one of (1, 2), found 3'`
	if err.(*Error).Message != want {
		t.Errorf("got %q", err.(*Error).Message)
	}

	// equal_to and default
	eq := vv(Check(nil, CheckOptions{EqualTo: List(), Default: Int(0)}))
	checkGlom(t, dict(), eq, "0")
	checkRepr(t, eq, "Check(default=0, equal_to=[])")

	// instance_of
	inst := vv(Check(nil, CheckOptions{InstanceOf: vv(Builtin("int"))}))
	checkGlom(t, Bool(true), inst, "True")
	_, err = Glom(String("a"), inst, Options{})
	if err == nil {
		t.Fatal("expected CheckError")
	}
	want = `target at path [] failed check, got error: "expected instance of 'int', found instance of 'str'"`
	if err.(*Error).Message != want {
		t.Errorf("got %q", err.(*Error).Message)
	}

	if _, err := Check(nil, CheckOptions{Type: Int(1)}); err == nil {
		t.Error("expected ValueError for a non-type")
	}
}

func TestSwitchRoutes(t *testing.T) {
	cases := dict(
		vv(MCompare(M, "==", Int(1))), Val(String("one")),
		vv(Builtin("str")), Val(String("text")))
	sw := vv(Switch(cases, nil))
	checkGlom(t, Int(1), sw, "'one'")
	checkGlom(t, String("x"), sw, "'text'")
	// in auto mode a type keyspec is just a callable, so str(2.5) matches
	withDefault := vv(Switch(cases, Val(String("other"))))
	checkGlom(t, Float(2.5), withDefault, "'text'")
	onlyOne := vv(Switch(List(Tuple(vv(MCompare(M, "==", Int(1))), Val(String("one")))),
		Val(String("other"))))
	checkGlom(t, Float(2.5), onlyOne, "'other'")
	if _, err := Switch(List(), nil); err == nil {
		t.Error("expected ValueError for empty cases")
	}
	if _, err := Switch(Int(1), nil); err == nil {
		t.Error("expected TypeError for bad cases")
	}
}

func TestSpecWithScope(t *testing.T) {
	spec := Spec(tt(S.Attr("v")), dict(String("v"), Int(4)))
	checkGlom(t, None(), spec, "4")
	checkRepr(t, spec, "Spec(S.v, scope={'v': 4})")
	checkRepr(t, Spec(String("a.b"), nil), "Spec('a.b')")
}

func TestLongValueTruncation(t *testing.T) {
	items := make([]Value, 1000)
	for i := range items {
		items[i] = None()
	}
	_, err := Glom(List(items...), String("1001"), Options{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !contains(err.(*Error).Str, "... (len=1000)") {
		t.Errorf("expected a length suffix, got:\n%s", err.(*Error).Str)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
