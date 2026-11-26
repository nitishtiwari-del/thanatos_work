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

// The HTML elements in the special category, which the specification's scope
// predicates and the in-body end-tag rules use.
var specialHtmlElementNames = stringSet(
	"address", "applet", "area", "article", "aside", "base",
	"basefont", "bgsound", "blockquote", "body", "br", "button",
	"caption", "center", "col", "colgroup", "dd", "details",
	"dialog", "dir", "div", "dl", "dt", "embed", "fieldset",
	"figcaption", "figure", "footer", "form", "frame", "frameset",
	"h1", "h2", "h3", "h4",
	"h5", "h6", "head", "header", "hgroup", "hr", "html", "iframe",
	"img", "input", "keygen", "li", "link", "listing", "main",
	"marquee", "menu", "meta", "nav", "noembed", "noframes",
	"noscript", "object", "ol", "p", "param", "plaintext", "pre",
	"script", "search", "section", "select", "source", "style",
	"summary", "table", "tbody", "td", "template", "textarea",
	"tfoot", "th", "thead", "title", "tr", "track", "ul", "wbr",
	"xmp",
)

// Elements the specification puts in the special category but current Chrome
// does not, so a walk that reaches one has an uncertain outcome.
var ambiguouslySpecialHtmlElementNames = stringSet("dialog", "search")

// tableScopedElementNames holds the end tags whose effect is decided by table
// scope or the insertion mode.
var tableScopedElementNames = stringSet(
	"table", "caption", "tbody", "thead", "tfoot", "tr", "td", "th")

// ignoredHtmlEndTagNames holds the HTML end tags that never pop the stack.
var ignoredHtmlEndTagNames = stringSet(
	"svg", "math", "body", "html", "br", "col", "colgroup", "frame", "head")

// specificEndTagRuleNames holds the end tags with their own "in body" rules,
// which search a scope rather than stopping at the first element in the special
// category.
var specificEndTagRuleNames = stringSet(
	"address", "article", "aside", "blockquote", "button", "center",
	"details", "dialog", "dir", "div", "dl", "fieldset", "figcaption",
	"figure", "footer", "header", "hgroup", "listing", "main", "menu",
	"nav", "ol", "pre", "search", "section", "select", "summary",
	"ul", "form", "p", "li", "dd", "dt", "h1", "h2", "h3", "h4",
	"h5", "h6",
	"a", "b", "big", "code", "em", "font", "i", "nobr", "s", "small",
	"strike", "strong", "tt", "u", "applet", "marquee", "object")

// formattingElementNames holds the HTML formatting elements.
var formattingElementNames = stringSet(
	"a", "b", "big", "code", "em", "font", "i", "nobr", "s", "small",
	"strike", "strong", "tt", "u")

// activeFormattingMarkerElementNames holds the elements whose end tags clear
// the active formatting list to a marker.
var activeFormattingMarkerElementNames = stringSet("applet", "marquee", "object")

// defaultScopeBoundaryNames holds the HTML elements that bound the default
// scope.
var defaultScopeBoundaryNames = stringSet(
	"applet", "caption", "html", "table", "td", "th", "marquee",
	"object", "select", "template")

// unmodeledContextChangingStartTagNames holds the start tags whose HTML stack
// effect this bounded tracker cannot derive.
var unmodeledContextChangingStartTagNames = stringSet("template", "frameset")

// unmodeledHtmlStartTagNames holds the ruby starts, which generate implied end
// tags using state outside this tracker.
var unmodeledHtmlStartTagNames = stringSet("rb", "rtc", "rp", "rt")

// pClosingStartTagNames holds the start tags that close a p element in button
// scope before insertion.
var pClosingStartTagNames = stringSet(
	"address", "article", "aside", "blockquote", "center", "details",
	"dialog", "dir", "div", "dl", "fieldset", "figcaption", "figure",
	"footer", "header", "hgroup", "main", "menu", "nav", "ol", "p",
	"search", "section", "summary", "ul")

// impliedEndTagNames holds the elements whose end tags the tree builder
// implies.
var impliedEndTagNames = stringSet(
	"dd", "dt", "li", "optgroup", "option", "p", "rb", "rp", "rt", "rtc")

// tableStructureStartTagNames holds the start tags of table structure.
var tableStructureStartTagNames = stringSet(
	"caption", "col", "colgroup", "tbody", "thead", "tfoot", "tr", "td", "th")

// htmlTreeBuilderVoidElementNames holds the start tags the current HTML tree
// builder inserts and immediately pops.
var htmlTreeBuilderVoidElementNames = stringSet(
	"area", "base", "basefont", "bgsound", "br", "embed", "hr",
	"img", "input", "keygen", "link", "meta", "param", "source",
	"track", "wbr")

// ignoredHtmlStartTagNames holds the start tags that "in body" ignores or
// merges rather than inserting.
var ignoredHtmlStartTagNames = stringSet(
	"html", "body", "head", "frame", "caption", "col", "colgroup",
	"tbody", "thead", "tfoot", "tr", "td", "th")

// mathTextIntegrationPointNames holds the MathML text integration points.
var mathTextIntegrationPointNames = stringSet("mi", "mo", "mn", "ms", "mtext")

// foreignContentBreakoutElementNames holds the start tags that end foreign
// content: inside svg or math, a browser pops back out to HTML content and
// processes one of these as HTML.  A font tag with a color, face or size
// attribute does the same.
var foreignContentBreakoutElementNames = stringSet(
	"b", "big", "blockquote", "body", "br", "center", "code", "dd",
	"div", "dl", "dt", "em", "embed", "h1", "h2", "h3", "h4", "h5",
	"h6", "head", "hr", "i", "img", "li", "listing", "menu", "meta",
	"nobr", "ol", "p", "pre", "ruby", "s", "small", "span", "strong",
	"strike", "sub", "sup", "table", "tt", "u", "ul", "var")

// stringSet builds a set of strings.
func stringSet(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, name := range names {
		m[name] = true
	}
	return m
}
