package jsonata

import (
	"math"
	"strings"
	"sync"
	"testing"
	"time"
)

// matches reports whether a string matches a regular expression.
func matches(pattern, s string) bool {
	re, err := CompileRegex(pattern, "")
	if err != nil {
		return false
	}
	return re.MatchString(s)
}

// sqrt is the square root, as the $sqrt function computes it.
func sqrt(n float64) float64 { return math.Sqrt(n) }

// These tests mirror the reference implementation's tests for behaviours that
// are specific to an implementation rather than the language: functions with
// side effects, registered functions, guardrails and value cloning. The tests
// that bind JavaScript functions, that use JavaScript generators, or that
// exercise the callback interface have no equivalent in Go and are not
// carried over.

var implTestdata1 = `{
	"foo": {
		"bar": 42,
		"blah": [{"baz": {"fud": "hello"}}, {"baz": {"fud": "world"}}, {"bazz": "gotcha"}],
		"blah.baz": "here"
	},
	"bar": 98
}`

var implTestdata2 = `{
	"Account": {
		"Account Name": "Firefly",
		"Order": [
			{
				"OrderID": "order103",
				"Product": [
					{
						"Product Name": "Bowler Hat",
						"ProductID": 858383,
						"SKU": "0406654608",
						"Description": {"Colour": "Purple", "Width": 300, "Height": 200, "Depth": 210, "Weight": 0.75},
						"Price": 34.45,
						"Quantity": 2
					},
					{
						"Product Name": "Trilby hat",
						"ProductID": 858236,
						"SKU": "0406634348",
						"Description": {"Colour": "Orange", "Width": 300, "Height": 200, "Depth": 210, "Weight": 0.6},
						"Price": 21.67,
						"Quantity": 1
					}
				]
			},
			{
				"OrderID": "order104",
				"Product": [
					{
						"Product Name": "Bowler Hat",
						"ProductID": 858383,
						"SKU": "040657863",
						"Description": {"Colour": "Purple", "Width": 300, "Height": 200, "Depth": 210, "Weight": 0.75},
						"Price": 34.45,
						"Quantity": 4
					},
					{
						"ProductID": 345664,
						"SKU": "0406654603",
						"Product Name": "Cloak",
						"Description": {"Colour": "Black", "Width": 30, "Height": 20, "Depth": 210, "Weight": 2.0},
						"Price": 107.99,
						"Quantity": 1
					}
				]
			}
		]
	}
}`

func mustJSON(t *testing.T, text string) Value {
	t.Helper()
	v, ok := ParseJSON(text)
	if !ok {
		t.Fatal("test data is not valid JSON")
	}
	return v
}

func mustEvaluate(t *testing.T, expr string, input Value, bindings map[string]Value) Value {
	t.Helper()
	compiled, err := Compile(expr, nil)
	if err != nil {
		t.Fatalf("compile %q: %v", expr, err)
	}
	result, err := compiled.Evaluate(input, bindings)
	if err != nil {
		t.Fatalf("evaluate %q: %v", expr, err)
	}
	return result
}

// evalError compiles and evaluates an expression and returns its error.
func evalError(t *testing.T, expr string, options *Options, input Value) *Error {
	t.Helper()
	compiled, err := Compile(expr, options)
	if err != nil {
		t.Fatalf("compile %q: %v", expr, err)
	}
	_, err = compiled.Evaluate(input, nil)
	if err == nil {
		t.Fatalf("evaluate %q: expected an error", expr)
	}
	jerr, ok := err.(*Error)
	if !ok {
		t.Fatalf("evaluate %q: expected a JSONata error, got %v", expr, err)
	}
	return jerr
}

func TestMillisNow(t *testing.T) {
	data := mustJSON(t, implTestdata2)

	t.Run("$millis returns milliseconds since the epoch", func(t *testing.T) {
		result := mustEvaluate(t, "$millis()", data, nil)
		if result.N < 1474934400 {
			t.Errorf("expected a timestamp after the first JSONata commit, got %v", result.N)
		}
	})

	t.Run("$millis always returns same value within an expression", func(t *testing.T) {
		result := mustEvaluate(t,
			`{"now": $millis(), "delay": $sum([1..10000]), "later": $millis()}.(now = later)`,
			data, nil)
		if !result.B {
			t.Errorf("expected true, got %v", result)
		}
	})

	t.Run("$millis returns different timestamp for subsequent evaluate calls", func(t *testing.T) {
		compiled, err := Compile("($sum([1..10000]); $millis())", nil)
		if err != nil {
			t.Fatal(err)
		}
		first, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
		second, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		if first.N == second.N {
			t.Errorf("expected different timestamps, got %v twice", first.N)
		}
	})

	t.Run("$now returns a timestamp", func(t *testing.T) {
		result := mustEvaluate(t, "$now()", data, nil)
		if !matches(`^\d\d\d\d-\d\d-\d\dT\d\d:\d\d:\d\d.\d\d\dZ$`, result.S) {
			t.Errorf("unexpected timestamp %q", result.S)
		}
	})

	t.Run("$now returns a timestamp with a defined format", func(t *testing.T) {
		result := mustEvaluate(t, `$now('[h]:[M01][P] [z]')`, data, nil)
		if !matches(`^\d?\d:\d\d[ap]m GMT\+00:00$`, result.S) {
			t.Errorf("unexpected timestamp %q", result.S)
		}
	})

	t.Run("$now returns a timestamp with a defined format and timezone", func(t *testing.T) {
		result := mustEvaluate(t, `$now('[h]:[M01][P] [z]', '-0500')`, data, nil)
		if !matches(`^\d?\d:\d\d[ap]m GMT-05:00$`, result.S) {
			t.Errorf("unexpected timestamp %q", result.S)
		}
	})

	t.Run("$now always returns same value within an expression", func(t *testing.T) {
		result := mustEvaluate(t,
			`{"now": $now(), "delay": $sum([1..10000]), "later": $now()}.(now = later)`,
			data, nil)
		if !result.B {
			t.Errorf("expected true, got %v", result)
		}
	})

	t.Run("overridden implementation of $now", func(t *testing.T) {
		compiled, err := Compile("$now()", nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := compiled.RegisterFunction("now", func(focus *Focus, args []Value) (Value, error) {
			return Str("time for tea"), nil
		}, ""); err != nil {
			t.Fatal(err)
		}
		result, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		if result.S != "time for tea" {
			t.Errorf("expected %q, got %v", "time for tea", result)
		}
	})
}

func TestRandom(t *testing.T) {
	t.Run("random number", func(t *testing.T) {
		result := mustEvaluate(t, "$random()", Undefined(), nil)
		if !(result.N >= 0 && result.N < 1) {
			t.Errorf("expected a number in [0, 1), got %v", result.N)
		}
	})

	t.Run("consecutive random numbers are different", func(t *testing.T) {
		result := mustEvaluate(t, "$random() = $random()", Undefined(), nil)
		if result.B {
			t.Error("expected false")
		}
	})
}

// TestObjectTraversalOrder covers expressions whose results depend on the
// order in which object members are visited.
func TestObjectTraversalOrder(t *testing.T) {
	t.Run("foo.*[0]", func(t *testing.T) {
		result := mustEvaluate(t, "foo.*[0]", mustJSON(t, implTestdata1), nil)
		if result.N != 42 {
			t.Errorf("expected 42, got %v", result)
		}
	})

	t.Run("**[2]", func(t *testing.T) {
		result := mustEvaluate(t, "**[2]", mustJSON(t, implTestdata2), nil)
		if result.S != "Firefly" {
			t.Errorf("expected %q, got %v", "Firefly", result)
		}
	})
}

func TestClone(t *testing.T) {
	t.Run("clone undefined", func(t *testing.T) {
		result := mustEvaluate(t, "$clone(foo)", mustJSON(t, implTestdata2), nil)
		if !result.IsUndefined() {
			t.Errorf("expected undefined, got %v", result)
		}
	})

	t.Run("clone empty object", func(t *testing.T) {
		result := mustEvaluate(t, "$clone({})", mustJSON(t, implTestdata2), nil)
		if !result.IsObject() || result.O.Len() != 0 {
			t.Errorf("expected an empty object, got %v", result)
		}
	})

	t.Run("clone object", func(t *testing.T) {
		result := mustEvaluate(t, `$clone({"a": 1})`, mustJSON(t, implTestdata2), nil)
		want := mustJSON(t, `{"a": 1}`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("transform expression with overridden $clone function", func(t *testing.T) {
		compiled, err := Compile(`Account ~> |Order|{"Product":"blah"},nomatch|`, nil)
		if err != nil {
			t.Fatal(err)
		}
		calls := 0
		if err := compiled.RegisterFunction("clone", func(focus *Focus, args []Value) (Value, error) {
			calls++
			s, _, err := LanguageStringify(arg(args, 0), 0)
			if err != nil {
				return Undefined(), err
			}
			v, ok := ParseJSON(s)
			if !ok {
				return Undefined(), &Error{Code: "D3110", Value: Str("clone")}
			}
			return v, nil
		}, ""); err != nil {
			t.Fatal(err)
		}
		result, err := compiled.Evaluate(mustJSON(t, implTestdata2), nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `{
			"Account Name": "Firefly",
			"Order": [{"OrderID": "order103", "Product": "blah"}, {"OrderID": "order104", "Product": "blah"}]
		}`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
		if calls != 1 {
			t.Errorf("expected the clone function to be called once, got %d calls", calls)
		}
	})

	t.Run("transform expression with overridden $clone value", func(t *testing.T) {
		jerr := evalError(t, `( $clone := 5; $ ~> |Account.Order.Product|{"blah":"foo"}| )`,
			nil, mustJSON(t, implTestdata2))
		if jerr.Code != "T2013" {
			t.Errorf("expected T2013, got %s", jerr.Code)
		}
	})
}

func TestRegisteredFunctions(t *testing.T) {
	data := mustJSON(t, implTestdata2)

	t.Run("registered function with signature", func(t *testing.T) {
		compiled, err := Compile("$map([1,4,9,16], $squareroot)", nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := compiled.RegisterFunction("squareroot", func(focus *Focus, args []Value) (Value, error) {
			return Num(sqrt(arg(args, 0).N)), nil
		}, "<n:n>"); err != nil {
			t.Fatal(err)
		}
		result, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `[1, 2, 3, 4]`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("registered function without signature", func(t *testing.T) {
		compiled, err := Compile("$map([1,4,9,16], $squareroot)", nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := compiled.RegisterFunction("squareroot", func(focus *Focus, args []Value) (Value, error) {
			return Num(sqrt(arg(args, 0).N)), nil
		}, ""); err != nil {
			t.Fatal(err)
		}
		result, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `[1, 2, 3, 4]`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("assigned function", func(t *testing.T) {
		compiled, err := Compile("$map([1,4,9,16], $squareroot)", nil)
		if err != nil {
			t.Fatal(err)
		}
		compiled.Assign("squareroot", FuncVal(&Func{Native: &NativeFunc{
			Name:   "squareroot",
			Params: []string{"num"},
			Arity:  1,
			Impl: func(focus *Focus, args []Value) (Value, error) {
				return Num(sqrt(arg(args, 0).N)), nil
			},
		}}))
		result, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `[1, 2, 3, 4]`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("$filter with an assigned function", func(t *testing.T) {
		compiled, err := Compile("$filter([1,4,9,16], $even)", nil)
		if err != nil {
			t.Fatal(err)
		}
		compiled.Assign("even", FuncVal(&Func{Native: &NativeFunc{
			Name:   "even",
			Params: []string{"num"},
			Arity:  1,
			Impl: func(focus *Focus, args []Value) (Value, error) {
				return Bool(math.Mod(arg(args, 0).N, 2) == 0), nil
			},
		}}))
		result, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `[4, 16]`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("$sift with an assigned function", func(t *testing.T) {
		compiled, err := Compile(`$sift({'one': 1, 'four': 4, 'nine': 9, 'sixteen': 16}, $even)`, nil)
		if err != nil {
			t.Fatal(err)
		}
		compiled.Assign("even", FuncVal(&Func{Native: &NativeFunc{
			Name:   "even",
			Params: []string{"num"},
			Arity:  1,
			Impl: func(focus *Focus, args []Value) (Value, error) {
				return Bool(math.Mod(arg(args, 0).N, 2) == 0), nil
			},
		}}))
		result, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `{"four": 4, "sixteen": 16}`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("$each with an assigned function", func(t *testing.T) {
		compiled, err := Compile(`$each({'one': 1, 'four': 4, 'nine': 9, 'sixteen': 16}, $squareroot)`, nil)
		if err != nil {
			t.Fatal(err)
		}
		compiled.Assign("squareroot", FuncVal(&Func{Native: &NativeFunc{
			Name:   "squareroot",
			Params: []string{"num"},
			Arity:  1,
			Impl: func(focus *Focus, args []Value) (Value, error) {
				return Num(sqrt(arg(args, 0).N)), nil
			},
		}}))
		result, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `[1, 2, 3, 4]`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("partially apply a registered function", func(t *testing.T) {
		compiled, err := Compile(`(
			$firstn := $substr(?, 0, ?);
			$first5 := $firstn(?, 5);
			$first5("Hello World")
		)`, nil)
		if err != nil {
			t.Fatal(err)
		}
		compiled.Assign("substr", FuncVal(&Func{Native: &NativeFunc{
			Name:   "substr",
			Params: []string{"str", "start", "len"},
			Arity:  3,
			Impl: func(focus *Focus, args []Value) (Value, error) {
				str := arg(args, 0)
				start := int(arg(args, 1).N)
				length, has := argAt(args, 2)
				if !has || length.IsUndefined() {
					return Str(jsSubstring(str.S, start, jsLength(str.S))), nil
				}
				return Str(jsSubstring(str.S, start, start+int(length.N))), nil
			},
		}}))
		result, err := compiled.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		if result.S != "Hello" {
			t.Errorf("expected %q, got %v", "Hello", result)
		}
	})
}

// TestCustomMatchers covers matcher functions registered by the caller, which
// $match, $split, $replace and $contains accept in place of a pattern.
func TestCustomMatchers(t *testing.T) {
	// matcherFor builds a matcher function that matches `chars` and continues
	// its search from a given position, the way the reference implementation's
	// user-defined matcher does.
	var matcherFor func(chars string, from int) *Func
	matcherFor = func(chars string, from int) *Func {
		return &Func{
			Matcher: true,
			Native: &NativeFunc{
				Name:   "repeatingLettersMatcher",
				Params: []string{"str", "offset"},
				Arity:  2,
				Impl: func(focus *Focus, args []Value) (Value, error) {
					str := arg(args, 0)
					offset := from
					if v, ok := argAt(args, 1); ok && !v.IsUndefined() {
						offset = int(v.N)
					}
					pos := jsIndexOf(str.S, chars, offset)
					if pos == -1 {
						return Undefined(), nil
					}
					match := NewObject()
					match.Set("match", Str(chars))
					match.Set("start", Num(float64(pos)))
					match.Set("end", Num(float64(pos+jsLength(chars))))
					match.Set("groups", Arr(NewArray()))
					match.Set("next", FuncVal(matcherFor(chars, pos+jsLength(chars))))
					return Obj(match), nil
				},
			},
		}
	}
	// repeatingLetters builds the function that the expression calls to create
	// the matcher: it takes the character and the number of repeats.
	repeatingLetters := func(focus *Focus, args []Value) (Value, error) {
		chars := strings.Repeat(arg(args, 0).S, int(arg(args, 1).N))
		return FuncVal(matcherFor(chars, 0)), nil
	}

	t.Run("match using a custom matcher", func(t *testing.T) {
		compiled, err := Compile(`$match('LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH', $repeatingLetters('L', 2))`, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := compiled.RegisterFunction("repeatingLetters", repeatingLetters, "<sn:f?>"); err != nil {
			t.Fatal(err)
		}
		result, err := compiled.Evaluate(Undefined(), nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `[
			{"match": "LL", "index": 0, "groups": []},
			{"match": "LL", "index": 10, "groups": []},
			{"match": "LL", "index": 18, "groups": []},
			{"match": "LL", "index": 37, "groups": []},
			{"match": "LL", "index": 39, "groups": []}
		]`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("split using a custom matcher", func(t *testing.T) {
		compiled, err := Compile(`$split('LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH', $repeatingLetters('L', 2))`, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := compiled.RegisterFunction("repeatingLetters", repeatingLetters, ""); err != nil {
			t.Fatal(err)
		}
		result, err := compiled.Evaluate(Undefined(), nil)
		if err != nil {
			t.Fatal(err)
		}
		want := mustJSON(t, `["","ANFAIRPW","GWYNGY","GOGERYCHWYRNDROBW","","ANTYSILIOGOGOGOCH"]`)
		if !jsonEqual(result, want) {
			t.Errorf("expected %s, got %s", stringify(want), stringify(result))
		}
	})

	t.Run("replace using a custom matcher", func(t *testing.T) {
		compiled, err := Compile(`$replace('LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH', $repeatingLetters('L', 2), 'Ỻ')`, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := compiled.RegisterFunction("repeatingLetters", repeatingLetters, ""); err != nil {
			t.Fatal(err)
		}
		result, err := compiled.Evaluate(Undefined(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if result.S != "ỺANFAIRPWỺGWYNGYỺGOGERYCHWYRNDROBWỺỺANTYSILIOGOGOGOCH" {
			t.Errorf("unexpected result %q", result.S)
		}
	})

	t.Run("contains using a custom matcher", func(t *testing.T) {
		compiled, err := Compile(`$contains('LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH', $repeatingLetters('L', 4))`, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := compiled.RegisterFunction("repeatingLetters", repeatingLetters, ""); err != nil {
			t.Fatal(err)
		}
		result, err := compiled.Evaluate(Undefined(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if !result.B {
			t.Error("expected true")
		}
	})
}

// TestRegexLiterals covers the matcher values that regular expression
// literals evaluate to, including the next() continuation.
func TestRegexLiterals(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{`/ab/ ("ab")`, `{"match": "ab", "start": 0, "end": 2, "groups": []}`},
		{`/ab/ ()`, ``},
		{`/ab+/ ("ababbabbcc")`, `{"match": "ab", "start": 0, "end": 2, "groups": []}`},
		{`/a(b+)/ ("ababbabbcc")`, `{"match": "ab", "start": 0, "end": 2, "groups": ["b"]}`},
		{`/a(b+)/ ("ababbabbcc").next()`, `{"match": "abb", "start": 2, "end": 5, "groups": ["bb"]}`},
		{`/a(b+)/ ("ababbabbcc").next().next()`, `{"match": "abb", "start": 5, "end": 8, "groups": ["bb"]}`},
		{`/a(b+)/ ("ababbabbcc").next().next().next()`, ``},
		{`/a(b+)/i ("Ababbabbcc")`, `{"match": "Ab", "start": 0, "end": 2, "groups": ["b"]}`},
	}
	for _, tc := range cases {
		t.Run(tc.expr, func(t *testing.T) {
			result := mustEvaluate(t, tc.expr, Undefined(), nil)
			if tc.want == "" {
				if !result.IsUndefined() {
					t.Errorf("expected undefined, got %s", stringify(result))
				}
				return
			}
			// the reference implementation's test compares the JSON
			// serialisation of the match, which drops the `next` function
			if got, want := jsJSONString(result), stringify(mustJSON(t, tc.want)); got != want {
				t.Errorf("expected %s, got %s", want, got)
			}
		})
	}
}

// TestRegexSyntaxErrors covers the errors that an unterminated or empty
// regular expression raises.
func TestRegexSyntaxErrors(t *testing.T) {
	cases := []struct {
		expr     string
		code     string
		position int
	}{
		{"//", "S0301", 1},
		{"/", "S0302", 1},
		{"/\\/", "S0302", 3},
		{"/\\\\\\/", "S0302", 5},
	}
	for _, tc := range cases {
		t.Run(tc.expr, func(t *testing.T) {
			_, err := Compile(tc.expr, nil)
			if err == nil {
				t.Fatal("expected a compile error")
			}
			jerr, ok := err.(*Error)
			if !ok {
				t.Fatalf("expected a JSONata error, got %v", err)
			}
			if jerr.Code != tc.code {
				t.Errorf("expected %s, got %s", tc.code, jerr.Code)
			}
			if jerr.Position == nil || *jerr.Position != tc.position {
				t.Errorf("expected position %d, got %v", tc.position, jerr.Position)
			}
		})
	}
}

// TestMatchFunction covers $match with regular expressions and the errors for
// arguments of the wrong type.
func TestMatchFunction(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{`$match("test escape \\", /\\/)`, `{"match": "\\", "index": 12, "groups": []}`},
		{`$match("ababbabbcc",/ab/)`, `[
{"match": "ab", "index": 0, "groups": []},
{"match": "ab", "index": 2, "groups": []},
{"match": "ab", "index": 5, "groups": []}
]`},
		{`$match("ababbabbcc",/a(b+)/)`, `[
{"match": "ab", "index": 0, "groups": ["b"]},
{"match": "abb", "index": 2, "groups": ["bb"]},
{"match": "abb", "index": 5, "groups": ["bb"]}
]`},
		{`$match("ababbabbcc",/a(b+)/, 1)`, `{"match": "ab", "index": 0, "groups": ["b"]}`},
		{`$match("ababbabbcc",/a(b+)/, 0)`, ``},
		{`$match(nothing,/a(xb+)/)`, ``},
		{`$match("ababbabbcc",/a(xb+)/)`, ``},
	}
	for _, tc := range cases {
		t.Run(tc.expr, func(t *testing.T) {
			result := mustEvaluate(t, tc.expr, Undefined(), nil)
			if tc.want == "" {
				if !result.IsUndefined() {
					t.Errorf("expected undefined, got %s", stringify(result))
				}
				return
			}
			want := mustJSON(t, tc.want)
			if !jsonEqual(result, want) {
				t.Errorf("expected %s, got %s", stringify(want), stringify(result))
			}
		})
	}

	errorCases := []struct {
		expr  string
		code  string
		token string
		index int
		value string
	}{
		{`$match("a, b, c, d", /ab/, -3)`, "D3040", "match", 3, "-3"},
		{`$match("a, b, c, d", /ab/, null)`, "T0410", "match", 3, "null"},
		{`$match("a, b, c, d", /ab/, "2")`, "T0410", "match", 3, `"2"`},
		{`$match("a, b, c, d", "ab")`, "T0410", "match", 2, `"ab"`},
		{`$match("a, b, c, d", true)`, "T0410", "match", 2, "true"},
		{`$match(12345, 3)`, "T0410", "match", 1, "12345"},
		{`$match(12345)`, "T0410", "match", 1, ""},
	}
	for _, tc := range errorCases {
		t.Run(tc.expr, func(t *testing.T) {
			jerr := evalError(t, tc.expr, nil, Undefined())
			if jerr.Code != tc.code {
				t.Errorf("expected %s, got %s", tc.code, jerr.Code)
			}
			if jerr.Token.S != tc.token {
				t.Errorf("expected token %q, got %v", tc.token, jerr.Token)
			}
			if jerr.Index == nil || *jerr.Index != float64(tc.index) {
				t.Errorf("expected index %d, got %v", tc.index, jerr.Index)
			}
			if tc.value != "" {
				want := mustJSON(t, tc.value)
				if !jsonEqual(jerr.Value, want) {
					t.Errorf("expected value %s, got %s", stringify(want), stringify(jerr.Value))
				}
			}
		})
	}
}

// TestPrototypeAccess covers expressions that would reach an object's
// prototype in JavaScript.
func TestPrototypeAccess(t *testing.T) {
	data := mustJSON(t, `{"foo": {"bar": "baz"}}`)

	t.Run("ignores __proto__", func(t *testing.T) {
		result := mustEvaluate(t, "foo.__proto__", data, nil)
		if !result.IsUndefined() {
			t.Errorf("expected undefined, got %s", stringify(result))
		}
	})

	t.Run("throws trying to invoke toString()", func(t *testing.T) {
		jerr := evalError(t, "foo.toString()", nil, data)
		if jerr.Code != "T1006" {
			t.Errorf("expected T1006, got %s", jerr.Code)
		}
		if jerr.Position == nil || *jerr.Position != 13 {
			t.Errorf("expected position 13, got %v", jerr.Position)
		}
	})

	t.Run("ignores __proto__ in a transform", func(t *testing.T) {
		result := mustEvaluate(t, `{} ~> | __proto__ | {"is_admin": true} |`, Undefined(), nil)
		if !result.IsObject() || result.O.Len() != 0 {
			t.Errorf("expected an empty object, got %s", stringify(result))
		}
	})

	t.Run("throws with __lookupGetter__ in a transform", func(t *testing.T) {
		jerr := evalError(t, `{} ~> | __lookupGetter__("__proto__")() | {"is_admin": true} |`, nil, Undefined())
		if jerr.Code != "T1006" {
			t.Errorf("expected T1006, got %s", jerr.Code)
		}
		if jerr.Position == nil || *jerr.Position != 25 {
			t.Errorf("expected position 25, got %v", jerr.Position)
		}
	})

	t.Run("ignores constructor in a transform", func(t *testing.T) {
		result := mustEvaluate(t, `{} ~> | constructor | {"is_admin": true} |`, Undefined(), nil)
		if !result.IsObject() || result.O.Len() != 0 {
			t.Errorf("expected an empty object, got %s", stringify(result))
		}
	})
}

// TestPlatformSpecificResults covers results that depend on the host
// platform's floating point arithmetic.
func TestPlatformSpecificResults(t *testing.T) {
	result := mustEvaluate(t, "$sqrt(10) * $sqrt(10)", Undefined(), nil)
	if diff := result.N - 10; diff > 1e-13 || diff < -1e-13 {
		t.Errorf("expected a value close to 10, got %v", result.N)
	}
}

// TestInfiniteRecursion covers the guardrails that protect against runaway
// recursion.
func TestInfiniteRecursion(t *testing.T) {
	t.Run("infinite recursive function, non-tail call", func(t *testing.T) {
		jerr := evalError(t, `($inf := function($n){$n+$inf($n-1)};  $inf(5))`,
			&Options{Timeout: 1000, Stack: 300}, Undefined())
		if jerr.Code != "D1011" {
			t.Errorf("expected D1011, got %s", jerr.Code)
		}
		if jerr.Token.S != "inf" {
			t.Errorf("expected token %q, got %v", "inf", jerr.Token)
		}
		if jerr.Position == nil || *jerr.Position != 30 {
			t.Errorf("expected position 30, got %v", jerr.Position)
		}
	})

	t.Run("infinite recursive function, tail call", func(t *testing.T) {
		jerr := evalError(t, `( $inf := function(){$inf()}; $inf())`,
			&Options{Timeout: 1000, Stack: 500}, Undefined())
		if jerr.Code != "D1012" {
			t.Errorf("expected D1012, got %s", jerr.Code)
		}
		if jerr.Token.S != "inf" {
			t.Errorf("expected token %q, got %v", "inf", jerr.Token)
		}
	})

	t.Run("infinite recursive function, tail call without a stack guardrail", func(t *testing.T) {
		jerr := evalError(t, `( $inf := function(){$inf()}; $inf())`,
			&Options{Timeout: 1000}, Undefined())
		if jerr.Code != "D1012" {
			t.Errorf("expected D1012, got %s", jerr.Code)
		}
		if jerr.Token.S != "inf" {
			t.Errorf("expected token %q, got %v", "inf", jerr.Token)
		}
	})

	t.Run("guardrails on the Ackermann function", func(t *testing.T) {
		ackermann := func(m, n int) string {
			return `(
$ack := function($m, $n) {
$m = 0 ? $n + 1 :
$n = 0 ? $ack($m - 1, 1) :
$ack($m - 1, $ack($m, $n - 1))
};
$ack(` + itoa(m) + `, ` + itoa(n) + `)
)`
		}
		t.Run("completes for small parameters", func(t *testing.T) {
			compiled, err := Compile(ackermann(3, 4), &Options{Timeout: 1000, Stack: 500})
			if err != nil {
				t.Fatal(err)
			}
			result, err := compiled.Evaluate(Undefined(), nil)
			if err != nil {
				t.Fatal(err)
			}
			if result.N != 125 {
				t.Errorf("expected 125, got %v", result.N)
			}
		})

		t.Run("larger inputs cause a stack overflow", func(t *testing.T) {
			jerr := evalError(t, ackermann(4, 4), &Options{Stack: 500}, Undefined())
			if jerr.Code != "D1011" {
				t.Errorf("expected D1011, got %s", jerr.Code)
			}
			if jerr.Token.S != "ack" {
				t.Errorf("expected token %q, got %v", "ack", jerr.Token)
			}
		})
	})

	t.Run("guardrails on sequence length", func(t *testing.T) {
		cases := []string{
			`[0..1001]`,
			`[0..100].([0..100]) ~> count()`,
			`$append([0..600], [0..600]) ~> $count()`,
		}
		for _, expr := range cases {
			t.Run(expr, func(t *testing.T) {
				jerr := evalError(t, expr, &Options{Sequence: 1000}, Undefined())
				if jerr.Code != "D2015" {
					t.Errorf("expected D2015, got %s", jerr.Code)
				}
			})
		}
	})
}

// TestInvalidObjectCreation covers objects that try to mimic the internal
// markers of function values.
func TestInvalidObjectCreation(t *testing.T) {
	cases := []string{
		`($lambda = {"_jsonata_lambda": true}; $lambda())`,
		`($fn = {"_jsonata_function": true}; $fn())`,
	}
	for _, expr := range cases {
		t.Run(expr, func(t *testing.T) {
			jerr := evalError(t, expr, nil, Undefined())
			if jerr.Code != "D1013" {
				t.Errorf("expected D1013, got %s", jerr.Code)
			}
		})
	}
}

// TestConcurrentEvaluation checks that one compiled expression can be
// evaluated from several goroutines at the same time.
func TestConcurrentEvaluation(t *testing.T) {
	expression := `{
"id": $$.id,
"delayed": $slow($$.id)
}`
	compiled, err := Compile(expression, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := compiled.RegisterFunction("slow", func(focus *Focus, args []Value) (Value, error) {
		time.Sleep(20 * time.Millisecond)
		return Str("done:" + arg(args, 0).S), nil
	}, "<s:s>"); err != nil {
		t.Fatal(err)
	}

	inputs := []Value{
		mustJSON(t, `{"id": "a"}`),
		mustJSON(t, `{"id": "b"}`),
		mustJSON(t, `{"id": "c"}`),
	}
	expected := []string{
		`{"id": "a", "delayed": "done:a"}`,
		`{"id": "b", "delayed": "done:b"}`,
		`{"id": "c", "delayed": "done:c"}`,
	}
	results := make([]Value, len(inputs))
	errors := make([]error, len(inputs))
	var wg sync.WaitGroup
	for i, input := range inputs {
		wg.Add(1)
		go func(i int, input Value) {
			defer wg.Done()
			results[i], errors[i] = compiled.Evaluate(input, nil)
		}(i, input)
	}
	wg.Wait()
	for i := range inputs {
		if errors[i] != nil {
			t.Fatalf("evaluate %d: %v", i, errors[i])
		}
		want := mustJSON(t, expected[i])
		if !jsonEqual(results[i], want) {
			t.Errorf("input %d: expected %s, got %s", i, stringify(want), stringify(results[i]))
		}
	}
}

// jsJSONString serialises a value the way JavaScript's JSON.stringify does
// when it is given no replacer: members whose value is a function are dropped.
func jsJSONString(v Value) string {
	if v.IsFunction() {
		return ""
	}
	switch v.Kind {
	case KindUndefined:
		return ""
	case KindNull:
		return "null"
	case KindBool:
		if v.B {
			return "true"
		}
		return "false"
	case KindNumber:
		return stringify(v)
	case KindString:
		return stringify(v)
	case KindArray:
		parts := make([]string, 0, len(v.A.Items))
		for _, item := range v.A.Items {
			parts = append(parts, jsJSONString(item))
		}
		return "[" + strings.Join(parts, ",") + "]"
	case KindObject:
		parts := make([]string, 0, v.O.Len())
		for _, key := range v.O.Keys() {
			m := v.O.Get(key)
			if m.IsFunction() {
				continue
			}
			parts = append(parts, stringify(Str(key))+":"+jsJSONString(m))
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	return ""
}
