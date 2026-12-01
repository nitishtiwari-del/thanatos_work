// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.dom;

import java.nio.charset.StandardCharsets;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.List;
import java.util.Locale;
import java.util.regex.Pattern;

import org.jsoup.Jsoup;
import org.jsoup.nodes.Comment;
import org.jsoup.nodes.DataNode;
import org.jsoup.nodes.DocumentType;
import org.jsoup.nodes.Element;
import org.jsoup.nodes.Node;
import org.jsoup.nodes.TextNode;
import org.jsoup.parser.ParseError;
import org.jsoup.parser.ParseErrorList;
import org.jsoup.parser.Parser;

/** Parsing of HTML documents into the tree the renderer walks. */
public final class Dom {

    private static final char REPLACEMENT = '\uFFFD';
    private static final char BYTE_ORDER_MARK = '\uFEFF';

    private Dom() {
    }

    /**
     * Decodes bytes as UTF-8, replacing each ill-formed sequence with U+FFFD.
     *
     * @param bytes the bytes to decode
     * @return the decoded string
     */
    public static String decodeUtf8Lossy(byte[] bytes) {
        StringBuilder result = new StringBuilder(bytes.length);
        int index = 0;
        while (index < bytes.length) {
            int first = bytes[index] & 0xFF;
            if (first < 0x80) {
                result.append((char) first);
                index++;
                continue;
            }
            int length = sequenceLength(first);
            if (length == 0) {
                result.append(REPLACEMENT);
                index++;
                continue;
            }
            if (index + 1 >= bytes.length) {
                // An incomplete sequence at the end of the input is one error.
                result.append(REPLACEMENT);
                break;
            }
            int second = bytes[index + 1] & 0xFF;
            if (!validSecondByte(first, second)) {
                result.append(REPLACEMENT);
                index++;
                continue;
            }
            if (length == 2) {
                result.appendCodePoint(((first & 0x1F) << 6) | (second & 0x3F));
                index += 2;
                continue;
            }
            if (index + 2 >= bytes.length) {
                result.append(REPLACEMENT);
                break;
            }
            int third = bytes[index + 2] & 0xFF;
            if (!isContinuation(third)) {
                result.append(REPLACEMENT);
                index += 2;
                continue;
            }
            if (length == 3) {
                result.appendCodePoint(((first & 0x0F) << 12) | ((second & 0x3F) << 6)
                        | (third & 0x3F));
                index += 3;
                continue;
            }
            if (index + 3 >= bytes.length) {
                result.append(REPLACEMENT);
                break;
            }
            int fourth = bytes[index + 3] & 0xFF;
            if (!isContinuation(fourth)) {
                result.append(REPLACEMENT);
                index += 3;
                continue;
            }
            result.appendCodePoint(((first & 0x07) << 18) | ((second & 0x3F) << 12)
                    | ((third & 0x3F) << 6) | (fourth & 0x3F));
            index += 4;
        }
        return result.toString();
    }

    /** Returns the length of the sequence a lead byte starts, or zero if it cannot start one. */
    private static int sequenceLength(int first) {
        if (first >= 0xC2 && first <= 0xDF) {
            return 2;
        }
        if (first >= 0xE0 && first <= 0xEF) {
            return 3;
        }
        if (first >= 0xF0 && first <= 0xF4) {
            return 4;
        }
        return 0;
    }

    private static boolean validSecondByte(int first, int second) {
        return switch (first) {
            case 0xE0 -> second >= 0xA0 && second <= 0xBF;
            case 0xED -> second >= 0x80 && second <= 0x9F;
            case 0xF0 -> second >= 0x90 && second <= 0xBF;
            case 0xF4 -> second >= 0x80 && second <= 0x8F;
            default -> isContinuation(second);
        };
    }

    private static boolean isContinuation(int value) {
        return value >= 0x80 && value <= 0xBF;
    }

    /**
     * Parses an HTML document given as bytes.
     *
     * <p>The bytes are decoded as UTF-8 (ill-formed sequences become U+FFFD) and parsed with the
     * HTML parsing algorithm, with scripting disabled so that the contents of {@code <noscript>}
     * are markup.
     *
     * @param bytes the document
     * @return the document node of the parsed tree
     */
    public static DomNode parse(byte[] bytes) {
        return parse(decodeUtf8Lossy(bytes));
    }

    /**
     * Parses an HTML document given as a string.
     *
     * @param html the document
     * @return the document node of the parsed tree
     */
    public static DomNode parse(String html) {
        String source = preprocess(html);
        Parsed parsed = parseDocument(source);
        DomNode root = convert(parsed.document(), parsed.renamed(), parsed.source());
        fosterParentTableText(root);
        breakOutForeignContent(root);
        moveNoscriptContentToBody(root);
        // The tree sink of the original merges a text node with the text before it, which is
        // done once the nodes are in the places that sink would have put them.
        mergeAdjacentText(root);
        return root;
    }

    /** Merges text nodes which follow one another. */
    private static void mergeAdjacentText(DomNode root) {
        List<DomNode> stack = new ArrayList<>();
        stack.add(root);
        while (!stack.isEmpty()) {
            DomNode node = stack.remove(stack.size() - 1);
            DomNode previous = null;
            for (DomNode child : new ArrayList<>(node.children())) {
                if (child.kind() == DomNode.Kind.TEXT && previous != null
                        && previous.kind() == DomNode.Kind.TEXT) {
                    previous.appendText(child.text());
                    node.removeChild(child);
                    continue;
                }
                previous = child;
                stack.add(child);
            }
        }
    }

    /** Applies the preprocessing of the input stream which the parsing algorithm starts with. */
    private static String preprocess(String html) {
        String source = html;
        if (!source.isEmpty() && source.charAt(0) == BYTE_ORDER_MARK) {
            source = source.substring(1);
        }
        if (source.indexOf('\r') >= 0) {
            // A carriage return followed by a line feed becomes a single line feed, and any
            // other carriage return becomes a line feed.
            source = source.replace("\r\n", "\n").replace('\r', '\n');
        }
        if (source.contains("&#")) {
            // A character reference to U+0000 is the replacement character; jsoup drops it.
            source = ZERO_REFERENCE.matcher(source).replaceAll("&#xFFFD;");
        }
        String unclosed = findUnclosedRawText(source);
        if (unclosed != null) {
            source = source + "</" + unclosed + ">";
        }
        return source;
    }

    /**
     * The elements which are parsed under another name when their contents need it, with the
     * prefix which is put in front of the name.
     *
     * <p>jsoup ignores the tags which are not allowed in a {@code <select>} and reads the
     * contents of a {@code <noscript>} in the head of a document as text, while the original
     * parses the contents of both as it parses the contents of the body.  As the renderer
     * treats such an element like any element it knows nothing about, giving the tag a name it
     * does not know builds the tree the original would.
     */
    private static final String RENAME_PREFIX = "x-";
    private static final List<String> RENAMED_ELEMENTS = List.of("select", "noscript");

    private static Pattern tagPattern(String name) {
        return Pattern.compile("<(/?)" + name + "(?=[\\s/>])", Pattern.CASE_INSENSITIVE);
    }

    /** A numeric character reference whose value is zero. */
    private static final Pattern ZERO_REFERENCE =
            Pattern.compile("&#(?:[xX]0+(?:;|(?![0-9a-fA-F]))|0+(?:;|(?![0-9])))");

    /** The marker which replaces a CDATA section opening outside foreign content. */
    private static final String CDATA_OPEN = "<![CDATA[";
    private static final String CDATA_BOGUS_COMMENT = "<!_CDATA_";

    /** How many parse errors are collected to detect where jsoup and the original differ. */
    private static final int TRACKED_ERRORS = 16;

    /**
     * Parses the source with jsoup, working around the two places where its tree differs from
     * the one the original builds.
     *
     * <p>Where a difference is found the source is rewritten and parsed again:
     *
     * <ul>
     *   <li>jsoup starts a CDATA section wherever {@code <![CDATA[} appears, while the parsing
     *       algorithm only does so in foreign content and otherwise reads a bogus comment, which
     *       ends at the first {@code >}; the opening is replaced by a bogus comment of the same
     *       length.</li>
     *   <li>jsoup ignores the tags which are not allowed in a {@code <select>} and reads the
     *       contents of a {@code <noscript>} in the head as text; such a tag is renamed, as
     *       {@link #RENAMED_ELEMENTS} describes.</li>
     * </ul>
     */
    private static Parsed parseDocument(String source) {
        String text = source;
        org.jsoup.nodes.Document document = null;
        boolean renamed = false;
        for (int attempt = 0; attempt < 8; attempt++) {
            Parser parser = Parser.htmlParser();
            parser.setTrackPosition(true);
            parser.setTrackErrors(TRACKED_ERRORS);
            document = Jsoup.parse(text, "", parser);
            String rewritten = rewriteForCompatibility(text, document, parser.getErrors());
            if (rewritten == null) {
                return new Parsed(document, renamed, text);
            }
            for (String name : RENAMED_ELEMENTS) {
                if (rewritten.contains("<" + RENAME_PREFIX + name)
                        || rewritten.contains("</" + RENAME_PREFIX + name)) {
                    renamed = true;
                }
            }
            text = rewritten;
        }
        return new Parsed(document, renamed, text);
    }

    /**
     * A parsed document, whether an element had to be renamed to parse it, and the source it was
     * parsed from, which the positions of the nodes refer to.
     *
     * @param document the parsed document
     * @param renamed whether any tags were renamed
     * @param source the source the document was parsed from
     */
    private record Parsed(org.jsoup.nodes.Document document, boolean renamed, String source) {
    }

    /** Returns the source rewritten so that jsoup builds the tree the original would, or null. */
    private static String rewriteForCompatibility(String source,
            org.jsoup.nodes.Document document, ParseErrorList errors) {
        List<Integer> positions = new ArrayList<>();
        if (source.contains(CDATA_OPEN)) {
            findHtmlCdata(source, document, positions);
        }
        List<String> rename = new ArrayList<>();
        for (ParseError error : errors) {
            if (error.getErrorMessage().contains("when in state [InSelect")
                    && tagPattern("select").matcher(source).find()) {
                rename.add("select");
                break;
            }
        }
        if (hasNoscriptInHead(document) && tagPattern("noscript").matcher(source).find()) {
            rename.add("noscript");
        }
        if (positions.isEmpty() && rename.isEmpty()) {
            return null;
        }
        StringBuilder text = new StringBuilder(source);
        for (int position : positions) {
            if (position >= 0 && position + CDATA_OPEN.length() <= text.length()
                    && text.indexOf(CDATA_OPEN, position) == position) {
                text.replace(position, position + CDATA_OPEN.length(), CDATA_BOGUS_COMMENT);
            }
        }
        String result = text.toString();
        for (String name : rename) {
            result = tagPattern(name).matcher(result)
                    .replaceAll("<$1" + RENAME_PREFIX + name);
        }
        return result;
    }

    /** Returns whether the head of the document contains a {@code <noscript>}. */
    private static boolean hasNoscriptInHead(org.jsoup.nodes.Document document) {
        for (Element element : document.getElementsByTag("head")) {
            for (Element child : element.children()) {
                if (child.tag().normalName().equals("noscript")) {
                    return true;
                }
            }
        }
        return false;
    }

    /**
     * The elements whose contents are text rather than markup.
     *
     * <p>{@code plaintext} is not here: its contents run to the end of the document, which jsoup
     * does as well.
     */
    private static final List<String> RAW_TEXT_ELEMENTS =
            List.of("title", "textarea", "style", "script", "xmp", "iframe", "noembed",
                    "noframes");

    /**
     * Returns the name of a raw text element which the source never closes, or null.
     *
     * <p>Such an element can only be the last one of the document, as everything after it is
     * its content.  jsoup gives up on the text of an element which is never closed and parses
     * it as markup, while the original keeps reading text until the end of the document, so the
     * element is closed at the end of the source instead.
     */
    private static String findUnclosedRawText(String source) {
        int index = 0;
        while (true) {
            index = source.indexOf('<', index);
            if (index < 0 || index + 1 >= source.length()) {
                return null;
            }
            int nameStart = index + 1;
            boolean end = source.charAt(nameStart) == '/';
            if (end) {
                nameStart++;
            }
            int nameEnd = nameStart;
            while (nameEnd < source.length()
                    && Character.isLetterOrDigit(source.charAt(nameEnd))) {
                nameEnd++;
            }
            String name = source.substring(nameStart, nameEnd).toLowerCase(Locale.ROOT);
            if (end || !RAW_TEXT_ELEMENTS.contains(name)) {
                index = nameStart;
                continue;
            }
            int tagEnd = source.indexOf('>', nameEnd);
            if (tagEnd < 0) {
                // The start tag itself is never finished, so there is no content.
                return null;
            }
            int closing = indexOfIgnoreCase(source, "</" + name, tagEnd + 1);
            if (closing < 0) {
                return name;
            }
            index = closing + 1;
        }
    }

    private static int indexOfIgnoreCase(String source, String needle, int from) {
        String lower = source.toLowerCase(Locale.ROOT);
        return lower.indexOf(needle, from);
    }

    /**
     * Collects the source positions of CDATA sections which are not in foreign content.
     *
     * <p>A CDATA section becomes a node of its own, or plain text where the section was in a
     * table; both are recognised by the source they came from.
     */
    private static void findHtmlCdata(String source, Node node, List<Integer> positions) {
        for (Node child : node.childNodes()) {
            if (child instanceof TextNode) {
                if (node instanceof Element element
                        && !DomNode.HTML_NS.equals(element.tag().namespace())) {
                    continue;
                }
                int position = child.sourceRange().start().pos();
                if (position >= 0 && source.startsWith(CDATA_OPEN, position)) {
                    positions.add(position);
                }
            } else {
                findHtmlCdata(source, child, positions);
            }
        }
    }

    /** One step of the conversion from the jsoup tree to our own. */
    private record Pending(Node source, DomNode target) {
    }

    /**
     * Converts a jsoup tree into our own, iteratively so that deeply nested documents do not
     * exhaust the stack.
     */
    private static DomNode convert(org.jsoup.nodes.Document document, boolean renamed,
            String source) {
        DomNode root = DomNode.document();
        Deque<Pending> stack = new ArrayDeque<>();
        pushChildren(stack, document, root);
        while (!stack.isEmpty()) {
            Pending pending = stack.pop();
            DomNode converted = convertNode(pending.source(), renamed, source);
            if (converted == null) {
                continue;
            }
            converted.setSourcePosition(pending.source().sourceRange().start().pos());
            pending.target().addChild(converted);
            if (converted.kind() == DomNode.Kind.ELEMENT && !isTemplate(converted)) {
                pushChildren(stack, pending.source(), converted);
            }
        }
        return root;
    }

    /** The elements a text node cannot be a child of: it is foster parented instead. */
    private static final List<String> TABLE_ELEMENTS =
            List.of("table", "tbody", "thead", "tfoot", "tr");

    /**
     * Moves text which jsoup left inside a table to just before the table.
     *
     * <p>Text in a table but not in a cell is foster parented by the parsing algorithm, which
     * inserts it immediately before the table; jsoup appends it to the table instead.
     * Whitespace alone is inserted into the table by both.
     */
    private static void fosterParentTableText(DomNode root) {
        List<DomNode> stack = new ArrayList<>();
        stack.add(root);
        while (!stack.isEmpty()) {
            DomNode node = stack.remove(stack.size() - 1);
            if (node.kind() == DomNode.Kind.ELEMENT
                    && DomNode.HTML_NS.equals(node.namespace())
                    && TABLE_ELEMENTS.contains(node.name())) {
                for (DomNode child : new ArrayList<>(node.children())) {
                    if (child.kind() == DomNode.Kind.TEXT && !isBlank(child.text())) {
                        DomNode table = nearestTable(node);
                        if (table != null && table.parent() != null) {
                            node.removeChild(child);
                            DomNode parent = table.parent();
                            parent.insertChildren(fosterPosition(parent, table, child),
                                    List.of(child));
                        }
                    }
                }
            }
            stack.addAll(node.children());
        }
    }

    /**
     * Returns where a foster parented node belongs among the children of the table's parent:
     * before the table, but after anything which came before it in the source.
     */
    private static int fosterPosition(DomNode parent, DomNode table, DomNode node) {
        int index = parent.indexOfChild(table);
        while (index > 0) {
            DomNode previous = parent.children().get(index - 1);
            if (previous.sourcePosition() < 0 || node.sourcePosition() < 0
                    || previous.sourcePosition() < node.sourcePosition()) {
                break;
            }
            index--;
        }
        return index;
    }

    private static boolean isBlank(String text) {
        for (int i = 0; i < text.length(); i++) {
            if (!Character.isWhitespace(text.charAt(i))) {
                return false;
            }
        }
        return true;
    }

    private static DomNode nearestTable(DomNode node) {
        for (DomNode current = node; current != null; current = current.parent()) {
            if (current.isHtmlElement("table")) {
                return current;
            }
        }
        return null;
    }

    /** The elements which belong in the head of a document, inside a {@code <noscript>}. */
    private static final List<String> HEAD_ELEMENTS =
            List.of("link", "meta", "style", "basefont", "bgsound", "noframes");

    /**
     * Moves the contents of a {@code <noscript>} in the head of the document to the body.
     *
     * <p>With scripting disabled, as the original parses documents, the contents of such an
     * element are markup: whitespace and the elements which belong in the head stay there, and
     * anything else closes the element, and the head, and belongs to the body.  jsoup leaves it
     * all inside the element.
     */
    private static void moveNoscriptContentToBody(DomNode root) {
        DomNode head = null;
        DomNode body = null;
        for (DomNode child : root.children()) {
            if (child.isHtmlElement("html")) {
                for (DomNode grandchild : child.children()) {
                    if (grandchild.isHtmlElement("head")) {
                        head = grandchild;
                    } else if (grandchild.isHtmlElement("body")) {
                        body = grandchild;
                    }
                }
            }
        }
        if (head == null || body == null) {
            return;
        }
        List<DomNode> moved = new ArrayList<>();
        for (DomNode child : head.children()) {
            if (!child.isHtmlElement("noscript")) {
                continue;
            }
            int breakout = firstBreakOut(child);
            if (breakout >= 0) {
                moved.addAll(child.removeChildrenFrom(breakout));
            }
        }
        if (!moved.isEmpty()) {
            body.insertChildren(0, moved);
        }
    }

    /** Returns the position of the first child which does not belong in the head, or -1. */
    private static int firstBreakOut(DomNode noscript) {
        List<DomNode> children = noscript.children();
        for (int index = 0; index < children.size(); index++) {
            DomNode child = children.get(index);
            boolean belongs = switch (child.kind()) {
                case COMMENT -> true;
                case TEXT -> isBlank(child.text());
                case ELEMENT -> DomNode.HTML_NS.equals(child.namespace())
                        && HEAD_ELEMENTS.contains(child.name());
                default -> false;
            };
            if (!belongs) {
                return index;
            }
        }
        return -1;
    }

    /** The elements of foreign content whose contents are parsed as HTML. */
    private static final List<String> INTEGRATION_POINTS =
            List.of("foreignobject", "desc", "title", "mi", "mo", "mn", "ms", "mtext",
                    "annotation-xml");

    /**
     * Moves HTML elements which jsoup left inside foreign content out of it.
     *
     * <p>An HTML element which is not allowed in foreign content closes the foreign elements
     * around it: it, and everything after it, belongs to the nearest HTML ancestor.  jsoup marks
     * such an element as HTML but leaves it where it was.
     */
    private static void breakOutForeignContent(DomNode root) {
        for (int attempt = 0; attempt < 1000; attempt++) {
            if (!breakOutOnce(root)) {
                return;
            }
        }
    }

    private static boolean breakOutOnce(DomNode root) {
        List<DomNode> stack = new ArrayList<>();
        stack.add(root);
        while (!stack.isEmpty()) {
            DomNode node = stack.remove(stack.size() - 1);
            if (isForeign(node) && !INTEGRATION_POINTS.contains(node.name())) {
                List<DomNode> children = node.children();
                for (int i = 0; i < children.size(); i++) {
                    DomNode child = children.get(i);
                    if (child.kind() == DomNode.Kind.ELEMENT
                            && DomNode.HTML_NS.equals(child.namespace())) {
                        DomNode outermost = node;
                        while (isForeign(outermost.parent())) {
                            outermost = outermost.parent();
                        }
                        DomNode host = outermost.parent();
                        if (host == null) {
                            break;
                        }
                        List<DomNode> moved = node.removeChildrenFrom(i);
                        host.insertChildren(host.indexOfChild(outermost) + 1, moved);
                        return true;
                    }
                }
            }
            stack.addAll(node.children());
        }
        return false;
    }

    private static boolean isForeign(DomNode node) {
        return node != null && node.kind() == DomNode.Kind.ELEMENT
                && (DomNode.SVG_NS.equals(node.namespace())
                        || DomNode.MATHML_NS.equals(node.namespace()));
    }

    private static boolean isTemplate(DomNode node) {
        // The original keeps the contents of a <template> out of the tree of children.
        return node.isHtmlElement("template");
    }

    private static void pushChildren(Deque<Pending> stack, Node source, DomNode target) {
        List<Node> children = source.childNodes();
        for (int i = children.size() - 1; i >= 0; i--) {
            stack.push(new Pending(children.get(i), target));
        }
    }

    private static DomNode convertNode(Node node, boolean renamed, String source) {
        if (node instanceof Element element) {
            String name = rawTagName(source, element, element.tag().normalName());
            if (renamed) {
                name = restoreRenamed(name);
            }
            return DomNode.element(name, element.tag().namespace(), attributesOf(element));
        }
        if (node instanceof TextNode textNode) {
            return DomNode.text(restoreNames(
                    replaceLoneSurrogates(textNode.getWholeText()), renamed));
        }
        if (node instanceof DataNode dataNode) {
            // The contents of a <script> or <style> element, which the original keeps in a text
            // node like any other text.
            return DomNode.text(restoreNames(
                    replaceLoneSurrogates(dataNode.getWholeData()), renamed));
        }
        if (node instanceof Comment comment) {
            return DomNode.comment(comment.getData());
        }
        if (node instanceof DocumentType doctype) {
            return DomNode.doctype(doctype.name());
        }
        // Anything else (such as an XML declaration) is ignored, as the original ignores it.
        return null;
    }

    /**
     * Replaces unpaired surrogates with the replacement character.
     *
     * <p>A character reference to a surrogate is the replacement character; jsoup keeps the
     * surrogate, which is not a character a document can contain.
     */
    private static String replaceLoneSurrogates(String text) {
        StringBuilder result = null;
        for (int i = 0; i < text.length(); i++) {
            char c = text.charAt(i);
            boolean paired = Character.isHighSurrogate(c) && i + 1 < text.length()
                    && Character.isLowSurrogate(text.charAt(i + 1));
            if (paired) {
                i++;
                continue;
            }
            if (Character.isSurrogate(c)) {
                if (result == null) {
                    result = new StringBuilder(text);
                }
                result.setCharAt(i, REPLACEMENT);
            }
        }
        return result == null ? text : result.toString();
    }

    /**
     * Returns the name of an element as the source spells it, lowercased.
     *
     * <p>jsoup trims the characters up to a space from a tag name, so that the name of
     * {@code <p\u0010>} is {@code p}, while the parsing algorithm keeps them and the element is
     * one the renderer knows nothing about.  The name from the source is only used where it is
     * the same as jsoup's apart from such characters, so that the renaming of a tag (such as
     * {@code <image>} to {@code img}) is kept.
     */
    private static String rawTagName(String source, Element element, String fallback) {
        if (element.sourceRange().isImplicit() || !element.sourceRange().isTracked()) {
            return fallback;
        }
        int position = element.sourceRange().start().pos();
        if (position < 0 || position >= source.length() || source.charAt(position) != '<') {
            return fallback;
        }
        int index = position + 1;
        while (index < source.length() && !isTagNameEnd(source.charAt(index))) {
            index++;
        }
        String raw = asciiLowerCase(source.substring(position + 1, index));
        return raw.trim().equals(fallback) ? raw : fallback;
    }

    private static boolean isTagNameEnd(char c) {
        return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' || c == '/' || c == '>';
    }

    private static String asciiLowerCase(String text) {
        StringBuilder result = new StringBuilder(text.length());
        for (int i = 0; i < text.length(); i++) {
            char c = text.charAt(i);
            result.append(c >= 'A' && c <= 'Z' ? (char) (c + ('a' - 'A')) : c);
        }
        return result.toString();
    }

    /** Puts back the name of an element which was renamed to parse the document. */
    private static String restoreRenamed(String name) {
        for (String renamed : RENAMED_ELEMENTS) {
            if (name.equals(RENAME_PREFIX + renamed)) {
                return renamed;
            }
        }
        return name;
    }

    /** Puts back the names of renamed elements in text which the document shows as text. */
    private static String restoreNames(String text, boolean renamed) {
        if (!renamed) {
            return text;
        }
        String result = text;
        for (String name : RENAMED_ELEMENTS) {
            if (result.contains(RENAME_PREFIX + name)) {
                result = result.replace(RENAME_PREFIX + name, name);
            }
        }
        return result;
    }

    private static List<Attribute> attributesOf(Element element) {
        List<Attribute> result = new ArrayList<>();
        boolean foreign = !DomNode.HTML_NS.equals(element.tag().namespace());
        for (org.jsoup.nodes.Attribute attribute : element.attributes()) {
            String key = attribute.getKey();
            if (key.startsWith("/")) {
                // An internal key of the parser, not an attribute of the document.
                continue;
            }
            if (foreign) {
                // In foreign content the original splits off the namespace prefix and keeps the
                // local name, so that selectors see "href" for "xlink:href".
                int colon = key.indexOf(':');
                if (colon > 0) {
                    String prefix = key.substring(0, colon);
                    if (prefix.equals("xlink") || prefix.equals("xml") || prefix.equals("xmlns")) {
                        key = key.substring(colon + 1);
                    }
                }
            }
            result.add(new Attribute(key, attribute.getValue()));
        }
        return result;
    }
}
