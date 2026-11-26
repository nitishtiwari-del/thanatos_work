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
// A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

// htmlTokenType is the type of an HTML token.
type htmlTokenType int

const (
	// attrNameToken is an HTML or XML attribute name consisting of characters
	// other than whitespace, =, or specials.
	attrNameToken htmlTokenType = iota
	// attrValueToken is an HTML value, possibly a quoted string.
	attrValueToken
	// qmarkMetaToken is an HTML bogus comment, XML Prologue, or XML processing
	// instruction like <? content >.
	qmarkMetaToken
	// commentToken is an HTML or XML style comment, <!-- for example -->.
	commentToken
	// directiveToken is a directive such as a DOCTYPE declaration.
	directiveToken
	// unescapedToken is an unescaped tag, for instance, inside a script, or
	// xmp tag.
	unescapedToken
	// qstringToken is a quoted string.  Should not show up in well formed
	// HTML, but may where there is an attribute value without a corresponding
	// name.
	qstringToken
	// tagBeginToken is the beginning of a tag -- not to be confused with a
	// start tag.  Valid tag beginnings include <a and </a>.  The rest of the
	// tag is a series of attribute names, values, and the tag end.
	tagBeginToken
	// tagEndToken is the end of a tag.  Either > or />.
	tagEndToken
	// textToken is a block of text, either inside a tag, or as element
	// content.
	textToken
	// ignorableToken is an ignorable whitespace node.
	ignorableToken
	// serverCodeToken is a server side script block a la php or jsp.
	serverCodeToken
)

func (t htmlTokenType) String() string {
	switch t {
	case attrNameToken:
		return "ATTRNAME"
	case attrValueToken:
		return "ATTRVALUE"
	case qmarkMetaToken:
		return "QMARKMETA"
	case commentToken:
		return "COMMENT"
	case directiveToken:
		return "DIRECTIVE"
	case unescapedToken:
		return "UNESCAPED"
	case qstringToken:
		return "QSTRING"
	case tagBeginToken:
		return "TAGBEGIN"
	case tagEndToken:
		return "TAGEND"
	case textToken:
		return "TEXT"
	case ignorableToken:
		return "IGNORABLE"
	case serverCodeToken:
		return "SERVERCODE"
	}
	return "UNKNOWN"
}

// htmlToken is a range of the input together with the type of the token that
// the range forms.
type htmlToken struct {
	start int
	end   int
	typ   htmlTokenType
}

func htmlTokenInstance(start, end int, typ htmlTokenType) htmlToken {
	return htmlToken{start: start, end: end, typ: typ}
}

// tokenInContextMatches reports whether the token text equals match.
func (t htmlToken) tokenInContextMatches(context string, match string) bool {
	return context[t.start:t.end] == match
}
