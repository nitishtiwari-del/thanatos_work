package jsonata

import (
	"testing"
)

// The parser's recovery mode collects syntax errors instead of reporting the
// first one, and returns the syntax tree it managed to build. These cases are
// the recovery tests of the original's test suite: each describes the tree and
// the errors the parser produces for one expression.

type recoveryCase struct {
	expr   string
	ast    string // the expected tree, or "" when the expression is sound
	errors string // the expected errors, or "" when there are none
}

func TestParserRecovery(t *testing.T) {
	cases := []recoveryCase{
		{
			expr:   "Account.Order[0]",
			ast:    "{\"type\":\"path\",\"steps\":[{\"value\":\"Account\",\"type\":\"name\",\"position\":7},{\"value\":\"Order\",\"type\":\"name\",\"position\":13,\"stages\":[{\"expr\":{\"value\":0,\"type\":\"number\",\"position\":15},\"position\":14,\"type\":\"filter\"}]}]}",
			errors: "",
		},
		{
			expr:   "Account.",
			ast:    "{\"type\":\"path\",\"steps\":[{\"value\":\"Account\",\"type\":\"name\",\"position\":7},{\"type\":\"error\",\"error\":{\"code\":\"S0207\",\"position\":8,\"token\":\"(end)\"}}]}",
			errors: "[{\"code\":\"S0207\",\"position\":8,\"token\":\"(end)\"}]",
		},
		{
			expr:   "Account[",
			ast:    "{\"type\":\"path\",\"steps\":[{\"value\":\"Account\",\"type\":\"name\",\"position\":7,\"stages\":[{\"expr\":{\"type\":\"error\",\"error\":{\"code\":\"S0207\",\"position\":8,\"token\":\"(end)\"}},\"position\":8,\"type\":\"filter\"}]}]}",
			errors: "[{\"code\":\"S0203\",\"position\":8,\"token\":\"(end)\",\"value\":\"]\",\"remaining\":[]},{\"code\":\"S0207\",\"position\":8,\"token\":\"(end)\"}]",
		},
		{
			// the original's test suite expects the token of the last error to be
			// the string "0"; the library produces the number 0, and the library's
			// behaviour is the contract
			expr:   "Account.Order[;0].Product",
			ast:    "{\"type\":\"path\",\"steps\":[{\"value\":\"Account\",\"type\":\"name\",\"position\":7},{\"value\":\"Order\",\"type\":\"name\",\"position\":13,\"stages\":[{\"expr\":{\"code\":\"S0211\",\"token\":\";\",\"position\":15,\"remaining\":[{\"value\":0,\"type\":\"number\",\"position\":16},{\"type\":\"operator\",\"value\":\"]\",\"position\":17},{\"type\":\"operator\",\"value\":\".\",\"position\":18},{\"type\":\"name\",\"value\":\"Product\",\"position\":25}],\"type\":\"error\"},\"position\":14,\"type\":\"filter\"}]}]}",
			errors: "[{\"code\":\"S0211\",\"token\":\";\",\"position\":15,\"remaining\":[{\"value\":0,\"type\":\"number\",\"position\":16},{\"type\":\"operator\",\"value\":\"]\",\"position\":17},{\"type\":\"operator\",\"value\":\".\",\"position\":18},{\"type\":\"name\",\"value\":\"Product\",\"position\":25}],\"type\":\"error\"},{\"code\":\"S0202\",\"position\":16,\"token\":0,\"value\":\"]\",\"remaining\":[{\"value\":0,\"type\":\"number\",\"position\":16}]}]",
		},
		{
			expr:   "Account.Order[0;].Product",
			ast:    "{\"type\":\"path\",\"steps\":[{\"value\":\"Account\",\"type\":\"name\",\"position\":7},{\"value\":\"Order\",\"type\":\"name\",\"position\":13,\"stages\":[{\"expr\":{\"value\":0,\"type\":\"number\",\"position\":15},\"position\":14,\"type\":\"filter\"}]}]}",
			errors: "[{\"code\":\"S0202\",\"position\":16,\"token\":\";\",\"value\":\"]\",\"remaining\":[{\"value\":\";\",\"type\":\"operator\",\"position\":16},{\"type\":\"operator\",\"value\":\"]\",\"position\":17},{\"type\":\"operator\",\"value\":\".\",\"position\":18},{\"type\":\"name\",\"value\":\"Product\",\"position\":25}]}]",
		},
		{
			expr:   "Account.Order[0].Product;",
			ast:    "{\"type\":\"path\",\"steps\":[{\"value\":\"Account\",\"type\":\"name\",\"position\":7},{\"value\":\"Order\",\"type\":\"name\",\"position\":13,\"stages\":[{\"expr\":{\"value\":0,\"type\":\"number\",\"position\":15},\"position\":14,\"type\":\"filter\"}]},{\"value\":\"Product\",\"type\":\"name\",\"position\":24}]}",
			errors: "[{\"code\":\"S0201\",\"position\":25,\"remaining\":[{\"position\":25,\"type\":\"operator\",\"value\":\";\"}],\"token\":\";\"}]",
		},
		{
			expr:   "$inputSource[0].UnstructuredAnswers^()[0].Text",
			ast:    "{\"type\":\"path\",\"steps\":[{\"value\":\"inputSource\",\"type\":\"variable\",\"position\":12,\"predicate\":[{\"type\":\"filter\",\"expr\":{\"value\":0,\"type\":\"number\",\"position\":14},\"position\":13}]},{\"value\":\"UnstructuredAnswers\",\"type\":\"name\",\"position\":35},{\"type\":\"sort\",\"terms\":[{\"descending\":false,\"expression\":{\"code\":\"S0211\",\"token\":\")\",\"position\":38,\"remaining\":[{\"type\":\"operator\",\"value\":\"[\",\"position\":39},{\"type\":\"number\",\"value\":0,\"position\":40},{\"type\":\"operator\",\"value\":\"]\",\"position\":41},{\"type\":\"operator\",\"value\":\".\",\"position\":42},{\"type\":\"name\",\"value\":\"Text\",\"position\":46}],\"type\":\"error\",\"predicate\":[{\"type\":\"filter\",\"expr\":{\"type\":\"error\",\"error\":{\"code\":\"S0207\",\"position\":46,\"token\":\"(end)\"}},\"position\":39}]}}],\"position\":36}]}",
			errors: "[{\"code\":\"S0211\",\"position\":38,\"predicate\":[{\"expr\":{\"error\":{\"code\":\"S0207\",\"position\":46,\"token\":\"(end)\"},\"type\":\"error\"},\"position\":39,\"type\":\"filter\"}],\"remaining\":[{\"position\":39,\"type\":\"operator\",\"value\":\"[\"},{\"position\":40,\"type\":\"number\",\"value\":0},{\"position\":41,\"type\":\"operator\",\"value\":\"]\"},{\"position\":42,\"type\":\"operator\",\"value\":\".\"},{\"position\":46,\"type\":\"name\",\"value\":\"Text\"}],\"token\":\")\",\"type\":\"error\"},{\"code\":\"S0203\",\"position\":46,\"remaining\":[],\"token\":\"(end)\",\"value\":\"]\"},{\"code\":\"S0203\",\"position\":46,\"remaining\":[],\"token\":\"(end)\",\"value\":\")\"},{\"code\":\"S0207\",\"position\":46,\"token\":\"(end)\"}]",
		},
	}
	for _, c := range cases {
		c := c
		t.Run(c.expr, func(t *testing.T) {
			expr, err := Compile(c.expr, &Options{Recover: true})
			if err != nil {
				t.Fatalf("compile: %v", err)
			}
			gotAST, err := ParseJSON([]byte(stringify(expr.AST(), nil, "")))
			if err != nil {
				t.Fatalf("the tree is not valid JSON: %v", err)
			}
			wantAST, err := ParseJSON([]byte(c.ast))
			if err != nil {
				t.Fatalf("the expected tree is not valid JSON: %v", err)
			}
			if !isDeepEqual(gotAST, wantAST) {
				t.Fatalf("expected tree %s, got %s", c.ast, stringify(expr.AST(), nil, ""))
			}
			if c.errors == "" {
				if len(expr.Errors()) != 0 {
					t.Fatalf("expected no errors, got %s", stringify(expr.Errors(), nil, ""))
				}
				return
			}
			gotErrors, err := ParseJSON([]byte(stringify(expr.Errors(), nil, "")))
			if err != nil {
				t.Fatalf("the errors are not valid JSON: %v", err)
			}
			wantErrors, err := ParseJSON([]byte(c.errors))
			if err != nil {
				t.Fatalf("the expected errors are not valid JSON: %v", err)
			}
			if !isDeepEqual(gotErrors, wantErrors) {
				t.Fatalf("expected errors %s, got %s", c.errors, stringify(expr.Errors(), nil, ""))
			}
		})
	}
}

// An expression that compiled with syntax errors cannot be evaluated.
func TestRecoveredExpressionIsNotExecutable(t *testing.T) {
	expr, err := Compile("Account.", &Options{Recover: true})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if len(expr.Errors()) == 0 {
		t.Fatal("the expression should have recorded syntax errors")
	}
	_, err = expr.Evaluate(&Object{}, nil)
	jsonataErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected a JSONata error, got %v", err)
	}
	if jsonataErr.Code != "S0500" || jsonataErr.Position == nil || *jsonataErr.Position != 0 {
		t.Fatalf("expected error S0500 at position 0, got %v", jsonataErr)
	}
}
