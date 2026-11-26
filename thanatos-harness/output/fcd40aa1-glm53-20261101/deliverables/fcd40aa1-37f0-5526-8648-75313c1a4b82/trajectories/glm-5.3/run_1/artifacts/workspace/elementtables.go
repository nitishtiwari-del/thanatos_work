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

//go:generate go run ./empiricism/gentables -in ./empiricism/canned-data.json -out elementtables_canned.go

package sanitize

import "sort"

// textNode is the element index of a text node, which is not an element.
const textNode = -1

// customElementName is a placeholder name for any element name not defined by
// the HTML specification or any similar document.
const customElementName = "xcustom"

// The kinds of character data an element can contain, as bits of the packed
// text content model.
const (
	textContentModelComments  = 1
	textContentModelEntities  = 2
	textContentModelRaw       = 4
	textContentModelText      = 8
	textContentModelUnended   = 16
	textContentModelPlainText = 32
)

// packedBits is a bit array packed into 32-bit words, least significant bit
// first, as the original's tables store it.
type packedBits []int32

// get reports whether the i'th bit is set.
func (p packedBits) get(i int) bool {
	return uint32(p[i>>5])&(1<<uint(i&31)) != 0
}

// unpack unpacks a boolean array from an array of 32-bit words.
func (p packedBits) unpack(length int) []bool {
	bools := make([]bool, length)
	for i := 0; i < length; i++ {
		bools[i] = p.get(i)
	}
	return bools
}

// elementTables is the metadata about HTML elements that the sanitizer needs,
// derived by interrogating a browser's HTML parser.
//
// Most of the information is extracted by empiricism/html-containment.html,
// which does a good job of extracting relationships between elements.  It does
// not do such a good job with understanding scoping relationships between
// elements, so the tables hard-code some extra data extracted from the HTML 5
// specification.
type elementTables struct {
	// canonNames holds the canonical element names by element index.
	canonNames []string
	// canonNameToIndex maps the other way.
	canonNameToIndex map[string]int
	// canContainMatrix relates elements and the elements that can contain them.
	canContainMatrix denseElementBinaryMatrix
	// closedOnClose relates element names and the elements that are closed
	// when that close tag appears.
	closedOnClose denseElementBinaryMatrix
	// closedOnOpen relates element names and the elements that are closed when
	// that open tag appears.
	closedOnOpen denseElementBinaryMatrix
	// explicitClosers holds the close tags besides the tag itself which close
	// the tag.
	explicitClosers sparseElementToElements
	// impliedElementsTable holds the elements in order which are implicitly
	// opened when a descendant tag is lexically nested within an ancestor.
	impliedElementsTable sparseElementMultitable
	// textContentModel holds, for each element, the kind of character data that
	// can appear in it.
	textContentModel []byte
	// resumable holds the elements that can be resumed after misnested inline
	// tags.
	resumable []bool

	dirTag      int
	olTag       int
	ulTag       int
	liTag       int
	selectTag   int
	optionTag   int
	optgroupTag int
	scriptTag   int
	styleTag    int
	tableTag    int
	tbodyTag    int
	tfootTag    int
	theadTag    int
	trTag       int
	tdTag       int
	thTag       int
	captionTag  int
	colTag      int
	colgroupTag int
	iframeTag   int
	templateTag int

	freeWrappers      []freeWrapper
	liTagArr          []int
	nofeatureElements []bool
}

// The metadata instance, as the original's HtmlElementTables.get does.
var tables = newElementTables()

func newElementTables() *elementTables {
	names := cannedElementNames
	n := len(names)
	nameToIndex := make(map[string]int, n)
	customElementIndex := -1
	for i, name := range names {
		nameToIndex[name] = i
		if name == customElementName {
			customElementIndex = i
		}
	}
	if customElementIndex < 0 {
		panic("Negative element index")
	}
	nameToIndex[customElementName] = customElementIndex

	t := &elementTables{
		canonNames:       names,
		canonNameToIndex: nameToIndex,
		canContainMatrix: denseElementBinaryMatrix{
			matrixLength: n,
			bits:         packedBits(cannedCanContain).unpack(n * n),
		},
		closedOnClose: denseElementBinaryMatrix{
			matrixLength: n,
			bits:         packedBits(cannedClosedOnClose).unpack(n * n),
		},
		closedOnOpen: denseElementBinaryMatrix{
			matrixLength: n,
			bits:         packedBits(cannedClosedOnOpen).unpack(n * n),
		},
		explicitClosers:      sparseElementToElements(cannedExplicitClosers),
		impliedElementsTable: sparseElementMultitable(cannedImpliedElements),
		textContentModel:     cannedTextContentModel,
		resumable:            packedBits(cannedResumable).unpack(n),
	}

	t.dirTag = t.indexForName("dir")
	t.olTag = t.indexForName("ol")
	t.ulTag = t.indexForName("ul")
	t.liTag = t.indexForName("li")
	t.selectTag = t.indexForName("select")
	t.optionTag = t.indexForName("option")
	t.optgroupTag = t.indexForName("optgroup")
	t.scriptTag = t.indexForName("script")
	t.styleTag = t.indexForName("style")
	t.tableTag = t.indexForName("table")
	t.tbodyTag = t.indexForName("tbody")
	t.tfootTag = t.indexForName("tfoot")
	t.theadTag = t.indexForName("thead")
	t.trTag = t.indexForName("tr")
	t.tdTag = t.indexForName("td")
	t.thTag = t.indexForName("th")
	t.captionTag = t.indexForName("caption")
	t.colTag = t.indexForName("col")
	t.colgroupTag = t.indexForName("colgroup")
	t.iframeTag = t.indexForName("iframe")
	t.templateTag = t.indexForName("template")

	freeWrappers := []freeWrapper{
		newFreeWrapper(t.liTag,
			// LI_TAG is allowed here since an LI can appear when an LI is on
			// top of the stack.  It will be popped and the new LI will be
			// opened.
			[]int{t.dirTag, t.olTag, t.ulTag, t.liTag},
			[]int{t.ulTag}, false),
		// A template's contents hold an option or optgroup directly, as a
		// select does.
		newFreeWrapper(t.optionTag,
			[]int{t.selectTag, t.optgroupTag, t.optionTag, t.templateTag},
			[]int{t.selectTag}, false),
		newFreeWrapper(t.optgroupTag,
			[]int{t.selectTag, t.optgroupTag, t.templateTag},
			[]int{t.selectTag}, false),
		newFreeWrapper(t.tdTag, []int{t.trTag, t.tdTag, t.thTag},
			[]int{t.tableTag, t.tbodyTag, t.trTag}, true),
		newFreeWrapper(t.thTag, []int{t.trTag, t.tdTag, t.thTag},
			[]int{t.tableTag, t.tbodyTag, t.trTag}, true),
		newFreeWrapper(t.trTag,
			[]int{t.tbodyTag, t.theadTag, t.tfootTag, t.trTag, t.tdTag, t.thTag},
			[]int{t.tableTag, t.tbodyTag}, true),
		newFreeWrapper(t.tbodyTag,
			[]int{t.tableTag, t.theadTag, t.tbodyTag, t.tfootTag},
			[]int{t.tableTag}, true),
		newFreeWrapper(t.theadTag,
			[]int{t.tableTag, t.theadTag, t.tbodyTag, t.tfootTag},
			[]int{t.tableTag}, true),
		newFreeWrapper(t.tfootTag,
			[]int{t.tableTag, t.theadTag, t.tbodyTag, t.tfootTag},
			[]int{t.tableTag}, true),
		newFreeWrapper(t.captionTag, []int{t.tableTag}, []int{t.tableTag}, true),
		newFreeWrapper(t.colTag, []int{t.colgroupTag},
			[]int{t.tableTag, t.colgroupTag}, true),
		newFreeWrapper(t.colgroupTag, []int{t.tableTag}, []int{t.tableTag}, true),
	}
	maxDescIdx := -1
	for _, w := range freeWrappers {
		if w.desc > maxDescIdx {
			maxDescIdx = w.desc
		}
	}
	t.freeWrappers = make([]freeWrapper, maxDescIdx+1)
	// An entry with no wrapper holds -1, which no element has, so that a
	// lookup does not mistake the zero value for the wrapper of the first
	// element type.
	for i := range t.freeWrappers {
		t.freeWrappers[i] = freeWrapper{desc: -1}
	}
	for _, w := range freeWrappers {
		t.freeWrappers[w.desc] = w
	}

	t.liTagArr = []int{t.liTag}

	t.nofeatureElements = make([]bool, t.nElementTypes())
	t.nofeatureElements[t.indexForName("noscript")] = true
	t.nofeatureElements[t.indexForName("noframes")] = true
	t.nofeatureElements[t.indexForName("noembed")] = true
	return t
}

// canContain reports whether parent can directly contain child.
func (t *elementTables) canContain(parent, child int) bool {
	if t.nofeatureElements[parent] {
		// It's hard to interrogate a browser about the behavior of
		// <noscript> in scriptless mode using JavaScript, and the
		// behavior of <noscript> is more dangerous when in that mode,
		// so we hardcode that mode here as a worst case assumption.
		return true
	}
	if child == textNode {
		return t.canContainText(parent)
	}
	return t.canContainMatrix.get(parent, child)
}

// indexForName returns the element index for the element with the given name.
func (t *elementTables) indexForName(canonName string) int {
	if i, ok := t.canonNameToIndex[canonName]; ok {
		return i
	}
	return t.canonNameToIndex[customElementName]
}

// canonNameForIndex returns the element name for the element with the given
// index.
func (t *elementTables) canonNameForIndex(index int) string {
	return t.canonNames[index]
}

// resumableElement reports whether the element with the given index can be
// resumed after misnested inline tags.
func (t *elementTables) resumableElement(index int) bool {
	return t.resumable[index]
}

// canContainText reports whether parsing can produce an element with the given
// index that contains a text node.
func (t *elementTables) canContainText(index int) bool {
	return t.textContentModel[index]&textContentModelText != 0
}

// canContainPlainText reports whether parsing can produce an element with the
// given index that contains a text node that has human readable text instead of
// script or style source code.
func (t *elementTables) canContainPlainText(index int) bool {
	if t.textContentModel[index]&textContentModelPlainText == 0 {
		return false
	}
	// The iframe's content is specified in very odd ways
	// https://dev.w3.org/html5/pf-summary/Overview.html#the-iframe-element
	// """
	// When used in HTML documents, the allowed content model of iframe
	// elements is text, except that invoking the HTML fragment parsing
	// algorithm with the iframe element as the context element and the text
	// contents as the input must result in a list of nodes that are all
	// phrasing content, with no parse errors having occurred, with no
	// script elements being anywhere in the list or as descendants of
	// elements in the list, and with all the elements in the list
	// (including their descendants) being themselves conforming.
	//
	// The iframe element must be empty in XML documents.
	// """
	//
	// The iframe can contain text so canContain is true, but the text is
	// not freeform plain text.  The latter has the effect of making
	// HtmlPolicyBuilder built policies disallow text inside iframe
	// elements.
	return index != t.iframeTag
}

func (t *elementTables) canContainComment(ix int) bool {
	return t.textContentModel[ix]&textContentModelComments != 0
}

func (t *elementTables) canContainCharacterReference(ix int) bool {
	return t.textContentModel[ix]&textContentModelEntities != 0
}

func (t *elementTables) isTextContentRaw(ix int) bool {
	return t.textContentModel[ix]&textContentModelRaw != 0
}

func (t *elementTables) isUnended(ix int) bool {
	return t.textContentModel[ix]&textContentModelUnended != 0
}

func (t *elementTables) isAlternateCloserFor(closeTag, openElement int) bool {
	return t.explicitClosers.get(openElement, closeTag)
}

func (t *elementTables) isClosedOnOpen(alreadyOpenElement, openTag int) bool {
	return t.closedOnOpen.get(alreadyOpenElement, openTag)
}

func (t *elementTables) isClosedOnClose(alreadyOpenElement, closeTag int) bool {
	return t.closedOnClose.get(alreadyOpenElement, closeTag)
}

// nElementTypes returns the number of element types, which is also the
// exclusive upper bound on element indices.
func (t *elementTables) nElementTypes() int {
	return len(t.canonNames)
}

// freeWrapper describes an element whose wrapper elements are implied when it
// is lexically nested within an ancestor.
type freeWrapper struct {
	desc int
	// allowedContainers is a bit set only as long as its highest member.
	allowedContainers []bool
	// implied holds the elements implied when the ancestor is not allowed.
	implied []int
	// pastEndCountsAsAllowed reports whether an ancestor whose index lies past
	// the end of allowedContainers counts as allowed, the reading the table
	// parts' wrappers keep; false for the select and list wrappers, whose set is
	// exact.
	pastEndCountsAsAllowed bool
}

func newFreeWrapper(desc int, allowedContainers, implied []int, pastEndCountsAsAllowed bool) freeWrapper {
	maxAllowedContainer := -1
	for _, allowedContainer := range allowedContainers {
		if allowedContainer > maxAllowedContainer {
			maxAllowedContainer = allowedContainer
		}
	}
	bits := make([]bool, maxAllowedContainer+1)
	for _, allowedContainer := range allowedContainers {
		bits[allowedContainer] = true
	}
	return freeWrapper{
		desc:                   desc,
		allowedContainers:      bits,
		implied:                implied,
		pastEndCountsAsAllowed: pastEndCountsAsAllowed,
	}
}

// zeroInts is the empty element index list.
var zeroInts []int

// impliedElementsFor returns the elements in order which are implicitly opened
// when a descendant tag is lexically nested within an ancestor.
func (t *elementTables) impliedElementsFor(anc, desc int) []int {
	// <style> and <script> are allowed anywhere.
	if desc == t.scriptTag || desc == t.styleTag {
		return zeroInts
	}

	// It's dangerous to allow free <li> tags because of the way an <li>
	// implies a </li> if there is an <li> on the parse stack without a
	// LIST_SCOPE element in the middle.

	// Since we don't control the context in which sanitized HTML is embedded,
	// we can't assume that there isn't a containing <li> tag before parsing
	// starts, so we make sure we never produce an <li> or <td> without a
	// corresponding LIST or TABLE scope element on the stack.
	// <select> is not a scope for <option> elements, but we do that too for
	// symmetry and as an extra degree of safety against future spec changes.
	wrapper := freeWrapper{desc: -1}
	if desc != textNode && desc < len(t.freeWrappers) {
		wrapper = t.freeWrappers[desc]
	}
	if wrapper.desc >= 0 {
		// The allowed containers are a bit set only as long as its highest
		// member.  For the select and list wrappers an ancestor past its end
		// is not among them: reading it as one left an option under a span,
		// a th or a ul, and a list item under a var, without its select or
		// list, and under a list the list's own item was implied instead,
		// which the next pass then wrapped (#492).  For a table part the
		// balancer returns to a table in scope before consulting this, and
		// its handling of parts in dropped tables was built on the old
		// reading, so an ancestor past the end still counts as allowed there.
		allowedContainer := wrapper.pastEndCountsAsAllowed
		if anc < len(wrapper.allowedContainers) {
			allowedContainer = wrapper.allowedContainers[anc]
		}
		if !allowedContainer {
			return wrapper.implied
		}
	}

	if desc != textNode {
		implied := t.impliedElementsTable.getElementIndexList(anc, desc)
		// This handles the table case at least
		if len(implied) != 0 {
			return implied
		}
	}

	// If we require above that all <li>s appear in a <ul> or <ol> then
	// for symmetry, we require here that all content of a <ul> or <ol> appear
	// nested in a <li>.
	// This does not have the same security implications as the above, but is
	// symmetric.
	if (anc == t.olTag || anc == t.ulTag) && desc != t.liTag {
		return t.liTagArr
	}
	// A browser ignores the tags of most other children of a <select> and
	// keeps their text inside it.  Any child but an <option> is answered
	// with a list item so that the tag balancer, below a policy, nests it
	// inside the select the way a browser nests the text, instead of closing
	// the select for it.  That item is a synthetic container, not a browser
	// element and not an <option>: the balancer keeps it on its own stack
	// and never emits it, since an emitted one grew a list level on every
	// pass and hid the select from its end tag (#492).  With no policy below
	// to drop it the balancer skips the item and closes the select instead.
	if anc == t.selectTag && desc != t.optionTag {
		return t.liTagArr
	}
	return zeroInts
}

// denseElementBinaryMatrix maps two element indices to a boolean.
type denseElementBinaryMatrix struct {
	matrixLength int
	bits         []bool
}

func (m *denseElementBinaryMatrix) get(a, b int) bool {
	return m.bits[a*m.matrixLength+b]
}

// sparseElementToElements maps element indices to sets of the same.  Each row
// holds the key at index zero and a sorted set of values after it.
type sparseElementToElements [][]int

func (s sparseElementToElements) get(key, value int) bool {
	row := sort.Search(len(s), func(i int) bool { return s[i][0] >= key })
	if row == len(s) || s[row][0] != key {
		return false
	}
	arr := s[row]
	return binSearchRange(arr, 1, len(arr), value)
}

func binSearchRange(arr []int, leftIncl, rightExcl, value int) bool {
	lo, hi := leftIncl, rightExcl
	for lo < hi {
		mid := (lo + hi) >> 1
		el := arr[mid]
		delta := value - el
		if delta == 0 {
			return true
		} else if delta < 0 {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return false
}

// sparseElementMultitable maps an element and an element to a list of elements.
// Row a holds nil or an array whose first element is bIndex and whose remaining
// elements are the indices that (a, b) map to, in order.
type sparseElementMultitable [][][]int

func (s sparseElementMultitable) getElementIndexList(aIndex, bIndex int) []int {
	if aIndex < len(s) {
		aArrs := s[aIndex]
		bi := sort.Search(len(aArrs), func(i int) bool { return aArrs[i][0] >= bIndex })
		if bi < len(aArrs) && aArrs[bi][0] == bIndex {
			bIndexThenRow := aArrs[bi]
			return bIndexThenRow[1:]
		}
	}
	return zeroInts
}
