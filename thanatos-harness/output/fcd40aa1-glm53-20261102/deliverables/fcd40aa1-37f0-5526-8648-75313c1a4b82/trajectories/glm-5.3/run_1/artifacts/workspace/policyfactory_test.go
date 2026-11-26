// Copyright (c) 2019, Mike Samuel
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
// HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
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

// pfLinks is links, with the given protocols allowed.
func pfLinks(protocols ...string) *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowUrlProtocols(protocols...).
		ToFactory()
}

// pfRelativeOnlyLinks is links whose hrefs must have neither a protocol nor an
// authority.
func pfRelativeOnlyLinks() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowOnlyRelativeUrls().
		ToFactory()
}

// pfImages is images with src and srcset, with the given protocols allowed.
func pfImages(protocols ...string) *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("src", "srcset").OnElements("img").
		AllowUrlProtocols(protocols...).
		ToFactory()
}

// pfRelativeOnlyImages is images whose src and srcset URLs must be relative.
func pfRelativeOnlyImages() *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("src", "srcset").OnElements("img").
		AllowOnlyRelativeUrls().
		ToFactory()
}

// pfStyled is styled divs that allow URLs in styles, with the given protocols
// allowed.
func pfStyled(schema *CssSchema, protocols ...string) *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(schema).
		AllowUrlsInStyles(IdentityAttributePolicy()).
		AllowUrlProtocols(protocols...).
		ToFactory()
}

// pfRelativeOnlyStyled is styled divs whose CSS URLs must be relative.
func pfRelativeOnlyStyled(schema *CssSchema) *PolicyFactory {
	return NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(schema).
		AllowUrlsInStyles(IdentityAttributePolicy()).
		AllowOnlyRelativeUrls().
		ToFactory()
}

func pfSchemaFor(t *testing.T, names ...string) *CssSchema {
	t.Helper()
	s, err := CssSchemaWithProperties(names)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestPolicyFactoryAndIntersectsCssSchemas is issue #423: and is documented to
// intersect policies where they overlap.  For the style attribute it used to
// union the CSS schemas, so combining two factories allowed properties that
// neither one allowed on its own.
func TestPolicyFactoryAndIntersectsCssSchemas(t *testing.T) {
	css := "color: red; width: 10px"
	html := "<div style=\"" + css + "\">x</div>"

	colorOnly := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(pfSchemaFor(t, "color")).
		ToFactory()
	widthOnly := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(pfSchemaFor(t, "width")).
		ToFactory()
	both := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(pfSchemaFor(t, "color", "width")).
		ToFactory()

	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"colorOnly", "<div style=\"color:red\">x</div>", colorOnly},
		{"widthOnly", "<div style=\"width:10px\">x</div>", widthOnly},
		{"colorOnly.and(widthOnly)", "<div>x</div>", colorOnly.And(widthOnly)},
		{"widthOnly.and(colorOnly)", "<div>x</div>", widthOnly.And(colorOnly)},
		{"both.and(colorOnly)", "<div style=\"color:red\">x</div>", both.And(colorOnly)},
		{"colorOnly.and(both)", "<div style=\"color:red\">x</div>", colorOnly.And(both)},
	} {
		if got := c.factory.Sanitize(html); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestPolicyFactoryTwoAllowStylingCallsStillAccumulate checks that two
// allowStyling calls on one builder still accumulate: the builder unions them
// into a single schema before any joining happens, so making the join narrow
// does not change this.
func TestPolicyFactoryTwoAllowStylingCallsStillAccumulate(t *testing.T) {
	p := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(pfSchemaFor(t, "color")).
		AllowStylingWithSchema(pfSchemaFor(t, "width")).
		ToFactory()
	if got, want := p.Sanitize("<div style=\"color: red; width: 10px\">x</div>"),
		"<div style=\"color:red;width:10px\">x</div>"; got != want {
		t.Errorf("sanitize = %q, want %q", got, want)
	}
}

// TestPolicyFactoryAndDefaultUrlProtocolGuardYieldsToAnAllowlist is issue #204:
// a builder that never allowed a URL protocol guards its URL attributes with a
// default that rejects every absolute URL.  Joined with a factory that did
// allow some, that default used to be intersected as though it were a policy, so
// the combination rejected the protocols the other factory allowed, in either
// order.  The default now yields to an allowlist.
func TestPolicyFactoryAndDefaultUrlProtocolGuardYieldsToAnAllowlist(t *testing.T) {
	links := strings.Join([]string{
		"<a href='http://example.com/'>http</a>",
		"<a href='HTTP://example.com/'>HTTP</a>",
		"<a href='https://example.com/'>https</a>",
		"<a href='//example.com/'>scheme-relative</a>",
		"<a href='/local'>relative</a>",
		"<a href='javascript:alert(1)'>js</a>",
		"<a href='jAvAsCrIpT:alert(1)'>JS</a>",
		"<a href='\tjavascript:alert(1)'>tab js</a>",
		"<a href='java&#9;script:alert(1)'>split js</a>",
		"<a href='data:text/html,x'>data</a>",
		"<a href='vbscript:x'>vbs</a>",
	}, "\n")
	relativeOnly := strings.Join([]string{
		"http",
		"HTTP",
		"https",
		"scheme-relative",
		"<a href=\"/local\">relative</a>",
		"js",
		"JS",
		"tab js",
		"split js",
		"data",
		"vbs",
	}, "\n")
	httpOnly := strings.Join([]string{
		"<a href=\"http://example.com/\">http</a>",
		"<a href=\"HTTP://example.com/\">HTTP</a>",
		"https",
		"scheme-relative",
		"<a href=\"/local\">relative</a>",
		"js",
		"JS",
		"tab js",
		"split js",
		"data",
		"vbs",
	}, "\n")

	noProtocols := pfLinks()
	http := pfLinks("http")
	disallowedBackToDefault := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowUrlProtocols("http").
		DisallowUrlProtocols("http").
		ToFactory()

	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"noProtocols", relativeOnly, noProtocols},
		{"disallowedBackToDefault", relativeOnly, disallowedBackToDefault},
		{"http", httpOnly, http},
		{"noProtocols.and(http)", httpOnly, noProtocols.And(http)},
		{"http.and(noProtocols)", httpOnly, http.And(noProtocols)},
		{"disallowedBackToDefault.and(http)", httpOnly, disallowedBackToDefault.And(http)},
		{"http.and(disallowedBackToDefault)", httpOnly, http.And(disallowedBackToDefault)},
	} {
		if got := c.factory.Sanitize(links); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestPolicyFactoryAndExplicitRelativeOnlyUrlGuardIntersectsAnAllowlist is
// issue #453: a caller can choose an explicit empty protocol allowlist when a
// factory must keep allowing only relative URLs after and combines it with a
// factory that allows protocols.  The restriction is independent of operand
// grouping and of calls to allowUrlProtocols on the same builder.
func TestPolicyFactoryAndExplicitRelativeOnlyUrlGuardIntersectsAnAllowlist(t *testing.T) {
	links := strings.Join([]string{
		"<a href='http://example.com/'>http</a>",
		"<a href='HTTPS://example.com/'>https</a>",
		"<a href='//example.com/'>scheme-relative</a>",
		"<a href='/local'>root-relative</a>",
		"<a href='child'>path-relative</a>",
		"<a href='?q=1'>query</a>",
		"<a href='#fragment'>fragment</a>",
		"<a href='jAvAsCrIpT:alert(1)'>js</a>",
		"<a href='java&#9;script:alert(1)'>split js</a>",
		"<a href='data:text/html,x'>data</a>",
	}, "\n")
	expected := strings.Join([]string{
		"http",
		"https",
		"scheme-relative",
		"<a href=\"/local\">root-relative</a>",
		"<a href=\"child\">path-relative</a>",
		"<a href=\"?q&#61;1\">query</a>",
		"<a href=\"#fragment\">fragment</a>",
		"js",
		"split js",
		"data",
	}, "\n")

	relativeOnly := pfRelativeOnlyLinks()
	defaultGuard := pfLinks()
	web := pfLinks("http", "https")

	for _, c := range []struct {
		name    string
		factory *PolicyFactory
	}{
		{"relativeOnly", relativeOnly},
		{"relativeOnly.and(web)", relativeOnly.And(web)},
		{"web.and(relativeOnly)", web.And(relativeOnly)},
		{"defaultGuard.and(relativeOnly).and(web)", defaultGuard.And(relativeOnly).And(web)},
		{"defaultGuard.and(relativeOnly.and(web))", defaultGuard.And(relativeOnly.And(web))},
	} {
		if got := c.factory.Sanitize(links); got != expected {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, expected)
		}
	}

	relativeThenWeb := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowOnlyRelativeUrls().
		AllowUrlProtocols("http", "https").
		ToFactory()
	webThenRelative := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").OnElements("a").
		AllowUrlProtocols("http", "https").
		AllowOnlyRelativeUrls().
		ToFactory()
	for _, c := range []struct {
		name    string
		factory *PolicyFactory
	}{
		{"relativeThenWeb", relativeThenWeb},
		{"webThenRelative", webThenRelative},
	} {
		if got := c.factory.Sanitize(links); got != expected {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, expected)
		}
	}
}

// TestPolicyFactoryRelativeOnlyRejectsBrowserAuthoritySpellings: browsers
// resolving against an HTTP(S) page treat a backslash as a slash, so each pair
// below introduces an authority.  The relative-only and default empty guards
// reject every spelling, including after entity decoding, while a policy that
// allows both web protocols may keep them.
func TestPolicyFactoryRelativeOnlyRejectsBrowserAuthoritySpellings(t *testing.T) {
	authoritySpellings := [][2]string{
		{"//evil.example/path", "//evil.example/path"},
		{"/\\evil.example/path", "/\\evil.example/path"},
		{"\\/evil.example/path", "\\/evil.example/path"},
		{"\\\\evil.example/path", "\\\\evil.example/path"},
		{"&#47;&#47;evil.example/path", "//evil.example/path"},
		{"&#47;&#92;evil.example/path", "/\\evil.example/path"},
		{"&#92;&#47;evil.example/path", "\\/evil.example/path"},
		{"&#92;&#92;evil.example/path", "\\\\evil.example/path"},
	}
	defaultGuard := pfLinks()
	relativeOnly := pfRelativeOnlyLinks()
	httpOnly := pfLinks("http")
	mailtoOnly := pfLinks("mailto")
	web := pfLinks("http", "https")
	relativeAndWeb := relativeOnly.And(web)
	webAndRelative := web.And(relativeOnly)

	for _, spelling := range authoritySpellings {
		html := "<a href='" + spelling[0] + "'>external</a>"
		webAllowed := "<a href=\"" + spelling[1] + "\">external</a>"
		for _, c := range []struct {
			name, want string
			factory    *PolicyFactory
		}{
			{"defaultGuard", "external", defaultGuard},
			{"relativeOnly", "external", relativeOnly},
			{"httpOnly", "external", httpOnly},
			{"mailtoOnly", "external", mailtoOnly},
			{"relativeAndWeb", "external", relativeAndWeb},
			{"webAndRelative", "external", webAndRelative},
			{"web", webAllowed, web},
		} {
			if got := c.factory.Sanitize(html); got != c.want {
				t.Errorf("%s: sanitize(%q) = %q, want %q", c.name, spelling[0], got, c.want)
			}
		}
	}
}

// TestPolicyFactoryRelativeOnlyDoesNotReachAttributesOnlyTheOtherFactoryAllows:
// the relative-only restriction reaches only the URL attributes its builder
// allows.  and unions grants, so an attribute that only the other factory allows
// keeps that factory's protocols.
func TestPolicyFactoryRelativeOnlyDoesNotReachAttributesOnlyTheOtherFactoryAllows(t *testing.T) {
	html := "<a href='https://example.com/'>abs</a>" +
		"<a href='/local'>rel</a>" +
		"<img src='https://example.com/a.png'" +
		" srcset='//example.com/b.png 2x'>"
	expected := "abs<a href=\"/local\">rel</a>" +
		"<img src=\"https://example.com/a.png\"" +
		" srcset=\"//example.com/b.png 2x\" />"

	relativeLinks := pfRelativeOnlyLinks()
	webImages := pfImages("http", "https")

	for _, c := range []struct {
		name    string
		factory *PolicyFactory
	}{
		{"relativeLinks.and(webImages)", relativeLinks.And(webImages)},
		{"webImages.and(relativeLinks)", webImages.And(relativeLinks)},
	} {
		if got := c.factory.Sanitize(html); got != expected {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, expected)
		}
	}
}

// TestPolicyFactoryAndOfTwoDefaultUrlProtocolGuardsAllowsNoProtocol checks that
// two factories that allowed no protocol still allow none together.
func TestPolicyFactoryAndOfTwoDefaultUrlProtocolGuardsAllowsNoProtocol(t *testing.T) {
	noProtocols := pfLinks()
	noProtocolsWithTitle := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href", "title").OnElements("a").
		ToFactory()
	links := strings.Join([]string{
		"<a href='http://example.com/' title='t'>http</a>",
		"<a href='/local' title='t'>relative</a>",
	}, "\n")
	expected := strings.Join([]string{
		"<a title=\"t\">http</a>",
		"<a href=\"/local\" title=\"t\">relative</a>",
	}, "\n")

	for _, c := range []struct {
		name    string
		factory *PolicyFactory
	}{
		{"noProtocols.and(noProtocolsWithTitle)", noProtocols.And(noProtocolsWithTitle)},
		{"noProtocolsWithTitle.and(noProtocols)", noProtocolsWithTitle.And(noProtocols)},
	} {
		if got := c.factory.Sanitize(links); got != expected {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, expected)
		}
	}
}

// TestPolicyFactoryAndIntersectsUrlProtocolAllowlists: two allowlists
// intersect, as and documents.  An empty intersection is an allowlist too, not
// the default, so it does not yield to a third factory: the same factories
// allow the same URLs however they are grouped.
func TestPolicyFactoryAndIntersectsUrlProtocolAllowlists(t *testing.T) {
	http := pfLinks("http")
	https := pfLinks("https")
	both := pfLinks("http", "https")

	links := strings.Join([]string{
		"<a href='http://example.com/'>http</a>",
		"<a href='https://example.com/'>https</a>",
		"<a href='//example.com/'>scheme-relative</a>",
		"<a href='/local'>relative</a>",
		"<a href='javascript:alert(1)'>js</a>",
	}, "\n")
	bothKept := strings.Join([]string{
		"<a href=\"http://example.com/\">http</a>",
		"<a href=\"https://example.com/\">https</a>",
		"<a href=\"//example.com/\">scheme-relative</a>",
		"<a href=\"/local\">relative</a>",
		"js",
	}, "\n")
	httpKept := strings.Join([]string{
		"<a href=\"http://example.com/\">http</a>",
		"https",
		"scheme-relative",
		"<a href=\"/local\">relative</a>",
		"js",
	}, "\n")
	noneKept := strings.Join([]string{
		"http",
		"https",
		"scheme-relative",
		"<a href=\"/local\">relative</a>",
		"js",
	}, "\n")

	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"both", bothKept, both},
		{"both.and(http)", httpKept, both.And(http)},
		{"http.and(both)", httpKept, http.And(both)},
		{"http.and(https)", noneKept, http.And(https)},
		{"https.and(http)", noneKept, https.And(http)},
		{"http.and(https).and(both)", noneKept, http.And(https).And(both)},
		{"both.and(http.and(https))", noneKept, both.And(http.And(https))},
		{"http.and(both.and(https))", noneKept, http.And(both.And(https))},
		{"http.and(https).and(links())", noneKept, http.And(https).And(pfLinks())},
	} {
		if got := c.factory.Sanitize(links); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestPolicyFactoryAndLinksWithAFactoryThatRestrictsHrefButAllowedNoProtocol
// is the case that bites in practice: Sanitizers.LINKS combined with a factory
// that only meant to restrict href to a pattern, and so never mentioned
// protocols, used to lose every absolute link.
func TestPolicyFactoryAndLinksWithAFactoryThatRestrictsHrefButAllowedNoProtocol(t *testing.T) {
	exampleOnly := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").
		MatchingPattern(MustCompilePattern("(?:https?://example\\.com)?/.*")).
		OnElements("a").
		ToFactory()
	links := strings.Join([]string{
		"<a href='http://example.com/a'>example</a>",
		"<a href='https://example.com/b'>secure example</a>",
		"<a href='http://evil.example/c'>elsewhere</a>",
		"<a href='/d'>local</a>",
		"<a href='javascript:alert(1)'>js</a>",
		"<a href='mailto:x@example.com'>mail</a>",
	}, "\n")
	expected := strings.Join([]string{
		"<a href=\"http://example.com/a\" rel=\"nofollow\">example</a>",
		"<a href=\"https://example.com/b\" rel=\"nofollow\">secure example</a>",
		"elsewhere",
		"<a href=\"/d\" rel=\"nofollow\">local</a>",
		"js",
		"mail",
	}, "\n")

	if got, want := exampleOnly.Sanitize(links), strings.Join([]string{
		"example",
		"secure example",
		"elsewhere",
		"<a href=\"/d\">local</a>",
		"js",
		"mail",
	}, "\n"); got != want {
		t.Errorf("exampleOnly: sanitize = %q, want %q", got, want)
	}
	for _, c := range []struct {
		name    string
		factory *PolicyFactory
	}{
		{"Sanitizers.LINKS.and(exampleOnly)", Sanitizers.LINKS.And(exampleOnly)},
		{"exampleOnly.and(Sanitizers.LINKS)", exampleOnly.And(Sanitizers.LINKS)},
	} {
		if got := c.factory.Sanitize(links); got != expected {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, expected)
		}
	}
}

// TestPolicyFactoryAndLinksWithAGlobalHrefGrantThatAllowedNoProtocol: a global
// href grant that allowed no protocol does not veto either.
func TestPolicyFactoryAndLinksWithAGlobalHrefGrantThatAllowedNoProtocol(t *testing.T) {
	hrefAnywhere := NewHtmlPolicyBuilder().
		AllowAttributes("href").Globally().
		ToFactory()
	links := strings.Join([]string{
		"<a href='http://example.com/'>http</a>",
		"<a href='javascript:alert(1)'>js</a>",
	}, "\n")
	expected := strings.Join([]string{
		"<a href=\"http://example.com/\" rel=\"nofollow\">http</a>",
		"js",
	}, "\n")

	for _, c := range []struct {
		name    string
		factory *PolicyFactory
	}{
		{"Sanitizers.LINKS.and(hrefAnywhere)", Sanitizers.LINKS.And(hrefAnywhere)},
		{"hrefAnywhere.and(Sanitizers.LINKS)", hrefAnywhere.And(Sanitizers.LINKS)},
	} {
		if got := c.factory.Sanitize(links); got != expected {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, expected)
		}
	}
}

// TestPolicyFactoryDefaultUrlProtocolGuardDoesNotYieldToAMatchingPolicy: the
// default yields only to another builder's allowlist, never to a policy the
// author attached with matching, so a builder that allowed no protocol still
// rejects every absolute URL on its own, as the javadoc of allowUrlProtocols
// promises, even when that policy is the library's own protocol filter.  And an
// allowlist from another factory intersects with such a policy, as with any
// other.
func TestPolicyFactoryDefaultUrlProtocolGuardDoesNotYieldToAMatchingPolicy(t *testing.T) {
	httpsByMatching := NewHtmlPolicyBuilder().
		AllowElements("a").
		AllowAttributes("href").
		Matching(newFilterUrlByProtocolAttributePolicy([]string{"https"})).
		OnElements("a").
		ToFactory()
	links := strings.Join([]string{
		"<a href='https://example.com/'>https</a>",
		"<a href='/local'>relative</a>",
	}, "\n")
	relativeOnly := strings.Join([]string{
		"https",
		"<a href=\"/local\">relative</a>",
	}, "\n")

	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"httpsByMatching", relativeOnly, httpsByMatching},
		{"httpsByMatching.and(links())", relativeOnly, httpsByMatching.And(pfLinks())},
		{"links().and(httpsByMatching)", relativeOnly, pfLinks().And(httpsByMatching)},
		{"httpsByMatching.and(links(\"http\"))", relativeOnly, httpsByMatching.And(pfLinks("http"))},
		{"httpsByMatching.and(links(\"https\"))", strings.Join([]string{
			"<a href=\"https://example.com/\">https</a>",
			"<a href=\"/local\">relative</a>",
		}, "\n"), httpsByMatching.And(pfLinks("https"))},
	} {
		if got := c.factory.Sanitize(links); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestPolicyFactoryAndDefaultUrlProtocolGuardYieldsInSrcset is the same for
// srcset, whose guard wraps the protocol guard.
func TestPolicyFactoryAndDefaultUrlProtocolGuardYieldsInSrcset(t *testing.T) {
	noProtocols := pfImages()
	http := pfImages("http")
	relativeOnly := pfRelativeOnlyImages()
	img := "<img src='http://example.com/a.png'" +
		" srcset='http://example.com/a.png 1x, javascript:alert(1) 2x," +
		" /b.png 3x, //example.com/c.png 4x," +
		" /\\example.com/d.png 5x, \\/example.com/e.png 6x," +
		" \\\\example.com/f.png 7x'>"
	httpKept := "<img src=\"http://example.com/a.png\"" +
		" srcset=\"http://example.com/a.png 1x , /b.png 3x\" />"
	relativeKept := "<img srcset=\"/b.png 3x\" />"

	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"noProtocols", relativeKept, noProtocols},
		{"http", httpKept, http},
		{"noProtocols.and(http)", httpKept, noProtocols.And(http)},
		{"http.and(noProtocols)", httpKept, http.And(noProtocols)},
		{"relativeOnly", relativeKept, relativeOnly},
		{"relativeOnly.and(http)", relativeKept, relativeOnly.And(http)},
		{"http.and(relativeOnly)", relativeKept, http.And(relativeOnly)},
	} {
		if got := c.factory.Sanitize(img); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestPolicyFactoryAndExplicitRelativeOnlyUrlGuardIntersectsInStyles: the
// explicit empty allowlist also survives joining inside CSS url().
func TestPolicyFactoryAndExplicitRelativeOnlyUrlGuardIntersectsInStyles(t *testing.T) {
	images := pfSchemaFor(t, "background-image")
	noProtocols := pfStyled(images)
	relativeOnly := pfRelativeOnlyStyled(images)
	web := pfStyled(images, "http", "https")
	divs :=
		"<div style=\"background-image: url(https://example.com/i.png)\">" +
			"https</div>" +
			"<div style=\"background-image: url(//example.com/i.png)\">" +
			"scheme-relative</div>" +
			"<div style=\"background-image: url(/local.png)\">relative</div>" +
			"<div style=\"background-image: url(javascript:alert%281%29)\">" +
			"js</div>"
	expected :=
		"<div>https</div>" +
			"<div>scheme-relative</div>" +
			"<div style=\"background-image:url(&#39;/local.png&#39;)\">" +
			"relative</div>" +
			"<div>js</div>"

	for _, c := range []struct {
		name    string
		factory *PolicyFactory
	}{
		{"relativeOnly", relativeOnly},
		{"relativeOnly.and(web)", relativeOnly.And(web)},
		{"web.and(relativeOnly)", web.And(relativeOnly)},
		{"noProtocols.and(relativeOnly).and(web)", noProtocols.And(relativeOnly).And(web)},
		{"noProtocols.and(relativeOnly.and(web))", noProtocols.And(relativeOnly.And(web))},
	} {
		if got := c.factory.Sanitize(divs); got != expected {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, expected)
		}
	}

	rewritesToAuthority := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(images).
		AllowUrlsInStyles(FuncAttributePolicy(
			func(elementName, attributeName, url string) (string, bool) {
				return "\\\\evil.example/i.png", true
			})).
		AllowOnlyRelativeUrls().
		ToFactory()
	if got, want := rewritesToAuthority.Sanitize(
		"<div style=\"background-image:url(/local.png)\">x</div>"),
		"<div>x</div>"; got != want {
		t.Errorf("rewritesToAuthority: sanitize = %q, want %q", got, want)
	}
}

// TestPolicyFactoryAndDefaultUrlProtocolGuardYieldsInStyles is and for url() in
// style, whose rewriter wraps the protocol guard, between factories that both
// allowed URLs in styles.  A rewriter from CssSchema.toAttributePolicy is a
// policy of the author's, and takes part however the factories are grouped, as
// does the policy given to allowUrlsInStyles, which the default does not yield
// to.
func TestPolicyFactoryAndDefaultUrlProtocolGuardYieldsInStyles(t *testing.T) {
	images := pfSchemaFor(t, "background-image")
	noProtocols := pfStyled(images)
	https := pfStyled(images, "https")
	divs :=
		"<div style=\"background-image: url(https://example.com/i.png)\">" +
			"x</div>" +
			"<div style=\"background-image: url(javascript:alert%281%29)\">" +
			"y</div>"
	httpsKept :=
		"<div style=\"background-image:url(" +
			"&#39;https://example.com/i.png&#39;)\">" +
			"x</div><div>y</div>"

	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"noProtocols", "<div>x</div><div>y</div>", noProtocols},
		{"https", httpsKept, https},
		{"noProtocols.and(https)", httpsKept, noProtocols.And(https)},
		{"https.and(noProtocols)", httpsKept, https.And(noProtocols)},
	} {
		if got := c.factory.Sanitize(divs); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}

	vetted := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").
		Matching(cssSchemaAttrPolicyFor(t, images, cssUrlRewriterFunc(
			func(url string) (string, bool) {
				return url + "?vetted", true
			}))).
		OnElements("div").
		ToFactory()
	vettedKept :=
		"<div style=\"background-image:url(" +
			"&#39;https://example.com/i.png?vetted&#39;)\">" +
			"x</div><div>y</div>"
	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"noProtocols.and(vetted)", "<div>x</div><div>y</div>", noProtocols.And(vetted)},
		{"noProtocols.and(vetted).and(https)", vettedKept, noProtocols.And(vetted).And(https)},
		{"noProtocols.and(vetted.and(https))", vettedKept, noProtocols.And(vetted.And(https))},
		{"vetted.and(https).and(noProtocols)", vettedKept, vetted.And(https).And(noProtocols)},
		{"https.and(noProtocols.and(vetted))", vettedKept, https.And(noProtocols.And(vetted))},
	} {
		if got := c.factory.Sanitize(divs); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}

	httpsInStylesOnly := NewHtmlPolicyBuilder().
		AllowElements("div").
		AllowAttributes("style").OnElements("div").
		AllowStylingWithSchema(images).
		AllowUrlsInStyles(newFilterUrlByProtocolAttributePolicy([]string{"https"})).
		ToFactory()
	for _, c := range []struct {
		name, want string
		factory    *PolicyFactory
	}{
		{"httpsInStylesOnly", "<div>x</div><div>y</div>", httpsInStylesOnly},
		{"httpsInStylesOnly.and(noProtocols)", "<div>x</div><div>y</div>",
			httpsInStylesOnly.And(noProtocols)},
		{"httpsInStylesOnly.and(https)", httpsKept, httpsInStylesOnly.And(https)},
	} {
		if got := c.factory.Sanitize(divs); got != c.want {
			t.Errorf("%s: sanitize = %q, want %q", c.name, got, c.want)
		}
	}
}

// cssSchemaAttrPolicyFor builds the attribute policy of a schema with a URL
// rewriter, as the original's CssSchema.toAttributePolicy(Function) does.
func cssSchemaAttrPolicyFor(t *testing.T, schema *CssSchema, rewriter cssUrlRewriter) attributePolicy {
	t.Helper()
	return schema.schema.toAttributePolicyWithRewriter(rewriter)
}

// pfLogListener collects the listener calls, as the original's test does with a
// StringBuilder, so a mismatch shows the events in order.
type pfLogListener struct {
	context interface{}
	log     strings.Builder
}

func (l *pfLogListener) DiscardedTag(context interface{}, elementName string) {
	if context != l.context {
		l.log.WriteString("unexpected context\n")
	}
	l.log.WriteString("discardedTag " + elementName + "\n")
}

func (l *pfLogListener) DiscardedAttributes(context interface{}, tagName string, attributeNames []string) {
	if context != l.context {
		l.log.WriteString("unexpected context\n")
	}
	l.log.WriteString("discardedAttributes " + tagName + ", [" + strings.Join(attributeNames, ", ") + "]\n")
}

func (l *pfLogListener) DiscardedAttribute(context interface{}, tagName, attributeName, attributeValue string) {
}

func (l *pfLogListener) DiscardedText(context interface{}, elementName, text string) {
}

// substringFilter filters a srcset value to the parts that hold substr, as the
// original's test policy does.
type substringFilter struct{ substr string }

func (f substringFilter) apply(elementName, attributeName, value string) (string, bool) {
	var outParts []string
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if strings.Contains(part, f.substr) {
			outParts = append(outParts, part)
		}
	}
	return strings.Join(outParts, " , "), true
}

// TestPolicyFactoryAnd checks that and intersects srcset filters, reports the
// dropped attributes to the listener, and threads the context through joined
// policies.  The original also checks that an Appendable that throws an
// IOException on every '!' hands it to the renderer's ioHandler, so the '!' at
// the end of its output never reaches the output it collects; this port renders
// to a strings.Builder, whose writes cannot fail, so the trailing text is kept
// and the ioHandler has no counterpart.
func TestPolicyFactoryAnd(t *testing.T) {
	// Filters srcset to only contain URLs with the substring "foo"
	f := NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("srcset").
		Matching(substringFilter{"foo"}).
		Globally().
		AllowStandardUrlProtocols().
		ToFactory()
	// Filters srcset to only contain URLs with the substring "bar"
	g := NewHtmlPolicyBuilder().
		AllowElements("img").
		AllowAttributes("srcset").
		Matching(substringFilter{"bar"}).
		Globally().
		AllowStandardUrlProtocols().
		ToFactory()

	// The javascript URL will be allowed if the extra policies are not
	// preserved.
	html := "<img" +
		" srcset=\"/foo.png , /bar.png , javascript:alert('foobar') , /foobar.png\"" +
		// title is not whitelisted.
		" title=Hi>!"

	factories := []*PolicyFactory{
		f,
		g,
		// Test that .and() intersects regardless of order.
		f.And(g),
		g.And(f),
	}
	expectedOutputs := []string{
		// f
		"<img srcset=\"/foo.png , /foobar.png\" />!",

		// g
		"<img srcset=\"/bar.png , /foobar.png\" />!",

		// f and g
		"<img srcset=\"/foobar.png\" />!",

		// g and f
		"<img srcset=\"/foobar.png\" />!",
	}
	expectedLogs := []string{
		// f
		"discardedAttributes img, [title]\n",

		// g
		"discardedAttributes img, [title]\n",

		// f and g
		"discardedAttributes img, [title]\n",

		// g and f
		"discardedAttributes img, [title]\n",
	}

	for i, factory := range factories {
		expectedOutput := expectedOutputs[i]
		expectedLog := expectedLogs[i]

		// A dummy value that lets us check that context is properly threaded
		// through joined policies.
		context := &struct{}{}
		// Collect events from callbacks.
		listener := &pfLogListener{context: context}
		// Collects output HTML.
		var out strings.Builder

		renderer := newHtmlStreamRenderer(&out, func(message string) {
			t.Fatalf("bad html: %s", message)
		})
		policy := factory.ApplyWithListener(renderer, listener, context)
		sanitize(html, policy)

		if out.String() != expectedOutput {
			t.Errorf("i:%d Out:\n%s\n\nwant:\n%s", i, out.String(), expectedOutput)
		}
		if listener.log.String() != expectedLog {
			t.Errorf("i:%d Log:\n%q\n\nwant:\n%q", i, listener.log.String(), expectedLog)
		}
	}
}

// pfSpanLike builds the policy for a tag-skip pairing: one of "allow",
// "disallow" or "neither" for the element the default skips when it is empty
// (span) or keeps (p).
func pfSpanLike(element, skip string) *PolicyFactory {
	b := NewHtmlPolicyBuilder().AllowElements(element)
	switch skip {
	case "allow":
		b = b.AllowWithoutAttributes(element)
	case "disallow":
		b = b.DisallowWithoutAttributes(element)
	}
	return b.ToFactory()
}

// TestPolicyFactoryHtmlTagSkipPolicy covers the eighteen pairings the original
// walks: for span, whose default is to skip a tag with no attributes, and for p,
// whose default is to keep it, each combined with a builder that allows it
// without attributes, one that disallows that, and one that says nothing.
func TestPolicyFactoryHtmlTagSkipPolicy(t *testing.T) {
	for _, c := range []struct {
		element                                      string
		beforeSkip, afterSkip, wantBefore, wantAfter string
	}{
		// Default Skip Tag (span)
		{"span", "neither", "neither", "Hi", "Hi"},
		{"span", "neither", "allow", "Hi", "<span>Hi</span>"},
		{"span", "neither", "disallow", "Hi", "Hi"},
		{"span", "allow", "neither", "<span>Hi</span>", "<span>Hi</span>"},
		{"span", "allow", "allow", "<span>Hi</span>", "<span>Hi</span>"},
		{"span", "allow", "disallow", "<span>Hi</span>", "Hi"},
		{"span", "disallow", "neither", "Hi", "Hi"},
		{"span", "disallow", "allow", "Hi", "<span>Hi</span>"},
		{"span", "disallow", "disallow", "Hi", "Hi"},
		// Not Default Skip Tag (p)
		{"p", "neither", "neither", "<p>Hi</p>", "<p>Hi</p>"},
		{"p", "neither", "allow", "<p>Hi</p>", "<p>Hi</p>"},
		{"p", "neither", "disallow", "<p>Hi</p>", "Hi"},
		{"p", "allow", "neither", "<p>Hi</p>", "<p>Hi</p>"},
		{"p", "allow", "allow", "<p>Hi</p>", "<p>Hi</p>"},
		{"p", "allow", "disallow", "<p>Hi</p>", "Hi"},
		{"p", "disallow", "neither", "Hi", "Hi"},
		{"p", "disallow", "allow", "Hi", "<p>Hi</p>"},
		{"p", "disallow", "disallow", "Hi", "Hi"},
	} {
		input := "<" + c.element + ">Hi</" + c.element + ">"
		before := pfSpanLike(c.element, c.beforeSkip)
		if got := before.Sanitize(input); got != c.wantBefore {
			t.Errorf("before(%s, %s): sanitize = %q, want %q",
				c.element, c.beforeSkip, got, c.wantBefore)
		}
		after := before.And(pfSpanLike(c.element, c.afterSkip))
		if got := after.Sanitize(input); got != c.wantAfter {
			t.Errorf("before(%s, %s).and(%s): sanitize = %q, want %q",
				c.element, c.beforeSkip, c.afterSkip, got, c.wantAfter)
		}
	}
}
