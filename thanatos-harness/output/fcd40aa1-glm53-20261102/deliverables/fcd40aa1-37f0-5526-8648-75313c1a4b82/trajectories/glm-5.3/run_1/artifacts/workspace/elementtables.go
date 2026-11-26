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

//go:generate go run ./empiricism -in empiricism/canned-data.json -out elementtables_canned.go

package htmlsanitizer

import "sort"

// TextNode is the pseudo element index of a text node, used where the
// containment metadata is asked about character data.
const TextNode = -5

// CustomElementName is the placeholder name for any element name not defined by
// the HTML 5 specification or any similar document.
const CustomElementName = "xcustom"

// htmlElementTables holds metadata about the relationships between HTML
// elements: which elements can contain which, which close which, and which
// elements a browser implies between two that are lexically nested.
type htmlElementTables struct {
	// Maps element names to element indices and back.
	elementNames htmlElementNames
	// True iff element (row index) can contain element (column index).
	canContainMatrix denseElementBinaryMatrix
	// Relates element names and the elements that are closed when that close
	// tag appears.
	closedOnCloseMatrix denseElementBinaryMatrix
	// Relates element names and the elements that are closed when that open
	// tag appears.
	closedOnOpenMatrix denseElementBinaryMatrix
	// Close tags besides the tag itself which close the tag.
	explicitClosersTable sparseElementToElements
	// Elements in order which are implicitly opened when a descendant tag is
	// lexically nested within an ancestor.
	impliedElementsTable sparseElementMultitable
	// The kind of character data that can appear in an element.
	textContentModelBits textContentModel
	// The elements that can be resumed after misnested inline tags.
	resumableSet denseElementSet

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

	freeWrappers []*freeWrapper

	liTagArr []int

	// noscript, noframes and friends.
	nofeatureElements denseElementSet
}

// freeWrapper describes the elements that must wrap a given element that
// appears outside one of its allowed containers.
type freeWrapper struct {
	desc int
	// allowedContainers is a bit set only as long as its highest member.
	allowedContainers      []bool
	implied                []int
	pastEndCountsAsAllowed bool
}

func newHtmlElementTables(
	elementNames htmlElementNames,
	canContain denseElementBinaryMatrix,
	closedOnClose denseElementBinaryMatrix,
	closedOnOpen denseElementBinaryMatrix,
	explicitClosers sparseElementToElements,
	impliedElements sparseElementMultitable,
	textContentModel textContentModel,
	resumable denseElementSet,
) *htmlElementTables {
	t := &htmlElementTables{
		elementNames:         elementNames,
		canContainMatrix:     canContain,
		closedOnCloseMatrix:  closedOnClose,
		closedOnOpenMatrix:   closedOnOpen,
		explicitClosersTable: explicitClosers,
		impliedElementsTable: impliedElements,
		textContentModelBits: textContentModel,
		resumableSet:         resumable,
		tableTag:             elementNames.index("table"),
	}
	t.dirTag = elementNames.index("dir")
	t.olTag = elementNames.index("ol")
	t.ulTag = elementNames.index("ul")
	t.liTag = elementNames.index("li")
	t.selectTag = elementNames.index("select")
	t.optionTag = elementNames.index("option")
	t.optgroupTag = elementNames.index("optgroup")
	t.scriptTag = elementNames.index("script")
	t.styleTag = elementNames.index("style")
	t.tbodyTag = elementNames.index("tbody")
	t.tfootTag = elementNames.index("tfoot")
	t.theadTag = elementNames.index("thead")
	t.trTag = elementNames.index("tr")
	t.tdTag = elementNames.index("td")
	t.thTag = elementNames.index("th")
	t.captionTag = elementNames.index("caption")
	t.colTag = elementNames.index("col")
	t.colgroupTag = elementNames.index("colgroup")
	t.iframeTag = elementNames.index("iframe")
	t.templateTag = elementNames.index("template")

	freeWrappers := []*freeWrapper{
		{
			// liTag is allowed here since an li can appear when an li is on
			// top of the stack.  It will be popped and the new li will be
			// opened.
			desc: t.liTag,
			allowedContainers: t.allowedContainers(
				t.dirTag, t.olTag, t.ulTag, t.liTag),
			implied: []int{t.ulTag},
		},
		// A template's contents hold an option or optgroup directly, as a
		// select does.
		{
			desc:              t.optionTag,
			allowedContainers: t.allowedContainers(t.selectTag, t.optgroupTag, t.optionTag, t.templateTag),
			implied:           []int{t.selectTag},
		},
		{
			desc:              t.optgroupTag,
			allowedContainers: t.allowedContainers(t.selectTag, t.optgroupTag, t.templateTag),
			implied:           []int{t.selectTag},
		},
		{
			desc:                   t.tdTag,
			allowedContainers:      t.allowedContainers(t.trTag, t.tdTag, t.thTag),
			implied:                []int{t.tableTag, t.tbodyTag, t.trTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   t.thTag,
			allowedContainers:      t.allowedContainers(t.trTag, t.tdTag, t.thTag),
			implied:                []int{t.tableTag, t.tbodyTag, t.trTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   t.trTag,
			allowedContainers:      t.allowedContainers(t.tbodyTag, t.theadTag, t.tfootTag, t.trTag, t.tdTag, t.thTag),
			implied:                []int{t.tableTag, t.tbodyTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   t.tbodyTag,
			allowedContainers:      t.allowedContainers(t.tableTag, t.theadTag, t.tbodyTag, t.tfootTag),
			implied:                []int{t.tableTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   t.theadTag,
			allowedContainers:      t.allowedContainers(t.tableTag, t.theadTag, t.tbodyTag, t.tfootTag),
			implied:                []int{t.tableTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   t.tfootTag,
			allowedContainers:      t.allowedContainers(t.tableTag, t.theadTag, t.tbodyTag, t.tfootTag),
			implied:                []int{t.tableTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   t.captionTag,
			allowedContainers:      t.allowedContainers(t.tableTag),
			implied:                []int{t.tableTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   t.colTag,
			allowedContainers:      t.allowedContainers(t.colgroupTag),
			implied:                []int{t.tableTag, t.colgroupTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   t.colgroupTag,
			allowedContainers:      t.allowedContainers(t.tableTag),
			implied:                []int{t.tableTag},
			pastEndCountsAsAllowed: true,
		},
	}

	maxDescIdx := -1
	for _, w := range freeWrappers {
		if w.desc > maxDescIdx {
			maxDescIdx = w.desc
		}
	}
	t.freeWrappers = make([]*freeWrapper, maxDescIdx+1)
	for _, w := range freeWrappers {
		t.freeWrappers[w.desc] = w
	}
	t.liTagArr = []int{t.liTag}

	nofeatureBits := make([]bool, t.nElementTypes())
	nofeatureBits[elementNames.index("noscript")] = true
	nofeatureBits[elementNames.index("noframes")] = true
	nofeatureBits[elementNames.index("noembed")] = true
	t.nofeatureElements = denseElementSet(nofeatureBits)

	return t
}

func (t *htmlElementTables) allowedContainers(indices ...int) []bool {
	maxAllowedContainer := -1
	for _, c := range indices {
		if c > maxAllowedContainer {
			maxAllowedContainer = c
		}
	}
	bits := make([]bool, maxAllowedContainer+1)
	for _, c := range indices {
		bits[c] = true
	}
	return bits
}

// canContain reports whether parent can directly contain child.
func (t *htmlElementTables) canContain(parent, child int) bool {
	if t.nofeatureElements.get(parent) {
		// It's hard to interrogate a browser about the behavior of
		// noscript in scriptless mode using JavaScript, and the behavior of
		// noscript is more dangerous when in that mode, so we hardcode that
		// mode here as a worst case assumption.
		return true
	}
	if child == TextNode {
		return t.canContainText(parent)
	}
	return t.canContainMatrix.get(parent, child)
}

// index returns the element index for the element with the given name.
func (t *htmlElementTables) index(canonName string) int {
	return t.elementNames.index(canonName)
}

// canonNameForIndex returns the element name for the element with the given
// index.
func (t *htmlElementTables) canonNameForIndex(index int) string {
	return t.elementNames.canonNames[index]
}

// resumable reports whether the elements with the given index can be resumed
// after misnested inline tags.
func (t *htmlElementTables) resumable(index int) bool {
	return t.resumableSet.get(index)
}

// canContainText reports whether parsing can produce an element with the given
// index that contains a text node.
func (t *htmlElementTables) canContainText(index int) bool {
	return t.textContentModelBits.canContainText(index)
}

// canContainPlainText reports whether parsing can produce an element with the
// given index that contains a text node that has human readable text instead
// of script or style source code.
func (t *htmlElementTables) canContainPlainText(index int) bool {
	// The iframe's content is specified in very odd ways
	// https://dev.w3.org/html5/pf-summary/Overview.html#the-iframe-element
	// The iframe can contain text so canContain is true, but the text is not
	// freeform plain text.  The latter has the effect of making policies built
	// by the policy builder disallow text inside iframe elements.
	return t.textContentModelBits.canContainPlainText(index) && index != t.iframeTag
}

func (t *htmlElementTables) canContainComment(ix int) bool {
	return t.textContentModelBits.canContainComment(ix)
}

func (t *htmlElementTables) canContainCharacterReference(ix int) bool {
	return t.textContentModelBits.canContainEntities(ix)
}

func (t *htmlElementTables) isTextContentRaw(ix int) bool {
	return t.textContentModelBits.isRaw(ix)
}

func (t *htmlElementTables) isUnended(ix int) bool {
	return t.textContentModelBits.isUnended(ix)
}

func (t *htmlElementTables) isAlternateCloserFor(closeTag, openElement int) bool {
	return t.explicitClosersTable.get(openElement, closeTag)
}

func (t *htmlElementTables) closedOnOpen(alreadyOpenElement, openTag int) bool {
	return t.closedOnOpenMatrix.get(alreadyOpenElement, openTag)
}

func (t *htmlElementTables) closedOnClose(alreadyOpenElement, closeTag int) bool {
	return t.closedOnCloseMatrix.get(alreadyOpenElement, closeTag)
}

// nElementTypes is the number of element types which is also the exclusive
// upper bound on element indices.
func (t *htmlElementTables) nElementTypes() int {
	return len(t.elementNames.canonNames)
}

var zeroInts = []int{}

// impliedElements returns the elements in order which are implicitly opened
// when a descendant tag is lexically nested within an ancestor.
func (t *htmlElementTables) impliedElements(anc, desc int) []int {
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
	var wrapper *freeWrapper
	if desc != TextNode && desc < len(t.freeWrappers) {
		wrapper = t.freeWrappers[desc]
	}
	if wrapper != nil {
		// The allowed containers are a bit set only as long as its highest
		// member.  For the select and list wrappers an ancestor past its end
		// is not among them: reading it as one left an option under a span,
		// a th or a ul, and a list item under a var, without its select or
		// list, and under a list the list's own item was implied instead,
		// which the next pass then wrapped.  For a table part the balancer
		// returns to a table in scope before consulting this, and its
		// handling of parts in dropped tables was built on the old reading,
		// so an ancestor past the end still counts as allowed there.
		var allowedContainer bool
		if anc < len(wrapper.allowedContainers) {
			allowedContainer = wrapper.allowedContainers[anc]
		} else {
			allowedContainer = wrapper.pastEndCountsAsAllowed
		}
		if !allowedContainer {
			return wrapper.implied
		}
	}

	if desc != TextNode {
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
	// pass and hid the select from its end tag.  With no policy below
	// to drop it the balancer skips the item and closes the select instead.
	if anc == t.selectTag && desc != t.optionTag {
		return t.liTagArr
	}
	return zeroInts
}

// htmlElementTablesInst is the HTML metadata instance for the canned tables.
var htmlElementTablesInst = newHtmlElementTables(
	htmlElementNamesCanned,
	cannedCanContain,
	cannedClosedOnClose,
	cannedClosedOnOpen,
	cannedExplicitClosers,
	cannedImpliedElements,
	cannedTextContentModel,
	cannedResumable,
)

// metadata returns the HTML metadata instance.
func metadata() *htmlElementTables {
	return htmlElementTablesInst
}

// htmlElementNames maps between element indices and element names.
type htmlElementNames struct {
	// canonNames holds the canonical element names by element index.
	canonNames []string
	byName     map[string]int
}

func newHtmlElementNames(canonNames []string) htmlElementNames {
	n := htmlElementNames{canonNames: canonNames, byName: make(map[string]int, len(canonNames))}
	for i, name := range canonNames {
		n.byName[name] = i
	}
	return n
}

// index returns the index of the given element name or otherwise the index of
// the custom element name.
func (n htmlElementNames) index(canonName string) int {
	if i, ok := n.byName[canonName]; ok {
		return i
	}
	return n.byName[CustomElementName]
}

// denseElementBinaryMatrix, given two element indices, yields a boolean.
type denseElementBinaryMatrix struct {
	matrixLength int
	bits         []bool
}

func newDenseElementBinaryMatrix(bits []bool, matrixLength int) denseElementBinaryMatrix {
	if len(bits) != matrixLength*matrixLength {
		panic("Invalid matrix size")
	}
	return denseElementBinaryMatrix{matrixLength: matrixLength, bits: bits}
}

func (m denseElementBinaryMatrix) get(a, b int) bool {
	return m.bits[a*m.matrixLength+b]
}

// denseElementSet is a set of elements.
type denseElementSet []bool

func (s denseElementSet) get(i int) bool {
	return s[i]
}

// unpack unpacks a []bool from a slice of packed 32-bit words.
func unpack(packed []uint32, length int) []bool {
	bools := make([]bool, length)
	for i := 0; i < length; i++ {
		bools[i] = packed[i>>5]&(1<<(i&0x1f)) != 0
	}
	return bools
}

// sparseElementToElements maps element indices to sets of the same.  Its rows
// are sorted by zero-th element, which is the key, and each row from the first
// element on is a sorted set of values.
type sparseElementToElements [][]int

func newSparseElementToElements(arrs [][]int) sparseElementToElements {
	for i, arr := range arrs {
		if i != 0 && arr[0] <= arrs[i-1][0] {
			panic("Non sorted array")
		}
	}
	return sparseElementToElements(arrs)
}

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

// sparseElementMultitable maps element pairs to lists of elements: arrs[a] is
// an array sorted by first element such that the first element is bIndex and
// the elements after the zero-th are the element indices that (aIndex,
// bIndex) map to in order.
type sparseElementMultitable [][][]int

func newSparseElementMultitable(arrs [][][]int) sparseElementMultitable {
	for j, arr := range arrs {
		if arr == nil {
			arrs[j] = zeroIntArrs
			continue
		}
		for i, row := range arr {
			if i != 0 && row[0] <= arr[i-1][0] {
				panic("Illegal array state")
			}
		}
	}
	return sparseElementMultitable(arrs)
}

var zeroIntArrs = [][]int{}

// getElementIndexList returns the element indices mapped to by (aIndex,
// bIndex).
func (s sparseElementMultitable) getElementIndexList(aIndex, bIndex int) []int {
	if aIndex < len(s) {
		aArrs := s[aIndex]
		bi := sort.Search(len(aArrs), func(i int) bool { return aArrs[i][0] >= bIndex })
		if bi < len(aArrs) && aArrs[bi][0] == bIndex {
			bIndexThenRow := aArrs[bi]
			row := make([]int, len(bIndexThenRow)-1)
			copy(row, bIndexThenRow[1:])
			return row
		}
	}
	return zeroInts
}

// textContentModelBit is a single bit used internally to identify a kind of
// character data an element can contain.
type textContentModelBit int

const (
	commentsBit  textContentModelBit = 1
	entitiesBit  textContentModelBit = 2
	rawBit       textContentModelBit = 4
	textBit      textContentModelBit = 8
	unendedBit   textContentModelBit = 16
	plainTextBit textContentModelBit = 32
)

// textContentModel describes, for each element, the kinds of character data it
// can contain.
type textContentModel []byte

// canContainComment reports whether <!--...-> parses to a comment when it
// appears in the identified element.
func (m textContentModel) canContainComment(elementIndex int) bool {
	return 0 != (m[elementIndex] & byte(commentsBit))
}

// canContainEntities reports whether &amp; parses to an HTML character
// reference when it appears in the identified element.
func (m textContentModel) canContainEntities(elementIndex int) bool {
	return 0 != (m[elementIndex] & byte(entitiesBit))
}

// canContainText reports whether parsing can produce an element with the given
// index that contains a text node.
func (m textContentModel) canContainText(elementIndex int) bool {
	return 0 != (m[elementIndex] & byte(textBit))
}

// canContainPlainText reports whether parsing can produce an element with the
// given index that contains a text node that has human readable text instead
// of script or style source code.
func (m textContentModel) canContainPlainText(elementIndex int) bool {
	return 0 != (m[elementIndex] & byte(plainTextBit))
}

// isRaw reports whether things that look like tags when they appear lexically
// within the element do in fact parse to tags.
func (m textContentModel) isRaw(elementIndex int) bool {
	return 0 != (m[elementIndex] & byte(rawBit))
}

// isUnended reports whether parsing the element always proceeds to the end of
// input.
func (m textContentModel) isUnended(elementIndex int) bool {
	return 0 != (m[elementIndex] & byte(unendedBit))
}
