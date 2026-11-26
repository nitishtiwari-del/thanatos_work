package org.html2text.dom;

import java.util.Locale;
import java.util.Set;

/**
 * Rewrites the raw text of an HTML document so that a parser which does not
 * quite follow the HTML specification for character references produces the
 * same tree as one that does.
 *
 * <p>The HTML tokenizer decodes character references in text, in RCDATA and in
 * attribute values: a numeric reference to NUL or to a surrogate is the
 * replacement character, a raw NUL byte becomes the replacement character
 * everywhere except in text, where the tree builder drops it.  This class
 * scans the document and rewrites only those cases, leaving everything else
 * for the parser to do as it does.
 */
final class HtmlInput {
    private HtmlInput() {
    }

    /** Elements whose content is raw text: no character references in it. */
    private static final Set<String> RAW_TEXT = Set.of(
            "script", "style", "xmp", "iframe", "noembed", "noframes");

    /** Elements whose content is RCDATA: character references in it. */
    private static final Set<String> RCDATA = Set.of("textarea", "title");

    /** The character a NUL byte stands for in the tokenizer. */
    private static final String REPLACEMENT = "\uFFFD";

    /**
     * Rewrite the document, replacing character references and NUL bytes the
     * parser would get wrong.
     */
    public static String rewrite(String html) {
        StringBuilder out = new StringBuilder(html.length());
        int i = 0;
        int len = html.length();
        while (i < len) {
            int lt = html.indexOf('<', i);
            if (lt < 0) {
                text(html, i, len, out, false);
                break;
            }
            text(html, i, lt, out, false);
            i = tag(html, lt, out);
        }
        return out.toString();
    }

    /**
     * Append text, rewriting references.  A raw NUL byte is left as it is:
     * the renderer drops it when the text is used, but removing it here could
     * join what follows into a tag or a reference.
     */
    private static void text(String html, int start, int end, StringBuilder out, boolean rcdata) {
        int i = start;
        while (i < end) {
            int c = html.codePointAt(i);
            if (c == '&') {
                i = reference(html, i, end, out);
            } else if (c == 0) {
                // In RCDATA a NUL stands for a replacement character.
                out.append(rcdata ? REPLACEMENT : "\0");
                i++;
            } else {
                out.appendCodePoint(c);
                i += Character.charCount(c);
            }
        }
    }

    /**
     * Handle a character reference at the given position.  Only references
     * which the parser would decode wrongly are rewritten; the others are left
     * for it to decode as it does.
     */
    private static int reference(String html, int at, int end, StringBuilder out) {
        int i = at + 1;
        if (i >= end || html.charAt(i) != '#') {
            out.append('&');
            return at + 1;
        }
        i++;
        boolean hex = false;
        if (i < end && (html.charAt(i) == 'x' || html.charAt(i) == 'X')) {
            hex = true;
            i++;
        }
        int digitsStart = i;
        long value = 0;
        while (i < end) {
            char c = html.charAt(i);
            int digit = hex ? digit16(c) : (c >= '0' && c <= '9' ? c - '0' : -1);
            if (digit < 0) {
                break;
            }
            value = value * (hex ? 16 : 10) + digit;
            if (value > 0x110000) {
                // Keep the position but stop growing: only whether the value
                // is out of range matters.
                value = 0x110001;
            }
            i++;
        }
        if (i == digitsStart) {
            // Not a numeric reference after all; the parser leaves it alone.
            out.append('&');
            return at + 1;
        }
        // A missing semicolon is a parse error, but the reference is consumed.
        if (i < end && html.charAt(i) == ';') {
            i++;
        }
        if (value == 0 || (value >= 0xD800 && value <= 0xDFFF)) {
            out.append(REPLACEMENT);
        } else {
            out.append(html, at, i);
        }
        return i;
    }

    /** The value of a hexadecimal digit, or -1. */
    private static int digit16(char c) {
        if (c >= '0' && c <= '9') {
            return c - '0';
        }
        if (c >= 'a' && c <= 'f') {
            return c - 'a' + 10;
        }
        if (c >= 'A' && c <= 'F') {
            return c - 'A' + 10;
        }
        return -1;
    }

    /**
     * Handle a tag starting at the given {@code <}, returning the position
     * after everything it swallows.
     */
    private static int tag(String html, int at, StringBuilder out) {
        int len = html.length();
        int i = at + 1;
        if (i >= len) {
            out.append('<');
            return i;
        }
        char c = html.charAt(i);
        if (c == '!' || c == '?') {
            // A comment, doctype or bogus comment: nothing is rewritten in it.
            if (html.startsWith("<!--", at)) {
                int close = html.indexOf("-->", at + 4);
                int end = close < 0 ? len : close + 3;
                out.append(html, at, end);
                return end;
            }
            if (html.startsWith("<![CDATA[", at)) {
                // In HTML this is a bogus comment, consumed up to the next
                // '>', but the parser reads it as a CDATA section, so replace
                // it with a comment it drops.
                int close = html.indexOf('>', at + 9);
                int end = close < 0 ? len : close + 1;
                out.append("<!---->");
                return end;
            }
            int close = html.indexOf('>', at + 2);
            int end = close < 0 ? len : close + 1;
            out.append(html, at, end);
            return end;
        }
        if (c == '/') {
            i++;
            if (i < len && isAsciiLetter(html.charAt(i))) {
                return startTag(html, at, out);
            }
            // "</>" or a bogus comment: the tokenizer consumes it, and either
            // way no reference in it is decoded.
            int close = html.indexOf('>', at + 2);
            int end = close < 0 ? len : close + 1;
            out.append(html, at, end);
            return end;
        }
        if (isAsciiLetter(c)) {
            return startTag(html, at, out);
        }
        // A literal '<' in text.
        out.append('<');
        return at + 1;
    }

    /**
     * Handle a start or end tag, whose name begins at the given position.
     */
    private static int startTag(String html, int at, StringBuilder out) {
        int len = html.length();
        boolean end = html.charAt(at + 1) == '/';
        int nameStart = at + (end ? 2 : 1);
        int i = nameStart;
        out.append(html, at, nameStart);
        // The name runs to whitespace, '/', '>' or the end; a NUL becomes a
        // replacement character in it.
        StringBuilder name = new StringBuilder();
        while (i < len && !isNameEnd(html.charAt(i))) {
            char n = html.charAt(i);
            out.append(n == 0 ? REPLACEMENT.charAt(0) : n);
            name.append(n == 0 ? REPLACEMENT : String.valueOf(n));
            i++;
        }
        TagScan scan = attributes(html, i, out);
        if (scan.end >= len) {
            // The tag was never closed; the tokenizer drops it.
            return scan.end;
        }
        if (end) {
            return scan.end;
        }
        String lower = name.toString().toLowerCase(Locale.ROOT);
        if (RAW_TEXT.contains(lower) || RCDATA.contains(lower)) {
            if (scan.selfClosing) {
                return scan.end;
            }
            int close = findEndTag(html, scan.end, lower);
            if (close < 0) {
                rawText(html, scan.end, len, out, RCDATA.contains(lower));
                return len;
            }
            rawText(html, scan.end, close, out, RCDATA.contains(lower));
            // The end tag name is scanned as a tag again, but nothing in it is
            // rewritten, so appending it as it is keeps the parse the same.
            out.append(html, close, close + 2 + name.length());
            return close + 2 + name.length();
        }
        return scan.end;
    }

    /** Where the attributes of a tag ended. */
    private record TagScan(int end, boolean selfClosing) {
    }

    /**
     * Scan the attributes of a tag, appending them, rewriting references and
     * NUL bytes in their values.  Returns the position after the tag.
     */
    private static TagScan attributes(String html, int at, StringBuilder out) {
        int len = html.length();
        int i = at;
        boolean selfClosing = false;
        while (i < len) {
            char c = html.charAt(i);
            if (c == '>') {
                out.append('>');
                return new TagScan(i + 1, selfClosing);
            }
            if (c == '/') {
                // A self-closing tag; anything after the slash up to the '>'
                // is ignored by the tokenizer.
                selfClosing = true;
                out.append(c);
                i++;
                continue;
            }
            if (Character.isWhitespace(c)) {
                out.append(c);
                i++;
                continue;
            }
            if (c == '=') {
                // An unexpected equals sign starts an attribute name.
                out.append(c);
                i++;
                continue;
            }
            // An attribute name, up to whitespace, '/', '>', '=' or the end.
            while (i < len && !isNameEnd(html.charAt(i))) {
                char n = html.charAt(i);
                out.append(n == 0 ? REPLACEMENT.charAt(0) : n);
                i++;
            }
            if (i >= len) {
                return new TagScan(i, selfClosing);
            }
            if (html.charAt(i) != '=') {
                // Whitespace, '/' or '>: the name is done, with no value.
                continue;
            }
            out.append('=');
            i++;
            // Before the value: skip whitespace.
            while (i < len && Character.isWhitespace(html.charAt(i))) {
                out.append(html.charAt(i));
                i++;
            }
            if (i >= len) {
                return new TagScan(i, selfClosing);
            }
            char quote = html.charAt(i);
            if (quote == '"' || quote == '\'') {
                int close = html.indexOf(quote, i + 1);
                out.append(quote);
                value(html, i + 1, close < 0 ? len : close, out);
                if (close < 0) {
                    return new TagScan(len, selfClosing);
                }
                out.append(quote);
                i = close + 1;
            } else if (quote == '>') {
                // A missing value; the tag ends here.
                out.append('>');
                return new TagScan(i + 1, selfClosing);
            } else {
                // An unquoted value, up to whitespace or the end of the tag.
                int valueStart = i;
                while (i < len && !Character.isWhitespace(html.charAt(i))
                        && html.charAt(i) != '>') {
                    i++;
                }
                value(html, valueStart, i, out);
            }
        }
        return new TagScan(i, selfClosing);
    }

    /** Whether the character ends a tag or attribute name. */
    private static boolean isNameEnd(char c) {
        return c == 0 || c == '/' || c == '>' || c == '=' || Character.isWhitespace(c);
    }

    /** Whether the character may appear in a tag name. */
    private static boolean isTagNameChar(char c) {
        return isAsciiLetter(c) || (c >= '0' && c <= '9') || c == '-' || c == '_'
                || c == ':' || c == '.';
    }

    /** Append an attribute value, rewriting references and NUL bytes. */
    private static void value(String html, int start, int end, StringBuilder out) {
        int i = start;
        while (i < end) {
            int c = html.codePointAt(i);
            if (c == '&') {
                i = reference(html, i, end, out);
            } else if (c == 0) {
                out.append(REPLACEMENT);
                i++;
            } else {
                out.appendCodePoint(c);
                i += Character.charCount(c);
            }
        }
    }

    /** Append raw or RCDATA text, rewriting NUL bytes and references. */
    private static void rawText(String html, int start, int end, StringBuilder out,
            boolean rcdata) {
        if (rcdata) {
            text(html, start, end, out, true);
            return;
        }
        for (int i = start; i < end; i++) {
            char c = html.charAt(i);
            out.append(c == 0 ? REPLACEMENT.charAt(0) : c);
        }
    }

    /** Find the end tag closing a raw text or RCDATA element, or -1. */
    private static int findEndTag(String html, int from, String name) {
        String lower = html.toLowerCase(Locale.ROOT);
        String wanted = "</" + name;
        int i = from;
        while (true) {
            int close = lower.indexOf(wanted, i);
            if (close < 0) {
                return -1;
            }
            int after = close + wanted.length();
            if (after >= lower.length() || !isTagNameChar(lower.charAt(after))) {
                return close;
            }
            i = after;
        }
    }

    /** Whether the character is an ASCII letter. */
    private static boolean isAsciiLetter(char c) {
        return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z');
    }
}
