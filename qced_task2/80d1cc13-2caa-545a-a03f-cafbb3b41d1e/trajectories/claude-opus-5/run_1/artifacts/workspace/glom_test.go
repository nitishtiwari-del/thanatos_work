package glom

import "testing"

// mustRepr is a helper that fails the test when repr() raises.
func mustRepr(t *testing.T, v Value) string {
	t.Helper()
	s, err := Repr(v)
	if err != nil {
		t.Fatalf("repr failed: %v", err)
	}
	return s
}

func checkGlom(t *testing.T, target, spec Value, want string) {
	t.Helper()
	res, err := Glom(target, spec, Options{})
	if err != nil {
		t.Fatalf("glom(%s, %s) raised %s: %s", mustRepr(t, target), mustRepr(t, spec),
			err.(*Error).Class, err.(*Error).Message)
	}
	got := mustRepr(t, res)
	if got != want {
		t.Errorf("glom(%s, %s) = %s, want %s", mustRepr(t, target), mustRepr(t, spec), got, want)
	}
}

func checkGlomErr(t *testing.T, target, spec Value, wantClass, wantMsg string) {
	t.Helper()
	res, err := Glom(target, spec, Options{})
	if err == nil {
		t.Fatalf("glom(%s, %s) = %s, want error %s", mustRepr(t, target), mustRepr(t, spec),
			mustRepr(t, res), wantClass)
	}
	e := err.(*Error)
	if e.Class != wantClass || e.Message != wantMsg {
		t.Errorf("glom(%s, %s) raised %s: %s, want %s: %s", mustRepr(t, target),
			mustRepr(t, spec), e.Class, e.Message, wantClass, wantMsg)
	}
}

func dict(pairs ...Value) Value {
	var keys, vals []Value
	for i := 0; i+1 < len(pairs); i += 2 {
		keys = append(keys, pairs[i])
		vals = append(vals, pairs[i+1])
	}
	d, err := NewDict(keys, vals)
	if err != nil {
		panic(err)
	}
	return d
}

func TestReprBasics(t *testing.T) {
	cases := []struct {
		v    Value
		want string
	}{
		{None(), "None"},
		{Bool(true), "True"},
		{Int(5), "5"},
		{Int(-17), "-17"},
		{Float(1.5), "1.5"},
		{Float(1e16), "1e+16"},
		{Float(1e15), "1000000000000000.0"},
		{Float(0.0001), "0.0001"},
		{Float(0.00001), "1e-05"},
		{Float(3), "3.0"},
		{String("a'b"), `"a'b"`},
		{String("a\nb"), `'a\nb'`},
		{Bytes([]byte{0, 'a'}), `b'\x00a'`},
		{List(Int(1), String("a")), `[1, 'a']`},
		{Tuple(Int(1)), `(1,)`},
		{Tuple(), `()`},
		{dict(String("a"), Int(1)), `{'a': 1}`},
		{Slice(Int(1), None(), None()), "slice(1, None, None)"},
		{SKIP, "Sentinel('SKIP')"},
	}
	for _, c := range cases {
		if got := mustRepr(t, c.v); got != c.want {
			t.Errorf("repr = %s, want %s", got, c.want)
		}
	}
}

func TestGlomBasicPaths(t *testing.T) {
	target := dict(String("a"), dict(String("b"), String("c")))
	checkGlom(t, target, String("a.b"), "'c'")
	checkGlom(t, target, String("a"), "{'b': 'c'}")
	checkGlomErr(t, target, String("a.z"), "PathAccessError",
		"could not access 'z', part 1 of Path('a', 'z'), got error: KeyError('z')")
	checkGlom(t, List(Int(1), Int(2)), String("1"), "2")
	checkGlom(t, target, Tuple(String("a"), String("b")), "'c'")
	checkGlom(t, target, dict(String("x"), String("a.b")), "{'x': 'c'}")
	checkGlom(t, List(Int(1), Int(2)), List(T), "[1, 2]")
}

func TestTExprRepr(t *testing.T) {
	ta, err := T.Attr("a")
	if err != nil {
		t.Fatal(err)
	}
	ti, err := ta.Item(Int(1))
	if err != nil {
		t.Fatal(err)
	}
	if got := mustRepr(t, ti); got != "T.a[1]" {
		t.Errorf("got %s", got)
	}
	p, err := NewPath(String("a"), Int(2))
	if err != nil {
		t.Fatal(err)
	}
	if got := mustRepr(t, p); got != "Path('a', 2)" {
		t.Errorf("got %s", got)
	}
}

func TestWrappedErrorTrace(t *testing.T) {
	_, err := Glom(Int(1), List(), Options{})
	if err == nil {
		t.Fatal("expected error")
	}
	want := "error raised while processing, details below.\n" +
		" Target-spec trace (most recent last):\n" +
		" - Target: 1\n" +
		" - Spec: []\n" +
		"IndexError: list index out of range"
	if err.(*Error).Str != want {
		t.Errorf("trace mismatch:\ngot:\n%s\nwant:\n%s", err.(*Error).Str, want)
	}
	if err.(*Error).Class != "GlomError.wrap(IndexError)" {
		t.Errorf("class = %s", err.(*Error).Class)
	}
}

func TestScopeVars(t *testing.T) {
	vars, err := Vars(nil, []KW{{Name: "n", Value: Int(0)}})
	if err != nil {
		t.Fatal(err)
	}
	// Vars lives in the scope and is read back through S
	assignVars, err := A.Attr("v")
	if err != nil {
		t.Fatal(err)
	}
	readN, err := S.Attr("v")
	if err != nil {
		t.Fatal(err)
	}
	readN2, err := readN.Attr("n")
	if err != nil {
		t.Fatal(err)
	}
	spec := Tuple(vars, assignVars, readN2)
	checkGlom(t, None(), spec, "0")
	res, err := Glom(None(), vars, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustRepr(t, res); got != "ScopeVars({'n': 0})" {
		t.Errorf("repr = %s", got)
	}
}

func TestErrorTrace(t *testing.T) {
	target := dict(String("a"), dict(String("b"), None()))
	_, err := Glom(target, String("a.b.c"), Options{})
	if err == nil {
		t.Fatal("expected error")
	}
	want := "error raised while processing, details below.\n" +
		" Target-spec trace (most recent last):\n" +
		" - Target: {'a': {'b': None}}\n" +
		" - Spec: 'a.b.c'\n" +
		"glom.core.PathAccessError: could not access 'c', part 2 of Path('a', 'b', 'c')," +
		" got error: AttributeError(\"'NoneType' object has no attribute 'c'\")"
	if err.(*Error).Str != want {
		t.Errorf("trace mismatch:\ngot:\n%s\nwant:\n%s", err.(*Error).Str, want)
	}
}
