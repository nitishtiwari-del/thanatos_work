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

import (
	"sort"
	"strings"
)

// FilterURLByProtocolAttributePolicy is an attribute policy that passes
// through a URL that names no protocol or one of the protocols it allows.
type FilterURLByProtocolAttributePolicy struct {
	protocols map[string]bool
}

// NewFilterURLByProtocolAttributePolicy returns a policy that allows URLs
// with the given protocols, which must be lower-case and should not include a
// trailing colon.
func NewFilterURLByProtocolAttributePolicy(protocols ...string) *FilterURLByProtocolAttributePolicy {
	return &FilterURLByProtocolAttributePolicy{protocols: newStringSet(protocols...)}
}

// ApplyAttribute allows the value if it names no protocol or an allowed one.
func (p *FilterURLByProtocolAttributePolicy) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	url := stripHtmlSpaces(value)
	if len(url) >= 2 && isURLSlash(url[0]) && isURLSlash(url[1]) && !p.allowProtocolRelativeURLs() {
		return "", false
	}
	for i := 0; i < len(url); i++ {
		switch url[i] {
		case '/', '#', '?': // No protocol.
			return normalizeURI(url), true
		case ':':
			protocol := lowerCase(url[:i])
			if !p.protocols[protocol] {
				return "", false
			}
			return normalizeURI(url), true
		}
	}
	return normalizeURI(url), true
}

func (p *FilterURLByProtocolAttributePolicy) equals(o any) bool {
	other, ok := o.(*FilterURLByProtocolAttributePolicy)
	if !ok || len(other.protocols) != len(p.protocols) {
		return false
	}
	for protocol := range p.protocols {
		if !other.protocols[protocol] {
			return false
		}
	}
	return true
}

// allowProtocolRelativeURLs reports whether a URL that starts with two
// slashes, and so inherits the protocol of the page, is allowed.
func (p *FilterURLByProtocolAttributePolicy) allowProtocolRelativeURLs() bool {
	return p.protocols["http"] && p.protocols["https"]
}

func isURLSlash(ch byte) bool {
	return ch == '/' || ch == '\\'
}

// normalizeURI percent encodes anything that looks like a colon, or a
// parenthesis.
func normalizeURI(s string) string {
	colonsIrrelevant := false
	for i, ch := range s {
		switch ch {
		case '/', '#', '?', ':':
			colonsIrrelevant = true
		case '(', ')', '{', '}':
			return normalizeURIFrom(s, i, colonsIrrelevant)
		case '\u0589', '\u05c3', '\u2236', '\uff1a':
			if !colonsIrrelevant {
				return normalizeURIFrom(s, i, false)
			}
		default:
			if ch <= 0x20 {
				return normalizeURIFrom(s, i, false)
			}
		}
	}
	return s
}

func normalizeURIFrom(s string, start int, colonsIrrelevant bool) string {
	var sb strings.Builder
	sb.Grow(len(s) + 16)
	pos := 0
	for i, ch := range s[start:] {
		i += start
		repl, hasRepl := "", false
		switch ch {
		case '(':
			repl, hasRepl = "%28", true
		case ')':
			repl, hasRepl = "%29", true
		case '{':
			repl, hasRepl = "%7b", true
		case '}':
			repl, hasRepl = "%7d", true
		default:
			if ch >= 0x100 && !colonsIrrelevant {
				switch ch {
				case '\u0589':
					repl, hasRepl = "%d6%89", true
				case '\u05c3':
					repl, hasRepl = "%d7%83", true
				case '\u2236':
					repl, hasRepl = "%e2%88%b6", true
				case '\uff1a':
					repl, hasRepl = "%ef%bc%9a", true
				}
			} else if ch <= 0x20 {
				repl, hasRepl = controlRepl[ch], true
			}
		}
		if hasRepl {
			sb.WriteString(s[pos:i])
			sb.WriteString(repl)
			pos = i + len(string(ch))
		}
	}
	sb.WriteString(s[pos:])
	return sb.String()
}

// controlRepl holds the replacements for the control characters and the
// space; NUL is dropped.
var controlRepl = [0x21]string{
	"", "%01", "%02", "%03", "%04", "%05", "%06", "%07",
	"%08", "%09", "%0a", "%0b", "%0c", "%0d", "%0e", "%0f",
	"%10", "%11", "%12", "%13", "%14", "%15", "%16", "%17",
	"%18", "%19", "%1a", "%1b", "%1c", "%1d", "%1e", "%1f",
	"%20",
}

// standardURLAttributePolicy is a URL checker optimized to avoid object
// allocation for the common case: http, https and mailto.
type standardURLAttributePolicy struct{}

// standardURLPolicy is the URL checker for the standard protocols.
var standardURLPolicy = standardURLAttributePolicy{}

// ApplyAttribute allows the value if it names no protocol or one of http,
// https and mailto.
func (standardURLAttributePolicy) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	url := stripHtmlSpaces(value)
	for i := 0; i < len(url); i++ {
		switch url[i] {
		case '/', '#', '?': // No protocol.
			return normalizeURI(url), true
		case ':':
			switch i {
			case 4:
				if !regionMatchesIgnoreCase("http", 0, url, 0, 4) {
					return "", false
				}
			case 5:
				if !regionMatchesIgnoreCase("https", 0, url, 0, 5) {
					return "", false
				}
			case 6:
				if !regionMatchesIgnoreCase("mailto", 0, url, 0, 6) {
					return "", false
				}
			default:
				return "", false
			}
			return normalizeURI(url), true
		}
	}
	return normalizeURI(url), true
}

// urlProtocolGuard is the guard the policy builder puts on every URL
// attribute it allows, which lets a value through only if it names no
// protocol or names one the builder allowed.
//
// A builder that allowed no protocol installs the default guard, which
// rejects every URL that names a protocol.  That is a default, not an
// allowlist, and the difference shows when two factories are combined: the
// default yields to the other factory's allowlist, whereas two allowlists
// intersect, as policies on the same attribute always do.  So a factory that
// never mentioned protocols leaves the links of one that did alone, while two
// factories that each allowed some protocols together allow only those both
// allowed.  The default yields only to another guard.  It never yields to a
// policy an author attached with Matching, so a builder that allowed no
// protocol rejects every absolute URL on its own, however its
// author-supplied policies are written.
//
// AllowOnlyRelativeURLs installs a guard whose explicit empty allowlist does
// not yield.  Two nonempty allowlists with nothing in common also join to an
// explicit empty allowlist.  On its own either behaves like the default, but
// neither is one, so the same factories combined in any grouping allow the
// same URLs.
type urlProtocolGuard struct {
	// allowlist holds the protocols allowed, or is nil for the default guard.
	allowlist map[string]bool
	delegate  AttributePolicy
}

// standardProtocols are the protocols with a checker that allocates nothing
// per URL.
var standardProtocols = newStringSet("http", "https", "mailto")

// urlProtocolGuardNone is the guard for a builder that allowed no protocol.
var urlProtocolGuardNone = newURLProtocolGuard(nil)

// urlProtocolGuardRelativeOnly is the explicit empty allowlist for a
// relative-only builder.
var urlProtocolGuardRelativeOnly = newURLProtocolGuard(map[string]bool{})

// urlProtocolGuardForProtocols returns the guard that enforces the given
// allowlist, or the default guard if it is empty.
func urlProtocolGuardForProtocols(protocols map[string]bool) *urlProtocolGuard {
	if len(protocols) == 0 {
		return urlProtocolGuardNone
	}
	return newURLProtocolGuard(protocols)
}

func newURLProtocolGuard(allowlist map[string]bool) *urlProtocolGuard {
	if allowlist == nil {
		return &urlProtocolGuard{
			allowlist: nil,
			delegate:  NewFilterURLByProtocolAttributePolicy(),
		}
	}
	copied := make(map[string]bool, len(allowlist))
	protocols := make([]string, 0, len(allowlist))
	for protocol := range allowlist {
		copied[protocol] = true
		protocols = append(protocols, protocol)
	}
	guard := &urlProtocolGuard{allowlist: copied}
	if stringSetsEqual(copied, standardProtocols) {
		guard.delegate = standardURLPolicy
	} else {
		guard.delegate = NewFilterURLByProtocolAttributePolicy(protocols...)
	}
	return guard
}

// ApplyAttribute applies the guard's protocol check.
func (g *urlProtocolGuard) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	return g.delegate.ApplyAttribute(elementName, attributeName, value)
}

func (g *urlProtocolGuard) joinStrategy() attrJoinStrategy {
	return urlProtocolGuardJoinStrategy{}
}

func (g *urlProtocolGuard) equals(o any) bool {
	other, ok := o.(*urlProtocolGuard)
	if !ok {
		return false
	}
	if (g.allowlist == nil) != (other.allowlist == nil) {
		return false
	}
	return g.allowlist == nil || stringSetsEqual(g.allowlist, other.allowlist)
}

// urlProtocolGuardJoinStrategy intersects the allowlists being joined; the
// default guard yields.
type urlProtocolGuardJoinStrategy struct{}

func (urlProtocolGuardJoinStrategy) name() string { return "urlProtocolGuard" }

func (urlProtocolGuardJoinStrategy) join(policies []joinableAttributePolicy) joinableAttributePolicy {
	var allowed map[string]bool
	for _, p := range policies {
		allowlist := p.(*urlProtocolGuard).allowlist
		if allowlist == nil {
			continue
		}
		if allowed == nil {
			allowed = make(map[string]bool, len(allowlist))
			for protocol := range allowlist {
				allowed[protocol] = true
			}
		} else {
			for protocol := range allowed {
				if !allowlist[protocol] {
					delete(allowed, protocol)
				}
			}
		}
	}
	if allowed == nil {
		return urlProtocolGuardNone
	}
	return newURLProtocolGuard(allowed)
}

// stringSetsEqual reports whether two string sets have the same members.
func stringSetsEqual(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for s := range a {
		if !b[s] {
			return false
		}
	}
	return true
}

// sortedStrings returns the members of the set in order, which keeps output
// that mentions them from varying between runs.
func sortedStrings(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// srcsetAttributePolicy applies a URL policy to each URL in a srcset
// attribute value and reassembles the ones it allows.
type srcsetAttributePolicy struct {
	srcPolicy AttributePolicy
}

// ApplyAttribute checks each URL in the srcset value.
func (p *srcsetAttributePolicy) ApplyAttribute(elementName, attributeName, value string) (string, bool) {
	var sb strings.Builder
	i, n := 0, len(value)
	for i < n && isHtmlSpace(rune(value[i])) {
		i++
	}
	for i < n {
		urlStart := i
		for i < n && !isHtmlSpace(rune(value[i])) {
			i++
		}
		urlEnd := i
		for i < n && isHtmlSpace(rune(value[i])) {
			i++
		}
		metadataStart := i
		if urlEnd < i { // Space required before metadata.
			if floatEnd := skipValidFloatingPointNumber(value, i); floatEnd >= 0 {
				i = floatEnd
				if i < n {
					ch := value[i] | 32
					if 'a' <= ch && ch <= 'z' {
						i++
					}
				}
			}
		}
		metadataEnd := i
		if urlStart < urlEnd {
			if value[urlStart] == ',' || value[urlEnd-1] == ',' {
				return "", false
			}
			okURL, ok := p.srcPolicy.ApplyAttribute(elementName, "src", value[urlStart:urlEnd])
			if ok && okURL != "" {
				if sb.Len() != 0 {
					sb.WriteString(" , ")
				}
				sb.WriteString(strings.ReplaceAll(okURL, ",", "%2c"))
				if metadataStart < metadataEnd {
					sb.WriteByte(' ')
					sb.WriteString(value[metadataStart:metadataEnd])
				}
			}
		}
		for i < n && isHtmlSpace(rune(value[i])) {
			i++
		}
		if i == n || value[i] != ',' {
			break
		}
		i++
		for i < n && isHtmlSpace(rune(value[i])) {
			i++
		}
	}
	if i < n /* Unexpected trailing content. */ || sb.Len() == 0 /* No URLs found. */ {
		return "", false
	}
	return sb.String(), true
}

func (p *srcsetAttributePolicy) equals(o any) bool {
	other, ok := o.(*srcsetAttributePolicy)
	return ok && policiesEqual(p.srcPolicy, other.srcPolicy)
}

func (p *srcsetAttributePolicy) joinStrategy() attrJoinStrategy {
	return srcsetJoinStrategy{}
}

// srcsetJoinStrategy joins the URL policies of the srcset policies being
// joined, so that each URL in the value is checked by all of them.
type srcsetJoinStrategy struct{}

func (srcsetJoinStrategy) name() string { return "srcset" }

func (srcsetJoinStrategy) join(policies []joinableAttributePolicy) joinableAttributePolicy {
	srcPolicies := make([]AttributePolicy, 0, len(policies))
	for _, p := range policies {
		srcPolicies = append(srcPolicies, p.(*srcsetAttributePolicy).srcPolicy)
	}
	return &srcsetAttributePolicy{srcPolicy: joinAttributePolicies(srcPolicies...)}
}
