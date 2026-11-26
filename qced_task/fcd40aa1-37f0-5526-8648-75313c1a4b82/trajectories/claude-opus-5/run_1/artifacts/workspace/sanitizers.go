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

package sanitizer

// Prepackaged policy factories, each of which allows one kind of markup.
// Combine them with PolicyFactory.And:
//
//	policy := sanitizer.Formatting().And(sanitizer.Links())
//
// Each is built once and may be used by any number of sanitizations.

// mustFactory returns the factory the builder describes, and panics if the
// builder found an error, which a policy spelled out here cannot.
func mustFactory(b *PolicyBuilder) *PolicyFactory {
	factory, err := b.ToFactory()
	if err != nil {
		panic(err)
	}
	return factory
}

// formatting allows common inline formatting elements: b, i, font and the
// like.
var formatting = mustFactory(NewPolicyBuilder().AllowCommonInlineFormattingElements())

// Formatting is a policy that allows common inline formatting elements
// without attributes.
func Formatting() *PolicyFactory { return formatting }

// blocks allows common block elements: p, div, headers and lists.
var blocks = mustFactory(NewPolicyBuilder().AllowCommonBlockElements())

// Blocks is a policy that allows common block elements without attributes.
func Blocks() *PolicyFactory { return blocks }

// styles allows the style attribute, with the declarations the default CSS
// schema allows.
var styles = mustFactory(NewPolicyBuilder().AllowStyling())

// Styles is a policy that allows styling via the style attribute.
func Styles() *PolicyFactory { return styles }

// links allows links with the standard URL protocols, marked nofollow.
var links = mustFactory(NewPolicyBuilder().
	AllowStandardURLProtocols().AllowElements("a").
	AllowAttributes("href").OnElements("a").RequireRelNofollowOnLinks())

// Links is a policy that allows http, https and mailto links, to which it
// adds rel=nofollow.
func Links() *PolicyFactory { return links }

// integerAttributePolicy allows a whole number, truncating a decimal value to
// its integer part.
var integerAttributePolicy = NewAttributePolicy(
	func(elementName, attributeName, value string) (string, bool) {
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
	})

// idListAttributePolicy allows a list of identifiers separated by spaces, as
// the headers attribute takes.
var idListAttributePolicy = NewAttributePolicy(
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

// tables allows tables and the attributes that lay them out.
var tables = mustFactory(NewPolicyBuilder().
	AllowStandardURLProtocols().
	AllowElements(
		"table", "tr", "td", "th",
		"colgroup", "caption", "col",
		"thead", "tbody", "tfoot").
	AllowAttributes("summary").OnElements("table").
	AllowAttributes("align", "valign").
	OnElements("table", "tr", "td", "th",
		"colgroup", "col",
		"thead", "tbody", "tfoot").
	AllowAttributes("colspan", "rowspan").Matching(integerAttributePolicy).OnElements("td", "th").
	AllowAttributes("headers").Matching(idListAttributePolicy).OnElements("td", "th").
	AllowAttributes("scope").MatchingValues(true, "row", "col", "rowgroup", "colgroup").
	OnElements("th").
	AllowTextIn("table")) // WIDGY

// Tables is a policy that allows tables.
func Tables() *PolicyFactory { return tables }

// images allows img elements with http and https sources.
var images = mustFactory(NewPolicyBuilder().
	AllowURLProtocols("http", "https").AllowElements("img").
	AllowAttributes("alt", "src").OnElements("img").
	AllowAttributes("border", "height", "width").Matching(integerAttributePolicy).
	OnElements("img").
	AllowAttributes("loading").MatchingValues(true, "lazy", "eager").OnElements("img"))

// Images is a policy that allows images with http and https URLs.
func Images() *PolicyFactory { return images }
