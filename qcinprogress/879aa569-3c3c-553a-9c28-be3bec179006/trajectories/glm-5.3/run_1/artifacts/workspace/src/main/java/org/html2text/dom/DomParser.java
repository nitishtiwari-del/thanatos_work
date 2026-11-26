// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.dom;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

import org.jsoup.Jsoup;
import org.jsoup.nodes.CDataNode;
import org.jsoup.nodes.Comment;
import org.jsoup.nodes.DataNode;
import org.jsoup.nodes.Document;
import org.jsoup.nodes.DocumentType;
import org.jsoup.nodes.Element;
import org.jsoup.nodes.Node;
import org.jsoup.nodes.TextNode;
import org.jsoup.nodes.XmlDeclaration;
import org.jsoup.parser.Parser;

/**
 * Parses a UTF-8 document into a {@link DomNode} tree, using jsoup's HTML5
 * parser and adjusting the result to match the original html5ever-based
 * parsing:
 *
 * <ul>
 * <li>{@code noscript} content is parsed as normal elements, as html5ever
 * does with scripting disabled (jsoup otherwise treats it as raw text);
 * <li>HTML tags which break out of foreign content (SVG and MathML) are
 * moved out of the foreign subtree, as the HTML5 tree builder does;
 * <li>the contents of {@code template} elements are ignored, as they are
 * stored separately by html5ever.
 * </ul>
 */
public final class DomParser {
    private DomParser() {
    }

    /**
     * The tags renamed to a plain placeholder while parsing, so that jsoup
     * gives them the html5ever structure, and the placeholder names tried.
     *
     * <p>{@code select}: jsoup's tree builder drops markup inside a
     * {@code select}, while html5ever processes every other token with its
     * "in body" rules.
     *
     * <p>{@code noscript}: jsoup reads a head-positioned {@code noscript} as
     * raw text, while html5ever with scripting disabled parses its content
     * as markup, which then ends up in the body.
     */
    private static final String[] RENAMED_TAGS = {"select", "noscript"};

    /** The placeholder names tried for a tag, in order. */
    private static String placeholderCandidate(String tag, int index) {
        return index == 0 ? "h2t" + tag : "h2t" + tag + index;
    }

    /**
     * Parse a UTF-8 document. Ill-formed sequences become U+FFFD, as the
     * HTML5 input stream preprocessor does.
     */
    public static DomNode parse(byte[] input) {
        String html = decodeUtf8Lossy(input);
        html = processNulls(html);
        html = SelectTokens.rewrite(html);
        // The main and dialog elements are handled by the tree builder like
        // any other block element, so they are parsed as section elements,
        // which the parser handles in the same way.
        html = renameTags(html, "main", "section");
        html = renameTags(html, "dialog", "section");
        Map<String, String> placeholders = new HashMap<>();
        // The head and body elements of foreign content are renamed so that
        // the parser keeps them; the conversion moves them out of the
        // foreign content as the tree builder does.
        ForeignHeadBody.Result foreignHeadBody = ForeignHeadBody.rewrite(html);
        html = foreignHeadBody.html();
        placeholders.putAll(foreignHeadBody.placeholders());
        for (String tag : RENAMED_TAGS) {
            String placeholder = freePlaceholder(html, tag);
            if (placeholder != null) {
                html = renameTags(html, tag, placeholder);
                placeholders.put(placeholder, tag);
            }
        }
        html = html + closeRcData(html);
        html = stripTruncatedTag(html);
        Document document = Parser.htmlParser().setTrackPosition(true)
                .parseInput(html, "");
        DomNode root = DomNode.document();
        convertChildren(document, root, false, root, placeholders);
        fosterParentText(root);
        mergeAdjacentText(root);
        return root;
    }

    /**
     * Decode UTF-8 bytes, replacing each ill-formed sequence with one
     * U+FFFD per maximal subpart, as Rust's {@code from_utf8_lossy} does.
     */
    public static String decodeUtf8Lossy(byte[] bytes) {
        if (isValidUtf8(bytes)) {
            return new String(bytes, StandardCharsets.UTF_8);
        }
        StringBuilder out = new StringBuilder(bytes.length);
        int n = bytes.length;
        int i = 0;
        while (i < n) {
            int b0 = bytes[i] & 0xff;
            if (b0 < 0x80) {
                out.append((char) b0);
                i++;
            } else if (b0 < 0xc2) {
                // A continuation byte, or an overlong two byte lead.
                out.append('\uFFFD');
                i++;
            } else if (b0 < 0xe0) {
                if (i + 1 < n && isContinuation(bytes[i + 1])) {
                    out.append((char) ((b0 << 6) + (bytes[i + 1] & 0xff) - 0x3080));
                    i += 2;
                } else {
                    out.append('\uFFFD');
                    i++;
                }
            } else if (b0 < 0xf0) {
                int lo = b0 == 0xe0 ? 0xa0 : 0x80;
                int hi = b0 == 0xed ? 0x9f : 0xbf;
                if (i + 1 < n && inRange(bytes[i + 1], lo, hi)) {
                    if (i + 2 < n && isContinuation(bytes[i + 2])) {
                        out.append((char) ((b0 << 12) + ((bytes[i + 1] & 0xff) << 6)
                                + (bytes[i + 2] & 0xff) - 0xe2080));
                        i += 3;
                    } else {
                        out.append('\uFFFD');
                        i += 2;
                    }
                } else {
                    out.append('\uFFFD');
                    i++;
                }
            } else if (b0 < 0xf5) {
                int lo = b0 == 0xf0 ? 0x90 : 0x80;
                int hi = b0 == 0xf4 ? 0x8f : 0xbf;
                if (i + 1 < n && inRange(bytes[i + 1], lo, hi)) {
                    if (i + 2 < n && isContinuation(bytes[i + 2])) {
                        if (i + 3 < n && isContinuation(bytes[i + 3])) {
                            int cp = (b0 << 18) + ((bytes[i + 1] & 0xff) << 12)
                                    + ((bytes[i + 2] & 0xff) << 6) + (bytes[i + 3] & 0xff)
                                    - 0x3c82080;
                            out.appendCodePoint(cp);
                            i += 4;
                        } else {
                            out.append('\uFFFD');
                            i += 3;
                        }
                    } else {
                        out.append('\uFFFD');
                        i += 2;
                    }
                } else {
                    out.append('\uFFFD');
                    i++;
                }
            } else {
                out.append('\uFFFD');
                i++;
            }
        }
        return out.toString();
    }

    private static boolean isContinuation(byte b) {
        return inRange(b, 0x80, 0xbf);
    }

    private static boolean inRange(byte b, int lo, int hi) {
        int v = b & 0xff;
        return v >= lo && v <= hi;
    }

    /** Whether the bytes are well formed UTF-8. */
    private static boolean isValidUtf8(byte[] bytes) {
        int n = bytes.length;
        int i = 0;
        while (i < n) {
            int b0 = bytes[i] & 0xff;
            if (b0 < 0x80) {
                i++;
            } else if (b0 < 0xc2) {
                return false;
            } else if (b0 < 0xe0) {
                if (i + 1 >= n || !isContinuation(bytes[i + 1])) {
                    return false;
                }
                i += 2;
            } else if (b0 < 0xf0) {
                int lo = b0 == 0xe0 ? 0xa0 : 0x80;
                int hi = b0 == 0xed ? 0x9f : 0xbf;
                if (i + 2 >= n || !inRange(bytes[i + 1], lo, hi)
                        || !isContinuation(bytes[i + 2])) {
                    return false;
                }
                i += 3;
            } else if (b0 < 0xf5) {
                int lo = b0 == 0xf0 ? 0x90 : 0x80;
                int hi = b0 == 0xf4 ? 0x8f : 0xbf;
                if (i + 3 >= n || !inRange(bytes[i + 1], lo, hi)
                        || !isContinuation(bytes[i + 2]) || !isContinuation(bytes[i + 3])) {
                    return false;
                }
                i += 4;
            } else {
                return false;
            }
        }
        return true;
    }

    // --- NUL handling ----------------------------------------------------

    /** The elements whose text content is not parsed as HTML. */
    private static final String[] RAW_TEXT_ELEMENTS = {
        "script", "style", "xmp", "iframe", "noembed", "noframes"
    };

    /** The elements whose text content has character references decoded. */
    private static final String[] RCDATA_ELEMENTS = { "textarea", "title" };

    /**
     * Apply the HTML5 tokenizer's handling of NUL characters, which jsoup
     * does not reproduce: in text they are dropped, in attribute values and
     * raw text elements they become U+FFFD, and a NUL character reference
     * becomes U+FFFD wherever references are decoded.
     *
     * <p>This is a small scan of the input's token structure, only performed
     * when the input contains a NUL or a NUL character reference.
     */
    static String processNulls(String html) {
        if (html.indexOf('\0') < 0 && html.indexOf("&#") < 0) {
            return html;
        }
        int n = html.length();
        StringBuilder out = new StringBuilder(n);
        int i = 0;
        String textElement = null;
        boolean decodeRefs = false;
        while (i < n) {
            char c = html.charAt(i);
            if (textElement != null) {
                // Raw text and RCDATA end at their end tag.
                if (c == '<' && isEndTag(html, i, textElement)) {
                    textElement = null;
                    out.append(c);
                    i++;
                    continue;
                }
                if (c == '\0') {
                    out.append('\uFFFD');
                    i++;
                    continue;
                }
                if (decodeRefs && c == '&') {
                    int ref = nulReference(html, i);
                    if (ref >= 0) {
                        out.append('\uFFFD');
                        i = ref;
                        continue;
                    }
                }
                out.append(c);
                i++;
                continue;
            }
            if (c != '<') {
                if (c == '&') {
                    int ref = nulReference(html, i);
                    if (ref >= 0) {
                        out.append('\uFFFD');
                        i = ref;
                        continue;
                    }
                }
                if (c != '\0') {
                    out.append(c);
                }
                i++;
                continue;
            }
            // A markup declaration, or a tag.
            if (html.startsWith("<!--", i)) {
                int end = html.indexOf("-->", i + 4);
                int stop = end < 0 ? n : end;
                for (int j = i; j < stop; j++) {
                    if (html.charAt(j) != '\0') {
                        out.append(html.charAt(j));
                    }
                }
                i = stop;
                continue;
            }
            if (i + 1 < n && (html.charAt(i + 1) == '!' || html.charAt(i + 1) == '?')) {
                // A bogus comment runs to the next '>'.
                int end = html.indexOf('>', i + 2);
                int stop = end < 0 ? n : end;
                for (int j = i; j < stop; j++) {
                    if (html.charAt(j) != '\0') {
                        out.append(html.charAt(j));
                    }
                }
                i = stop;
                continue;
            }
            if (i + 1 >= n) {
                out.append(c);
                i++;
                continue;
            }
            char next = html.charAt(i + 1);
            boolean endTag = next == '/';
            int nameStart = i + (endTag ? 2 : 1);
            if (nameStart >= n || !isTagNameStart(html.charAt(nameStart))) {
                // Not a tag; the '<' is text.
                if (c != '\0') {
                    out.append(c);
                }
                i++;
                continue;
            }
            int nameEnd = nameStart;
            while (nameEnd < n && isTagNameChar(html.charAt(nameEnd))) {
                nameEnd++;
            }
            String name = html.substring(nameStart, nameEnd).toLowerCase(java.util.Locale.ROOT);
            out.append(html, i, nameEnd);
            i = nameEnd;
            // Scan the tag's attributes until its '>'.
            char quote = 0;
            while (i < n) {
                char t = html.charAt(i);
                if (quote == 0 && t == '>') {
                    out.append(t);
                    i++;
                    break;
                }
                if (quote == 0 && (t == '"' || t == '\'')) {
                    quote = t;
                    out.append(t);
                    i++;
                } else if (quote != 0 && t == quote) {
                    quote = 0;
                    out.append(t);
                    i++;
                } else if (t == '\0') {
                    // A NUL in an attribute value becomes U+FFFD.
                    out.append('\uFFFD');
                    i++;
                } else {
                    if (t == '&') {
                        int ref = nulReference(html, i);
                        if (ref >= 0) {
                            out.append('\uFFFD');
                            i = ref;
                            continue;
                        }
                    }
                    out.append(t);
                    i++;
                }
            }
            if (!endTag) {
                textElement = null;
                decodeRefs = false;
                for (String rc : RCDATA_ELEMENTS) {
                    if (rc.equals(name)) {
                        textElement = rc;
                        decodeRefs = true;
                    }
                }
                if (textElement == null) {
                    for (String raw : RAW_TEXT_ELEMENTS) {
                        if (raw.equals(name)) {
                            textElement = raw;
                        }
                    }
                }
            }
        }
        return out.toString();
    }

    /** Whether a position is the start of the given element's end tag. */
    private static boolean isEndTag(String html, int i, String name) {
        if (!html.startsWith("</", i)) {
            return false;
        }
        int j = i + 2;
        if (j >= html.length() || !html.regionMatches(true, j, name, 0, name.length())) {
            return false;
        }
        j += name.length();
        if (j >= html.length()) {
            return true;
        }
        char after = html.charAt(j);
        return after == '>' || after == '/' || Character.isWhitespace(after);
    }

    /**
     * If the position starts a character reference for NUL, return the index
     * after it; otherwise return -1.
     */
    private static int nulReference(String html, int i) {
        int j = i + 1;
        if (j >= html.length() || html.charAt(j) != '#') {
            return -1;
        }
        j++;
        boolean hex = false;
        if (j < html.length() && (html.charAt(j) == 'x' || html.charAt(j) == 'X')) {
            hex = true;
            j++;
        }
        int start = j;
        while (j < html.length()) {
            char d = html.charAt(j);
            boolean digit = hex ? (Character.digit(d, 16) >= 0) : (d >= '0' && d <= '9');
            if (!digit) {
                break;
            }
            j++;
        }
        if (j == start) {
            return -1;
        }
        for (int k = start; k < j; k++) {
            if (html.charAt(k) != '0') {
                return -1;
            }
        }
        if (j < html.length() && html.charAt(j) == ';') {
            j++;
        }
        return j;
    }

    /**
     * Rename {@code select} tags to a placeholder, returning it, or null if
     * there is no select tag or no free placeholder name.
     *
     * <p>jsoup's tree builder drops markup inside a {@code select} element,
     * keeping only its text, while html5ever processes every other token with
     * its "in body" rules; parsing the element under a plain name gives the
     * html5ever structure. The name is restored when the tree is converted.
     */
    /** A free placeholder name for the tag, or null if there is none. */
    private static String freePlaceholder(String html, String tag) {
        String lower = html.toLowerCase(java.util.Locale.ROOT);
        if (indexOfTag(lower, tag, false) < 0 && indexOfTag(lower, tag, true) < 0) {
            return null;
        }
        for (int index = 0; index < 10; index++) {
            String candidate = placeholderCandidate(tag, index);
            if (indexOfTag(lower, candidate, false) < 0
                    && indexOfTag(lower, candidate, true) < 0) {
                return candidate;
            }
        }
        return null;
    }

    /**
     * Drop a tag which the input ends in the middle of, as the HTML5
     * tokenizer does: at an end-of-file in a tag, the tag is dropped. A
     * {@code <} or {@code </} followed by anything else is a character
     * token, and a comment or doctype is still emitted, so only a tag with
     * a name is dropped here.
     */
    private static String stripTruncatedTag(String html) {
        int start = html.lastIndexOf('<');
        if (start < 0) {
            return html;
        }
        if (html.indexOf('>', start) >= 0) {
            return html;
        }
        int nameStart = start + 1;
        if (nameStart >= html.length()) {
            return html;
        }
        if (html.charAt(nameStart) == '/') {
            nameStart++;
        }
        if (nameStart < html.length() && Character.isLetter(html.charAt(nameStart))) {
            return html.substring(0, start);
        }
        return html;
    }

    /** The input with every tag of the given name renamed to the placeholder. */
    private static String renameTags(String html, String tag, String placeholder) {
        String lower = html.toLowerCase(java.util.Locale.ROOT);
        StringBuilder out = new StringBuilder(html.length());
        int i = 0;
        int n = html.length();
        while (i < n) {
            int len = matchTag(html, lower, i, tag);
            if (len > 0) {
                boolean endTag = html.charAt(i + 1) == '/';
                out.append('<');
                if (endTag) {
                    out.append('/');
                }
                out.append(placeholder);
                i += len;
            } else {
                int rawLen = matchRawText(html, lower, i);
                if (rawLen > 0) {
                    // Inside script, style, title and friends the content is
                    // text, so a tag there is not markup to rename.
                    out.append(html, i, i + rawLen);
                    i += rawLen;
                } else {
                    out.append(html.charAt(i));
                    i++;
                }
            }
        }
        return out.toString();
    }

    /**
     * The length of a raw text region (the whole element, start tag to end
     * tag) starting at the position, or 0. Inside such an element the
     * content is text, not markup.
     */
    private static int matchRawText(String html, String lower, int i) {
        if (i >= html.length() || html.charAt(i) != '<' || i + 1 >= html.length()
                || html.charAt(i + 1) == '/') {
            return 0;
        }
        int at = i + 1;
        int nameEnd = at;
        while (nameEnd < html.length() && isTagNameChar(html.charAt(nameEnd))) {
            nameEnd++;
        }
        if (nameEnd == at) {
            return 0;
        }
        String name = lower.substring(at, nameEnd);
        switch (name) {
            case "script":
            case "style":
            case "textarea":
            case "title":
            case "xmp":
            case "iframe":
            case "noembed":
            case "noframes":
            case "plaintext":
                break;
            default:
                return 0;
        }
        int close = lower.indexOf("</" + name, nameEnd);
        if (close < 0) {
            return html.length() - i;
        }
        int end = lower.indexOf('>', close);
        if (end < 0) {
            return html.length() - i;
        }
        return end + 1 - i;
    }

    /** The length of the given tag at the position, or 0 if there is none. */
    private static int matchTag(String html, String lower, int i, String name) {
        if (i + 1 >= html.length() || html.charAt(i) != '<') {
            return 0;
        }
        int at = i + (html.charAt(i + 1) == '/' ? 2 : 1);
        if (!lower.regionMatches(true, at, name, 0, name.length())) {
            return 0;
        }
        int after = at + name.length();
        if (after >= html.length() || isTagNameChar(html.charAt(after))) {
            // A longer name, such as "selection".
            return 0;
        }
        return after - i;
    }

    /**
     * The end tag to append when the document ends inside an unterminated
     * {@code title} or {@code textarea} element, or the empty string.
     *
     * <p>jsoup's reader for such elements drops an incomplete tag at the end of
     * the input instead of emitting it as text; closing the element makes the
     * text complete, as html5ever leaves it.
     */
    private static String closeRcData(String html) {
        String lower = html.toLowerCase(java.util.Locale.ROOT);
        int n = html.length();
        int i = 0;
        while (i < n) {
            int titleLen = matchTag(html, lower, i, "title");
            int areaLen = matchTag(html, lower, i, "textarea");
            String name;
            int len;
            if (titleLen > 0 && (areaLen == 0 || titleLen <= areaLen)) {
                name = "title";
                len = titleLen;
            } else if (areaLen > 0) {
                name = "textarea";
                len = areaLen;
            } else {
                i++;
                continue;
            }
            int content = skipTag(html, i + len);
            int end = findEndTag(html, lower, content, name);
            if (end < 0) {
                for (int at = content; at + 1 < n; at++) {
                    if (html.charAt(at) == '<' && isTagNameStart(html.charAt(at + 1))) {
                        return "</" + name + ">";
                    }
                }
                return "";
            }
            i = skipTag(html, end + 1);
        }
        return "";
    }

    /** The position after the tag containing the given position, in quotes. */
    private static int skipTag(String html, int i) {
        int n = html.length();
        char quote = 0;
        for (; i < n; i++) {
            char c = html.charAt(i);
            if (quote != 0) {
                if (c == quote) {
                    quote = 0;
                }
            } else if (c == '"' || c == '\'') {
                quote = c;
            } else if (c == '>') {
                return i + 1;
            }
        }
        return n;
    }

    /** The position of an end tag for the name, or -1. */
    private static int findEndTag(String html, String lower, int from, String name) {
        int n = html.length();
        for (int i = from; i < n; i++) {
            int len = matchTag(html, lower, i, name);
            if (len > 0 && html.charAt(i + 1) == '/') {
                return i;
            }
        }
        return -1;
    }

    /** The position of the given tag, or -1. */
    private static int indexOfTag(String lower, String name, boolean endTag) {
        return lower.indexOf((endTag ? "</" : "<") + name);
    }

    private static boolean isTagNameStart(char c) {
        return Character.isLetter(c);
    }

    private static boolean isTagNameChar(char c) {
        return !Character.isWhitespace(c) && c != '>' && c != '/' && c != '<';
    }

    // --- Foreign content handling ---------------------------------------

    /** The tags which break out of foreign (SVG/MathML) content. */
    private static final String[] BREAKOUT_TAGS = {
        "b", "big", "blockquote", "body", "br", "center", "code", "dd", "div",
        "dl", "dt", "em", "embed", "h1", "h2", "h3", "h4", "h5", "h6", "head",
        "hr", "i", "img", "li", "listing", "menu", "meta", "nobr", "ol", "p",
        "pre", "ruby", "s", "small", "span", "strong", "strike", "sub", "sup",
        "table", "tt", "u", "ul", "var"
    };

    /** Whether an element is an HTML integration point (per the HTML5 spec). */
    private static boolean isIntegrationPoint(DomNode node) {
        if (node.namespace == DomNode.Namespace.SVG) {
            return node.name.equals("foreignobject") || node.name.equals("desc")
                    || node.name.equals("title");
        }
        if (node.namespace == DomNode.Namespace.MATHML) {
            if (!node.name.equals("annotation-xml")) {
                return false;
            }
            String encoding = node.attr("encoding");
            if (encoding == null) {
                return false;
            }
            encoding = encoding.trim().toLowerCase();
            return encoding.equals("text/html") || encoding.equals("application/xhtml+xml");
        }
        return false;
    }

    /**
     * Merge text nodes which are adjacent in the same element, as the HTML5
     * tree builder does when inserting character tokens: a token it ignores
     * in between (such as an unknown end tag) does not start a new text node.
     */
    private static void mergeAdjacentText(DomNode node) {
        List<DomNode> children = node.children;
        int size = children.size();
        int out = 0;
        for (int i = 0; i < size; i++) {
            DomNode child = children.get(i);
            if (child.kind == DomNode.Kind.TEXT && out > 0
                    && children.get(out - 1).kind == DomNode.Kind.TEXT) {
                DomNode previous = children.get(out - 1);
                DomNode merged = DomNode.text(previous.name + child.name);
                merged.sourcePos = previous.sourcePos;
                merged.parent = node;
                children.set(out - 1, merged);
                continue;
            }
            if (child != children.get(out)) {
                children.set(out, child);
            }
            out++;
        }
        while (children.size() > out) {
            children.remove(children.size() - 1);
        }
        for (int i = 0; i < out; i++) {
            mergeAdjacentText(children.get(i));
        }
    }

    /**
     * Move the content out of the table elements which cannot contain it, as
     * html5ever's foster parenting does: content in a table (or a row or a
     * group, but not a cell or caption) is inserted before the table.
     */
    private static void fosterParentText(DomNode node) {
        List<DomNode[]> moves = new ArrayList<>();
        collectFosteredContent(node, null, moves);
        for (DomNode[] move : moves) {
            DomNode fostered = move[0];
            DomNode table = move[1];
            DomNode parent = table.parent;
            fostered.parent.children.remove(fostered);
            fostered.parent = parent;
            // The content jsoup already fostered before the table, and the
            // content found inside it, are kept in source order.
            int index = parent.children.indexOf(table);
            while (index > 0 && parent.children.get(index - 1).sourcePos > fostered.sourcePos) {
                index--;
            }
            parent.children.add(index, fostered);
        }
    }

    /**
     * Collect the nodes to move before their enclosing table, in document
     * order. Each entry is the node and the table. Besides the character
     * data which a table cannot contain, this covers the elements which
     * html5ever foster parents as well but the parser leaves in the table.
     */
    private static void collectFosteredContent(DomNode node, DomNode table,
            List<DomNode[]> moves) {
        if (node.kind == DomNode.Kind.ELEMENT
                && node.namespace == DomNode.Namespace.HTML
                && node.name.equals("table")) {
            table = node;
        }
        if (node.kind != DomNode.Kind.ELEMENT
                && node.kind != DomNode.Kind.DOCUMENT) {
            return;
        }
        for (DomNode child : new ArrayList<>(node.children)) {
            if (isTableStructure(node) && table != null
                    && (child.kind == DomNode.Kind.TEXT
                            ? hasVisibleText(child)
                            : isFosteredElement(node, child))) {
                moves.add(new DomNode[] { child, table });
            } else {
                collectFosteredContent(child, table, moves);
            }
        }
    }

    /**
     * Whether a table structure element holds this element only because the
     * parser could not foster parent it; html5ever moves it out with the
     * character data.
     */
    private static boolean isFosteredElement(DomNode parent, DomNode child) {
        if (child.kind != DomNode.Kind.ELEMENT
                || child.namespace != DomNode.Namespace.HTML) {
            return false;
        }
        switch (child.name) {
            case "script":
            case "style":
            case "template":
                return false;
            default:
                break;
        }
        switch (parent.name) {
            case "table":
                switch (child.name) {
                    case "caption":
                    case "colgroup":
                    case "tbody":
                    case "tfoot":
                    case "thead":
                    case "form":
                    case "input":
                        return false;
                    default:
                        return true;
                }
            case "colgroup":
                return !child.name.equals("col");
            case "col":
                return true;
            case "thead":
            case "tbody":
            case "tfoot":
                return !child.name.equals("tr");
            case "tr":
                switch (child.name) {
                    case "td":
                    case "th":
                        return false;
                    default:
                        return true;
                }
            default:
                return false;
        }
    }

    /** Whether an element takes only table structure as its content. */
    private static boolean isTableStructure(DomNode node) {
        if (node.kind != DomNode.Kind.ELEMENT
                || node.namespace != DomNode.Namespace.HTML) {
            return false;
        }
        switch (node.name) {
            case "table":
            case "thead":
            case "tbody":
            case "tfoot":
            case "tr":
            case "colgroup":
            case "col":
                return true;
            default:
                return false;
        }
    }

    /** Whether a text node contains a character other than whitespace. */
    private static boolean hasVisibleText(DomNode node) {
        for (int i = 0; i < node.name.length(); i++) {
            if (!isHtmlWhitespace(node.name.charAt(i))) {
                return true;
            }
        }
        return false;
    }

    private static boolean isHtmlWhitespace(char c) {
        return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f';
    }

    /**
     * Whether an element from foreign content is a token which html5ever
     * ignores in its "in body" mode: once content has broken out of the
     * foreign content, the element is dropped and only its children remain.
     */
    private static boolean isDroppedAfterBreakout(Element element,
            Map<String, String> placeholders) {
        if (jsoupNamespace(element) == DomNode.Namespace.HTML) {
            return false;
        }
        String name = placeholders.getOrDefault(element.tag().normalName(),
                element.tag().normalName());
        switch (name) {
            case "caption":
            case "col":
            case "colgroup":
            case "frame":
            case "head":
            case "tbody":
            case "td":
            case "tfoot":
            case "th":
            case "thead":
            case "tr":
                return true;
            default:
                return false;
        }
    }

    /** Whether a tag in foreign content causes a breakout into HTML content. */
    private static boolean isBreakoutTag(String name, List<org.jsoup.nodes.Attribute> attrs) {
        for (String tag : BREAKOUT_TAGS) {
            if (tag.equals(name)) {
                return true;
            }
        }
        if (name.equals("font")) {
            for (org.jsoup.nodes.Attribute attr : attrs) {
                String key = attr.getKey();
                if (key.equals("color") || key.equals("face") || key.equals("size")) {
                    return true;
                }
            }
        }
        return false;
    }

    /**
     * Convert the jsoup children of a node into {@code target}. If content
     * breaks out of foreign content below, the insertion point moves to the
     * sink; the new insertion target for the caller is returned, or null if
     * it is unchanged.
     */
    private static DomNode convertChildren(Node jsoupParent, DomNode target,
            boolean targetIsForeign, DomNode sink, Map<String, String> placeholders) {
        DomNode entryTarget = target;
        for (Node child : jsoupParent.childNodes()) {
            if (targetIsForeign && child instanceof Element) {
                Element element = (Element) child;
                String name = element.tag().normalName();
                String realName = placeholders.get(name);
                if (realName != null) {
                    name = realName;
                }
                if (isBreakoutTag(name, element.attributes().asList())) {
                    target = sink;
                    targetIsForeign = false;
                }
            }
            if (!targetIsForeign && child instanceof Element
                    && isDroppedAfterBreakout((Element) child, placeholders)) {
                // html5ever ignored this token once content had broken out of
                // the foreign content, keeping only its children.
                DomNode up = convertChildren(child, target, false, sink, placeholders);
                if (up != null && up != target) {
                    target = up;
                }
                continue;
            }
            DomNode converted = convertNode(child, target, targetIsForeign, placeholders);
            if (converted != null) {
                target.append(converted);
            }
            if (converted != null && converted.kind == DomNode.Kind.ELEMENT) {
                // A template element's contents are stored separately by
                // html5ever, and are not part of the tree.
                if (!converted.name.equals("template")) {
                    boolean childIsForeign = converted.namespace != DomNode.Namespace.HTML
                            && !isIntegrationPoint(converted);
                    if (!childIsForeign && isHtmlVoid(converted.name)) {
                        // An HTML void element never has content, so what the
                        // parser put inside it (which it does in foreign
                        // content, where void elements have no meaning)
                        // follows the element instead.
                        target = spliceChildren((Element) child, target, targetIsForeign, sink,
                                placeholders);
                        targetIsForeign = false;
                    } else {
                        DomNode childSink = childIsForeign ? sink : converted;
                        DomNode up = convertChildren(child, converted, childIsForeign, childSink,
                                placeholders);
                        if (up != null && up != target) {
                            target = up;
                            targetIsForeign = false;
                        }
                    }
                }
            }
        }
        return target == entryTarget ? null : target;
    }

    /**
     * Convert the children of a jsoup element into the given target, and
     * return the target to use for the content which follows it.
     */
    private static DomNode spliceChildren(Element element, DomNode target, boolean targetIsForeign,
            DomNode sink, Map<String, String> placeholders) {
        DomNode up = convertChildren(element, target, targetIsForeign, sink, placeholders);
        return up != null ? up : target;
    }

    /** Whether an element of the HTML namespace cannot have any content. */
    private static boolean isHtmlVoid(String name) {
        switch (name) {
            case "area":
            case "base":
            case "basefont":
            case "bgsound":
            case "br":
            case "col":
            case "embed":
            case "frame":
            case "hr":
            case "img":
            case "input":
            case "keygen":
            case "link":
            case "meta":
            case "param":
            case "source":
            case "track":
            case "wbr":
                return true;
            default:
                return false;
        }
    }

    /** Convert one jsoup node, placing it in HTML or foreign content. */
    private static DomNode convertNode(Node node, DomNode target, boolean targetIsForeign,
            Map<String, String> placeholders) {
        DomNode converted;
        if (node instanceof Element) {
            Element element = (Element) node;
            DomNode.Namespace ns = namespaceOf(element, targetIsForeign);
            String name = placeholders.get(element.tag().normalName());
            if (name == null) {
                name = element.tag().normalName();
            }
            converted = DomNode.element(ns, name);
            for (org.jsoup.nodes.Attribute attr : element.attributes()) {
                converted.attributes.add(new DomNode.Attribute(attr.getKey(), attr.getValue()));
            }
        } else if (node instanceof TextNode) {
            converted = DomNode.text(((TextNode) node).getWholeText());
        } else if (node instanceof CDataNode) {
            converted = DomNode.text(((CDataNode) node).getWholeText());
        } else if (node instanceof DataNode) {
            // Script and style contents are text nodes in html5ever's DOM.
            converted = DomNode.text(((DataNode) node).getWholeData());
        } else if (node instanceof Comment) {
            converted = DomNode.comment(((Comment) node).getData());
        } else if (node instanceof DocumentType) {
            converted = DomNode.doctype();
        } else if (node instanceof XmlDeclaration) {
            // In HTML parsing an XML declaration is a bogus comment.
            converted = DomNode.comment(((XmlDeclaration) node).getWholeDeclaration());
        } else {
            return null;
        }
        // The source position is used to keep fostered content in source order.
        try {
            converted.sourcePos = node.sourceRange().start().pos();
        } catch (IllegalStateException e) {
            // Position tracking was not available for this node.
        }
        return converted;
    }

    /**
     * The namespace of a converted element. Inside foreign content jsoup's
     * namespace is used; content moved out of foreign content belongs to the
     * HTML namespace, except for a new svg or math element.
     */
    private static DomNode.Namespace namespaceOf(Element element, boolean targetIsForeign) {
        DomNode.Namespace jsoupNs = jsoupNamespace(element);
        if (targetIsForeign) {
            return jsoupNs;
        }
        if (jsoupNs == DomNode.Namespace.SVG && element.tag().normalName().equals("svg")) {
            return DomNode.Namespace.SVG;
        }
        if (jsoupNs == DomNode.Namespace.MATHML && element.tag().normalName().equals("math")) {
            return DomNode.Namespace.MATHML;
        }
        return DomNode.Namespace.HTML;
    }

    private static DomNode.Namespace jsoupNamespace(Element element) {
        String ns = element.tag().namespace();
        if (ns == null) {
            return DomNode.Namespace.HTML;
        }
        switch (ns) {
            case Parser.NamespaceSvg:
                return DomNode.Namespace.SVG;
            case Parser.NamespaceMathml:
                return DomNode.Namespace.MATHML;
            default:
                return DomNode.Namespace.HTML;
        }
    }
}
