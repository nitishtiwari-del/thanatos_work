package sanitizer

import (
	"io"
	"strings"
)

// Given a series of HTML events, streamRenderer writes valid, normalized HTML
// to the output.  The output will have well-defined tag boundaries, but there
// may be orphaned or missing close and open tags.
//
// The result of two renderers can always be concatenated to produce a larger
// snippet of HTML, but if the first was called with openTag("plaintext", ...),
// then any tags in the second will not be interpreted as tags in the
// concatenated version.
//
// A streamRenderer is not safe for concurrent use.
type streamRenderer struct {
	out *htmlWriter
	// badHTML receives alerts when HTML cannot be rendered because there is no
	// valid HTML tree that results from that series of calls.  E.g. it is not
	// possible to create an HTML <style> element whose textual content is
	// "</style>".  What the renderer leaves out on such an alert also reaches
	// a ChangeListener when the renderer is behind a changeReporter, as it is
	// in PolicyFactory.sanitize.
	badHTML func(string)
	// dropListener is told about dropped literal content; nil while nobody is
	// listening.
	dropListener             dropListener
	lastTagOpened            string
	pendingUnescaped         *strings.Builder
	escapingMode             textEscapingMode
	open                     bool
	foreignContentDepth      int
	decodeTextBeforeEscaping bool
}

// droppedTextListener carries literal content discarded by the policy or
// renderer to the change reporter, which reports the loss to its listener.
type droppedTextListener interface {
	// droppedText is called with the element whose content was dropped and
	// the content that was dropped.
	droppedText(elementName, text string)
}

// dropListener carries the renderer's other drops to the change reporter as
// well: a start tag it did not write, and an attribute it left off one it
// did.  Each also goes to the bad-HTML handler as a message, which is all
// there was before, and which PolicyFactory.sanitize wires to nobody, so
// without this a listener heard nothing of them.
type dropListener interface {
	droppedTextListener
	// droppedTag is called for a start tag the renderer did not write, because
	// the element's name is not one HTML allows or because it arrived inside
	// literal content that cannot hold a tag.  The matching end tag is refused
	// for the same reason when it comes, and is not reported: it is the same
	// loss.
	droppedTag(elementName string)
	// droppedAttribute is called for an attribute left off a start tag the
	// renderer wrote, because its name is not one HTML allows.
	droppedAttribute(elementName, name, value string)
}

// newStreamRenderer returns a renderer that streams HTML to out, reporting
// any error from writing to out to onError, or ignoring it if onError is nil.
//
// badHTMLHandler receives alerts when HTML cannot be rendered because there
// is no valid HTML tree that results from that series of calls.
func newStreamRenderer(out io.Writer, onError func(error), badHTMLHandler func(string)) *streamRenderer {
	return &streamRenderer{
		out:     &htmlWriter{out: out, onError: onError},
		badHTML: badHTMLHandler,
	}
}

// newBufferRenderer returns a renderer that appends to a strings.Builder,
// which cannot fail to write, and reports unrepresentable HTML to badHTML.
func newBufferRenderer(buf *strings.Builder, badHTML func(string)) *streamRenderer {
	return newStreamRenderer(buf, propagateWriteError, badHTML)
}

// propagateWriteError reports a write error from a buffer that cannot produce
// one, which means the buffer is being used outside its contract.
func propagateWriteError(err error) {
	panic(err)
}

// error reports that the series of calls makes no sense.
func (r *streamRenderer) error(message, identifier string) {
	if r.badHTML != nil { // Avoid string append.
		r.badHTML(message + " : " + identifier)
	}
}

// reportDropsTo sends what the renderer drops to listener, or to nobody, until
// the next openDocument, which starts a document with nobody listening.
func (r *streamRenderer) reportDropsTo(listener dropListener) {
	r.dropListener = listener
}

func (r *streamRenderer) openDocument() {
	if r.open {
		panic("Document already open")
	}
	r.open = true
	// A listener is for one document; whoever wants this one's drops
	// registers after this, so an earlier document's cannot linger.
	r.dropListener = nil
}

func (r *streamRenderer) closeDocument() {
	if !r.open {
		panic("Document not open")
	}
	if r.pendingUnescaped != nil {
		r.closeTag(r.lastTagOpened)
	}
	r.open = false
}

// isDocumentOpen reports whether openDocument has been called and
// closeDocument has not subsequently been called.
func (r *streamRenderer) isDocumentOpen() bool {
	return r.open
}

func (r *streamRenderer) openTag(elementName string, attrs []string) {
	r.writeOpenTag(elementName, attrs)
}

func (r *streamRenderer) writeOpenTag(unsafeElementName string, attrs []string) {
	if !r.open {
		panic("Document not open")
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
	tentativeEscapingMode := modeForTag(elementName)
	// The lexer delivers the content of a raw-text element without decoding
	// character references, but browsers parse that content as markup inside
	// foreign content, so decode it there before re-encoding.
	r.decodeTextBeforeEscaping = inForeignContent && emitsContentLiterally(elementName, false)
	if !inForeignContent || tentativeEscapingMode == pcdata ||
		tentativeEscapingMode == voidElements {
		r.escapingMode = tentativeEscapingMode
	} else {
		// Escape special characters but do not allow tags.
		r.escapingMode = rcdata
	}

	if emitsContentLiterally(elementName, inForeignContent) {
		r.lastTagOpened = elementName
		r.pendingUnescaped = &strings.Builder{}
	}

	r.out.writeString("<")
	r.out.writeString(elementName)

	for i := 0; i+1 < len(attrs); i += 2 {
		name := canonicalAttributeName(attrs[i])
		value := attrs[i+1]
		if !isValidHTMLName(name) {
			r.error("Invalid attr name", name)
			if r.dropListener != nil {
				r.dropListener.droppedAttribute(elementName, name, value)
			}
			continue
		}
		r.out.writeString(" ")
		r.out.writeString(name)
		r.out.writeString("=\"")
		encodeHTMLAttribOnto(value, r.out)
		if strings.IndexByte(value, '`') >= 0 {
			// Apparently, in quirks mode, IE8 does a poor job producing
			// innerHTML values.  Given
			//     <div attr="``foo=bar">
			// we encode &#96; but if JavaScript does:
			//    nodeA.innerHTML = nodeB.innerHTML;
			// and nodeB contains the DIV above, then IE8 will produce
			//     <div attr=``foo=bar>
			// as the value of nodeB.innerHTML and assign it to nodeA.
			// IE8's HTML parser treats `` as a blank attribute value and
			// foo=bar becomes a separate attribute.
			// Adding a space at the end of the attribute prevents this by
			// forcing IE8 to put double quotes around the attribute when
			// computing nodeB.innerHTML.
			r.out.writeString(" ")
		}
		r.out.writeString("\"")
	}

	// Limit our output to the intersection of valid XML and valid HTML5 when
	// the output contains no special HTML5 elements like <title>, <script>,
	// or <textarea>.
	if isVoidElement(elementName) {
		r.out.writeString(" /")
	}

	r.out.writeString(">")
}

func (r *streamRenderer) closeTag(elementName string) {
	r.writeCloseTag(safeName(elementName))
}

func (r *streamRenderer) writeCloseTag(uncanonElementName string) {
	if !r.open {
		panic("Document not open")
	}
	elementName := canonicalElementName(uncanonElementName)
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
		cdataContent := stripBannedCodeUnits(r.pendingUnescaped.String())
		r.pendingUnescaped = nil
		problemIndex := checkHTMLCdataCloseable(r.lastTagOpened, cdataContent)
		if problemIndex == -1 {
			if len(cdataContent) != 0 {
				r.out.writeString(cdataContent)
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
			// Still output the close tag.
		}
		if elementName == "plaintext" {
			return
		}
	}
	r.out.writeString("</")
	r.out.writeString(elementName)
	r.out.writeString(">")
}

func (r *streamRenderer) text(text string) {
	if !r.open {
		panic("Document not open")
	}
	if r.pendingUnescaped != nil {
		r.pendingUnescaped.WriteString(text)
	} else if r.escapingMode == rcdata {
		if r.decodeTextBeforeEscaping {
			text = decodeHTML(text, false)
		}
		encodeRCDATAOnto(text, r.out)
	} else {
		encodePCDATAOnto(text, r.out)
	}
}

// checkHTMLCdataCloseable returns the byte offset at which the content of a
// literal-content element would let a browser break out of it, or -1 if the
// whole content is safe.
//
// See www.w3.org/TR/html51/semantics-scripting.html#restrictions-for-contents-of-script-elements,
// section 4.12.1.3, "Restrictions for contents of script elements".  The
// textContent of a script element must match the script production in the
// following ABNF, the character set for which is Unicode:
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
// We apply the above restrictions to all CDATA (modulo local name).
func checkHTMLCdataCloseable(localName, sb string) int {
	innerStart := -1
	for i, n := 0, len(sb); i < n; i++ {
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
					// The end tag of an element that a browser reads as raw
					// text while the sanitizer treats it as a container would
					// end that element for the browser, wherever this content
					// sits, and hand it whatever follows as markup
					// (CVE-2025-66021).  The policy strips such tags; this
					// catches what reaches the renderer by any other route.
					for _, container := range containersRawTextToBrowsers {
						if isTagNameAt(sb, start, container) {
							return i
						}
					}
				} else if innerStart < 0 {
					break
				}
				// We don't need to do any suffix checks to preserve
				// concatenation safety since we buffer pending unescaped
				// above.
				end := start + len(localName)
				if end <= n &&
					regionMatchesIgnoreCase(sb, start, localName, 0, end-start) &&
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

// containersRawTextToBrowsers are elements the sanitizer treats as ordinary
// containers but that browsers read as raw text: noscript with scripting on,
// and noframes and noembed always.
var containersRawTextToBrowsers = []string{"noscript", "noframes", "noembed"}

// isTagNameAt reports whether name sits at start in sb as a tag name.
func isTagNameAt(sb string, start int, name string) bool {
	end := start + len(name)
	return end <= len(sb) &&
		regionMatchesIgnoreCase(sb, start, name, 0, len(name)) &&
		(end == len(sb) || isTagEnd(sb[end]))
}

// isTagEnd reports whether ch ends a tag name: whitespace, '/' or '>'.
func isTagEnd(ch byte) bool {
	return ch < 63 && 0 != tagEnds&(1<<uint(ch))
}

var tagEnds = 0 |
	1<<'\t' |
	1<<'\n' |
	1<<'\f' |
	1<<'\r' |
	1<<' ' |
	1<<'/' |
	1<<'>'

// isValidHTMLName reports whether name is a valid element or attribute name,
// in the intersection of what HTML and XML allow.  Only visible for testing.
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
// emits, which safeName may have substituted, and the sanitizer policy,
// whose filter has to run exactly where nothing escapes a tag for it, asks
// the same question about the receiver it writes to.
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
	case "xmp":
		return "pre"
	case "listing":
		return "pre"
	case "plaintext":
		return "pre"
	}
	return elementName
}

// foreignContentRootElementNames are the elements that root foreign content,
// inside which a browser parses the content of every element as markup, so
// that nothing there is literal.
var foreignContentRootElementNames = map[string]bool{"svg": true, "math": true}
