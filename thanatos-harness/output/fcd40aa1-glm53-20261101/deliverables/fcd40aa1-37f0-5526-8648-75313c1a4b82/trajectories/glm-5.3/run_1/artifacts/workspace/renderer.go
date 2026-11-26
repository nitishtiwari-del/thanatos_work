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

import (
	"io"
	"strings"
)

// StreamRenderer, given a series of HTML tokens, writes valid, normalized HTML
// to the output.
//
// The output will have well-defined tag boundaries, but there may be orphaned
// or missing close and open tags.  The result of two renderers can always be
// concatenated to produce a larger snippet of HTML, but if the first was called
// with openTag("plaintext"), then any tags in the second will not be
// interpreted as tags in the concatenated version.
type StreamRenderer struct {
	output         io.Writer
	ioExHandler    func(error)
	badHTMLHandler func(string)
	// dropListener is told about dropped literal content; nil while nobody is
	// listening.
	dropListener     DropListener
	lastTagOpened    string
	pendingUnescaped *strings.Builder
	escapingMode     textEscapingMode
	open             bool
	// foreignContentDepth is the count of foreignContentRootElementNames opened
	// and not subsequently closed.
	foreignContentDepth int
	// decodeTextBeforeEscaping is true when the current element is one whose
	// content the HTML lexer treats as raw text, so its text arrives with
	// character references undecoded, but it is inside foreign content where
	// browsers parse that content as markup.
	//
	// Such text must be decoded before it is escaped, otherwise character
	// references would be encoded twice.
	decodeTextBeforeEscaping bool
}

// DroppedTextListener carries literal content discarded by the policy or
// renderer to the change reporter, which reports the loss to its listener.
type DroppedTextListener interface {
	// DroppedText reports the element whose content was dropped and the content
	// that was dropped.
	DroppedText(elementName, text string)
}

// DropListener carries the renderer's other drops to the change reporter as
// well: a start tag it did not write, and an attribute it left off one it did.
//
// Each also goes to the bad-HTML handler as a message, which is all there was
// before and which the policy factory's sanitize wires to nobody, so without
// this a listener heard nothing of them.
type DropListener interface {
	DroppedTextListener
	// DroppedTag reports a start tag the renderer did not write, because the
	// element's name is not one HTML allows or because it arrived inside literal
	// content that cannot hold a tag.  The matching end tag is refused for the
	// same reason when it comes, and is not reported: it is the same loss.
	DroppedTag(elementName string)
	// DroppedAttribute reports an attribute left off a start tag the renderer
	// wrote, because its name is not one HTML allows.
	DroppedAttribute(elementName, name, value string)
}

// NewStreamRenderer returns a renderer that writes to output.
//
// badHTMLHandler receives alerts when HTML cannot be rendered because there is
// no valid HTML tree that results from that series of calls.  For example, it
// is not possible to create an HTML style element whose textual content is
// "</style>".  What the renderer leaves out on such an alert also reaches an
// HtmlChangeListener when the renderer is behind a change reporter, as it is in
// the policy factory's sanitize.
func NewStreamRenderer(
	output io.Writer,
	ioExHandler func(error),
	badHTMLHandler func(string)) *StreamRenderer {
	if ioExHandler == nil {
		ioExHandler = doNothingIOHandler
	}
	if badHTMLHandler == nil {
		badHTMLHandler = doNothingBadHTMLHandler
	}
	return &StreamRenderer{
		output:         output,
		ioExHandler:    ioExHandler,
		badHTMLHandler: badHTMLHandler,
	}
}

// doNothingIOHandler is the handler that ignores an I/O error, as the original's
// Handler.DO_NOTHING.
func doNothingIOHandler(error) {}

// doNothingBadHTMLHandler is the handler that ignores bad HTML, as the
// original's Handler.DO_NOTHING.
func doNothingBadHTMLHandler(string) {}

// error reports that the series of calls make no sense.
func (r *StreamRenderer) error(message, identifier string) {
	if r.badHTMLHandler != nil {
		r.badHTMLHandler(message + " : " + identifier)
	}
}

// ReportDropsTo sends what the renderer drops to listener, or to nobody, until
// the next openDocument, which starts a document with nobody listening.
func (r *StreamRenderer) ReportDropsTo(listener DropListener) {
	r.dropListener = listener
}

// OpenDocument is called at the start of a run of HTML text.
func (r *StreamRenderer) OpenDocument() {
	if r.open {
		panic("document already open")
	}
	r.open = true
	// A listener is for one document; whoever wants this one's drops registers
	// after this, so an earlier document's cannot linger.
	r.dropListener = nil
}

// CloseDocument is called at the end of a run of HTML text.
func (r *StreamRenderer) CloseDocument() {
	if !r.open {
		panic("document not open")
	}
	if r.pendingUnescaped != nil {
		r.CloseTag(r.lastTagOpened)
	}
	r.open = false
	if flusher, ok := r.output.(interface{ Flush() error }); ok {
		if err := flusher.Flush(); err != nil {
			r.ioExHandler(err)
		}
	}
}

// IsDocumentOpen reports whether openDocument has been called and closeDocument
// has not subsequently been called.
func (r *StreamRenderer) IsDocumentOpen() bool { return r.open }

// OpenTag is called for each tag like <foo bar=baz> in the input.
func (r *StreamRenderer) OpenTag(elementName string, attrs *AttrList) {
	if err := r.writeOpenTag(elementName, attrs); err != nil {
		r.ioExHandler(err)
	}
}

func (r *StreamRenderer) writeOpenTag(unsafeElementName string, attrs *AttrList) error {
	if !r.open {
		panic("document not open")
	}
	elementName := safeName(unsafeElementName)
	if !isValidHTMLName(elementName) {
		r.error("Invalid element name", elementName)
		if r.dropListener != nil {
			r.dropListener.DroppedTag(elementName)
		}
		return nil
	}
	if r.pendingUnescaped != nil {
		r.error("Tag content cannot appear inside CDATA element", elementName)
		if r.dropListener != nil {
			r.dropListener.DroppedTag(elementName)
		}
		return nil
	}

	if setContains(foreignContentRootElementNames, elementName) {
		r.foreignContentDepth++
	}

	inForeignContent := r.foreignContentDepth != 0
	tentativeEscapingMode := modeForTag(elementName)
	// The lexer delivers the content of a raw-text element without decoding
	// character references, but browsers parse that content as markup inside
	// foreign content, so decode it there before re-encoding.
	r.decodeTextBeforeEscaping =
		inForeignContent && emitsContentLiterally(elementName, false)
	if !inForeignContent ||
		tentativeEscapingMode == pcdata ||
		tentativeEscapingMode == voidMode {
		r.escapingMode = tentativeEscapingMode
	} else {
		// Escape special characters but do not allow tags.
		r.escapingMode = rcdata
	}

	if emitsContentLiterally(elementName, inForeignContent) {
		r.lastTagOpened = elementName
		r.pendingUnescaped = &strings.Builder{}
	}

	if err := r.writeString("<" + elementName); err != nil {
		return err
	}

	for i := 0; i < attrs.Len(); i++ {
		name := attrs.Name(i)
		value := attrs.Value(i)
		name = canonicalAttributeName(name)
		if !isValidHTMLName(name) {
			r.error("Invalid attr name", name)
			if r.dropListener != nil {
				r.dropListener.DroppedAttribute(elementName, name, value)
			}
			continue
		}
		if err := r.writeString(" " + name + "=\""); err != nil {
			return err
		}
		var attrib strings.Builder
		if err := encodeHtmlAttribOnto(value, &attrib); err != nil {
			return err
		}
		if err := r.writeString(attrib.String()); err != nil {
			return err
		}
		if strings.ContainsRune(value, '`') {
			// Apparently, in quirks mode, IE8 does a poor job producing innerHTML
			// values.  Given
			//     <div attr="``foo=bar">
			// we encode &#96; but if JavaScript does:
			//    nodeA.innerHTML = nodeB.innerHTML;
			// and nodeB contains the DIV above, then IE8 will produce
			//     <div attr=``foo=bar>
			// as the value of nodeB.innerHTML and assign it to nodeA.
			// IE8's HTML parser treats `` as a blank attribute value and foo=bar
			// becomes a separate attribute.
			// Adding a space at the end of the attribute prevents this by forcing
			// IE8 to put double quotes around the attribute when computing
			// nodeB.innerHTML.
			if err := r.writeString(" "); err != nil {
				return err
			}
		}
		if err := r.writeString("\""); err != nil {
			return err
		}
	}

	// Limit our output to the intersection of valid XML and valid HTML5 when
	// the output contains no special HTML5 elements like <title>, <script>, or
	// <textarea>.
	if isVoidElement(elementName) {
		if err := r.writeString(" /"); err != nil {
			return err
		}
	}

	return r.writeString(">")
}

// CloseTag is called for each tag like </foo> in the input.
func (r *StreamRenderer) CloseTag(elementName string) {
	if err := r.writeCloseTag(safeName(elementName)); err != nil {
		r.ioExHandler(err)
	}
}

func (r *StreamRenderer) writeCloseTag(uncanonElementName string) error {
	if !r.open {
		panic("document not open")
	}
	elementName := canonicalElementName(uncanonElementName)
	if !isValidHTMLName(elementName) {
		r.error("Invalid element name", elementName)
		return nil
	}

	if r.foreignContentDepth != 0 &&
		setContains(foreignContentRootElementNames, elementName) {
		r.foreignContentDepth--
	}
	r.decodeTextBeforeEscaping = false

	if r.pendingUnescaped != nil {
		if r.lastTagOpened != elementName {
			r.error("Tag content cannot appear inside CDATA element", elementName)
			return nil
		}
		cdataContent := r.pendingUnescaped
		r.pendingUnescaped = nil
		stripped := stripBannedCodeunitsString(cdataContent.String())
		problemIndex := checkHTMLCdataCloseable(r.lastTagOpened, []rune(stripped))
		if problemIndex == -1 {
			if len(stripped) != 0 {
				if err := r.writeString(stripped); err != nil {
					return err
				}
			}
		} else {
			runes := []rune(stripped)
			end := problemIndex + 10
			if end > len(runes) {
				end = len(runes)
			}
			r.error("Invalid CDATA text content", string(runes[problemIndex:end]))
			if r.dropListener != nil {
				r.dropListener.DroppedText(elementName, stripped)
			}
			// Still output the close tag.
		}
		if elementName == "plaintext" {
			return nil
		}
	}
	return r.writeString("</" + elementName + ">")
}

// Text is called for each run of text in the input.
func (r *StreamRenderer) Text(text string) {
	if err := r.writeText(text); err != nil {
		r.ioExHandler(err)
	}
}

func (r *StreamRenderer) writeText(text string) error {
	if !r.open {
		panic("document not open")
	}
	if r.pendingUnescaped != nil {
		r.pendingUnescaped.WriteString(text)
		return nil
	}
	var b strings.Builder
	if r.escapingMode == rcdata {
		if r.decodeTextBeforeEscaping {
			text = decodeHtml(text, false)
		}
		if err := encodeRcdataOnto(text, &b); err != nil {
			return err
		}
	} else {
		if err := encodePcdataOnto(text, &b); err != nil {
			return err
		}
	}
	return r.writeString(b.String())
}

// writeString writes s to the renderer's output.
func (r *StreamRenderer) writeString(s string) error {
	_, err := r.output.Write([]byte(s))
	return err
}

// checkHTMLCdataCloseable returns the index of the first content that cannot be
// written literally inside the element, or -1.
//
// See
// https://www.w3.org/TR/html5/scripting-1.html#restrictions-for-contents-of-script-elements
// 4.12.1.3.  Restrictions for contents of script elements:
//
//	script = outer *( comment-open inner comment-close outer )
//	outer = < any string that doesn’t contain a substring that matches
//	          not-in-outer >
//	not-in-outer = comment-open
//	inner = < any string that doesn’t contain a substring that matches
//	          not-in-inner >
//	not-in-inner = comment-close / script-open
//	comment-open = "<!--"
//	comment-close = "-->"
//	script-open = "<" s c r i p t tag-end
//
// The above restrictions are applied to all CDATA (modulo the local name).
func checkHTMLCdataCloseable(localName string, sb []rune) int {
	innerStart := -1
	n := len(sb)
	for i := 0; i < n; i++ {
		ch := sb[i]
		switch ch {
		case '<':
			if i+3 < n && sb[i+1] == '!' {
				if sb[i+2] == '-' && sb[i+3] == '-' {
					if innerStart >= 0 {
						return i // Nesting
					}
					innerStart = i
				}
			} else { // Look for embedded <script or </script
				start := i + 1
				if start+1 < n && sb[start] == '/' {
					start++
					// The end tag of an element that a browser reads as raw text
					// while the sanitizer treats it as a container would end that
					// element for the browser, wherever this content sits, and
					// hand it whatever follows as markup (CVE-2025-66021).  The
					// policy strips such tags; this catches what reaches the
					// renderer by any other route.
					for _, container := range containersRawTextToBrowsers {
						if isTagNameAt(sb, start, container) {
							return i
						}
					}
				} else if innerStart < 0 {
					break
				}
				// We don't need to do any suffix checks to preserve concatenation
				// safety since we buffer pending unescaped above.
				end := start + len(localName)
				if end <= n &&
					regionMatchesIgnoreCase(string(sb), start, localName, 0, len(localName)) &&
					(end == n || isTagEnd(sb[end])) {
					return i
				}
			}
		case '>':
			if i >= 2 && sb[i-2] == '-' && sb[i-1] == '-' {
				if innerStart < 0 {
					return i - 2
				}
				// Merged start and end like <!--->
				if innerStart+6 > i {
					return innerStart
				}
				innerStart = -1
			}
		}
	}
	return innerStart
}

// containersRawTextToBrowsers holds the elements the sanitizer treats as
// ordinary containers but that browsers read as raw text: noscript with
// scripting on, and noframes and noembed always.
var containersRawTextToBrowsers = []string{
	"noscript", "noframes", "noembed",
}

// foreignContentRootElementNames holds the elements that root foreign content,
// inside which a browser parses the content of every element as markup, so
// that nothing there is literal.
var foreignContentRootElementNames = stringSet("svg", "math")

// isTagNameAt reports whether name sits at start in sb as a tag name.
func isTagNameAt(sb []rune, start int, name string) bool {
	end := start + len(name)
	return end <= len(sb) &&
		regionMatchesIgnoreCase(string(sb), start, name, 0, len(name)) &&
		(end == len(sb) || isTagEnd(sb[end]))
}

// tagEnds is the bitmap of characters that can end a tag name.
var tagEnds = 1<<'\t' | 1<<'\n' | 1<<'\f' | 1<<'\r' | 1<<' ' | 1<<'/' | 1<<'>'

// isTagEnd reports whether the character can end a tag name.
func isTagEnd(ch rune) bool {
	return ch < 63 && 0 != tagEnds&(1<<uint(ch))
}

// isValidHTMLName reports whether the name is a valid HTML element or attribute
// name.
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
// emits, which safeName may have substituted, and the element-and-attribute
// policy, whose filter has to run exactly where nothing escapes a tag for it,
// asks the same question about the receiver it writes to.
func emitsContentLiterally(canonElementName string, inForeignContent bool) bool {
	if inForeignContent {
		return false
	}
	switch modeForTag(canonElementName) {
	case cdata, cdataSometimes, plainText:
		return true
	default:
		return false
	}
}

// safeName canonicalizes the element name and possibly substitutes an
// alternative that has more consistent semantics.
func safeName(unsafeElementName string) string {
	elementName := canonicalElementName(unsafeElementName)

	// Substitute a reliably non-raw-text element for raw-text and plain-text
	// elements.
	switch elementName {
	case "xmp", "listing", "plaintext":
		return "pre"
	}
	return elementName
}
