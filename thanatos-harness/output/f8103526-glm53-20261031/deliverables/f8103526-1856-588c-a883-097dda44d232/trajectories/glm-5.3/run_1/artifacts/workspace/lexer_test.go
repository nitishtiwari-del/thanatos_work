package nunjucks

import (
	"testing"
)

// expectedToken describes one token the lexer should produce: its type and,
// when set, its value.
type expectedToken struct {
	typ   string
	value string
	// checkValue and checkPos turn the value and position checks on.
	checkValue bool
	lineno     int
	colno      int
}

// tok checks that the next tokens match the expectations, skipping whitespace
// when withWS is false, as the test helper of the original does.
func expectTokens(t *testing.T, src string, opts *Options, withWS bool, want ...expectedToken) {
	t.Helper()
	tk := newTokenizer(src, opts)
	for i, w := range want {
		tok := tk.nextToken()
		if !withWS {
			for tok != nil && tok.typ == tokenWhitespace {
				tok = tk.nextToken()
			}
		}
		if tok == nil {
			t.Fatalf("lex %q: token %d: got end of source, want %s", src, i, w.typ)
		}
		if tok.typ != w.typ {
			t.Errorf("lex %q: token %d: got type %s, want %s", src, i, tok.typ, w.typ)
		}
		if w.checkValue && tok.value != w.value {
			t.Errorf("lex %q: token %d: got value %q, want %q", src, i, tok.value, w.value)
		}
	}
}

// ts builds an expectation with only a type.
func ts(typ string) expectedToken { return expectedToken{typ: typ} }

// tv builds an expectation with a type and a value.
func tv(typ, value string) expectedToken {
	return expectedToken{typ: typ, value: value, checkValue: true}
}

func TestLexerParsesTemplateData(t *testing.T) {
	tk := newTokenizer("3", nil)
	tok := tk.nextToken()
	if tok.typ != tokenData || tok.value != "3" {
		t.Errorf("lex 3: got (%s, %q), want (data, 3)", tok.typ, tok.value)
	}

	tmpl := "foo bar bizzle 3 [1,2] !@#$%^&*()<>?:\"{}|"
	tk = newTokenizer(tmpl, nil)
	tok = tk.nextToken()
	if tok.typ != tokenData || tok.value != tmpl {
		t.Errorf("got (%s, %q), want (data, %q)", tok.typ, tok.value, tmpl)
	}
}

func TestLexerKeepsTrackOfWhitespace(t *testing.T) {
	expectTokens(t, "data {% 1 2\n   3  %} data", nil, true,
		ts(tokenData),
		ts(tokenBlockStart),
		tv(tokenWhitespace, " "),
		ts(tokenInt),
		tv(tokenWhitespace, " "),
		ts(tokenInt),
		tv(tokenWhitespace, "\n   "),
		ts(tokenInt),
		tv(tokenWhitespace, "  "),
		ts(tokenBlockEnd),
		ts(tokenData))
}

func TestLexerTrimsBlocks(t *testing.T) {
	expectTokens(t, "  {% if true %}\n    foo\n  {% endif %}\n",
		&Options{TrimBlocks: true}, false,
		tv(tokenData, "  "),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBoolean),
		ts(tokenBlockEnd),
		tv(tokenData, "    foo\n  "),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBlockEnd))
}

func TestLexerTrimsWindowsLineEndings(t *testing.T) {
	expectTokens(t, "  {% if true %}\r\n    foo\r\n  {% endif %}\r\n",
		&Options{TrimBlocks: true}, false,
		tv(tokenData, "  "),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBoolean),
		ts(tokenBlockEnd),
		tv(tokenData, "    foo\r\n  "),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBlockEnd))
}

func TestLexerDoesNotTrimCR(t *testing.T) {
	expectTokens(t, "  {% if true %}\r    foo\r\n  {% endif %}\r",
		&Options{TrimBlocks: true}, false,
		tv(tokenData, "  "),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBoolean),
		ts(tokenBlockEnd),
		tv(tokenData, "\r    foo\r\n  "),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBlockEnd),
		tv(tokenData, "\r"))
}

func TestLexerLstripsAndTrimsBlocks(t *testing.T) {
	expectTokens(t, "test\n {% if true %}\n  foo\n {% endif %}\n</div>",
		&Options{LstripBlocks: true, TrimBlocks: true}, false,
		tv(tokenData, "test\n"),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBoolean),
		ts(tokenBlockEnd),
		tv(tokenData, "  foo\n"),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBlockEnd),
		tv(tokenData, "</div>"))
}

func TestLexerLstripsWithoutCollapsingWhitespace(t *testing.T) {
	expectTokens(t, "   {% t %} {% t %}",
		&Options{LstripBlocks: true}, false,
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBlockEnd),
		tv(tokenData, " "),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBlockEnd))
}

func TestLexerParsesVariableStartAndEnd(t *testing.T) {
	expectTokens(t, "data {{ foo }} bar bizzle", nil, false,
		ts(tokenData),
		ts(tokenVariableStart),
		ts(tokenSymbol),
		ts(tokenVariableEnd),
		ts(tokenData))
}

func TestLexerTreatsNonBreakingSpaceAsWhitespace(t *testing.T) {
	tk := newTokenizer("{{\u00A0foo }}", nil)
	tk.nextToken() // variable start
	tk.nextToken() // the non breaking space
	tok := tk.nextToken()
	if tok.typ != tokenSymbol || tok.value != "foo" {
		t.Errorf("got (%s, %q), want (symbol, foo)", tok.typ, tok.value)
	}
}

func TestLexerParsesBlockStartAndEnd(t *testing.T) {
	expectTokens(t, "data {% foo %} bar bizzle", nil, false,
		ts(tokenData),
		ts(tokenBlockStart),
		ts(tokenSymbol),
		ts(tokenBlockEnd),
		ts(tokenData))
}

func TestLexerParsesBasicTypes(t *testing.T) {
	expectTokens(t, "{{ 3 4.5 true false none foo \"hello\" 'boo' r/regex/ }}", nil, false,
		ts(tokenVariableStart),
		ts(tokenInt),
		ts(tokenFloat),
		ts(tokenBoolean),
		ts(tokenBoolean),
		ts(tokenNone),
		ts(tokenSymbol),
		ts(tokenString),
		ts(tokenString),
		ts(tokenRegex),
		ts(tokenVariableEnd))
}

func TestLexerParsesFunctionCalls(t *testing.T) {
	expectTokens(t, "{{ foo(bar) }}", nil, false,
		ts(tokenVariableStart),
		tv(tokenSymbol, "foo"),
		ts(tokenLeftParen),
		tv(tokenSymbol, "bar"),
		ts(tokenRightParen),
		ts(tokenVariableEnd))
}

func TestLexerParsesGroups(t *testing.T) {
	expectTokens(t, "{{ (1, 2, 3) }}", nil, false,
		ts(tokenVariableStart),
		ts(tokenLeftParen),
		ts(tokenInt),
		ts(tokenComma),
		ts(tokenInt),
		ts(tokenComma),
		ts(tokenInt),
		ts(tokenRightParen),
		ts(tokenVariableEnd))
}

func TestLexerParsesArrays(t *testing.T) {
	expectTokens(t, "{{ [1, 2, 3] }}", nil, false,
		ts(tokenVariableStart),
		ts(tokenLeftBracket),
		ts(tokenInt),
		ts(tokenComma),
		ts(tokenInt),
		ts(tokenComma),
		ts(tokenInt),
		ts(tokenRightBracket),
		ts(tokenVariableEnd))
}

func TestLexerParsesDicts(t *testing.T) {
	expectTokens(t, "{{ {one:1, \"two\":2} }}", nil, false,
		ts(tokenVariableStart),
		ts(tokenLeftCurly),
		tv(tokenSymbol, "one"),
		ts(tokenColon),
		tv(tokenInt, "1"),
		ts(tokenComma),
		tv(tokenString, "two"),
		ts(tokenColon),
		tv(tokenInt, "2"),
		ts(tokenRightCurly),
		ts(tokenVariableEnd))
}

func TestLexerParsesBlocksWithoutWhitespace(t *testing.T) {
	expectTokens(t, "data{{hello}}{%if%}data", nil, false,
		ts(tokenData),
		ts(tokenVariableStart),
		tv(tokenSymbol, "hello"),
		ts(tokenVariableEnd),
		ts(tokenBlockStart),
		tv(tokenSymbol, "if"),
		ts(tokenBlockEnd),
		ts(tokenData))
}

func TestLexerParsesFilters(t *testing.T) {
	expectTokens(t, "{{ foo|bar }}", nil, false,
		ts(tokenVariableStart),
		tv(tokenSymbol, "foo"),
		ts(tokenPipe),
		tv(tokenSymbol, "bar"),
		ts(tokenVariableEnd))
}

func TestLexerParsesCommentWithoutData(t *testing.T) {
	// The comment becomes a comment token, and no data token follows it.
	expectTokens(t, "{{ 1 }}{# comment #}", nil, false,
		ts(tokenVariableStart),
		ts(tokenInt),
		ts(tokenVariableEnd),
		tv(tokenComment, "{# comment #}"))
}
