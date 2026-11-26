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

// From section 8.1.2.6 of http://www.whatwg.org/specs/web-apps/current-work/
//
// The text in CDATA and RCDATA elements must not contain any occurrences of
// the string "</" (U+003C LESS-THAN SIGN, U+002F SOLIDUS) followed by
// characters that case-insensitively match the tag name of the element
// followed by one of U+0009 CHARACTER TABULATION, U+000A LINE FEED (LF),
// U+000B LINE TABULATION, U+000C FORM FEED (FF), U+0020 SPACE, U+003E
// GREATER-THAN SIGN (>), or U+002F SOLIDUS (/), unless that string is part of
// an escaping text span.
//
// See also
// http://www.whatwg.org/specs/web-apps/current-work/#cdata-rcdata-restrictions
// for the elements which fall in each category.

// htmlTextEscapingMode is the kind of character data that follows a start tag.
type htmlTextEscapingMode int

const (
	// pcdataMode is normally escaped character data that breaks around
	// comments and tags.
	pcdataMode htmlTextEscapingMode = iota
	// cdataMode is a span of text where HTML special characters are
	// interpreted literally, as in a SCRIPT tag.
	cdataMode
	// cdataSometimesMode is like cdataMode but only for certain browsers.
	cdataSometimesMode
	// rcdataMode is a span of text and character entity references where HTML
	// special characters are interpreted literally, as in a TITLE tag.
	rcdataMode
	// plainTextMode is a span of text where HTML special characters are
	// interpreted literally, where there is no end tag.  PLAIN_TEXT runs until
	// the end of the file.
	plainTextMode
	// voidMode cannot contain data.
	voidMode
)

var escapingModes = map[string]htmlTextEscapingMode{
	"iframe": cdataMode,
	// HTML5 does not treat listing as CDATA and treats XMP as deprecated,
	// but HTML2 does at
	// http://www.w3.org/MarkUp/1995-archive/NonStandard.html
	// Listing is not supported by browsers.
	"listing": cdataSometimesMode,

	"xmp": cdataMode,

	// Technically, noembed, noscript and noframes are CDATA_SOMETIMES but
	// we can only be hurt by allowing tag content that looks like text so
	// we treat them as regular..
	// "noembed": cdataSometimesMode,
	// "noframes": cdataSometimesMode
	// "noscript": cdataSometimesMode
	// The IE-only comment element is not here either: no current browser
	// reads its content as raw text, so treating it so lets markup inside
	// it reach the browser unvetted and unescaped.  It is an unknown
	// element, whose content is parsed and escaped like any other.

	// Runs till end of file.
	"plaintext": plainTextMode,

	"script": cdataMode,
	"style":  cdataMode,

	// Textarea and Title are RCDATA, not CDATA, so decode entity references.
	"textarea": rcdataMode,
	"title":    rcdataMode,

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

// getModeForTag returns the mode used for content following a start tag with
// the given name.
func getModeForTag(canonTagName string) htmlTextEscapingMode {
	if mode, ok := escapingModes[canonTagName]; ok {
		return mode
	}
	return pcdataMode
}

// isTagFollowedByLiteralContent reports whether content immediately following
// the start tag must be treated as special CDATA so that <'s are not treated
// as starting tags, comments or directives.
func isTagFollowedByLiteralContent(canonTagName string) bool {
	mode := getModeForTag(canonTagName)
	return mode != pcdataMode && mode != voidMode
}

// isVoidElement reports whether the tag cannot contain any content -- whether
// an HTML parser considers the element to have ended immediately after the
// start tag.
func isVoidElement(canonTagName string) bool {
	return getModeForTag(canonTagName) == voidMode
}
