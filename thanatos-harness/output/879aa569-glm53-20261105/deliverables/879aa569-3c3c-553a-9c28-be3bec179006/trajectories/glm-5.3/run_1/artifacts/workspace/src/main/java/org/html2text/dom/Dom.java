package org.html2text.dom;

import java.util.ArrayList;
import java.util.List;

import org.jsoup.nodes.Comment;
import org.jsoup.nodes.DataNode;
import org.jsoup.nodes.Document;
import org.jsoup.nodes.DocumentType;
import org.jsoup.nodes.Element;
import org.jsoup.nodes.Node;
import org.jsoup.nodes.TextNode;
import org.jsoup.nodes.XmlDeclaration;
import org.jsoup.parser.Parser;
import org.jsoup.parser.Tag;

/**
 * A parsed HTML document, as html5ever's tree builder and its tree sink give
 * it: a tree of elements, text, comments and the doctype.
 */
public final class Dom {
    private Dom() {
    }

    /**
     * Parse a document; the string is the decoded content of the input.
     */
    public static org.jsoup.nodes.Document parse(String html) {
        // The WHATWG input decoder strips one leading byte order mark.
        if (!html.isEmpty() && html.charAt(0) == '\uFEFF') {
            html = html.substring(1);
        }
        Parser parser = Parser.htmlParser();
        return parser.parseInput(HtmlInput.rewrite(html), "");
    }

    /** The kind of data a node holds. */
    public enum NodeKind {
        /** The document itself. */
        DOCUMENT,
        /** A doctype. */
        DOCTYPE,
        /** A text node. */
        TEXT,
        /** A comment. */
        COMMENT,
        /** An element. */
        ELEMENT,
        /** A processing instruction. */
        PROCESSING_INSTRUCTION
    }

    /** The kind of data a node holds. */
    public static NodeKind kind(Node node) {
        if (node instanceof Document) {
            return NodeKind.DOCUMENT;
        }
        if (node instanceof DocumentType || node instanceof XmlDeclaration) {
            return NodeKind.DOCTYPE;
        }
        if (node instanceof TextNode) {
            return NodeKind.TEXT;
        }
        if (node instanceof Comment) {
            return NodeKind.COMMENT;
        }
        if (node instanceof Element) {
            return NodeKind.ELEMENT;
        }
        if (node instanceof DataNode) {
            // The contents of elements such as style and script are text in
            // html5ever's DOM.
            return NodeKind.TEXT;
        }
        return NodeKind.PROCESSING_INSTRUCTION;
    }

    /** The text a text node holds, or an empty string. */
    public static String text(Node node) {
        if (node instanceof TextNode textNode) {
            return textNode.getWholeText();
        }
        if (node instanceof DataNode dataNode) {
            return dataNode.getWholeData();
        }
        return "";
    }

    /** The children of a node. */
    public static List<Node> children(Node node) {
        return node.childNodes();
    }

    /**
     * The element children of a node.
     */
    public static List<Element> childElements(Node node) {
        List<Element> out = new ArrayList<>();
        for (Node child : node.childNodes()) {
            if (child instanceof Element element) {
                out.add(element);
            }
        }
        return out;
    }

    /** The local name of an element, lower case as html5ever gives it. */
    public static String localName(Element element) {
        return element.tag().normalName();
    }

    /** Whether the element is in the HTML namespace. */
    public static boolean isHtml(Element element) {
        return Parser.NamespaceHtml.equals(element.tag().namespace());
    }

    /** Whether the element is in the SVG namespace. */
    public static boolean isSvg(Element element) {
        return Parser.NamespaceSvg.equals(element.tag().namespace());
    }

    /** Whether the element is in the given namespace with the given name. */
    public static boolean isHtmlElement(Element element, String name) {
        return element.elementIs(name, Parser.NamespaceHtml);
    }

    /** Whether the element is in the SVG namespace with the given name. */
    public static boolean isSvgElement(Element element, String name) {
        return element.elementIs(name, Parser.NamespaceSvg);
    }

    /**
     * The value of the attribute with the given local name, or null; the
     * first matching attribute wins, as html5ever's tree builder keeps the
     * first.
     */
    public static String attr(Element element, String localName) {
        return element.hasAttr(localName) ? element.attr(localName) : null;
    }

    /** An attribute of an element, with its name as the parser gives it. */
    public record Attribute(String name, String value) {
    }

    /** The attributes of an element, in document order. */
    public static List<Attribute> attributes(Element element) {
        List<Attribute> out = new ArrayList<>();
        for (org.jsoup.nodes.Attribute attr : element.attributes()) {
            out.add(new Attribute(attr.getKey(), attr.getValue()));
        }
        return out;
    }

    /** The tag of an element, for namespace queries. */
    public static Tag tag(Element element) {
        return element.tag();
    }

    /** The namespace of an element: html, svg, mathml or an empty string. */
    public static String namespace(Element element) {
        String ns = element.tag().namespace();
        return ns == null ? "" : ns;
    }
}
