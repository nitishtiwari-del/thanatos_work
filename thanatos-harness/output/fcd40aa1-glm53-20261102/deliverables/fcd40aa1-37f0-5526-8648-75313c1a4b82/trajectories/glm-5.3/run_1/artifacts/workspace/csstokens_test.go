// Copyright (c) 2013, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source code and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"strconv"
	"strings"
	"testing"
)

// lexCssForTest lexes s and checks that lexing is idempotent, as the
// original's lex helper does.
func lexCssForTest(t *testing.T, s string) *cssTokens {
	t.Helper()
	tokens := cssLex(s)
	again := cssLex(tokens.normalizedCss)
	if tokens.normalizedCss != again.normalizedCss {
		t.Errorf("lex(%q) is not idempotent", s)
	}
	return tokens
}

// cssTokenTypeNames names each token type after the constant the original
// test suite asserts, without its css prefix.
var cssTokenTypeNames = map[cssTokenType]string{
	cssIdentToken:            "IDENT",
	cssDotIdentToken:         "DOT_IDENT",
	cssFunctionToken:         "FUNCTION",
	cssAtToken:               "AT",
	cssHashIdToken:           "HASH_ID",
	cssHashUnrestrictedToken: "HASH_UNRESTRICTED",
	cssStringToken:           "STRING",
	cssUrlToken:              "URL",
	cssDelimToken:            "DELIM",
	cssNumberToken:           "NUMBER",
	cssPercentageToken:       "PERCENTAGE",
	cssDimensionToken:        "DIMENSION",
	cssBadDimensionToken:     "BAD_DIMENSION",
	cssUnicodeRangeToken:     "UNICODE_RANGE",
	cssMatchToken:            "MATCH",
	cssColumnToken:           "COLUMN",
	cssWhitespaceToken:       "SPACE",
	cssColonToken:            "COLON",
	cssSemicolonToken:        "SEMICOLON",
	cssCommaToken:            "COMMA",
	cssLeftParenToken:        "LEFT_PAREN",
	cssRightParenToken:       "RIGHT_PAREN",
	cssLeftSquareToken:       "LEFT_SQUARE",
	cssRightSquareToken:      "RIGHT_SQUARE",
	cssLeftCurlyToken:        "LEFT_CURLY",
	cssRightCurlyToken:       "RIGHT_CURLY",
}

// cssTokenTypeByJavaName maps the name of a token type, as the original's test
// suite spells it, back to the type.
var cssTokenTypeByJavaName = func() map[string]cssTokenType {
	byName := make(map[string]cssTokenType, len(cssTokenTypeNames))
	for typ, name := range cssTokenTypeNames {
		byName[name] = typ
	}
	return byName
}()

// cssNext returns the iterator's current token and advances past it, as the
// original's TokenIterator.next does.
func cssNext(it *cssTokenIterator) string {
	token := it.token()
	it.advance()
	return token
}

// assertCssTokens checks the tokens a CSS string lexes to.  Each expected token
// is "text" or "text:TYPE", where TYPE names a token type.
func assertCssTokens(t *testing.T, css string, want ...string) {
	t.Helper()
	tokens := lexCssForTest(t, css)
	var got []string
	for it := tokens.start(); it.hasToken(); cssNext(it) {
		got = append(got, it.token()+":"+cssTokenTypeNames[it.typ()])
	}
	var wantFull []string
	for _, w := range want {
		if i := strings.LastIndex(w, ":"); i >= 0 {
			wantFull = append(wantFull, w)
		} else {
			wantFull = append(wantFull, w+":"+cssTokenTypeNames[cssWhitespaceToken])
		}
	}
	if strings.Join(got, "\n") != strings.Join(wantFull, "\n") {
		t.Errorf("lex(%q) =\n  %q,\nwant\n  %q", css, got, wantFull)
	}
}

// assertCssNormalized checks the normalized form of a CSS string.
func assertCssNormalized(t *testing.T, css, want string) {
	t.Helper()
	if tokens := lexCssForTest(t, css); tokens.normalizedCss != want {
		t.Errorf("lex(%q).normalizedCss = %q, want %q", css, tokens.normalizedCss, want)
	}
}

func TestCssTokensBracketIndices(t *testing.T) {
	tokens := lexCssForTest(t, "([foo[[||]])")
	if tokens.normalizedCss != "([foo[[||]]])" {
		t.Errorf("normalizedCss = %q", tokens.normalizedCss)
	}
	var tokenTexts, types, partners []string
	for it := tokens.start(); it.hasToken(); {
		types = append(types, cssTokenTypeNames[it.typ()])
		partners = append(partners, strconv.Itoa(tokens.brackets.partner(it.tokenIndex)))
		tokenTexts = append(tokenTexts, cssNext(it))
	}
	wantTexts := []string{"(", "[", "foo", "[", "[", "||", "]", "]", "]", ")"}
	if strings.Join(tokenTexts, "\n") != strings.Join(wantTexts, "\n") {
		t.Errorf("tokens = %q", tokenTexts)
	}
	wantTypes := []string{
		"LEFT_PAREN", "LEFT_SQUARE", "IDENT", "LEFT_SQUARE", "LEFT_SQUARE",
		"COLUMN", "RIGHT_SQUARE", "RIGHT_SQUARE", "RIGHT_SQUARE", "RIGHT_PAREN",
	}
	if strings.Join(types, "\n") != strings.Join(wantTypes, "\n") {
		t.Errorf("types = %q", types)
	}
	wantPartners := []string{"9", "8", "-1", "7", "6", "-1", "4", "3", "1", "0"}
	if strings.Join(partners, "\n") != strings.Join(wantPartners, "\n") {
		t.Errorf("partners = %q", partners)
	}
}

func TestCssTokensStringEscaping(t *testing.T) {
	// A want of "" means the input does not lex to one string token.
	tests := []struct{ in, want string }{
		{"''", "''"},
		{`""`, "''"},
		{`"\a"`, `'\a'`},
		{`"\0d\0a"`, `'\d\a'`},
		{`'\000000d'`, `'\0 d'`},  // too many hex digits
		{`'\1fffff'`, "'\ufffd'"}, // exceeds max codepoint
		{`"'"`, `'\27'`},
		{`"\""`, `'\22'`},
		{`'\\'`, `'\\'`},
		{`'-->'`, `'--\3e'`},
		{`'</style>'`, `'\3c/style\3e'`},
		{`"<![CDATA[...]]>"`, `'\3c![CDATA[...]]\3e'`},
		{`"&quot;/*"`, `'\26quot;/*'`},
		{"\"\x00AB\"", `'\0 AB'`},
		{"\"\x00 AB\"", `'\0  AB'`},
		{"\"\x00\\000020AB\"", `'\0  AB'`},
		{"\"\x00\\000009AB\"", "'\\0 \tAB'"},
		{`"`, ""},
		{`'`, ""},
		{"\"\n", ""},
		{"\"\r", ""},
		{"'\f", ""},
		{`'\22`, ""},
		{"'foo\\\n", ""},
		{"'foo\\\r\n", ""},
		{"//\\a'foo'", ""},
		{"/*'foo\\2a/'//*/", ""},
	}
	for _, c := range tests {
		tokens := lexCssForTest(t, c.in)
		if tokens.normalizedCss != c.want {
			t.Errorf("lex(%q).normalizedCss = %q, want %q", c.in, tokens.normalizedCss, c.want)
		}
		it := tokens.start()
		if it.hasToken() != (c.want != "") {
			t.Errorf("lex(%q) has a token: %t", c.in, it.hasToken())
			continue
		}
		if c.want == "" {
			continue
		}
		if it.typ() != cssStringToken {
			t.Errorf("lex(%q) first token type = %v, want a string", c.in, it.typ())
			continue
		}
		if got := cssNext(it); got != c.want {
			t.Errorf("lex(%q) first token = %q, want %q", c.in, got, c.want)
		}
		if it.hasToken() {
			t.Errorf("lex(%q) has another token %q", c.in, it.token())
		}
	}
}

func TestCssTokensComments(t *testing.T) {
	assertCssNormalized(t,
		"//\na/*z*/b//z*/z\\az\nc/*z/**/d//*/\f/**/e/***/f/*//*/g/*z**z*/h",
		"a b c d e f g h")
}

func TestCssTokensNonCommentSlash(t *testing.T) {
	assertCssNormalized(t, "foo/bar/", "foo/ bar/")
}

func TestCssTokensCdoCdc(t *testing.T) {
	assertCssNormalized(t, "||<!-- and --> are ignorable||", "|| and are ignorable||")
	assertCssNormalized(t, `<!-\- and -\-> are not ignorable`, "< !-- and -- > are not ignorable")
}

func TestCssTokensAtDirectives(t *testing.T) {
	assertCssTokens(t, `@import "foo/bar"; @ at, @34`,
		"@import:AT", " ",
		"'foo/bar':STRING", ";:SEMICOLON", " ",
		"@:DELIM", " ", "at:IDENT", ",:COMMA", " ",
		"@:DELIM", " ", "34:NUMBER")
}

func TestCssTokensHash(t *testing.T) {
	assertCssTokens(t, "#fff #foo #-moz-foo #abcd #abcdef #012f34 #888 #42foo # #",
		"#fff:HASH_UNRESTRICTED", " ",
		"#foo:HASH_ID", " ",
		"#-moz-foo:HASH_ID", " ",
		"#abcd:HASH_UNRESTRICTED", " ",
		"#abcdef:HASH_UNRESTRICTED", " ",
		"#012f34:HASH_UNRESTRICTED", " ",
		"#888:HASH_UNRESTRICTED", " ",
		"#42foo:HASH_ID", " ",
		"#:DELIM", " ", "#:DELIM")
}

func TestCssTokensSignsAndDots(t *testing.T) {
	assertCssTokens(t, "- . + +1 + 1 (1 + 1)--> .5 -.5 +.5 ++.5 .foo -",
		"-:IDENT", " ", ".:DELIM", " ", "+:DELIM", " ", "1:NUMBER", " ",
		"+:DELIM", " ", "1:NUMBER", " ", "(:LEFT_PAREN", "1:NUMBER", " ",
		"+:DELIM", " ", "1:NUMBER", "):RIGHT_PAREN", " ", "0.5:NUMBER", " ",
		"-0.5:NUMBER", " ", "0.5:NUMBER", " ", "+:DELIM", " ", "0.5:NUMBER",
		" ", ".foo:DOT_IDENT", " ", "-:IDENT")
}

func TestCssTokensMultiCharPunctuation(t *testing.T) {
	assertCssTokens(t, "|| ~= === |= =^= $= *= = : % & ~",
		"||:COLUMN", " ", "~=:MATCH", " ", "=:DELIM", "=:DELIM", "=:DELIM", " ",
		"|=:MATCH", " ", "=:DELIM", "^=:MATCH", " ", "$=:MATCH", " ",
		"*=:MATCH", " ", "=:DELIM", " ", "::COLON", " ", "%:DELIM", " ",
		"&:DELIM", " ", "~:DELIM")
}

func TestCssTokensNul(t *testing.T) {
	assertCssTokens(t, "\x00")
	assertCssTokens(t, "\x00x\x00", "x:IDENT")
}

func TestCssTokensNumbers(t *testing.T) {
	assertCssTokens(t, "0 -0 +0 0.0 -0.0 -.0 0e12 0e-12 0e+12",
		"0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ",
		"0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ", "0:NUMBER", " ",
		"0:NUMBER")
	assertCssTokens(t, "1 -1 +1 1.0 -1.0 -.1e1 10e-1 .1e+1",
		"1:NUMBER", " ", "-1:NUMBER", " ", "1:NUMBER", " ", "1:NUMBER", " ",
		"-1:NUMBER", " ", "-0.1e1:NUMBER", " ", "10e-1:NUMBER", " ",
		"0.1e1:NUMBER")
	assertCssTokens(t, ".1 -.1 +.1 0.1 -0.100 -.1e0 10e-2% .01e+01 IN",
		"0.1:NUMBER", " ", "-0.1:NUMBER", " ", "0.1:NUMBER", " ",
		"0.1:NUMBER", " ", "-0.1:NUMBER", " ", "-0.1:NUMBER", " ",
		"10e-2%:PERCENTAGE", " ", "0.01e1in:DIMENSION")
	assertCssTokens(t, "01234.567890", "1234.56789:NUMBER")
}

func TestCssTokensUrls(t *testing.T) {
	assertCssTokens(t,
		"url() url('..')url( \"foo\" ) URL( f\"/(bar'\\\\baz ) url('foo \\a b')"+
			"Url( \u0080\u1234\U00010402\\110000)",
		"url(''):URL", " ",
		"url('..'):URL",
		"url('foo'):URL", " ",
		"url('f%22/%28bar%27%5cbaz'):URL", " ",
		"url('foo%20%0ab'):URL",
		"url('%c2%80%e1%88%b4%f0%90%90%82%ef%bf%bd'):URL")
}

func TestCssTokensFunctions(t *testing.T) {
	assertCssTokens(t, "( rgb(0,0,0) rgba(0,50%,0,100%)",
		"(:LEFT_PAREN", " ",
		"rgb(:FUNCTION", "0:NUMBER", ",:COMMA", "0:NUMBER", ",:COMMA",
		"0:NUMBER", "):RIGHT_PAREN", " ",
		"rgba(:FUNCTION", "0:NUMBER", ",:COMMA", "50%:PERCENTAGE", ",:COMMA",
		"0:NUMBER", ",:COMMA", "100%:PERCENTAGE", "):RIGHT_PAREN",
		"):RIGHT_PAREN")
}

func TestCssTokensUnicodeRanges(t *testing.T) {
	assertCssTokens(t,
		"U+2028 U+000-49F U+2000-27FF U+2900-2BFF U+1D400-1D7FF"+
			" u+ff?? u+d8??-dc??",
		"U+2028:UNICODE_RANGE", " ",
		"U+000-49f:UNICODE_RANGE", " ",
		"U+2000-27ff:UNICODE_RANGE", " ",
		"U+2900-2bff:UNICODE_RANGE", " ",
		"U+1d400-1d7ff:UNICODE_RANGE", " ",
		"U+ff??:UNICODE_RANGE", " ",
		// Question-marked ranges cannot be dashed.
		"U+d8??:UNICODE_RANGE", " ",
		"-dc:IDENT",
		"?:DELIM", "?:DELIM")
	assertCssTokens(t, "U+?", "U:IDENT", "+:DELIM", " ", "?:DELIM")
}

// TestCssTokensUnicodeRangeWithDanglingDash checks that a '-' after the start of
// a unicode range that is not followed by hex digits does not begin a range
// end, and is not emitted as part of the range token.
func TestCssTokensUnicodeRangeWithDanglingDash(t *testing.T) {
	assertCssTokens(t, "U+a-x", "U+a:UNICODE_RANGE", " ", "-x:IDENT")
	assertCssTokens(t, "u+ABCDEF-x", "U+abcdef:UNICODE_RANGE", " ", "-x:IDENT")
	// A lone '-' has always lexed as a (bogus) identifier.
	assertCssTokens(t, "U+a-", "U+a:UNICODE_RANGE", " ", "-:IDENT")
	assertCssTokens(t, "U+a- *", "U+a:UNICODE_RANGE", " ", "-:IDENT", " ", "*:DELIM")
	assertCssTokens(t, "U+a-.5", "U+a:UNICODE_RANGE", " ", "-0.5:NUMBER")
	// The CDC token "-->" is ignorable, so "U+a-->*" is the range U+a followed
	// by the delimiter '*'.
	assertCssTokens(t, "U+a-->*", "U+a:UNICODE_RANGE", " ", "*:DELIM")
	// A real range end is still consumed.
	assertCssTokens(t, "U+a-b-x", "U+a-b:UNICODE_RANGE", "-x:IDENT")
}

func TestCssTokensTokenMerging(t *testing.T) {
	assertCssTokens(t, `/\* */`, "/:DELIM", " ", "*:DELIM", " ", "*:DELIM", "/:DELIM")
}

func TestCssTokensIdentReencoding(t *testing.T) {
	// input, golden.  A want of "" means the input lexes to no tokens, and a
	// golden of "text:TYPE" also checks the first token's type.
	tests := []struct{ in, want string }{
		{`\`, ""},
		{"a", "a"},
		{`\61`, "a"},
		{`\061`, "a"},
		{`\0061`, "a"},
		{`\00061`, "a"},
		{`\000061`, "a"},
		// First character is not an identifier part.
		{`\0000061`, "61:NUMBER"},
		{`\61 b`, "ab"},
		{"\\61\tb", "ab"},
		{"\\61\nb", "ab"},
		{"\\61\fb", "ab"},
		{"\\61\rb", "ab"},
		{"ab", "ab"},
		{"_ab", "_ab"},
		{"_42", "_42"},
		{"foo-bar", "foo-bar"},
		{"-foo-bar", "-foo-bar"},
		{`\2d foo-bar`, "-foo-bar"},
		{`-\66oo-bar`, "-foo-bar"},
		// \5c66 is a single escape sequence, not \5c66 -> \66 -> f.
		{`\5c66oo-bar`, "\u5c66" + "oo-bar"},
		{`\22foo-bar`, "\u022f" + "oo-bar"},
		// \5c is not a valid identifier
		{`\5c`, "5c:BAD_DIMENSION"},
		{`\22oo-bar`, "22oo-bar:BAD_DIMENSION"},
		{`\27oo-bar`, "27oo-bar:BAD_DIMENSION"},
		// \34 encodes a digit so slash is dropped.
		{`\34mm`, "34mm:DIMENSION"},
		// Number ambiguity can arise when - is escaped.  We disallow such
		// ambiguity even in the encoded output since it is of little value, and
		// a possible source of confusion.  In these cases, the \ is just
		// dropped.
		{"-42", "-42:NUMBER"},
		{`\-42`, "-42:NUMBER"},
	}
	for _, c := range tests {
		tokens := lexCssForTest(t, c.in)
		want, wantType := c.want, cssIdentToken
		if c.want != "" {
			if colon := strings.LastIndex(c.want, ":"); colon >= 0 {
				// Unambiguous since : is not allowed in an identifier.
				wantType = cssTokenTypeByJavaName[c.want[colon+1:]]
				want = c.want[:colon]
			}
		}
		if tokens.normalizedCss != want {
			t.Errorf("lex(%q).normalizedCss = %q, want %q", c.in, tokens.normalizedCss, want)
		}
		it := tokens.start()
		if it.hasToken() != (c.want != "") {
			t.Errorf("lex(%q) has a token: %t", c.in, it.hasToken())
			continue
		}
		if c.want == "" {
			continue
		}
		if it.typ() != wantType {
			t.Errorf("lex(%q) first token type = %v, want %v", c.in, it.typ(), wantType)
			continue
		}
		if got := cssNext(it); got != want {
			t.Errorf("lex(%q) first token = %q, want %q", c.in, got, want)
		}
		if it.hasToken() {
			t.Errorf("lex(%q) has another token %q", c.in, it.token())
		}
	}
	// More number ambiguity.
	assertCssTokens(t, `\2d 42`, "2d:BAD_DIMENSION", " ", "42:NUMBER")
	assertCssTokens(t, "\\2d\t42", "2d:BAD_DIMENSION", " ", "42:NUMBER")
	assertCssTokens(t, "\\2d\n42", "2d:BAD_DIMENSION", " ", "42:NUMBER")
}

func TestCssTokensOrphanedCloseBrackets(t *testing.T) {
	assertCssNormalized(t, "{foo]bar", "{foo bar}")
	// A close with no open partner is dropped; one whose partner is below
	// other opens closes those first.
	assertCssNormalized(t, "(((]]])", "((( )))")
	assertCssNormalized(t, "[(])", "[()]")
	assertCssNormalized(t, "a(b]c)d", "a(b c)d")
	assertCssNormalized(t, "rgb(1]2)", "rgb(1 2)")
	assertCssNormalized(t, "foo)bar", "foo bar")
	assertCssNormalized(t, ")))(((", "((()))")
	assertCssNormalized(t, "{[(}])", "{[()]}")
	assertCssNormalized(t, "x]y)z}", "x y z")
}

// TestCssTokensOrphanedCloseBracketsAreDroppedInLinearTime checks that dropping
// a close bracket with no open partner does not walk the whole stack of open
// brackets, which used to take time quadratic in the input.
func TestCssTokensOrphanedCloseBracketsAreDroppedInLinearTime(t *testing.T) {
	const n = 400000
	css := strings.Repeat("(", n) + strings.Repeat("]", n)
	tokens := cssLex(css)
	if len(tokens.normalizedCss) != 2*n+1 {
		t.Errorf("len(normalizedCss) = %d, want %d", len(tokens.normalizedCss), 2*n+1)
	}
}
