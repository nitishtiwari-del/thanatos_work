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

// tokenType enumerates the types of HTML tokens.
type tokenType int

const (
	// tokenAttrName is an HTML or XML attribute name consisting of characters
	// other than whitespace, "=", or specials.
	tokenAttrName tokenType = iota
	// tokenAttrValue is an HTML value, possibly a quoted string.
	tokenAttrValue
	// tokenQMarkMeta is an HTML bogus comment, XML prologue, or XML
	// processing instruction like <? content >.
	tokenQMarkMeta
	// tokenComment is an HTML or XML style comment, <!-- for example -->.
	tokenComment
	// tokenDirective is a directive such as a DOCTYPE declaration.
	tokenDirective
	// tokenUnescaped is unescaped tag content, for instance, inside a script
	// or xmp tag.
	tokenUnescaped
	// tokenQString is a quoted string.  It should not show up in well formed
	// HTML, but may where there is an attribute value without a
	// corresponding name.
	tokenQString
	// tokenTagBegin is the beginning of a tag -- not to be confused with a
	// start tag.  Valid tag beginnings include "<a" and "</a".  The rest of
	// the tag is a series of attribute names, values, and the tag end.
	tokenTagBegin
	// tokenTagEnd is the end of a tag.  Either ">" or "/>".
	tokenTagEnd
	// tokenText is a block of text, either inside a tag, or as element
	// content.
	tokenText
	// tokenIgnorable is an ignorable whitespace node.
	tokenIgnorable
	// tokenServerCode is a server side script block a la php or jsp.
	tokenServerCode
)

// token is a range of the input document with the type of the token it holds.
// start and end are byte offsets into the document.
type token struct {
	start, end int
	typ        tokenType
}

// inContextMatches reports whether the token's text in context is match.
func (t token) inContextMatches(context, match string) bool {
	if t.end-t.start != len(match) {
		return false
	}
	return context[t.start:t.end] == match
}

// reclassify returns the token with a different type.
func (t token) reclassify(typ tokenType) token {
	return token{t.start, t.end, typ}
}
