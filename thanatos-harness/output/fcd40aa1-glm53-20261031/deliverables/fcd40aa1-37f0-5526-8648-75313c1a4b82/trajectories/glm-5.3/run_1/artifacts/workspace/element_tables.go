package sanitizer

//go:generate go run ./empiricism/generate

import "sort"

// Metadata about HTML elements, extracted by interrogating a browser via
// empiricism/html-containment.html, which does a good job of extracting the
// relationships between elements.  It doesn't do such a good job with
// understanding the scoping relationships between elements, so some tables
// are hard-coded from the HTML 5 spec to allow embedding regardless of the
// element scoping relationships that the browser probe found.

// textNode is the pseudo element index for text nodes.
const textNode = -1

// elementTables relates element indices to the elements that can contain
// them, to the elements their tags close, and to the kinds of text they can
// hold.
type elementTables struct {
	names             elementNames
	canContainMat     denseElementBinaryMatrix
	closedOnCloseMat  denseElementBinaryMatrix
	closedOnOpenMat   denseElementBinaryMatrix
	explicitClosers   sparseElementToElements
	impliedElements   sparseElementMultitable
	textContentModel  textContentModel
	resumable         denseElementSet
	freeWrappers      []*freeWrapper
	liTagArr          []int
	nofeatureElements denseElementSet
}

// freeWrapper records the elements that a given element is allowed to nest
// directly inside, and the elements that must be implied when it appears
// elsewhere.
type freeWrapper struct {
	// desc is the index of the element the wrapper is about.
	desc int
	// allowedContainers has a bit for each allowed container index, up to the
	// highest allowed container.
	allowedContainers []bool
	// implied are the elements implied when the element appears outside one
	// of its allowed containers.
	implied []int
	// pastEndCountsAsAllowed is whether an ancestor whose index lies past the
	// end of allowedContainers counts as allowed, the reading the table
	// parts' wrappers keep; false for the select and list wrappers, whose
	// set is exact.
	pastEndCountsAsAllowed bool
}

var elementTablesData = newElementTables()

// elementTablesFor returns the HTML metadata instance.
func elementTablesFor() *elementTables { return elementTablesData }

func newElementTables() *elementTables {
	dim := len(cannedElementNames)
	t := &elementTables{
		names:            newElementNames(cannedElementNames),
		canContainMat:    newDenseElementBinaryMatrix(unpack(cannedCanContain, dim*dim), dim),
		closedOnCloseMat: newDenseElementBinaryMatrix(unpack(cannedClosedOnClose, dim*dim), dim),
		closedOnOpenMat:  newDenseElementBinaryMatrix(unpack(cannedClosedOnOpen, dim*dim), dim),
		explicitClosers:  newSparseElementToElements(cannedExplicitClosers),
		impliedElements:  newSparseElementMultitable(cannedImpliedElements),
		textContentModel: newTextContentModel(cannedTextContentModel),
		resumable:        newDenseElementSet(unpack(cannedResumable, dim)),
	}

	dirTag := t.indexForName("dir")
	olTag := t.indexForName("ol")
	ulTag := t.indexForName("ul")
	liTag := t.indexForName("li")
	selectTag := t.indexForName("select")
	optionTag := t.indexForName("option")
	optgroupTag := t.indexForName("optgroup")
	tableTag := t.indexForName("table")
	tbodyTag := t.indexForName("tbody")
	tfootTag := t.indexForName("tfoot")
	theadTag := t.indexForName("thead")
	trTag := t.indexForName("tr")
	tdTag := t.indexForName("td")
	thTag := t.indexForName("th")
	captionTag := t.indexForName("caption")
	colTag := t.indexForName("col")
	colgroupTag := t.indexForName("colgroup")

	freeWrappers := []freeWrapper{
		{
			// liTag is allowed inside li since an li can appear when an li is
			// on top of the stack.  It will be popped and the new li will be
			// opened.
			desc:              liTag,
			allowedContainers: bitSet(dirTag, olTag, ulTag, liTag),
			implied:           []int{ulTag},
		},
		{
			// A template's contents hold an option or optgroup directly, as a
			// select does.
			desc:              optionTag,
			allowedContainers: bitSet(selectTag, optgroupTag, optionTag, templateTag(t)),
			implied:           []int{selectTag},
		},
		{
			desc:              optgroupTag,
			allowedContainers: bitSet(selectTag, optgroupTag, templateTag(t)),
			implied:           []int{selectTag},
		},
		{
			desc:                   tdTag,
			allowedContainers:      bitSet(trTag, tdTag, thTag),
			implied:                []int{tableTag, tbodyTag, trTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   thTag,
			allowedContainers:      bitSet(trTag, tdTag, thTag),
			implied:                []int{tableTag, tbodyTag, trTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   trTag,
			allowedContainers:      bitSet(tbodyTag, theadTag, tfootTag, trTag, tdTag, thTag),
			implied:                []int{tableTag, tbodyTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   tbodyTag,
			allowedContainers:      bitSet(tableTag, theadTag, tbodyTag, tfootTag),
			implied:                []int{tableTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   theadTag,
			allowedContainers:      bitSet(tableTag, theadTag, tbodyTag, tfootTag),
			implied:                []int{tableTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   tfootTag,
			allowedContainers:      bitSet(tableTag, theadTag, tbodyTag, tfootTag),
			implied:                []int{tableTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   captionTag,
			allowedContainers:      bitSet(tableTag),
			implied:                []int{tableTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   colTag,
			allowedContainers:      bitSet(colgroupTag),
			implied:                []int{tableTag, colgroupTag},
			pastEndCountsAsAllowed: true,
		},
		{
			desc:                   colgroupTag,
			allowedContainers:      bitSet(tableTag),
			implied:                []int{tableTag},
			pastEndCountsAsAllowed: true,
		},
	}
	maxDescIdx := -1
	for _, w := range freeWrappers {
		if w.desc > maxDescIdx {
			maxDescIdx = w.desc
		}
	}
	// freeWrappers holds one entry per element index, nil where the element
	// has no wrapper, as the original's array of nulls.
	wrapperTable := make([]*freeWrapper, maxDescIdx+1)
	for _, w := range freeWrappers {
		w := w
		wrapperTable[w.desc] = &w
	}
	t.freeWrappers = wrapperTable

	t.liTagArr = []int{liTag}

	n := t.nElementTypes()
	nofeatureBits := make([]bool, n)
	nofeatureBits[t.indexForName("noscript")] = true
	nofeatureBits[t.indexForName("noframes")] = true
	nofeatureBits[t.indexForName("noembed")] = true
	t.nofeatureElements = newDenseElementSet(nofeatureBits)
	return t
}

func templateTag(t *elementTables) int { return t.indexForName("template") }

// bitSet returns a bit set holding the given indices.
func bitSet(indices ...int) []bool {
	max := -1
	for _, i := range indices {
		if i > max {
			max = i
		}
	}
	bits := make([]bool, max+1)
	for _, i := range indices {
		bits[i] = true
	}
	return bits
}

// canContain reports whether parent can directly contain child.
func (t *elementTables) canContain(parent, child int) bool {
	if t.nofeatureElements.get(parent) {
		// It's hard to interrogate a browser about the behavior of <noscript>
		// in scriptless mode using JavaScript, and the behavior of
		// <noscript> is more dangerous when in that mode, so we hardcode that
		// mode here as a worst case assumption.
		return true
	}
	if child == textNode {
		return t.canContainText(parent)
	}
	return t.canContainMat.get(parent, child)
}

// indexForName returns the element index for the element with the given
// canonical name.
func (t *elementTables) indexForName(canonName string) int {
	return t.names.getElementNameIndex(canonName)
}

// canonNameForIndex returns the canonical element name for the given index.
func (t *elementTables) canonNameForIndex(index int) string {
	return t.names.canonNames[index]
}

// resumableElement reports whether the element with the given index can be
// resumed after misnested inline tags.
func (t *elementTables) resumableElement(index int) bool {
	return t.resumable.get(index)
}

// canContainText reports whether parsing can produce an element with the
// given index that contains a text node.
func (t *elementTables) canContainText(index int) bool {
	return t.textContentModel.canContainText(index)
}

// canContainPlainText reports whether parsing can produce an element with the
// given index that contains a text node that has human readable text instead
// of script or style source code.
func (t *elementTables) canContainPlainText(index int) bool {
	return t.textContentModel.canContainPlainText(index) &&
		// The iframe's content is specified in very odd ways
		// https://dev.w3.org/html5/pf-summary/Overview.html#the-iframe-element
		// """
		// When used in HTML documents, the allowed content model of iframe
		// elements is text, except that invoking the HTML fragment parsing
		// algorithm with the iframe element as the context element and the
		// text contents as the input must result in a list of nodes that are
		// all phrasing content, with no parse errors having occurred, with no
		// script elements being anywhere in the list or as descendants of
		// elements in the list, and with all the elements in the list
		// (including their descendants) being themselves conforming.
		//
		// The iframe element must be empty in XML documents.
		// """
		//
		// The iframe can contain text so canContain is true, but the text is
		// not freeform plain text.  The latter has the effect of making policy
		// builder built policies disallow text inside iframe elements.
		index != t.indexForName("iframe")
}

func (t *elementTables) canContainComment(ix int) bool {
	return t.textContentModel.canContainComment(ix)
}

func (t *elementTables) canContainCharacterReference(ix int) bool {
	return t.textContentModel.canContainEntities(ix)
}

func (t *elementTables) isTextContentRaw(ix int) bool {
	return t.textContentModel.isRaw(ix)
}

func (t *elementTables) isUnended(ix int) bool {
	return t.textContentModel.isUnended(ix)
}

func (t *elementTables) isAlternateCloserFor(closeTag, openElement int) bool {
	return t.explicitClosers.get(openElement, closeTag)
}

func (t *elementTables) closedOnOpen(alreadyOpenElement, openTag int) bool {
	return t.closedOnOpenMat.get(alreadyOpenElement, openTag)
}

func (t *elementTables) closedOnClose(alreadyOpenElement, closeTag int) bool {
	return t.closedOnCloseMat.get(alreadyOpenElement, closeTag)
}

// nElementTypes returns the number of element types, which is also the
// exclusive upper bound on element indices.
func (t *elementTables) nElementTypes() int {
	return len(t.names.canonNames)
}

var zeroInts []int

// impliedElementList returns the elements that are implicitly opened when a
// descendant tag is lexically nested within an ancestor, in order.
func (t *elementTables) impliedElementList(anc, desc int) []int {
	// <style> and <script> are allowed anywhere.
	scriptTag := t.indexForName("script")
	styleTag := t.indexForName("style")
	if desc == scriptTag || desc == styleTag {
		return zeroInts
	}

	// It's dangerous to allow free <li> tags because of the way an <li>
	// implies a </li> if there is an <li> on the parse stack without a
	// LIST_SCOPE element in the middle.

	// Since we don't control the context in which sanitized HTML is
	// embedded, we can't assume that there isn't a containing <li> tag before
	// parsing starts, so we make sure we never produce an <li> or <td>
	// without a corresponding LIST or TABLE scope element on the stack.
	// <select> is not a scope for <option> elements, but we do that too for
	// symmetry and as an extra degree of safety against future spec changes.
	var wrapper *freeWrapper
	if desc != textNode && desc < len(t.freeWrappers) {
		wrapper = t.freeWrappers[desc]
	}
	if wrapper != nil {
		// The allowed containers are a bit set only as long as its highest
		// member.  For the select and list wrappers an ancestor past its end
		// is not among them: reading it as one left an option under a span, a
		// th or a ul, and a list item under a var, without its select or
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
		implied := t.impliedElements.getElementIndexList(anc, desc)
		// This handles the table case at least
		if len(implied) != 0 {
			return implied
		}
	}

	// If we require above that all <li>s appear in a <ul> or <ol> then for
	// symmetry, we require here that all content of a <ul> or <ol> appear
	// nested in a <li>.  This does not have the same security implications
	// as the above, but is symmetric.
	liTag := t.indexForName("li")
	if (anc == t.indexForName("ol") || anc == t.indexForName("ul")) && desc != liTag {
		return t.liTagArr
	}
	// A browser ignores the tags of most other children of a <select> and
	// keeps their text inside it.  Any child but an <option> is answered with
	// a list item so that the tag balancer, below a policy, nests it inside
	// the select the way a browser nests the text, instead of closing the
	// select for it.  That item is a synthetic container, not a browser
	// element and not an <option>: the balancer keeps it on its own stack and
	// never emits it, since an emitted one grew a list level on every pass
	// and hid the select from its end tag (#492).  With no policy below to
	// drop it the balancer skips the item and closes the select instead.
	if anc == t.indexForName("select") && desc != t.indexForName("option") {
		return t.liTagArr
	}
	return zeroInts
}

// elementNames maps between element indices and element names.
type elementNames struct {
	// canonNames are the canonical element names by element index.
	canonNames []string
	// canonNameToIndex maps a canonical name to its index, built lazily.
	canonNameToIndex map[string]int
	customElementIdx int
}

// customElementName is the placeholder name for any element name not defined
// by the HTML 5 specification or any similar document.
const customElementName = "xcustom"

func newElementNames(canonNames []string) elementNames {
	names := make([]string, len(canonNames))
	copy(names, canonNames)
	return elementNames{canonNames: names}
}

// getElementNameIndex returns the index of the given element name, or
// otherwise the index of the custom element name.
func (n *elementNames) getElementNameIndex(canonName string) int {
	if n.canonNameToIndex == nil {
		n.canonNameToIndex = make(map[string]int, len(n.canonNames))
		for i, name := range n.canonNames {
			n.canonNameToIndex[name] = i
		}
		n.customElementIdx = -1
		for i, name := range n.canonNames {
			if name == customElementName {
				n.customElementIdx = i
			}
		}
		if n.customElementIdx < 0 {
			panic("Negative element index")
		}
	}
	if index, ok := n.canonNameToIndex[canonName]; ok {
		return index
	}
	return n.customElementIdx
}

// denseElementBinaryMatrix yields a boolean for each pair of element indices.
type denseElementBinaryMatrix struct {
	matrixLength int
	bits         []bool
}

func newDenseElementBinaryMatrix(bits []bool, matrixLength int) denseElementBinaryMatrix {
	if len(bits) != matrixLength*matrixLength {
		panic("Invalid matrix size")
	}
	own := make([]bool, len(bits))
	copy(own, bits)
	return denseElementBinaryMatrix{matrixLength: matrixLength, bits: own}
}

func (m denseElementBinaryMatrix) get(a, b int) bool {
	if a < 0 || a >= m.matrixLength {
		panic("Invalid index for first element")
	}
	if b < 0 && b >= m.matrixLength {
		panic("Invalid index for second element")
	}
	return m.bits[a*m.matrixLength+b]
}

// denseElementSet is a set of elements.
type denseElementSet struct {
	bits []bool
}

func newDenseElementSet(bits []bool) denseElementSet {
	own := make([]bool, len(bits))
	copy(own, bits)
	return denseElementSet{bits: own}
}

// get reports whether the element at index i is in the set.
func (s denseElementSet) get(i int) bool {
	return s.bits[i]
}

// sparseElementToElements maps element indices to sets of the same.
//
// Each array of arrs starts with its key and continues with a sorted set of
// values; the arrays are sorted by key.
type sparseElementToElements struct {
	arrs [][]int
}

func newSparseElementToElements(arrs [][]int) sparseElementToElements {
	own := make([][]int, len(arrs))
	last := -1
	for i, arr := range arrs {
		own[i] = make([]int, len(arr))
		copy(own[i], arr)
		if last >= own[i][0] {
			panic("Non sorted array")
		}
		last = own[i][0]
		lastVal := -1
		for _, val := range own[i][1:] {
			if val <= lastVal {
				panic("Non sorted array")
			}
			lastVal = val
		}
	}
	return sparseElementToElements{arrs: own}
}

func (s sparseElementToElements) get(key, value int) bool {
	row := sort.Search(len(s.arrs), func(i int) bool { return s.arrs[i][0] >= key })
	if row == len(s.arrs) || s.arrs[row][0] != key {
		return false
	}
	arr := s.arrs[row]
	return binSearchRange(arr, 1, len(arr), value)
}

// binSearchRange reports whether value is in the sorted range
// [leftIncl, rightExcl) of arr.
func binSearchRange(arr []int, leftIncl, rightExcl, value int) bool {
	lo, hi := leftIncl, rightExcl
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		delta := value - arr[mid]
		switch {
		case delta == 0:
			return true
		case delta < 0:
			hi = mid
		default:
			lo = mid + 1
		}
	}
	return false
}

// sparseElementMultitable maps element to elements to lists of elements.
//
// arrs[aElementIndex] is nil or an array sorted by first element, such that
// the first element is bIndex and the elements after the zero-th are the
// element indices that (aElementIndex, bElementIndex) map to, in order.
type sparseElementMultitable struct {
	arrs [][][]int
}

func newSparseElementMultitable(arrs [][][]int) sparseElementMultitable {
	own := make([][][]int, len(arrs))
	for j, arrEl := range arrs {
		if arrEl == nil {
			continue
		}
		own[j] = make([][]int, len(arrEl))
		for i, row := range arrEl {
			own[j][i] = make([]int, len(row))
			copy(own[j][i], row)
			if i != 0 && own[j][i][0] <= own[j][i-1][0] {
				panic("Illegal array state")
			}
		}
	}
	return sparseElementMultitable{arrs: own}
}

// getElementIndexList returns the element indices mapped to by
// (aIndex, bIndex).
func (m sparseElementMultitable) getElementIndexList(aIndex, bIndex int) []int {
	if aIndex < len(m.arrs) {
		aArrs := m.arrs[aIndex]
		bi := sort.Search(len(aArrs), func(i int) bool { return aArrs[i][0] >= bIndex })
		if bi < len(aArrs) && aArrs[bi][0] == bIndex {
			row := aArrs[bi]
			return row[1:]
		}
	}
	return zeroInts
}

// textContentModel says, for each element, the kinds of character data it can
// contain.
type textContentModel struct {
	contentModelBitsPerElement []byte
}

func newTextContentModel(bits []byte) textContentModel {
	own := make([]byte, len(bits))
	copy(own, bits)
	return textContentModel{contentModelBitsPerElement: own}
}

// canContainComment reports whether "<!--...->" parses to a comment when it
// appears in the identified element.
func (m textContentModel) canContainComment(elementIndex int) bool {
	return 0 != m.contentModelBitsPerElement[elementIndex]&commentsBit
}

// canContainEntities reports whether "&amp;" parses to an HTML character
// reference when it appears in the identified element.
func (m textContentModel) canContainEntities(elementIndex int) bool {
	return 0 != m.contentModelBitsPerElement[elementIndex]&entitiesBit
}

// canContainText reports whether parsing can produce an element with the
// given index that contains a text node.
func (m textContentModel) canContainText(elementIndex int) bool {
	return 0 != m.contentModelBitsPerElement[elementIndex]&textBit
}

// canContainPlainText reports whether parsing can produce an element with
// the given index that contains a text node that has human readable text
// instead of script or style source code.
func (m textContentModel) canContainPlainText(elementIndex int) bool {
	return 0 != m.contentModelBitsPerElement[elementIndex]&plainTextBit
}

// isRaw reports whether things that look like tags when they appear lexically
// within the element do in fact parse to tags.
func (m textContentModel) isRaw(elementIndex int) bool {
	return 0 != m.contentModelBitsPerElement[elementIndex]&rawBit
}

// isUnended reports whether parsing the element always proceeds to the end of
// input.
func (m textContentModel) isUnended(elementIndex int) bool {
	return 0 != m.contentModelBitsPerElement[elementIndex]&unendedBit
}

// Bits of textContentModel's table, describing properties of the content that
// could be added to an element as a result of a parse that includes its open
// tag.
const (
	// commentsBit is for "<!--...->" parsing to a comment.
	commentsBit = 1
	// entitiesBit is for "&amp;" parsing to a character reference.
	entitiesBit = 2
	// rawBit is for things that look like tags parsing to tags.
	rawBit = 4
	// textBit is for text nodes.
	textBit = 8
	// unendedBit is for elements that run to the end of input.
	unendedBit = 16
	// plainTextBit is for human readable text rather than script or style
	// source code.
	plainTextBit = 32
)

// unpack unpacks a bool slice from an array of ints, which allows largish bit
// sets to be stored in relatively small numbers of literals.
func unpack(packed []int32, length int) []bool {
	bools := make([]bool, length)
	for i := 0; i < length; i++ {
		bools[i] = packed[i>>5]&(1<<(uint(i)&0x1f)) != 0
	}
	return bools
}
