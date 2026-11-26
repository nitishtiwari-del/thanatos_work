package sanitize

import (
	"strings"
	"testing"
	"time"
)

// lex lexes s as CSS and checks that lexing what lexing produced gives the
// same result again, which the original checked with a helper of this name.
func lex(t *testing.T, s string) *cssTokens {
	t.Helper()
	tokens := lexCss(s)
	assertEqMsg(t, lexCss(tokens.normalizedCss).normalizedCss, tokens.normalizedCss,
		"`"+s+"` not idempotent")
	return tokens
}

// tokenTypeNames spells each CSS token type the way the original's
// CssTokens.TokenType toString did, so that the golden strings of the tests
// read as they do in the original.  The indexes are the cssTokenType values.
var tokenTypeNames = [...]string{
	cssIdent:            "IDENT",
	cssDotIdent:         "DOT_IDENT",
	cssFunction:         "FUNCTION",
	cssAt:               "AT",
	cssHashID:           "HASH_ID",
	cssHashUnrestricted: "HASH_UNRESTRICTED",
	cssString:           "STRING",
	cssURL:              "URL",
	cssDelim:            "DELIM",
	cssNumber:           "NUMBER",
	cssPercentage:       "PERCENTAGE",
	cssDimension:        "DIMENSION",
	cssBadDimension:     "BAD_DIMENSION",
	cssUnicodeRange:     "UNICODE_RANGE",
	cssMatch:            "MATCH",
	cssColumn:           "COLUMN",
	cssWhitespace:       "WHITESPACE",
	cssColon:            "COLON",
	cssSemicolon:        "SEMICOLON",
	cssComma:            "COMMA",
	cssLeftSquare:       "LEFT_SQUARE",
	cssRightSquare:      "RIGHT_SQUARE",
	cssLeftParen:        "LEFT_PAREN",
	cssRightParen:       "RIGHT_PAREN",
	cssLeftCurly:        "LEFT_CURLY",
	cssRightCurly:       "RIGHT_CURLY",
}

// tokenTypeNamed returns the token type that the original's
// CssTokens.TokenType.valueOf would give for name, and panics when there is
// none, as the original's would throw.
func tokenTypeNamed(name string) cssTokenType {
	for typ, typeName := range tokenTypeNames {
		if typeName == name {
			return cssTokenType(typ)
		}
	}
	panic("no such token type: " + name)
}

// assertTokens lexes css and checks the tokens against goldens, each given as
// "text:TYPETYPE", or " " for a run of white-space.
func assertTokens(t *testing.T, css string, goldens ...string) {
	t.Helper()
	var expected []string
	for _, golden := range goldens {
		if golden == " " {
			expected = append(expected, " :"+tokenTypeNames[cssWhitespace])
			continue
		}
		colon := strings.LastIndex(golden, ":")
		expected = append(expected,
			golden[:colon]+":"+tokenTypeNames[tokenTypeNamed(golden[colon+1:])])
	}
	var actual []string
	for it := lex(t, css).start(); it.hasToken(); it.advance() {
		actual = append(actual, it.token()+":"+tokenTypeNames[it.typ()])
	}
	assertEqSliceMsg(t, actual, expected, css)
}

// assertLexedCss lexes input and checks the tokens of the result against
// goldens.
func assertLexedCss(t *testing.T, input string, goldens ...string) {
	t.Helper()
	var actual []string
	for it := lex(t, input).start(); it.hasToken(); it.advance() {
		actual = append(actual, it.token())
	}
	assertEqSliceMsg(t, actual, goldens, input)
}

func TestBracketIndices(t *testing.T) {
	tokens := lex(t, "([foo[[||]])")
	assertEq(t, tokens.normalizedCss, "([foo[[||]]])")

	var tokenTexts []string
	var types []cssTokenType
	var partners []int
	for it := tokens.start(); it.hasToken(); {
		types = append(types, it.typ())
		partners = append(partners, tokens.partner(it.tokenIndex))
		tokenTexts = append(tokenTexts, it.token())
		it.advance()
	}
	assertEqSlice(t, tokenTexts,
		[]string{"(", "[", "foo", "[", "[", "||", "]", "]", "]", ")"})
	assertEqSlice(t, types, []cssTokenType{
		cssLeftParen, cssLeftSquare, cssIdent, cssLeftSquare, cssLeftSquare,
		cssColumn, cssRightSquare, cssRightSquare, cssRightSquare,
		cssRightParen})
	// ([foo[[||]]])
	// 012  345 6789
	assertEqSlice(t, partners, []int{9, 8, -1, 7, 6, -1, 4, 3, 1, 0})
}

func TestStringEscaping(t *testing.T) {
	// input, golden.  A golden of "" stands for the original's null: the input
	// lexes to nothing at all.
	tests := []string{
		"''", "''",
		"\"\"", "''",
		"\"\\a\"", "'\\a'",
		"\"\\0d\\0a\"", "'\\d\\a'",
		"'\\000000d'", "'\\0 d'", // too many hex digits
		"'\\1fffff'", "'\ufffd'", // exceeds max codepoint
		"\"'\"", "'\\27'",
		"\"\\\"\"", "'\\22'",
		"'\\\\'", "'\\\\'",
		"'-->'", "'--\\3e'",
		"'</style>'", "'\\3c/style\\3e'",
		"\"<![CDATA[...]]>\"", "'\\3c![CDATA[...]]\\3e'",
		"\"&quot;/*\"", "'\\26quot;/*'",
		"\"\x00AB\"", "'\\0 AB'",
		"\"\x00 AB\"", "'\\0  AB'",
		"\"\x00\\000020AB\"", "'\\0  AB'",
		"\"\x00\\000009AB\"", "'\\0 \tAB'",
		"\"", "",
		"'", "",
		"\"\n", "",
		"\"\r", "",
		"'\f", "",
		"'\\22", "",
		"'foo\\\n", "",
		"'foo\\\r\n", "",
		"//\\a'foo'", "",
		"/*'foo\\2a/'//*/", "",
	}
	for i := 0; i < len(tests); i += 2 {
		input, golden := tests[i], tests[i+1]
		tokens := lex(t, input)
		assertEqMsg(t, tokens.normalizedCss, golden, input)
		it := tokens.start()
		assertEqMsg(t, it.hasToken(), golden != "", input)
		if golden != "" {
			assertEqMsg(t, it.typ(), cssString, input)
			assertEqMsg(t, it.token(), golden, input)
			it.advance()
			assertFalseMsg(t, input, it.hasToken())
		}
	}
}

func TestComments(t *testing.T) {
	assertEq(t, lex(t, "//\x0aa/*z*/b//z*/z\\az\x0ac/*z/**/d//*/\x0c/**/e//f/*//*/g/*z**z*/h").normalizedCss, "a b c d e f g h")
}

func TestNonCommentSlash(t *testing.T) {
	assertEq(t, lex(t, "foo/bar/").normalizedCss, "foo/ bar/")
}

func TestCssTokensCdoCdc(t *testing.T) {
	assertEq(t, lex(t, "||<!-- and --> are ignorable||").normalizedCss, "|| and are ignorable||")
	assertEq(t, lex(t, "<!-\\- and -\\-> are not ignorable").normalizedCss, "< !-- and -- > are not ignorable")
}

func TestIdentReencoding(t *testing.T) {
	// input, golden.  A golden of "" stands for the original's null: the input
	// lexes to nothing at all, and a golden with a type after a colon says what
	// kind of token the input lexes to.
	tests := []string{
		"\\", "",
		"a", "a",
		"\\61", "a",
		"\\061", "a",
		"\\0061", "a",
		"\\00061", "a",
		"\\000061", "a",
		// First character is not an identifier part.
		"\\0000061", "61:NUMBER",
		"\\61 b", "ab",
		"\\61\tb", "ab",
		"\\61\nb", "ab",
		"\\61\fb", "ab",
		"\\61\rb", "ab",
		"ab", "ab",
		"_ab", "_ab",
		"_42", "_42",
		"foo-bar", "foo-bar",
		"-foo-bar", "-foo-bar",
		"\\2d foo-bar", "-foo-bar",
		"-\\66oo-bar", "-foo-bar",
		// \\5c66 is a single escape sequence, not \\5c66 -> \\66 -> f .
		"\\5c66oo-bar", "\u5c66" + "oo-bar",
		"\\22foo-bar", "\u022f" + "oo-bar",
		// \\5c is not a valid identifier
		"\\5c", "5c:BAD_DIMENSION",
		"\\22oo-bar", "22oo-bar:BAD_DIMENSION",
		"\\27oo-bar", "27oo-bar:BAD_DIMENSION",
		// \\34 encodes a digit so slash is dropped.
		"\\34mm", "34mm:DIMENSION",
		// Number ambiguity can arise when - is escaped.
		// We disallow such ambiguity even in the encoded output since it is
		// of little value, and a possible source of confusion.
		// In these cases, the \\ is just dropped.
		"-42", "-42:NUMBER",
		"\\-42", "-42:NUMBER",
	}
	for i := 0; i < len(tests); i += 2 {
		input, golden := tests[i], tests[i+1]
		// Invalid escape sequences can lead to things that are not identifiers
		// once error recovery happens.
		typ := cssIdent
		if golden != "" {
			if colon := strings.LastIndex(golden, ":"); colon >= 0 {
				// Unambiguous since : not allowed in identifier.
				typ = tokenTypeNamed(golden[colon+1:])
				golden = golden[:colon]
			}
		}
		tokens := lex(t, input)
		assertEqMsg(t, tokens.normalizedCss, golden, input)
		it := tokens.start()
		assertEqMsg(t, it.hasToken(), golden != "", input)
		if golden != "" {
			assertEqMsg(t, it.typ(), typ, input)
			assertEqMsg(t, it.token(), golden, input)
			it.advance()
			assertFalseMsg(t, input, it.hasToken())
		}
	}
	// More number ambiguity.
	assertTokens(t, "\\2d 42", "2d:BAD_DIMENSION", " ", "42:NUMBER")
	assertTokens(t, "\\2d\t42", "2d:BAD_DIMENSION", " ", "42:NUMBER")
	assertTokens(t, "\\2d\n42", "2d:BAD_DIMENSION", " ", "42:NUMBER")
}

func TestOrphanedCloseBrackets(t *testing.T) {
	assertEq(t, lex(t, "{foo]bar").normalizedCss, "{foo bar}")
	assertEq(t, lex(t, "(((]]]").normalizedCss, "((( )))")
	assertEq(t, lex(t, "[(])").normalizedCss, "[()]")
	assertEq(t, lex(t, "a(b]c)d").normalizedCss, "a(b c)d")
	assertEq(t, lex(t, "rgb(1]2)").normalizedCss, "rgb(1 2)")
	assertEq(t, lex(t, "foo)bar").normalizedCss, "foo bar")
	assertEq(t, lex(t, ")))(((").normalizedCss, "((()))")
	assertEq(t, lex(t, "{[(}])").normalizedCss, "{[()]}")
	assertEq(t, lex(t, "x]y)z}").normalizedCss, "x y z")
}

func TestOrphanedCloseBracketsAreDroppedInLinearTime(t *testing.T) {
	n := 400000
	sb := jStringBuilderOf(2 * n)
	for i := 0; i < n; i++ {
		sb.Append('(')
	}
	for i := 0; i < n; i++ {
		sb.Append(']')
	}
	css := sb.String()
	// The original ran the lexing under a timeout to check that it takes
	// linear time; Go has no way to stop the lexing, so the goroutine is left
	// to finish on its own when the deadline passes.
	tokens := make(chan *cssTokens, 1)
	go func() { tokens <- lexCss(css) }()
	var lexed *cssTokens
	select {
	case lexed = <-tokens:
	case <-time.After(20 * time.Second):
		t.Fatal("lexing did not finish in twenty seconds")
		return
	}
	assertEq(t, len(lexed.normalizedCss), 2*n+1)
}

func TestAtDirectives(t *testing.T) {
	assertTokens(t, "@import \"foo/bar\"; @ at, @34", "@import:AT", " ", "'foo/bar':STRING", ";:SEMICOLON", " ", "@:DELIM", " ", "at:IDENT", ",:COMMA", " ", "@:DELIM", " ", "34:NUMBER")
}

func TestHash(t *testing.T) {
	assertTokens(t, "#fff #foo #-moz-foo #abcd #abcdef #012f34 #888 #42foo # #", "#fff:HASH_UNRESTRICTED", " ", "#foo:HASH_ID", " ", "#-moz-foo:HASH_ID", " ", "#abcd:HASH_UNRESTRICTED", " ", "#abcdef:HASH_UNRESTRICTED", " ", "#012f34:HASH_UNRESTRICTED", " ", "#888:HASH_UNRESTRICTED", " ", "#42foo:HASH_ID", " ", "#:DELIM", " ", "#:DELIM")
}

func TestSignsAndDots(t *testing.T) {
	assertTokens(t, "- . + +1 + 1 (1 + 1)--> .5 -.5 +.5 ++.5 .foo -", "-:IDENT", " ", ".:DELIM", " ", "+:DELIM", " ", "1:NUMBER", " ", "+:DELIM", " ", "1:NUMBER", " ", "(:LEFT_PAREN", "1:NUMBER", " ", "+:DELIM", " ", "1:NUMBER", "):RIGHT_PAREN", " ", "0.5:NUMBER", " ", "-0.5:NUMBER", " ", "0.5:NUMBER", " ", "+:DELIM", " ", "0.5:NUMBER", " ", ".foo:DOT_IDENT", " ", "-:IDENT")
}

func TestMultiCharPunctuation(t *testing.T) {
	assertTokens(t, "|| ~= === |= =^= $= *= = : % & ~", "||:COLUMN", " ", "~=:MATCH", " ", "=:DELIM", "=:DELIM", "=:DELIM", " ", "|=:MATCH", " ", "=:DELIM", "^=:MATCH", " ", "$=:MATCH", " ", "*=:MATCH", " ", "=:DELIM", " ", "::COLON", " ", "%:DELIM", " ", "&:DELIM", " ", "~:DELIM")
}

func TestCssTokensNul(t *testing.T) {
	assertTokens(t, "\x00")
	assertTokens(t, "\x00x\x00", "x:IDENT")
}

func TestNumbers(t *testing.T) {
	assertTokens(t, "0 -0 +0 0.0 -0.0 -.0 0e12 0e-12 0e+12", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER")
	assertTokens(t, "1 -1 +1 1.0 -1.0 -.1e1 10e-1 .1e+1", "1:NUMBER", " ", "-1:NUMBER", " ", "1:NUMBER", " ", "1:NUMBER", " ", "-1:NUMBER", " ", "-0.1e1:NUMBER", " ", "10e-1:NUMBER", " ", "0.1e1:NUMBER")
	assertTokens(t, ".1 -.1 +.1 0.1 -0.100 -.1e0 10e-2% .01e+01 IN", "0.1:NUMBER", " ", "-0.1:NUMBER", " ", "0.1:NUMBER", " ", "0.1:NUMBER", " ", "-0.1:NUMBER", " ", "-0.1:NUMBER", " ", "10e-2%:PERCENTAGE", " ", "0.01e1in:DIMENSION")
	assertTokens(t, "01234.567890", "1234.56789:NUMBER")
}

func TestCssTokensUrls(t *testing.T) {
	assertTokens(t, ("url() url('..')url( \"foo\" ) URL( f\"/(bar'\\\\baz ) url('foo \\a b')" + "Url( \x80ሴ𐐂\\110000)"), "url(''):URL", " ", "url('..'):URL", "url('foo'):URL", " ", "url('f%22/%28bar%27%5cbaz'):URL", " ", "url('foo%20%0ab'):URL", "url('%c2%80%e1%88%b4%f0%90%90%82%ef%bf%bd'):URL")
}

func TestFunctions(t *testing.T) {
	assertTokens(t, "( rgb(0,0,0) rgba(0,50%,0,100%)", "(:LEFT_PAREN", " ", "rgb(:FUNCTION", "0:NUMBER", ",:COMMA", "0:NUMBER", ",:COMMA", "0:NUMBER", "):RIGHT_PAREN", " ", "rgba(:FUNCTION", "0:NUMBER", ",:COMMA", "50%:PERCENTAGE", ",:COMMA", "0:NUMBER", ",:COMMA", "100%:PERCENTAGE", "):RIGHT_PAREN", "):RIGHT_PAREN")
}

func TestUnicodeRanges(t *testing.T) {
	assertTokens(t, ("U+2028 U+000-49F U+2000-27FF U+2900-2BFF U+1D400-1D7FF" + " u+ff?? u+d8??-dc??"), "U+2028:UNICODE_RANGE", " ", "U+000-49f:UNICODE_RANGE", " ", "U+2000-27ff:UNICODE_RANGE", " ", "U+2900-2bff:UNICODE_RANGE", " ", "U+1d400-1d7ff:UNICODE_RANGE", " ", "U+ff??:UNICODE_RANGE", " ", "U+d8??:UNICODE_RANGE", " ", "-dc:IDENT", "?:DELIM", "?:DELIM")
	assertTokens(t, "U+?", "U:IDENT", "+:DELIM", " ", "?:DELIM")
}

func TestUnicodeRangeWithDanglingDash(t *testing.T) {
	assertTokens(t, "U+a-x", "U+a:UNICODE_RANGE", " ", "-x:IDENT")
	assertTokens(t, "u+ABCDEF-x", "U+abcdef:UNICODE_RANGE", " ", "-x:IDENT")
	assertTokens(t, "U+a-", "U+a:UNICODE_RANGE", " ", "-:IDENT")
	assertTokens(t, "U+a- *", "U+a:UNICODE_RANGE", " ", "-:IDENT", " ", "*:DELIM")
	assertTokens(t, "U+a-.5", "U+a:UNICODE_RANGE", " ", "-0.5:NUMBER")
	assertTokens(t, "U+a-->*", "U+a:UNICODE_RANGE", " ", "*:DELIM")
	assertTokens(t, "U+a-b-x", "U+a-b:UNICODE_RANGE", "-x:IDENT")
}

func TestTokenMerging(t *testing.T) {
	assertTokens(t, "/\\* */", "/:DELIM", " ", "*:DELIM", " ", "*:DELIM", "/:DELIM")
	assertTokens(t, "/\\/", "/:DELIM", " ", "/:DELIM")
	assertTokens(t, "url\\('evil:magic()') uRl\\('.')", "(:LEFT_PAREN", "'evil:magic()':STRING", "):RIGHT_PAREN", " ", "(:LEFT_PAREN", "'.':STRING", "):RIGHT_PAREN")
	assertTokens(t, "foo\\(1,2)", "foo:IDENT", " ", "(:LEFT_PAREN", "1:NUMBER", ",:COMMA", "2:NUMBER", "):RIGHT_PAREN")
}

func TestLex01(t *testing.T) {
	assertLexedCss(t, (((("body {\x0a" + "\x09color:green;\x0a") + "}\x0d\x0a") + "\x0a") + "div#foo { content:\"bar{foo}\"; }"), "body", " ", "{", " ", "color", ":", "green", ";", " ", "}", " ", "div", "#foo", " ", "{", " ", "content", ":", "'bar{foo}'", ";", " ", "}")
}

func TestLex02(t *testing.T) {
	assertLexedCss(t, (("body div {\x0a" + "\x09color:red;\x0a") + "}\x0a"), "body", " ", "div", " ", "{", " ", "color", ":", "red", ";", " ", "}")
}

func TestLex03(t *testing.T) {
	assertLexedCss(t, (((((("div#foo { background:url(img/blubb.png) top left repeat-y; }\x0a" + "\x0a") + "body { font-family:Verdana, Geneva, Arial, Helvetica, sans-serif; font-size:12px; }\x0a") + "\x0a") + "@import url(\"foo.css\");\x0a") + "\x0a") + "@import \"bar.css\" screen;"), "div", "#foo", " ", "{", " ", "background", ":", "url('img/blubb.png')", " ", "top", " ", "left", " ", "repeat-y", ";", " ", "}", " ", "body", " ", "{", " ", "font-family", ":", "Verdana", ",", " ", "Geneva", ",", " ", "Arial", ",", " ", "Helvetica", ",", " ", "sans-serif", ";", " ", "font-size", ":", "12px", ";", " ", "}", " ", "@import", " ", "url('foo.css')", ";", " ", "@import", " ", "'bar.css'", " ", "screen", ";")
}

func TestLex04(t *testing.T) {
	assertLexedCss(t, (((((((((((("\x0a" + "\x0a") + "/* Komentar! */\x0a") + "@media projection {\x0a") + "\x09#blubb {\x0a") + "\x09\x09font-weight: /* Komentar! */ bold;\x0a") + "\x09\x09content:';{!\"\"())!\"';\x0a") + "\x09}\x0a") + "}\x0a") + "#gnnf{\x0a") + "\x09background:green url('img/beispiel.png') top left no-repeat;\x0a") + "\x09text-align:left\x0a") + "}"), "@media", " ", "projection", " ", "{", " ", "#blubb", " ", "{", " ", "font-weight", ":", " ", "bold", ";", " ", "content", ":", "';{!\\22\\22())!\\22'", ";", " ", "}", " ", "}", " ", "#gnnf", "{", " ", "background", ":", "green", " ", "url('img/beispiel.png')", " ", "top", " ", "left", " ", "no-repeat", ";", " ", "text-align", ":", "left", " ", "}")
}

func TestLex05(t *testing.T) {
	assertLexedCss(t, (((((((((((("/**\x0a" + " * FETTER Komentar!\x0a") + " * \x0a") + " * Bla bla bla\x0a") + " */\x0a") + "@media screen {\x0a") + "\x09#test[foo] {\x0a") + "\x09\x09color:red !important;\x0a") + "\x09}\x0a") + "\x09#test[foo] {\x0a") + "\x09\x09color:blue;\x0a") + "\x09}\x0a") + "}"), "@media", " ", "screen", " ", "{", " ", "#test", "[", "foo", "]", " ", "{", " ", "color", ":", "red", " ", "!", "important", ";", " ", "}", " ", "#test", "[", "foo", "]", " ", "{", " ", "color", ":", "blue", ";", " ", "}", " ", "}")
}

func TestLex06(t *testing.T) {
	assertLexedCss(t, ((("#blah[rel=\"/{_-;!\"] div > #blargh span.narf {\x0a" + "\x09background:green;\x0a") + "\x09text-align:left;\x0a") + "}"), "#blah", "[", "rel", "=", "'/{_-;!'", "]", " ", "div", " ", ">", " ", "#blargh", " ", "span", ".narf", " ", "{", " ", "background", ":", "green", ";", " ", "text-align", ":", "left", ";", " ", "}")
}

func TestLex07(t *testing.T) {
	assertLexedCss(t, (((((("/* Komentar! */\x0a" + "@media print {\x0a") + "\x09#gnarf {\x0a") + "\x09\x09font-weight:normal;\x0a") + "\x09\x09font-size:2em\x0a") + "\x09}\x0a") + "}"), "@media", " ", "print", " ", "{", " ", "#gnarf", " ", "{", " ", "font-weight", ":", "normal", ";", " ", "font-size", ":", "2em", " ", "}", " ", "}")
}

func TestLex08(t *testing.T) {
	assertLexedCss(t, (("#foobar {\x0a" + "\x09font-family:\"Trebuchet MS\", Verdana, Arial, sans-serif;\x0a") + "}"), "#foobar", " ", "{", " ", "font-family", ":", "'Trebuchet MS'", ",", " ", "Verdana", ",", " ", "Arial", ",", " ", "sans-serif", ";", " ", "}")
}

func TestLex09(t *testing.T) {
	assertLexedCss(t, ("p { color:red !important; }\x0a" + ".foo { color:green; }"), "p", " ", "{", " ", "color", ":", "red", " ", "!", "important", ";", " ", "}", " ", ".foo", " ", "{", " ", "color", ":", "green", ";", " ", "}")
}

func TestLex10(t *testing.T) {
	assertLexedCss(t, ((((((((((((((((("@media screen{\x0a" + "\x09#wrapper {\x0a") + "\x09\x09color:blue;\x0a") + "\x09\x09font-weight:bold !important;\x0a") + "\x09\x09text-decoration:underline;\x0a") + "\x09}\x0a") + "\x09#wrapper {\x0a") + "\x09\x09color:red;\x0a") + "\x09\x09font-weight:normal;\x0a") + "\x09\x09font-style:italic;\x0a") + "\x09}\x0a") + "}\x0a") + "\x0a") + "@media print {\x0a") + "\x09#wrapper {\x0a") + "\x09\x09color:green;\x0a") + "\x09}\x0a") + "}"), "@media", " ", "screen", "{", " ", "#wrapper", " ", "{", " ", "color", ":", "blue", ";", " ", "font-weight", ":", "bold", " ", "!", "important", ";", " ", "text-decoration", ":", "underline", ";", " ", "}", " ", "#wrapper", " ", "{", " ", "color", ":", "red", ";", " ", "font-weight", ":", "normal", ";", " ", "font-style", ":", "italic", ";", " ", "}", " ", "}", " ", "@media", " ", "print", " ", "{", " ", "#wrapper", " ", "{", " ", "color", ":", "green", ";", " ", "}", " ", "}")
}

func TestLex11(t *testing.T) {
	assertLexedCss(t, ((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((("\x0a" + "ADDRESS,\x0a") + "BLOCKQUOTE, \x0a") + "BODY, DD, DIV, \x0a") + "DL, DT, \x0a") + "FIELDSET, FORM,\x0a") + "FRAME, FRAMESET,\x0a") + "H1, H2, H3, H4, \x0a") + "H5, H6, IFRAME, \x0a") + "NOFRAMES, \x0a") + "OBJECT, OL, P, \x0a") + "UL, APPLET, \x0a") + "CENTER, DIR, \x0a") + "HR, MENU, PRE   { display: block }\x0a") + "LI              { display: list-item }\x0a") + "HEAD            { display: none }\x0a") + "TABLE           { display: table }\x0a") + "TR              { display: table-row }\x0a") + "THEAD           { display: table-header-group }\x0a") + "TBODY           { display: table-row-group }\x0a") + "TFOOT           { display: table-footer-group }\x0a") + "COL             { display: table-column }\x0a") + "COLGROUP        { display: table-column-group }\x0a") + "TD, TH          { display: table-cell }\x0a") + "CAPTION         { display: table-caption }\x0a") + "TH              { font-weight: bolder; text-align: center }\x0a") + "CAPTION         { text-align: center }\x0a") + "BODY            { padding: 8px; line-height: 1.33 }\x0a") + "H1              { font-size: 2em; margin: .67em 0 }\x0a") + "H2              { font-size: 1.5em; margin: .83em 0 }\x0a") + "H3              { font-size: 1.17em; margin: 1em 0 }\x0a") + "H4, P,\x0a") + "BLOCKQUOTE, UL,\x0a") + "FIELDSET, FORM,\x0a") + "OL, DL, DIR,\x0a") + "MENU            { margin: 1.33em 0 }\x0a") + "H5              { font-size: .83em; line-height: 1.17em; margin: 1.67em 0 }\x0a") + "H6              { font-size: .67em; margin: 2.33em 0 }\x0a") + "H1, H2, H3, H4,\x0a") + "H5, H6, B,\x0a") + "STRONG          { font-weight: bolder }\x0a") + "BLOCKQUOTE      { margin-left: 40px; margin-right: 40px }\x0a") + "I, CITE, EM,\x0a") + "VAR, ADDRESS    { font-style: italic }\x0a") + "PRE, TT, CODE,\x0a") + "KBD, SAMP       { font-family: monospace }\x0a") + "PRE             { white-space: pre }\x0a") + "BIG             { font-size: 1.17em }\x0a") + "SMALL, SUB, SUP { font-size: .83em }\x0a") + "SUB             { vertical-align: sub }\x0a") + "SUP             { vertical-align: super }\x0a") + "S, STRIKE, DEL  { text-decoration: line-through }\x0a") + "HR              { border: 1px inset }\x0a") + "OL, UL, DIR,\x0a") + "MENU, DD        { margin-left: 40px }\x0a") + "OL              { list-style-type: decimal }\x0a") + "OL UL, UL OL,\x0a") + "UL UL, OL OL    { margin-top: 0; margin-bottom: 0 }\x0a") + "U, INS          { text-decoration: underline }\x0a") + "CENTER          { text-align: center }\x0a") + "BR:before       { content: \"\\A\" }\x0a") + "COLOR_NOHASH\x09{ color:987E81 }"), "ADDRESS", ",", " ", "BLOCKQUOTE", ",", " ", "BODY", ",", " ", "DD", ",", " ", "DIV", ",", " ", "DL", ",", " ", "DT", ",", " ", "FIELDSET", ",", " ", "FORM", ",", " ", "FRAME", ",", " ", "FRAMESET", ",", " ", "H1", ",", " ", "H2", ",", " ", "H3", ",", " ", "H4", ",", " ", "H5", ",", " ", "H6", ",", " ", "IFRAME", ",", " ", "NOFRAMES", ",", " ", "OBJECT", ",", " ", "OL", ",", " ", "P", ",", " ", "UL", ",", " ", "APPLET", ",", " ", "CENTER", ",", " ", "DIR", ",", " ", "HR", ",", " ", "MENU", ",", " ", "PRE", " ", "{", " ", "display", ":", " ", "block", " ", "}", " ", "LI", " ", "{", " ", "display", ":", " ", "list-item", " ", "}", " ", "HEAD", " ", "{", " ", "display", ":", " ", "none", " ", "}", " ", "TABLE", " ", "{", " ", "display", ":", " ", "table", " ", "}", " ", "TR", " ", "{", " ", "display", ":", " ", "table-row", " ", "}", " ", "THEAD", " ", "{", " ", "display", ":", " ", "table-header-group", " ", "}", " ", "TBODY", " ", "{", " ", "display", ":", " ", "table-row-group", " ", "}", " ", "TFOOT", " ", "{", " ", "display", ":", " ", "table-footer-group", " ", "}", " ", "COL", " ", "{", " ", "display", ":", " ", "table-column", " ", "}", " ", "COLGROUP", " ", "{", " ", "display", ":", " ", "table-column-group", " ", "}", " ", "TD", ",", " ", "TH", " ", "{", " ", "display", ":", " ", "table-cell", " ", "}", " ", "CAPTION", " ", "{", " ", "display", ":", " ", "table-caption", " ", "}", " ", "TH", " ", "{", " ", "font-weight", ":", " ", "bolder", ";", " ", "text-align", ":", " ", "center", " ", "}", " ", "CAPTION", " ", "{", " ", "text-align", ":", " ", "center", " ", "}", " ", "BODY", " ", "{", " ", "padding", ":", " ", "8px", ";", " ", "line-height", ":", " ", "1.33", " ", "}", " ", "H1", " ", "{", " ", "font-size", ":", " ", "2em", ";", " ", "margin", ":", " ", "0.67em", " ", "0", " ", "}", " ", "H2", " ", "{", " ", "font-size", ":", " ", "1.5em", ";", " ", "margin", ":", " ", "0.83em", " ", "0", " ", "}", " ", "H3", " ", "{", " ", "font-size", ":", " ", "1.17em", ";", " ", "margin", ":", " ", "1em", " ", "0", " ", "}", " ", "H4", ",", " ", "P", ",", " ", "BLOCKQUOTE", ",", " ", "UL", ",", " ", "FIELDSET", ",", " ", "FORM", ",", " ", "OL", ",", " ", "DL", ",", " ", "DIR", ",", " ", "MENU", " ", "{", " ", "margin", ":", " ", "1.33em", " ", "0", " ", "}", " ", "H5", " ", "{", " ", "font-size", ":", " ", "0.83em", ";", " ", "line-height", ":", " ", "1.17em", ";", " ", "margin", ":", " ", "1.67em", " ", "0", " ", "}", " ", "H6", " ", "{", " ", "font-size", ":", " ", "0.67em", ";", " ", "margin", ":", " ", "2.33em", " ", "0", " ", "}", " ", "H1", ",", " ", "H2", ",", " ", "H3", ",", " ", "H4", ",", " ", "H5", ",", " ", "H6", ",", " ", "B", ",", " ", "STRONG", " ", "{", " ", "font-weight", ":", " ", "bolder", " ", "}", " ", "BLOCKQUOTE", " ", "{", " ", "margin-left", ":", " ", "40px", ";", " ", "margin-right", ":", " ", "40px", " ", "}", " ", "I", ",", " ", "CITE", ",", " ", "EM", ",", " ", "VAR", ",", " ", "ADDRESS", " ", "{", " ", "font-style", ":", " ", "italic", " ", "}", " ", "PRE", ",", " ", "TT", ",", " ", "CODE", ",", " ", "KBD", ",", " ", "SAMP", " ", "{", " ", "font-family", ":", " ", "monospace", " ", "}", " ", "PRE", " ", "{", " ", "white-space", ":", " ", "pre", " ", "}", " ", "BIG", " ", "{", " ", "font-size", ":", " ", "1.17em", " ", "}", " ", "SMALL", ",", " ", "SUB", ",", " ", "SUP", " ", "{", " ", "font-size", ":", " ", "0.83em", " ", "}", " ", "SUB", " ", "{", " ", "vertical-align", ":", " ", "sub", " ", "}", " ", "SUP", " ", "{", " ", "vertical-align", ":", " ", "super", " ", "}", " ", "S", ",", " ", "STRIKE", ",", " ", "DEL", " ", "{", " ", "text-decoration", ":", " ", "line-through", " ", "}", " ", "HR", " ", "{", " ", "border", ":", " ", "1px", " ", "inset", " ", "}", " ", "OL", ",", " ", "UL", ",", " ", "DIR", ",", " ", "MENU", ",", " ", "DD", " ", "{", " ", "margin-left", ":", " ", "40px", " ", "}", " ", "OL", " ", "{", " ", "list-style-type", ":", " ", "decimal", " ", "}", " ", "OL", " ", "UL", ",", " ", "UL", " ", "OL", ",", " ", "UL", " ", "UL", ",", " ", "OL", " ", "OL", " ", "{", " ", "margin-top", ":", " ", "0", ";", " ", "margin-bottom", ":", " ", "0", " ", "}", " ", "U", ",", " ", "INS", " ", "{", " ", "text-decoration", ":", " ", "underline", " ", "}", " ", "CENTER", " ", "{", " ", "text-align", ":", " ", "center", " ", "}", " ", "BR", ":", "before", " ", "{", " ", "content", ":", " ", "'\\a'", " ", "}", " ", "COLOR_NOHASH", " ", "{", " ", "color", ":", "987e81", " ", "}")
}

func TestLex12(t *testing.T) {
	assertLexedCss(t, (((("/* An example of style for HTML 4.0's ABBR/ACRONYM elements */\x0a" + "\x0a") + "ABBR, ACRONYM   { font-variant: small-caps; letter-spacing: 0.1em }\x0a") + "A[href]         { text-decoration: underline }\x0a") + ":focus          { outline: thin dotted invert }"), "ABBR", ",", " ", "ACRONYM", " ", "{", " ", "font-variant", ":", " ", "small-caps", ";", " ", "letter-spacing", ":", " ", "0.1em", " ", "}", " ", "A", "[", "href", "]", " ", "{", " ", "text-decoration", ":", " ", "underline", " ", "}", " ", ":", "focus", " ", "{", " ", "outline", ":", " ", "thin", " ", "dotted", " ", "invert", " ", "}")
}

func TestLex13(t *testing.T) {
	assertLexedCss(t, (((((((((((((("/* Begin bidirectionality settings (do not change) */\x0a" + "BDO[DIR=\"ltr\"]  { direction: ltr; unicode-bidi: bidi-override }\x0a") + "BDO[DIR=\"rtl\"]  { direction: rtl; unicode-bidi: bidi-override }\x0a") + "\x0a") + "*[DIR=\"ltr\"]    { direction: ltr; unicode-bidi: embed }\x0a") + "*[DIR=\"rtl\"]    { direction: rtl; unicode-bidi: embed }\x0a") + "\x0a") + "/* Elements that are block-level in HTML4 */\x0a") + "ADDRESS, BLOCKQUOTE, BODY, DD, DIV, DL, DT, FIELDSET, \x0a") + "FORM, FRAME, FRAMESET, H1, H2, H3, H4, H5, H6, IFRAME,\x0a") + "NOSCRIPT, NOFRAMES, OBJECT, OL, P, UL, APPLET, CENTER, \x0a") + "DIR, HR, MENU, PRE, LI, TABLE, TR, THEAD, TBODY, TFOOT, \x0a") + "COL, COLGROUP, TD, TH, CAPTION \x0a") + "                { unicode-bidi: embed }\x0a") + "/* End bidi settings */"), "BDO", "[", "DIR", "=", "'ltr'", "]", " ", "{", " ", "direction", ":", " ", "ltr", ";", " ", "unicode-bidi", ":", " ", "bidi-override", " ", "}", " ", "BDO", "[", "DIR", "=", "'rtl'", "]", " ", "{", " ", "direction", ":", " ", "rtl", ";", " ", "unicode-bidi", ":", " ", "bidi-override", " ", "}", " ", "*", "[", "DIR", "=", "'ltr'", "]", " ", "{", " ", "direction", ":", " ", "ltr", ";", " ", "unicode-bidi", ":", " ", "embed", " ", "}", " ", "*", "[", "DIR", "=", "'rtl'", "]", " ", "{", " ", "direction", ":", " ", "rtl", ";", " ", "unicode-bidi", ":", " ", "embed", " ", "}", " ", "ADDRESS", ",", " ", "BLOCKQUOTE", ",", " ", "BODY", ",", " ", "DD", ",", " ", "DIV", ",", " ", "DL", ",", " ", "DT", ",", " ", "FIELDSET", ",", " ", "FORM", ",", " ", "FRAME", ",", " ", "FRAMESET", ",", " ", "H1", ",", " ", "H2", ",", " ", "H3", ",", " ", "H4", ",", " ", "H5", ",", " ", "H6", ",", " ", "IFRAME", ",", " ", "NOSCRIPT", ",", " ", "NOFRAMES", ",", " ", "OBJECT", ",", " ", "OL", ",", " ", "P", ",", " ", "UL", ",", " ", "APPLET", ",", " ", "CENTER", ",", " ", "DIR", ",", " ", "HR", ",", " ", "MENU", ",", " ", "PRE", ",", " ", "LI", ",", " ", "TABLE", ",", " ", "TR", ",", " ", "THEAD", ",", " ", "TBODY", ",", " ", "TFOOT", ",", " ", "COL", ",", " ", "COLGROUP", ",", " ", "TD", ",", " ", "TH", ",", " ", "CAPTION", " ", "{", " ", "unicode-bidi", ":", " ", "embed", " ", "}")
}

func TestLex14(t *testing.T) {
	assertLexedCss(t, (((((((("\x0a" + "@media print {\x0a") + "  /* @page         { margin: 10% }  */ /* not allowed according to spec */\x0a") + "  H1, H2, H3,\x0a") + "  H4, H5, H6    { page-break-after: avoid; page-break-inside: avoid }\x0a") + "  BLOCKQUOTE, \x0a") + "  PRE           { page-break-inside: avoid }\x0a") + "  UL, OL, DL    { page-break-before: avoid }\x0a") + "}"), "@media", " ", "print", " ", "{", " ", "H1", ",", " ", "H2", ",", " ", "H3", ",", " ", "H4", ",", " ", "H5", ",", " ", "H6", " ", "{", " ", "page-break-after", ":", " ", "avoid", ";", " ", "page-break-inside", ":", " ", "avoid", " ", "}", " ", "BLOCKQUOTE", ",", " ", "PRE", " ", "{", " ", "page-break-inside", ":", " ", "avoid", " ", "}", " ", "UL", ",", " ", "OL", ",", " ", "DL", " ", "{", " ", "page-break-before", ":", " ", "avoid", " ", "}", " ", "}")
}

func TestLex15(t *testing.T) {
	assertLexedCss(t, (((((((((((((((((((((("@media speech {\x0a" + "  H1, H2, H3, \x0a") + "  H4, H5, H6    { voice-family: paul, male; stress: 20; richness: 90 }\x0a") + "  H1            { pitch: x-low; pitch-range: 90 }\x0a") + "  H2            { pitch: x-low; pitch-range: 80 }\x0a") + "  H3            { pitch: low; pitch-range: 70 }\x0a") + "  H4            { pitch: medium; pitch-range: 60 }\x0a") + "  H5            { pitch: medium; pitch-range: 50 }\x0a") + "  H6            { pitch: medium; pitch-range: 40 }\x0a") + "  LI, DT, DD    { pitch: medium; richness: 60 }\x0a") + "  DT            { stress: 80 }\x0a") + "  PRE, CODE, TT { pitch: medium; pitch-range: 0; stress: 0; richness: 80 }\x0a") + "  EM            { pitch: medium; pitch-range: 60; stress: 60; richness: 50 }\x0a") + "  STRONG        { pitch: medium; pitch-range: 60; stress: 90; richness: 90 }\x0a") + "  DFN           { pitch: high; pitch-range: 60; stress: 60 }\x0a") + "  S, STRIKE     { richness: 0 }\x0a") + "  I             { pitch: medium; pitch-range: 60; stress: 60; richness: 50 }\x0a") + "  B             { pitch: medium; pitch-range: 60; stress: 90; richness: 90 }\x0a") + "  U             { richness: 0 }\x0a") + "  A:link        { voice-family: harry, male }\x0a") + "  A:visited     { voice-family: betty, female }\x0a") + "  A:active      { voice-family: betty, female; pitch-range: 80; pitch: x-high }\x0a") + "}"), "@media", " ", "speech", " ", "{", " ", "H1", ",", " ", "H2", ",", " ", "H3", ",", " ", "H4", ",", " ", "H5", ",", " ", "H6", " ", "{", " ", "voice-family", ":", " ", "paul", ",", " ", "male", ";", " ", "stress", ":", " ", "20", ";", " ", "richness", ":", " ", "90", " ", "}", " ", "H1", " ", "{", " ", "pitch", ":", " ", "x-low", ";", " ", "pitch-range", ":", " ", "90", " ", "}", " ", "H2", " ", "{", " ", "pitch", ":", " ", "x-low", ";", " ", "pitch-range", ":", " ", "80", " ", "}", " ", "H3", " ", "{", " ", "pitch", ":", " ", "low", ";", " ", "pitch-range", ":", " ", "70", " ", "}", " ", "H4", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "pitch-range", ":", " ", "60", " ", "}", " ", "H5", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "pitch-range", ":", " ", "50", " ", "}", " ", "H6", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "pitch-range", ":", " ", "40", " ", "}", " ", "LI", ",", " ", "DT", ",", " ", "DD", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "richness", ":", " ", "60", " ", "}", " ", "DT", " ", "{", " ", "stress", ":", " ", "80", " ", "}", " ", "PRE", ",", " ", "CODE", ",", " ", "TT", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "pitch-range", ":", " ", "0", ";", " ", "stress", ":", " ", "0", ";", " ", "richness", ":", " ", "80", " ", "}", " ", "EM", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "pitch-range", ":", " ", "60", ";", " ", "stress", ":", " ", "60", ";", " ", "richness", ":", " ", "50", " ", "}", " ", "STRONG", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "pitch-range", ":", " ", "60", ";", " ", "stress", ":", " ", "90", ";", " ", "richness", ":", " ", "90", " ", "}", " ", "DFN", " ", "{", " ", "pitch", ":", " ", "high", ";", " ", "pitch-range", ":", " ", "60", ";", " ", "stress", ":", " ", "60", " ", "}", " ", "S", ",", " ", "STRIKE", " ", "{", " ", "richness", ":", " ", "0", " ", "}", " ", "I", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "pitch-range", ":", " ", "60", ";", " ", "stress", ":", " ", "60", ";", " ", "richness", ":", " ", "50", " ", "}", " ", "B", " ", "{", " ", "pitch", ":", " ", "medium", ";", " ", "pitch-range", ":", " ", "60", ";", " ", "stress", ":", " ", "90", ";", " ", "richness", ":", " ", "90", " ", "}", " ", "U", " ", "{", " ", "richness", ":", " ", "0", " ", "}", " ", "A", ":", "link", " ", "{", " ", "voice-family", ":", " ", "harry", ",", " ", "male", " ", "}", " ", "A", ":", "visited", " ", "{", " ", "voice-family", ":", " ", "betty", ",", " ", "female", " ", "}", " ", "A", ":", "active", " ", "{", " ", "voice-family", ":", " ", "betty", ",", " ", "female", ";", " ", "pitch-range", ":", " ", "80", ";", " ", "pitch", ":", " ", "x-high", " ", "}", " ", "}")
}

func TestLex16(t *testing.T) {
	assertLexedCss(t, "FOO > BAR + BAZ {  }", "FOO", " ", ">", " ", "BAR", " ", "+", " ", "BAZ", " ", "{", " ", "}")
}

func TestLex17(t *testing.T) {
	assertLexedCss(t, ((("A[href] BOO[zwop |= \"hello\"]:blinky {\x0a" + "  color: #fff;\x0a") + "  background: +#000000 ! important\x0a") + "}"), "A", "[", "href", "]", " ", "BOO", "[", "zwop", " ", "|=", " ", "'hello'", "]", ":", "blinky", " ", "{", " ", "color", ":", " ", "#fff", ";", " ", "background", ":", " ", "+", " ", "#000000", " ", "!", " ", "important", " ", "}")
}

func TestLex18(t *testing.T) {
	assertLexedCss(t, ((".myclass[attr ~= almost] #id:hover(languidly) {\x0a" + "  font-weight: super(bold / italic)\x0a") + "}"), ".myclass", "[", "attr", " ", "~=", " ", "almost", "]", " ", "#id", ":", "hover(", "languidly", ")", " ", "{", " ", "font-weight", ":", " ", "super(", "bold", " ", "/", " ", "italic", ")", " ", "}")
}

func TestLex19(t *testing.T) {
	assertLexedCss(t, ((((("/* The RHS of the attribute comparison operators parse to quoted\x0a" + " * parse to quoted strings since they are surrounded by quotes. */\x0a") + "foo[attr = 'bar'] {}\x0a") + "foo[attr = \"bar\"] {}\x0a") + "foo[attr ~= 'bar baz'] {}\x0a") + "foo[attr |= 'bar-baz'] {}"), "foo", "[", "attr", " ", "=", " ", "'bar'", "]", " ", "{", "}", " ", "foo", "[", "attr", " ", "=", " ", "'bar'", "]", " ", "{", "}", " ", "foo", "[", "attr", " ", "~=", " ", "'bar baz'", "]", " ", "{", "}", " ", "foo", "[", "attr", " ", "|=", " ", "'bar-baz'", "]", " ", "{", "}")
}

func TestLex20(t *testing.T) {
	assertLexedCss(t, ((("/* The RHS of the attribute comparison operator in the following cases\x0a" + " * will parse to an IdentLiteral since it is unquoted. */\x0a") + "foo[attr = bar] {}\x0a") + "foo[attr |= bar-baz] {}"), "foo", "[", "attr", " ", "=", " ", "bar", "]", " ", "{", "}", " ", "foo", "[", "attr", " ", "|=", " ", "bar-baz", "]", " ", "{", "}")
}

func TestLex21(t *testing.T) {
	assertLexedCss(t, "foo.bar { }", "foo", ".bar", " ", "{", " ", "}")
}

func TestLex22(t *testing.T) {
	assertLexedCss(t, "foo .bar { }", "foo", " ", ".bar", " ", "{", " ", "}")
}

func TestLex23(t *testing.T) {
	assertLexedCss(t, "foo .quoted { content: 'contains \\'quotes\\'' }", "foo", " ", ".quoted", " ", "{", " ", "content", ":", " ", "'contains \\27quotes\\27'", " ", "}")
}

func TestLex24(t *testing.T) {
	assertLexedCss(t, "foo .dquoted { content: \"'contains'\\\\\\\"double quotes\\\"\" }", "foo", " ", ".dquoted", " ", "{", " ", "content", ":", " ", "'\\27 contains\\27\\\\\\22 double quotes\\22'", " ", "}")
}

func TestLex25(t *testing.T) {
	assertLexedCss(t, (("foo .long { content: 'spans \\\x0a" + "multiple \\\x0a") + "lines' }\x0a"), "foo", " ", ".long", " ", "{", " ", "content", ":", " ", "'spans multiple lines'", " ", "}")
}

func TestLex26(t *testing.T) {
	assertLexedCss(t, "foo .extended-unicode { content: 'a1 \\61\\31  \\0000611 \\000061 1 \\0061\\0031' }", "foo", " ", ".extended-unicode", " ", "{", " ", "content", ":", " ", "'a1 a1 a1 a1 a1'", " ", "}")
}

func TestLex27(t *testing.T) {
	assertLexedCss(t, (("/* CSS 2.1 allows _ in identifiers */\x0a" + "#a_b {}\x0a") + ".a_b {}"), "#a_b", " ", "{", "}", " ", ".a_b", " ", "{", "}")
}

func TestLex28(t *testing.T) {
	assertLexedCss(t, (("#xxx {\x0a" + "  filter:alpha(opacity=50);\x0a") + "}"), "#xxx", " ", "{", " ", "filter", ":", "alpha(", "opacity", "=", "50", ")", ";", " ", "}")
}

func TestLex29(t *testing.T) {
	assertLexedCss(t, ("p { margin: -3px -3px }\x0a" + "p { margin: -3px 3px }"), "p", " ", "{", " ", "margin", ":", " ", "-3px", " ", "-3px", " ", "}", " ", "p", " ", "{", " ", "margin", ":", " ", "-3px", " ", "3px", " ", "}")
}

func TestLex30(t *testing.T) {
	assertLexedCss(t, (("<!-- \x0a" + "p { content: '-->foo<!--' }  /* - -> bar <!--- */\x0a") + "-->"), "p", " ", "{", " ", "content", ":", " ", "'--\\3e foo\\3c!--'", " ", "}")
}

func TestLex31(t *testing.T) {
	assertLexedCss(t, (("@bogus hello {\x0a" + "  balanced { curly \"brackets\" };\x0a") + "}"), "@bogus", " ", "hello", " ", "{", " ", "balanced", " ", "{", " ", "curly", " ", "'brackets'", " ", "}", ";", " ", "}")
}

func TestLex32(t *testing.T) {
	assertLexedCss(t, ("/* Not treated as part of the bogus symbol block */\x0a" + "* { color: red }"), "*", " ", "{", " ", "color", ":", " ", "red", " ", "}")
}

func TestLex33(t *testing.T) {
	assertLexedCss(t, "@unknown('hi');", "@unknown", "(", "'hi'", ")", ";")
}

func TestLex34(t *testing.T) {
	assertLexedCss(t, ((((((("/* list applies to body, input, and td.  Extraneous , skip. */\x0a" + "body, input, , td {\x0a") + "  /* missing property name causes skip until ; */\x0a") + "  Arial, sans-serif;\x0a") + "  color: blue;\x0a") + "  /* missing value.  skipped. */\x0a") + "  background-color:\x0a") + "}"), "body", ",", " ", "input", ",", " ", ",", " ", "td", " ", "{", " ", "Arial", ",", " ", "sans-serif", ";", " ", "color", ":", " ", "blue", ";", " ", "background-color", ":", " ", "}")
}

func TestLex35(t *testing.T) {
	assertLexedCss(t, ((("/* not thrown out, but 2 digit color is discarded */\x0a" + "@media print {\x0a") + "  * { color: black !important; background-color: #ff }\x0a") + "}"), "@media", " ", "print", " ", "{", " ", "*", " ", "{", " ", "color", ":", " ", "black", " ", "!", "important", ";", " ", "background-color", ":", " ", "#ff", " ", "}", " ", "}")
}

func TestLex36(t *testing.T) {
	assertLexedCss(t, "@page :{broken { margin-left: 4cm; }  /* extra { */", "@page", " ", ":", "{", "broken", " ", "{", " ", "margin-left", ":", " ", "4cm", ";", " ", "}", " ", "}")
}

func TestLex37(t *testing.T) {
	assertLexedCss(t, "@page .broken {}  /* no colon */", "@page", " ", ".broken", " ", "{", "}")
}

func TestLex38(t *testing.T) {
	assertLexedCss(t, "@page :{}  /* no pseudo-page */", "@page", " ", ":", "{", "}")
}

func TestLex39(t *testing.T) {
	assertLexedCss(t, "@page :broken {  /* missing '}' */", "@page", " ", ":", "broken", " ", "{", " ", "}")
}

func TestLex40(t *testing.T) {
	assertLexedCss(t, "@page :left { margin-left: 4cm;; size: 8.5in 11in; }  /* ok */", "@page", " ", ":", "left", " ", "{", " ", "margin-left", ":", " ", "4cm", ";", ";", " ", "size", ":", " ", "8.5in", " ", "11in", ";", " ", "}")
}

func TestLex41(t *testing.T) {
	assertLexedCss(t, ("/* missing property */\x0a" + "body { : blue }"), "body", " ", "{", " ", ":", " ", "blue", " ", "}")
}

func TestLex42(t *testing.T) {
	assertLexedCss(t, "color: blue;", "color", ":", " ", "blue", ";")
}

func TestLex43(t *testing.T) {
	assertLexedCss(t, "a:visited, :unvisited, a::before { color: blue }", "a", ":", "visited", ",", " ", ":", "unvisited", ",", " ", "a", ":", ":", "before", " ", "{", " ", "color", ":", " ", "blue", " ", "}")
}

func TestLex44(t *testing.T) {
	assertLexedCss(t, ("/* not a valid wildcard wiseguy */\x0a" + "? { color: blue }"), "?", " ", "{", " ", "color", ":", " ", "blue", " ", "}")
}

func TestLex45(t *testing.T) {
	assertLexedCss(t, ("/* lots of invalid selectors */\x0a" + ".3, #333, a[href='foo', a[href=], a[='foo'], body:, ok {}"), "0.3", ",", " ", "#333", ",", " ", "a", "[", "href", "=", "'foo'", ",", " ", "a", "[", "href", "=", "]", ",", " ", "a", "[", "=", "'foo'", "]", ",", " ", "body", ":", ",", " ", "ok", " ", "{", "}", "]")
}

func TestLex46(t *testing.T) {
	assertLexedCss(t, ("/* all invalid selectors */\x0a" + "#333, .3, .,  {}"), "#333", ",", " ", "0.3", ",", " ", ".", " ", ",", " ", "{", "}")
}

func TestLex47(t *testing.T) {
	assertLexedCss(t, ("/* valid selectors missing a body */\x0a" + "a, b, i, p, q, s, u, ;"), "a", ",", " ", "b", ",", " ", "i", ",", " ", "p", ",", " ", "q", ",", " ", "s", ",", " ", "u", ",", " ", ";")
}

func TestLex48(t *testing.T) {
	assertLexedCss(t, (((((("/* expression cruft. Make sure parsing before and after ok. */\x0a" + "a1 { a: ok;  color: red:;              a: ok }  /* cruft after : */\x0a") + "a2 { a: ok;  width: 0 !import;         a: ok }  /* !important misspelled */\x0a") + "a3 { a: ok;  unicode-range: U+0-FFFF;  a: ok }  /* ok */ \x0a") + "a4 { a: ok;  color: #g00;              a: ok }  /* bad hex digit */\x0a") + "a5 { a: ok;  image: url('::');       a: ok }  /* malformed URI */\x0a") + "a6 { a: ok;  image: url(::);           a: ok }  /* malformed URI */"), "a1", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "color", ":", " ", "red", ":", ";", " ", "a", ":", " ", "ok", " ", "}", " ", "a2", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "width", ":", " ", "0", " ", "!", "import", ";", " ", "a", ":", " ", "ok", " ", "}", " ", "a3", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "unicode-range", ":", " ", "U+0-ffff", ";", " ", "a", ":", " ", "ok", " ", "}", " ", "a4", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "color", ":", " ", "#g00", ";", " ", "a", ":", " ", "ok", " ", "}", " ", "a5", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "image", ":", " ", "url('::')", ";", " ", "a", ":", " ", "ok", " ", "}", " ", "a6", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "image", ":", " ", "url('::')", ";", " ", "a", ":", " ", "ok", " ", "}")
}

func TestLex49(t *testing.T) {
	assertLexedCss(t, (((("/* functions allow for lots of mischief */\x0a" + "a7 { a: ok;  font-size: expression(Math.random());  a: ok }  /* ok.  TODO */\x0a") + "a8 { a: ok;  font-size: expression(Math.random();   a: ok }  /* missing paren */\x0a") + "a9 { a: ok;  font-size: expression();               a: ok }  /* missing param */\x0a") + "aa { a: ok;  font-size: expression({});             a: ok }  /* bad param */"), "a7", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "font-size", ":", " ", "expression(", "Math", ".random", " ", "(", ")", ")", ";", " ", "a", ":", " ", "ok", " ", "}", " ", "a8", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "font-size", ":", " ", "expression(", "Math", ".random", " ", "(", ")", ";", " ", "a", ":", " ", "ok", " ", ")", "}", " ", "a9", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "font-size", ":", " ", "expression(", ")", ";", " ", "a", ":", " ", "ok", " ", "}", " ", "aa", " ", "{", " ", "a", ":", " ", "ok", ";", " ", "font-size", ":", " ", "expression(", "{", "}", ")", ";", " ", "a", ":", " ", "ok", " ", "}")
}

func TestLex50(t *testing.T) {
	assertLexedCss(t, (("@font-face; @font-face {}\x0a" + "@font-face @font-face") + " { font-family: Letters; src: url('Letters.ttf') }"), "@font-face", ";", " ", "@font-face", " ", "{", "}", " ", "@font-face", " ", "@font-face", " ", "{", " ", "font-family", ":", " ", "Letters", ";", " ", "src", ":", " ", "url('Letters.ttf')", " ", "}")
}

func TestLex51(t *testing.T) {
	assertLexedCss(t, "@charset \"utf-8\";", "@charset", " ", "'utf-8'", ";")
}

func TestLex52(t *testing.T) {
	assertLexedCss(t, "@import url('nonsense.css') mumbling, blather;", "@import", " ", "url('nonsense.css')", " ", "mumbling", ",", " ", "blather", ";")
}

func TestLex53(t *testing.T) {
	assertLexedCss(t, "@page { background: url('sparkley.jpg'); }", "@page", " ", "{", " ", "background", ":", " ", "url('sparkley.jpg')", ";", " ", "}")
}

func TestLex54(t *testing.T) {
	assertLexedCss(t, "@charset \"non-utf-8\";", "@charset", " ", "'non-utf-8'", ";")
}

func TestLex55(t *testing.T) {
	assertLexedCss(t, (("/* non utf-8 */\x0a" + "@import 'foo.css';\x0a") + "@unknown('hi');"), "@import", " ", "'foo.css'", ";", " ", "@unknown", "(", "'hi'", ")", ";")
}

func TestLex56(t *testing.T) {
	assertLexedCss(t, ("\ufeff" + "values: 100% -12.5% '' \"\" .5em 0 12 url() url('') url(\"\");"), "values", ":", " ", "100%", " ", "-12.5%", " ", "''", " ", "''", " ", "0.5em", " ", "0", " ", "12", " ", "url('')", " ", "url('')", " ", "url('')", ";")
}

func TestLex57(t *testing.T) {
	assertLexedCss(t, "// line comment 1\x0aline2\x0a//line comment 3\x0d\x0aline4//line comment 4\x0c", "line2", " ", "line4")
}

func TestLex58(t *testing.T) {
	assertLexedCss(t, "\"\\\x0d\x0a\"", "''")
}

func TestLex59(t *testing.T) {
	assertLexedCss(t, "url()", "url('')")
}

func TestLex60(t *testing.T) {
	assertLexedCss(t, "\x09\ufeff x", "x")
}

func TestLex61(t *testing.T) {
	assertTokens(t, "x.1", "x:IDENT", " ", "0.1:NUMBER")
}

func TestLex62(t *testing.T) {
	assertTokens(t, "0.. 1. . 0e1. 0e1 .", "0:NUMBER", " ", ".:DELIM", " ", "1:NUMBER", " ", ".:DELIM", " ", "0:NUMBER", " ", ".:DELIM", " ", "0:NUMBER", " ", ".:DELIM")
}

func TestLex63(t *testing.T) {
	assertTokens(t, "[[ ]]>", "[:LEFT_SQUARE", "[:LEFT_SQUARE", " ", "]:RIGHT_SQUARE", "]:RIGHT_SQUARE", " ", ">:DELIM")
	assertTokens(t, "[[ ]] >", "[:LEFT_SQUARE", "[:LEFT_SQUARE", " ", "]:RIGHT_SQUARE", "]:RIGHT_SQUARE", " ", ">:DELIM")
}

func TestLex64(t *testing.T) {
	assertTokens(t, "<![CDATA[", "<:DELIM", " ", "!:DELIM", "[:LEFT_SQUARE", "CDATA:IDENT", "[:LEFT_SQUARE", "]:RIGHT_SQUARE", "]:RIGHT_SQUARE")
	assertTokens(t, "<\\![\\43 DATA[", "<:DELIM", " ", "!:DELIM", "[:LEFT_SQUARE", "CDATA:IDENT", "[:LEFT_SQUARE", "]:RIGHT_SQUARE", "]:RIGHT_SQUARE")
}

func TestLex65(t *testing.T) {
	assertTokens(t, "<\\/St\\79le", "<:DELIM", " ", "/:DELIM", " ", "Style:IDENT")
}

func TestLex66(t *testing.T) {
	assertTokens(t, "/\\/foo\x0a/\\*bar*/", "/:DELIM", " ", "/:DELIM", " ", "foo:IDENT", " ", "/:DELIM", " ", "*:DELIM", "bar:IDENT", "*:DELIM", "/:DELIM")
}

func TestLex67(t *testing.T) {
	assertTokens(t, "0 .-42", "0:NUMBER", " ", ".:DELIM", " ", "-42:NUMBER")
}

func TestLex68(t *testing.T) {
	assertTokens(t, "#.42", "#:DELIM", " ", "0.42:NUMBER")
	assertTokens(t, "#-.42", "#-:HASH_ID", " ", "0.42:NUMBER")
}

func TestLex69(t *testing.T) {
	assertTokens(t, "font: 24ex\x00pression", "font:IDENT", "::COLON", " ", "24ex:DIMENSION", " ", "pression:IDENT")
}
