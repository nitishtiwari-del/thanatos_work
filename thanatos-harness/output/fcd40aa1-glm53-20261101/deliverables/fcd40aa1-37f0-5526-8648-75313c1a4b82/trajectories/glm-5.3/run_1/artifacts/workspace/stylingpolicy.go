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
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package sanitize

import (
	"reflect"
	"unicode"
)

// This file sanitizes the CSS in a style attribute.

// cssHexDigits holds the digits used to encode a character in a CSS string.
const cssHexDigits = "0123456789abcdef"

// maxCSSURLLength is the longest url(...) kept in a style attribute; longer
// ones are dropped along with the property that contains them.
//
// A length limit keeps downstream code that has bounds of its own out of
// trouble, so a sanitizer is a reasonable place to impose one.  It applies to
// CSS only -- URLs in href and src are not capped.  The original 1024 predates
// the widespread use of data: URLs for images, which is what made the cap
// visible.
const maxCSSURLLength = 2048

// cssURLRewriter rewrites the URL of a url(...) value in a style attribute,
// returning the URL to use, or "" to drop it.
type cssURLRewriter interface {
	rewrite(url string) string
}

// cssURLRewriterFunc adapts a plain function to cssURLRewriter.
type cssURLRewriterFunc func(url string) string

// rewrite calls f.
func (f cssURLRewriterFunc) rewrite(url string) string { return f(url) }

// StylingPolicy is an HTML sanitizer policy that tries to preserve simple CSS
// by white-listing property values and splitting combo properties into
// multiple more specific ones to reduce the attack-surface.
type StylingPolicy struct {
	cssSchema   CssSchema
	urlRewriter cssURLRewriter
}

// newStylingPolicy returns a policy that sanitizes against the given schema,
// rewriting each url(...) with urlRewriter.
func newStylingPolicy(cssSchema CssSchema, urlRewriter cssURLRewriter) *StylingPolicy {
	return &StylingPolicy{cssSchema: cssSchema, urlRewriter: urlRewriter}
}

// Apply sanitizes a style attribute value against the schema.
func (p *StylingPolicy) Apply(
	elementName, attributeName, value string) (string, bool) {
	return p.sanitizeCssProperties(value)
}

// sanitizeCssProperties is lossy filtering of CSS properties that allows
// textual styling that affects layout, but does not allow breaking out of a
// clipping region, absolute positioning, image loading, tab index changes, or
// code execution.
func (p *StylingPolicy) sanitizeCssProperties(style string) (string, bool) {
	h := &stylingHandler{policy: p, cssProperty: cssDisallowed}
	parsePropertyGroup(style, h)
	if len(h.sanitizedCss) == 0 {
		return "", false
	}
	return string(h.sanitizedCss), true
}

// stylingHandler builds the sanitized CSS from the parts of a declaration.
type stylingHandler struct {
	policy         *StylingPolicy
	sanitizedCss   []byte
	cssProperty    *CssProperty
	cssProperties  []*CssProperty
	propertyStart  int
	hasTokens      bool
	inQuotedIdents bool
	lastToken      string
}

// emitToken appends a token to the output.
func (h *stylingHandler) emitToken(token string) {
	h.closeQuotedIdents()
	if h.hasTokens {
		h.sanitizedCss = append(h.sanitizedCss, ' ')
	}
	h.sanitizedCss = append(h.sanitizedCss, token...)
	h.hasTokens = true
}

// closeQuotedIdents ends a run of quoted identifiers.
func (h *stylingHandler) closeQuotedIdents() {
	if h.inQuotedIdents {
		h.sanitizedCss = append(h.sanitizedCss, '\'')
		h.inQuotedIdents = false
	}
}

// sanitizeAndAppendURL rewrites a URL and appends it as a url(...) value.
func (h *stylingHandler) sanitizeAndAppendURL(urlContent string) {
	if len(urlContent) < maxCSSURLLength {
		rewrittenURL := h.policy.urlRewriter.rewrite(urlContent)
		if rewrittenURL != "" {
			if h.hasTokens {
				h.sanitizedCss = append(h.sanitizedCss, ' ')
			}
			h.sanitizedCss = append(h.sanitizedCss, "url('"...)
			h.appendCSSURLContent(rewrittenURL)
			h.sanitizedCss = append(h.sanitizedCss, "')"...)
			h.hasTokens = true
		}
	}
}

// appendCSSURLContent encodes the characters that would end or escape the CSS
// string around a URL.
func (h *stylingHandler) appendCSSURLContent(url string) {
	// The URL rewriter may return characters that end or escape the CSS
	// string.  Encode them after rewriting, before adding the delimiters.
	for _, ch := range url {
		if ch == '\'' || ch == '\\' || ch <= 0x20 || ch == 0x7f {
			h.sanitizedCss = append(h.sanitizedCss, '%',
				cssHexDigits[ch>>4], cssHexDigits[ch&0xf])
		} else {
			h.sanitizedCss = appendCodePoint(h.sanitizedCss, ch)
		}
	}
}

// url handles a url(...) token.
func (h *stylingHandler) url(token string) {
	h.closeQuotedIdents()
	if h.cssProperty != nil {
		if h.cssProperty.bits&CssBitURL != 0 {
			urlContent := cssContent(
				stripHTMLSpaces(token[4 : len(token)-1]))
			h.sanitizeAndAppendURL(urlContent)
		}
	}
	h.lastToken = token
}

// startProperty starts a declaration.
func (h *stylingHandler) startProperty(propertyName string) {
	h.cssProperties = h.cssProperties[:0]
	h.cssProperty = h.policy.cssSchema.forKey(propertyName)
	h.hasTokens = false
	h.propertyStart = len(h.sanitizedCss)
	if len(h.sanitizedCss) != 0 {
		h.sanitizedCss = append(h.sanitizedCss, ';')
	}
	h.sanitizedCss = append(h.sanitizedCss, propertyName...)
	h.sanitizedCss = append(h.sanitizedCss, ':')
}

// startFunction starts a function's arguments.
func (h *stylingHandler) startFunction(uncanonToken string) {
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

// quotedString handles a quoted string token.
func (h *stylingHandler) quotedString(token string) {
	h.closeQuotedIdents()
	// The contents of a quoted string could be treated as
	// 1. a run of space-separated words, as in a font family name,
	// 2. as a URL,
	// 3. as plain text content as in a list-item bullet,
	// 4. or it could be ambiguous as when multiple bits are set.
	meaning := h.cssProperty.bits & (CssBitUnreservedWord | CssBitURL)
	if meaning&(meaning-1) == 0 { // meaning is unambiguous
		if meaning == CssBitUnreservedWord && len(token) > 2 &&
			isSafeQuotedIdentifier(token, 1, len(token)-1) {
			// Emit as written: a font name is a name, not a keyword, so its
			// case matters to the reader even though CSS matches it
			// case-insensitively.
			h.emitToken(token)
		} else if meaning == CssBitURL {
			// convert to a URL token and hand-off to the appropriate method
			h.sanitizeAndAppendURL(cssContent(token))
		}
	}
	h.lastToken = token
}

// quantity handles a numeric token.
func (h *stylingHandler) quantity(token string) {
	test := CssBitQuantity
	if len(token) > 0 && token[0] == '-' {
		test = CssBitNegative
	}
	if h.cssProperty.bits&test != 0 ||
		// font-weight uses 100, 200, 300, etc.
		setContains(h.cssProperty.literals, token) {
		h.emitToken(token)
	}
	h.lastToken = token
}

// punctuation handles a punctuation token.
func (h *stylingHandler) punctuation(token string) {
	h.closeQuotedIdents()
	if setContains(h.cssProperty.literals, token) {
		h.emitToken(token)
	}
	h.lastToken = token
}

// identToString is the mask of bits that let a bare name become a string.
const identToString = CssBitUnreservedWord | CssBitString

// identifier handles a bare word token.
func (h *stylingHandler) identifier(uncanonToken string) {
	token := toLowerCase(uncanonToken)
	if h.lastToken == "!" && token == "important" {
		h.emitToken("!important")
	} else if setContains(h.cssProperty.literals, token) {
		h.emitToken(token)
	} else if h.cssProperty.bits&identToString == identToString &&
		isSafeQuotedIdentifier(uncanonToken, 0, len(uncanonToken)) {
		// Same test as the quoted path.  This path had none at all, so a
		// bare name could carry a format character -- a bidi override, say
		// -- into the output, and a name the quoted path would reject
		// survived one pass and vanished on the next.
		if !h.inQuotedIdents {
			h.inQuotedIdents = true
			if h.hasTokens {
				h.sanitizedCss = append(h.sanitizedCss, ' ')
			}
			h.sanitizedCss = append(h.sanitizedCss, '\'')
			h.hasTokens = true
		} else {
			h.sanitizedCss = append(h.sanitizedCss, ' ')
		}
		// As above: emit the name as the author wrote it.  Matching against
		// the schema is case-insensitive, but the output is a name.
		h.sanitizedCss = append(h.sanitizedCss, uncanonToken...)
	}
	h.lastToken = token
}

// hash handles a hash token.
func (h *stylingHandler) hash(token string) {
	h.closeQuotedIdents()
	if h.cssProperty.bits&CssBitHashValue != 0 {
		h.emitToken(toLowerCase(token))
	}
	h.lastToken = token
}

// endProperty ends a declaration, dropping it if nothing survived.
func (h *stylingHandler) endProperty() {
	if !h.hasTokens {
		h.sanitizedCss = h.sanitizedCss[:h.propertyStart]
	} else {
		h.closeQuotedIdents()
	}
	h.lastToken = ""
}

// endFunction ends a function's arguments.
func (h *stylingHandler) endFunction(token string) {
	if h.cssProperty != cssDisallowed {
		h.emitToken(")")
	}
	h.cssProperty = h.cssProperties[len(h.cssProperties)-1]
	h.cssProperties = h.cssProperties[:len(h.cssProperties)-1]
	h.lastToken = ")"
}

// isSafeQuotedIdentifier reports whether the given range of a quoted token can
// be re-emitted between single quotes without any further escaping.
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
// Foo_Bar and Helvetica Neue LT Std.55 Roman.  The underscore matters in
// practice because Word emits font names containing one, and because the
// unquoted path already accepted it -- so a name would survive sanitization
// once and be dropped on the way back in.
//
// That covers Latin, Cyrillic, Greek, Han, Hangul, kana and the base letters of
// the Arabic, Hebrew, Devanagari and Thai scripts.  It does not cover a name
// carrying a combining mark -- a Devanagari matra, an Arabic diacritic, Hebrew
// niqqud, a Thai vowel sign -- nor one containing a character outside the
// basic multilingual plane, such as a CJK extension B ideograph.  Those never
// reach this method: the CSS lexer excludes them from a token before the policy
// sees it, and has always done so.  So this test is defence in depth for
// non-ASCII rather than the decisive gate, and relaxing it alone would not make
// such a name work.
func isSafeQuotedIdentifier(token string, start, end int) bool {
	for i := start; i < end; {
		ch := runeAt(token, i)
		i += runeLenAt(token, i)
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
		} else if !isUnicodeLetterOrDigit(ch) {
			// Non-ASCII font names are ordinary -- CJK families, for instance
			// -- but only letters and digits, so that a format character such
			// as a bidi override cannot ride along.
			return false
		}
	}
	return true
}

// isUnicodeLetterOrDigit reports whether ch is a letter or a digit.
func isUnicodeLetterOrDigit(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch)
}

// policyEquals reports whether two styling policies share a schema and rewriter.
//
// The url rewriter takes part in equality because joining groups policies into
// a set first: two styling policies that share a schema but vet URLs
// differently must both survive to be joined, or one rewriter would be dropped
// silently.
func (p *StylingPolicy) policyEquals(other AttributePolicy) bool {
	o, ok := other.(*StylingPolicy)
	if !ok {
		return false
	}
	return p.cssSchema.Equals(o.cssSchema) &&
		cssURLRewritersEqual(p.urlRewriter, o.urlRewriter)
}

// joinStrategy returns the strategy that joins styling policies.
func (p *StylingPolicy) joinStrategy() attrJoinStrategy {
	return stylingPolicyJoinStrategy{}
}

// stylingPolicyJoinStrategy joins styling policies by intersecting their
// schemas and joining their URL rewriters.
type stylingPolicyJoinStrategy struct{}

// join reduces the styling policies to one.
func (stylingPolicyJoinStrategy) join(toJoin []AttributePolicy) AttributePolicy {
	var cssSchema CssSchema
	chosen := false
	urlPolicies := make([]AttributePolicy, 0, len(toJoin))
	for _, p := range toJoin {
		sp := p.(*StylingPolicy)
		// Joining narrows: a value has to satisfy every policy being joined,
		// which is how every other joined attribute policy behaves and what
		// PolicyFactory.And promises.  Unioning here let a.And(b) allow
		// properties that neither a nor b allowed on its own.
		if !chosen {
			cssSchema = sp.cssSchema
			chosen = true
		} else {
			intersected, err := CssSchemaIntersection(cssSchema, sp.cssSchema)
			if err != nil {
				panic(err)
			}
			cssSchema = intersected
		}
		urlPolicies = append(urlPolicies,
			cssURLRewriterToAttributePolicy(sp.urlRewriter))
	}
	// The rewriters are joined as attribute policies rather than composed as
	// functions so that the URL protocol guards the builder put in them meet
	// and join as they do on href: a builder that allowed no protocol yields to
	// one that did, and two allowlists intersect.  A URL still has to satisfy
	// every rewriter, in the order they were joined.
	return newStylingPolicy(cssSchema, newURLPolicyRewriter(
		JoinAttributePolicies(urlPolicies...)))
}

// key identifies this strategy.
func (stylingPolicyJoinStrategy) key() int { return 3 }

// urlPolicyRewriter is a URL rewriter that applies an attribute policy, which is
// how the builder vets the URLs in a style attribute: the policy is the join of
// the one given to HtmlPolicyBuilder.AllowUrlsInStyles and the protocol guard.
// Keeping the policy reachable, rather than closing over it, lets the join
// strategy above join rewriters as attribute policies.
type urlPolicyRewriter struct {
	policy AttributePolicy
}

// newURLPolicyRewriter returns a rewriter that applies policy.
func newURLPolicyRewriter(policy AttributePolicy) *urlPolicyRewriter {
	return &urlPolicyRewriter{policy: policy}
}

// rewrite vets a URL with the policy, returning "" for a dropped URL.
func (r *urlPolicyRewriter) rewrite(url string) string {
	if url == "" {
		url = "about:invalid"
	}
	rewritten, ok := r.policy.Apply("img", "src", url)
	if !ok {
		return ""
	}
	return rewritten
}

// cssURLRewriterToAttributePolicy returns the attribute policy that vets a URL
// the way rewriter does, so that rewriters can be joined.
func cssURLRewriterToAttributePolicy(rewriter cssURLRewriter) AttributePolicy {
	if r, ok := rewriter.(*urlPolicyRewriter); ok {
		return r.policy
	}
	if f, ok := rewriter.(cssURLRewriterFunc); ok {
		return &rewriterAttributePolicy{rewriter: f}
	}
	return &rewriterAttributePolicy{rewriter: cssURLRewriterFunc(rewriter.rewrite)}
}

// rewriterAttributePolicy is a caller's rewriter as an attribute policy.  A
// rewriter signals "dropped" by returning the empty string, which is not a URL,
// so the empty string becomes the disallowed result that stops a joined policy
// rather than being passed on to the next one.
type rewriterAttributePolicy struct {
	rewriter cssURLRewriterFunc
}

// Apply rewrites the value.
func (p *rewriterAttributePolicy) Apply(
	elementName, attributeName, value string) (string, bool) {
	rewritten := p.rewriter(value)
	return rewritten, rewritten != ""
}

// policyEquals reports whether two policies use the same rewriter.
func (p *rewriterAttributePolicy) policyEquals(other AttributePolicy) bool {
	o, ok := other.(*rewriterAttributePolicy)
	if !ok {
		return false
	}
	return funcPointer(p.rewriter) == funcPointer(o.rewriter)
}

// cssURLRewritersEqual reports whether two rewriters are the same one.
func cssURLRewritersEqual(a, b cssURLRewriter) bool {
	ra, aIsPolicy := a.(*urlPolicyRewriter)
	rb, bIsPolicy := b.(*urlPolicyRewriter)
	if aIsPolicy || bIsPolicy {
		return aIsPolicy && bIsPolicy && attrPolicyEquals(ra.policy, rb.policy)
	}
	af, aok := a.(cssURLRewriterFunc)
	bf, bok := b.(cssURLRewriterFunc)
	if !aok || !bok {
		return a == b
	}
	return funcPointer(af) == funcPointer(bf)
}

// funcPointer identifies a function by the code it points at, which is as close
// as Go comes to comparing two functions for identity.
func funcPointer(f cssURLRewriterFunc) uintptr {
	return reflect.ValueOf(f).Pointer()
}
