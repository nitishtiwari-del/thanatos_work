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

// textEscapingMode is the way a browser reads the content following a start
// tag, from section 8.1.2.6 of the WHATWG HTML specification.
//
// The text in CDATA and RCDATA elements must not contain any occurrences of
// the string "</" (U+003C LESS-THAN SIGN, U+002F SOLIDUS) followed by
// characters that case-insensitively match the tag name of the element
// followed by one of U+0009 CHARACTER TABULATION, U+000A LINE FEED (LF),
// U+000B LINE TABULATION, U+000C FORM FEED (FF), U+0020 SPACE, U+003E
// GREATER-THAN SIGN (>), or U+002F SOLIDUS (/), unless that string is part of
// an escaping text span.
type textEscapingMode uint8

const (
	// pcdata is normally escaped character data that breaks around comments
	// and tags.
	pcdata textEscapingMode = iota
	// cdata is a span of text where HTML special characters are interpreted
	// literally, as in a SCRIPT tag.
	cdata
	// cdataSometimes is like cdata but only for certain browsers.
	cdataSometimes
	// rcdata is a span of text and character entity references where HTML
	// special characters are interpreted literally, as in a TITLE tag.
	rcdata
	// plainText is a span of text where HTML special characters are
	// interpreted literally, where there is no end tag.  PLAIN_TEXT runs
	// until the end of the file.
	plainText
	// voidMode marks a node that cannot contain content.
	voidMode
)

// escapingModes holds the mode used for content following a start tag with the
// given name.
var escapingModes = map[string]textEscapingMode{
	"iframe":    cdata,
	"listing":   cdataSometimes,
	"xmp":       cdata,
	"plaintext": plainText,
	"script":    cdata,
	"style":     cdata,
	"textarea":  rcdata,
	"title":     rcdata,

	// Nodes that can't contain content.
	// http://www.w3.org/TR/html-markup/syntax.html#void-elements
	"area":    voidMode,
	"base":    voidMode,
	"br":      voidMode,
	"col":     voidMode,
	"command": voidMode,
	"embed":   voidMode,
	"hr":      voidMode,
	"img":     voidMode,
	"input":   voidMode,
	"keygen":  voidMode,
	"link":    voidMode,
	"meta":    voidMode,
	"param":   voidMode,
	"source":  voidMode,
	"track":   voidMode,
	"wbr":     voidMode,

	// EMPTY per http://www.w3.org/TR/REC-html32#basefont
	"basefont": voidMode,
	"isindex":  voidMode,
}

// modeForTag is the mode used for content following a start tag with the given
// name.
func modeForTag(canonTagName string) textEscapingMode {
	if mode, ok := escapingModes[canonTagName]; ok {
		return mode
	}
	return pcdata
}

// isTagFollowedByLiteralContent reports whether content immediately following
// the start tag must be treated as special CDATA so that <'s are not treated as
// starting tags, comments or directives.
func isTagFollowedByLiteralContent(canonTagName string) bool {
	mode := modeForTag(canonTagName)
	return mode != pcdata && mode != voidMode
}

// isVoidElement reports whether the tag cannot contain any content -- whether
// an HTML parser considers the element to have ended immediately after the
// start tag.
func isVoidElement(canonTagName string) bool {
	return modeForTag(canonTagName) == voidMode
}
