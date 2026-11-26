package sanitize

import (
	"strings"
	"testing"
)

func TestLex(t *testing.T) {
	css := strings.Join([]string{
		"/* A comment */",
		"words with-dashes #hashes .dots. -and-leading-dashes",
		"quantities: 3px 4ex -.5pt 12.5%",
		"punctuation: { ( } / , ;",
		"[ url( http://example.com )",
		"rgb(255, 127, 127)",
		"'strings' \"oh \\\"my\" 'foo bar'",
		"color:blue!important",
		"",
	}, "\n")
	tokens := lexCss(css)

	var actualTokens []string
	for it := tokens.start(); it.hasToken(); {
		typ := it.typ()
		token := it.token()
		it.advance()
		if token != " " {
			actualTokens = append(actualTokens, token+":"+tokenTypeNames[typ])
		}
	}

	assertEqSlice(t, actualTokens, []string{
		// Comments are elided.
		"words:IDENT",
		"with-dashes:IDENT",
		"#hashes:HASH_ID",
		".dots:DOT_IDENT",
		".:DELIM",
		"-and-leading-dashes:IDENT",
		"quantities:IDENT",
		"::COLON",
		"3px:DIMENSION",
		"4ex:DIMENSION",
		"-0.5pt:DIMENSION",
		"12.5%:PERCENTAGE",
		"punctuation:IDENT",
		"::COLON",
		"{:LEFT_CURLY",
		"(:LEFT_PAREN", // Explicit
		"):RIGHT_PAREN", // Implicit closing bracket to keep balance.
		"}:RIGHT_CURLY",
		"/:DELIM",
		",:COMMA",
		";:SEMICOLON",
		"[:LEFT_SQUARE",
		"url('http://example.com'):URL",
		"rgb(:FUNCTION",
		"255:NUMBER",
		",:COMMA",
		"127:NUMBER",
		",:COMMA",
		"127:NUMBER",
		"):RIGHT_PAREN",
		"'strings':STRING",
		"'oh \\22my':STRING",
		"'foo bar':STRING",
		"color:IDENT",
		"::COLON",
		"blue:IDENT",
		"!:DELIM",
		"important:IDENT",
		"]:RIGHT_SQUARE", // Manufactured due to unmatched '['.
	})
}

func TestCssContent(t *testing.T) {
	assertEq(t, cssContent(""), "")
	assertEq(t, cssContent("\\61zimuth"), "azimuth")
	assertEq(t, cssContent("t\\61\tble-cell"), "table-cell")
	assertEq(t, cssContent("foo"), "foo")
	assertEq(t, cssContent("'foo'"), "foo")
	assertEq(t, cssContent("\"foo\""), "foo")
	assertEq(t, cssContent("'"), "'")
	assertEq(t, cssContent("\""), "\"")
	assertEq(t, cssContent("\"\\22\\22\""), "\"\"")
	assertEq(t, cssContent("\"\\22 \\22\""), "\"\"")
	assertEq(t, cssContent("\\22\\22"), "\"\"")
	assertEq(t, cssContent("'\\\\'"), "\\")
	assertEq(t, cssContent("'\\a'"), "\n")
}
