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

// maxCSSURLLength bounds the length of a URL in a style value; a longer one
// is dropped rather than vetted.
const maxCSSURLLength = 2048

// cssHexDigitChars are the digits appendCSSURLContent percent-encodes with.
const cssHexDigitChars = "0123456789abcdef"

// cssURLRewriter decides what a URL in a style property becomes, returning
// false to drop it.
type cssURLRewriter interface {
	rewriteCSSURL(url string) (string, bool)
}

// rejectAllCSSURLs drops every URL it is given.
type rejectAllCSSURLs struct{}

func (rejectAllCSSURLs) rewriteCSSURL(string) (string, bool) { return "", false }

// cssURLRewriterFunc adapts a function to the cssURLRewriter interface.  Each
// value of this type is a rewriter of its own: two of them never join into
// one, even when they wrap the same function.
type cssURLRewriterFunc struct {
	rewrite func(url string) (string, bool)
}

func (r *cssURLRewriterFunc) rewriteCSSURL(url string) (string, bool) {
	return r.rewrite(url)
}

// urlPolicyRewriter vets a URL in a style property with an attribute policy,
// as though it were the src of an img element.
type urlPolicyRewriter struct {
	policy AttributePolicy
}

func (r *urlPolicyRewriter) rewriteCSSURL(url string) (string, bool) {
	return r.policy.ApplyAttribute("img", "src", url)
}

func (r *urlPolicyRewriter) equals(o any) bool {
	other, ok := o.(*urlPolicyRewriter)
	return ok && policiesEqual(r.policy, other.policy)
}

// attributePolicyForRewriter returns the attribute policy that vets a URL the
// way the rewriter does.
func attributePolicyForRewriter(rewriter cssURLRewriter) AttributePolicy {
	if r, ok := rewriter.(*urlPolicyRewriter); ok {
		return r.policy
	}
	return &rewriterAttributePolicy{rewriter: rewriter}
}

// rewriterAttributePolicy lets a rewriter that is not backed by an attribute
// policy take part in joining one.
type rewriterAttributePolicy struct {
	rewriter cssURLRewriter
}

func (p *rewriterAttributePolicy) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	rewritten, ok := p.rewriter.rewriteCSSURL(value)
	if !ok || rewritten == "" {
		return "", false
	}
	return rewritten, true
}

func (p *rewriterAttributePolicy) equals(o any) bool {
	other, ok := o.(*rewriterAttributePolicy)
	return ok && policiesEqual(p.rewriter, other.rewriter)
}

// stylingPolicy is an attribute policy that sanitizes a style attribute
// against a CSS schema.
type stylingPolicy struct {
	cssSchema   *CSSSchema
	urlRewriter cssURLRewriter
}

// newStylingPolicy returns a policy that keeps the declarations the schema
// allows, passing each URL through urlRewriter.
func newStylingPolicy(cssSchema *CSSSchema, urlRewriter func(url string) (string, bool)) AttributePolicy {
	return &stylingPolicy{cssSchema: cssSchema, urlRewriter: &cssURLRewriterFunc{rewrite: urlRewriter}}
}

// ApplyAttribute sanitizes the style attribute value.
func (p *stylingPolicy) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	return p.sanitizeCSSProperties(value)
}

func (p *stylingPolicy) equals(o any) bool {
	other, ok := o.(*stylingPolicy)
	return ok && p.cssSchema == other.cssSchema && policiesEqual(p.urlRewriter, other.urlRewriter)
}

func (p *stylingPolicy) joinStrategy() attrJoinStrategy {
	return stylingPolicyJoinStrategy{}
}

// stylingPolicyJoinStrategy intersects the schemas of the policies being
// joined and vets each URL with all of their URL policies.
type stylingPolicyJoinStrategy struct{}

func (stylingPolicyJoinStrategy) name() string { return "stylingPolicy" }

func (stylingPolicyJoinStrategy) join(policies []joinableAttributePolicy) joinableAttributePolicy {
	var cssSchema *CSSSchema
	urlPolicies := make([]AttributePolicy, 0, len(policies))
	for _, policy := range policies {
		sp := policy.(*stylingPolicy)
		if cssSchema == nil {
			cssSchema = sp.cssSchema
		} else {
			// Both schemas exist, so intersecting them cannot fail.
			intersected, err := CSSSchemaIntersection(cssSchema, sp.cssSchema)
			if err != nil {
				panic(err)
			}
			cssSchema = intersected
		}
		urlPolicies = append(urlPolicies, attributePolicyForRewriter(sp.urlRewriter))
	}
	return &stylingPolicy{
		cssSchema:   cssSchema,
		urlRewriter: &urlPolicyRewriter{policy: joinAttributePolicies(urlPolicies...)},
	}
}

// sanitizeCSSProperties returns the declarations of style that the schema
// allows, and false if none are left.
func (p *stylingPolicy) sanitizeCSSProperties(style string) (string, bool) {
	handler := &cssSanitizer{policy: p, cssProperty: cssDisallowed}
	parseCSSPropertyGroup(style, handler)
	if handler.sanitizedCSS.length() == 0 {
		return "", false
	}
	return handler.sanitizedCSS.String(), true
}

// cssSanitizer builds the sanitized value of one style attribute.
type cssSanitizer struct {
	policy         *stylingPolicy
	sanitizedCSS   textBuffer
	cssProperty    *CSSProperty
	cssProperties  []*CSSProperty
	propertyStart  int
	hasTokens      bool
	inQuotedIdents bool
	lastToken      string
	hasLastToken   bool
}

func (h *cssSanitizer) emitToken(token string) {
	h.closeQuotedIdents()
	if h.hasTokens {
		h.sanitizedCSS.appendByte(' ')
	}
	h.sanitizedCSS.appendString(token)
	h.hasTokens = true
}

func (h *cssSanitizer) closeQuotedIdents() {
	if h.inQuotedIdents {
		h.sanitizedCSS.appendByte('\'')
		h.inQuotedIdents = false
	}
}

func (h *cssSanitizer) sanitizeAndAppendURL(urlContent string) {
	if len(urlContent) < maxCSSURLLength {
		rewrittenURL, ok := h.policy.urlRewriter.rewriteCSSURL(urlContent)
		if ok && rewrittenURL != "" {
			if h.hasTokens {
				h.sanitizedCSS.appendByte(' ')
			}
			h.sanitizedCSS.appendString("url('")
			h.appendCSSURLContent(rewrittenURL)
			h.sanitizedCSS.appendString("')")
			h.hasTokens = true
		}
	}
}

func (h *cssSanitizer) appendCSSURLContent(url string) {
	for i := 0; i < len(url); i++ {
		ch := url[i]
		if ch == '\'' || ch == '\\' || ch <= 0x20 || ch == 0x7f {
			h.sanitizedCSS.appendByte('%')
			h.sanitizedCSS.appendByte(cssHexDigitChars[ch>>4])
			h.sanitizedCSS.appendByte(cssHexDigitChars[ch&0xf])
		} else {
			h.sanitizedCSS.appendByte(ch)
		}
	}
}

func (h *cssSanitizer) url(token string) {
	h.closeQuotedIdents()
	if h.cssProperty.bits&BitURL != 0 {
		urlContent := cssContent(stripHtmlSpaces(token[4 : len(token)-1]))
		h.sanitizeAndAppendURL(urlContent)
	}
	h.setLastToken(token)
}

func (h *cssSanitizer) startProperty(propertyName string) {
	h.cssProperties = h.cssProperties[:0]
	h.cssProperty = h.policy.cssSchema.forKey(propertyName)
	h.hasTokens = false
	h.propertyStart = h.sanitizedCSS.length()
	if h.sanitizedCSS.length() != 0 {
		h.sanitizedCSS.appendByte(';')
	}
	h.sanitizedCSS.appendString(propertyName)
	h.sanitizedCSS.appendByte(':')
}

func (h *cssSanitizer) startFunction(uncanonToken string) {
	h.closeQuotedIdents()
	h.cssProperties = append(h.cssProperties, h.cssProperty)
	token := lowerCase(uncanonToken)
	if key, ok := h.cssProperty.fnKeys[token]; ok {
		h.cssProperty = h.policy.cssSchema.forKey(key)
	} else {
		h.cssProperty = cssDisallowed
	}
	if h.cssProperty != cssDisallowed {
		h.emitToken(token)
	}
	h.setLastToken(token)
}

func (h *cssSanitizer) quotedString(token string) {
	h.closeQuotedIdents()
	meaning := h.cssProperty.bits & (BitUnreservedWord | BitURL)
	if meaning&(meaning-1) == 0 { // meaning is unambiguous
		if meaning == BitUnreservedWord && len(token) > 2 &&
			isSafeQuotedIdentifier(token, 1, len(token)-1) {
			h.emitToken(token)
		} else if meaning == BitURL {
			h.sanitizeAndAppendURL(cssContent(token))
		}
	}
	h.setLastToken(token)
}

func (h *cssSanitizer) quantity(token string) {
	test := BitQuantity
	if len(token) != 0 && token[0] == '-' {
		test = BitNegative
	}
	if h.cssProperty.bits&test != 0 || h.cssProperty.literals[token] {
		h.emitToken(token)
	}
	h.setLastToken(token)
}

func (h *cssSanitizer) punctuation(token string) {
	h.closeQuotedIdents()
	if h.cssProperty.literals[token] {
		h.emitToken(token)
	}
	h.setLastToken(token)
}

// identToString is the pair of bits that lets a bare word be emitted as part
// of a quoted string.
const identToString = BitUnreservedWord | BitString

func (h *cssSanitizer) identifier(uncanonToken string) {
	token := lowerCase(uncanonToken)
	switch {
	case h.hasLastToken && h.lastToken == "!" && token == "important":
		h.emitToken("!important")
	case h.cssProperty.literals[token]:
		h.emitToken(token)
	case h.cssProperty.bits&identToString == identToString &&
		isSafeQuotedIdentifier(uncanonToken, 0, len(uncanonToken)):
		if !h.inQuotedIdents {
			h.inQuotedIdents = true
			if h.hasTokens {
				h.sanitizedCSS.appendByte(' ')
			}
			h.sanitizedCSS.appendByte('\'')
			h.hasTokens = true
		} else {
			h.sanitizedCSS.appendByte(' ')
		}
		h.sanitizedCSS.appendString(uncanonToken)
	}
	h.setLastToken(token)
}

func (h *cssSanitizer) hash(token string) {
	h.closeQuotedIdents()
	if h.cssProperty.bits&BitHashValue != 0 {
		h.emitToken(lowerCase(token))
	}
	h.setLastToken(token)
}

func (h *cssSanitizer) endProperty() {
	if !h.hasTokens {
		h.sanitizedCSS.setLength(h.propertyStart)
	} else {
		h.closeQuotedIdents()
	}
	h.lastToken, h.hasLastToken = "", false
}

func (h *cssSanitizer) endFunction(token string) {
	if h.cssProperty != cssDisallowed {
		h.emitToken(")")
	}
	h.cssProperty = h.cssProperties[len(h.cssProperties)-1]
	h.cssProperties = h.cssProperties[:len(h.cssProperties)-1]
	h.setLastToken(")")
}

func (h *cssSanitizer) setLastToken(token string) {
	h.lastToken, h.hasLastToken = token, true
}

// isSafeQuotedIdentifier reports whether the text between the two offsets of
// the token can appear inside a quoted CSS string without escaping.
func isSafeQuotedIdentifier(token string, start, end int) bool {
	for i := start; i < end; {
		ch, size := decodeRuneAllowSurrogate(token[i:])
		i += size
		if ch <= 0x20 {
			if ch != '\t' && ch != ' ' {
				return false
			}
		} else if ch < 0x80 {
			chLower := ch | 32
			if !(('0' <= chLower && chLower <= '9') ||
				('a' <= chLower && chLower <= 'z') ||
				ch == '-' || ch == '_' || ch == '.') {
				return false
			}
		} else if !isLetterOrDigit(ch) {
			return false
		}
	}
	return true
}
