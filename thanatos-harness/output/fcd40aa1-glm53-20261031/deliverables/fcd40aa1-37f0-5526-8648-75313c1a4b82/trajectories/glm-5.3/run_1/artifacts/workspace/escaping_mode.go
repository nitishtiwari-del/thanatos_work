package sanitizer

// The kinds of text an element's content is, from section 8.1.2.6 of the
// HTML spec.
//
// The text in CDATA and RCDATA elements must not contain any occurrences of
// the string "</" (U+003C LESS-THAN SIGN, U+002F SOLIDUS) followed by
// characters that case-insensitively match the tag name of the element
// followed by one of U+0009 CHARACTER TABULATION, U+000A LINE FEED (LF),
// U+000C FORM FEED (FF), U+0020 SPACE, U+003E GREATER-THAN SIGN (>) or
// U+002F SOLIDUS (/), unless that string is part of an escaping text span.
//
// See also
// http://www.whatwg.org/specs/web-apps/current-work/#cdata-rcdata-restrictions
// for the elements which fall in each category.

// textEscapingMode says how the characters of an element's content reach a
// browser.
type textEscapingMode int

const (
	// pcdata is normally escaped character data that breaks around comments
	// and tags.
	pcdata textEscapingMode = iota
	// cdata is a span of text where HTML special characters are interpreted
	// literally, as in a script element.
	cdata
	// cdataSometimes is like cdata but only for certain browsers.
	cdataSometimes
	// rcdata is a span of text and character entity references where HTML
	// special characters are interpreted literally, as in a title element.
	rcdata
	// plainText is a span of text where HTML special characters are
	// interpreted literally, and where there is no end tag.  A plainText run
	// continues until the end of the file.
	plainText
	// voidElements cannot contain data.
	voidElements
)

var escapingModes = map[string]textEscapingMode{
	"iframe": cdata,
	// HTML5 does not treat listing as CDATA and treats xmp as deprecated,
	// but HTML2 does at
	// http://www.w3.org/MarkUp/1995-archive/NonStandard.html
	// Listing is not supported by browsers.
	"listing": cdataSometimes,
	"xmp":     cdata,

	// Technically, noembed, noscript and noframes are cdataSometimes but we
	// can only be hurt by allowing tag content that looks like text so we
	// treat them as regular.
	// The IE-only comment element is not here either: no current browser
	// reads its content as raw text, so treating it so let markup inside it
	// reach the browser unvetted and unescaped.  It is an unknown element,
	// whose content is parsed and escaped like any other.

	// Runs till end of file.
	"plaintext": plainText,

	"script": cdata,
	"style":  cdata,

	// Textarea and Title are RCDATA, not CDATA, so decode entity references.
	"textarea": rcdata,
	"title":    rcdata,

	// Nodes that can't contain content.
	// http://www.w3.org/TR/html-markup/syntax.html#void-elements
	"area":    voidElements,
	"base":    voidElements,
	"br":      voidElements,
	"col":     voidElements,
	"command": voidElements,
	"embed":   voidElements,
	"hr":      voidElements,
	"img":     voidElements,
	"input":   voidElements,
	"keygen":  voidElements,
	"link":    voidElements,
	"meta":    voidElements,
	"param":   voidElements,
	"source":  voidElements,
	"track":   voidElements,
	"wbr":     voidElements,

	// EMPTY per http://www.w3.org/TR/REC-html32#basefont
	"basefont": voidElements,
	"isindex":  voidElements,
}

// modeForTag returns the mode used for content following a start tag with the
// given canonical name.
func modeForTag(canonTagName string) textEscapingMode {
	mode, ok := escapingModes[canonTagName]
	if !ok {
		return pcdata
	}
	return mode
}

// isTagFollowedByLiteralContent reports whether content immediately following
// the start tag must be treated as special CDATA, so that <'s are not treated
// as starting tags, comments or directives.
func isTagFollowedByLiteralContent(canonTagName string) bool {
	mode := modeForTag(canonTagName)
	return mode != pcdata && mode != voidElements
}

// isVoidElement reports whether the tag cannot contain any content -- will an
// HTML parser consider the element to have ended immediately after the start
// tag.
func isVoidElement(canonTagName string) bool {
	return modeForTag(canonTagName) == voidElements
}
