// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.dom;

import java.util.ArrayList;
import java.util.List;

/**
 * A node of the parsed document, mirroring the {@code markup5ever_rcdom}
 * structure of the original: a document, a doctype, an element, a text
 * node, a comment or a processing instruction, each with its children.
 *
 * <p>Elements carry a namespace (html, svg or mathml) and their local name,
 * plus attributes in document order.
 */
public final class DomNode {
    /** The namespace of an element. */
    public enum Namespace {
        /** The HTML namespace. */
        HTML,
        /** The SVG namespace. */
        SVG,
        /** The MathML namespace. */
        MATHML
    }

    /** The kind of a node. */
    public enum Kind {
        /** The document itself. */
        DOCUMENT,
        /** A DOCTYPE declaration. */
        DOCTYPE,
        /** An element. */
        ELEMENT,
        /** A text node. */
        TEXT,
        /** A comment. */
        COMMENT,
        /** A processing instruction. */
        PROCESSING_INSTRUCTION
    }

    /** One attribute of an element: a local name and a value. */
    public static final class Attribute {
        /** The attribute's local name. */
        public final String name;
        /** The attribute's value. */
        public final String value;

        Attribute(String name, String value) {
            this.name = name;
            this.value = value;
        }
    }

    /** The kind of this node. */
    public final Kind kind;
    /** The namespace of an element. */
    public final Namespace namespace;
    /** The local name of an element, or the contents of a text or comment node. */
    public final String name;
    /** The attributes of an element, in document order. */
    public final List<Attribute> attributes = new ArrayList<>();
    /** The children of this node. */
    public final List<DomNode> children = new ArrayList<>();
    /** The parent of this node, or null at the root. */
    public DomNode parent;
    /**
     * The position in the source of this node, when jsoup tracked it, or -1.
     * Only the parser uses this, to restore the source order of content
     * moved by foster parenting.
     */
    long sourcePos = -1;

    private DomNode(Kind kind, Namespace namespace, String name) {
        this.kind = kind;
        this.namespace = namespace;
        this.name = name;
    }

    /** The document node. */
    public static DomNode document() {
        return new DomNode(Kind.DOCUMENT, Namespace.HTML, null);
    }

    /** An element node with the given namespace and local name. */
    public static DomNode element(Namespace ns, String name) {
        return new DomNode(Kind.ELEMENT, ns, name);
    }

    /** A text node with the given contents. */
    public static DomNode text(String contents) {
        return new DomNode(Kind.TEXT, Namespace.HTML, contents);
    }

    /** A comment node with the given contents. */
    public static DomNode comment(String contents) {
        return new DomNode(Kind.COMMENT, Namespace.HTML, contents);
    }

    /** A doctype node. */
    public static DomNode doctype() {
        return new DomNode(Kind.DOCTYPE, Namespace.HTML, null);
    }

    /** A processing instruction node. */
    public static DomNode processingInstruction(String target) {
        return new DomNode(Kind.PROCESSING_INSTRUCTION, Namespace.HTML, target);
    }

    /** Append a child to this node, setting its parent link. */
    public void append(DomNode child) {
        child.parent = this;
        children.add(child);
    }

    /** Look up an attribute by local name; the first match wins. */
    public String attr(String name) {
        for (Attribute a : attributes) {
            if (a.name.equals(name)) {
                return a.value;
            }
        }
        return null;
    }

    /**
     * Serialise this document as HTML, like the original crate's
     * {@code RcDom::serialize}: the document's children are written in order,
     * with text, attribute values and comments escaped as the HTML
     * serialisation algorithm requires.
     *
     * @return the serialised document
     */
    public String serialize() {
        StringBuilder out = new StringBuilder();
        for (DomNode child : children) {
            serializeNode(child, out);
        }
        return out.toString();
    }

    private static void serializeNode(DomNode node, StringBuilder out) {
        switch (node.kind) {
            case ELEMENT -> {
                out.append('<').append(node.name);
                for (Attribute attr : node.attributes) {
                    out.append(' ').append(attr.name).append("=\"");
                    escapeText(attr.value, true, out);
                    out.append('"');
                }
                out.append('>');
                if (isVoidElement(node)) {
                    return;
                }
                for (DomNode child : node.children) {
                    serializeNode(child, out);
                }
                out.append("</").append(node.name).append('>');
            }
            case DOCTYPE -> out.append("<!DOCTYPE ").append(node.name).append('>');
            case TEXT -> escapeText(node.name, false, out);
            case COMMENT -> out.append("<!--").append(node.name).append("-->");
            case PROCESSING_INSTRUCTION -> out.append("<?").append(node.name).append("?>");
            default -> throw new IllegalStateException("Cannot serialise the document node");
        }
    }

    private static boolean isVoidElement(DomNode node) {
        if (node.namespace != Namespace.HTML) {
            return false;
        }
        return switch (node.name) {
            case "area", "base", "basefont", "bgsound", "br", "col", "embed", "frame", "hr",
                    "img", "input", "keygen", "link", "meta", "param", "source", "track",
                    "wbr" -> true;
            default -> false;
        };
    }

    private static void escapeText(String text, boolean attribute, StringBuilder out) {
        for (int i = 0; i < text.length(); i++) {
            char c = text.charAt(i);
            switch (c) {
                case '&' -> out.append("&amp;");
                case '\u00A0' -> out.append("&nbsp;");
                case '"' -> out.append(attribute ? "&quot;" : "\"");
                case '\n' -> out.append(attribute ? "&#xA;" : "\n");
                case '<' -> out.append(attribute ? "<" : "&lt;");
                case '>' -> out.append(attribute ? ">" : "&gt;");
                default -> out.append(c);
            }
        }
    }

    @Override
    public String toString() {
        switch (kind) {
            case DOCUMENT:
                return "#document";
            case ELEMENT:
                return namespace + ":" + name;
            case TEXT:
                return "text(" + name + ")";
            case COMMENT:
                return "comment(" + name + ")";
            case DOCTYPE:
                return "#doctype";
            case PROCESSING_INSTRUCTION:
                return "pi(" + name + ")";
            default:
                return "?";
        }
    }
}
