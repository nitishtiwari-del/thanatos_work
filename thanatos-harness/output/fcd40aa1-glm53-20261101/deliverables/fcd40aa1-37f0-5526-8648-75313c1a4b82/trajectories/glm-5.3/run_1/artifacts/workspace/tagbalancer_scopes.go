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

// The scopes a close tag searches, as the original's static tables.
//
// See
// https://www.w3.org/TR/html52/syntax.html#as-that-element-in-the-specific-scope
const (
	scopeIn        byte = 1
	scopeButton    byte = 2
	scopeListItem  byte = 4
	scopeTable     byte = 8
	scopeSelect    byte = 16
	scopeNoFeature byte = 32

	allScopes = scopeIn | scopeButton | scopeListItem | scopeTable |
		scopeSelect | scopeNoFeature
)

// scopesByElement holds, per element, the scopes that element bounds.
var scopesByElement = func() []byte {
	s := make([]byte, tables.nElementTypes())
	inScopeElements := []string{
		"applet",
		"caption",
		"html",
		"table",
		"td",
		"th",
		"marquee",
		"object",
		"template",
		// TODO: mathml and svg
	}
	for _, tn := range inScopeElements {
		s[tables.indexForName(tn)] |= scopeIn
	}
	listItemScopeExtras := []string{"dir", "ol", "ul"}
	for _, tns := range [][]string{listItemScopeExtras, inScopeElements} {
		for _, tn := range tns {
			s[tables.indexForName(tn)] |= scopeListItem
		}
	}
	buttonScopeExtras := []string{"button"}
	for _, tns := range [][]string{buttonScopeExtras, inScopeElements} {
		for _, tn := range tns {
			s[tables.indexForName(tn)] |= scopeButton
		}
	}
	tableScopeElements := []string{"html", "table", "template"}
	for _, tn := range tableScopeElements {
		s[tables.indexForName(tn)] |= scopeTable
	}
	selectScopeExceptions := []string{"optgroup", "option"}
	for i := range s {
		s[i] |= scopeSelect
	}
	for _, tn := range selectScopeExceptions {
		s[tables.indexForName(tn)] &^= scopeSelect
	}

	// The <nofeature> elements are weird.
	//     <table><noscript></table></noscript>...
	// is equivalent to
	//     <table>...
	// when scripts are enabled and is equivalent to
	//     <table></table>...
	// when not.
	//
	// We scope <noscript> so that, even when we parse and filter the content
	// as if it were tag content, we don't treat that content as escaping
	// which is consistent with the view that that content is ignored by the
	// browser as is usually the case.
	noscriptScope := allScopes
	s[tables.indexForName("noembed")] = noscriptScope
	s[tables.indexForName("noframes")] = noscriptScope
	s[tables.indexForName("noscript")] = noscriptScope
	return s
}()

// scopeForEndTag holds, per element, the scope that its end tag searches.
//
// Derived by looking at
//
//	//dev.w3.org/html5/github-html/heartbeat/tokenization.html
//
// and scanning for all lines matching one of
//
//	"element in scope"
//	"element in button scope"
//	"element in list item scope"
//	"element in select scope"
//	"element in table scope"
var scopeForEndTag = func() []byte {
	s := make([]byte, tables.nElementTypes())
	for i := range s {
		s[i] = scopeIn
	}
	for _, tn := range []string{
		"caption", "col", "colgroup", "table", "tbody",
		"tfoot", "thead", "tr", "td", "th",
	} {
		s[tables.indexForName(tn)] = scopeTable
	}
	s[tables.indexForName("select")] = scopeSelect
	s[tables.indexForName("p")] = scopeButton // really.
	s[tables.indexForName("li")] = scopeListItem
	// The in-head rule for </template> searches through table structure, but
	// a nofeature element remains a deliberate barrier so text its policy
	// suppresses cannot escape when a template end tag appears inside it.
	s[templateTag] = scopeNoFeature
	return s
}()

// transparentElements is the set of elements whose content model is
// transparent, so a child can be judged against their containers.
var transparentElements = func() *bitSet {
	b := &bitSet{}
	for _, name := range []string{
		"a", "audio", "canvas", "del", "ins", "map", "object", "video",
	} {
		b.set(tables.indexForName(name))
	}
	return b
}()

// canContain takes into account transparency when figuring out what can be
// contained.
func (b *TagBalancer) canContain(child, container, containerIndexOnStack int) bool {
	if containerIndexOnStack < 0 {
		panic("negative container index")
	}
	if child == textNode && hasSpecialTextMode(container) {
		// If there's a select element on the stack, then we need to be extra
		// careful.
		selectElementIndex := tables.indexForName("select")
		for i := containerIndexOnStack - 1; i >= 0; i-- {
			if selectElementIndex == b.openElements.get(i) {
				return false
			}
		}
	}
	if child == formTag {
		if container == formTag &&
			(b.hasOpenHtmlOutputTemplate() ||
				(b.clearedFormPointerTargets.get(containerIndexOnStack) &&
					!b.staleOutputFormPointerTargets.get(containerIndexOnStack))) {
			// Template contents do not use the form pointer, and an out-of-scope
			// form end can clear the pointer without removing its old target.
			// In either case a browser can insert this form inside the earlier
			// one.
			return true
		}
	}
	anc := container
	ancIndexOnStack := containerIndexOnStack
	for {
		if tables.canContain(anc, child) {
			return true
		}
		if !transparentElements.get(anc) {
			return false
		}
		if ancIndexOnStack == 0 {
			return tables.canContain(bodyTag, child)
		}
		ancIndexOnStack--
		anc = b.openElements.get(ancIndexOnStack)
	}
}
