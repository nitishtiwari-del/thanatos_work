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

// Sanitizers holds pre-packaged HTML sanitizer policies.
//
// These policies can be used to sanitize content:
//
//	Sanitizers.FORMATTING.Sanitize("<b>Hello, World!</b>")
//
// and can be chained:
//
//	sanitizer := Sanitizers.FORMATTING.And(Sanitizers.BLOCKS)
//	sanitizer.Sanitize("<p>Hello, <b>World!</b>")
//
// For more fine-grained control over sanitization, use an HtmlPolicyBuilder.
var Sanitizers = struct {
	// FORMATTING allows common formatting elements including <b>, <i>, etc.
	FORMATTING *PolicyFactory
	// BLOCKS allows common block elements including <p>, <h1>, etc.
	BLOCKS *PolicyFactory
	// STYLES allows certain safe CSS properties in style="..." attributes.
	STYLES *PolicyFactory
	// LINKS allows HTTP, HTTPS, MAILTO, and relative links.
	LINKS *PolicyFactory
	// TABLES allows common table elements.
	TABLES *PolicyFactory
	// IMAGES allows <img> elements from HTTP, HTTPS, and relative sources.
	IMAGES *PolicyFactory
}{
	FORMATTING: func() *PolicyFactory {
		return NewHtmlPolicyBuilder().AllowCommonInlineFormattingElements().ToFactory()
	}(),
	BLOCKS: func() *PolicyFactory {
		return NewHtmlPolicyBuilder().AllowCommonBlockElements().ToFactory()
	}(),
	STYLES: mustAllowStyling(),
	LINKS: func() *PolicyFactory {
		return NewHtmlPolicyBuilder().
			AllowStandardUrlProtocols().AllowElements("a").
			AllowAttributes("href").OnElements("a").RequireRelNofollowOnLinks().
			ToFactory()
	}(),
	TABLES: func() *PolicyFactory {
		return NewHtmlPolicyBuilder().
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
			AllowAttributes("colspan", "rowspan").Matching(integerAttributePolicy{}).
			OnElements("td", "th").
			AllowAttributes("headers").Matching(idListAttributePolicy{}).
			OnElements("td", "th").
			AllowAttributes("scope").
			MatchingValues(true, "row", "col", "rowgroup", "colgroup").
			OnElements("th").
			// WIDGY
			AllowTextIn("table").
			ToFactory()
	}(),
	IMAGES: func() *PolicyFactory {
		return NewHtmlPolicyBuilder().
			AllowUrlProtocols("http", "https").AllowElements("img").
			AllowAttributes("alt", "src").OnElements("img").
			AllowAttributes("border", "height", "width").Matching(integerAttributePolicy{}).
			OnElements("img").
			AllowAttributes("loading").MatchingValues(true, "lazy", "eager").
			OnElements("img").
			ToFactory()
	}(),
}

// mustAllowStyling builds the canned styling policy.  The builder it uses
// cannot report an error, so one would be a bug in this file.
func mustAllowStyling() *PolicyFactory {
	b := NewHtmlPolicyBuilder().AllowStyling()
	if err := b.Err(); err != nil {
		panic(err)
	}
	return b.ToFactory()
}

// integerAttributePolicy allows only values that are a non-negative integer,
// truncating a value at its first decimal point.
type integerAttributePolicy struct{}

func (integerAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	n := len(value)
	if n == 0 {
		return "", false
	}
	for i := 0; i < n; i++ {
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
}

// idListAttributePolicy accepts a space-separated list of ID references, as
// used by the headers attribute on table cells.  Each token is limited to ASCII
// letters, digits and "_ - . :", and runs of white-space between tokens
// collapse to a single space.
type idListAttributePolicy struct{}

func (idListAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	n := len(value)
	var sb []byte
	for i := 0; i < n; i++ {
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
}
