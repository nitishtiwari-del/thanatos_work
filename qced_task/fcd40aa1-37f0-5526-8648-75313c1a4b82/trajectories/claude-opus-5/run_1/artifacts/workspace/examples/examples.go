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

// Package examples holds example policies built with the HTML sanitizer: the
// minimal HTML that eBay and Slashdot allow, and a policy that appends the
// domain of a link to its text.
package examples

import (
	"regexp"
	"strings"

	sanitizer "github.com/OWASP/java-html-sanitizer"
)

// javaSpace is the character class that java.util.regex writes "\s" for, so
// that the patterns ported from Java accept the same characters.
const javaSpace = `\t\n\x0b\f\r `

// The patterns the eBay policy matches attribute values against.  Each is
// matched against the whole value.
var (
	colorName = regexp.MustCompile(
		`(?:aqua|black|blue|fuchsia|gray|grey|green|lime|maroon|navy|olive|purple` +
			`|red|silver|teal|white|yellow)`)
	colorCode       = regexp.MustCompile(`(?:#(?:[0-9a-fA-F]{3}(?:[0-9a-fA-F]{3})?))`)
	numberOrPercent = regexp.MustCompile(`[0-9]+%?`)
	paragraph       = regexp.MustCompile(`(?:[\p{L}\p{N},'\.` + javaSpace + `\-_\(\)]|&[0-9]{2};)*`)
	htmlID          = regexp.MustCompile(`[a-zA-Z0-9\:\-_\.]+`)
	htmlTitle       = regexp.MustCompile(`[\p{L}\p{N}` + javaSpace + `\-_',:\[\]!\./\\\(\)&]*`)
	htmlClass       = regexp.MustCompile(`[a-zA-Z0-9` + javaSpace + `,\-_]+`)
	onsiteURL       = regexp.MustCompile(`(?:[\p{L}\p{N}\\\.\#@\$%\+&;\-_~,\?=/!]+|\#(\w)+)`)
	offsiteURL      = regexp.MustCompile(
		`[` + javaSpace + `]*(?:(?:ht|f)tps?://|mailto:)[\p{L}\p{N}]` +
			`[\p{L}\p{N}\p{Zs}\.\#@\$%\+&;:\-_~,\?=/!\(\)]*[` + javaSpace + `]*`)
	number      = regexp.MustCompile(`[+-]?(?:(?:[0-9]+(?:\.[0-9]*)?)|\.[0-9]+)`)
	name        = regexp.MustCompile(`[a-zA-Z0-9\-_\$]+`)
	align       = regexp.MustCompile(`(?i)center|left|right|justify|char`)
	valign      = regexp.MustCompile(`(?i)baseline|bottom|middle|top`)
	historyBack = regexp.MustCompile(`(?:javascript:)?history\.go\(-1\)`)
	oneChar     = regexp.MustCompile(`(?s).?`)
	lang        = regexp.MustCompile(`[a-zA-Z]{2,20}`)
	fontFace    = regexp.MustCompile(`[\w;, \-]+`)
	noresize    = regexp.MustCompile(`(?i)noresize`)
	cellScope   = regexp.MustCompile(`(?i)(?:row|col)(?:group)?`)
)

// matchesEither returns a filter that accepts a value either pattern matches
// as a whole.
func matchesEither(a, b *regexp.Regexp) func(string) bool {
	anchoredA := regexp.MustCompile(`\A(?:` + a.String() + `)\z`)
	anchoredB := regexp.MustCompile(`\A(?:` + b.String() + `)\z`)
	return func(value string) bool {
		return anchoredA.MatchString(value) || anchoredB.MatchString(value)
	}
}

// colorNameOrColorCode accepts a named colour or a hash colour value.
var colorNameOrColorCode = matchesEither(colorName, colorCode)

// onsiteOrOffsiteURL accepts a relative URL or an absolute http, ftp or
// mailto URL.
var onsiteOrOffsiteURL = matchesEither(onsiteURL, offsiteURL)

// ebayPolicy is a policy definition that matches the minimal HTML that eBay
// allows.
var ebayPolicy = mustFactory(sanitizer.NewPolicyBuilder().
	AllowAttributes("id").MatchingPattern(htmlID).Globally().
	AllowAttributes("class").MatchingPattern(htmlClass).Globally().
	AllowAttributes("lang").MatchingPattern(lang).Globally().
	AllowAttributes("title").MatchingPattern(htmlTitle).Globally().
	AllowStyling().
	AllowAttributes("align").MatchingPattern(align).OnElements("p").
	AllowAttributes("for").MatchingPattern(htmlID).OnElements("label").
	AllowAttributes("color").MatchingFilter(colorNameOrColorCode).OnElements("font").
	AllowAttributes("face").MatchingPattern(fontFace).OnElements("font").
	AllowAttributes("size").MatchingPattern(number).OnElements("font").
	AllowAttributes("href").MatchingFilter(onsiteOrOffsiteURL).OnElements("a").
	AllowStandardURLProtocols().
	AllowAttributes("nohref").OnElements("a").
	AllowAttributes("name").MatchingPattern(name).OnElements("a").
	AllowAttributes("onfocus", "onblur", "onclick", "onmousedown", "onmouseup").
	MatchingPattern(historyBack).OnElements("a").
	RequireRelNofollowOnLinks().
	AllowAttributes("src").MatchingFilter(onsiteOrOffsiteURL).OnElements("img").
	AllowAttributes("name").MatchingPattern(name).OnElements("img").
	AllowAttributes("alt").MatchingPattern(paragraph).OnElements("img").
	AllowAttributes("border", "hspace", "vspace").MatchingPattern(number).OnElements("img").
	AllowAttributes("border", "cellpadding", "cellspacing").MatchingPattern(number).
	OnElements("table").
	AllowAttributes("bgcolor").MatchingFilter(colorNameOrColorCode).OnElements("table").
	AllowAttributes("background").MatchingPattern(onsiteURL).OnElements("table").
	AllowAttributes("align").MatchingPattern(align).OnElements("table").
	AllowAttributes("noresize").MatchingPattern(noresize).OnElements("table").
	AllowAttributes("background").MatchingPattern(onsiteURL).OnElements("td", "th", "tr").
	AllowAttributes("bgcolor").MatchingFilter(colorNameOrColorCode).OnElements("td", "th").
	AllowAttributes("abbr").MatchingPattern(paragraph).OnElements("td", "th").
	AllowAttributes("axis", "headers").MatchingPattern(name).OnElements("td", "th").
	AllowAttributes("scope").MatchingPattern(cellScope).OnElements("td", "th").
	AllowAttributes("nowrap").OnElements("td", "th").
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
	AllowAttributes("colspan", "rowspan").MatchingPattern(number).OnElements("td", "th").
	AllowAttributes("span", "width").MatchingPattern(numberOrPercent).
	OnElements("colgroup", "col").
	AllowElements(
		"a", "label", "noscript", "h1", "h2", "h3", "h4", "h5", "h6",
		"p", "i", "b", "u", "strong", "em", "small", "big", "pre", "code",
		"cite", "samp", "sub", "sup", "strike", "center", "blockquote",
		"hr", "br", "col", "font", "map", "span", "div", "img",
		"ul", "ol", "li", "dd", "dt", "dl", "tbody", "thead", "tfoot",
		"table", "td", "th", "tr", "colgroup", "fieldset", "legend"))

// EbayPolicy returns the policy definition that matches the minimal HTML that
// eBay allows.
func EbayPolicy() *sanitizer.PolicyFactory { return ebayPolicy }

// slashdotPolicy is a policy definition that matches the minimal HTML that
// Slashdot allows.
var slashdotPolicy = mustFactory(sanitizer.NewPolicyBuilder().
	AllowStandardURLProtocols().
	// Allow title="..." on any element.
	AllowAttributes("title").Globally().
	// Allow href="..." on <a> elements.
	AllowAttributes("href").OnElements("a").
	// Defeat link spammers.
	RequireRelNofollowOnLinks().
	// Allow lang= with an alphabetic value on any element.
	AllowAttributes("lang").MatchingPattern(lang).Globally().
	// The align attribute on <p> elements can have any value below.
	AllowAttributes("align").MatchingValues(true, "center", "left", "right", "justify", "char").
	OnElements("p").
	// These elements are allowed.
	AllowElements(
		"a", "p", "div", "i", "b", "em", "blockquote", "tt", "strong",
		"br", "ul", "ol", "li").
	// Custom slashdot tags.
	// These could be rewritten in the sanitizer using an element policy.
	AllowElements("quote", "ecode"))

// SlashdotPolicy returns the policy definition that matches the minimal HTML
// that Slashdot allows.
func SlashdotPolicy() *sanitizer.PolicyFactory { return slashdotPolicy }

// appendDomainAfterText is an event receiver that emits the domain of a link
// or image after it.
type appendDomainAfterText struct {
	sanitizer.ReceiverWrapper
	// pendingText holds the text to emit when each open element closes, with
	// the empty string where there is none.
	pendingText []string
}

// newAppendDomainAfterText returns a receiver that writes to underlying.
func newAppendDomainAfterText(underlying sanitizer.StreamEventReceiver) *appendDomainAfterText {
	wrapper := &appendDomainAfterText{}
	wrapper.Underlying = underlying
	return wrapper
}

// OpenTag forwards the start tag and notes the domain to emit after the
// element.
func (w *appendDomainAfterText) OpenTag(elementName string, attribs []string) {
	w.Underlying.OpenTag(elementName, attribs)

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
			for i := 0; i+1 < len(attribs); i += 2 {
				if attribs[i] == urlAttrName {
					url := strings.TrimSpace(attribs[i+1])
					if domain, ok := domainOf(url); ok {
						trailingText = " - " + domain
					}
					break
				}
			}
		}
	}
	if sanitizer.ModeForTag(elementName) == sanitizer.Void {
		// A void element like <img> will not have a corresponding CloseTag
		// call.
		if trailingText != "" {
			w.Text(trailingText)
		}
	} else {
		// Push the trailing text onto a stack so when we see the
		// corresponding close tag, we can emit the text.
		w.pendingText = append(w.pendingText, trailingText)
	}
}

// CloseTag forwards the end tag and emits the domain of the element it
// closes.
func (w *appendDomainAfterText) CloseTag(elementName string) {
	w.Underlying.CloseTag(elementName)
	// Pull the trailing text for the recently closed element off the stack.
	if n := len(w.pendingText); n != 0 {
		trailingText := w.pendingText[n-1]
		w.pendingText = w.pendingText[:n-1]
		if trailingText != "" {
			w.Text(trailingText)
		}
	}
}

// domainOf returns the domain of the URL, and false if it has none.
func domainOf(url string) (string, bool) {
	start := -1
	if strings.HasPrefix(url, "//") {
		start = 2
	} else {
		start = strings.Index(url, "://")
		if start >= 0 {
			start += 3
		}
	}
	if start < 0 {
		return "", false
	}
	for i := 0; i < start-3; i++ {
		switch url[i] {
		case '/', '?', '#':
			return "", false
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
		return url[start:end], true
	}
	return "", false
}

// urlTextPolicy is the policy that appends the domain of a link or an image
// to the text of the document.
var urlTextPolicy = mustFactory(sanitizer.NewPolicyBuilder().
	AllowAttributes("src").OnElements("img").
	AllowAttributes("href").OnElements("a").
	// Allow some URLs through.
	AllowStandardURLProtocols().
	AllowElements(
		"a", "label", "h1", "h2", "h3", "h4", "h5", "h6",
		"p", "i", "b", "u", "strong", "em", "small", "big", "pre", "code",
		"cite", "samp", "sub", "sup", "strike", "center", "blockquote",
		"hr", "br", "col", "font", "span", "div", "img",
		"ul", "ol", "li", "dd", "dt", "dl", "tbody", "thead", "tfoot",
		"table", "td", "th", "tr", "colgroup", "fieldset", "legend").
	WithPostprocessor(sanitizer.ProcessorFunc(
		func(sink sanitizer.StreamEventReceiver) sanitizer.StreamEventReceiver {
			return newAppendDomainAfterText(sink)
		})))

// URLTextPolicy returns a policy that appends the domain of a link or an
// image to the text of the document.
func URLTextPolicy() *sanitizer.PolicyFactory { return urlTextPolicy }

// mustFactory returns the factory the builder describes, and panics if the
// builder found an error, which an example policy cannot.
func mustFactory(b *sanitizer.PolicyBuilder) *sanitizer.PolicyFactory {
	factory, err := b.ToFactory()
	if err != nil {
		panic(err)
	}
	return factory
}
