package jsonata

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"sync"
	"testing"
)

// These tests are the ones of the original's implementation test file that are
// not covered by the language neutral test suite: they exercise the parts of the
// library that a host language provides, such as functions the host registers,
// the guardrails that limit an evaluation, and the values a host's own objects
// produce.

var (
	// implementationData1 is the input document of the tests that rely on the
	// order in which a host language traverses an object.
	implementationData1 = &Object{}
	// implementationData2 is the input document of the tests of this file.
	implementationData2 Value
)

func init() {
	blah := &Array{Items: []Value{
		objectValue("baz", objectValue("fud", "hello")),
		objectValue("baz", objectValue("fud", "world")),
		objectValue("bazz", "gotcha"),
	}}
	implementationData1 = objectValue("foo", objectValue("bar", float64(42), "blah", blah, "blah.baz", "here"))
	implementationData1.Set("bar", float64(98))

	implementationData2 = ParseMustCompile(`{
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
    }`)
}

// mustCompile compiles an expression that the test knows to be sound.
func mustCompile(expr string) *Expr {
	return MustCompile(expr, nil)
}

// objectValue builds an object from alternating names and values.
func objectValue(name string, first Value, rest ...Value) *Object {
	obj := NewObject()
	obj.Set(name, first)
	for i := 0; i+1 < len(rest); i += 2 {
		if name, ok := rest[i].(string); ok {
			obj.Set(name, rest[i+1])
		}
	}
	return obj
}

// arrayValue builds an array of the given values.
func arrayValue(items ...Value) *Array {
	return &Array{Items: items}
}

// ParseMustCompile parses a JSON document that the tests know to be sound.
func ParseMustCompile(text string) Value {
	value, err := ParseJSON([]byte(text))
	if err != nil {
		panic(err)
	}
	return value
}

// expectResult compiles and evaluates an expression, and reports whether the
// result matches the expected value.
func expectResult(t *testing.T, expr string, input Value, expected Value) {
	t.Helper()
	result, err := mustCompile(expr).Evaluate(input, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isDeepEqual(result, expected) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
}

// expectError compiles and evaluates an expression, and reports whether the
// error it fails with carries the given members.
func expectError(t *testing.T, expr string, input Value, options *Options, expected map[string]Value) {
	t.Helper()
	compiled, err := Compile(expr, options)
	if err != nil {
		checkErrorMembers(t, err.(*Error), expected)
		return
	}
	_, evalErr := compiled.Evaluate(input, nil)
	if evalErr == nil {
		t.Fatal("expected an error")
	}
	jsonataErr, ok := evalErr.(*Error)
	if !ok {
		t.Fatalf("expected a JSONata error, got %v", evalErr)
	}
	for name, value := range expected {
		var got Value
		switch name {
		case "code":
			got = jsonataErr.Code
		case "token":
			got = jsonataErr.Token
		case "value":
			got = jsonataErr.Value
		case "position":
			if jsonataErr.Position == nil {
				continue
			}
			got = float64(*jsonataErr.Position)
		case "index":
			if jsonataErr.Index == nil {
				continue
			}
			got = float64(*jsonataErr.Index)
		default:
			t.Fatalf("unexpected error member %s", name)
		}
		if !isDeepEqual(got, value) {
			t.Fatalf("expected error member %s = %v, got %v", name, value, got)
		}
	}
}

// The functions with side effects: $millis and $now report the timestamp of an
// evaluation, and $random a pseudo random number.

func TestMillisIsConstantWithinAnExpression(t *testing.T) {
	expectResult(t, `{"now": $millis(), "delay": $sum([1..10000]), "later": $millis()}.(now = later)`,
		implementationData2, true)
}

func TestMillisAdvancesBetweenEvaluations(t *testing.T) {
	expr := mustCompile("($sum([1..10000]); $millis())")
	first, err := expr.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := expr.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatalf("expected $millis() to advance, got %v twice", first)
	}
}

func TestMillisIsAMillisecondTimestamp(t *testing.T) {
	result, err := Compile("$millis()", nil).Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	// the 27th of September 2016, the first commit to JSONata
	if result.(float64) < 1474934400000 {
		t.Fatalf("expected a timestamp after 2016, got %v", result)
	}
}

func TestNowMatchesTheISO8601Pattern(t *testing.T) {
	re := regexp.MustCompile(`^\d\d\d\d-\d\d-\d\dT\d\d:\d\d:\d\d.\d\d\dZ$`)
	for _, test := range []struct {
		expr    string
		pattern *regexp.Regexp
	}{
		{"$now()", re},
		{"$now('[h]:[M01][P] [z]')", regexp.MustCompile(`^\d?\d:\d\d[ap]m GMT\+00:00$`)},
		{"$now('[h]:[M01][P] [z]', '-0500')", regexp.MustCompile(`^\d?\d:\d\d[ap]m GMT-05:00$`)},
	} {
		result, err := Compile(test.expr, nil).Evaluate(implementationData2, nil)
		if err != nil {
			t.Fatalf("%s: %v", test.expr, err)
		}
		if !test.pattern.MatchString(result.(string)) {
			t.Fatalf("%s: %q does not match the expected pattern", test.expr, result)
		}
	}
}

func TestNowIsConstantWithinAnExpression(t *testing.T) {
	expectResult(t, `{"now": $now(), "delay": $sum([1..10000]), "later": $now()}.(now = later)`,
		implementationData2, true)
}

func TestRandomIsBetweenZeroAndOne(t *testing.T) {
	for i := 0; i < 100; i++ {
		result, err := Compile("$random()", nil).Evaluate(implementationData2, nil)
		if err != nil {
			t.Fatal(err)
		}
		value := result.(float64)
		if value < 0 || value >= 1 {
			t.Fatalf("expected a value in [0, 1), got %v", value)
		}
	}
}

// An object is an unordered set of members; these tests rely on the order in
// which the host traverses them.

func TestObjectTraversalWildcard(t *testing.T) {
	expectResult(t, "foo.*[0]", implementationData1, float64(42))
}

func TestObjectTraversalDescendants(t *testing.T) {
	expectResult(t, "**[2]", implementationData2, "Firefly")
}

// The $clone function, which is not part of the JSONata standard.

func TestCloneUndefined(t *testing.T) {
	compiled := mustCompile("$clone(foo)")
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isUndefined(result) {
		t.Fatalf("expected an undefined result, got %v", result)
	}
}

func TestCloneEmptyObject(t *testing.T) {
	expectResult(t, "$clone({})", implementationData2, NewObject())
}

func TestCloneObject(t *testing.T) {
	expectResult(t, `$clone({"a": 1})`, implementationData2, objectValue("a", float64(1)))
}

func TestTransformWithOverriddenClone(t *testing.T) {
	compiled := mustCompile(`Account ~> |Order|{"Product":"blah"},nomatch|`)
	calls := 0
	compiled.RegisterFunction("clone", func(focus *Focus, args []Value) (Value, error) {
		calls++
		return ParseMustCompile(stringify(args[0], cliReplacer, "")), nil
	})
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	expected := ParseMustCompile(`{"Account Name": "Firefly", "Order": [
        {"OrderID": "order103", "Product": "blah"},
        {"OrderID": "order104", "Product": "blah"}
    ]}`)
	if !isDeepEqual(result, expected) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
	if calls != 1 {
		t.Fatalf("expected the overridden $clone to be called once, got %d calls", calls)
	}
}

func TestTransformWithCloneThatIsNotAFunction(t *testing.T) {
	expectError(t, `( $clone := 5; $ ~> |Account.Order.Product|{"blah":"foo"}| )`, implementationData2, nil,
		map[string]Value{"code": "T2013"})
}

// Functions the host registers, and the values the host's own objects produce.

func TestOverrideNow(t *testing.T) {
	compiled := mustCompile("$now()")
	compiled.RegisterFunction("now", func(focus *Focus, args []Value) (Value, error) {
		return "time for tea", nil
	})
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != "time for tea" {
		t.Fatalf("expected %q, got %v", "time for tea", result)
	}
}

func TestRegisteredFunctionWithSignature(t *testing.T) {
	compiled := mustCompile("$map([1,4,9,16], $squareroot)")
	compiled.RegisterFunction("squareroot", func(focus *Focus, args []Value) (Value, error) {
		return math.Sqrt(argAt(args, 0).(float64)), nil
	}, "<n:n>")
	expectResult(t, "$map([1,4,9,16], $squareroot)", implementationData2, arrayValue(float64(1), float64(2), float64(3), float64(4)))
}

func TestRegisteredFunctionWithoutSignature(t *testing.T) {
	compiled := mustCompile("$map([1,4,9,16], $squareroot)")
	compiled.RegisterFunction("squareroot", func(focus *Focus, args []Value) (Value, error) {
		return math.Sqrt(argAt(args, 0).(float64)), nil
	})
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isDeepEqual(result, arrayValue(float64(1), float64(2), float64(3), float64(4))) {
		t.Fatalf("expected [1 2 3 4], got %v", result)
	}
}

func TestAssignedFunction(t *testing.T) {
	compiled := mustCompile("$map([1,4,9,16], $squareroot)")
	compiled.Assign("squareroot", defineFunction(func(focus *Focus, args []Value) (Value, error) {
		return math.Sqrt(argAt(args, 0).(float64)), nil
	}, "", nil))
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isDeepEqual(result, arrayValue(float64(1), float64(2), float64(3), float64(4))) {
		t.Fatalf("expected [1 2 3 4], got %v", result)
	}
}

func TestFilterWithAssignedFunction(t *testing.T) {
	compiled := mustCompile("$filter([1,4,9,16], $even)")
	compiled.Assign("even", evenFunction())
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isDeepEqual(result, arrayValue(float64(4), float64(16))) {
		t.Fatalf("expected [4 16], got %v", result)
	}
}

func TestSiftWithAssignedFunction(t *testing.T) {
	compiled := mustCompile(`$sift({'one': 1, 'four': 4, 'nine': 9, 'sixteen': 16}, $even)`)
	compiled.Assign("even", evenFunction())
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	expected := objectValue("four", float64(4), "sixteen", float64(16))
	if !isDeepEqual(result, expected) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
}

func TestEachWithAssignedFunction(t *testing.T) {
	compiled := mustCompile(`$each({'one': 1, 'four': 4, 'nine': 9, 'sixteen': 16}, $squareroot)`)
	compiled.Assign("squareroot", squarerootFunction())
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isDeepEqual(result, arrayValue(float64(1), float64(2), float64(3), float64(4))) {
		t.Fatalf("expected [1 2 3 4], got %v", result)
	}
}

func TestPartiallyAppliedAssignedFunction(t *testing.T) {
	expr := "(" +
		"  $firstn := $substr(?, 0, ?);" +
		"  $first5 := $firstn(?, 5);" +
		`$first5("Hello World")` +
		")"
	compiled := mustCompile(expr)
	compiled.Assign("substr", defineFunction(func(focus *Focus, args []Value) (Value, error) {
		return jsSubstring(argAt(args, 0).(string), int(argAt(args, 1).(float64)), int(argAt(args, 2).(float64))), nil
	}, "", nil))
	result, err := compiled.Evaluate(implementationData2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != "Hello" {
		t.Fatalf("expected %q, got %v", "Hello", result)
	}
}

// evenFunction returns the function the filter tests of the original bind, which
// reports whether a number is even.
func evenFunction() *Function {
	return defineFunction(func(focus *Focus, args []Value) (Value, error) {
		return math.Mod(argAt(args, 0).(float64), 2) == 0, nil
	}, "", nil)
}

// squarerootFunction returns the function the mapping tests of the original bind.
func squarerootFunction() *Function {
	return defineFunction(func(focus *Focus, args []Value) (Value, error) {
		return math.Sqrt(argAt(args, 0).(float64)), nil
	}, "", nil)
}

// repeatingLetters returns the matcher function the original's matcher tests
// bind, which matches contiguous occurrences of a character.
func repeatingLetters(char string, repeat int) *Function {
	return defineFunction(func(focus *Focus, args []Value) (Value, error) {
		chars := strings.Repeat(char, repeat)
		str := argAt(args, 0).(string)
		var match func(str string, offset int) *Function
		match = func(str string, offset int) *Function {
			return defineFunction(func(focus *Focus, args []Value) (Value, error) {
				pos := strings.Index(str[offset:], chars)
				if pos < 0 {
					return Undefined{}, nil
				}
				pos += offset
				return matcherResult(chars, float64(pos), float64(pos+len(chars)), arrayValue(), match(str, pos+len(chars))), nil
			}, "", nil)
		}
		return match(str, 0), nil
	}, "<s:f>", nil)
}

// matcherResult builds the structure a matcher function returns for a match,
// with the function that finds the next one.
func matcherResult(match string, start, end float64, groups *Array, next *Function) *Object {
	obj := NewObject()
	obj.Set("match", match)
	obj.Set("start", start)
	obj.Set("end", end)
	obj.Set("groups", groups)
	obj.Set("next", next)
	return obj
}

func TestMatchWithCustomMatcher(t *testing.T) {
	compiled := mustCompile("$match('LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH', $repeatingLetters('L', 2))")
	compiled.RegisterFunction("repeatingLetters", repeatingLetters)
	result, err := compiled.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	expected := ParseMustCompile(`[
        {"match": "LL", "index": 0, "groups": []},
        {"match": "LL", "index": 10, "groups": []},
        {"match": "LL", "index": 18, "groups": []},
        {"match": "LL", "index": 37, "groups": []},
        {"match": "LL", "index": 39, "groups": []}
    ]`)
	if !isDeepEqual(result, expected) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
}

func TestSplitWithCustomMatcher(t *testing.T) {
	compiled := mustCompile("$split('LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH', $repeatingLetters('L', 2))")
	compiled.RegisterFunction("repeatingLetters", repeatingLetters)
	result, err := compiled.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	expected := arrayValue("", "ANFAIRPW", "GWYNGY", "GOGERYCHWYRNDROBW", "", "ANTYSILIOGOGOGOCH")
	if !isDeepEqual(result, expected) {
		t.Fatalf("expected %v, got %v", expected, result)
	}
}

func TestReplaceWithCustomMatcher(t *testing.T) {
	compiled := mustCompile("$replace('LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH', $repeatingLetters('L', 2), 'Ỻ')")
	compiled.RegisterFunction("repeatingLetters", repeatingLetters)
	result, err := compiled.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != "ỺANFAIRPWỺGWYNGYỺGOGERYCHWYRNDROBWỺỺANTYSILIOGOGOGOCH" {
		t.Fatalf("unexpected result %v", result)
	}
}

func TestContainsWithCustomMatcher(t *testing.T) {
	compiled := mustCompile("$contains('LLANFAIRPWLLGWYNGYLLGOGERYCHWYRNDROBWLLLLANTYSILIOGOGOGOCH', $repeatingLetters('L', 4))")
	compiled.RegisterFunction("repeatingLetters", repeatingLetters)
	result, err := compiled.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != true {
		t.Fatalf("expected true, got %v", result)
	}
}

// Functions that a host defines can take functions as arguments, and return
// them.

func TestHigherOrderFunctionInvokesItsArgument(t *testing.T) {
	compiled := mustCompile("$myfunc([1,2,3], $sum)")
	compiled.RegisterFunction("myfunc", func(focus *Focus, args []Value) (Value, error) {
		result, err := focus.invoke(argAt(args, 1).(*Function), []Value{argAt(args, 0)})
		if err != nil {
			return nil, err
		}
		return 2 * result.(float64), nil
	})
	expectResult(t, "$myfunc([1,2,3], $sum)", nil, float64(12))
}

func TestHigherOrderFunctionInvokesALambdaArgument(t *testing.T) {
	compiled := mustCompile("$myfunc([1,2,3], λ($arr) { $arr[1] + $arr[2] })")
	compiled.RegisterFunction("myfunc", func(focus *Focus, args []Value) (Value, error) {
		result, err := focus.invoke(argAt(args, 1).(*Function), []Value{argAt(args, 0)})
		if err != nil {
			return nil, err
		}
		return 2 * result.(float64), nil
	})
	result, err := compiled.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != float64(10) {
		t.Fatalf("expected 10, got %v", result)
	}
}

func TestHigherOrderFunctionInvokesARegisteredFunction(t *testing.T) {
	compiled := mustCompile("$myfunc([1,2,3], $myfunc2)")
	compiled.RegisterFunction("myfunc", func(focus *Focus, args []Value) (Value, error) {
		result, err := focus.invoke(argAt(args, 1).(*Function), []Value{argAt(args, 0)})
		if err != nil {
			return nil, err
		}
		return 2 * result.(float64), nil
	})
	compiled.RegisterFunction("myfunc2", func(focus *Focus, args []Value) (Value, error) {
		return 2 * argAt(args, 0).(*Array).Items[1].(float64), nil
	})
	result, err := compiled.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != float64(8) {
		t.Fatalf("expected 8, got %v", result)
	}
}

func TestRegisteredFunctionReturnsAFunction(t *testing.T) {
	compiled := mustCompile(`
        (
          $startsWithHello := $startsWith("Hello");
          [$startsWithHello("Hello, Bob"), $startsWithHello("Goodbye, Bill")]
        )`)
	compiled.RegisterFunction("startsWith", func(focus *Focus, args []Value) (Value, error) {
		prefix := argAt(args, 0).(string)
		return defineFunction(func(focus *Focus, args []Value) (Value, error) {
			return strings.HasPrefix(argAt(args, 0).(string), prefix), nil
		}, "", nil), nil
	})
	result, err := compiled.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isDeepEqual(result, arrayValue(true, false)) {
		t.Fatalf("expected [true false], got %v", result)
	}
}

// A host's own exceptions, rethrown by a registered function, are reported as
// the host's failure rather than as a JSONata error.

func TestRegisteredFunctionFailsWithAHostError(t *testing.T) {
	compiled := mustCompile("$throwHostError()")
	compiled.RegisterFunction("throwHostError", func(focus *Focus, args []Value) (Value, error) {
		return nil, fmt.Errorf("here is my message")
	})
	_, err := compiled.Evaluate(NewObject(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if isJSONataError(err) {
		t.Fatalf("expected the host's error, got a JSONata error: %v", err)
	}
	if err.Error() != "here is my message" {
		t.Fatalf("expected the host's message, got %v", err)
	}
}

// Regular expression literals, and the match structure they produce.

func TestRegexLiteralCall(t *testing.T) {
	expectResult(t, `/ab/ ("ab")`, nil, ParseMustCompile(`{"match": "ab", "start": 0, "end": 2, "groups": []}`))
	result, err := Compile(`/ab/ ()`, nil).Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isUndefined(result) {
		t.Fatalf("expected an undefined result, got %v", result)
	}
}

func TestRegexLiteralMatchAndNext(t *testing.T) {
	expectResult(t, `/ab+/ ("ababbabbcc")`, nil, ParseMustCompile(`{"match": "ab", "start": 0, "end": 2, "groups": []}`))
	expectResult(t, `/a(b+)/ ("ababbabbcc")`, nil, ParseMustCompile(`{"match": "ab", "start": 0, "end": 2, "groups": ["b"]}`))
	expectResult(t, `/a(b+)/ ("ababbabbcc").next()`, nil, ParseMustCompile(`{"match": "abb", "start": 2, "end": 5, "groups": ["bb"]}`))
	expectResult(t, `/a(b+)/ ("ababbabbcc").next().next()`, nil, ParseMustCompile(`{"match": "abb", "start": 5, "end": 8, "groups": ["bb"]}`))
	result, err := Compile(`/a(b+)/ ("ababbabbcc").next().next().next()`, nil).Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isUndefined(result) {
		t.Fatalf("expected an undefined result, got %v", result)
	}
	expectResult(t, `/a(b+)/i ("Ababbabbcc")`, nil, ParseMustCompile(`{"match": "Ab", "start": 0, "end": 2, "groups": ["b"]}`))
}

func TestEmptyRegex(t *testing.T) {
	expectError(t, "//", nil, nil, map[string]Value{"code": "S0301", "position": float64(1)})
	expectError(t, "/", nil, nil, map[string]Value{"code": "S0302", "position": float64(1)})
	expectError(t, `/\/`, nil, nil, map[string]Value{"code": "S0302", "position": float64(3)})
	expectError(t, `/\\\/`, nil, nil, map[string]Value{"code": "S0302", "position": float64(5)})
}

func TestMatchWithARegex(t *testing.T) {
	expectResult(t, `$match("test escape \\", /\\/)`, nil, ParseMustCompile(`{"match": "\\", "index": 12, "groups": []}`))
	expectResult(t, `$match("ababbabbcc",/ab/)`, nil, ParseMustCompile(`[
        {"match": "ab", "index": 0, "groups": []},
        {"match": "ab", "index": 2, "groups": []},
        {"match": "ab", "index": 5, "groups": []}
    ]`))
	expectResult(t, `$match("ababbabbcc",/a(b+)/)`, nil, ParseMustCompile(`[
        {"match": "ab", "index": 0, "groups": ["b"]},
        {"match": "abb", "index": 2, "groups": ["bb"]},
        {"match": "abb", "index": 5, "groups": ["bb"]}
    ]`))
	expectResult(t, `$match("ababbabbcc",/a(b+)/, 1)`, nil, ParseMustCompile(`{"match": "ab", "index": 0, "groups": ["b"]}`))
	result, err := Compile(`$match("ababbabbcc",/a(b+)/, 0)`, nil).Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isUndefined(result) {
		t.Fatalf("expected an undefined result, got %v", result)
	}
	result, err = Compile("$match(nothing,/a(xb+)/)", nil).Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isUndefined(result) {
		t.Fatalf("expected an undefined result, got %v", result)
	}
	result, err = Compile(`$match("ababbabbcc",/a(xb+)/)`, nil).Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isUndefined(result) {
		t.Fatalf("expected an undefined result, got %v", result)
	}
}

func TestMatchRejectsInvalidArguments(t *testing.T) {
	expectError(t, `$match("a, b, c, d", /ab/, -3)`, nil, nil,
		map[string]Value{"code": "D3040", "token": "match", "position": float64(7), "index": float64(3), "value": float64(-3)})
	expectError(t, `$match("a, b, c, d", /ab/, null)`, nil, nil,
		map[string]Value{"code": "T0410", "token": "match", "position": float64(7), "index": float64(3), "value": nil})
	expectError(t, `$match("a, b, c, d", /ab/, "2")`, nil, nil,
		map[string]Value{"code": "T0410", "token": "match", "position": float64(7), "index": float64(3), "value": "2"})
	expectError(t, `$match("a, b, c, d", "ab")`, nil, nil,
		map[string]Value{"code": "T0410", "token": "match", "position": float64(7), "index": float64(2), "value": "ab"})
	expectError(t, `$match("a, b, c, d", true)`, nil, nil,
		map[string]Value{"code": "T0410", "token": "match", "position": float64(7), "index": float64(2), "value": true})
	expectError(t, `$match(12345, 3)`, nil, nil,
		map[string]Value{"code": "T0410", "token": "match", "position": float64(7), "index": float64(1), "value": float64(12345)})
	expectError(t, `$match(12345)`, nil, nil,
		map[string]Value{"code": "T0410", "token": "match", "position": float64(7), "index": float64(1)})
}

// Expressions that try to reach, or to change, the members that the host's own
// objects carry.

func TestPrototypeAccess(t *testing.T) {
	data := ParseMustCompile(`{"foo": {"bar": "baz"}}`)
	result, err := Compile("foo.__proto__", nil).Evaluate(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isUndefined(result) {
		t.Fatalf("expected an undefined result, got %v", result)
	}
	expectError(t, "foo.toString()", data, nil, map[string]Value{"code": "T1006", "position": float64(13)})
}

func TestPrototypePollution(t *testing.T) {
	result, err := Compile(`{} ~> | __proto__ | {"is_admin": true} |`, nil).Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isDeepEqual(result, NewObject()) {
		t.Fatalf("expected an empty object, got %v", result)
	}
	expectError(t, `{} ~> | __lookupGetter__("__proto__")() | {"is_admin": true} |`, nil, nil,
		map[string]Value{"code": "T1006", "position": float64(25)})
	result, err = Compile(`{} ~> | constructor | {"is_admin": true} |`, nil).Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !isDeepEqual(result, NewObject()) {
		t.Fatalf("expected an empty object, got %v", result)
	}
}

// The guardrails that keep a runaway expression in check.

func TestStackOverflowNonTailCall(t *testing.T) {
	expectError(t, "($inf := function($n){$n+$inf($n-1)};  $inf(5))", nil,
		&Options{Timeout: 1000, Stack: 300},
		map[string]Value{"code": "D1011", "token": "inf", "position": float64(30)})
}

func TestStackOverflowTailCall(t *testing.T) {
	expectError(t, "( $inf := function(){$inf()}; $inf())", nil,
		&Options{Timeout: 1000, Stack: 500},
		map[string]Value{"code": "D1012", "token": "inf"})
	expectError(t, "( $inf := function(){$inf()}; $inf())", nil,
		&Options{Timeout: 1000},
		map[string]Value{"code": "D1012", "token": "inf"})
}

// ackermann builds the Ackermann function expression with the given parameters.
func ackermann(m, n int) string {
	return fmt.Sprintf(`
        (
            $ack := function($m, $n) {
                $m = 0 ? $n + 1 :
                $n = 0 ? $ack($m - 1, 1) :
                $ack($m - 1, $ack($m, $n - 1))
            };

            $ack(%d, %d)
        )`, m, n)
}

func TestGuardrailsOnAckermann(t *testing.T) {
	expectResult(t, ackermann(3, 4), nil, float64(125))
	expectError(t, ackermann(4, 4), nil, &Options{Stack: 500},
		map[string]Value{"code": "D1011", "token": "ack"})
}

func TestGuardrailOnSequenceLength(t *testing.T) {
	expectError(t, "[0..1001]", nil, &Options{Sequence: 1000}, map[string]Value{"code": "D2015"})
	expectError(t, "[0..100].([0..100]) ~> count()", nil, &Options{Sequence: 1000}, map[string]Value{"code": "D2015"})
	expectError(t, "$append([0..600], [0..600]) ~> $count()", nil, &Options{Sequence: 1000}, map[string]Value{"code": "D2015"})
}

func TestInvalidObjectCreation(t *testing.T) {
	expectError(t, `($lambda = {"_jsonata_lambda": true}; $lambda())`, nil, nil,
		map[string]Value{"code": "D1013"})
	expectError(t, `($fn = {"_jsonata_function": true}; $fn())`, nil, nil,
		map[string]Value{"code": "D1013"})
}

// The callback the library calls when it creates a frame.

func TestFramePushCallback(t *testing.T) {
	compiled := mustCompile("( )")
	count := 0
	compiled.SetFramePush(func(parent *Frame, frame *Frame) {
		if parent == frame {
			t.Errorf("the parent frame is the new frame")
		}
		count++
	})
	if _, err := compiled.Evaluate(nil, nil); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected the callback to be called twice, got %d calls", count)
	}
}

// A compiled expression can be evaluated concurrently.

func TestConcurrentEvaluation(t *testing.T) {
	expression := `
        {
            "id": $$.id,
            "delayed": $slow($$.id)
        }`
	compiled := mustCompile(expression)
	compiled.RegisterFunction("slow", func(focus *Focus, args []Value) (Value, error) {
		id := argAt(args, 0).(string)
		return "done:" + id, nil
	}, "<s:s>")

	inputs := []Value{objectValue("id", "a"), objectValue("id", "b"), objectValue("id", "c")}
	results := make([]Value, len(inputs))
	var wg sync.WaitGroup
	for i, input := range inputs {
		wg.Add(1)
		go func(i int, input Value) {
			defer wg.Done()
			result, err := compiled.Evaluate(input, nil)
			if err != nil {
				t.Errorf("evaluation %d: %v", i, err)
				return
			}
			results[i] = result
		}(i, input)
	}
	wg.Wait()
	for i, result := range results {
		expected := objectValue("id", inputs[i].(*Object).val("id"), "delayed", "done:"+inputs[i].(*Object).val("id"))
		if !isDeepEqual(result, expected) {
			t.Fatalf("evaluation %d: expected %v, got %v", i, expected, result)
		}
	}
}

// A host can replace the engine that compiles the regular expressions of an
// expression.

// regexSpy records the content the engine is asked to compile, and the input it
// is asked to match.
type regexSpy struct {
	engine  *RegexEngine
	content string
	input   string
}

func TestPluggableRegexEngine(t *testing.T) {
	var spy regexSpy
	engine := RegexEngine(func(re *Regex) (RegexMatcher, error) {
		spy.content = re.Source + "/" + re.Flags
		matcher := &spyMatcher{}
		return matcher, nil
	})
	compiled := mustCompile(`$replace("foo", /bar/, "baaz")`)
	compiled.SetRegexEngine(engine)
	if _, err := compiled.Evaluate(nil, nil); err != nil {
		t.Fatal(err)
	}
	if spy.content != "bar/g" {
		t.Fatalf("expected the engine to compile /bar/g, got %s", spy.content)
	}
}

// spyMatcher is a matcher that never matches, and records the input it is given.
type spyMatcher struct{}

func (m *spyMatcher) Exec(s string, from int) *RegexMatch {
	return nil
}

// A host's engine can reject a regular expression before it is used.

func TestRegexEngineRejectsARegex(t *testing.T) {
	engine := RegexEngine(func(re *Regex) (RegexMatcher, error) {
		if strings.Contains(re.Source, "(a+)+") {
			err := newError("U1001")
			err.set("value", re)
			err.set("message", "Rejecting regex (potential ReDoS): "+re.Source)
			return nil, err
		}
		return defaultRegexEngine(re)
	})
	safe := mustCompile("$contains(data, /^a+$/)")
	safe.SetRegexEngine(engine)
	result, err := safe.Evaluate(ParseMustCompile(`{"data": "aaaaaaaaaaaaaaa"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != true {
		t.Fatalf("expected true, got %v", result)
	}
	unsafe := mustCompile("$contains(data, /^(a+)+$/)")
	unsafe.SetRegexEngine(engine)
	if _, err := unsafe.Evaluate(ParseMustCompile(`{"data": "aaaaaaaaaaaaaaa"}`), nil); err == nil {
		t.Fatal("expected the engine to reject the regex")
	} else if e, ok := err.(*Error); !ok || e.Code != "U1001" {
		t.Fatalf("expected error U1001, got %v", err)
	}
}
