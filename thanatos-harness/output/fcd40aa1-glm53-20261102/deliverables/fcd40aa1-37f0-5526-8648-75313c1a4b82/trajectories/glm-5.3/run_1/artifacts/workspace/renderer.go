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

import "strings"

// htmlStreamEventReceiver receives a series of events on the input HTML.
type htmlStreamEventReceiver interface {
	// openDocument is called at the start of a run of events.
	openDocument()
	// openTag is called for each element start tag.
	openTag(elementName string, attrs []string)
	// closeTag is called for each element end tag.
	closeTag(elementName string)
	// text is called for each text chunk.
	text(text string)
	// closeDocument is called once the last event of a run has been seen.
	closeDocument()
}

// htmlStreamEventReceiverWrapper is an htmlStreamEventReceiver that wraps an
// underlying receiver, so that a policy can look past decorators to what
// actually writes the output.
type htmlStreamEventReceiverWrapper interface {
	htmlStreamEventReceiver
	// underlying returns the receiver this one forwards events to.
	underlying() htmlStreamEventReceiver
}

// droppedTextListener carries literal content discarded by the policy or
// renderer to the change reporter, which reports the loss to its listener.
type droppedTextListener interface {
	// droppedText is called with the element whose content was dropped and the
	// content that was dropped.
	droppedText(elementName, text string)
}

// dropListener carries the renderer's other drops to the change reporter as
// well: a start tag it did not write, and an attribute it left off one it
// did.  Each also goes to the bad-HTML handler as a message, which is all
// there was before.
type dropListener interface {
	droppedTextListener
	// droppedTag is called with the name of a start tag the renderer did not
	// write, because the element's name is not one HTML allows or because it
	// arrived inside literal content that cannot hold a tag.  The matching
	// end tag is refused for the same reason when it comes, and is not
	// reported: it is the same loss.
	droppedTag(elementName string)
	// droppedAttribute is called with the name of an attribute left off a
	// start tag the renderer wrote, because its name is not one HTML allows.
	droppedAttribute(elementName, name, value string)
}

// htmlStreamRenderer writes valid, normalized HTML to an output buffer from a
// series of HTML tokens.  The output will have well-defined tag boundaries,
// but there may be orphaned or missing close and open tags.  The result of two
// renderers can always be concatenated to produce a larger snippet of HTML,
// but if the first was called with writeOpenTag("plaintext", ...), then any
// tags in the second will not be interpreted as tags in the concatenated
// version.
type htmlStreamRenderer struct {
	output         *strings.Builder
	badHTMLHandler func(message string)
	// dropListener is told about dropped literal content; nil while nobody is
	// listening.
	dropListener     dropListener
	lastTagOpened    string
	pendingUnescaped []byte
	havePending      bool
	escapingMode     htmlTextEscapingMode
	open             bool
	// foreignContentDepth is the count of foreign content root elements opened
	// and not subsequently closed.
	foreignContentDepth int
	// decodeTextBeforeEscaping is true when the current element is one whose
	// content the HTML lexer treats as raw text, so its text arrives with
	// character references undecoded, but it is inside foreign content where
	// browsers parse that content as markup.  Such text must be decoded before
	// it is escaped, otherwise character references would be encoded twice.
	decodeTextBeforeEscaping bool
}

// newHtmlStreamRenderer returns a renderer that appends to output and reports
// unrenderable HTML to badHTMLHandler, which may be nil.
func newHtmlStreamRenderer(output *strings.Builder, badHTMLHandler func(string)) *htmlStreamRenderer {
	return &htmlStreamRenderer{output: output, badHTMLHandler: badHTMLHandler}
}

// error is called when the series of calls makes no sense.
func (r *htmlStreamRenderer) error(message, identifier string) {
	if r.badHTMLHandler != nil { // Avoid string concat.
		r.badHTMLHandler(message + " : " + identifier)
	}
}

// reportDropsTo sends what the renderer drops to listener, or to nobody, until
// the next openDocument, which starts a document with nobody listening.
func (r *htmlStreamRenderer) reportDropsTo(listener dropListener) {
	r.dropListener = listener
}

func (r *htmlStreamRenderer) openDocument() {
	if r.open {
		panic("Document is already open")
	}
	r.open = true
	// A listener is for one document; whoever wants this one's drops
	// registers after this, so an earlier document's cannot linger.
	r.dropListener = nil
}

func (r *htmlStreamRenderer) closeDocument() {
	if !r.open {
		panic("Document is not open")
	}
	if r.havePending {
		r.writeCloseTag(safeName(r.lastTagOpened))
	}
	r.open = false
}

// isDocumentOpen reports whether openDocument has been called and
// closeDocument has not subsequently been called.
func (r *htmlStreamRenderer) isDocumentOpen() bool {
	return r.open
}

func (r *htmlStreamRenderer) openTag(elementName string, attrs []string) {
	r.writeOpenTag(elementName, attrs)
}

func (r *htmlStreamRenderer) writeOpenTag(unsafeElementName string, attrs []string) {
	if !r.open {
		panic("Document is not open")
	}
	elementName := safeName(unsafeElementName)
	if !isValidHtmlName(elementName) {
		r.error("Invalid element name", elementName)
		if r.dropListener != nil {
			r.dropListener.droppedTag(elementName)
		}
		return
	}
	if r.havePending {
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
	tentativeEscapingMode := getModeForTag(elementName)
	// The lexer delivers the content of a raw-text element without decoding
	// character references, but browsers parse that content as markup inside
	// foreign content, so decode it there before re-encoding.
	r.decodeTextBeforeEscaping = inForeignContent && emitsContentLiterally(elementName, false)
	if !inForeignContent ||
		tentativeEscapingMode == pcdataMode ||
		tentativeEscapingMode == voidMode {
		r.escapingMode = tentativeEscapingMode
	} else {
		// Escape special characters but do not allow tags.
		r.escapingMode = rcdataMode
	}

	if emitsContentLiterally(elementName, inForeignContent) {
		r.lastTagOpened = elementName
		r.pendingUnescaped = nil
		r.havePending = true
	}

	r.output.WriteByte('<')
	r.output.WriteString(elementName)

	for i := 0; i+1 < len(attrs); i += 2 {
		name := attrs[i]
		value := attrs[i+1]
		name = canonicalAttributeName(name)
		if !isValidHtmlName(name) {
			r.error("Invalid attr name", name)
			if r.dropListener != nil {
				r.dropListener.droppedAttribute(elementName, name, value)
			}
			continue
		}
		r.output.WriteByte(' ')
		r.output.WriteString(name)
		r.output.WriteByte('=')
		r.output.WriteByte('"')
		encodeHtmlAttribOnto(value, r.output)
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
			r.output.WriteByte(' ')
		}
		r.output.WriteByte('"')
	}

	// Limit our output to the intersection of valid XML and valid HTML5 when
	// the output contains no special HTML5 elements like <title>, <script>, or
	// <textarea>.
	if isVoidElement(elementName) {
		r.output.WriteString(" /")
	}

	r.output.WriteByte('>')
}

func (r *htmlStreamRenderer) closeTag(elementName string) {
	r.writeCloseTag(safeName(elementName))
}

func (r *htmlStreamRenderer) writeCloseTag(uncanonElementName string) {
	if !r.open {
		panic("Document is not open")
	}
	elementName := canonicalElementName(uncanonElementName)
	if !isValidHtmlName(elementName) {
		r.error("Invalid element name", elementName)
		return
	}

	if r.foreignContentDepth != 0 && foreignContentRootElementNames[elementName] {
		r.foreignContentDepth--
	}
	r.decodeTextBeforeEscaping = false

	if r.havePending {
		if elementName != r.lastTagOpened {
			r.error("Tag content cannot appear inside CDATA element", elementName)
			return
		}
		cdataContent := r.pendingUnescaped
		r.pendingUnescaped = nil
		r.havePending = false
		cdataContent = stripBannedCodeunitsFrom(cdataContent, 0)
		problemIndex := checkHtmlCdataCloseable(r.lastTagOpened, cdataContent)
		if problemIndex == -1 {
			if len(cdataContent) != 0 {
				r.output.Write(cdataContent)
			}
		} else {
			r.error(
				"Invalid CDATA text content",
				string(subSequenceOfRunes(cdataContent, problemIndex, 10)))
			if r.dropListener != nil {
				r.dropListener.droppedText(elementName, string(cdataContent))
			}
			// Still output the close tag.
		}
		if elementName == "plaintext" {
			return
		}
	}
	r.output.WriteString("</")
	r.output.WriteString(elementName)
	r.output.WriteByte('>')
}

func (r *htmlStreamRenderer) text(text string) {
	r.writeText(text)
}

func (r *htmlStreamRenderer) writeText(text string) {
	if !r.open {
		panic("Document is not open")
	}
	if r.havePending {
		r.pendingUnescaped = append(r.pendingUnescaped, text...)
	} else {
		if r.escapingMode == rcdataMode {
			if r.decodeTextBeforeEscaping {
				text = decodeHtml(text, false)
			}
			EncodeRcdataOnto(text, r.output)
		} else {
			encodePcdataOnto(text, r.output)
		}
	}
}

func checkHtmlCdataCloseable(localName string, sb []byte) int {
	// www.w3.org/TR/html51/semantics-scripting.html#restrictions-for-contents-of-script-elements
	// www.w3.org/TR/html5/scripting-1.html#restrictions-for-contents-of-script-elements
	// 4.12.1.3. Restrictions for contents of script elements
	// The textContent of a script element must match the script production
	// in the following ABNF, the character set for which is Unicode. [ABNF]
	//
	// script = outer *( comment-open inner comment-close outer )
	//
	// outer = < any string that doesn’t contain a substring that matches
	//           not-in-outer >
	// not-in-outer = comment-open
	// inner = < any string that doesn’t contain a substring that matches
	//           not-in-inner >
	// not-in-inner = comment-close / script-open
	//
	// comment-open = "<!--"
	// comment-close = "-->"
	// script-open = "<" s c r i p t tag-end

	// We apply the above restrictions to all CDATA (modulo local name).
	innerStart := -1
	n := len(sb)
	for i := 0; i < n; i++ {
		ch := sb[i]
		switch ch {
		case '<':
			if i+3 < n && sb[i+1] == '!' {
				if sb[i+2] == '-' && sb[i+3] == '-' {
					if innerStart >= 0 { // Nesting
						return i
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
					regionMatchesIgnoreCaseBytes(sb, start, localName) &&
					(end == n || isTagEndByte(sb[end])) {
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

// isValidHtmlName reports whether name is a valid element or attribute name
// that can be emitted in sanitized output.
func isValidHtmlName(name string) bool {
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

// emitsContentLiterally is true if the content of an element named
// canonElementName, written where inForeignContent says, is emitted as it is
// instead of being escaped, so that a tag in that content would reach the
// browser as written.
//
// This is the one place that decides it.  The renderer asks under the name it
// emits, which safeName may have substituted, and the sanitizer policy, whose
// filter has to run exactly where nothing escapes a tag for it, asks the same
// question about the receiver it writes to.
func emitsContentLiterally(canonElementName string, inForeignContent bool) bool {
	if inForeignContent {
		return false
	}
	switch getModeForTag(canonElementName) {
	case cdataMode, cdataSometimesMode, plainTextMode:
		return true
	default:
		return false
	}
}

// safeName canonicalizes the element name and possibly substitutes an
// alternative that has more consistent semantics.
func safeName(unsafeElementName string) string {
	elementName := canonicalElementName(unsafeElementName)

	// Substitute a reliably non-raw-text element for raw-text and
	// plain-text elements.
	switch elementName {
	case "xmp":
		return "pre"
	case "listing":
		return "pre"
	case "plaintext":
		return "pre"
	}
	return elementName
}

// subSequenceOfRunes returns up to count code points of b starting at byte
// offset start.
func subSequenceOfRunes(b []byte, start, count int) []byte {
	end := start
	for i := 0; i < count && end < len(b); i++ {
		_, w := decodeRuneBytes(b, end)
		end += w
	}
	return b[start:min(end, len(b))]
}

var tagEnds = uint64(0) |
	(1 << '\t') |
	(1 << '\n') |
	(1 << '\f') |
	(1 << '\r') |
	(1 << ' ') |
	(1 << '/') |
	(1 << '>')

// containersRawTextToBrowsers are the elements the sanitizer treats as
// ordinary containers but that browsers read as raw text: noscript with
// scripting on, and noframes and noembed always.
var containersRawTextToBrowsers = []string{
	"noscript", "noframes", "noembed",
}

// foreignContentRootElementNames are the elements that root foreign content,
// inside which a browser parses the content of every element as markup, so
// that nothing there is literal.
var foreignContentRootElementNames = map[string]bool{"svg": true, "math": true}

// isTagNameAt reports whether name sits at start in sb as a tag name.
func isTagNameAt(sb []byte, start int, name string) bool {
	end := start + len(name)
	return end <= len(sb) &&
		regionMatchesIgnoreCaseBytes(sb, start, name) &&
		(end == len(sb) || isTagEndByte(sb[end]))
}

func isTagEndByte(ch byte) bool {
	return ch < 63 && tagEnds&(1<<ch) != 0
}

// regionMatchesIgnoreCaseBytes reports whether the bytes at aoffset in a
// equal name, ignoring the case of ASCII letters.
func regionMatchesIgnoreCaseBytes(a []byte, aoffset int, name string) bool {
	n := len(name)
	if aoffset+n > len(a) {
		return false
	}
	for i := 0; i < n; i++ {
		c := a[aoffset+i]
		d := name[i]
		if c != d {
			if c <= 'z' && c >= 'A' {
				if c <= 'Z' {
					c |= 0x20
				}
				if d <= 'Z' && d >= 'A' {
					d |= 0x20
				}
				if c == d {
					continue
				}
			}
			return false
		}
	}
	return true
}
