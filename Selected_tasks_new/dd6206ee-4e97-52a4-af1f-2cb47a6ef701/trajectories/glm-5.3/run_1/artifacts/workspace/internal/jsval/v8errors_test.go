package jsval

import "testing"

// TestParseV8Errors pins the exact error messages V8’s JSON.parse reports.
func TestParseV8Errors(t *testing.T) {
	cases := []struct {
		text string
		want string // "" means the input parses
	}{
		{"", "Unexpected end of JSON input"},
		{"  ", "Unexpected end of JSON input"},
		{"{", "Expected property name or '}' in JSON at position 1 (line 1 column 2)"},
		{"}", "Unexpected token '}', \"}\" is not valid JSON"},
		{"[", "Unexpected end of JSON input"},
		{"]", "Unexpected token ']', \"]\" is not valid JSON"},
		{"{\"a\"", "Expected ':' after property name in JSON at position 4 (line 1 column 5)"},
		{"{\"a\":", "Unexpected end of JSON input"},
		{"{\"a\":1", "Expected ',' or '}' after property value in JSON at position 6 (line 1 column 7)"},
		{"{\"a\":1,", "Expected double-quoted property name in JSON at position 7 (line 1 column 8)"},
		{"{\"a\":1,}", "Expected double-quoted property name in JSON at position 7 (line 1 column 8)"},
		{"{\"a\" 1}", "Expected ':' after property name in JSON at position 5 (line 1 column 6)"},
		{"[1,]", "Unexpected token ']', \"[1,]\" is not valid JSON"},
		{"[1 2]", "Expected ',' or ']' after array element in JSON at position 3 (line 1 column 4)"},
		{"[,1]", "Unexpected token ',', \"[,1]\" is not valid JSON"},
		{"{'a':1}", "Expected property name or '}' in JSON at position 1 (line 1 column 2)"},
		{"{\"a\":x}", "Unexpected token 'x', \"{\"a\":x}\" is not valid JSON"},
		{"{\"a\":tru}", "Unexpected token '}', \"{\"a\":tru}\" is not valid JSON"},
		{"{\"a\":nul}", "Unexpected token '}', \"{\"a\":nul}\" is not valid JSON"},
		{"{\"a\":True}", "Unexpected token 'T', \"{\"a\":True}\" is not valid JSON"},
		{"{\"a\":\"unterminated", "Unterminated string in JSON at position 18 (line 1 column 19)"},
		{"{\"a\":\"\\u12\"}", "Bad Unicode escape in JSON at position 10 (line 1 column 11)"},
		{"{\"a\":\"\\q\"}", "Bad escaped character in JSON at position 7 (line 1 column 8)"},
		{"\"unterminated", "Unterminated string in JSON at position 13 (line 1 column 14)"},
		{"tru", "Unexpected end of JSON input"},
		{"12.3.4", "Unexpected non-whitespace character after JSON at position 4 (line 1 column 5)"},
		{"01", "Unexpected number in JSON at position 1 (line 1 column 2)"},
		{"-", "No number after minus sign in JSON at position 1 (line 1 column 2)"},
		{"1e", "Exponent part is missing a number in JSON at position 2 (line 1 column 3)"},
		{"1e+", "Exponent part is missing a number in JSON at position 3 (line 1 column 4)"},
		{".5", "Unexpected token '.', \".5\" is not valid JSON"},
		{"+5", "Unexpected token '+', \"+5\" is not valid JSON"},
		{"NaN", "\"NaN\" is not valid JSON"},
		{"Infinity", "\"Infinity\" is not valid JSON"},
		{"{\"a\":NaN}", "Unexpected token 'N', \"{\"a\":NaN}\" is not valid JSON"},
		{"{\"a\":undefined}", "Unexpected token 'u', \"{\"a\":undefined}\" is not valid JSON"},
		{"\ufeff{\"a\":1}", "Unexpected token '\ufeff', \"\ufeff{\"a\":1}\" is not valid JSON"},
		{"{\"a\":1} trailing", "Unexpected non-whitespace character after JSON at position 8 (line 1 column 9)"},
		{"{\"a\":1}}", "Unexpected non-whitespace character after JSON at position 7 (line 1 column 8)"},
		{"[1]]", "Unexpected non-whitespace character after JSON at position 3 (line 1 column 4)"},
		{"{\"a\":1, \"b\":2, \"c\":}", "Unexpected token '}', \"{\"a\":1, \"b\":2, \"c\":}\" is not valid JSON"},
		{"{\"a\":1 \"b\":2}", "Expected ',' or '}' after property value in JSON at position 7 (line 1 column 8)"},
		{"{1:2}", "Expected property name or '}' in JSON at position 1 (line 1 column 2)"},
		{"{\"a\":1}\n{\"b\":2}", "Unexpected non-whitespace character after JSON at position 8 (line 2 column 1)"},
		{"\ufeff", "Unexpected token '\ufeff', \"\ufeff\" is not valid JSON"},
		{"\t{\"a\":1}", ""},
		{"x", "Unexpected token 'x', \"x\" is not valid JSON"},
		{"truex", "Unexpected non-whitespace character after JSON at position 4 (line 1 column 5)"},
		{"nullx", "Unexpected non-whitespace character after JSON at position 4 (line 1 column 5)"},
		{"{\"a\":1, \"b\"", "Expected ':' after property name in JSON at position 11 (line 1 column 12)"},
		{"[1,2,", "Unexpected end of JSON input"},
		{"\"\\x41\"", "Bad escaped character in JSON at position 2 (line 1 column 3)"},
		{"\"abc", "Unterminated string in JSON at position 4 (line 1 column 5)"},
		{"\"\\", "Unexpected end of JSON input"},
		{"{\"a\":1}\ufeff", "Unexpected non-whitespace character after JSON at position 7 (line 1 column 8)"},
		{"{}{}", "Unexpected non-whitespace character after JSON at position 2 (line 1 column 3)"},
		{"[[]]", ""},
		{"{\"\":{\"\":1}}", ""},
		{"\"\"", ""},
		{"{\"\" 1}", "Expected ':' after property name in JSON at position 4 (line 1 column 5)"},
		{"\"a\" \"b\"", "Unexpected non-whitespace character after JSON at position 4 (line 1 column 5)"},
		{"{,}", "Expected property name or '}' in JSON at position 1 (line 1 column 2)"},
		{"\ufeff{}", "Unexpected token '\ufeff', \"\ufeff{}\" is not valid JSON"},
		{"{\"a\":1, \"b\":2}extra", "Unexpected non-whitespace character after JSON at position 14 (line 1 column 15)"},
		{"{\"a\":\"\n\"}", "Bad control character in string literal in JSON at position 6 (line 1 column 7)"},
		{"{\"a\":\"\t\"}", "Bad control character in string literal in JSON at position 6 (line 1 column 7)"},
		{"[1,2,,3]", "Unexpected token ',', \"[1,2,,3]\" is not valid JSON"},
		{"{\"a\":1,\"b\"}", "Expected ':' after property name in JSON at position 10 (line 1 column 11)"},
		{"{\"a\":,}", "Unexpected token ',', \"{\"a\":,}\" is not valid JSON"},
		{"[,]", "Unexpected token ',', \"[,]\" is not valid JSON"},
		{"-x", "No number after minus sign in JSON at position 1 (line 1 column 2)"},
		{"1.5e+x", "Exponent part is missing a number in JSON at position 5 (line 1 column 6)"},
		{"1.5e3x", "Unexpected non-whitespace character after JSON at position 5 (line 1 column 6)"},
		{"{\"\\ud800\"}", "Expected ':' after property name in JSON at position 9 (line 1 column 10)"},
		{"\"\\ud800abc", "Unterminated string in JSON at position 10 (line 1 column 11)"},
		{"{\"a\":          x}", "Unexpected token 'x', \"{\"a\":          x}\" is not valid JSON"},
		{"{ x }", "Expected property name or '}' in JSON at position 2 (line 1 column 3)"},
		{"{\t x }", "Expected property name or '}' in JSON at position 3 (line 1 column 4)"},
		{"{\"a\":1,\nx}", "Expected double-quoted property name in JSON at position 8 (line 2 column 1)"},
		{"\n\n\nx", "Unexpected token 'x', \"\n\n\nx\" is not valid JSON"},
	}
	for _, tc := range cases {
		_, err := ParseBytes([]byte(tc.text))
		got := ""
		if err != nil {
			got = err.msg
		}
		if got != tc.want {
			t.Errorf("ParseBytes(%q): got %q, want %q", tc.text, got, tc.want)
		}
	}
}
