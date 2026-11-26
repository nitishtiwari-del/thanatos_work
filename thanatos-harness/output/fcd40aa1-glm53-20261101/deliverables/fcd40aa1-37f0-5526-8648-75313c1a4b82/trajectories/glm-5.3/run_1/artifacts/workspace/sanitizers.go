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

// This file holds the pre-packaged HTML sanitizer policies.

// Sanitizers holds pre-packaged HTML sanitizer policies.
//
// These policies can be used to sanitize content:
//
//	Sanitizers.Formatting.Sanitize("<b>Hello, World!</b>")
//
// and can be chained:
//
//	sanitizer := Sanitizers.Formatting.And(Sanitizers.Blocks)
//	sanitizer.Sanitize("<p>Hello, <b>World!</b>")
//
// For more fine-grained control over sanitization, use a PolicyBuilder.
type SanitizersType struct {
	// Formatting allows common formatting elements including <b>, <i>, etc.
	Formatting *PolicyFactory

	// Blocks allows common block elements including <p>, <h1>, etc.
	Blocks *PolicyFactory

	// Styles allows certain safe CSS properties in style="..."
	// attributes.
	Styles *PolicyFactory

	// Links allows HTTP, HTTPS, MAILTO, and relative links.
	Links *PolicyFactory

	// Tables allows common table elements.
	Tables *PolicyFactory

	// Images allows <img> elements from HTTP, HTTPS, and relative
	// sources.
	Images *PolicyFactory
}

// Sanitizers holds the prepackaged policies.
var Sanitizers = SanitizersType{
	Formatting: NewPolicyBuilder().
		AllowCommonInlineFormattingElements().ToFactory(),
	Blocks: NewPolicyBuilder().AllowCommonBlockElements().ToFactory(),
	Styles: stylesFactory(),
	Links:  linksPolicyFactory(),
	Tables: tablePolicyFactory(),
	Images: imagePolicyFactory(),
}

// stylesFactory builds the Styles policy.
func stylesFactory() *PolicyFactory {
	b, err := NewPolicyBuilder().AllowStyling()
	if err != nil {
		// Unreachable: a fresh builder has no styling schema the default could
		// conflict with.
		panic(err)
	}
	return b.ToFactory()
}

// linksPolicyFactory builds the Links policy.
func linksPolicyFactory() *PolicyFactory {
	return NewPolicyBuilder().
		AllowStandardUrlProtocols().AllowElements("a").
		AllowAttributes("href").OnElements("a").RequireRelNofollowOnLinks().
		ToFactory()
}

// tablePolicyFactory builds the Tables policy.
func tablePolicyFactory() *PolicyFactory {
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
		AllowAttributes("colspan", "rowspan").Matching(integerAttributePolicy).
		OnElements("td", "th").
		AllowAttributes("headers").Matching(idListAttributePolicy).
		OnElements("td", "th").
		AllowAttributes("scope").MatchingValues(true, "row", "col", "rowgroup", "colgroup").
		OnElements("th").
		AllowTextIn("table"). // WIDGY
		ToFactory()
}

// imagePolicyFactory builds the Images policy.
func imagePolicyFactory() *PolicyFactory {
	return NewPolicyBuilder().
		AllowUrlProtocols("http", "https").AllowElements("img").
		AllowAttributes("alt", "src").OnElements("img").
		AllowAttributes("border", "height", "width").Matching(integerAttributePolicy).
		OnElements("img").
		AllowAttributes("loading").MatchingValues(true, "lazy", "eager").
		OnElements("img").
		ToFactory()
}

// integerAttributePolicy truncates a value to an integer.
var integerAttributePolicy = attrPolicyFunc(
	func(elementName, attributeName, value string) (string, bool) {
		n := len(value)
		if n == 0 {
			return "", false
		}
		for i := 0; i < n; i++ {
			ch := runeAt(value, i)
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

// idListAttributePolicy accepts a space-separated list of ID references, as
// used by the headers attribute on table cells.  Each token is limited to ASCII
// letters, digits and _ - . :, and runs of white-space between tokens collapse
// to a single space.
var idListAttributePolicy = attrPolicyFunc(
	func(elementName, attributeName, value string) (string, bool) {
		n := len(value)
		var sb stringsBuilder
		for i := 0; i < n; i++ {
			ch := runeAt(value, i)
			if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\f' || ch == '\r' {
				if sb.Len() != 0 && sb.LastByte() != ' ' {
					sb.PutByte(' ')
				}
			} else if ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') ||
				('0' <= ch && ch <= '9') ||
				ch == '_' || ch == '-' || ch == '.' || ch == ':' {
				sb.PutRune(ch)
			} else {
				return "", false
			}
		}
		if sb.Len() != 0 && sb.LastByte() == ' ' {
			sb.Truncate(sb.Len() - 1)
		}
		if sb.Len() == 0 {
			return "", false
		}
		return sb.String(), true
	})
