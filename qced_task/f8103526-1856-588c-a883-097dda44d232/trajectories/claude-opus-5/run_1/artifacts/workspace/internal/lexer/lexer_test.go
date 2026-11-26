package lexer

import "testing"

// want describes one expected token. An empty Value or a negative position
// means the test does not check that part.
type want struct {
	Type   TokenType
	Value  string
	Lineno int
	Colno  int
}

// hasTokens checks the token stream, skipping whitespace unless withWS is set.
func hasTokens(t *testing.T, src string, opts Options, withWS bool, wants []want) {
	t.Helper()
	tz := New(src, opts)
	for i, w := range wants {
		tok := tz.NextToken()
		if !withWS {
			for tok != nil && tok.Type == TokenWhitespace {
				tok = tz.NextToken()
			}
		}
		if tok == nil {
			t.Fatalf("%q: token %d: the source ended, want %s", src, i, w.Type)
		}
		if tok.Type != w.Type {
			t.Fatalf("%q: token %d: got type %s, want %s", src, i, tok.Type, w.Type)
		}
		if w.Value != "" && tok.Value != w.Value {
			t.Errorf("%q: token %d: got value %q, want %q", src, i, tok.Value, w.Value)
		}
		if w.Lineno >= 0 && tok.Lineno != w.Lineno {
			t.Errorf("%q: token %d: got line %d, want %d", src, i, tok.Lineno, w.Lineno)
		}
		if w.Colno >= 0 && tok.Colno != w.Colno {
			t.Errorf("%q: token %d: got column %d, want %d", src, i, tok.Colno, w.Colno)
		}
	}
}

// nextCode returns the first token after the opening delimiter, skipping
// whitespace.
func nextCode(tz *Tokenizer) *Token {
	tz.NextToken()
	tok := tz.NextToken()
	for tok != nil && tok.Type == TokenWhitespace {
		tok = tz.NextToken()
	}
	return tok
}

// types turns a list of token types into expectations that check nothing else.
func types(list ...TokenType) []want {
	res := make([]want, len(list))
	for i, typ := range list {
		res[i] = want{Type: typ, Lineno: -1, Colno: -1}
	}
	return res
}

// valued returns an expectation that checks the type and the value.
func valued(typ TokenType, value string) want {
	return want{Type: typ, Value: value, Lineno: -1, Colno: -1}
}

func TestTemplateData(t *testing.T) {
	hasTokens(t, "3", Options{}, false, []want{valued(TokenData, "3")})

	tmpl := `foo bar bizzle 3 [1,2] !@#$%^&*()<>?:"{}|`
	hasTokens(t, tmpl, Options{}, false, []want{valued(TokenData, tmpl)})
}

func TestWhitespace(t *testing.T) {
	hasTokens(t, "data {% 1 2\n   3  %} data", Options{}, true, []want{
		valued(TokenData, "data "),
		valued(TokenBlockStart, "{%"),
		valued(TokenWhitespace, " "),
		valued(TokenInt, "1"),
		valued(TokenWhitespace, " "),
		valued(TokenInt, "2"),
		valued(TokenWhitespace, "\n   "),
		valued(TokenInt, "3"),
		valued(TokenWhitespace, "  "),
		valued(TokenBlockEnd, "%}"),
		valued(TokenData, " data"),
	})
}

func TestTrimBlocks(t *testing.T) {
	hasTokens(t, "  {% if true %}\n    foo\n  {% endif %}\n",
		Options{TrimBlocks: true}, false, []want{
			valued(TokenData, "  "),
			valued(TokenBlockStart, "{%"),
			valued(TokenSymbol, "if"),
			valued(TokenBoolean, "true"),
			valued(TokenBlockEnd, "%}"),
			valued(TokenData, "    foo\n  "),
			valued(TokenBlockStart, "{%"),
			valued(TokenSymbol, "endif"),
			valued(TokenBlockEnd, "%}"),
		})
}

func TestTrimBlocksCRLF(t *testing.T) {
	hasTokens(t, "  {% if true %}\r\n    foo\r\n  {% endif %}\r\n",
		Options{TrimBlocks: true}, false, []want{
			valued(TokenData, "  "),
			valued(TokenBlockStart, "{%"),
			valued(TokenSymbol, "if"),
			valued(TokenBoolean, "true"),
			valued(TokenBlockEnd, "%}"),
			valued(TokenData, "    foo\r\n  "),
			valued(TokenBlockStart, "{%"),
			valued(TokenSymbol, "endif"),
			valued(TokenBlockEnd, "%}"),
		})
}

func TestTrimBlocksKeepsLoneCR(t *testing.T) {
	hasTokens(t, "  {% if true %}\r    foo\r\n  {% endif %}\r",
		Options{TrimBlocks: true}, false, []want{
			valued(TokenData, "  "),
			valued(TokenBlockStart, "{%"),
			valued(TokenSymbol, "if"),
			valued(TokenBoolean, "true"),
			valued(TokenBlockEnd, "%}"),
			valued(TokenData, "\r    foo\r\n  "),
			valued(TokenBlockStart, "{%"),
			valued(TokenSymbol, "endif"),
			valued(TokenBlockEnd, "%}"),
			valued(TokenData, "\r"),
		})
}

func TestLstripAndTrimBlocks(t *testing.T) {
	hasTokens(t, "test\n {% if true %}\n  foo\n {% endif %}\n</div>",
		Options{TrimBlocks: true, LstripBlocks: true}, false, []want{
			valued(TokenData, "test\n"),
			valued(TokenBlockStart, "{%"),
			valued(TokenSymbol, "if"),
			valued(TokenBoolean, "true"),
			valued(TokenBlockEnd, "%}"),
			valued(TokenData, "  foo\n"),
			valued(TokenBlockStart, "{%"),
			valued(TokenSymbol, "endif"),
			valued(TokenBlockEnd, "%}"),
			valued(TokenData, "</div>"),
		})
}

func TestLstripKeepsWhitespaceBetweenBlocks(t *testing.T) {
	hasTokens(t, "   {% t %} {% t %}", Options{LstripBlocks: true}, false, []want{
		valued(TokenBlockStart, "{%"),
		valued(TokenSymbol, "t"),
		valued(TokenBlockEnd, "%}"),
		valued(TokenData, " "),
		valued(TokenBlockStart, "{%"),
		valued(TokenSymbol, "t"),
		valued(TokenBlockEnd, "%}"),
	})
}

func TestVariableAndBlockDelimiters(t *testing.T) {
	hasTokens(t, "data {{ foo }} bar bizzle", Options{}, false,
		types(TokenData, TokenVariableStart, TokenSymbol, TokenVariableEnd, TokenData))
	hasTokens(t, "data {% foo %} bar bizzle", Options{}, false,
		types(TokenData, TokenBlockStart, TokenSymbol, TokenBlockEnd, TokenData))
	hasTokens(t, "data{{hello}}{%if%}data", Options{}, false, []want{
		valued(TokenData, "data"),
		valued(TokenVariableStart, "{{"),
		valued(TokenSymbol, "hello"),
		valued(TokenVariableEnd, "}}"),
		valued(TokenBlockStart, "{%"),
		valued(TokenSymbol, "if"),
		valued(TokenBlockEnd, "%}"),
		valued(TokenData, "data"),
	})
}

func TestNonBreakingSpaceIsWhitespace(t *testing.T) {
	hasTokens(t, "{{\u00A0foo }}", Options{}, false, []want{
		valued(TokenVariableStart, "{{"),
		valued(TokenSymbol, "foo"),
	})
}

func TestBasicTypes(t *testing.T) {
	hasTokens(t, `{{ 3 4.5 true false none foo "hello" 'boo' r/regex/ }}`, Options{}, false,
		types(TokenVariableStart, TokenInt, TokenFloat, TokenBoolean, TokenBoolean,
			TokenNone, TokenSymbol, TokenString, TokenString, TokenRegex, TokenVariableEnd))
}

func TestAggregates(t *testing.T) {
	hasTokens(t, "{{ foo(bar) }}", Options{}, false, []want{
		valued(TokenVariableStart, "{{"),
		valued(TokenSymbol, "foo"),
		valued(TokenLeftParen, "("),
		valued(TokenSymbol, "bar"),
		valued(TokenRightParen, ")"),
		valued(TokenVariableEnd, "}}"),
	})
	hasTokens(t, "{{ (1, 2, 3) }}", Options{}, false,
		types(TokenVariableStart, TokenLeftParen, TokenInt, TokenComma, TokenInt,
			TokenComma, TokenInt, TokenRightParen, TokenVariableEnd))
	hasTokens(t, "{{ [1, 2, 3] }}", Options{}, false,
		types(TokenVariableStart, TokenLeftBracket, TokenInt, TokenComma, TokenInt,
			TokenComma, TokenInt, TokenRightBracket, TokenVariableEnd))
	hasTokens(t, `{{ {one:1, "two":2} }}`, Options{}, false, []want{
		valued(TokenVariableStart, "{{"),
		valued(TokenLeftCurly, "{"),
		valued(TokenSymbol, "one"),
		valued(TokenColon, ":"),
		valued(TokenInt, "1"),
		valued(TokenComma, ","),
		valued(TokenString, "two"),
		valued(TokenColon, ":"),
		valued(TokenInt, "2"),
		valued(TokenRightCurly, "}"),
		valued(TokenVariableEnd, "}}"),
	})
}

func TestFiltersAndOperators(t *testing.T) {
	hasTokens(t, "{{ foo|bar }}", Options{}, false, []want{
		valued(TokenVariableStart, "{{"),
		valued(TokenSymbol, "foo"),
		valued(TokenPipe, "|"),
		valued(TokenSymbol, "bar"),
		valued(TokenVariableEnd, "}}"),
	})
	hasTokens(t, "{{ 3+3-3*3/3 }}", Options{}, false,
		types(TokenVariableStart, TokenInt, TokenOperator, TokenInt, TokenOperator,
			TokenInt, TokenOperator, TokenInt, TokenOperator, TokenInt, TokenVariableEnd))
	hasTokens(t, "{{ 3**4//5 }}", Options{}, false,
		types(TokenVariableStart, TokenInt, TokenOperator, TokenInt, TokenOperator,
			TokenInt, TokenVariableEnd))
	hasTokens(t, "{{ 3 != 4 == 5 <= 6 >= 7 < 8 > 9 }}", Options{}, false,
		types(TokenVariableStart, TokenInt, TokenOperator, TokenInt, TokenOperator,
			TokenInt, TokenOperator, TokenInt, TokenOperator, TokenInt, TokenOperator,
			TokenInt, TokenOperator, TokenInt, TokenVariableEnd))
}

func TestComments(t *testing.T) {
	hasTokens(t, "data data {# comment #} data", Options{}, false,
		types(TokenData, TokenComment, TokenData))
}

func TestCustomTags(t *testing.T) {
	hasTokens(t, "data {= var =}",
		Options{Tags: Tags{VariableStart: "{=", VariableEnd: "=}"}}, false,
		types(TokenData, TokenVariableStart, TokenSymbol, TokenVariableEnd))
	hasTokens(t, "{= =}", Options{Tags: Tags{BlockStart: "{=", BlockEnd: "=}"}}, false,
		types(TokenBlockStart, TokenBlockEnd))
	hasTokens(t, "<!-- A comment! -->",
		Options{Tags: Tags{CommentStart: "<!--", CommentEnd: "-->"}}, false,
		types(TokenComment))
}

// TestTagsAreIndependent checks that the delimiters of one tokenizer do not
// leak into the next one.
func TestTagsAreIndependent(t *testing.T) {
	hasTokens(t, "{=", Options{Tags: Tags{VariableStart: "{="}}, false, types(TokenVariableStart))
	hasTokens(t, "{{", Options{}, false, types(TokenVariableStart))
	hasTokens(t, "{{", Options{Tags: Tags{VariableStart: "<<<"}}, false, types(TokenData))
	hasTokens(t, "{{", Options{}, false, types(TokenVariableStart))
}

func TestRegularExpressions(t *testing.T) {
	hasTokens(t, "{{ r/basic regex [a-z]/ }}", Options{}, false,
		types(TokenVariableStart, TokenRegex, TokenVariableEnd))
	hasTokens(t, `{{ r/{a*b} \/regex! [0-9]\// }}`, Options{}, false,
		types(TokenVariableStart, TokenRegex, TokenVariableEnd))
	hasTokens(t, "{{ r/^x/gim }}", Options{}, false,
		types(TokenVariableStart, TokenRegex, TokenVariableEnd))
	// A valid flag followed by an invalid one ends the expression.
	hasTokens(t, "{{ r/x$/iv }}", Options{}, false,
		types(TokenVariableStart, TokenRegex, TokenSymbol, TokenVariableEnd))

	tz := New("{{ r/^x/gim }}", Options{})
	tok := nextCode(tz)
	if tok.RegexBody != "^x" || tok.RegexFlags != "gim" {
		t.Errorf("got body %q and flags %q", tok.RegexBody, tok.RegexFlags)
	}
}

func TestTokenPositions(t *testing.T) {
	hasTokens(t, "{{ 3 != 4 == 5 <= 6 >= 7 < 8 > 9 }}", Options{}, false, []want{
		{Type: TokenVariableStart, Lineno: 0, Colno: 0},
		{Type: TokenInt, Value: "3", Lineno: 0, Colno: 3},
		{Type: TokenOperator, Value: "!=", Lineno: 0, Colno: 5},
		{Type: TokenInt, Value: "4", Lineno: 0, Colno: 8},
		{Type: TokenOperator, Value: "==", Lineno: 0, Colno: 10},
		{Type: TokenInt, Value: "5", Lineno: 0, Colno: 13},
		{Type: TokenOperator, Value: "<=", Lineno: 0, Colno: 15},
		{Type: TokenInt, Value: "6", Lineno: 0, Colno: 18},
		{Type: TokenOperator, Value: ">=", Lineno: 0, Colno: 20},
		{Type: TokenInt, Value: "7", Lineno: 0, Colno: 23},
		{Type: TokenOperator, Value: "<", Lineno: 0, Colno: 25},
		{Type: TokenInt, Value: "8", Lineno: 0, Colno: 27},
		{Type: TokenOperator, Value: ">", Lineno: 0, Colno: 29},
		{Type: TokenInt, Value: "9", Lineno: 0, Colno: 31},
		{Type: TokenVariableEnd, Lineno: 0, Colno: 33},
	})

	// Positions are counted in UTF-16 code units, the unit JavaScript counts.
	hasTokens(t, "\U0001F44D{{ 3 }}", Options{}, false, []want{
		{Type: TokenData, Lineno: 0, Colno: 0},
		{Type: TokenVariableStart, Lineno: 0, Colno: 2},
		{Type: TokenInt, Value: "3", Lineno: 0, Colno: 5},
	})
}

func TestStringEscapes(t *testing.T) {
	tz := New(`{{ "a\nb\tc\rd\qe" }}`, Options{})
	tok := nextCode(tz)
	if tok.Type != TokenString {
		t.Fatalf("got type %s", tok.Type)
	}
	if want := "a\nb\tc\rdqe"; tok.Value != want {
		t.Errorf("got %q, want %q", tok.Value, want)
	}
}
