package sanitize

import "testing"

// elementTableTest is the element name index the original loaded once from the
// generated tables and held in a field.
var elementTableTest = tables

// ix is the element name index of nm, as the original's helper was.
func ix(nm string) int {
	return elementTableTest.indexForName(nm)
}

func TestElementNames(t *testing.T) {
	assertTrue(t, ix("a") != ix("b"))
	assertTrue(t, ix("p") != ix("q"))
	assertTrue(t, ix("customclass") >= 0)

	for ei, nei := 0, elementTableTest.nElementTypes(); ei < nei; ei++ {
		s := elementTableTest.canonNameForIndex(ei)
		assertEqMsg(t, ei, elementTableTest.indexForName(s), s)
	}
}

func TestCanAppearIn(t *testing.T) {
	assertFalse(t, elementTableTest.canContain(ix("a"), ix("a")))
	assertFalse(t, elementTableTest.canContain(ix("p"), ix("p")))
	assertTrue(t, elementTableTest.canContain(ix("a"), ix("p")))
	assertTrue(t, elementTableTest.canContain(ix("a"), ix("p")))

	assertTrue(t, elementTableTest.canContain(ix("span"), ix("div")))
	assertTrue(t, elementTableTest.canContain(ix("div"), ix("span")))
	assertTrue(t, elementTableTest.canContain(ix("span"), ix("span")))

	assertTrue(t, elementTableTest.canContain(ix("tr"), ix("td")))
	assertFalse(t, elementTableTest.canContain(ix("span"), ix("td")))
	assertFalse(t, elementTableTest.canContain(ix("div"), ix("td")))

	assertTrue(t, elementTableTest.canContain(ix("html"), ix("body")))
	assertTrue(t, elementTableTest.canContain(ix("html"), ix("head")))
	assertFalse(t, elementTableTest.canContain(ix("body"), ix("html")))
	assertTrue(t, elementTableTest.canContain(ix("body"), ix("p")))
}

func TestCanBodyContain(t *testing.T) {
	assertTrue(t, elementTableTest.canContain(ix("body"), ix("a")))
	assertTrue(t, elementTableTest.canContain(ix("body"), ix("p")))
	assertTrue(t, elementTableTest.canContain(ix("body"), ix("table")))
	assertFalse(t, elementTableTest.canContain(ix("body"), ix("tr")))
	assertFalse(t, elementTableTest.canContain(ix("body"), ix("html")))
}

// TestTemplateContainment checks the content model of a template, which the
// browser probe that generates the tables cannot see into, so it used to record
// a template as holding nothing and the balancer hoisted every child out to be
// a sibling (#113).  Its content model is that of flow content plus the table
// parts the "in template" insertion mode accepts.
func TestTemplateContainment(t *testing.T) {
	template := ix("template")
	for _, child := range []string{
		"a", "b", "div", "p", "span", "table", "template",
		"caption", "colgroup", "col", "thead", "tbody", "tr", "td", "th",
		"script", "style", "ul", "li",
	} {
		assertTrueMsg(t, child, elementTableTest.canContain(template, ix(child)))
	}
	for _, child := range []string{
		"html", "head", "body", "frameset", "frame",
	} {
		assertFalseMsg(t, child, !elementTableTest.canContain(template, ix(child)))
	}
	assertTrue(t, elementTableTest.canContainText(template))
	assertTrue(t, elementTableTest.canContainComment(template))
	assertTrue(t, elementTableTest.canContainPlainText(template))
	assertFalse(t, elementTableTest.isTextContentRaw(template))

	assertTrue(t, elementTableTest.canContain(ix("div"), template))
	assertTrue(t, elementTableTest.canContain(ix("body"), template))
	assertTrue(t, elementTableTest.canContain(ix("table"), template))
}

func TestExplicitClosers(t *testing.T) {
	h1 := ix("h1")
	h2 := ix("h2")
	h3 := ix("h3")
	h4 := ix("h4")
	h5 := ix("h5")
	h6 := ix("h6")
	for i, n := 0, elementTableTest.nElementTypes(); i < n; i++ {
		want := i == h2 || i == h3 || i == h4 || i == h5 || i == h6
		assertEqMsg(t, want, elementTableTest.isAlternateCloserFor(i, h1),
			elementTableTest.canonNameForIndex(i))
		assertFalse(t, elementTableTest.isAlternateCloserFor(i, ix("template")))
	}
}

// implied checks the elements that the balancer opens between the container and
// the child.
func implied(t *testing.T, anc, desc int) []int {
	t.Helper()
	return elementTableTest.impliedElementsFor(anc, desc)
}

func TestImpliedElements(t *testing.T) {
	assertEqSlice(t, implied(t, ix("table"), ix("td")),
		[]int{ix("table"), ix("tbody"), ix("tr")})
	assertEqSlice(t, implied(t, ix("table"), ix("th")),
		[]int{ix("table"), ix("tbody"), ix("tr")})
	assertEqSlice(t, implied(t, ix("table"), ix("tr")),
		[]int{ix("table"), ix("tbody")})
	assertEqSlice(t, implied(t, ix("table"), ix("thead")), []int{})
	assertEqSlice(t, implied(t, ix("ol"), ix("span")), []int{ix("li")})
	assertEqSlice(t, implied(t, ix("ul"), ix("span")), []int{ix("li")})
	assertEqSlice(t, implied(t, ix("td"), ix("td")), []int{})
	// The select and list wrappers apply under a container past the end of
	// the wrapper's set of allowed containers too (#492, item 9).
	assertEqSlice(t, implied(t, ix("ul"), ix("option")), []int{ix("select")})
	assertEqSlice(t, implied(t, ix("span"), ix("optgroup")), []int{ix("select")})
	assertEqSlice(t, implied(t, ix("td"), ix("option")), []int{ix("select")})
	assertEqSlice(t, implied(t, ix("var"), ix("li")), []int{ix("ul")})
	// A table part keeps the old reading past the end of its set: the
	// balancer returns it to a table in scope first.
	assertEqSlice(t, implied(t, ix("ul"), ix("td")), []int{ix("li")})
	// The containers that hold the element directly imply nothing.
	assertEqSlice(t, implied(t, ix("select"), ix("option")), []int{})
	assertEqSlice(t, implied(t, ix("ul"), ix("li")), []int{})
}

func TestTextContentModel(t *testing.T) {
	assertTrue(t, elementTableTest.canContainComment(ix("p")))
	assertFalse(t, elementTableTest.canContainComment(ix("script")))

	assertTrue(t, elementTableTest.canContainCharacterReference(ix("p")))
	assertTrue(t, elementTableTest.canContainCharacterReference(ix("textarea")))
	assertFalse(t, elementTableTest.canContainCharacterReference(ix("script")))

	assertTrue(t, elementTableTest.canContainText(ix("p")))
	assertTrue(t, elementTableTest.canContainText(ix("script")))
	assertFalse(t, elementTableTest.canContainText(ix("br")))

	assertTrue(t, elementTableTest.isTextContentRaw(ix("script")))
	assertTrue(t, elementTableTest.isTextContentRaw(ix("iframe")))
	assertTrue(t, elementTableTest.isTextContentRaw(ix("textarea")))
	assertFalse(t, elementTableTest.isTextContentRaw(ix("p")))

	assertTrue(t, elementTableTest.isUnended(ix("plaintext")))
	assertFalse(t, elementTableTest.isUnended(ix("script")))
}
