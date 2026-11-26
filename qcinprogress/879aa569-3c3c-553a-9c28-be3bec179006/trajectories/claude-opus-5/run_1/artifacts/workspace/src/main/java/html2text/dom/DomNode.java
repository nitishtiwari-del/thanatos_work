// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.dom;

import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

/**
 * A node of a parsed HTML document.
 *
 * <p>This is the simple tree the renderer walks: a document with ordered children, where each
 * node is an element with its attributes, some text, a comment or a doctype.  Nodes know their
 * parent, which the CSS selectors need, and are compared by identity.
 */
public final class DomNode {

    /** The namespace of HTML elements. */
    public static final String HTML_NS = "http://www.w3.org/1999/xhtml";
    /** The namespace of SVG elements. */
    public static final String SVG_NS = "http://www.w3.org/2000/svg";
    /** The namespace of MathML elements. */
    public static final String MATHML_NS = "http://www.w3.org/1998/Math/MathML";

    /** The kinds of node in a document. */
    public enum Kind {
        /** The document itself, the root of the tree. */
        DOCUMENT,
        /** A doctype declaration. */
        DOCTYPE,
        /** A text node. */
        TEXT,
        /** A comment. */
        COMMENT,
        /** An element. */
        ELEMENT,
    }

    private final Kind kind;
    private final String name;
    private final String namespace;
    private final List<Attribute> attributes;
    private String text;
    private int sourcePosition = -1;
    private DomNode parent;
    private final List<DomNode> children = new ArrayList<>();

    private DomNode(Kind kind, String name, String namespace, List<Attribute> attributes, String text) {
        this.kind = kind;
        this.name = name;
        this.namespace = namespace;
        this.attributes = attributes == null ? List.of() : attributes;
        this.text = text;
    }

    /**
     * Returns a new document node.
     *
     * @return the document node
     */
    public static DomNode document() {
        return new DomNode(Kind.DOCUMENT, null, null, null, null);
    }

    /**
     * Returns a new element node.
     *
     * @param name the local name of the element
     * @param namespace the namespace of the element
     * @param attributes the attributes of the element, in document order
     * @return the element node
     */
    public static DomNode element(String name, String namespace, List<Attribute> attributes) {
        return new DomNode(Kind.ELEMENT, name, namespace, attributes, null);
    }

    /**
     * Returns a new text node.
     *
     * @param text the text content
     * @return the text node
     */
    public static DomNode text(String text) {
        return new DomNode(Kind.TEXT, null, null, null, text);
    }

    /**
     * Returns a new comment node.
     *
     * @param text the comment content
     * @return the comment node
     */
    public static DomNode comment(String text) {
        return new DomNode(Kind.COMMENT, null, null, null, text);
    }

    /**
     * Returns a new doctype node.
     *
     * @param name the doctype name
     * @return the doctype node
     */
    public static DomNode doctype(String name) {
        return new DomNode(Kind.DOCTYPE, name, null, null, null);
    }

    /**
     * Returns the kind of this node.
     *
     * @return the node kind
     */
    public Kind kind() {
        return kind;
    }

    /**
     * Returns the local name of an element or doctype, or null for other nodes.
     *
     * @return the name or null
     */
    public String name() {
        return name;
    }

    /**
     * Returns the namespace of an element, or null for other nodes.
     *
     * @return the namespace or null
     */
    public String namespace() {
        return namespace;
    }

    /**
     * Returns the attributes of an element, in document order.
     *
     * @return the attributes
     */
    public List<Attribute> attributes() {
        return attributes;
    }

    /**
     * Returns the text of a text or comment node.
     *
     * @return the text, or null for other nodes
     */
    public String text() {
        return text;
    }

    /**
     * Appends more text to a text node.
     *
     * @param more the text to append
     */
    public void appendText(String more) {
        text = text + more;
    }

    /**
     * Returns the children of this node.
     *
     * @return the children, in document order
     */
    public List<DomNode> children() {
        return Collections.unmodifiableList(children);
    }

    /**
     * Returns the parent of this node, or null for the document.
     *
     * @return the parent or null
     */
    public DomNode parent() {
        return parent;
    }

    /**
     * Adds a child at the end of this node's children.
     *
     * @param child the node to add
     */
    public void addChild(DomNode child) {
        child.parent = this;
        children.add(child);
    }

    /**
     * Returns where this node started in the source, or -1 if that is not known.
     *
     * @return the source position
     */
    public int sourcePosition() {
        return sourcePosition;
    }

    /**
     * Records where this node started in the source.
     *
     * @param position the source position
     */
    public void setSourcePosition(int position) {
        sourcePosition = position;
    }

    /**
     * Returns the position of a child among this node's children.
     *
     * @param child the child to look for
     * @return the index of the child, or -1
     */
    public int indexOfChild(DomNode child) {
        for (int i = 0; i < children.size(); i++) {
            if (children.get(i) == child) {
                return i;
            }
        }
        return -1;
    }

    /**
     * Removes the children from the given position on and returns them.
     *
     * @param from the first position to remove
     * @return the removed children
     */
    public List<DomNode> removeChildrenFrom(int from) {
        List<DomNode> removed = new ArrayList<>(children.subList(from, children.size()));
        children.subList(from, children.size()).clear();
        for (DomNode child : removed) {
            child.parent = null;
        }
        return removed;
    }

    /**
     * Removes one child of this node.
     *
     * @param child the child to remove
     */
    public void removeChild(DomNode child) {
        int index = indexOfChild(child);
        if (index >= 0) {
            children.remove(index);
            child.parent = null;
        }
    }

    /**
     * Inserts nodes at the given position among this node's children.
     *
     * @param at where to insert them
     * @param newChildren the nodes to insert
     */
    public void insertChildren(int at, List<DomNode> newChildren) {
        children.addAll(at, newChildren);
        for (DomNode child : newChildren) {
            child.parent = this;
        }
    }

    /**
     * Returns whether this node is an HTML element with the given name.
     *
     * @param localName the element name to test
     * @return true if this is that HTML element
     */
    public boolean isHtmlElement(String localName) {
        return kind == Kind.ELEMENT && HTML_NS.equals(namespace) && localName.equals(name);
    }

    /**
     * Returns whether this node is an SVG element with the given name.
     *
     * @param localName the element name to test
     * @return true if this is that SVG element
     */
    public boolean isSvgElement(String localName) {
        return kind == Kind.ELEMENT && SVG_NS.equals(namespace) && localName.equals(name);
    }

    /**
     * Returns the value of the first attribute with the given name, or null.
     *
     * @param attributeName the attribute to look for
     * @return the value or null
     */
    public String attribute(String attributeName) {
        for (Attribute attribute : attributes) {
            if (attribute.name().equals(attributeName)) {
                return attribute.value();
            }
        }
        return null;
    }
}
