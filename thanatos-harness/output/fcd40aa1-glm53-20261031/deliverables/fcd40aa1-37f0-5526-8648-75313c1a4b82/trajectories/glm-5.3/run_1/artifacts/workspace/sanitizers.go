package sanitizer

import (
	"regexp"
	"strings"
)

// Prepackaged HTML sanitizer policies.
//
// These policies can be used to sanitize content:
//
//	Sanitizers.Formatting.Sanitize("<b>Hello, World!</b>")
//
// and can be chained:
//
//	sanitizer := Sanitizers.Formatting.And(Sanitizers.Blocks)
//	sanitizer.Sanitize("<p>Hello, <b>World</b></p>")
//
// For more fine-grained control over sanitization, use a PolicyBuilder.

// Sanitizers holds the prepackaged policies.
var Sanitizers = struct {
	// Formatting allows common formatting elements including <b>, <i>, etc.
	Formatting *PolicyFactory
	// Blocks allows common block elements including <p>, <h1>, etc.
	Blocks *PolicyFactory
	// Styles allows certain safe CSS properties in style="..." attributes.
	Styles *PolicyFactory
	// Links allows HTTP, HTTPS, MAILTO, and relative links.
	Links *PolicyFactory
	// Tables allows common table elements.
	Tables *PolicyFactory
	// Images allows <img> elements from HTTP, HTTPS, and relative sources.
	Images *PolicyFactory
}{
	Formatting: NewPolicyBuilder().AllowCommonInlineFormattingElements().ToFactory(),
	Blocks:     NewPolicyBuilder().AllowCommonBlockElements().ToFactory(),
	Styles:     NewPolicyBuilder().AllowStyling().ToFactory(),
	Links: NewPolicyBuilder().AllowStandardUrlProtocols().AllowElements("a").
		AllowAttributes("href").OnElements("a").RequireRelNofollowOnLinks().ToFactory(),
	Tables: newTablesPolicy(),
	Images: newImagesPolicy(),
}

// integerAttribute accepts an integer value, dropping any fraction.
var integerAttribute = attrPolicyFunc(
	func(elementName, attributeName, value string) (string, bool) {
		for i := 0; i < len(value); i++ {
			ch := value[i]
			if ch == '.' {
				if i == 0 {
					return "", false
				}
				return value[:i], true // truncate to integer.
			} else if !('0' <= ch && ch <= '9') {
				return "", false
			}
		}
		return value, true
	})

// idListAttribute accepts a space-separated list of ID references, as used by the
// headers attribute on table cells.  Each token is limited to ASCII letters,
// digits and _ - . :, and runs of white-space between tokens collapse to a single
// space.
var idListAttribute = attrPolicyFunc(
	func(elementName, attributeName, value string) (string, bool) {
		var sb []byte
		for i := 0; i < len(value); i++ {
			ch := value[i]
			if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\f' || ch == '\r' {
				if len(sb) != 0 && sb[len(sb)-1] != ' ' {
					sb = append(sb, ' ')
				}
			} else if ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') ||
				('0' <= ch && ch <= '9') ||
				ch == '_' || ch == '-' || ch == '.' || ch == ':' {
				sb = append(sb, ch)
			} else {
				return "", false
			}
		}
		if len(sb) != 0 && sb[len(sb)-1] == ' ' {
			sb = sb[:len(sb)-1]
		}
		if len(sb) == 0 {
			return "", false
		}
		return string(sb), true
	})

func newTablesPolicy() *PolicyFactory {
	return NewPolicyBuilder().
		AllowStandardUrlProtocols().
		AllowElements(
			"table", "tr", "td", "th",
			"colgroup", "caption", "col",
			"thead", "tbody", "tfoot").
		AllowAttributes("summary").OnElements("table").
		AllowAttributes("align", "valign").
		OnElements("table", "tr", "td", "th",
			"colgroup", "col",
			"thead", "tbody", "tfoot").
		AllowAttributes("colspan", "rowspan").
		Matching(integerAttribute).OnElements("td", "th").
		AllowAttributes("headers").Matching(idListAttribute).OnElements("td", "th").
		AllowAttributes("scope").
		MatchingValues(true, "row", "col", "rowgroup", "colgroup").
		OnElements("th").
		AllowTextIn("table"). // WIDGY
		ToFactory()
}

func newImagesPolicy() *PolicyFactory {
	return NewPolicyBuilder().
		AllowUrlProtocols("http", "https").AllowElements("img").
		AllowAttributes("alt", "src").OnElements("img").
		AllowAttributes("border", "height", "width").
		Matching(integerAttribute).OnElements("img").
		AllowAttributes("loading").
		MatchingValues(true, "lazy", "eager").OnElements("img").
		ToFactory()
}

// The EbayPolicyExample policy, from the AntiSamy EBay example: it allows the
// rich content an auction listing carries, including styling.
//
// See https://github.com/OWASP/java-html-sanitizer/blob/main/examples/src/main/java/org/owasp/html/examples/EbayPolicyExample.java
var EbayPolicy = newEbayPolicy()

func newEbayPolicy() *PolicyFactory {
	// The 16 colors defined by the HTML Spec (also used by the CSS Spec).
	colorName := regexp.MustCompile(
		`^(?:aqua|black|blue|fuchsia|gray|grey|green|lime|maroon|navy|olive|purple|red|silver|teal|white|yellow)$`)
	// HTML/CSS Spec allows 3 or 6 digit hex to specify color.
	colorCode := regexp.MustCompile(`^(?:#(?:[0-9a-fA-F]{3}(?:[0-9a-fA-F]{3})?))$`)
	colorNameOrColorCode := attrPolicyFunc(
		func(elementName, attributeName, value string) (string, bool) {
			if colorName.MatchString(value) || colorCode.MatchString(value) {
				return value, true
			}
			return "", false
		})
	numberOrPercent := regexp.MustCompile(`^[0-9]+%?$`)
	paragraph := regexp.MustCompile(
		`^(?:[\p{L}\p{N},'\.\s\-\_\(\)]|&[0-9]{2};)*$`)
	htmlID := regexp.MustCompile(`^[a-zA-Z0-9\:\-\_\.]+$`)
	// force non-empty with a '+' at the end instead of '*'
	htmlTitle := regexp.MustCompile(`^[\p{L}\p{N}\s\-\_',:\[\]!\./\\\(\)&]*$`)
	htmlClass := regexp.MustCompile(`^[a-zA-Z0-9\s,\-\_]+$`)
	onsiteURL := regexp.MustCompile(
		`^(?:[\p{L}\p{N}\\\.\#@\$%\+&;\-_~,\?=/!]+|\#(\w)+)$`)
	offsiteURL := regexp.MustCompile(
		`^\s*(?:(?:ht|f)tps?://|mailto:)[\p{L}\p{N}]` +
			`[\p{L}\p{N}\p{Zs}\.\#@\$%\+&;:\-_~,\?=/!\(\)]*\s*$`)
	number := regexp.MustCompile(`^[+-]?(?:(?:[0-9]+(?:\.[0-9]*)?)|\.[0-9]+)$`)
	name := regexp.MustCompile(`^[a-zA-Z0-9\-\_\$]+$`)
	align := regexp.MustCompile(`^(?i:center|left|right|justify|char)$`)
	valign := regexp.MustCompile(`^(?i:baseline|bottom|middle|top)$`)
	onsiteOrOffsiteURL := attrPolicyFunc(
		func(elementName, attributeName, value string) (string, bool) {
			if onsiteURL.MatchString(value) || offsiteURL.MatchString(value) {
				return value, true
			}
			return "", false
		})
	historyBack := regexp.MustCompile(`^(?:javascript:)?\Qhistory.go(-1)\E$`)
	oneChar := regexp.MustCompile(`(?s)^.?$`)

	return NewPolicyBuilder().
		AllowAttributes("id").MatchingPattern(htmlID).Globally().
		AllowAttributes("class").MatchingPattern(htmlClass).Globally().
		AllowAttributes("lang").MatchingPattern(regexp.MustCompile(`^[a-zA-Z]{2,20}$`)).
		Globally().
		AllowAttributes("title").MatchingPattern(htmlTitle).Globally().
		AllowStyling().
		AllowAttributes("align").MatchingPattern(align).OnElements("p").
		AllowAttributes("for").MatchingPattern(htmlID).OnElements("label").
		AllowAttributes("color").Matching(colorNameOrColorCode).
		OnElements("font").
		AllowAttributes("face").
		MatchingPattern(regexp.MustCompile(`^[\w;, \-]+$`)).
		OnElements("font").
		AllowAttributes("size").MatchingPattern(number).OnElements("font").
		AllowAttributes("href").Matching(onsiteOrOffsiteURL).
		OnElements("a").
		AllowStandardUrlProtocols().
		AllowAttributes("nohref").OnElements("a").
		AllowAttributes("name").MatchingPattern(name).OnElements("a").
		AllowAttributes(
			"onfocus", "onblur", "onclick", "onmousedown", "onmouseup").
		MatchingPattern(historyBack).OnElements("a").
		RequireRelNofollowOnLinks().
		AllowAttributes("src").Matching(onsiteOrOffsiteURL).
		OnElements("img").
		AllowAttributes("name").MatchingPattern(name).
		OnElements("img").
		AllowAttributes("alt").MatchingPattern(paragraph).
		OnElements("img").
		AllowAttributes("border", "hspace", "vspace").MatchingPattern(number).
		OnElements("img").
		AllowAttributes("border", "cellpadding", "cellspacing").
		MatchingPattern(number).OnElements("table").
		AllowAttributes("bgcolor").Matching(colorNameOrColorCode).
		OnElements("table").
		AllowAttributes("background").MatchingPattern(onsiteURL).
		OnElements("table").
		AllowAttributes("align").MatchingPattern(align).
		OnElements("table").
		AllowAttributes("noresize").MatchingPattern(regexp.MustCompile(`^(?i)noresize$`)).
		OnElements("table").
		AllowAttributes("background").MatchingPattern(onsiteURL).
		OnElements("td", "th", "tr").
		AllowAttributes("bgcolor").Matching(colorNameOrColorCode).
		OnElements("td", "th").
		AllowAttributes("abbr").MatchingPattern(paragraph).
		OnElements("td", "th").
		AllowAttributes("axis", "headers").MatchingPattern(name).
		OnElements("td", "th").
		AllowAttributes("scope").
		MatchingPattern(regexp.MustCompile(`^(?i)(?:row|col)(?:group)?$`)).
		OnElements("td", "th").
		AllowAttributes("nowrap").
		OnElements("td", "th").
		AllowAttributes("height", "width").MatchingPattern(numberOrPercent).
		OnElements("table", "td", "th", "tr", "img").
		AllowAttributes("align").MatchingPattern(align).
		OnElements("thead", "tbody", "tfoot", "img",
			"td", "th", "tr", "colgroup", "col").
		AllowAttributes("valign").MatchingPattern(valign).
		OnElements("thead", "tbody", "tfoot",
			"td", "th", "tr", "colgroup", "col").
		AllowAttributes("charoff").MatchingPattern(numberOrPercent).
		OnElements("td", "th", "tr", "colgroup", "col",
			"thead", "tbody", "tfoot").
		AllowAttributes("char").MatchingPattern(oneChar).
		OnElements("td", "th", "tr", "colgroup", "col",
			"thead", "tbody", "tfoot").
		AllowAttributes("colspan", "rowspan").MatchingPattern(number).
		OnElements("td", "th").
		AllowAttributes("span", "width").MatchingPattern(numberOrPercent).
		OnElements("colgroup", "col").
		AllowElements(
			"a", "label", "noscript", "h1", "h2", "h3", "h4", "h5", "h6",
			"p", "i", "b", "u", "strong", "em", "small", "big", "pre", "code",
			"cite", "samp", "sub", "sup", "strike", "center", "blockquote",
			"hr", "br", "col", "font", "map", "span", "div", "img",
			"ul", "ol", "li", "dd", "dt", "dl", "tbody", "thead", "tfoot",
			"table", "td", "th", "tr", "colgroup", "fieldset", "legend").
		ToFactory()
}

// SlashdotPolicy is the policy from the AntiSamy Slashdot example: the minimal
// HTML that Slashdot allows.
//
// See https://github.com/OWASP/java-html-sanitizer/blob/main/examples/src/main/java/org/owasp/html/examples/SlashdotPolicyExample.java
var SlashdotPolicy = NewPolicyBuilder().
	AllowStandardUrlProtocols().
	// Allow title="..." on any element.
	AllowAttributes("title").Globally().
	// Allow href="..." on <a> elements.
	AllowAttributes("href").OnElements("a").
	// Defeat link spammers.
	RequireRelNofollowOnLinks().
	// Allow lang= with an alphabetic value on any element.
	AllowAttributes("lang").MatchingPattern(regexp.MustCompile(`^[a-zA-Z]{2,20}$`)).
	Globally().
	// The align attribute on <p> elements can have any value below.
	AllowAttributes("align").
	MatchingValues(true, "center", "left", "right", "justify", "char").
	OnElements("p").
	// These elements are allowed.
	AllowElements(
		"a", "p", "div", "i", "b", "em", "blockquote", "tt", "strong",
		"br", "ul", "ol", "li").
	// Custom slashdot tags.
	// These could be rewritten in the sanitizer using an element policy.
	AllowElements("quote", "ecode").
	ToFactory()

// URLTextPolicy is the policy the UrlTextExample builds, with its
// AppendDomainAfterText postprocessor included: it emits the domain of a link or
// inline image after the link or image.
var URLTextPolicy = func() *PolicyFactory {
	return NewPolicyBuilder().
		AllowAttributes("src").OnElements("img").
		AllowAttributes("href").OnElements("a").
		// Allow some URLs through.
		AllowStandardUrlProtocols().
		AllowElements(
			"a", "label", "h1", "h2", "h3", "h4", "h5", "h6",
			"p", "i", "b", "u", "strong", "em", "small", "big", "pre", "code",
			"cite", "samp", "sub", "sup", "strike", "center", "blockquote",
			"hr", "br", "col", "font", "span", "div", "img",
			"ul", "ol", "li", "dd", "dt", "dl", "tbody", "thead", "tfoot",
			"table", "td", "th", "tr", "colgroup", "fieldset", "legend",
		).
		WithPostprocessor(postprocessorFunc(
			func(sink streamEventReceiver) streamEventReceiver {
				return &appendDomainAfterText{streamEventReceiverWrapperBase: newWrapperBase(sink)}
			})).
		ToFactory()
}()

// A postprocessorFunc adapts a function to the eventProcessor interface.
type postprocessorFunc func(sink streamEventReceiver) streamEventReceiver

func (f postprocessorFunc) wrap(sink streamEventReceiver) streamEventReceiver {
	return f(sink)
}

// A streamEventReceiverWrapperBase delegates to an underlying receiver, for the
// wrappers the examples and callers build.
type streamEventReceiverWrapperBase struct {
	underlying streamEventReceiver
}

func newWrapperBase(underlying streamEventReceiver) streamEventReceiverWrapperBase {
	return streamEventReceiverWrapperBase{underlying: underlying}
}

// underlyingReceiver returns the receiver this one delegates to.
func (w *streamEventReceiverWrapperBase) underlyingReceiver() streamEventReceiver {
	return w.underlying
}

func (w *streamEventReceiverWrapperBase) openDocument() {
	w.underlying.openDocument()
}

func (w *streamEventReceiverWrapperBase) closeDocument() {
	w.underlying.closeDocument()
}

func (w *streamEventReceiverWrapperBase) openTag(elementName string, attrs []string) {
	w.underlying.openTag(elementName, attrs)
}

func (w *streamEventReceiverWrapperBase) closeTag(elementName string) {
	w.underlying.closeTag(elementName)
}

func (w *streamEventReceiverWrapperBase) text(text string) {
	w.underlying.text(text)
}

// An appendDomainAfterText emits the domain of a link or image after it.
type appendDomainAfterText struct {
	streamEventReceiverWrapperBase
	pendingText []string
}

func (w *appendDomainAfterText) openTag(elementName string, attrs []string) {
	w.underlying.openTag(elementName, attrs)

	var trailingText string

	if len(attrs) != 0 {
		// Figure out which attribute we should look for.
		urlAttrName := ""
		switch elementName {
		case "a":
			urlAttrName = "href"
		case "img":
			urlAttrName = "src"
		}
		if urlAttrName != "" {
			// Look for the attribute, and after it for its value.
			for i := 0; i+1 < len(attrs); i += 2 {
				if urlAttrName == attrs[i] {
					url := stripHTMLSpaces(attrs[i+1])
					domain := domainOf(url)
					if domain != "" {
						trailingText = " - " + domain
					}
					break
				}
			}
		}
	}
	if isVoidElement(elementName) {
		// A void element like <img> will not have a corresponding closeTag
		// call.
		if trailingText != "" {
			w.text(trailingText)
		}
	} else {
		// Push the trailing text onto a stack so when we see the corresponding
		// close tag, we can emit the text.
		w.pendingText = append(w.pendingText, trailingText)
	}
}

func (w *appendDomainAfterText) closeTag(elementName string) {
	w.underlying.closeTag(elementName)
	// Pull the trailing text for the recently closed element off the stack.
	if len(w.pendingText) != 0 {
		trailingText := w.pendingText[len(w.pendingText)-1]
		w.pendingText = w.pendingText[:len(w.pendingText)-1]
		if trailingText != "" {
			w.text(trailingText)
		}
	}
}

// domainOf returns the domain, actually authority component, of a URL.  If the
// input is not hierarchical, the result is undefined.
func domainOf(url string) string {
	start := -1
	if strings.HasPrefix(url, "//") {
		start = 2
	} else if i := strings.Index(url, "://"); i >= 0 {
		start = i + 3
	}
	if start < 0 {
		return ""
	}
	for i := 0; i < start-3; i++ {
		switch url[i] {
		case '/', '?', '#':
			return ""
		}
	}
	end := len(url)
	for i := start; i < end; i++ {
		switch url[i] {
		case '/', '?', '#':
			end = i
		}
	}
	if start < end {
		return url[start:end]
	}
	return ""
}
