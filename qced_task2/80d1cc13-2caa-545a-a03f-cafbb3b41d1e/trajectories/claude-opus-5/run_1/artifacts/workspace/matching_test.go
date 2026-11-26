package glom

import (
	"math"
	"testing"
)

func TestBoolReprs(t *testing.T) {
	floatType := vv(Builtin("float"))
	m1 := vv(MCompare(M, "==", Int(1)))
	checkRepr(t, vv(And([]Value{m1, floatType}, nil)), "(M == 1) & float")
	checkRepr(t, vv(And([]Value{Int(1)}, nil)), "And(1)")
	checkRepr(t, vv(Invert(vv(And([]Value{Int(1)}, nil)))), "Not(And(1))")
	orM := vv(Or([]Value{M}, nil))
	checkRepr(t, orM, "M")
	notOrM := vv(Invert(orM))
	checkRepr(t, notOrM, "~(M)")
	checkRepr(t, vv(BitAnd(notOrM, orM)), "~(M) & M")
	checkRepr(t, Not(vv(MCompare(M, "<", Int(3)))), "~(M < 3)")
	checkRepr(t, vv(BitOr(vv(Invert(M)), String("default"))), "~M | 'default'")
	checkRepr(t, vv(Or([]Value{M}, Int(1))), "Or(M, default=1)")
	ta := tt(T.Item(String("a")))
	tb := tt(T.Item(String("b")))
	checkRepr(t, vv(And([]Value{ta, tb}, nil)), "And(T['a'], T['b'])")
	checkRepr(t, vv(Or([]Value{ta, tb}, nil)), "Or(T['a'], T['b'])")
	checkRepr(t, vv(MSub(ta)), "M(T['a'])")
}

func TestMatchTypesAndContainers(t *testing.T) {
	intType := vv(Builtin("int"))
	strType := vv(Builtin("str"))
	objType := vv(Builtin("object"))
	lenFn := vv(Builtin("len"))

	matches := func(spec, target Value) bool {
		t.Helper()
		ok, err := NewMatch(spec, nil).Matches(target)
		if err != nil {
			t.Fatalf("matches raised %v", err)
		}
		return ok
	}

	if !matches(Int(1), Int(1)) || matches(Int(1), Int(2)) {
		t.Error("constant match")
	}
	if !matches(intType, Int(1)) || matches(intType, Float(1)) {
		t.Error("type match")
	}
	if !matches(List(intType), List(Int(1))) || matches(List(intType), List(String("1"))) {
		t.Error("list match")
	}
	s1, _ := NewSet(Int(1))
	setSpec, _ := NewSet(intType)
	if !matches(setSpec, s1) || matches(setSpec, List(Int(1))) {
		t.Error("set match")
	}
	if !matches(lenFn, List(Int(1))) || matches(lenFn, List()) {
		t.Error("callable match")
	}
	if matches(List(), List(Int(1))) {
		t.Error("empty list spec should not match")
	}
	if !matches(dict(strType, intType), dict(String("a"), Int(1), String("b"), Int(2))) {
		t.Error("dict pattern")
	}
	if !matches(dict(objType, objType), dict(None(), Int(1))) {
		t.Error("object dict pattern")
	}
	if !matches(Tuple(intType, strType), Tuple(Int(1), String("cat"))) {
		t.Error("tuple pattern")
	}
	if matches(Tuple(String("a"), String("b")), Tuple(String("a"), String("b"), String("c"))) {
		t.Error("tuple length")
	}

	// error messages
	_, err := NewMatch(lenFn, nil).Verify(None())
	if err == nil {
		t.Fatal("expected MatchError")
	}
	want := "len(None) did not validate (got exception TypeError(\"object of type 'NoneType' has no len()\"))"
	if err.(*Error).Message != want {
		t.Errorf("got %q", err.(*Error).Message)
	}
	_, err = NewMatch(List(), nil).Verify(List(Int(1)))
	if err == nil || err.(*Error).Message != "[1] does not match empty list" {
		t.Errorf("got %v", err)
	}
	_, err = NewMatch(dict(), nil).Verify(Int(1))
	if err == nil || err.(*Error).Message != "expected type dict, not int" {
		t.Errorf("got %v", err)
	}

	// defaults
	res, err := Glom(Int(1), NewMatch(Int(2), Int(3)), Options{})
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "3")
	res, err = Glom(Int(1), vv(Or([]Value{vv(MCompare(M, "==", Int(2)))}, Int(3))), Options{})
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "3")
}

func TestOptionalRequired(t *testing.T) {
	strType := vv(Builtin("str"))
	opt := vv(Optional(String("name"), nil))
	spec := NewMatch(dict(opt, strType), nil)
	res, err := spec.Verify(dict(String("name"), String("alice")))
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "{'name': 'alice'}")
	res, err = spec.Verify(dict())
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "{}")
	withDefault := vv(Optional(String("name"), String("")))
	res, err = NewMatch(dict(withDefault, strType), nil).Verify(dict())
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, res, "{'name': ''}")
	checkRepr(t, opt, "Optional('name')")

	objType := vv(Builtin("object"))
	req := vv(Required(objType))
	_, err = NewMatch(dict(req, objType), nil).Verify(dict())
	if err == nil {
		t.Fatal("expected MatchError")
	}
	if err.(*Error).Message != "target missing expected keys: Required(object)" {
		t.Errorf("got %q", err.(*Error).Message)
	}
	checkRepr(t, req, "Required(object)")

	// double wrapping and bad keys
	if _, err := Optional(opt, nil); err == nil {
		t.Error("expected TypeError")
	}
	if _, err := Required(String("key")); err == nil {
		t.Error("expected ValueError")
	}
	if _, err := Optional(objType, nil); err == nil {
		t.Error("expected ValueError")
	}
}

func TestShortCircuit(t *testing.T) {
	or := vv(BitOr(M, String("default")))
	checkGlom(t, Bool(false), Fill(or), "'default'")
	checkGlom(t, Bool(true), Fill(or), "True")
	and := vv(BitAnd(M, String("default")))
	checkGlom(t, Bool(true), Fill(and), "'default'")
	checkGlomErr(t, Bool(false), Fill(and), "MatchError", "False not truthy")
	checkGlom(t, Bool(false), vv(Invert(M)), "False")
}

func TestSetReprOrder(t *testing.T) {
	s, err := NewSet(Int(8), Int(1), Int(9))
	if err != nil {
		t.Fatal(err)
	}
	checkRepr(t, s, "{8, 1, 9}")
	s2, _ := NewSet(Int(1), Int(2), Int(3))
	checkRepr(t, s2, "{1, 2, 3}")
	fs, _ := NewFrozenSet(Int(1), Int(2))
	checkRepr(t, fs, "frozenset({1, 2})")
	empty, _ := NewSet()
	checkRepr(t, empty, "set()")
	// bbrepr sorts set items
	got, err := BBRepr(s)
	if err != nil {
		t.Fatal(err)
	}
	if got != "{1, 8, 9}" {
		t.Errorf("bbrepr = %s, want {1, 8, 9}", got)
	}
}

func TestScopeUpRoot(t *testing.T) {
	// S[UP][Val(T)] reaches the parent scope's target
	spec := tt(tt(tt(tt(S.Item(UP)).Item(Val(T))).Item(Int(0))).Item(Int(0)))
	checkGlom(t, List(List(Int(1))), spec, "1")
	tops := tt(tt(tt(tt(S.Item(UP)).Item(UP)).Item(UP)).Item(Val(T)))
	checkGlom(t, List(List(Int(1))), tops, "[[1]]")
	root := tt(tt(S.Item(ROOT)).Item(Val(T)))
	checkGlom(t, List(Int(1)), root, "[1]")
}

func TestRefSpec(t *testing.T) {
	ref := Ref("item", List(Ref("item", nil)))
	checkGlom(t, List(List(List())), ref, "[[[]]]")
	t1 := tt(T.Item(Int(1)))
	checkRepr(t, Ref("item", Tuple(t1, Ref("item", nil))), "Ref('item', (T[1], Ref('item')))")
	checkRepr(t, Ref("item", nil), "Ref('item')")
}

func TestAutoFillSpecs(t *testing.T) {
	target := dict(String("data"), List(Int(0), Int(2), Int(4)))
	d2 := tt(tt(T.Item(String("data"))).Item(Int(2)))
	d0 := tt(tt(T.Item(String("data"))).Item(Int(0)))
	checkGlom(t, target, Fill(Tuple(d2, d0)), "(4, 0)")
	checkRepr(t, Fill(Tuple(d2, d0)), "Fill((T['data'][2], T['data'][0]))")
	checkRepr(t, Fill(nil), "Fill()")
	checkRepr(t, Auto(nil), "Auto()")
	checkRepr(t, Auto(String("a.b")), "Auto('a.b')")
	checkGlom(t, target, Fill(dict(String("k"), d0)), "{'k': 0}")
}

func TestSkipStop(t *testing.T) {
	// SKIP drops dict keys and list items
	spec := dict(String("a"), Val(SKIP), String("b"), Val(Int(1)))
	checkGlom(t, None(), spec, "{'b': 1}")
	stopSpec := List(vv(BitOr(vv(MCompare(M, "<", Int(3))), Val(STOP))))
	checkGlom(t, List(Int(1), Int(2), Int(5), Int(1)), stopSpec, "[1, 2]")
	skipSpec := List(vv(BitOr(vv(MCompare(M, "<", Int(3))), Val(SKIP))))
	checkGlom(t, List(Int(1), Int(2), Int(5), Int(1)), skipSpec, "[1, 2, 1]")
}

func TestValueModelIdentity(t *testing.T) {
	// small ints and one-character strings are shared objects
	if Int(5) != Int(5) {
		t.Error("small ints must be identical")
	}
	if Int(1000) == Int(1000) {
		t.Error("large ints must be distinct objects")
	}
	if String("a") != String("a") {
		t.Error("one-character strings must be identical")
	}
	if Tuple() != Tuple() {
		t.Error("the empty tuple is shared")
	}
	// glom returns the target itself when the spec is T
	target := List(Int(1))
	res, err := Glom(target, T, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res != target {
		t.Error("T must return the target itself")
	}
}

func TestReprOfNumbers(t *testing.T) {
	checkRepr(t, vv(Builtin("int")), "<class 'int'>")
	checkRepr(t, vv(Builtin("len")), "<built-in function len>")
	checkRepr(t, vv(Builtin("str.upper")), "<method 'upper' of 'str' objects>")
	checkRepr(t, Float(math.Copysign(0, -1)), "-0.0")
	checkRepr(t, Float(1e100), "1e+100")
	checkRepr(t, Float(1.0/3.0), "0.3333333333333333")
	big := Int(1)
	for i := 0; i < 5; i++ {
		b, err := Glom(big, tt(T.Mul(Int(1000000000))), Options{})
		if err != nil {
			t.Fatal(err)
		}
		big = b
	}
	checkRepr(t, big, "1000000000000000000000000000000000000000000000")
}
