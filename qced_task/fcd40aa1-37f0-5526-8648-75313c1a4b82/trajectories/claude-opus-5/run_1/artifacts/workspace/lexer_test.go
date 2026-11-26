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
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitizer

import (
	"strings"
	"testing"
)

// lex returns the tokens of the document, each as its type and its text.
func lex(input string) []string {
	lexer := newHTMLLexer(input)
	var tokens []string
	for lexer.hasNext() {
		t := lexer.next()
		tokens = append(tokens, tokenTypeNames[t.typ]+" "+input[t.start:t.end])
	}
	return tokens
}

// tokenTypeNames names the token types for the tests.
var tokenTypeNames = map[tokenType]string{
	tokenAttrName:   "ATTRNAME",
	tokenAttrValue:  "ATTRVALUE",
	tokenQMarkMeta:  "QMARKMETA",
	tokenComment:    "COMMENT",
	tokenDirective:  "DIRECTIVE",
	tokenUnescaped:  "UNESCAPED",
	tokenQString:    "QSTRING",
	tokenTagBegin:   "TAGBEGIN",
	tokenTagEnd:     "TAGEND",
	tokenText:       "TEXT",
	tokenIgnorable:  "IGNORABLE",
	tokenServerCode: "SERVERCODE",
}

func TestLexer(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"hello", []string{"TEXT hello"}},
		{
			"<b>hi</b>",
			[]string{"TAGBEGIN <b", "TAGEND >", "TEXT hi", "TAGBEGIN </b", "TAGEND >"},
		},
		{
			`<a href="x" title=y disabled>`,
			[]string{
				"TAGBEGIN <a", "ATTRNAME href", "ATTRVALUE \"x\"",
				"ATTRNAME title", "ATTRVALUE y", "ATTRNAME disabled", "TAGEND >",
			},
		},
		{
			"<br/>",
			[]string{"TAGBEGIN <br", "TAGEND />"},
		},
		{
			"<!-- c -->",
			[]string{"COMMENT <!-- c -->"},
		},
		{
			"<!doctype html>",
			[]string{"DIRECTIVE <!doctype html>"},
		},
		{
			"<?pi?>",
			[]string{"QMARKMETA <?pi?>"},
		},
		{
			"<script>a<b</script>",
			[]string{
				"TAGBEGIN <script", "TAGEND >", "UNESCAPED a<b",
				"TAGBEGIN </script", "TAGEND >",
			},
		},
		{
			"<textarea>a&amp;b</textarea>",
			[]string{
				"TAGBEGIN <textarea", "TAGEND >", "TEXT a&amp;b",
				"TAGBEGIN </textarea", "TAGEND >",
			},
		},
		{
			"a < b",
			[]string{"TEXT a < b"},
		},
		{
			"<3",
			[]string{"TEXT <3"},
		},
		{
			"</>",
			[]string{"COMMENT </>"},
		},
		{
			"<b foo=>",
			[]string{"TAGBEGIN <b", "ATTRNAME foo", "ATTRVALUE ", "TAGEND >"},
		},
	}
	for _, test := range tests {
		got := lex(test.input)
		if strings.Join(got, "|") != strings.Join(test.want, "|") {
			t.Errorf("lex(%q) =\n %v\nwant\n %v", test.input, got, test.want)
		}
	}
}

func TestCanonicalNames(t *testing.T) {
	tests := []struct{ in, want string }{
		{"B", "b"},
		{"DIV", "div"},
		{"foreignObject", "foreignObject"},
		{"FOREIGNOBJECT", "foreignobject"},
		{"svg:circle", "svg:circle"},
	}
	for _, test := range tests {
		if got := canonicalElementName(test.in); got != test.want {
			t.Errorf("canonicalElementName(%q) = %q, want %q", test.in, got, test.want)
		}
	}
	if got := canonicalAttributeName("viewBox"); got != "viewBox" {
		t.Errorf("canonicalAttributeName(viewBox) = %q", got)
	}
	if got := canonicalAttributeName("HREF"); got != "href" {
		t.Errorf("canonicalAttributeName(HREF) = %q", got)
	}
}

func TestRendererRejectsInvalidNames(t *testing.T) {
	var out strings.Builder
	var errors []string
	renderer := NewStreamRenderer(&out, func(message string) {
		errors = append(errors, message)
	})
	renderer.OpenDocument()
	renderer.OpenTag("b", []string{"id", "x", "0bad", "y"})
	renderer.Text("hi")
	renderer.CloseTag("b")
	renderer.OpenTag("not a name", nil)
	renderer.CloseDocument()
	if got := out.String(); got != `<b id="x">hi</b>` {
		t.Errorf("rendered %q", got)
	}
	if len(errors) != 2 {
		t.Errorf("errors = %v, want two", errors)
	}
}

func TestRendererEscapesRawTextThatWouldCloseTheElement(t *testing.T) {
	var out strings.Builder
	var errors []string
	renderer := NewStreamRenderer(&out, func(message string) {
		errors = append(errors, message)
	})
	renderer.OpenDocument()
	renderer.OpenTag("style", nil)
	renderer.Text("p { color: red }")
	renderer.CloseTag("style")
	renderer.OpenTag("style", nil)
	renderer.Text("</style>")
	renderer.CloseTag("style")
	renderer.CloseDocument()
	if got := out.String(); got != "<style>p { color: red }</style><style></style>" {
		t.Errorf("rendered %q", got)
	}
	if len(errors) != 1 {
		t.Errorf("errors = %v, want one", errors)
	}
}
