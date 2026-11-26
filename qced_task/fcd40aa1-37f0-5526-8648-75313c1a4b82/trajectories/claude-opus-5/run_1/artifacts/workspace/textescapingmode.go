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

// TextEscapingMode describes how an HTML parser reads the content of an
// element, from section 8.1.2.6 of https://www.whatwg.org/specs/web-apps/current-work/
//
// The text in CDATA and RCDATA elements must not contain any occurrences of
// the string "</" followed by characters that case-insensitively match the
// tag name of the element followed by whitespace, ">" or "/", unless that
// string is part of an escaping text span.
type TextEscapingMode int

const (
	// PCDATA is normally escaped character data that breaks around comments
	// and tags.
	PCDATA TextEscapingMode = iota
	// CDATA is a span of text where HTML special characters are interpreted
	// literally, as in a script tag.
	CDATA
	// CDATASometimes is like CDATA but only for certain browsers.
	CDATASometimes
	// RCDATA is a span of text and character entity references where HTML
	// special characters are interpreted literally, as in a title tag.
	RCDATA
	// PlainText is a span of text where HTML special characters are
	// interpreted literally, and which runs until the end of the file.
	PlainText
	// Void elements cannot contain data.
	Void
)

// escapingModes maps element names to the mode used for their content.
var escapingModes = map[string]TextEscapingMode{
	"iframe": CDATA,
	// HTML5 does not treat listing as CDATA and treats XMP as deprecated,
	// but HTML2 does at
	// http://www.w3.org/MarkUp/1995-archive/NonStandard.html
	// Listing is not supported by browsers.
	"listing": CDATASometimes,
	"xmp":     CDATA,
	// Technically, noembed, noscript and noframes are CDATASometimes but we
	// can only be hurt by allowing tag content that looks like text so we
	// treat them as regular.
	//
	// The IE-only comment element is not here either: no current browser
	// reads its content as raw text, so treating it so would let markup
	// inside it reach the browser unvetted and unescaped.  It is an unknown
	// element, whose content is parsed and escaped like any other.
	//
	// plaintext runs till end of file.
	"plaintext": PlainText,
	"script":    CDATA,
	"style":     CDATA,
	// Textarea and title are RCDATA, not CDATA, so decode entity references.
	"textarea": RCDATA,
	"title":    RCDATA,
	// Nodes that can't contain content.
	// http://www.w3.org/TR/html-markup/syntax.html#void-elements
	"area":    Void,
	"base":    Void,
	"br":      Void,
	"col":     Void,
	"command": Void,
	"embed":   Void,
	"hr":      Void,
	"img":     Void,
	"input":   Void,
	"keygen":  Void,
	"link":    Void,
	"meta":    Void,
	"param":   Void,
	"source":  Void,
	"track":   Void,
	"wbr":     Void,
	// EMPTY per http://www.w3.org/TR/REC-html32#basefont
	"basefont": Void,
	"isindex":  Void,
}

// ModeForTag returns the mode used for content following a start tag with the
// given canonical name.
func ModeForTag(canonTagName string) TextEscapingMode {
	if mode, ok := escapingModes[canonTagName]; ok {
		return mode
	}
	return PCDATA
}

// isTagFollowedByLiteralContent reports whether content immediately following
// the start tag must be treated as special CDATA so that "<" is not treated
// as starting a tag, comment or directive.
func isTagFollowedByLiteralContent(canonTagName string) bool {
	mode := ModeForTag(canonTagName)
	return mode != PCDATA && mode != Void
}

// isVoidElement reports whether the tag cannot contain any content, that is,
// whether an HTML parser considers the element to have ended immediately
// after the start tag.
func isVoidElement(canonTagName string) bool {
	return ModeForTag(canonTagName) == Void
}
