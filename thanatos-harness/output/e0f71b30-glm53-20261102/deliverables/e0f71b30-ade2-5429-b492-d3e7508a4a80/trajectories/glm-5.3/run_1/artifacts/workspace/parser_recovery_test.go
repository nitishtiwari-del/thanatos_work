package jsonata

import (
	"testing"
)

// These tests mirror the reference implementation's parser recovery tests:
// an expression compiled in recovery mode reports its syntax tree together
// with the syntax errors that it collected, and cannot be evaluated.

type recoveryCase struct {
	expr         string
	expectedAST  string
	expectedErrs string
}

var recoveryCases = []recoveryCase{
	{
		expr: "Account.Order[0]",
		expectedAST: `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{
					"value": "Order",
					"type": "name",
					"position": 13,
					"stages": [
						{
							"expr": {"value": 0, "type": "number", "position": 15},
							"position": 14,
							"type": "filter"
						}
					]
				}
			]
		}`,
	},
	{
		expr: "Account.",
		expectedAST: `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{
					"type": "error",
					"error": {"code": "S0207", "position": 8, "token": "(end)"}
				}
			]
		}`,
		expectedErrs: `[
			{"code": "S0207", "position": 8, "token": "(end)"}
		]`,
	},
	{
		expr: "Account[",
		expectedAST: `{
			"type": "path",
			"steps": [
				{
					"value": "Account",
					"type": "name",
					"position": 7,
					"stages": [
						{
							"expr": {
								"type": "error",
								"error": {"code": "S0207", "position": 8, "token": "(end)"}
							},
							"position": 8,
							"type": "filter"
						}
					]
				}
			]
		}`,
		expectedErrs: `[
			{"code": "S0203", "position": 8, "token": "(end)", "value": "]", "remaining": []},
			{"code": "S0207", "position": 8, "token": "(end)"}
		]`,
	},
	{
		expr: "Account.Order[;0].Product",
		expectedAST: `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{
					"value": "Order",
					"type": "name",
					"position": 13,
					"stages": [
						{
							"expr": {
								"code": "S0211",
								"token": ";",
								"position": 15,
								"remaining": [
									{"value": 0, "type": "number", "position": 16},
									{"type": "operator", "value": "]", "position": 17},
									{"type": "operator", "value": ".", "position": 18},
									{"type": "name", "value": "Product", "position": 25}
								],
								"type": "error"
							},
							"position": 14,
							"type": "filter"
						}
					]
				}
			]
		}`,
		expectedErrs: `[
			{
				"code": "S0211",
				"token": ";",
				"position": 15,
				"remaining": [
					{"value": 0, "type": "number", "position": 16},
					{"type": "operator", "value": "]", "position": 17},
					{"type": "operator", "value": ".", "position": 18},
					{"type": "name", "value": "Product", "position": 25}
				],
				"type": "error"
			},
			{
				"code": "S0202",
				"position": 16,
				"token": 0,
				"value": "]",
				"remaining": [{"value": 0, "type": "number", "position": 16}]
			}
		]`,
	},
	{
		expr: "Account.Order[0;].Product",
		expectedAST: `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{
					"value": "Order",
					"type": "name",
					"position": 13,
					"stages": [
						{"expr": {"value": 0, "type": "number", "position": 15}, "position": 14, "type": "filter"}
					]
				}
			]
		}`,
		expectedErrs: `[
			{
				"code": "S0202",
				"position": 16,
				"token": ";",
				"value": "]",
				"remaining": [
					{"value": ";", "type": "operator", "position": 16},
					{"type": "operator", "value": "]", "position": 17},
					{"type": "operator", "value": ".", "position": 18},
					{"type": "name", "value": "Product", "position": 25}
				]
			}
		]`,
	},
	{
		expr: "Account.Order[0].Product;",
		expectedAST: `{
			"type": "path",
			"steps": [
				{"value": "Account", "type": "name", "position": 7},
				{
					"value": "Order",
					"type": "name",
					"position": 13,
					"stages": [
						{"expr": {"value": 0, "type": "number", "position": 15}, "position": 14, "type": "filter"}
					]
				},
				{"value": "Product", "type": "name", "position": 24}
			]
		}`,
		expectedErrs: `[
			{
				"code": "S0201",
				"position": 25,
				"remaining": [{"position": 25, "type": "operator", "value": ";"}],
				"token": ";"
			}
		]`,
	},
	{
		expr: "$inputSource[0].UnstructuredAnswers^()[0].Text",
		expectedAST: `{
			"type": "path",
			"steps": [
				{
					"value": "inputSource",
					"type": "variable",
					"position": 12,
					"predicate": [
						{"type": "filter", "expr": {"value": 0, "type": "number", "position": 14}, "position": 13}
					]
				},
				{"value": "UnstructuredAnswers", "type": "name", "position": 35},
				{
					"type": "sort",
					"terms": [
						{
							"descending": false,
							"expression": {
								"code": "S0211",
								"token": ")",
								"position": 38,
								"remaining": [
									{"type": "operator", "value": "[", "position": 39},
									{"type": "number", "value": 0, "position": 40},
									{"type": "operator", "value": "]", "position": 41},
									{"type": "operator", "value": ".", "position": 42},
									{"type": "name", "value": "Text", "position": 46}
								],
								"type": "error",
								"predicate": [
									{
										"type": "filter",
										"expr": {
											"type": "error",
											"error": {"code": "S0207", "position": 46, "token": "(end)"}
										},
										"position": 39
									}
								]
							}
						}
					],
					"position": 36
				}
			]
		}`,
		expectedErrs: `[
			{
				"code": "S0211",
				"position": 38,
				"predicate": [
					{
						"expr": {"error": {"code": "S0207", "position": 46, "token": "(end)"}, "type": "error"},
						"position": 39,
						"type": "filter"
					}
				],
				"remaining": [
					{"position": 39, "type": "operator", "value": "["},
					{"position": 40, "type": "number", "value": 0},
					{"position": 41, "type": "operator", "value": "]"},
					{"position": 42, "type": "operator", "value": "."},
					{"position": 46, "type": "name", "value": "Text"}
				],
				"token": ")",
				"type": "error"
			},
			{"code": "S0203", "position": 46, "remaining": [], "token": "(end)", "value": "]"},
			{"code": "S0203", "position": 46, "remaining": [], "token": "(end)", "value": ")"},
			{"code": "S0207", "position": 46, "token": "(end)"}
		]`,
	},
}

func TestParserRecovery(t *testing.T) {
	for _, tc := range recoveryCases {
		t.Run(tc.expr, func(t *testing.T) {
			expr, err := Compile(tc.expr, &Options{Recover: true})
			if err != nil {
				t.Fatalf("compile: %v", err)
			}
			got := expr.AST()
			want, ok := ParseJSON(tc.expectedAST)
			if !ok {
				t.Fatal("expected ast is not valid JSON")
			}
			if !jsonEqual(got, want) {
				t.Errorf("ast mismatch\n got: %s\nwant: %s", stringify(got), stringify(want))
			}
			errs := expr.Errors()
			if tc.expectedErrs == "" {
				if len(errs) != 0 {
					t.Errorf("expected no errors, got %s", stringifyValues(errs))
				}
				return
			}
			wantErrs, ok := ParseJSON(tc.expectedErrs)
			if !ok {
				t.Fatal("expected errors are not valid JSON")
			}
			if len(errs) != len(wantErrs.A.Items) {
				t.Fatalf("expected %d errors, got %d: %s",
					len(wantErrs.A.Items), len(errs), stringifyValues(errs))
			}
			for i, e := range errs {
				if !jsonEqual(e, wantErrs.A.Items[i]) {
					t.Errorf("error %d mismatch\n got: %s\nwant: %s",
						i, stringify(e), stringify(wantErrs.A.Items[i]))
				}
			}
		})
	}
}

// TestRecoveryNotExecutable checks that an expression that compiled with
// syntax errors cannot be evaluated.
func TestRecoveryNotExecutable(t *testing.T) {
	expr, err := Compile("Account.", &Options{Recover: true})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if !expr.HasErrors() {
		t.Fatal("expected the expression to report syntax errors")
	}
	_, err = expr.Evaluate(Obj(NewObject()), nil)
	jerr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected a JSONata error, got %v", err)
	}
	if jerr.Code != "S0500" || (jerr.Position != nil && *jerr.Position != 0) {
		t.Errorf("expected S0500 at position 0, got %s at %v", jerr.Code, jerr.Position)
	}
}

// jsonEqual compares two values the way the reference implementation's test
// harness does: object members in any order, array elements in order.
func jsonEqual(got, want Value) bool {
	if got.Kind != want.Kind {
		return false
	}
	switch got.Kind {
	case KindUndefined, KindNull:
		return true
	case KindBool:
		return got.B == want.B
	case KindNumber:
		return got.N == want.N
	case KindString:
		return got.S == want.S
	case KindArray:
		if len(got.A.Items) != len(want.A.Items) {
			return false
		}
		for i := range got.A.Items {
			if !jsonEqual(got.A.Items[i], want.A.Items[i]) {
				return false
			}
		}
		return true
	case KindObject:
		gotKeys := got.O.Keys()
		wantKeys := want.O.Keys()
		if len(gotKeys) != len(wantKeys) {
			return false
		}
		for _, k := range wantKeys {
			if !got.O.Has(k) {
				return false
			}
			if !jsonEqual(got.O.Get(k), want.O.Get(k)) {
				return false
			}
		}
		return true
	}
	return false
}

func stringify(v Value) string {
	s, _, _ := Stringify(v)
	return s
}

func stringifyValues(values []Value) string {
	items := make([]Value, 0, len(values))
	for _, v := range values {
		items = append(items, v)
	}
	s, _, _ := Stringify(Arr(NewArray(items...)))
	return s
}
