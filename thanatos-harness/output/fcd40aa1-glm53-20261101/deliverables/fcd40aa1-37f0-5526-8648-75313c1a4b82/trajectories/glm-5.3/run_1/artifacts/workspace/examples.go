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
// CAUSED ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

import (
	"regexp"
	"strings"
)

// This file holds the example policies, from the original's examples module.

// matchesEither returns a policy that accepts a value either of two patterns
// accepts.
func matchesEither(a, b *regexp.Regexp) AttributePolicy {
	return attrPolicyFunc(
		func(elementName, attributeName, value string) (string, bool) {
			if fullMatch(a, value) || fullMatch(b, value) {
				return value, true
			}
			return "", false
		})
}

// fullMatch reports whether the whole value matches the pattern, as the
// original's Matcher.matches does.
func fullMatch(re *regexp.Regexp, value string) bool {
	return re.MatchString(value)
}

// The following patterns are the original's, rewritten for Go's regular
// expression syntax: the original's \Q...\E is spelled out, its possessive
// quantifier is a greedy one, which cannot differ here because what follows it
// can match nothing, and its \s, which includes the vertical tab, is a
// character class that does.

// javaSpace is the original's \s.
const javaSpace = "[\\t\\n\\x0b\\f\\r ]"

// pattern compiles a whole-value pattern.
func pattern(expr string) *regexp.Regexp {
	return regexp.MustCompile("^(?:" + expr + ")$")
}

// Some common regular expression definitions for the eBay policy.

// The 16 colors defined by the HTML Spec (also used by the CSS Spec)
var ebayColorName = pattern(
	"(?:aqua|black|blue|fuchsia|gray|grey|green|lime|maroon|navy|olive|purple" +
		"|red|silver|teal|white|yellow)")

// HTML/CSS Spec allows 3 or 6 digit hex to specify color
var ebayColorCode = pattern("(?:#(?:[0-9a-fA-F]{3}(?:[0-9a-fA-F]{3})?))")

var ebayNumberOrPercent = pattern("[0-9]+%?")
var ebayParagraph = pattern(
	"(?:[\\p{L}\\p{N},'\\.\\s\\-_\\(\\)]|&[0-9]{2};)*")
var ebayHTMLID = pattern("[a-zA-Z0-9\\:\\-_\\.]+")

// force non-empty with a '+' at the end instead of '*'
var ebayHTMLTitle = pattern(
	"[\\p{L}\\p{N}\\s\\-_',:\\[\\]!\\./\\\\\\(\\)&]*")
var ebayHTMLClass = pattern("[a-zA-Z0-9\\s,\\-_]+")

var ebayOnsiteURL = pattern(
	"(?:[\\p{L}\\p{N}\\\\\\.\\#@\\$%\\+&;\\-_~,\\?=/!]+|\\#(\\w)+)")
var ebayOffsiteURL = pattern(
	"\\s*(?:(?:ht|f)tps?://|mailto:)[\\p{L}\\p{N}]" +
		"[\\p{L}\\p{N}\\p{Zs}\\.\\#@\\$%\\+&;:\\-_~,\\?=/!\\(\\)]*\\s*")

var ebayNumber = pattern("[+-]?(?:(?:[0-9]+(?:\\.[0-9]*)?)|\\.[0-9]+)")

var ebayName = pattern("[a-zA-Z0-9\\-_\\$]+")

var ebayAlign = pattern("(?i)center|left|right|justify|char")

var ebayVAlign = pattern("(?i)baseline|bottom|middle|top")

var ebayColorNameOrColorCode = matchesEither(ebayColorName, ebayColorCode)

var ebayOnsiteOrOffsiteURL = matchesEither(ebayOnsiteURL, ebayOffsiteURL)

var ebayHistoryBack = pattern("(?:javascript:)?history\\.go\\(-1\\)")

var ebayOneChar = regexp.MustCompile(`(?s)^(?:.?)$`)

// EbayPolicy is a policy that can be used to produce policies that sanitize to
// HTML sinks via PolicyFactory.Apply.
//
// It is based on the AntiSamy EBay example.  eBay is the most popular online
// auction site in the universe, as far as one can tell.  It is a public site so
// anyone is allowed to post listings with rich HTML content.  It's not
// surprising that given the attractiveness of eBay as a target that it has been
// subject to a few complex XSS attacks.  Listings are allowed to contain much
// more rich content than, say, Slashdot, so its attack surface is considerably
// larger.
func EbayPolicy() (*PolicyFactory, error) {
	b := NewPolicyBuilder().
		AllowAttributes("id").MatchingPattern(ebayHTMLID).Globally().
		AllowAttributes("class").MatchingPattern(ebayHTMLClass).Globally().
		AllowAttributes("lang").MatchingPattern(pattern("[a-zA-Z]{2,20}")).
		Globally().
		AllowAttributes("title").MatchingPattern(ebayHTMLTitle).Globally()
	styled, err := b.AllowStyling()
	if err != nil {
		return nil, err
	}
	return styled.
		AllowAttributes("align").MatchingPattern(ebayAlign).OnElements("p").
		AllowAttributes("for").MatchingPattern(ebayHTMLID).OnElements("label").
		AllowAttributes("color").Matching(ebayColorNameOrColorCode).
		OnElements("font").
		AllowAttributes("face").
		MatchingPattern(pattern("[\\w;, \\-]+")).
		OnElements("font").
		AllowAttributes("size").MatchingPattern(ebayNumber).OnElements("font").
		AllowAttributes("href").Matching(ebayOnsiteOrOffsiteURL).
		OnElements("a").
		AllowStandardUrlProtocols().
		AllowAttributes("nohref").OnElements("a").
		AllowAttributes("name").MatchingPattern(ebayName).OnElements("a").
		AllowAttributes(
			"onfocus", "onblur", "onclick", "onmousedown", "onmouseup").
		MatchingPattern(ebayHistoryBack).OnElements("a").
		RequireRelNofollowOnLinks().
		AllowAttributes("src").Matching(ebayOnsiteOrOffsiteURL).
		OnElements("img").
		AllowAttributes("name").MatchingPattern(ebayName).
		OnElements("img").
		AllowAttributes("alt").MatchingPattern(ebayParagraph).
		OnElements("img").
		AllowAttributes("border", "hspace", "vspace").MatchingPattern(ebayNumber).
		OnElements("img").
		AllowAttributes("border", "cellpadding", "cellspacing").
		MatchingPattern(ebayNumber).OnElements("table").
		AllowAttributes("bgcolor").Matching(ebayColorNameOrColorCode).
		OnElements("table").
		AllowAttributes("background").MatchingPattern(ebayOnsiteURL).
		OnElements("table").
		AllowAttributes("align").MatchingPattern(ebayAlign).
		OnElements("table").
		AllowAttributes("noresize").MatchingPattern(pattern("(?i)noresize")).
		OnElements("table").
		AllowAttributes("background").MatchingPattern(ebayOnsiteURL).
		OnElements("td", "th", "tr").
		AllowAttributes("bgcolor").Matching(ebayColorNameOrColorCode).
		OnElements("td", "th").
		AllowAttributes("abbr").MatchingPattern(ebayParagraph).
		OnElements("td", "th").
		AllowAttributes("axis", "headers").MatchingPattern(ebayName).
		OnElements("td", "th").
		AllowAttributes("scope").
		MatchingPattern(pattern("(?i)(?:row|col)(?:group)?")).
		OnElements("td", "th").
		AllowAttributes("nowrap").
		OnElements("td", "th").
		AllowAttributes("height", "width").MatchingPattern(ebayNumberOrPercent).
		OnElements("table", "td", "th", "tr", "img").
		AllowAttributes("align").MatchingPattern(ebayAlign).
		OnElements("thead", "tbody", "tfoot", "img",
			"td", "th", "tr", "colgroup", "col").
		AllowAttributes("valign").MatchingPattern(ebayVAlign).
		OnElements("thead", "tbody", "tfoot",
			"td", "th", "tr", "colgroup", "col").
		AllowAttributes("charoff").MatchingPattern(ebayNumberOrPercent).
		OnElements("td", "th", "tr", "colgroup", "col",
			"thead", "tbody", "tfoot").
		AllowAttributes("char").MatchingPattern(ebayOneChar).
		OnElements("td", "th", "tr", "colgroup", "col",
			"thead", "tbody", "tfoot").
		AllowAttributes("colspan", "rowspan").MatchingPattern(ebayNumber).
		OnElements("td", "th").
		AllowAttributes("span", "width").MatchingPattern(ebayNumberOrPercent).
		OnElements("colgroup", "col").
		AllowElements(
			"a", "label", "noscript", "h1", "h2", "h3", "h4", "h5", "h6",
			"p", "i", "b", "u", "strong", "em", "small", "big", "pre", "code",
			"cite", "samp", "sub", "sup", "strike", "center", "blockquote",
			"hr", "br", "col", "font", "map", "span", "div", "img",
			"ul", "ol", "li", "dd", "dt", "dl", "tbody", "thead", "tfoot",
			"table", "td", "th", "tr", "colgroup", "fieldset", "legend").
		ToFactory(), nil
}

// SlashdotPolicy is a policy definition that matches the minimal HTML that
// Slashdot allows.
//
// It is based on the AntiSamy Slashdot example.  Slashdot is a techie news site
// that allows users to respond anonymously to news posts with very limited HTML
// markup.  The rules for Slashdot are fairly strict: users can only submit the
// following HTML tags and no CSS: <b>, <u>, <i>, <a>, <blockquote>.
func SlashdotPolicy() *PolicyFactory {
	return NewPolicyBuilder().
		AllowStandardUrlProtocols().
		// Allow title="..." on any element.
		AllowAttributes("title").Globally().
		// Allow href="..." on <a> elements.
		AllowAttributes("href").OnElements("a").
		// Defeat link spammers.
		RequireRelNofollowOnLinks().
		// Allow lang= with an alphabetic value on any element.
		AllowAttributes("lang").MatchingPattern(pattern("[a-zA-Z]{2,20}")).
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
		// These could be rewritten in the sanitizer using an ElementPolicy.
		AllowElements("quote", "ecode").
		ToFactory()
}

// UrlTextPolicy is the policy the UrlTextExample's run builds, with its
// AppendDomainAfterText postprocessor included.  It emits the domain of a link
// or inline image after the link or image.
func UrlTextPolicy() *PolicyFactory {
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
			"table", "td", "th", "tr", "colgroup", "fieldset", "legend").
		WithPostprocessor(appendDomainAfterTextProcessor{}).
		ToFactory()
}

// appendDomainAfterTextProcessor inserts the domain emitter between the policy
// and the output sink.
type appendDomainAfterTextProcessor struct{}

// Wrap wraps the sink.
func (appendDomainAfterTextProcessor) Wrap(sink EventReceiver) EventReceiver {
	return &appendDomainAfterText{receiverWrapper: receiverWrapper{underlying: sink}}
}

// appendDomainAfterText emits the domain of a link or image after it.
type appendDomainAfterText struct {
	receiverWrapper
	pendingText []*string
}

// OpenTag writes the tag and queues its domain.
func (a *appendDomainAfterText) OpenTag(elementName string, attrs *AttrList) {
	a.underlying.OpenTag(elementName, attrs)

	var trailingText *string

	if !attrs.IsEmpty() {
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
			for i, n := 0, len(attrs.Pairs); i < n; i += 2 {
				if urlAttrName == attrs.Pairs[i] {
					url := strings.TrimSpace(attrs.Pairs[i+1])
					if domain, ok := domainOf(url); ok {
						trailing := " - " + domain
						trailingText = &trailing
					}
					break
				}
			}
		}
	}
	if isVoidElement(elementName) {
		// A void element like <img> will not have a corresponding CloseTag
		// call.
		if trailingText != nil {
			a.Text(*trailingText)
		}
	} else {
		// Push the trailing text onto a stack so when we see the corresponding
		// close tag, we can emit the text.
		a.pendingText = append(a.pendingText, trailingText)
	}
}

// CloseTag writes the end tag and the queued domain.
func (a *appendDomainAfterText) CloseTag(elementName string) {
	a.underlying.CloseTag(elementName)
	// Pull the trailing text for the recently closed element off the stack.
	if n := len(a.pendingText); n != 0 {
		trailingText := a.pendingText[n-1]
		a.pendingText = a.pendingText[:n-1]
		if trailingText != nil {
			a.Text(*trailingText)
		}
	}
}

// domainOf returns the domain (actually authority component) of an HTML5 URL.
// If the input is not hierarchical, then the return value is undefined.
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
