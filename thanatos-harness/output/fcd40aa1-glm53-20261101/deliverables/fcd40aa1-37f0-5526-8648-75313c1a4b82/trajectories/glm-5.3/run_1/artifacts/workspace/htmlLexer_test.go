package sanitize

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestHtmlLexer(t *testing.T) {
	// Do the lexing.
	inputBytes, err := os.ReadFile("testdata/htmllexerinput1.html")
	if err != nil {
		t.Fatal(err)
	}
	// Normalize line endings in input to handle Windows/Unix differences.
	input := strings.ReplaceAll(
		strings.ReplaceAll(string(inputBytes), "\r\n", "\n"), "\r", "\n")
	actual := &jStringBuilder{}
	lexHtml(input, actual)

	// Get the golden.
	goldenBytes, err := os.ReadFile("testdata/htmllexergolden1.txt")
	if err != nil {
		t.Fatal(err)
	}
	golden := strings.ReplaceAll(
		strings.ReplaceAll(string(goldenBytes), "\r\n", "\n"), "\r", "\n")
	actualStr := strings.ReplaceAll(
		strings.ReplaceAll(actual.String(), "\r\n", "\n"), "\r", "\n")

	// Compare.
	assertEq(t, actualStr, golden)
}

func TestEofInTag(t *testing.T) {
	assertHtmlTokens("<div", "TAGBEGIN: <div")
	assertHtmlTokens("</div", "TAGBEGIN: </div")
	assertHtmlTokens("<div\x0a", "TAGBEGIN: <div")
	assertHtmlTokens("</div\x0a", "TAGBEGIN: </div")
	assertHtmlTokens("<div", "TAGBEGIN: <div")
	assertHtmlTokens("</div", "TAGBEGIN: </div")
	assertHtmlTokens("<div\x0a", "TAGBEGIN: <div")
	assertHtmlTokens("</div\x0a", "TAGBEGIN: </div")
}

func TestEndTagOpenFollowedByANonLetter(t *testing.T) {
	assertHtmlTokens("</>", "COMMENT: </>")
	assertHtmlTokens("</ notatag>x", "COMMENT: </ notatag>", "TEXT: x")
	assertHtmlTokens("</\"<p>y</p>", "COMMENT: </\"<p>", "TEXT: y", "TAGBEGIN: </p", "TAGEND: >")
	assertHtmlTokens("</<p>y", "COMMENT: </<p>", "TEXT: y")
	assertHtmlTokens("</\"", "COMMENT: </\"")
	assertHtmlTokens("</", "TEXT: </")
	assertHtmlTokens("a</", "TEXT: a</")
	assertHtmlTokens("<script></\"</script>", "TAGBEGIN: <script", "TAGEND: >", "UNESCAPED: </\"", "TAGBEGIN: </script", "TAGEND: >")
	assertHtmlTokens("<style>a</ b</style>", "TAGBEGIN: <style", "TAGEND: >", "UNESCAPED: a</ b", "TAGBEGIN: </style", "TAGEND: >")
}

func TestPartialTagInCData(t *testing.T) {
	assertHtmlTokens("<script>w('</b')</script>", "TAGBEGIN: <script", "TAGEND: >", "UNESCAPED: w('</b')", "TAGBEGIN: </script", "TAGEND: >")
}

func TestUrlEndingInSlashOutsideQuotes(t *testing.T) {
	assertHtmlTokens("<a href=http://foo.com/>Clicky</a>", "TAGBEGIN: <a", "ATTRNAME: href", "ATTRVALUE: http://foo.com/", "TAGEND: >", "TEXT: Clicky", "TAGBEGIN: </a", "TAGEND: >")
}

func TestSlashStartsAnUnquotedValueAfterEquals(t *testing.T) {
	assertHtmlTokens("<path d=/>x</path>", "TAGBEGIN: <path", "ATTRNAME: d", "ATTRVALUE: /", "TAGEND: >", "TEXT: x", "TAGBEGIN: </path", "TAGEND: >")
	assertHtmlTokens("<path d = />x</path>", "TAGBEGIN: <path", "ATTRNAME: d", "ATTRVALUE: /", "TAGEND: >", "TEXT: x", "TAGBEGIN: </path", "TAGEND: >")
}

func TestShortTags(t *testing.T) {
	assertHtmlTokens("<p<a href=\"/\">first part of the text</> second part", "TAGBEGIN: <p", "ATTRNAME: <a", "ATTRNAME: href", "ATTRVALUE: \"/\"", "TAGEND: >", "TEXT: first part of the text", "COMMENT: </>", "TEXT:  second part")
	assertHtmlTokens("<p/b/", "TAGBEGIN: <p", "ATTRNAME: /", "ATTRNAME: b/")
	assertHtmlTokens("<p<b>", "TAGBEGIN: <p", "ATTRNAME: <b", "TAGEND: >")
}

func TestCommentDeclarationWith0CommentsAndXss(t *testing.T) {
	assertHtmlTokens("<!><img src=1 onError=alert(\"nice\")>", "COMMENT: <!>", "TAGBEGIN: <img", "ATTRNAME: src", "ATTRVALUE: 1", "ATTRNAME: onError", "ATTRVALUE: alert(\"nice\")", "TAGEND: >")
}

func TestTextEndingWithTagOpenAndBang(t *testing.T) {
	assertHtmlTokens("<!--My favorite operators are > and <!--><a></a>", "COMMENT: <!--My favorite operators are > and <!-->", "TAGBEGIN: <a", "TAGEND: >", "TAGBEGIN: </a", "TAGEND: >")
}

func TestDashDashBangComment(t *testing.T) {
	assertHtmlTokens("<!-- --!-->", "COMMENT: <!-- --!-->")
}

func TestAbruptClosingOfEmptyComment(t *testing.T) {
	assertHtmlTokens("<!--><img>a<!--->b<!->c", "COMMENT: <!-->", "TAGBEGIN: <img", "TAGEND: >", "TEXT: a", "COMMENT: <!--->", "TEXT: b", "COMMENT: <!->", "TEXT: c")
}

func TestBangDashIsABogusComment(t *testing.T) {
	assertHtmlTokens("<!->c<b>after</b>", "COMMENT: <!->", "TEXT: c", "TAGBEGIN: <b", "TAGEND: >", "TEXT: after", "TAGBEGIN: </b", "TAGEND: >")
	assertHtmlTokens("<!-x>c<b>after</b>", "DIRECTIVE: <!-x>", "TEXT: c", "TAGBEGIN: <b", "TAGEND: >", "TEXT: after", "TAGBEGIN: </b", "TAGEND: >")
}

func TestDashDashBangClosesCommentAfterLeadingDashes(t *testing.T) {
	assertHtmlTokens("<!----!><b>after</b>", "COMMENT: <!----!>", "TAGBEGIN: <b", "TAGEND: >", "TEXT: after", "TAGBEGIN: </b", "TAGEND: >")
	assertHtmlTokens("<!-----!><b>after</b>", "COMMENT: <!-----!>", "TAGBEGIN: <b", "TAGEND: >", "TEXT: after", "TAGBEGIN: </b", "TAGEND: >")
	assertHtmlTokens("<!--!><b>after</b>", "COMMENT: <!--!><b>after</b>")
	assertHtmlTokens("<!---!><b>after</b>", "COMMENT: <!---!><b>after</b>")
}

func TestCommentCloseRequiresAdjacentDashes(t *testing.T) {
	assertHtmlTokens("<!-- a -x-><b>after</b>", "COMMENT: <!-- a -x-><b>after</b>")
	assertHtmlTokens("<!-- a --b-><b>after</b>", "COMMENT: <!-- a --b-><b>after</b>")
	assertHtmlTokens("<!-- a -x--><b>after</b>", "COMMENT: <!-- a -x-->", "TAGBEGIN: <b", "TAGEND: >", "TEXT: after", "TAGBEGIN: </b", "TAGEND: >")
	assertHtmlTokens("<!-- a --b--><b>after</b>", "COMMENT: <!-- a --b-->", "TAGBEGIN: <b", "TAGEND: >", "TEXT: after", "TAGBEGIN: </b", "TAGEND: >")
	assertHtmlTokens("<!-- COMMENT -- ME -> I'M ALONE --> MY CODE", "COMMENT: <!-- COMMENT -- ME -> I'M ALONE -->", "TEXT:  MY CODE")
}

func TestIncorrectlyClosedComment(t *testing.T) {
	assertHtmlTokens("<!-- Comment --!><img>", "COMMENT: <!-- Comment --!>", "TAGBEGIN: <img", "TAGEND: >")
}

func TestQuoteNotAfterEqualsIsPartOfAttributeName(t *testing.T) {
	assertHtmlTokens("<p class=\"test\" \"=\"\">bar</p> <p>baz</p>", "TAGBEGIN: <p", "ATTRNAME: class", "ATTRVALUE: \"test\"", "ATTRNAME: \"", "ATTRVALUE: \"\"", "TAGEND: >", "TEXT: bar", "TAGBEGIN: </p", "TAGEND: >", "TEXT:  ", "TAGBEGIN: <p", "TAGEND: >", "TEXT: baz", "TAGBEGIN: </p", "TAGEND: >")
	assertHtmlTokens("<p class=\"test\" \">bar</p>", "TAGBEGIN: <p", "ATTRNAME: class", "ATTRVALUE: \"test\"", "ATTRNAME: \"", "TAGEND: >", "TEXT: bar", "TAGBEGIN: </p", "TAGEND: >")
	assertHtmlTokens("<p \"a>b\">c</p>", "TAGBEGIN: <p", "ATTRNAME: \"a", "TAGEND: >", "TEXT: b\">c", "TAGBEGIN: </p", "TAGEND: >")
	assertHtmlTokens("<p class=\"a\"\"b\">x</p>", "TAGBEGIN: <p", "ATTRNAME: class", "ATTRVALUE: \"a\"", "ATTRNAME: \"b\"", "TAGEND: >", "TEXT: x", "TAGBEGIN: </p", "TAGEND: >")
	assertHtmlTokens("<p 'class'=\"test\">bar</p>", "TAGBEGIN: <p", "ATTRNAME: 'class'", "ATTRVALUE: \"test\"", "TAGEND: >", "TEXT: bar", "TAGBEGIN: </p", "TAGEND: >")
}

func TestSlashInTagReturnsToBeforeAttributeName(t *testing.T) {
	assertHtmlTokens("<p a/=\">y</p>", "TAGBEGIN: <p", "ATTRNAME: a/", "ATTRVALUE: \"", "TAGEND: >", "TEXT: y", "TAGBEGIN: </p", "TAGEND: >")
	assertHtmlTokens("<p a=\"x\"/=\">y</p>", "TAGBEGIN: <p", "ATTRNAME: a", "ATTRVALUE: \"x\"", "ATTRNAME: /", "ATTRVALUE: \"", "TAGEND: >", "TEXT: y", "TAGBEGIN: </p", "TAGEND: >")
	assertHtmlTokens("<p a/b=\"x\">y</p>", "TAGBEGIN: <p", "ATTRNAME: a/b", "ATTRVALUE: \"x\"", "TAGEND: >", "TEXT: y", "TAGBEGIN: </p", "TAGEND: >")
}

func TestQuoteInUnquotedValueIsPartOfTheValue(t *testing.T) {
	assertHtmlTokens("<p class=x=\"y\">z</p>", "TAGBEGIN: <p", "ATTRNAME: class", "ATTRVALUE: x=\"y\"", "TAGEND: >", "TEXT: z", "TAGBEGIN: </p", "TAGEND: >")
	assertHtmlTokens("<p class=x=\">y</p>", "TAGBEGIN: <p", "ATTRNAME: class", "ATTRVALUE: x=\"", "TAGEND: >", "TEXT: y", "TAGBEGIN: </p", "TAGEND: >")
}

func TestUnterminatedQuotedValueRunsToEndOfInput(t *testing.T) {
	assertHtmlTokens("<p class=\">y</p>", "TAGBEGIN: <p", "ATTRNAME: class", "ATTRVALUE: \">y</p>")
	assertHtmlTokens("<p class = \">y</p>", "TAGBEGIN: <p", "ATTRNAME: class", "ATTRVALUE: \">y</p>")
	assertHtmlTokens("<p \"=\">y</p>", "TAGBEGIN: <p", "ATTRNAME: \"", "ATTRVALUE: \">y</p>")
}

func TestOnlyAsciiWhitespaceSeparatesTagTokens(t *testing.T) {
	for _, ws := range []string{" ", "\x09", "\x0a", "\x0c", "\x0d"} {
		assertHtmlTokens((("<b" + ws) + "title=x>y</b>"), "TAGBEGIN: <b", "ATTRNAME: title", "ATTRVALUE: x", "TAGEND: >", "TEXT: y", "TAGBEGIN: </b", "TAGEND: >")
		assertHtmlTokens((("<style>a</style" + ws) + ">b"), "TAGBEGIN: <style", "TAGEND: >", "UNESCAPED: a", "TAGBEGIN: </style", "TAGEND: >", "TEXT: b")
	}
	for _, notWs := range []string{
		"\x0b", "\x1c", "\x1f", "\u0085", "\u00a0", "\u1680",
		"\u2000", "\u2028", "\u2029", "\u205f", "\u3000"} {
		m := "U+" + strconv.FormatUint(uint64(firstRune(notWs)), 16)
		// Part of the tag name.
		assertHtmlTokensFor(m, "<b"+notWs+"title=x>y</b>",
			"TAGBEGIN: <b"+notWs+"title=x", "TAGEND: >",
			"TEXT: y", "TAGBEGIN: </b", "TAGEND: >")
		// Part of an unquoted attribute value.
		assertHtmlTokensFor(m, "<b title=x"+notWs+"id=z>y</b>",
			"TAGBEGIN: <b", "ATTRNAME: title", "ATTRVALUE: x"+notWs+"id=z",
			"TAGEND: >", "TEXT: y", "TAGBEGIN: </b", "TAGEND: >")
		// Part of the next attribute's name after a quoted value.
		assertHtmlTokensFor(m, "<b title='x'"+notWs+"id=z>y</b>",
			"TAGBEGIN: <b", "ATTRNAME: title", "ATTRVALUE: 'x'",
			"ATTRNAME: "+notWs+"id", "ATTRVALUE: z", "TAGEND: >",
			"TEXT: y", "TAGBEGIN: </b", "TAGEND: >")
		// Does not end the end tag of a raw text element, so the element
		// stays open just as it does in a browser.
		assertHtmlTokensFor(m, "<style>a</style"+notWs+">b",
			"TAGBEGIN: <style", "TAGEND: >",
			"UNESCAPED: a</style"+notWs+">b")
	}
}

// lex dumps the tokens of input to out, one per line, in the format of the
// original's golden file: the type name padded to the widest type name, the C
// style escaped token text in brackets, and the token's byte range.
func lexHtml(input string, out *jStringBuilder) {
	maxTypeLength := 0
	for _, name := range htmlTokenNames {
		if len(name) > maxTypeLength {
			maxTypeLength = len(name)
		}
	}
	lexer := newLexer(input)
	for lexer.hasNext() {
		tk := lexer.next()
		// Do C style escaping of the token text so that each token in the
		// golden file can fit on one line.
		escaped := strings.ReplaceAll(
			strings.ReplaceAll(input[tk.start:tk.end], "\\", "\\\\"),
			"\n", "\\n")
		typ := htmlTokenNames[tk.typ]
		out.Append(typ)
		for nPadding := maxTypeLength - len(typ); nPadding > 0; nPadding-- {
			out.Append(' ')
		}
		out.Append(" [").Append(escaped).Append("]  :  ").
			Append(strconv.Itoa(tk.start)).Append('-').
			Append(strconv.Itoa(tk.end)).
			Append("\n")
	}
}

// assertTokens lexes markup and checks the tokens against golden, each given
// as "TYPE: text".
func assertHtmlTokens(markup string, golden ...string) {
	assertHtmlTokensFor(markup, markup, golden...)
}

// assertTokensFor is assertTokens with the original's message first.
func assertHtmlTokensFor(message, markup string, golden ...string) {
	lexer := newLexer(markup)
	var actual []string
	for lexer.hasNext() {
		tk := lexer.next()
		actual = append(actual, htmlTokenNames[tk.typ]+": "+markup[tk.start:tk.end])
	}
	assertEqSliceMsg(t, actual, golden, message)
}

// firstRune returns the first rune of a one-rune string, 0 if there is none.
func firstRune(s string) rune {
	for _, ch := range s {
		return ch
	}
	return 0
}

// htmlTokenNames spells each token type the way the original's HtmlTokenType
// toString did.  The indexes are the tokenType constants' values.
var htmlTokenNames = [...]string{
	attrNameToken:   "ATTRNAME",
	attrValueToken:  "ATTRVALUE",
	qmarkMetaToken:  "QMARKMETA",
	commentToken:    "COMMENT",
	directiveToken:  "DIRECTIVE",
	unescapedToken:  "UNESCAPED",
	qstringToken:    "QSTRING",
	tagBeginToken:   "TAGBEGIN",
	tagEndToken:     "TAGEND",
	textToken:       "TEXT",
	ignorableToken:  "IGNORABLE",
	serverCodeToken: "SERVERCODE",
}
