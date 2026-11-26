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

//go:generate go run ./empiricism/gentables -in empiricism/canned-data.json -out elementtables_canned.go

// textNode is the pseudo element index for text nodes.
const textNode = -1

// textContentModelBit describes a property of the content that could be added
// to an element as a result of a parse that includes its open tag.
type textContentModelBit byte

const (
	modelBitComments  textContentModelBit = 1
	modelBitEntities  textContentModelBit = 2
	modelBitRaw       textContentModelBit = 4
	modelBitText      textContentModelBit = 8
	modelBitUnended   textContentModelBit = 16
	modelBitPlainText textContentModelBit = 32
)

// elementTables holds metadata about HTML elements.
type elementTables struct {
	// names maps between element indices and element names.
	names *elementNames
	// canContainMatrix relates elements and the elements that can contain them.
	canContainMatrix *denseElementBinaryMatrix
	// closedOnCloseMatrix relates element names and the elements that are
	// closed when that close tag appears.
	closedOnCloseMatrix *denseElementBinaryMatrix
	// closedOnOpenMatrix relates element names and the elements that are
	// closed when that open tag appears.
	closedOnOpenMatrix *denseElementBinaryMatrix
	// explicitClosers holds close tags besides the tag itself which close the
	// tag.
	explicitClosers *sparseElementToElements
	// impliedElementsTable holds elements in order which are implicitly
	// opened when a descendant tag is lexically nested within an ancestor.
	impliedElementsTable *sparseElementMultitable
	// textContentModel is the kind of character data that can appear in an
	// element.
	textContentModel []textContentModelBit
	// resumableSet holds the elements that can be resumed after misnested
	// inline tags.
	resumableSet *denseElementSet

	dirTag, olTag, ulTag, liTag              int
	selectTag, optionTag, optgroupTag        int
	scriptTag, styleTag                      int
	tableTag, tbodyTag, tfootTag, theadTag   int
	trTag, tdTag, thTag, captionTag          int
	colTag, colgroupTag, iframeTag, templTag int

	freeWrappers []*freeWrapper
	liTagArr     []int
	// nofeatureElements holds <noscript>, <noframes> and <noembed>.
	nofeatureElements *denseElementSet
}

// newElementTables returns the tables derived from the given metadata.
func newElementTables(
	names *elementNames,
	canContain, closedOnClose, closedOnOpen *denseElementBinaryMatrix,
	explicitClosers *sparseElementToElements,
	impliedElements *sparseElementMultitable,
	textContentModel []textContentModelBit,
	resumable *denseElementSet,
) *elementTables {
	t := &elementTables{
		names:                names,
		canContainMatrix:     canContain,
		closedOnCloseMatrix:  closedOnClose,
		closedOnOpenMatrix:   closedOnOpen,
		explicitClosers:      explicitClosers,
		impliedElementsTable: impliedElements,
		textContentModel:     textContentModel,
		resumableSet:         resumable,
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
	t.templTag = t.indexForName("template")
	freeWrappers := []*freeWrapper{
		newFreeWrapper(t.liTag,
			[]int{t.dirTag, t.olTag, t.ulTag, t.liTag},
			[]int{t.ulTag}, false),
		newFreeWrapper(t.optionTag,
			[]int{t.selectTag, t.optgroupTag, t.optionTag, t.templTag},
			[]int{t.selectTag}, false),
		newFreeWrapper(t.optgroupTag,
			[]int{t.selectTag, t.optgroupTag, t.templTag},
			[]int{t.selectTag}, false),
		newFreeWrapper(t.tdTag,
			[]int{t.trTag, t.tdTag, t.thTag},
			[]int{t.tableTag, t.tbodyTag, t.trTag}, true),
		newFreeWrapper(t.thTag,
			[]int{t.trTag, t.tdTag, t.thTag},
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
		newFreeWrapper(t.captionTag,
			[]int{t.tableTag},
			[]int{t.tableTag}, true),
		newFreeWrapper(t.colTag,
			[]int{t.colgroupTag},
			[]int{t.tableTag, t.colgroupTag}, true),
		newFreeWrapper(t.colgroupTag,
			[]int{t.tableTag},
			[]int{t.tableTag}, true),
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
	nofeatureBits[t.indexForName("noscript")] = true
	nofeatureBits[t.indexForName("noframes")] = true
	nofeatureBits[t.indexForName("noembed")] = true
	t.nofeatureElements = &denseElementSet{bits: nofeatureBits}
	return t
}

// canContain reports whether parent can directly contain child.
func (t *elementTables) canContain(parent, child int) bool {
	if t.nofeatureElements.get(parent) {
		return true
	}
	if child == textNode {
		return t.canContainText(parent)
	}
	return t.canContainMatrix.get(parent, child)
}

// indexForName returns the element index for the element with the given name.
func (t *elementTables) indexForName(canonName string) int {
	return t.names.indexOf(canonName)
}

// canonNameForIndex returns the element name for the given element index.
func (t *elementTables) canonNameForIndex(index int) string {
	return t.names.canonNames[index]
}

// resumable reports whether the element can be resumed after misnested
// inline tags.
func (t *elementTables) resumable(index int) bool {
	return t.resumableSet.get(index)
}

// canContainText reports whether parsing can produce an element with the
// given index that contains a text node.
func (t *elementTables) canContainText(index int) bool {
	return t.modelBit(index, modelBitText)
}

// canContainPlainText reports whether parsing can produce an element with the
// given index that contains a text node that has human readable text instead
// of script or style source code.
func (t *elementTables) canContainPlainText(index int) bool {
	return t.modelBit(index, modelBitPlainText) && index != t.iframeTag
}

func (t *elementTables) canContainComment(ix int) bool {
	return t.modelBit(ix, modelBitComments)
}

func (t *elementTables) canContainCharacterReference(ix int) bool {
	return t.modelBit(ix, modelBitEntities)
}

// isTextContentRaw reports whether things that look like tags when they
// appear lexically within the element do in fact parse to tags.
func (t *elementTables) isTextContentRaw(ix int) bool {
	return t.modelBit(ix, modelBitRaw)
}

// isUnended reports whether parsing the element always proceeds to the end of
// input.
func (t *elementTables) isUnended(ix int) bool {
	return t.modelBit(ix, modelBitUnended)
}

// modelBit reports whether the given model bit is allowed within the element.
func (t *elementTables) modelBit(elementIndex int, bit textContentModelBit) bool {
	return t.textContentModel[elementIndex]&bit != 0
}

func (t *elementTables) isAlternateCloserFor(closeTag, openElement int) bool {
	return t.explicitClosers.get(openElement, closeTag)
}

func (t *elementTables) closedOnOpen(alreadyOpenElement, openTag int) bool {
	return t.closedOnOpenMatrix.get(alreadyOpenElement, openTag)
}

func (t *elementTables) closedOnClose(alreadyOpenElement, closeTag int) bool {
	return t.closedOnCloseMatrix.get(alreadyOpenElement, closeTag)
}

// nElementTypes is the number of element types, which is also the exclusive
// upper bound on element indices.
func (t *elementTables) nElementTypes() int {
	return len(t.names.canonNames)
}

// freeWrapper is an element that a browser wraps in an implied ancestor
// unless it already appears in one of a few containers.
type freeWrapper struct {
	desc              int
	allowedContainers []bool
	implied           []int
	// pastEndCountsAsAllowed says whether an ancestor whose index lies past
	// the end of allowedContainers counts as allowed, the reading the table
	// parts' wrappers keep; it is false for the select and list wrappers,
	// whose set is exact.
	pastEndCountsAsAllowed bool
}

func newFreeWrapper(desc int, allowedContainers, implied []int, pastEndCountsAsAllowed bool) *freeWrapper {
	maxAllowedContainer := -1
	for _, c := range allowedContainers {
		if c > maxAllowedContainer {
			maxAllowedContainer = c
		}
	}
	allowed := make([]bool, maxAllowedContainer+1)
	for _, c := range allowedContainers {
		allowed[c] = true
	}
	return &freeWrapper{
		desc:                   desc,
		allowedContainers:      allowed,
		implied:                implied,
		pastEndCountsAsAllowed: pastEndCountsAsAllowed,
	}
}

// zeroInts is the empty element index list.
var zeroInts = []int{}

// impliedElements returns the elements in order which are implicitly opened
// when the descendant tag desc is lexically nested within the ancestor anc.
func (t *elementTables) impliedElements(anc, desc int) []int {
	if desc == t.scriptTag || desc == t.styleTag {
		return zeroInts
	}
	var wrapper *freeWrapper
	if desc != textNode && desc < len(t.freeWrappers) {
		wrapper = t.freeWrappers[desc]
	}
	if wrapper != nil {
		allowedContainer := wrapper.pastEndCountsAsAllowed
		if anc < len(wrapper.allowedContainers) {
			allowedContainer = wrapper.allowedContainers[anc]
		}
		if !allowedContainer {
			return wrapper.implied
		}
	}
	if desc != textNode {
		if implied := t.impliedElementsTable.getElementIndexList(anc, desc); len(implied) != 0 {
			return implied
		}
	}
	if (anc == t.olTag || anc == t.ulTag) && desc != t.liTag {
		return t.liTagArr
	}
	if anc == t.selectTag && desc != t.optionTag {
		return t.liTagArr
	}
	return zeroInts
}

// htmlElementTables returns the HTML metadata instance.
func htmlElementTables() *elementTables {
	return cannedTables
}

// customElementName is the placeholder name for any element name not defined
// by the HTML specification or any similar document.
const customElementName = "xcustom"

// elementNames maps between element indices and element names.
type elementNames struct {
	// canonNames holds canonical element names by element index.
	canonNames  []string
	nameToIndex map[string]int
	customIndex int
}

// newElementNames returns the mapping for the given canonical names, which
// must include the custom element name.
func newElementNames(canonNames []string) *elementNames {
	names := &elementNames{canonNames: canonNames, nameToIndex: make(map[string]int, len(canonNames)), customIndex: -1}
	for i, name := range canonNames {
		names.nameToIndex[name] = i
		if name == customElementName {
			names.customIndex = i
		}
	}
	if names.customIndex < 0 {
		panic("no custom element index")
	}
	return names
}

// indexOf returns the index of the given element name or otherwise the index
// of the custom element name.
func (n *elementNames) indexOf(canonName string) int {
	if i, ok := n.nameToIndex[canonName]; ok {
		return i
	}
	return n.customIndex
}

// denseElementBinaryMatrix yields a boolean given two element names.
type denseElementBinaryMatrix struct {
	matrixLength int
	bits         []bool
}

// newDenseElementBinaryMatrix returns the square matrix of the given bits.
func newDenseElementBinaryMatrix(bits []bool, matrixLength int) *denseElementBinaryMatrix {
	if len(bits) != matrixLength*matrixLength {
		panic("invalid matrix size")
	}
	return &denseElementBinaryMatrix{matrixLength, bits}
}

// get returns the bit for the element name indices a and b.
func (m *denseElementBinaryMatrix) get(a, b int) bool {
	return m.bits[a*m.matrixLength+b]
}

// denseElementSet is a set of elements.
type denseElementSet struct {
	bits []bool
}

// get reports whether the element at index i is in the set.
func (s *denseElementSet) get(i int) bool {
	return s.bits[i]
}

// sparseElementToElements maps element indices to sets of the same.  Its rows
// are sorted by their zeroth element, which is the key, and each row from the
// first element on is a sorted set of values.
type sparseElementToElements struct {
	arrs [][]int
}

func (s *sparseElementToElements) get(key, value int) bool {
	row := searchByZeroth(s.arrs, key)
	if row < 0 {
		return false
	}
	arr := s.arrs[row]
	return binSearchRange(arr, 1, len(arr), value)
}

// sparseElementMultitable maps an element and an element to a list of
// elements.  arrs[aIndex] is nil or rows sorted by their zeroth element,
// which is bIndex, with the mapped element indices in order after it.
type sparseElementMultitable struct {
	arrs [][][]int
}

// getElementIndexList returns the element indices mapped to by
// (aIndex, bIndex).
func (s *sparseElementMultitable) getElementIndexList(aIndex, bIndex int) []int {
	if aIndex >= 0 && aIndex < len(s.arrs) {
		aArrs := s.arrs[aIndex]
		if bi := searchByZeroth(aArrs, bIndex); bi >= 0 {
			return aArrs[bi][1:]
		}
	}
	return zeroInts
}

// searchByZeroth returns the index of the row of arrs whose zeroth element is
// key, or a negative number if there is none.
func searchByZeroth(arrs [][]int, key int) int {
	lo, hi := 0, len(arrs)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		el := arrs[mid][0]
		if el == key {
			return mid
		} else if key < el {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return -1
}

// binSearchRange reports whether value appears in the sorted range
// arr[leftIncl:rightExcl].
func binSearchRange(arr []int, leftIncl, rightExcl, value int) bool {
	lo, hi := leftIncl, rightExcl
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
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

// unpackBits unpacks a []bool of the given length from an array of words.
// This allows us to store largish tables in relatively little source.
func unpackBits(packed []uint32, length int) []bool {
	bools := make([]bool, length)
	for i := 0; i < length; i++ {
		bools[i] = packed[i>>5]&(1<<(uint(i)&0x1f)) != 0
	}
	return bools
}
