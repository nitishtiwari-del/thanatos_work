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
)

// StreamRenderer writes valid, normalized HTML to an output buffer given a
// series of HTML events.  The output has well-defined tag boundaries, but
// there may be orphaned or missing close and open tags.
//
// The result of two renderers can always be concatenated to produce a larger
// snippet of HTML, but if the first was called with
// OpenTag("plaintext", ...), then any tags in the second will not be
// interpreted as tags in the concatenated version.
type StreamRenderer struct {
	output *strings.Builder
	// badHTMLHandler receives alerts when HTML cannot be rendered because
	// there is no valid HTML tree that results from that series of calls.
	// For example, it is not possible to create an HTML <style> element whose
	// textual content is "</style>".
	badHTMLHandler func(string)
	// dropListener is told about content dropped by the policy or renderer;
	// it is nil while nobody is listening.
	dropListener dropListener

	lastTagOpened    string
	pendingUnescaped *strings.Builder
	escapingMode     TextEscapingMode
	open             bool
	// foreignContentDepth counts the foreign content roots opened and not
	// subsequently closed.
	foreignContentDepth int
	// decodeTextBeforeEscaping is true when the current element is one whose
	// content the HTML lexer treats as raw text, so its text arrives with
	// character references undecoded, but it is inside foreign content where
	// browsers parse that content as markup.  Such text must be decoded
	// before it is escaped, otherwise character references would be encoded
	// twice.
	decodeTextBeforeEscaping bool
}

// NewStreamRenderer returns a renderer that appends HTML to output.
//
// badHTMLHandler, which may be nil, receives alerts when HTML cannot be
// rendered because there is no valid HTML tree that results from that series
// of calls.  What the renderer leaves out on such an alert also reaches a
// ChangeListener when the renderer is behind a ChangeReporter, as it is in
// PolicyFactory.SanitizeWithListener.
func NewStreamRenderer(output *strings.Builder, badHTMLHandler func(string)) *StreamRenderer {
	return &StreamRenderer{output: output, badHTMLHandler: badHTMLHandler, escapingMode: PCDATA}
}

// error is called when the series of calls make no sense.
func (r *StreamRenderer) error(message string, identifier string) {
	if r.badHTMLHandler != nil { // Avoid string append.
		r.badHTMLHandler(message + " : " + identifier)
	}
}

// droppedTextListener carries literal content discarded by the policy or
// renderer to ChangeReporter, which reports the loss to its listener.
type droppedTextListener interface {
	// droppedText is called with the element whose content was dropped and
	// the content that was dropped.
	droppedText(elementName, text string)
}

// dropListener carries the renderer's other drops to ChangeReporter as well:
// a start tag it did not write, and an attribute it left off one it did.
// Each also goes to the bad-HTML handler as a message, which is all there was
// before and which PolicyFactory.Sanitize wires to nobody, so without this a
// listener heard nothing of them.
type dropListener interface {
	droppedTextListener
	// droppedTag is called with a start tag the renderer did not write,
	// because the element's name is not one HTML allows or because it arrived
	// inside literal content that cannot hold a tag.  The matching end tag is
	// refused for the same reason when it comes, and is not reported: it is
	// the same loss.
	droppedTag(elementName string)
	// droppedAttribute is called with an attribute left off a start tag the
	// renderer wrote, because its name is not one HTML allows.
	droppedAttribute(elementName, name, value string)
}

// reportDropsTo sends what the renderer drops to listener, or to nobody,
// until the next OpenDocument, which starts a document with nobody listening.
func (r *StreamRenderer) reportDropsTo(listener dropListener) {
	r.dropListener = listener
}

// OpenDocument starts a document.
func (r *StreamRenderer) OpenDocument() {
	if r.open {
		panic("document already open")
	}
	r.open = true
	r.dropListener = nil
}

// CloseDocument ends the document.
func (r *StreamRenderer) CloseDocument() {
	if !r.open {
		panic("document not open")
	}
	if r.pendingUnescaped != nil {
		r.CloseTag(r.lastTagOpened)
	}
	r.open = false
}

// IsDocumentOpen reports whether OpenDocument has been called and
// CloseDocument has not subsequently been called.
func (r *StreamRenderer) IsDocumentOpen() bool {
	return r.open
}

// OpenTag writes a start tag for the element with the given attributes, which
// alternate names and values.
func (r *StreamRenderer) OpenTag(unsafeElementName string, attrs []string) {
	if !r.open {
		panic("document not open")
	}
	elementName := safeName(unsafeElementName)
	if !isValidHTMLName(elementName) {
		r.error("Invalid element name", elementName)
		if r.dropListener != nil {
			r.dropListener.droppedTag(elementName)
		}
		return
	}
	if r.pendingUnescaped != nil {
		r.error("Tag content cannot appear inside CDATA element", elementName)
		if r.dropListener != nil {
			r.dropListener.droppedTag(elementName)
		}
		return
	}
	if foreignContentRootElementNames[elementName] {
		r.foreignContentDepth++
	}
	inForeignContent := r.foreignContentDepth != 0
	tentativeEscapingMode := ModeForTag(elementName)
	r.decodeTextBeforeEscaping = inForeignContent && emitsContentLiterally(elementName, false)
	if !inForeignContent || tentativeEscapingMode == PCDATA || tentativeEscapingMode == Void {
		r.escapingMode = tentativeEscapingMode
	} else {
		r.escapingMode = RCDATA
	}
	if emitsContentLiterally(elementName, inForeignContent) {
		r.lastTagOpened = elementName
		r.pendingUnescaped = &strings.Builder{}
	}
	r.output.WriteByte('<')
	r.output.WriteString(elementName)
	for i := 0; i+1 < len(attrs); i += 2 {
		name, value := attrs[i], attrs[i+1]
		name = canonicalAttributeName(name)
		if !isValidHTMLName(name) {
			r.error("Invalid attr name", name)
			if r.dropListener != nil {
				r.dropListener.droppedAttribute(elementName, name, value)
			}
			continue
		}
		r.output.WriteByte(' ')
		r.output.WriteString(name)
		r.output.WriteString(`="`)
		encodeHTMLAttribOnto(value, r.output)
		if strings.IndexByte(value, '`') != -1 {
			r.output.WriteByte(' ')
		}
		r.output.WriteByte('"')
	}
	if isVoidElement(elementName) {
		r.output.WriteString(" /")
	}
	r.output.WriteByte('>')
}

// CloseTag writes an end tag for the element.
func (r *StreamRenderer) CloseTag(uncanonElementName string) {
	if !r.open {
		panic("document not open")
	}
	elementName := canonicalElementName(safeName(uncanonElementName))
	if !isValidHTMLName(elementName) {
		r.error("Invalid element name", elementName)
		return
	}
	if r.foreignContentDepth != 0 && foreignContentRootElementNames[elementName] {
		r.foreignContentDepth--
	}
	r.decodeTextBeforeEscaping = false
	if r.pendingUnescaped != nil {
		if r.lastTagOpened != elementName {
			r.error("Tag content cannot appear inside CDATA element", elementName)
			return
		}
		cdataContent := stripBannedCodeunits(r.pendingUnescaped.String())
		r.pendingUnescaped = nil
		problemIndex := checkHTMLCdataCloseable(r.lastTagOpened, cdataContent)
		if problemIndex == -1 {
			if len(cdataContent) != 0 {
				r.output.WriteString(cdataContent)
			}
		} else {
			end := problemIndex + 10
			if end > len(cdataContent) {
				end = len(cdataContent)
			}
			r.error("Invalid CDATA text content", cdataContent[problemIndex:end])
			if r.dropListener != nil {
				r.dropListener.droppedText(elementName, cdataContent)
			}
		}
		if elementName == "plaintext" {
			return
		}
	}
	r.output.WriteString("</")
	r.output.WriteString(elementName)
	r.output.WriteString(">")
}

// Text writes a text node.
func (r *StreamRenderer) Text(text string) {
	if !r.open {
		panic("document not open")
	}
	if r.pendingUnescaped != nil {
		r.pendingUnescaped.WriteString(text)
	} else if r.escapingMode == RCDATA {
		if r.decodeTextBeforeEscaping {
			text = DecodeHTML(text, false)
		}
		EncodeRcdataOnto(text, r.output)
	} else {
		encodePcdataOnto(text, r.output)
	}
}

// checkHTMLCdataCloseable returns the offset of the first text in s that
// would keep a browser from reading the rest of the content of an element
// named localName as raw text, or -1 if there is none.
func checkHTMLCdataCloseable(localName, s string) int {
	innerStart := -1
	n := len(s)
	for i := 0; i < n; i++ {
		switch s[i] {
		case '<':
			if i+3 < n && s[i+1] == '!' {
				if s[i+2] == '-' && s[i+3] == '-' {
					if innerStart >= 0 {
						return i // Nesting
					}
					innerStart = i
				}
			} else { // Look for embedded <script or </script
				start := i + 1
				if start+1 < n && s[start] == '/' {
					start++
					for _, container := range containersRawTextToBrowsers {
						if isTagNameAt(s, start, container) {
							return i
						}
					}
				} else if innerStart < 0 {
					break
				}
				end := start + len(localName)
				if end <= n && regionMatchesIgnoreCase(s, start, localName, 0, end-start) &&
					(end == n || isTagEnd(s[end])) {
					return i
				}
			}
		case '>':
			if i >= 2 && s[i-2] == '-' && s[i-1] == '-' {
				if innerStart < 0 {
					return i - 2
				}
				if innerStart+6 > i {
					return innerStart
				}
				innerStart = -1
			}
		}
	}
	return innerStart
}

// isValidHTMLName reports whether name is a name HTML allows for an element
// or attribute.
func isValidHTMLName(name string) bool {
	n := len(name)
	if n == 0 {
		return false
	}
	if n > 128 {
		return false
	}
	isNamespaced := false
	for i := 0; i < n; i++ {
		ch := name[i]
		switch ch {
		case ':':
			if isNamespaced {
				return false
			}
			isNamespaced = true
			if i == 0 || i+1 == n {
				return false
			}
		case '-':
			if i == 0 || i+1 == n {
				return false
			}
		case '_':
			if i+1 == n {
				return false
			}
		default:
			if ch <= '9' {
				if i == 0 || ch < '0' {
					return false
				}
			} else if 'A' <= ch && ch <= 'z' {
				if 'Z' < ch && ch < 'a' {
					return false
				}
			} else {
				return false
			}
		}
	}
	return true
}

// emitsContentLiterally reports whether the content of an element named
// canonElementName, written where inForeignContent says, is emitted as it is
// instead of being escaped, so that a tag in that content would reach the
// browser as written.
//
// This is the one place that decides it.  The renderer asks under the name it
// emits, which safeName may have substituted, and the element and attribute
// policy based sanitizer policy, whose filter has to run exactly where
// nothing escapes a tag for it, asks the same question about the receiver it
// writes to.
func emitsContentLiterally(canonElementName string, inForeignContent bool) bool {
	if inForeignContent {
		return false
	}
	switch ModeForTag(canonElementName) {
	case CDATA, CDATASometimes, PlainText:
		return true
	default:
		return false
	}
}

// safeName canonicalizes the element name and possibly substitutes an
// alternative that has more consistent semantics.
func safeName(unsafeElementName string) string {
	elementName := canonicalElementName(unsafeElementName)
	switch elementName {
	case "xmp", "listing", "plaintext":
		return "pre"
	}
	return elementName
}

// containersRawTextToBrowsers holds the elements the sanitizer treats as
// ordinary containers but that browsers read as raw text: noscript with
// scripting on, and noframes and noembed always.
var containersRawTextToBrowsers = []string{"noscript", "noframes", "noembed"}

// isTagNameAt reports whether name sits at start in s as a tag name.
func isTagNameAt(s string, start int, name string) bool {
	end := start + len(name)
	return end <= len(s) && regionMatchesIgnoreCase(s, start, name, 0, len(name)) &&
		(end == len(s) || isTagEnd(s[end]))
}

// isTagEnd reports whether ch can end a tag name.
func isTagEnd(ch byte) bool {
	switch ch {
	case '\t', '\n', '\f', '\r', ' ', '/', '>':
		return true
	}
	return false
}

// foreignContentRootElementNames holds the elements that root foreign
// content, inside which a browser parses the content of every element as
// markup, so that nothing there is literal.
var foreignContentRootElementNames = newStringSet("svg", "math")
