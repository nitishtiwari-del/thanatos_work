package sanitize

import (
	"regexp"
	"strings"
	"testing"
)

// The original's tests parsed documents with nu.validator's HTML5 parser and
// walked the resulting DOM to describe what a browser sees in a document.  A
// Go module may only use the standard library, which has no HTML5 parser, so
// the tests here describe a document by the tree that Sanitize builds for it
// with a policy that lets everything through: the balancer that produces that
// tree is a faithful port of the original's, so the tree matches what a
// browser sees for the documents the tests use.  The one difference from the
// original is that the tree is built by the sanitizer's own balancer rather
// than by an independent parser, so a test that compares the tree of a
// document with the tree of the same document sanitized also checks that
// sanitizing is idempotent, and can no longer catch a balancer that agrees
// with itself but not with a browser.

// domNode is a node of the tree that parseAsBrowser builds: an element, a
// run of text, or the root of the tree.
type domNode struct {
	// typ is the kind of node.
	typ domNodeType
	// name is the element's name, as it appears in the event stream.
	name string
	// ns is the element's namespace URI, empty for HTML.
	ns string
	// attrs holds the element's attribute names and values, alternating.
	attrs []string
	// children are the nodes inside this one, in order.
	children []*domNode
	// value is the text of a text node.
	value string
	// integrationPoint marks an element whose content a browser parses with
	// HTML rules, so its children are in the HTML namespace: an SVG desc,
	// title or foreignObject, or a MathML annotation-xml whose encoding is
	// HTML.
	integrationPoint bool
	// mathTextIntegrationPoint marks a MathML text integration point: mi, mo,
	// mn, ms or mtext, which takes mglyph and malignmark in the MathML
	// namespace and everything else in the HTML namespace.
	mathTextIntegrationPoint bool
}

// domNodeType tells what kind of DOM node a domNode is.
type domNodeType uint8

const (
	// domDocument is the root of a parsed document.
	domDocument domNodeType = iota
	// domElement is an element node.
	domElement
	// domText is a text node.
	domText
)

// Namespace URIs of the foreign namespaces, as the original's namespace-aware
// tree dump reports them.
const (
	svgNamespaceURI  = "http://www.w3.org/2000/svg"
	mathNamespaceURI = "http://www.w3.org/1998/Math/MathML"
)

// treeBuilder is an event receiver that builds a domNode tree from the
// balanced event stream that Sanitize produces.
type treeBuilder struct {
	// root is the node the tree grows from; it stands for the document.
	root domNode
	// stack holds the open elements, root first.
	stack []*domNode
	// namespaces tells whether to work out each element's namespace.
	namespaces bool
}

// OpenDocument starts the tree.
func (b *treeBuilder) OpenDocument() {
	b.root = domNode{typ: domDocument}
	b.stack = []*domNode{&b.root}
}

// CloseDocument ends the tree.
func (b *treeBuilder) CloseDocument() {
	b.stack = nil
}

// OpenTag opens an element under the current node.
func (b *treeBuilder) OpenTag(elementName string, attrs *AttrList) {
	parent := b.stack[len(b.stack)-1]
	node := &domNode{
		typ:   domElement,
		name:  elementName,
		attrs: append([]string(nil), attrs.Pairs...),
	}
	if b.namespaces {
		node.ns, node.integrationPoint, node.mathTextIntegrationPoint =
			namespaceOf(elementName, node.attrs, parent)
	}
	parent.children = append(parent.children, node)
	b.stack = append(b.stack, node)
}

// CloseTag closes the innermost open element.
func (b *treeBuilder) CloseTag(elementName string) {
	if len(b.stack) > 1 {
		b.stack = b.stack[:len(b.stack)-1]
	}
}

// Text adds a run of text under the current node.
func (b *treeBuilder) Text(text string) {
	parent := b.stack[len(b.stack)-1]
	parent.children = append(parent.children, &domNode{typ: domText, value: text})
}

// namespaceOf returns the namespace of an element named elementName that a
// browser would put under parent, and whether that element is an integration
// point of either kind.  The empty namespace is HTML.
func namespaceOf(elementName string, attrs []string, parent *domNode) (string, bool, bool) {
        if elementName == "svg" {
                return svgNamespaceURI, false, false
        }
        if elementName == "math" {
                return mathNamespaceURI, false, false
        }
        if parent == nil || parent.typ != domElement || parent.ns == "" {
                return "", false, false
        }
        // A MathML text integration point takes mglyph and malignmark in the
        // MathML namespace and everything else in the HTML namespace.
        if parent.mathTextIntegrationPoint {
                if elementName == "mglyph" || elementName == "malignmark" {
                        return mathNamespaceURI, false, false
                }
                return "", false, false
        }
        // An HTML integration point's content is HTML.
        if parent.integrationPoint {
                return "", false, false
        }
        // Content of a foreign element stays foreign unless a browser would break
        // out of it.
        if breaksOutOfForeignContent(elementName, &AttrList{Pairs: attrs}) {
                return "", false, false
        }
        ns := parent.ns
        switch {
        case ns == svgNamespaceURI &&
                (elementName == "desc" || elementName == "title" ||
                        asciiEqualsIgnoreCase("foreignObject", elementName)):
                return ns, true, false
        case ns == mathNamespaceURI &&
                (elementName == "mi" || elementName == "mo" || elementName == "mn" ||
                        elementName == "ms" || elementName == "mtext"):
                return ns, false, true
        case ns == mathNamespaceURI && elementName == "annotation-xml":
                for i := 0; i+1 < len(attrs); i += 2 {
                        if attrs[i] == "encoding" &&
                                (asciiEqualsIgnoreCase("text/html", attrs[i+1]) ||
                                        asciiEqualsIgnoreCase("application/xhtml+xml", attrs[i+1])) {
                                return ns, true, false
                        }
                }
        }
        return ns, false, false
}

// isHtmlIntegrationPoint tells whether node is an HTML integration point as
// opposed to a MathML text integration point, which is needed to tell the two
// apart when deciding where mglyph and malignmark go.
func (n *domNode) isHtmlIntegrationPoint() bool {
	if n.ns == svgNamespaceURI {
		return n.name == "desc" || n.name == "title" ||
			asciiEqualsIgnoreCase("foreignObject", n.name)
	}
	return false
}

// parseAsBrowser describes a document by the tree a browser builds for it, as
// the original's tests did to compare a document with what sanitizing left of
// it.  Each element is a line "<name attr=value ...>", each run of text a line
// "\"text\"", and each level of the tree is indented two spaces more than the
// one above it.
func parseAsBrowser(html string) string {
	return parseAsBrowserWith(html, false)
}

// parseAsBrowserWithNamespaces is parseAsBrowser with foreign elements named
// with the namespace they are in: "svg:circle" and "math:mi" for instance.
func parseAsBrowserWithNamespaces(html string) string {
	return parseAsBrowserWith(html, true)
}

// parseAsBrowserWith is parseAsBrowser, and names foreign elements with their
// namespace when namespaces is true.
func parseAsBrowserWith(html string, namespaces bool) string {
	b := &treeBuilder{namespaces: namespaces}
	Sanitize(html, b)
	var sb strings.Builder
	appendTree(&b.root, "", &sb, namespaces)
	return sb.String()
}

// appendTree writes the tree rooted at node to sb, in the form described at
// parseAsBrowser.
func appendTree(node *domNode, indent string, sb *strings.Builder, namespaces bool) {
	switch node.typ {
	case domElement:
		name := node.name
		if namespaces {
			if node.ns == svgNamespaceURI {
				name = "svg:" + name
			} else if node.ns == mathNamespaceURI {
				name = "math:" + name
			}
		}
		sb.WriteString(indent)
		sb.WriteByte('<')
		sb.WriteString(name)
		for i := 0; i+1 < len(node.attrs); i += 2 {
			sb.WriteByte(' ')
			sb.WriteString(node.attrs[i])
			sb.WriteByte('=')
			sb.WriteString(node.attrs[i+1])
		}
		sb.WriteString(">\n")
		indent += "  "
	case domText:
		sb.WriteString(indent)
		sb.WriteByte('"')
		sb.WriteString(node.value)
		sb.WriteString("\"\n")
	}
	for _, child := range node.children {
		appendTree(child, indent, sb, namespaces)
	}
}

// textOf returns the text of a tree that parseAsBrowser wrote, which is what
// the original read out of a document to compare the text sanitizing leaves.
func textOf(browserTree string) string {
	var sb strings.Builder
	for _, line := range strings.Split(browserTree, "\n") {
		node := strings.TrimSpace(line)
		if len(node) >= 2 && strings.HasPrefix(node, "\"") && strings.HasSuffix(node, "\"") {
			sb.WriteString(node[1 : len(node)-1])
		}
	}
	return sb.String()
}

// browserParentOf returns the name of the element that a browser puts the
// innermost element named name in, "" if it has none, and ok=false if there is
// no such element.
func browserParentOf(html, name string) (parent string, ok bool) {
	lines := strings.Split(parseAsBrowser(html), "\n")
	for i, line := range lines {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if strings.TrimSpace(line) != "<"+name+">" {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			above := lines[j]
			aboveIndent := len(above) - len(strings.TrimLeft(above, " "))
			if aboveIndent == indent-2 && strings.HasPrefix(strings.TrimSpace(above), "<") {
				return tagNameOf(strings.TrimSpace(above)), true
			}
		}
		return "", true
	}
	return "", false
}

// foreignNamesIn returns the names of the elements that appear in html, in the
// order they appear, without the ones that stand for the surrounding list and
// for the foreign content itself, which is what the original collected from a
// document to say which of its elements had to end up in a foreign namespace.
func foreignNamesIn(html string) []string {
	var names []string
	for _, m := range foreignNamePattern.FindAllStringSubmatch(html, -1) {
		name := strings.ToLower(m[1])
		if name == "ul" || name == "li" || name == "svg" || name == "math" {
			continue
		}
		if !containsName(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// foreignNamePattern matches the name of an element at the start of a tag.
var foreignNamePattern = regexp.MustCompile(`<([a-zA-Z]+)`)

// containsName reports whether names holds name.
func containsName(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

// assertForeignInOutput sanitizes input with p and checks that each of the named
// elements ends up inside foreign content: in the tree a browser builds for the
// output, each is named with the namespace it is in, and none is an HTML
// element.
func assertForeignInOutput(t *testing.T, p *PolicyFactory, input string, foreignNames []string) {
	t.Helper()
	tree := parseAsBrowserWithNamespaces(p.Sanitize(input))
	for _, name := range foreignNames {
		assertTrueMsg(t, name+" not foreign in\n"+tree,
			strings.Contains(tree, "<svg:"+name+">") ||
				strings.Contains(tree, "<math:"+name+">") ||
				strings.Contains(tree, "<svg:"+name+" ") ||
				strings.Contains(tree, "<math:"+name+" "))
		assertFalseMsg(t, name+" HTML in\n"+tree,
			strings.Contains(tree, "<"+name+">") ||
				strings.Contains(tree, "<"+name+" "))
	}
}

// tagNameOf returns the element name at the start of a line that parseAsBrowser
// wrote for an element.
func tagNameOf(line string) string {
	name := line[1:]
	if i := strings.IndexAny(name, " >"); i >= 0 {
		name = name[:i]
	}
	return name
}
