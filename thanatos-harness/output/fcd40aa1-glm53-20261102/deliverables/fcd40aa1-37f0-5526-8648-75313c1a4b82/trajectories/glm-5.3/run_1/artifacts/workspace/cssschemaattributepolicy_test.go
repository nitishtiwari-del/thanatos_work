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
// A PARTICULAR PURPOSE ARE DISCLAIMED.  IN NO EVENT SHALL THE COPYRIGHT
// OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
// SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
// LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
// DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
// THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
// (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
// OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

package htmlsanitizer

import (
	"strings"
	"testing"
)

// cssSchemaForNames builds a schema from the named built-in properties, for
// the few schemas the tests need.
func cssSchemaForNames(t *testing.T, names ...string) *cssSchema {
	t.Helper()
	s, err := cssSchemaWithProperties(names)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var cssAttrTextSchemaNames = []string{"color", "background-color"}
var cssAttrBoxSchemaNames = []string{"width", "height"}
var cssAttrImageSchemaNames = []string{"background-image", "background-position"}

// TestCssSchemaAttrDifferentSchemasOnDifferentElements is the motivating use
// case from issue #381: a schema per element.
func TestCssSchemaAttrDifferentSchemasOnDifferentElements(t *testing.T) {
	text := cssSchemaForNames(t, cssAttrTextSchemaNames...)
	box := cssSchemaForNames(t, cssAttrBoxSchemaNames...)
	policy := NewHtmlPolicyBuilder().
		AllowElements("span", "div").
		AllowAttributes("style").
		Matching(text.toAttributePolicy()).
		OnElements("span").
		AllowAttributes("style").
		Matching(box.toAttributePolicy()).
		OnElements("div").
		ToFactory()

	if got, want := policy.Sanitize("<span style=\"color: red; width: 10px\">x</span>"),
		"<span style=\"color:red\">x</span>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize("<div style=\"color: red; width: 10px\">x</div>"),
		"<div style=\"width:10px\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestCssSchemaAttrStyleDroppedEntirelyWhenNothingSurvives checks that a
// property allowed on one element does not leak onto an element whose own
// schema omits it, and a style attribute left with nothing goes away.
func TestCssSchemaAttrStyleDroppedEntirelyWhenNothingSurvives(t *testing.T) {
	box := cssSchemaForNames(t, cssAttrBoxSchemaNames...)
	policy := NewHtmlPolicyBuilder().
		AllowElements("span", "div").
		AllowAttributes("style").
		Matching(box.toAttributePolicy()).
		OnElements("div").
		ToFactory()

	if got, want := policy.Sanitize("<div style=\"color: red\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// No policy at all for style on span, so it is not allowed there, and a
	// span with no attributes is elided by default.
	if got, want := policy.Sanitize("<span style=\"width: 10px\">x</span>"),
		"x"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestCssSchemaAttrUrlsDroppedByDefault checks that the no-arg factory is not
// wired to any URL policy, so it drops URLs.
func TestCssSchemaAttrUrlsDroppedByDefault(t *testing.T) {
	image := cssSchemaForNames(t, cssAttrImageSchemaNames...)
	policy := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowStandardUrlProtocols().
		AllowAttributes("style").
		Matching(image.toAttributePolicy()).
		OnElements("div").
		ToFactory()

	// The url() token goes, and with it the only value of the property.
	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(http://example.com/i.png)\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// Surviving values of an allowed property are kept.
	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(http://example.com/i.png);"+
			" background-position: left\">x</div>"),
		"<div style=\"background-position:left\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestCssSchemaAttrUrlRewriterHonored checks that the caller's rewriter sees
// the URL and decides.
func TestCssSchemaAttrUrlRewriterHonored(t *testing.T) {
	image := cssSchemaForNames(t, cssAttrImageSchemaNames...)
	rewriter := cssUrlRewriterFunc(func(url string) (string, bool) {
		if strings.HasPrefix(url, "http://example.com/") {
			return url + "?vetted", true
		}
		return "", false
	})
	policy := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").
		Matching(image.toAttributePolicyWithRewriter(rewriter)).
		OnElements("div").
		ToFactory()

	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(http://example.com/i.png)\">x</div>"),
		"<div style=\"background-image:url(&#39;"+
			"http://example.com/i.png?vetted&#39;)\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// Returning not-ok drops the URL.
	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(http://evil.example/i.png)\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

func TestCssSchemaAttrCssEscapedQuoteStaysInsideUrl(t *testing.T) {
	image := cssSchemaForNames(t, cssAttrImageSchemaNames...)
	urlPolicy := newFilterUrlByProtocolAttributePolicy([]string{"https"})
	policy := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").
		Matching(image.toAttributePolicyWithRewriter(cssUrlRewriterFunc(
			func(url string) (string, bool) {
				return urlPolicy.apply("img", "src", url)
			}))).
		OnElements("div").
		ToFactory()

	sanitized := policy.Sanitize(
		"<div style=\"background-image:url('https://example.com/i\\27)" +
			";color:red;x:(')\">x</div>")
	if got, want := sanitized,
		"<div style=\"background-image:url(&#39;"+
			"https://example.com/i%27%29;color:red;x:%28&#39;)\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got := policy.Sanitize(sanitized); got != sanitized {
		t.Errorf("sanitize = %q, want %q", got, sanitized)
	}
}

func TestCssSchemaAttrUrlRewriterOutputIsCssEncoded(t *testing.T) {
	image := cssSchemaForNames(t, cssAttrImageSchemaNames...)
	policy := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").
		Matching(image.toAttributePolicyWithRewriter(cssUrlRewriterFunc(
			func(url string) (string, bool) {
				return "https://example.com/a'\\\r\n b", true
			}))).
		OnElements("div").
		ToFactory()

	if got, want := policy.Sanitize(
		"<div style=\"background-image:url(https://example.com/i.png)\">x</div>"),
		"<div style=\"background-image:url(&#39;"+
			"https://example.com/a%27%5c%0d%0a%20b&#39;)\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestCssSchemaAttrJoinsWithGlobalAllowStyling checks that a per-element schema
// and a global allowStyling schema join to the intersection of the two, on that
// element only.  Joining narrows, as it does for every other attribute policy,
// so attaching a per-element schema restricts that element rather than granting
// it extra properties.
func TestCssSchemaAttrJoinsWithGlobalAllowStyling(t *testing.T) {
	text := cssSchemaForNames(t, cssAttrTextSchemaNames...)
	box := cssSchemaForNames(t, cssAttrBoxSchemaNames...)
	policy := NewHtmlPolicyBuilder().
		AllowElements("span", "div").
		AllowStylingWithSchema(&CssSchema{schema: box}).
		AllowAttributes("style").
		Matching(text.toAttributePolicy()).
		OnElements("span").
		ToFactory()

	// TEXT_SCHEMA and BOX_SCHEMA have no property in common, so a span that
	// is subject to both keeps no style at all -- and a span left with no
	// attributes is dropped, since span is skipped when it is empty.
	if got, want := policy.Sanitize("<span style=\"color: red; width: 10px\">x</span>"),
		"x"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// Other elements see the global schema alone.
	if got, want := policy.Sanitize("<div style=\"color: red; width: 10px\">x</div>"),
		"<div style=\"width:10px\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}

	// Where the two schemas do overlap, the shared property survives.
	overlapping := NewHtmlPolicyBuilder().
		AllowElements("span").
		AllowStylingWithSchema(&CssSchema{schema: cssSchemaForNames(t, "color", "width")}).
		AllowAttributes("style").
		Matching(cssSchemaForNames(t, "color").toAttributePolicy()).
		OnElements("span").
		ToFactory()
	if got, want := overlapping.Sanitize("<span style=\"color: red; width: 10px\">x</span>"),
		"<span style=\"color:red\">x</span>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestCssSchemaAttrJoiningDoesNotWidenUrlPolicy checks that joining intersects
// the schemas and runs both URL rewriters in turn, so a URL-dropping
// per-element policy is not widened by a permissive global one.
func TestCssSchemaAttrJoiningDoesNotWidenUrlPolicy(t *testing.T) {
	image := cssSchemaForNames(t, cssAttrImageSchemaNames...)
	policy := NewHtmlPolicyBuilder().
		AllowElements("p", "div").
		AllowStandardUrlProtocols().
		AllowStylingWithSchema(&CssSchema{schema: image}).
		AllowUrlsInStyles(IdentityAttributePolicy()).
		AllowAttributes("style").
		Matching(image.toAttributePolicy()).
		OnElements("div").
		ToFactory()

	// The global policy alone still lets the URL through.
	if got, want := policy.Sanitize(
		"<p style=\"background-image: url(http://example.com/i.png)\">x</p>"),
		"<p style=\"background-image:url(&#39;http://example.com/i.png&#39;)\">x</p>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	// On div, the per-element policy's veto wins.
	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(http://example.com/i.png)\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestCssSchemaAttrCallerRewriterNeverSeesADroppedUrl checks that a rewriter
// signals "dropped" by returning false, which is not a URL, so a joined rewriter
// is never handed one.
func TestCssSchemaAttrCallerRewriterNeverSeesADroppedUrl(t *testing.T) {
	image := cssSchemaForNames(t, cssAttrImageSchemaNames...)
	rewriter := cssUrlRewriterFunc(func(url string) (string, bool) {
		// A dropped URL never gets this far: this port has no null to hand
		// over, and the join runs the global guard's veto before it.
		return url, strings.HasPrefix(url, "http://")
	})
	policy := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowStandardUrlProtocols().
		// No allowUrlsInStyles, so the global guard vetoes every URL.
		AllowStylingWithSchema(&CssSchema{schema: image}).
		AllowAttributes("style").
		Matching(image.toAttributePolicyWithRewriter(rewriter)).
		OnElements("div").
		ToFactory()

	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(http://example.com/i.png)\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestCssSchemaAttrReusingFilterUrlByProtocol is the javadoc's recipe for
// reusing the library's own protocol filter.
func TestCssSchemaAttrReusingFilterUrlByProtocol(t *testing.T) {
	image := cssSchemaForNames(t, cssAttrImageSchemaNames...)
	urlPolicy := newFilterUrlByProtocolAttributePolicy([]string{"https", "mailto"})
	policy := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").
		Matching(image.toAttributePolicyWithRewriter(cssUrlRewriterFunc(
			func(url string) (string, bool) {
				return urlPolicy.apply("img", "src", url)
			}))).
		OnElements("div").
		ToFactory()

	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(https://example.com/i.png)\">x</div>"),
		"<div style=\"background-image:url(&#39;"+
			"https://example.com/i.png&#39;)\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(http://example.com/i.png)\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestCssSchemaAttrJoinedRewritersRunInTurn checks that joined rewriters run in
// turn, each seeing the previous one's output.
func TestCssSchemaAttrJoinedRewritersRunInTurn(t *testing.T) {
	image := cssSchemaForNames(t, cssAttrImageSchemaNames...)
	rewriter := cssUrlRewriterFunc(func(url string) (string, bool) {
		return url + "?vetted", true
	})
	policy := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowStandardUrlProtocols().
		AllowStylingWithSchema(&CssSchema{schema: image}).
		AllowUrlsInStyles(IdentityAttributePolicy()).
		AllowAttributes("style").
		Matching(image.toAttributePolicyWithRewriter(rewriter)).
		OnElements("div").
		ToFactory()

	// The caller's rewrite survives, and the global protocol policy still
	// gets to veto what comes out of it.
	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(http://example.com/i.png)\">x</div>"),
		"<div style=\"background-image:url(&#39;"+
			"http://example.com/i.png?vetted&#39;)\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
	if got, want := policy.Sanitize(
		"<div style=\"background-image: url(javascript:alert%281%29)\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}
