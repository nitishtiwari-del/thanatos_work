// Copyright (c) 2013, Mike Samuel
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

// cssUrlRewriter rewrites the content of a url(...) value: it returns the URL
// to use, or nothing to drop it.  It is never handed the empty string.
type cssUrlRewriter interface {
	// rewrite returns the URL to use for the one given, or ok false to drop
	// it.
	rewrite(url string) (string, bool)
}

// cssUrlRewriterFunc adapts a plain function to the cssUrlRewriter interface.
type cssUrlRewriterFunc func(url string) (string, bool)

func (f cssUrlRewriterFunc) rewrite(url string) (string, bool) {
	return f(url)
}

// stylingPolicy is a policy that tries to preserve simple CSS by white-listing
// property values and splitting combo properties into multiple more specific
// ones to reduce the attack-surface.
type stylingPolicy struct {
	cssSchema   *cssSchema
	urlRewriter cssUrlRewriter
}

func newStylingPolicy(cssSchema *cssSchema, urlRewriter cssUrlRewriter) *stylingPolicy {
	return &stylingPolicy{cssSchema: cssSchema, urlRewriter: urlRewriter}
}

func (s *stylingPolicy) apply(elementName, attributeName, value string) (string, bool) {
	// An empty result rejects the attribute, as the original's null does: a
	// style attribute whose content the schema removed carries no styling.
	css := s.sanitizeCssProperties(value)
	if css == "" {
		return "", false
	}
	return css, true
}

// cssMaxUrlLength is the longest url(...) kept in a style attribute; longer
// ones are dropped along with the property that contains them.
//
// A length limit keeps downstream code that has bounds of its own out of
// trouble, so a sanitizer is a reasonable place to impose one.  It applies to
// CSS only -- URLs in href and src are not capped.
const cssMaxUrlLength = 2048

// sanitizeCssProperties is a lossy filtering of CSS properties that allows
// textual styling that affects layout, but does not allow breaking out of a
// clipping region, absolute positioning, image loading, tab index changes, or
// code execution.
func (s *stylingPolicy) sanitizeCssProperties(style string) string {
	sanitizedCss := &stringsBuilder{}
	handler := &stylingPropertyHandler{
		policy:       s,
		sanitizedCss: sanitizedCss,
		cssProperty:  cssDisallowed,
	}
	cssParsePropertyGroup(style, handler)
	return sanitizedCss.String()
}

// stringsBuilder accumulates a string, mirroring the original's use of a
// StringBuilder, whose length can also be reset.
type stringsBuilder struct {
	buf []byte
}

func (b *stringsBuilder) String() string {
	return string(b.buf)
}

func (b *stringsBuilder) Len() int {
	return len(b.buf)
}

func (b *stringsBuilder) append(s string) {
	b.buf = append(b.buf, s...)
}

func (b *stringsBuilder) appendByte(c byte) {
	b.buf = append(b.buf, c)
}

func (b *stringsBuilder) setLength(n int) {
	b.buf = b.buf[:n]
}

// stylingPropertyHandler hears the tokens of one style attribute value and
// re-emits the ones the schema allows.
type stylingPropertyHandler struct {
	policy         *stylingPolicy
	sanitizedCss   *stringsBuilder
	cssProperty    *cssProperty
	cssProperties  []*cssProperty
	propertyStart  int
	hasTokens      bool
	inQuotedIdents bool
	lastToken      string
}

func (h *stylingPropertyHandler) emitToken(token string) {
	h.closeQuotedIdents()
	if h.hasTokens {
		h.sanitizedCss.appendByte(' ')
	}
	h.sanitizedCss.append(token)
	h.hasTokens = true
}

func (h *stylingPropertyHandler) closeQuotedIdents() {
	if h.inQuotedIdents {
		h.sanitizedCss.appendByte('\'')
		h.inQuotedIdents = false
	}
}

func (h *stylingPropertyHandler) sanitizeAndAppendUrl(urlContent string) {
	if len(urlContent) < cssMaxUrlLength {
		rewrittenUrl, ok := h.policy.urlRewriter.rewrite(urlContent)
		if ok && rewrittenUrl != "" {
			if h.hasTokens {
				h.sanitizedCss.appendByte(' ')
			}
			h.sanitizedCss.append("url('")
			h.appendCssUrlContent(rewrittenUrl)
			h.sanitizedCss.append("')")
			h.hasTokens = true
		}
	}
}

func (h *stylingPropertyHandler) appendCssUrlContent(url string) {
	// The URL rewriter may return characters that end or escape the CSS string.
	// Encode them after rewriting, before adding the delimiters.
	const hexDigits = "0123456789abcdef"
	for _, ch := range url {
		if ch == '\'' || ch == '\\' || ch <= 0x20 || ch == 0x7f {
			h.sanitizedCss.appendByte('%')
			h.sanitizedCss.appendByte(hexDigits[(ch>>4)&0xf])
			h.sanitizedCss.appendByte(hexDigits[ch&0xf])
		} else {
			h.sanitizedCss.append(string(ch))
		}
	}
}

func (h *stylingPropertyHandler) url(token string) {
	h.closeQuotedIdents()
	if h.cssProperty != nil {
		if h.cssProperty.bits&cssBitURL != 0 {
			urlContent := cssContent(stripHtmlSpaces(token[4 : len(token)-1]))
			h.sanitizeAndAppendUrl(urlContent)
		}
	}
	h.lastToken = token
}

func (h *stylingPropertyHandler) startProperty(propertyName string) {
	if h.cssProperties != nil {
		h.cssProperties = h.cssProperties[:0]
	}
	h.cssProperty = h.policy.cssSchema.forKey(propertyName)
	h.hasTokens = false
	h.propertyStart = h.sanitizedCss.Len()
	if h.sanitizedCss.Len() != 0 {
		h.sanitizedCss.appendByte(';')
	}
	h.sanitizedCss.append(propertyName)
	h.sanitizedCss.appendByte(':')
}

func (h *stylingPropertyHandler) startFunction(uncanonToken string) {
	h.closeQuotedIdents()
	h.cssProperties = append(h.cssProperties, h.cssProperty)
	token := toLowerCase(uncanonToken)
	key, ok := h.cssProperty.fnKeys[token]
	if ok {
		h.cssProperty = h.policy.cssSchema.forKey(key)
	} else {
		h.cssProperty = cssDisallowed
	}
	if h.cssProperty != cssDisallowed {
		h.emitToken(token)
	}
	h.lastToken = token
}

func (h *stylingPropertyHandler) quotedString(token string) {
	h.closeQuotedIdents()
	// The contents of a quoted string could be treated as
	// 1. a run of space-separated words, as in a font family name,
	// 2. as a URL,
	// 3. as plain text content as in a list-item bullet,
	// 4. or it could be ambiguous as when multiple bits are set.
	meaning := h.cssProperty.bits & (cssBitUnreservedWord | cssBitURL)
	if meaning&(meaning-1) == 0 { // meaning is unambiguous
		if meaning == cssBitUnreservedWord &&
			len(token) > 2 &&
			isSafeQuotedIdentifier(token, 1, len(token)-1) {
			// Emit as written: a font name is a name, not a keyword, so its
			// case matters to the reader even though CSS matches it
			// case-insensitively.
			h.emitToken(token)
		} else if meaning == cssBitURL {
			// convert to a URL token and hand-off to the appropriate method
			h.sanitizeAndAppendUrl(cssContent(token))
		}
	}
	h.lastToken = token
}

func (h *stylingPropertyHandler) quantity(token string) {
	test := cssBitQuantity
	if stringsHasPrefix(token, "-") {
		test = cssBitNegative
	}
	if h.cssProperty.bits&test != 0 ||
		// font-weight uses 100, 200, 300, etc.
		h.cssProperty.literals[token] {
		h.emitToken(token)
	}
	h.lastToken = token
}

func (h *stylingPropertyHandler) punctuation(token string) {
	h.closeQuotedIdents()
	if h.cssProperty.literals[token] {
		h.emitToken(token)
	}
	h.lastToken = token
}

// cssIdentToString is the mask of bits under which a bare word may be emitted
// as a quoted string.
const cssIdentToString = cssBitUnreservedWord | cssBitString

func (h *stylingPropertyHandler) identifier(uncanonToken string) {
	token := toLowerCase(uncanonToken)
	if h.lastToken == "!" && token == "important" {
		h.emitToken("!important")
	} else if h.cssProperty.literals[token] {
		h.emitToken(token)
	} else if h.cssProperty.bits&cssIdentToString == cssIdentToString &&
		isSafeQuotedIdentifier(uncanonToken, 0, len(uncanonToken)) {
		// Same test as the quoted path.  This path had none at all, so a bare
		// name could carry a format character -- a bidi override, say -- into
		// the output, and a name the quoted path would reject survived one
		// pass and vanished on the next.
		if !h.inQuotedIdents {
			h.inQuotedIdents = true
			if h.hasTokens {
				h.sanitizedCss.appendByte(' ')
			}
			h.sanitizedCss.appendByte('\'')
			h.hasTokens = true
		} else {
			h.sanitizedCss.appendByte(' ')
		}
		// As above: emit the name as the author wrote it.  Matching against
		// the schema is case-insensitive, but the output is a name.
		h.sanitizedCss.append(uncanonToken)
	}
	h.lastToken = token
}

func (h *stylingPropertyHandler) hash(token string) {
	h.closeQuotedIdents()
	if h.cssProperty.bits&cssBitHashValue != 0 {
		h.emitToken(toLowerCase(token))
	}
	h.lastToken = token
}

func (h *stylingPropertyHandler) endProperty() {
	if !h.hasTokens {
		h.sanitizedCss.setLength(h.propertyStart)
	} else {
		h.closeQuotedIdents()
	}
	h.lastToken = ""
}

func (h *stylingPropertyHandler) endFunction(token string) {
	if h.cssProperty != cssDisallowed {
		h.emitToken(")")
	}
	h.cssProperty = h.cssProperties[len(h.cssProperties)-1]
	h.cssProperties = h.cssProperties[:len(h.cssProperties)-1]
	h.lastToken = ")"
}

// stringsHasPrefix reports whether s starts with prefix.
func stringsHasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// isSafeQuotedIdentifier reports whether the given range of a quoted token can
// be re-emitted between single quotes without any further escaping.
//
// The original reads its input a UTF-16 code unit at a time, so a
// supplementary code point would be rejected as its two surrogate halves are;
// nothing reaches here with one, because the CSS lexer excludes it first.
//
// This is deliberately a small set.  The CSS lexer normalizes a string's
// contents, so a quote or a backslash reaches us already escaped -- 'it\27s',
// 'a\5c b' -- and re-emitting an escape verbatim would mean reasoning about
// escape parity to be sure the closing quote is still the closing quote.
// Rejecting the backslash outright avoids that question entirely, at the cost
// of dropping the rare font name that needs one.
//
// What it does allow is a letter or digit from the basic multilingual plane, a
// space, and the hyphen, underscore and period that appear in names like
// Foo_Bar and "Helvetica Neue LT Std.55 Roman".  The underscore matters in
// practice because Word emits font names containing one, and because the
// unquoted path already accepted it -- so a name would survive sanitization
// once and be dropped on the way back in.
//
// That covers Latin, Cyrillic, Greek, Han, Hangul, kana and the base letters of
// the Arabic, Hebrew, Devanagari and Thai scripts.  It does not cover a name
// carrying a combining mark -- a Devanagari matra, an Arabic diacritic, Hebrew
// niqqud, a Thai vowel sign -- nor one containing a character outside the
// basic multilingual plane, such as a CJK extension B ideograph.  Those never
// reach this test: the CSS lexer excludes them from a token before the policy
// sees it, and has always done so.  So this test is defence in depth for
// non-ASCII rather than the decisive gate, and relaxing it alone would not
// make such a name work.
func isSafeQuotedIdentifier(token string, start, end int) bool {
	for i := start; i < end; {
		ch, size := decodeRuneAt(token, i)
		if ch <= 0x20 {
			if ch != '\t' && ch != ' ' {
				return false
			}
		} else if ch < 0x80 {
			chLower := ch | 32
			if !(('0' <= chLower && chLower <= '9') ||
				('a' <= chLower && chLower <= 'z') ||
				'-' == ch || '_' == ch || '.' == ch) {
				return false
			}
		} else if !javaIsLetterOrDigit(ch) {
			// Non-ASCII font names are ordinary -- CJK families, for
			// instance -- but only letters and digits, so that a format
			// character such as a bidi override cannot ride along.
			return false
		}
		i += size
	}
	return true
}

// joinKey identifies the styling join strategy.
const stylingJoinStrategyKey = "org.owasp.html.StylingPolicy$StylingPolicyJoinStrategy"

func (s *stylingPolicy) joinKey() string {
	return stylingJoinStrategyKey
}

func (s *stylingPolicy) joinGroup(group []joinableAttributePolicy) attributePolicy {
	var cssSchema *cssSchema
	var urlPolicies []attributePolicy
	for _, p := range group {
		sp := p.(*stylingPolicy)
		// Joining narrows: a value has to satisfy every policy being joined,
		// which is how every other joined attribute policy behaves and what
		// combining policies promises.  Unioning here would let a.and(b) allow
		// properties that neither a nor b allowed on its own.
		if cssSchema == nil {
			cssSchema = sp.cssSchema
		} else {
			cssSchema, _ = cssSchemaIntersection(cssSchema, sp.cssSchema)
		}
		urlPolicies = append(urlPolicies, urlPolicyRewriterToAttributePolicy(sp.urlRewriter))
	}
	// The rewriters are joined as attribute policies rather than composed as
	// functions so that the URL protocol guards the builder put in them meet
	// and join as they do on href: a builder that allowed no protocol yields to
	// one that did, and two allowlists intersect.  A URL still has to satisfy
	// every rewriter, in the order they were joined.
	return newStylingPolicy(cssSchema, &urlPolicyRewriter{
		policy: joinAttributePolicies(urlPolicies...),
	})
}

// urlPolicyRewriter is a url rewriter that applies an attribute policy, which
// is how the builder vets the URLs in a style attribute: the policy is the join
// of the one given to allowUrlsInStyles and the protocol guard.  Keeping the
// policy reachable, rather than closing over it, lets the join strategy above
// join rewriters as attribute policies.
type urlPolicyRewriter struct {
	policy attributePolicy
}

func (r *urlPolicyRewriter) rewrite(url string) (string, bool) {
	value, ok := r.policy.apply("img", "src", url)
	return value, ok
}

// urlPolicyRewriterToAttributePolicy returns the attribute policy that vets a
// URL the way the rewriter does.
func urlPolicyRewriterToAttributePolicy(rewriter cssUrlRewriter) attributePolicy {
	if r, ok := rewriter.(*urlPolicyRewriter); ok {
		return r.policy
	}
	return &rewriterAttributePolicy{rewriter: rewriter}
}

// rewriterAttributePolicy is a caller's rewriter as an attribute policy.  A
// rewriter signals "dropped" by returning nothing or the empty string, which
// is not a URL, so the empty string becomes the refusal that stops a joined
// policy rather than being passed on to the next one.
type rewriterAttributePolicy struct {
	rewriter cssUrlRewriter
}

func (p *rewriterAttributePolicy) apply(elementName, attributeName, value string) (string, bool) {
	rewritten, ok := p.rewriter.rewrite(value)
	if !ok || rewritten == "" {
		return "", false
	}
	return rewritten, true
}

// cssRejectAllUrls drops every URL it is given.
var cssRejectAllUrls cssUrlRewriterFunc = func(url string) (string, bool) {
	return "", false
}

// cssSchemaAttributePolicy returns an attribute policy that sanitizes a style
// attribute value against this schema, dropping every url(...) value it
// contains.
//
// A policy built this way is not wired to the builder's URL protocol checks the
// way one from allowStyling is; rather than let URLs through unvetted, this
// variant drops them all.
func (s *cssSchema) toAttributePolicy() attributePolicy {
	return newStylingPolicy(s, &urlPolicyRewriter{policy: rejectAllAttributePolicyInstance})
}

// cssSchemaAttributePolicyWithRewriter returns an attribute policy that
// sanitizes a style attribute value against this schema, passing the content of
// each url(...) value through the given rewriter.
func (s *cssSchema) toAttributePolicyWithRewriter(urlRewriter cssUrlRewriter) attributePolicy {
	return newStylingPolicy(s, urlRewriter)
}
