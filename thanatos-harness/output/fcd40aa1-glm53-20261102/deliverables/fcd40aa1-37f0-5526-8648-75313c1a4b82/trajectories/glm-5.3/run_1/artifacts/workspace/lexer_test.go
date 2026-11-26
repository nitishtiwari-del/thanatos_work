// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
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
	"fmt"
	"os"
	"strings"
	"testing"
)

// lexAll appends to out the C-escaped token dump the original's lex helper
// produces, so a whole document can be compared against a golden file.
func lexAll(input string, out *strings.Builder) {
	lexer := newHtmlLexer(input)
	maxTypeLength := 0
	for _, name := range htmlTokenTypeNames() {
		if len(name) > maxTypeLength {
			maxTypeLength = len(name)
		}
	}

	for lexer.hasNext() {
		t, _ := lexer.next()
		// Do C style escaping of the token text so that each token in the golden
		// file can fit on one line.
		escaped := strings.ReplaceAll(input[t.start:t.end], "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "\n", "\\n")
		typeStr := t.typ.String()
		out.WriteString(typeStr)
		for i := maxTypeLength - len(typeStr); i > 0; i-- {
			out.WriteByte(' ')
		}
		fmt.Fprintf(out, " [%s]  :  %d-%d\n", escaped, t.start, t.end)
	}
}

// htmlTokenTypeNames lists every token type name, to pad the dump.
func htmlTokenTypeNames() []string {
	return []string{
		attrNameToken.String(), attrValueToken.String(), qmarkMetaToken.String(),
		commentToken.String(), directiveToken.String(), unescapedToken.String(),
		qstringToken.String(), tagBeginToken.String(), tagEndToken.String(),
		textToken.String(), ignorableToken.String(), serverCodeToken.String(),
	}
}

func TestHtmlLexer(t *testing.T) {
	// Do the lexing.
	inputBytes, err := os.ReadFile("testdata/htmllexerinput1.html")
	if err != nil {
		t.Fatal(err)
	}
	input := strings.ReplaceAll(string(inputBytes), "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	var actual strings.Builder
	lexAll(input, &actual)

	// Get the golden.
	goldenBytes, err := os.ReadFile("testdata/htmllexergolden1.txt")
	if err != nil {
		t.Fatal(err)
	}
	golden := strings.ReplaceAll(string(goldenBytes), "\r\n", "\n")
	golden = strings.ReplaceAll(golden, "\r", "\n")

	// Compare.
	if actualStr := actual.String(); actualStr != golden {
		t.Errorf("lexing differs from the golden file:\n%s", firstDiff(golden, actualStr))
	}
}

// firstDiff renders the first differing lines of two strings.
func firstDiff(want, got string) string {
	wantLines := strings.Split(want, "\n")
	gotLines := strings.Split(got, "\n")
	var out strings.Builder
	for i := 0; i < len(wantLines) && i < len(gotLines); i++ {
		if wantLines[i] != gotLines[i] {
			fmt.Fprintf(&out, "line %d:\n  want %q\n  got  %q\n", i+1, wantLines[i], gotLines[i])
			return out.String()
		}
	}
	fmt.Fprintf(&out, "different number of lines: want %d, got %d\n",
		len(wantLines), len(gotLines))
	return out.String()
}

// lexerTokens renders the token stream of markup as "TYPE: text" pairs.
func lexerTokens(markup string) []string {
	lexer := newHtmlLexer(markup)
	var actual []string
	for lexer.hasNext() {
		t, _ := lexer.next()
		actual = append(actual, t.typ.String()+": "+markup[t.start:t.end])
	}
	return actual
}

// assertTokens checks the token stream of markup against the golden
// "TYPE: text" pairs.
func assertTokens(t *testing.T, markup string, golden ...string) {
	t.Helper()
	checkLexerTokens(t, markup, markup, lexerTokens(markup), golden)
}

// assertTokensFor is assertTokens with the message the failure carries.
func assertTokensFor(t *testing.T, message, markup string, golden ...string) {
	t.Helper()
	checkLexerTokens(t, message, markup, lexerTokens(markup), golden)
}

// checkLexerTokens compares a token dump with the golden pairs.
func checkLexerTokens(t *testing.T, message, markup string, actual, golden []string) {
	t.Helper()
	if strings.Join(actual, "\n") != strings.Join(golden, "\n") {
		t.Errorf("%s: tokens of %q differ\n  got  %q\n  want %q",
			message, markup, actual, golden)
	}
}

func TestLexerEofInTag(t *testing.T) {
	assertTokens(t, "<div", "TAGBEGIN: <div")
	assertTokens(t, "</div", "TAGBEGIN: </div")
	assertTokens(t, "<div\n", "TAGBEGIN: <div")
	assertTokens(t, "</div\n", "TAGBEGIN: </div")
	assertTokens(t, "<div", "TAGBEGIN: <div")
	assertTokens(t, "</div", "TAGBEGIN: </div")
	assertTokens(t, "<div\n", "TAGBEGIN: <div")
	assertTokens(t, "</div\n", "TAGBEGIN: </div")
}

// TestLexerEndTagOpenFollowedByANonLetter: after </, only a letter starts an end
// tag.  A browser drops </> outright, turns anything else into a bogus comment
// that runs to the next >, and takes </ at the end of input as text (#410).
// Inside literal content none of that applies.
func TestLexerEndTagOpenFollowedByANonLetter(t *testing.T) {
	assertTokens(t, "</>", "COMMENT: </>")
	assertTokens(t, "</ notatag>x", "COMMENT: </ notatag>", "TEXT: x")
	assertTokens(t, "</\"<p>y</p>",
		"COMMENT: </\"<p>", "TEXT: y", "TAGBEGIN: </p", "TAGEND: >")
	assertTokens(t, "</<p>y", "COMMENT: </<p>", "TEXT: y")
	// Unterminated, the bogus comment runs to the end of input.
	assertTokens(t, "</\"", "COMMENT: </\"")
	assertTokens(t, "</", "TEXT: </")
	assertTokens(t, "a</", "TEXT: a</")
	// Literal content is text whatever follows "</", up to its end tag.
	assertTokens(t, "<script></\"</script>",
		"TAGBEGIN: <script", "TAGEND: >", "UNESCAPED: </\"",
		"TAGBEGIN: </script", "TAGEND: >")
	assertTokens(t, "<style>a</ b</style>",
		"TAGBEGIN: <style", "TAGEND: >", "UNESCAPED: a</ b",
		"TAGBEGIN: </style", "TAGEND: >")
}

func TestLexerPartialTagInCData(t *testing.T) {
	assertTokens(t, "<script>w('</b')</script>",
		"TAGBEGIN: <script",
		"TAGEND: >",
		"UNESCAPED: w('</b')",
		"TAGBEGIN: </script",
		"TAGEND: >")
}

func TestLexerUrlEndingInSlashOutsideQuotes(t *testing.T) {
	assertTokens(t, "<a href=http://foo.com/>Clicky</a>",
		"TAGBEGIN: <a",
		"ATTRNAME: href",
		"ATTRVALUE: http://foo.com/",
		"TAGEND: >",
		"TEXT: Clicky",
		"TAGBEGIN: </a",
		"TAGEND: >")
}

func TestLexerSlashStartsAnUnquotedValueAfterEquals(t *testing.T) {
	for _, markup := range []string{"<path d=/>x</path>", "<path d = />x</path>"} {
		assertTokens(t, markup,
			"TAGBEGIN: <path",
			"ATTRNAME: d",
			"ATTRVALUE: /",
			"TAGEND: >",
			"TEXT: x",
			"TAGBEGIN: </path",
			"TAGEND: >")
	}
}

// TestLexerShortTags: see comments in html-sanitizer-test.js as to why we don't
// bother with short tags.  In short, they are not in HTML5 and not implemented
// properly in existing HTML4 clients.
func TestLexerShortTags(t *testing.T) {
	assertTokens(t, "<p<a href=\"/\">first part of the text</> second part",
		"TAGBEGIN: <p",
		"ATTRNAME: <a",
		"ATTRNAME: href",
		"ATTRVALUE: \"/\"",
		"TAGEND: >",
		"TEXT: first part of the text",
		// "</>" is nothing to a browser: an empty comment here.
		"COMMENT: </>",
		"TEXT:  second part")
	assertTokens(t, "<p/b/",
		"TAGBEGIN: <p",
		"ATTRNAME: /",
		"ATTRNAME: b/")
	assertTokens(t, "<p<b>",
		"TAGBEGIN: <p",
		"ATTRNAME: <b",
		"TAGEND: >")
}

func TestLexerCommentDeclarationWith0CommentsAndXss(t *testing.T) {
	// check https://datatrack.ietf.org/doc/html/rfc1866#section-3.2.5
	assertTokens(t, "<!><img src=1 onError=alert(\"nice\")>",
		"COMMENT: <!>",
		"TAGBEGIN: <img",
		"ATTRNAME: src",
		"ATTRVALUE: 1",
		"ATTRNAME: onError",
		"ATTRVALUE: alert(\"nice\")",
		"TAGEND: >")
}

func TestLexerTextEndingWithTagOpenAndBang(t *testing.T) {
	// taken from https://html.spec.whatwg.org/#comments
	assertTokens(t, "<!--My favorite operators are > and <!--><a></a>",
		"COMMENT: <!--My favorite operators are > and <!-->",
		"TAGBEGIN: <a",
		"TAGEND: >",
		"TAGBEGIN: </a",
		"TAGEND: >")
}

func TestLexerDashDashBangComment(t *testing.T) {
	assertTokens(t, "<!-- --!-->", "COMMENT: <!-- --!-->")
}

func TestLexerAbruptClosingOfEmptyComment(t *testing.T) {
	assertTokens(t, "<!--><img>a<!--->b<!->c",
		"COMMENT: <!-->",
		"TAGBEGIN: <img",
		"TAGEND: >",
		"TEXT: a",
		"COMMENT: <!--->",
		"TEXT: b",
		"COMMENT: <!->",
		"TEXT: c")
}

// TestLexerBangDashIsABogusComment: <!- followed by anything but a dash is a
// bogus comment that ends at the first '>', so <!-> must not swallow the
// following tag.
func TestLexerBangDashIsABogusComment(t *testing.T) {
	assertTokens(t, "<!->c<b>after</b>",
		"COMMENT: <!->",
		"TEXT: c",
		"TAGBEGIN: <b",
		"TAGEND: >",
		"TEXT: after",
		"TAGBEGIN: </b",
		"TAGEND: >")
	assertTokens(t, "<!-x>c<b>after</b>",
		"DIRECTIVE: <!-x>",
		"TEXT: c",
		"TAGBEGIN: <b",
		"TAGEND: >",
		"TEXT: after",
		"TAGBEGIN: </b",
		"TAGEND: >")
}

// TestLexerDashDashBangClosesCommentAfterLeadingDashes: issue #258: <!--
// followed only by dashes and then --!> must terminate rather than swallowing
// the rest of the document.
func TestLexerDashDashBangClosesCommentAfterLeadingDashes(t *testing.T) {
	for _, markup := range []string{"<!----!><b>after</b>", "<!-----!><b>after</b>"} {
		assertTokens(t, markup,
			"COMMENT: "+markup[:strings.Index(markup, ">")+1],
			"TAGBEGIN: <b",
			"TAGEND: >",
			"TEXT: after",
			"TAGBEGIN: </b",
			"TAGEND: >")
	}
	// Fewer than two dashes after <!-- do not reach the comment end state,
	// so !> is ordinary comment content and the comment runs to the end.
	assertTokens(t, "<!--!><b>after</b>", "COMMENT: <!--!><b>after</b>")
	assertTokens(t, "<!---!><b>after</b>", "COMMENT: <!---!><b>after</b>")
}

// TestLexerCommentCloseRequiresAdjacentDashes: a dash followed by other content
// is ordinary comment text; only a contiguous --> (or --!>) closes the
// comment, as in a browser.
func TestLexerCommentCloseRequiresAdjacentDashes(t *testing.T) {
	assertTokens(t, "<!-- a -x-><b>after</b>",
		"COMMENT: <!-- a -x-><b>after</b>")
	assertTokens(t, "<!-- a --b-><b>after</b>",
		"COMMENT: <!-- a --b-><b>after</b>")
	for _, markup := range []string{"<!-- a -x--><b>after</b>", "<!-- a --b--><b>after</b>"} {
		assertTokens(t, markup,
			"COMMENT: "+markup[:strings.Index(markup, ">")+1],
			"TAGBEGIN: <b",
			"TAGEND: >",
			"TEXT: after",
			"TAGBEGIN: </b",
			"TAGEND: >")
	}
	// Issue #231: the comment used to end at "->" before "I'M".
	assertTokens(t, "<!-- COMMENT -- ME -> I'M ALONE --> MY CODE",
		"COMMENT: <!-- COMMENT -- ME -> I'M ALONE -->",
		"TEXT:  MY CODE")
}

func TestLexerIncorrectlyClosedComment(t *testing.T) {
	assertTokens(t, "<!-- Comment --!><img>",
		"COMMENT: <!-- Comment --!>",
		"TAGBEGIN: <img",
		"TAGEND: >")
}

// TestLexerQuoteNotAfterEqualsIsPartOfAttributeName: issue #189: the WHATWG
// tokenizer only starts a quoted value directly after an attribute name and
// '='.  A quote anywhere else in a tag is an ordinary character of an attribute
// name, so it must not pair with a later quote and swallow the tag's '>' and the
// content after it.
func TestLexerQuoteNotAfterEqualsIsPartOfAttributeName(t *testing.T) {
	assertTokens(t, "<p class=\"test\" \"=\"\">bar</p> <p>baz</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: class",
		"ATTRVALUE: \"test\"",
		"ATTRNAME: \"",
		"ATTRVALUE: \"\"",
		"TAGEND: >",
		"TEXT: bar",
		"TAGBEGIN: </p",
		"TAGEND: >",
		"TEXT:  ",
		"TAGBEGIN: <p",
		"TAGEND: >",
		"TEXT: baz",
		"TAGBEGIN: </p",
		"TAGEND: >")
	assertTokens(t, "<p class=\"test\" \">bar</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: class",
		"ATTRVALUE: \"test\"",
		"ATTRNAME: \"",
		"TAGEND: >",
		"TEXT: bar",
		"TAGBEGIN: </p",
		"TAGEND: >")
	assertTokens(t, "<p \"a>b\">c</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: \"a",
		"TAGEND: >",
		"TEXT: b\">c",
		"TAGBEGIN: </p",
		"TAGEND: >")
	assertTokens(t, "<p class=\"a\"\"b\">x</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: class",
		"ATTRVALUE: \"a\"",
		"ATTRNAME: \"b\"",
		"TAGEND: >",
		"TEXT: x",
		"TAGBEGIN: </p",
		"TAGEND: >")
	assertTokens(t, "<p 'class'=\"test\">bar</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: 'class'",
		"ATTRVALUE: \"test\"",
		"TAGEND: >",
		"TEXT: bar",
		"TAGBEGIN: </p",
		"TAGEND: >")
}

// TestLexerSlashInTagReturnsToBeforeAttributeName: a '/' that does not close
// the tag puts the tokenizer back before an attribute name, so the '=' after it
// starts a name rather than introducing a value, and the quote after that is not
// a delimiter.  HtmlLexer still pairs the '/' name with the quote as its value,
// which is harmless: no policy allows either name and the tag ends at the '>'.
func TestLexerSlashInTagReturnsToBeforeAttributeName(t *testing.T) {
	assertTokens(t, "<p a/=\">y</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: a/",
		"ATTRVALUE: \"",
		"TAGEND: >",
		"TEXT: y",
		"TAGBEGIN: </p",
		"TAGEND: >")
	assertTokens(t, "<p a=\"x\"/=\">y</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: a",
		"ATTRVALUE: \"x\"",
		"ATTRNAME: /",
		"ATTRVALUE: \"",
		"TAGEND: >",
		"TEXT: y",
		"TAGBEGIN: </p",
		"TAGEND: >")
	// A '/' inside a name is just a character of it, so the value follows.
	assertTokens(t, "<p a/b=\"x\">y</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: a/b",
		"ATTRVALUE: \"x\"",
		"TAGEND: >",
		"TEXT: y",
		"TAGBEGIN: </p",
		"TAGEND: >")
}

// TestLexerQuoteInUnquotedValueIsPartOfTheValue: once an unquoted value has
// started, a quote belongs to that value even when it directly follows an '=',
// as in the tokenizer's unquoted value state, so it does not start a new quoted
// value either.
func TestLexerQuoteInUnquotedValueIsPartOfTheValue(t *testing.T) {
	assertTokens(t, "<p class=x=\"y\">z</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: class",
		"ATTRVALUE: x=\"y\"",
		"TAGEND: >",
		"TEXT: z",
		"TAGBEGIN: </p",
		"TAGEND: >")
	assertTokens(t, "<p class=x=\">y</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: class",
		"ATTRVALUE: x=\"",
		"TAGEND: >",
		"TEXT: y",
		"TAGBEGIN: </p",
		"TAGEND: >")
}

// TestLexerUnterminatedQuotedValueRunsToEndOfInput: conversely, a quote that
// does begin a value and is never closed takes the rest of the input, which is
// where a browser hits EOF in the tag.
func TestLexerUnterminatedQuotedValueRunsToEndOfInput(t *testing.T) {
	assertTokens(t, "<p class=\">y</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: class",
		"ATTRVALUE: \">y</p>")
	assertTokens(t, "<p class = \">y</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: class",
		"ATTRVALUE: \">y</p>")
	// In "=", the first quote names an attribute and the second, which
	// follows the '=', begins its value.
	assertTokens(t, "<p \"=\">y</p>",
		"TAGBEGIN: <p",
		"ATTRNAME: \"",
		"ATTRVALUE: \">y</p>")
}

// TestLexerOnlyAsciiWhitespaceSeparatesTagTokens: the five ASCII whitespace
// characters end a tag name or an unquoted attribute value.
// Character.isWhitespace also accepts U+000B, U+001C..U+001F and the Unicode
// space separators, but the WHATWG tokenizer keeps those inside names and
// values, as validator.nu confirms for each of the characters below.
func TestLexerOnlyAsciiWhitespaceSeparatesTagTokens(t *testing.T) {
	for _, ws := range []string{" ", "\t", "\n", "\f", "\r"} {
		assertTokens(t, "<b"+ws+"title=x>y</b>",
			"TAGBEGIN: <b", "ATTRNAME: title", "ATTRVALUE: x", "TAGEND: >",
			"TEXT: y", "TAGBEGIN: </b", "TAGEND: >")
		assertTokens(t, "<style>a</style"+ws+">b",
			"TAGBEGIN: <style", "TAGEND: >",
			"UNESCAPED: a", "TAGBEGIN: </style", "TAGEND: >", "TEXT: b")
	}
	for _, notWs := range []string{
		"\u000b", "\u001c", "\u001f", "\u0085", "\u00a0", "\u1680",
		"\u2000", "\u2028", "\u2029", "\u205f", "\u3000"} {
		m := fmt.Sprintf("U+%04X", []rune(notWs)[0])
		// Part of the tag name.
		assertTokensFor(t, m, "<b"+notWs+"title=x>y</b>",
			"TAGBEGIN: <b"+notWs+"title=x", "TAGEND: >",
			"TEXT: y", "TAGBEGIN: </b", "TAGEND: >")
		// Part of an unquoted attribute value.
		assertTokensFor(t, m, "<b title=x"+notWs+"id=z>y</b>",
			"TAGBEGIN: <b", "ATTRNAME: title",
			"ATTRVALUE: x"+notWs+"id=z",
			"TAGEND: >", "TEXT: y", "TAGBEGIN: </b", "TAGEND: >")
		// Part of the next attribute's name after a quoted value.
		assertTokensFor(t, m, "<b title='x'"+notWs+"id=z>y</b>",
			"TAGBEGIN: <b", "ATTRNAME: title", "ATTRVALUE: 'x'",
			"ATTRNAME: "+notWs+"id", "ATTRVALUE: z", "TAGEND: >",
			"TEXT: y", "TAGBEGIN: </b", "TAGEND: >")
		// Does not end the end tag of a raw text element, so the element
		// stays open just as it does in a browser.
		assertTokensFor(t, m, "<style>a</style"+notWs+">b",
			"TAGBEGIN: <style", "TAGEND: >",
			"UNESCAPED: a</style"+notWs+">b")
	}
}
