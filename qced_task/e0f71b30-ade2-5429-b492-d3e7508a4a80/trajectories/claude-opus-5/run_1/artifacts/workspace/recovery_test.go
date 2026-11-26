package jsonata

import "testing"

// The tests in this file check the syntax tree and the recorded errors of
// expressions compiled in recovery mode.

// normalize renders a value as JSON and reads it back, so that trees that
// hold errors and functions can be compared with the expected structure.
func normalize(t *testing.T, value any) any {
	t.Helper()
	data, defined, err := Marshal(value)
	if err != nil {
		t.Fatalf("cannot render the value: %v", err)
	}
	if !defined {
		return nil
	}
	parsed, err := Unmarshal(data)
	if err != nil {
		t.Fatalf("cannot read the value back: %v", err)
	}
	return parsed
}

// assertStructure compares a value with the structure described by a JSON
// document, ignoring the order of the members of an object.
func assertStructure(t *testing.T, got any, expected string) {
	t.Helper()
	want, err := Unmarshal([]byte(expected))
	if err != nil {
		t.Fatalf("the expected structure is not valid JSON: %v", err)
	}
	if !deepEqual(normalize(t, got), want) {
		t.Errorf("expected %s\ngot      %s", expected, describe(got))
	}
}

// recoveredErrors returns the recorded errors of an expression as an array.
func recoveredErrors(expr *Expr) any {
	if len(expr.Errors()) == 0 {
		return nil
	}
	errors := NewArray()
	for _, err := range expr.Errors() {
		errors.Items = append(errors.Items, err)
	}
	return errors
}

func compileRecovering(t *testing.T, expression string) *Expr {
	t.Helper()
	expr, err := CompileWithOptions(expression, &Options{Recover: true})
	if err != nil {
		t.Fatalf("%s: %v", expression, err)
	}
	return expr
}

func TestRecoveryWithValidExpression(t *testing.T) {
	expr := compileRecovering(t, "Account.Order[0]")
	assertStructure(t, expr.AST(), `{
		"type": "path",
		"steps": [
			{"value": "Account", "type": "name", "position": 7},
			{"value": "Order", "type": "name", "position": 13, "stages": [
				{"expr": {"value": 0, "type": "number", "position": 15}, "position": 14, "type": "filter"}
			]}
		]
	}`)
	if errors := expr.Errors(); errors != nil {
		t.Errorf("expected no recorded errors, got %s", describe(recoveredErrors(expr)))
	}
}

func TestRecoveryWithIncompleteExpression(t *testing.T) {
	t.Run("Account.", func(t *testing.T) {
		expr := compileRecovering(t, "Account.")
		assertStructure(t, expr.AST(), `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{"type": "error", "error": {"code": "S0207", "position": 8, "token": "(end)"}}
			]
		}`)
		assertStructure(t, recoveredErrors(expr), `[
			{"code": "S0207", "position": 8, "token": "(end)"}
		]`)
	})

	t.Run("Account[", func(t *testing.T) {
		expr := compileRecovering(t, "Account[")
		assertStructure(t, expr.AST(), `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7, "stages": [
					{"expr": {"type": "error", "error": {"code": "S0207", "position": 8, "token": "(end)"}},
					 "position": 8, "type": "filter"}
				]}
			]
		}`)
		assertStructure(t, recoveredErrors(expr), `[
			{"code": "S0203", "position": 8, "token": "(end)", "value": "]", "remaining": []},
			{"code": "S0207", "position": 8, "token": "(end)"}
		]`)
	})

	t.Run("Account.Order[;0].Product", func(t *testing.T) {
		expr := compileRecovering(t, "Account.Order[;0].Product")
		assertStructure(t, expr.AST(), `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{"value": "Order", "type": "name", "position": 13, "stages": [
					{"expr": {
						"code": "S0211", "token": ";", "position": 15,
						"remaining": [
							{"value": 0, "type": "number", "position": 16},
							{"type": "operator", "value": "]", "position": 17},
							{"type": "operator", "value": ".", "position": 18},
							{"type": "name", "value": "Product", "position": 25}
						],
						"type": "error"
					}, "position": 14, "type": "filter"}
				]}
			]
		}`)
		assertStructure(t, recoveredErrors(expr), `[
			{
				"code": "S0211", "token": ";", "position": 15,
				"remaining": [
					{"value": 0, "type": "number", "position": 16},
					{"type": "operator", "value": "]", "position": 17},
					{"type": "operator", "value": ".", "position": 18},
					{"type": "name", "value": "Product", "position": 25}
				],
				"type": "error"
			},
			{
				"code": "S0202", "position": 16, "token": 0, "value": "]",
				"remaining": [{"value": 0, "type": "number", "position": 16}]
			}
		]`)
	})

	t.Run("Account.Order[0;].Product", func(t *testing.T) {
		expr := compileRecovering(t, "Account.Order[0;].Product")
		assertStructure(t, expr.AST(), `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{"value": "Order", "type": "name", "position": 13, "stages": [
					{"expr": {"value": 0, "type": "number", "position": 15}, "position": 14, "type": "filter"}
				]}
			]
		}`)
		assertStructure(t, recoveredErrors(expr), `[
			{
				"code": "S0202", "position": 16, "token": ";", "value": "]",
				"remaining": [
					{"value": ";", "type": "operator", "position": 16},
					{"type": "operator", "value": "]", "position": 17},
					{"type": "operator", "value": ".", "position": 18},
					{"type": "name", "value": "Product", "position": 25}
				]
			}
		]`)
	})

	t.Run("Account.Order[0].Product;", func(t *testing.T) {
		expr := compileRecovering(t, "Account.Order[0].Product;")
		assertStructure(t, expr.AST(), `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{"value": "Order", "type": "name", "position": 13, "stages": [
					{"expr": {"value": 0, "type": "number", "position": 15}, "position": 14, "type": "filter"}
				]},
				{"value": "Product", "type": "name", "position": 24}
			]
		}`)
		assertStructure(t, recoveredErrors(expr), `[
			{
				"code": "S0201", "position": 25, "token": ";",
				"remaining": [{"position": 25, "type": "operator", "value": ";"}]
			}
		]`)
	})

	t.Run("$inputSource[0].UnstructuredAnswers^()[0].Text", func(t *testing.T) {
		expr := compileRecovering(t, "$inputSource[0].UnstructuredAnswers^()[0].Text")
		assertStructure(t, expr.AST(), `{
			"type": "path",
			"steps": [
				{"value": "inputSource", "type": "variable", "position": 12, "predicate": [
					{"type": "filter", "expr": {"value": 0, "type": "number", "position": 14}, "position": 13}
				]},
				{"value": "UnstructuredAnswers", "type": "name", "position": 35},
				{"type": "sort", "position": 36, "terms": [
					{"descending": false, "expression": {
						"code": "S0211", "token": ")", "position": 38,
						"remaining": [
							{"type": "operator", "value": "[", "position": 39},
							{"type": "number", "value": 0, "position": 40},
							{"type": "operator", "value": "]", "position": 41},
							{"type": "operator", "value": ".", "position": 42},
							{"type": "name", "value": "Text", "position": 46}
						],
						"type": "error",
						"predicate": [
							{"type": "filter", "position": 39, "expr": {
								"type": "error",
								"error": {"code": "S0207", "position": 46, "token": "(end)"}
							}}
						]
					}}
				]}
			]
		}`)
		assertStructure(t, recoveredErrors(expr), `[
			{
				"code": "S0211", "position": 38, "token": ")", "type": "error",
				"predicate": [
					{"type": "filter", "position": 39, "expr": {
						"type": "error",
						"error": {"code": "S0207", "position": 46, "token": "(end)"}
					}}
				],
				"remaining": [
					{"position": 39, "type": "operator", "value": "["},
					{"position": 40, "type": "number", "value": 0},
					{"position": 41, "type": "operator", "value": "]"},
					{"position": 42, "type": "operator", "value": "."},
					{"position": 46, "type": "name", "value": "Text"}
				]
			},
			{"code": "S0203", "position": 46, "token": "(end)", "value": "]", "remaining": []},
			{"code": "S0203", "position": 46, "token": "(end)", "value": ")", "remaining": []},
			{"code": "S0207", "position": 46, "token": "(end)"}
		]`)
	})
}

func TestRecoveredExpressionIsNotExecutable(t *testing.T) {
	expr := compileRecovering(t, "Account.")
	jsonataErr := assertFails(t, expr, NewObject(), "S0500")
	if jsonataErr.Position != 0 {
		t.Errorf("expected position 0, got %d", jsonataErr.Position)
	}
}
