// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

// nullTokenType marks the absence of a token, where the original returns null.
const nullTokenType = ^tokenType(0)

// tokenType classifies an HTML token, as the original's HtmlTokenType does.
type tokenType uint8

const (
	// An HTML or XML attribute name consisting of characters other than
	// whitespace, =, or specials.
	attrNameToken tokenType = iota
	// An attribute value.
	attrValueToken
	// A meta token that starts with <? and ends with >.
	qmarkMetaToken
	// An HTML or XML style comment, <!-- for example -->.
	commentToken
	// A directive such as a DOCTYPE declaration.
	directiveToken
	// Unescaped tag, for instance, inside a script, or xmp tag.
	unescapedToken
	// A quoted string.  Should not show up in well formed HTML, but may where
	// there is an attribute value without a corresponding name.
	qstringToken
	// The beginning of a tag -- not to be confused with a start tag.  Valid tag
	// beginnings include <a and </a.  The rest of the tag is a series of
	// attribute names, values, and the tag end.
	tagBeginToken
	// The end of a tag.  Either > or />.
	tagEndToken
	// A block of text, either inside a tag, or as element content.
	textToken
	// Ignorable whitespace nodes.
	ignorableToken
	// A server side script block a la php or jsp.
	serverCodeToken
)

// htmlToken is a lexical token: a half-open byte range in the source document
// and its type.
type htmlToken struct {
	// start is the byte offset of the first character of the token.
	start int
	// end is the byte offset after the last character of the token.
	end int
	// typ is the type of the token.
	typ tokenType
}

func newToken(start, end int, typ tokenType) htmlToken {
	return htmlToken{start: start, end: end, typ: typ}
}

// tokenInContextMatches reports whether the token's text in context equals
// match.
func (t htmlToken) tokenInContextMatches(context, match string) bool {
	n := t.end - t.start
	if n != len(match) {
		return false
	}
	return context[t.start:t.end] == match
}

// reclassify returns the same range with a different type.
func (t htmlToken) reclassify(typ tokenType) htmlToken {
	return htmlToken{start: t.start, end: t.end, typ: typ}
}

// textOf returns the token's text in context.
func (t htmlToken) textOf(context string) string { return context[t.start:t.end] }
