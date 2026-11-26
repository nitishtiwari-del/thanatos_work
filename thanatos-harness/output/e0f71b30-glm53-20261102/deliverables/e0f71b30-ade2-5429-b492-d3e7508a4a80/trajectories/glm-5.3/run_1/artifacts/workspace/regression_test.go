package jsonata

import "testing"

// This file covers behaviours of the reference implementation that its
// language-neutral suite does not pin down: the position and token that an
// error reports when it unwinds through function calls, the legacy escapes
// that JavaScript regular expressions accept, and the shapes that recovery
// mode builds.

// evalExpr compiles and evaluates an expression with no input document and no
// bindings, returning the result as JSON or the error.
func evalResult(t *testing.T, expr string) (Value, error) {
	t.Helper()
	compiled, err := Compile(expr, nil)
	if err != nil {
		if jerr, ok := err.(*Error); ok {
			return Undefined(), jerr
		}
		t.Fatalf("compile %q: %v", expr, err)
	}
	return compiled.Evaluate(Undefined(), nil)
}

// TestErrorPositionsAcrossFunctionCalls checks the position and token that an
// error carries after it has unwound through one or more function calls. The
// reference implementation records the name and position of a call on the
// procedure it invokes, and reads them back as the error unwinds, so the
// position comes from the outermost call of an object procedure and the token
// from the first function that reports one.
func TestErrorPositionsAcrossFunctionCalls(t *testing.T) {
	cases := []struct {
		expr     string
		code     string
		position int
		token    string
	}{
		// a native function reports its own call position when the error has none
		{`$match("abc", /b/, -1)`, "D3040", 7, "match"},
		// an error from inside a native higher-order function takes that
		// function's call position, but keeps the token of the inner call
		{`$map([1], function($v){ $sum("x") })`, "T0412", 5, "sum"},
		{`$filter([1], function($v){ $sum("x") })`, "T0412", 8, "sum"},
		// the outermost call of the same native function wins for the position
		{`$string($match("abab", /(?=b)/))`, "D1004", 15, "match"},
		// a tail call from a lambda reports the tail call site
		{`(function($v){ $sum("x") })(1)`, "T0412", 19, "sum"},
	}
	for _, tc := range cases {
		_, err := evalResult(t, tc.expr)
		jerr, ok := err.(*Error)
		if !ok {
			t.Errorf("%s: expected a JSONata error, got %v", tc.expr, err)
			continue
		}
		if jerr.Code != tc.code {
			t.Errorf("%s: code = %s, want %s", tc.expr, jerr.Code, tc.code)
		}
		if jerr.Position == nil || *jerr.Position != tc.position {
			got := -1
			if jerr.Position != nil {
				got = *jerr.Position
			}
			t.Errorf("%s: position = %d, want %d", tc.expr, got, tc.position)
		}
		if jerr.Token.S != tc.token {
			t.Errorf("%s: token = %q, want %q", tc.expr, jerr.Token.S, tc.token)
		}
	}
}

// TestLegacyRegexEscapes checks the escape sequences that JavaScript's legacy
// (non-unicode) regular expression syntax accepts: identity escapes for
// letters that name no special class, and octal escapes for digits that name
// no group.
func TestLegacyRegexEscapes(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		// identity escapes match the escaped character
		{`$contains("p{L}", /\p{L}/)`, "true"},
		{`$contains("x", /\x/)`, "true"},
		{`$contains("u", /\u12/)`, "false"},
		{`$contains("\\c", /\c/)`, "true"},
		{`$contains("qq", /\q{2}/)`, "true"},
		{`$contains("c", /[\c]/)`, "true"},
		// \u followed by four hex digits is a code unit
		{`$contains("A", /\u0041/)`, "true"},
		// \u{41} is the letter u repeated 41 times in the legacy syntax
		{`$count($match("uuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuu", /\u{41}/))`, "0"},
		// octal escapes
		{`$contains("\n", /\012/)`, "true"},
		{`$contains("?", /\77/)`, "true"},
		{`$contains("ÿ", /\377/)`, "true"},
		{`$contains("\n", /[\12]/)`, "true"},
		// a reference to a group that exists is a backreference
		{`$contains("aa", /(a)\1/)`, "true"},
		// a digit that names no group and cannot be octal matches itself
		{`$contains("9", /\9/)`, "true"},
		{`$contains("9", /[\9]/)`, "true"},
	}
	for _, tc := range cases {
		result, err := evalResult(t, tc.expr)
		if err != nil {
			t.Errorf("%s: %v", tc.expr, err)
			continue
		}
		if got := result.String(); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.expr, got, tc.want)
		}
	}
}

// TestFormatNumberIrregularGrouping checks that grouping separators at
// irregular intervals are applied from the pattern's own positions.
func TestFormatNumberIrregularGrouping(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{`$formatNumber(12345678, "#,##,##0")`, `"123,45,678"`},
		{`$formatNumber(0, "#,##,##0")`, `",0,"`},
		{`$formatNumber(100, "#,##,##0")`, `"1,0,0"`},
		{`$formatNumber(1234.5678, "#,##,##0")`, `"12,35,"`},
		{`$formatNumber(12345678, "#,#,#")`, `"1,2,3,4,5,6,7,8"`},
		{`$formatNumber(0, "#00,00,000")`, `"00,00,000"`},
	}
	for _, tc := range cases {
		result, err := evalResult(t, tc.expr)
		if err != nil {
			t.Errorf("%s: %v", tc.expr, err)
			continue
		}
		if got := result.String(); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.expr, got, tc.want)
		}
	}
}

// TestRecoveryErrorNodes checks the shape of the error nodes that recovery
// mode builds: an error node created where an operand was expected names the
// error token and carries no position.
func TestRecoveryErrorNodes(t *testing.T) {
	expr, err := Compile(`a =~ `, &Options{Recover: true})
	if err != nil {
		t.Fatal(err)
	}
	if !expr.HasErrors() {
		t.Fatal("expected syntax errors in recovery mode")
	}
	ast := expr.AST().Object()
	if ast == nil {
		t.Fatal("expected an object for the syntax tree")
	}
	rhs := ast.Get("rhs")
	if rhs.Kind != KindObject {
		t.Fatalf("expected an object for the rhs, got %v", rhs.TypeOf())
	}
	ro := rhs.Object()
	if ro.Get("code").S != "S0211" {
		t.Errorf("code = %s, want S0211", ro.Get("code").S)
	}
	if ro.Get("token").S != "(error)" {
		t.Errorf("token = %s, want (error)", ro.Get("token").S)
	}
	if got := ro.Get("position"); !got.IsUndefined() {
		t.Errorf("position = %v, want undefined", got)
	}
	if ro.Get("type").S != "error" {
		t.Errorf("type = %s, want error", ro.Get("type").S)
	}
}
