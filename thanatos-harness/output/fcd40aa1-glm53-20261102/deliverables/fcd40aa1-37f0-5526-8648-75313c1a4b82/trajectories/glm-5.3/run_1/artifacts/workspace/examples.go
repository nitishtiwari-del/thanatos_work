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

// Example policies, carried over from the original's examples module.

package htmlsanitizer

// Some common regular expression definitions, from the original's
// EbayPolicyExample.

// The 16 colors defined by the HTML spec (also used by the CSS spec).
var ebayColorNamePattern = MustCompilePattern(
	"(?:aqua|black|blue|fuchsia|gray|grey|green|lime|maroon|navy|olive" +
		"|purple|red|silver|teal|white|yellow)")

// HTML/CSS spec allows 3 or 6 digit hex to specify color.
var ebayColorCodePattern = MustCompilePattern(
	"(?:#(?:[0-9a-fA-F]{3}(?:[0-9a-fA-F]{3})?))")

var ebayNumberOrPercentPattern = MustCompilePattern("[0-9]+%?")

var ebayParagraphPattern = MustCompilePattern(
	"(?:[\\p{L}\\p{N},'\\.\\s\\-_\\(\\)]|&[0-9]{2};)*")

var ebayHtmlIdPattern = MustCompilePattern("[a-zA-Z0-9\\:\\-_\\.]+")

// Force non-empty with a '+' at the end instead of '*'.
var ebayHtmlTitlePattern = MustCompilePattern(
	"[\\p{L}\\p{N}\\s\\-_',:\\[\\]!\\./\\\\\\(\\)&]*")

var ebayHtmlClassPattern = MustCompilePattern("[a-zA-Z0-9\\s,\\-_]+")

var ebayOnsiteUrlPattern = MustCompilePattern(
	"(?:[\\p{L}\\p{N}\\\\\\.\\#@\\$%\\+&;\\-_~,\\?=/!]+|\\#(\\w)+)")

var ebayOffsiteUrlPattern = MustCompilePattern(
	"\\s*(?:(?:ht|f)tps?://|mailto:)[\\p{L}\\p{N}]" +
		"[\\p{L}\\p{N}\\p{Zs}\\.\\#@\\$%\\+&;:\\-_~,\\?=/!\\(\\)]*+\\s*")

var ebayNumberPattern = MustCompilePattern(
	"[+-]?(?:(?:[0-9]+(?:\\.[0-9]*)?)|\\.[0-9]+)")

var ebayNamePattern = MustCompilePattern("[a-zA-Z0-9\\-_\\$]+")

var ebayAlignPattern = MustCompilePattern("(?i)center|left|right|justify|char")

var ebayVAlignPattern = MustCompilePattern("(?i)baseline|bottom|middle|top")

// matchesEither returns a predicate that accepts a value either pattern
// matches.
func matchesEither(a, b *Regexp) func(string) bool {
	return func(s string) bool {
		return a.Matches(s) || b.Matches(s)
	}
}

var ebayColorNameOrColorCode = matchesEither(ebayColorNamePattern, ebayColorCodePattern)
var ebayOnsiteOrOffsiteUrl = matchesEither(ebayOnsiteUrlPattern, ebayOffsiteUrlPattern)

var ebayHistoryBackPattern = MustCompilePattern(
	"(?:javascript:)?\\Qhistory.go(-1)\\E")

var ebayOneCharPattern = MustCompilePattern(".?", PatternDotAll)

// EbayPolicyDefinition is the policy the original's EbayPolicyExample builds.
func EbayPolicyDefinition() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowAttributes("id").MatchingPattern(ebayHtmlIdPattern).Globally().
		AllowAttributes("class").MatchingPattern(ebayHtmlClassPattern).Globally().
		AllowAttributes("lang").
		MatchingPattern(MustCompilePattern("[a-zA-Z]{2,20}")).
		Globally().
		AllowAttributes("title").MatchingPattern(ebayHtmlTitlePattern).Globally().
		AllowStyling().
		AllowAttributes("align").MatchingPattern(ebayAlignPattern).OnElements("p").
		AllowAttributes("for").MatchingPattern(ebayHtmlIdPattern).OnElements("label").
		AllowAttributes("color").MatchingPredicate(ebayColorNameOrColorCode).
		OnElements("font").
		AllowAttributes("face").
		MatchingPattern(MustCompilePattern("[\\w;, \\-]+")).
		OnElements("font").
		AllowAttributes("size").MatchingPattern(ebayNumberPattern).OnElements("font").
		AllowAttributes("href").MatchingPredicate(ebayOnsiteOrOffsiteUrl).
		OnElements("a").
		AllowStandardUrlProtocols().
		AllowAttributes("nohref").OnElements("a").
		AllowAttributes("name").MatchingPattern(ebayNamePattern).OnElements("a").
		AllowAttributes(
			"onfocus", "onblur", "onclick", "onmousedown", "onmouseup").
		MatchingPattern(ebayHistoryBackPattern).OnElements("a").
		RequireRelNofollowOnLinks().
		AllowAttributes("src").MatchingPredicate(ebayOnsiteOrOffsiteUrl).
		OnElements("img").
		AllowAttributes("name").MatchingPattern(ebayNamePattern).
		OnElements("img").
		AllowAttributes("alt").MatchingPattern(ebayParagraphPattern).
		OnElements("img").
		AllowAttributes("border", "hspace", "vspace").MatchingPattern(ebayNumberPattern).
		OnElements("img").
		AllowAttributes("border", "cellpadding", "cellspacing").
		MatchingPattern(ebayNumberPattern).OnElements("table").
		AllowAttributes("bgcolor").MatchingPredicate(ebayColorNameOrColorCode).
		OnElements("table").
		AllowAttributes("background").MatchingPattern(ebayOnsiteUrlPattern).
		OnElements("table").
		AllowAttributes("align").MatchingPattern(ebayAlignPattern).
		OnElements("table").
		AllowAttributes("noresize").
		MatchingPattern(MustCompilePattern("(?i)noresize")).
		OnElements("table").
		AllowAttributes("background").MatchingPattern(ebayOnsiteUrlPattern).
		OnElements("td", "th", "tr").
		AllowAttributes("bgcolor").MatchingPredicate(ebayColorNameOrColorCode).
		OnElements("td", "th").
		AllowAttributes("abbr").MatchingPattern(ebayParagraphPattern).
		OnElements("td", "th").
		AllowAttributes("axis", "headers").MatchingPattern(ebayNamePattern).
		OnElements("td", "th").
		AllowAttributes("scope").
		MatchingPattern(MustCompilePattern("(?i)(?:row|col)(?:group)?")).
		OnElements("td", "th").
		AllowAttributes("nowrap").
		OnElements("td", "th").
		AllowAttributes("height", "width").MatchingPattern(ebayNumberOrPercentPattern).
		OnElements("table", "td", "th", "tr", "img").
		AllowAttributes("align").MatchingPattern(ebayAlignPattern).
		OnElements("thead", "tbody", "tfoot", "img",
			"td", "th", "tr", "colgroup", "col").
		AllowAttributes("valign").MatchingPattern(ebayVAlignPattern).
		OnElements("thead", "tbody", "tfoot",
			"td", "th", "tr", "colgroup", "col").
		AllowAttributes("charoff").MatchingPattern(ebayNumberOrPercentPattern).
		OnElements("td", "th", "tr", "colgroup", "col",
			"thead", "tbody", "tfoot").
		AllowAttributes("char").MatchingPattern(ebayOneCharPattern).
		OnElements("td", "th", "tr", "colgroup", "col",
			"thead", "tbody", "tfoot").
		AllowAttributes("colspan", "rowspan").MatchingPattern(ebayNumberPattern).
		OnElements("td", "th").
		AllowAttributes("span", "width").MatchingPattern(ebayNumberOrPercentPattern).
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

// SlashdotPolicyDefinition is the policy the original's SlashdotPolicyExample
// builds, matching the minimal HTML that Slashdot allows.
func SlashdotPolicyDefinition() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowStandardUrlProtocols().
		// Allow title="..." on any element.
		AllowAttributes("title").Globally().
		// Allow href="..." on <a> elements.
		AllowAttributes("href").OnElements("a").
		// Defeat link spammers.
		RequireRelNofollowOnLinks().
		// Allow lang= with an alphabetic value on any element.
		AllowAttributes("lang").
		MatchingPattern(MustCompilePattern("[a-zA-Z]{2,20}")).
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
}

// UrlTextPolicyDefinition is the policy the original's UrlTextExample builds,
// which emits the domain of a link or inline image after the link or image.
func UrlTextPolicyDefinition() *PolicyFactory {
	return NewHtmlPolicyBuilder().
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
			"table", "td", "th", "tr", "colgroup", "fieldset", "legend").
		WithPostprocessor(appendDomainAfterTextProcessor{}).
		ToFactory()
}

// appendDomainAfterTextProcessor wraps a sink to emit the domain of a link or
// image after it.
type appendDomainAfterTextProcessor struct{}

func (appendDomainAfterTextProcessor) wrap(sink htmlStreamEventReceiver) htmlStreamEventReceiver {
	return &appendDomainAfterText{underlying: sink}
}

// appendDomainAfterText is an event receiver that emits the domain of a link or
// image after it.
type appendDomainAfterText struct {
	underlying  htmlStreamEventReceiver
	pendingText []string
}

func (a *appendDomainAfterText) openDocument() {
	a.underlying.openDocument()
}

func (a *appendDomainAfterText) closeDocument() {
	a.underlying.closeDocument()
}

func (a *appendDomainAfterText) openTag(elementName string, attribs []string) {
	a.underlying.openTag(elementName, attribs)

	trailingText := ""

	if len(attribs) != 0 {
		// Figure out which attribute we should look for.
		urlAttrName := ""
		if elementName == "a" {
			urlAttrName = "href"
		} else if elementName == "img" {
			urlAttrName = "src"
		}
		if urlAttrName != "" {
			// Look for the attribute, and after it for its value.
			for i := 0; i < len(attribs); i += 2 {
				if urlAttrName == attribs[i] {
					url := stringsTrimSpace(attribs[i+1])
					domain := urlDomainOf(url)
					if domain != "" {
						trailingText = " - " + domain
					}
					break
				}
			}
		}
	}
	if isVoidElement(elementName) {
		// A void element like <img> will not have a corresponding closeTag call.
		if trailingText != "" {
			a.text(trailingText)
		}
	} else {
		// Push the trailing text onto a stack so when we see the corresponding
		// close tag, we can emit the text.
		a.pendingText = append(a.pendingText, trailingText)
	}
}

func (a *appendDomainAfterText) closeTag(elementName string) {
	a.underlying.closeTag(elementName)
	// Pull the trailing text for the recently closed element off the stack.
	pendingTextSize := len(a.pendingText)
	if pendingTextSize != 0 {
		trailingText := a.pendingText[pendingTextSize-1]
		a.pendingText = a.pendingText[:pendingTextSize-1]
		if trailingText != "" {
			a.text(trailingText)
		}
	}
}

func (a *appendDomainAfterText) text(text string) {
	a.underlying.text(text)
}

// urlDomainOf returns the domain (actually authority component) of an HTML5
// URL, or "" if the input is not hierarchical.
func urlDomainOf(url string) string {
	start := -1
	if stringsHasPrefix(url, "//") {
		start = 2
	} else {
		start = stringsIndex(url, "://")
		if start >= 0 {
			start += 3
		}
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

// stringsTrimSpace trims the HTML space characters from both ends of s, which
// is what the original's String.trim does to the values it hands domainOf.
func stringsTrimSpace(s string) string {
	start := 0
	for start < len(s) && isHtmlSpace(rune(s[start])) {
		start++
	}
	end := len(s)
	for end > start && isHtmlSpace(rune(s[end-1])) {
		end--
	}
	return s[start:end]
}

// stringsIndex returns the index of the first instance of substr in s, or -1.
func stringsIndex(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
