package jsonata

import (
	"math"
	"strings"
	"testing"
	"time"
)

// The tests in this file are the tests of the reference implementation that
// are not portable to other implementations: they exercise this
// implementation's own interface - binding values and functions written in
// Go, the evaluation options and the regular expression engine.

var testdata1 = mustParse(`{
	"foo": {
		"bar": 42,
		"blah": [{"baz": {"fud": "hello"}}, {"baz": {"fud": "world"}}, {"bazz": "gotcha"}],
		"blah.baz": "here"
	},
	"bar": 98
}`)

var testdata2 = mustParse(`{
	"Account": {
		"Account Name": "Firefly",
		"Order": [
			{
				"OrderID": "order103",
				"Product": [
					{"Product Name": "Bowler Hat", "ProductID": 858383, "SKU": "0406654608",
					 "Description": {"Colour": "Purple", "Width": 300, "Height": 200, "Depth": 210, "Weight": 0.75},
					 "Price": 34.45, "Quantity": 2},
					{"Product Name": "Trilby hat", "ProductID": 858236, "SKU": "0406634348",
					 "Description": {"Colour": "Orange", "Width": 300, "Height": 200, "Depth": 210, "Weight": 0.6},
					 "Price": 21.67, "Quantity": 1}
				]
			},
			{
				"OrderID": "order104",
				"Product": [
					{"Product Name": "Bowler Hat", "ProductID": 858383, "SKU": "040657863",
					 "Description": {"Colour": "Purple", "Width": 300, "Height": 200, "Depth": 210, "Weight": 0.75},
					 "Price": 34.45, "Quantity": 4},
					{"Product Name": "Cloak", "ProductID": 345664, "SKU": "0406654603",
					 "Description": {"Colour": "Black", "Width": 30, "Height": 20, "Depth": 210, "Weight": 2},
					 "Price": 107.99, "Quantity": 1}
				]
			}
		]
	}
}`)

func mustParse(text string) any {
	value, err := Unmarshal([]byte(text))
	if err != nil {
		panic(err)
	}
	return value
}

// evaluate compiles and evaluates an expression, failing the test if either
// step reports an error.
func evaluate(t *testing.T, expression string, input any) any {
	t.Helper()
	expr, err := Compile(expression)
	if err != nil {
		t.Fatalf("%s: %v", expression, err)
	}
	result, err := expr.Evaluate(input, nil)
	if err != nil {
		t.Fatalf("%s: %v", expression, err)
	}
	return result
}

// assertJSON checks the JSON form of a result.
func assertJSON(t *testing.T, got any, expected string) {
	t.Helper()
	if describe(got) != expected {
		t.Errorf("expected %s, got %s", expected, describe(got))
	}
}

// assertEvaluates checks the JSON form of the result of an expression.
func assertEvaluates(t *testing.T, expression string, input any, expected string) {
	t.Helper()
	assertJSON(t, evaluate(t, expression, input), expected)
}

// assertFails checks that an expression reports the expected error code.
func assertFails(t *testing.T, expr *Expr, input any, code string) *Error {
	t.Helper()
	_, err := expr.Evaluate(input, nil)
	if err == nil {
		t.Fatalf("expected the error %s, got no error", code)
	}
	jsonataErr := asError(err)
	if jsonataErr == nil {
		t.Fatalf("expected the error %s, got %v", code, err)
	}
	if jsonataErr.Code != code {
		t.Errorf("expected the error %s, got %s (%v)", code, jsonataErr.Code, err)
	}
	return jsonataErr
}

func TestCloneFunction(t *testing.T) {
	// $clone() allows the library to play nicely with Node-RED. It is not
	// part of the JSONata standard.
	assertEvaluates(t, "$clone(foo)", testdata2, "undefined")
	assertEvaluates(t, "$clone({})", testdata2, "{}")
	assertEvaluates(t, `$clone({"a": 1})`, testdata2, `{"a":1}`)
}

func TestTransformWithOverriddenClone(t *testing.T) {
	expr, err := Compile(`Account ~> |Order|{"Product":"blah"},nomatch|`)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	if err := expr.RegisterFunction("clone", Function{Arity: 1, Call: func(_ *Context, args []any) (any, error) {
		count++
		return functionClone(args)
	}}); err != nil {
		t.Fatal(err)
	}
	result, err := expr.Evaluate(testdata2, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, result, `{"Account Name":"Firefly","Order":[{"OrderID":"order103","Product":"blah"},`+
		`{"OrderID":"order104","Product":"blah"}]}`)
	if count != 1 {
		t.Errorf("expected $clone to be called once, got %d", count)
	}
}

func TestTransformWithOverriddenCloneValue(t *testing.T) {
	expr, err := Compile(`( $clone := 5; $ ~> |Account.Order.Product|{"blah":"foo"}| )`)
	if err != nil {
		t.Fatal(err)
	}
	assertFails(t, expr, testdata2, "T2013")
}

func TestRegisterFunctionOverridesNow(t *testing.T) {
	expr, err := Compile("$now()")
	if err != nil {
		t.Fatal(err)
	}
	if err := expr.RegisterFunction("now", Function{Call: func(*Context, []any) (any, error) {
		return "time for tea", nil
	}}); err != nil {
		t.Fatal(err)
	}
	result, err := expr.Evaluate(testdata2, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, result, `"time for tea"`)
}

// squareRoot is a function written in Go, used by several of the tests.
var squareRoot = Function{Arity: 1, Call: func(_ *Context, args []any) (any, error) {
	value, _ := args[0].(float64)
	return math.Sqrt(value), nil
}}

func TestFunctionsWrittenInGo(t *testing.T) {
	t.Run("with a signature", func(t *testing.T) {
		expr, err := Compile("$map([1,4,9,16], $squareroot)")
		if err != nil {
			t.Fatal(err)
		}
		signed := squareRoot
		signed.Signature = "<n:n>"
		if err := expr.RegisterFunction("squareroot", signed); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(testdata2, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "[1,2,3,4]")
	})

	t.Run("without a signature", func(t *testing.T) {
		expr, err := Compile("$map([1,4,9,16], $squareroot)")
		if err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("squareroot", squareRoot); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(testdata2, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "[1,2,3,4]")
	})

	t.Run("bound with Assign", func(t *testing.T) {
		expr, err := Compile("$map([1,4,9,16], $squareroot)")
		if err != nil {
			t.Fatal(err)
		}
		fn, err := NewFunction(squareRoot)
		if err != nil {
			t.Fatal(err)
		}
		expr.Assign("squareroot", fn)
		result, err := expr.Evaluate(testdata2, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "[1,2,3,4]")
	})

	t.Run("filter", func(t *testing.T) {
		expr, err := Compile("$filter([1,4,9,16], $even)")
		if err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("even", Function{Arity: 1, Call: func(_ *Context, args []any) (any, error) {
			value, _ := args[0].(float64)
			return math.Mod(value, 2) == 0, nil
		}}); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(testdata2, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "[4,16]")
	})

	t.Run("sift", func(t *testing.T) {
		expr, err := Compile("$sift({'one': 1, 'four': 4, 'nine': 9, 'sixteen': 16}, $even)")
		if err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("even", Function{Arity: 1, Call: func(_ *Context, args []any) (any, error) {
			value, _ := args[0].(float64)
			return math.Mod(value, 2) == 0, nil
		}}); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(testdata2, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, `{"four":4,"sixteen":16}`)
	})

	t.Run("each", func(t *testing.T) {
		expr, err := Compile("$each({'one': 1, 'four': 4, 'nine': 9, 'sixteen': 16}, $squareroot)")
		if err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("squareroot", squareRoot); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(testdata2, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "[1,2,3,4]")
	})
}

func TestPartiallyApplyFunctionWrittenInGo(t *testing.T) {
	expr, err := Compile("(" +
		"  $firstn := $substr(?, 0, ?);" +
		"  $first5 := $firstn(?, 5);" +
		`  $first5("Hello World")` +
		")")
	if err != nil {
		t.Fatal(err)
	}
	if err := expr.RegisterFunction("substr", Function{Arity: 3, Call: func(_ *Context, args []any) (any, error) {
		str, _ := args[0].(string)
		start, _ := args[1].(float64)
		length, _ := args[2].(float64)
		return str[int(start) : int(start)+int(length)], nil
	}}); err != nil {
		t.Fatal(err)
	}
	result, err := expr.Evaluate(testdata2, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, result, `"Hello"`)
}

// repeatingLetters returns a matcher that matches the given number of
// contiguous occurrences of a character.
func repeatingLetters() Function {
	return Function{Arity: 2, Call: func(_ *Context, args []any) (any, error) {
		char, _ := argAt(args, 0).(string)
		repeat, _ := argAt(args, 1).(float64)
		chars := strings.Repeat(char, int(repeat))
		var match func(str string, offset int) any
		match = func(str string, offset int) any {
			pos := strings.Index(str[offset:], chars)
			if pos == -1 {
				return nil
			}
			pos += offset
			result := NewObject()
			result.Set("match", chars)
			result.Set("start", float64(pos))
			result.Set("end", float64(pos+len(chars)))
			result.Set("groups", NewArray())
			next, err := NewFunction(Function{Call: func(*Context, []any) (any, error) {
				return match(str, pos+len(chars)), nil
			}})
			if err != nil {
				return nil
			}
			result.Set("next", next)
			return result
		}
		return NewFunction(Function{Arity: 2, Call: func(_ *Context, args []any) (any, error) {
			str, _ := argAt(args, 0).(string)
			offset, _ := argAt(args, 1).(float64)
			return match(str, int(offset)), nil
		}})
	}}
}

func TestUserDefinedMatchers(t *testing.T) {
	const place = "LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH"
	cases := []struct {
		name       string
		expression string
		expected   string
	}{
		{"match", `$match('` + place + `', $repeatingLetters('L', 2))`,
			`[{"match":"LL","index":0,"groups":[]},{"match":"LL","index":10,"groups":[]},` +
				`{"match":"LL","index":18,"groups":[]},{"match":"LL","index":37,"groups":[]},` +
				`{"match":"LL","index":39,"groups":[]}]`},
		{"split", `$split('` + place + `', $repeatingLetters('L', 2))`,
			`["","ANFAIRPW","GWYNGY","GOGERYCHWYRNDROBW","","ANTYSILIOGOGOGOCH"]`},
		{"replace", `$replace('` + place + `', $repeatingLetters('L', 2), 'Ỻ')`,
			`"ỺANFAIRPWỺGWYNGYỺGOGERYCHWYRNDROBWỺỺANTYSILIOGOGOGOCH"`},
		{"contains", `$contains('` + place + `', $repeatingLetters('L', 4))`, "true"},
	}
	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			expr, err := Compile(testcase.expression)
			if err != nil {
				t.Fatal(err)
			}
			if err := expr.RegisterFunction("repeatingLetters", repeatingLetters()); err != nil {
				t.Fatal(err)
			}
			result, err := expr.Evaluate(nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			assertJSON(t, result, testcase.expected)
		})
	}
}

func TestHigherOrderFunctionsWrittenInGo(t *testing.T) {
	// doubles the result of applying the function it is given
	double := Function{Arity: 2, Call: func(ctx *Context, args []any) (any, error) {
		value, err := ctx.Invoke(args[1], args[0])
		if err != nil {
			return nil, err
		}
		number, _ := value.(float64)
		return 2 * number, nil
	}}

	t.Run("built-in function as an argument", func(t *testing.T) {
		expr, err := Compile("$myfunc([1,2,3], $sum)")
		if err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("myfunc", double); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "12")
	})

	t.Run("lambda as an argument", func(t *testing.T) {
		expr, err := Compile("$myfunc([1,2,3], λ($arr) { $arr[1] + $arr[2] })")
		if err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("myfunc", double); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "10")
	})

	t.Run("function written in Go as an argument", func(t *testing.T) {
		expr, err := Compile("$myfunc([1,2,3], $myfunc2)")
		if err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("myfunc", double); err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("myfunc2", Function{Arity: 1, Call: func(_ *Context, args []any) (any, error) {
			arr, _ := args[0].(*Array)
			value, _ := arr.Get(1).(float64)
			return 2 * value, nil
		}}); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "8")
	})

	t.Run("function returned from a function", func(t *testing.T) {
		expr, err := Compile(`(
			  $startsWithHello := $startsWith("Hello");
			  [$startsWithHello("Hello, Bob"), $startsWithHello("Goodbye, Bill")]
			)`)
		if err != nil {
			t.Fatal(err)
		}
		if err := expr.RegisterFunction("startsWith", Function{Arity: 1, Call: func(_ *Context, args []any) (any, error) {
			prefix, _ := args[0].(string)
			return NewFunction(Function{Arity: 1, Call: func(_ *Context, args []any) (any, error) {
				str, _ := args[0].(string)
				return strings.HasPrefix(str, prefix), nil
			}})
		}}); err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "[true,false]")
	})
}

func TestRegexLiterals(t *testing.T) {
	cases := []struct{ expression, expected string }{
		{`/ab/ ("ab")`, `{"match":"ab","start":0,"end":2,"groups":[]}`},
		{`/ab/ ()`, "undefined"},
		{`/ab+/ ("ababbabbcc")`, `{"match":"ab","start":0,"end":2,"groups":[]}`},
		{`/a(b+)/ ("ababbabbcc")`, `{"match":"ab","start":0,"end":2,"groups":["b"]}`},
		{`/a(b+)/ ("ababbabbcc").next()`, `{"match":"abb","start":2,"end":5,"groups":["bb"]}`},
		{`/a(b+)/ ("ababbabbcc").next().next()`, `{"match":"abb","start":5,"end":8,"groups":["bb"]}`},
		{`/a(b+)/ ("ababbabbcc").next().next().next()`, "undefined"},
		{`/a(b+)/i ("Ababbabbcc")`, `{"match":"Ab","start":0,"end":2,"groups":["b"]}`},
	}
	for _, testcase := range cases {
		t.Run(testcase.expression, func(t *testing.T) {
			result := evaluate(t, testcase.expression, nil)
			// the match object carries a function, which prints as an
			// empty string, so compare the members that matter
			if match, ok := result.(*Object); ok {
				match.Delete("next")
			}
			assertJSON(t, result, testcase.expected)
		})
	}
}

func TestInvalidRegexLiterals(t *testing.T) {
	cases := []struct {
		expression string
		code       string
		position   int
	}{
		{"//", "S0301", 1},
		{"/", "S0302", 1},
		{`/\/`, "S0302", 3},
		{`/\\\/`, "S0302", 5},
	}
	for _, testcase := range cases {
		t.Run(testcase.expression, func(t *testing.T) {
			_, err := Compile(testcase.expression)
			jsonataErr := asError(err)
			if jsonataErr == nil {
				t.Fatalf("expected the error %s, got %v", testcase.code, err)
			}
			if jsonataErr.Code != testcase.code || jsonataErr.Position != testcase.position {
				t.Errorf("expected %s at %d, got %s at %d",
					testcase.code, testcase.position, jsonataErr.Code, jsonataErr.Position)
			}
		})
	}
}

func TestMatchErrors(t *testing.T) {
	cases := []struct {
		expression string
		code       string
		index      int
		value      string
	}{
		{`$match("a, b, c, d", /ab/, -3)`, "D3040", 3, "-3"},
		{`$match("a, b, c, d", /ab/, null)`, "T0410", 3, "null"},
		{`$match("a, b, c, d", /ab/, "2")`, "T0410", 3, `"2"`},
		{`$match("a, b, c, d", "ab")`, "T0410", 2, `"ab"`},
		{`$match("a, b, c, d", true)`, "T0410", 2, "true"},
		{`$match(12345, 3)`, "T0410", 1, "12345"},
		{`$match(12345)`, "T0410", 1, "12345"},
	}
	for _, testcase := range cases {
		t.Run(testcase.expression, func(t *testing.T) {
			expr, err := Compile(testcase.expression)
			if err != nil {
				t.Fatal(err)
			}
			jsonataErr := assertFails(t, expr, nil, testcase.code)
			if jsonataErr.Position != 7 {
				t.Errorf("expected position 7, got %d", jsonataErr.Position)
			}
			if jsonataErr.Token != "match" {
				t.Errorf("expected the token match, got %v", jsonataErr.Token)
			}
			if jsonataErr.Index != testcase.index {
				t.Errorf("expected index %d, got %d", testcase.index, jsonataErr.Index)
			}
			if describe(jsonataErr.Value) != testcase.value {
				t.Errorf("expected value %s, got %s", testcase.value, describe(jsonataErr.Value))
			}
		})
	}
}

func TestObjectTraversalOrder(t *testing.T) {
	// A JSON object is an unordered list of key-value pairs, but this
	// implementation traverses the pairs in the order they were created.
	assertEvaluates(t, "foo.*[0]", testdata1, "42")
	assertEvaluates(t, "**[2]", testdata2, `"Firefly"`)
}

func TestPrototypeAccess(t *testing.T) {
	data := mustParse(`{"foo": {"bar": "baz"}}`)
	assertEvaluates(t, "foo.__proto__", data, "undefined")

	expr, err := Compile("foo.toString()")
	if err != nil {
		t.Fatal(err)
	}
	jsonataErr := assertFails(t, expr, data, "T1006")
	if jsonataErr.Position != 13 {
		t.Errorf("expected position 13, got %d", jsonataErr.Position)
	}

	assertEvaluates(t, `{} ~> | __proto__ | {"is_admin": true} |`, nil, "{}")
	assertEvaluates(t, `{} ~> | constructor | {"is_admin": true} |`, nil, "{}")
}

func TestPlatformSpecificResults(t *testing.T) {
	result := evaluate(t, "$sqrt(10) * $sqrt(10)", nil)
	value, ok := result.(float64)
	if !ok || math.Abs(value-10) > 1e-13 {
		t.Errorf("expected a value close to 10, got %v", result)
	}
}

func TestGuardrails(t *testing.T) {
	t.Run("stack overflow of a non-tail call", func(t *testing.T) {
		options := &Options{Timeout: time.Second, MaxDepth: 300}
		expr, err := CompileWithOptions("($inf := function($n){$n+$inf($n-1)};  $inf(5))", options)
		if err != nil {
			t.Fatal(err)
		}
		jsonataErr := assertFails(t, expr, nil, "D1011")
		if jsonataErr.Token != "inf" || jsonataErr.Position != 30 {
			t.Errorf("expected the token inf at 30, got %v at %d", jsonataErr.Token, jsonataErr.Position)
		}
	})

	t.Run("timeout of a tail call", func(t *testing.T) {
		options := &Options{Timeout: 200 * time.Millisecond, MaxDepth: 500}
		expr, err := CompileWithOptions("( $inf := function(){$inf()}; $inf())", options)
		if err != nil {
			t.Fatal(err)
		}
		jsonataErr := assertFails(t, expr, nil, "D1012")
		if jsonataErr.Token != "inf" {
			t.Errorf("expected the token inf, got %v", jsonataErr.Token)
		}
	})

	t.Run("timeout without a stack guardrail", func(t *testing.T) {
		options := &Options{Timeout: 200 * time.Millisecond}
		expr, err := CompileWithOptions("( $inf := function(){$inf()}; $inf())", options)
		if err != nil {
			t.Fatal(err)
		}
		assertFails(t, expr, nil, "D1012")
	})

	ackermann := func(m, n int) string {
		return `(
			$ack := function($m, $n) {
				$m = 0 ? $n + 1 :
				$n = 0 ? $ack($m - 1, 1) :
				$ack($m - 1, $ack($m, $n - 1))
			};
			$ack(` + describe(float64(m)) + `, ` + describe(float64(n)) + `)
		)`
	}

	t.Run("small parameters of the Ackermann function", func(t *testing.T) {
		options := &Options{Timeout: 10 * time.Second, MaxDepth: 500}
		expr, err := CompileWithOptions(ackermann(3, 4), options)
		if err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "125")
	})

	t.Run("larger parameters of the Ackermann function", func(t *testing.T) {
		options := &Options{MaxDepth: 500}
		expr, err := CompileWithOptions(ackermann(4, 4), options)
		if err != nil {
			t.Fatal(err)
		}
		jsonataErr := assertFails(t, expr, nil, "D1011")
		if jsonataErr.Token != "ack" {
			t.Errorf("expected the token ack, got %v", jsonataErr.Token)
		}
	})

	t.Run("sequence length", func(t *testing.T) {
		for _, expression := range []string{
			"[0..1001]",
			"[0..100].([0..100]) ~> count()",
			"$append([0..600], [0..600]) ~> $count()",
		} {
			expr, err := CompileWithOptions(expression, &Options{MaxSequenceLength: 1000})
			if err != nil {
				t.Fatal(err)
			}
			assertFails(t, expr, nil, "D2015")
		}
	})
}

func TestInvalidObjectCreation(t *testing.T) {
	for _, expression := range []string{
		`($lambda = {"_jsonata_lambda": true}; $lambda())`,
		`($fn = {"_jsonata_function": true}; $fn())`,
	} {
		expr, err := Compile(expression)
		if err != nil {
			t.Fatal(err)
		}
		assertFails(t, expr, nil, "D1013")
	}
}

func TestExpressionWithSyntaxErrorsCannotBeEvaluated(t *testing.T) {
	expr, err := CompileWithOptions("a.b[", &Options{Recover: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(expr.Errors()) == 0 {
		t.Fatal("expected the recorded errors of the expression")
	}
	assertFails(t, expr, nil, "S0500")
}

func TestBindings(t *testing.T) {
	expr, err := Compile("$x + $y.z")
	if err != nil {
		t.Fatal(err)
	}
	result, err := expr.Evaluate(nil, map[string]any{
		"x": float64(1),
		"y": mustParse(`{"z": 2}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, result, "3")
}

func TestTimestampIsFixedWithinAnEvaluation(t *testing.T) {
	assertEvaluates(t, `{"now": $millis(), "delay": $sum([1..10000]), "later": $millis()}.(now = later)`,
		nil, "true")
}

func TestMillisAdvancesBetweenEvaluations(t *testing.T) {
	expr, err := Compile("$millis()")
	if err != nil {
		t.Fatal(err)
	}
	first, err := expr.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	second, err := expr.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Errorf("expected the timestamp to advance, got %v twice", first)
	}
}

func TestNowFormats(t *testing.T) {
	result := evaluate(t, "$now()", nil)
	text, _ := result.(string)
	if len(text) != 24 || text[4] != '-' || text[10] != 'T' || !strings.HasSuffix(text, "Z") {
		t.Errorf("expected an ISO 8601 timestamp, got %q", text)
	}
	result = evaluate(t, "$now('[h]:[m01][P] [z]', '-0500')", nil)
	text, _ = result.(string)
	if !strings.HasSuffix(text, "GMT-05:00") {
		t.Errorf("expected a timestamp in GMT-05:00, got %q", text)
	}
}

func TestRandom(t *testing.T) {
	result := evaluate(t, "$random()", nil)
	value, ok := result.(float64)
	if !ok || value < 0 || value >= 1 {
		t.Errorf("expected a number between 0 and 1, got %v", result)
	}
	assertEvaluates(t, "$random() = $random()", nil, "false")
}
