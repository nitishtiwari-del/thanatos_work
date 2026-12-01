// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.dom;

import java.util.HashMap;
import java.util.Locale;
import java.util.Map;

/**
 * Renames the {@code head} and {@code body} elements which appear inside SVG
 * or MathML content, where the parser drops them instead of giving them a
 * place in the tree.
 *
 * <p>The tree builder handles those start tags by breaking out of the foreign
 * content: it ends the foreign element and processes the tag in the body
 * again, where a {@code head} start tag is handled by the "in head" rules
 * (no element is added, and the content which follows belongs to the body)
 * and a {@code body} start tag merges its attributes into the body element
 * which is already open. The renamed element stands in for the real one until
 * the tree is built: the conversion maps it back to its real name, which lets
 * the foreign content handling move the element and its content out of the
 * foreign element as it does for the other elements which break out, and
 * drop the head element while keeping its content.
 */
final class ForeignHeadBody {
    private ForeignHeadBody() {
    }

    /** The elements whose content is text, so no tag inside is markup. */
    private static final String[] RAW_TEXT = {
        "script", "style", "textarea", "title", "xmp", "iframe", "noembed",
        "noframes", "plaintext",
    };

    /** The result of the rewriting: the document and the placeholders. */
    record Result(String html, Map<String, String> placeholders) {
    }

    /**
     * Rename the head and body elements of the foreign content, and give the
     * placeholders which stand in for them.
     */
    static Result rewrite(String html) {
        Map<String, String> placeholders = new HashMap<>();
        String lowerHtml = html.toLowerCase(Locale.ROOT);
        if (lowerHtml.indexOf("<svg") < 0 && lowerHtml.indexOf("<math") < 0) {
            return new Result(html, placeholders);
        }
        StringBuilder out = new StringBuilder(html.length());
        // The depth of foreign content the scan is in, and the names of the
        // foreign elements which are open.
        int depth = 0;
        int i = 0;
        int n = html.length();
        while (i < n) {
            char c = html.charAt(i);
            if (c != '<') {
                out.append(c);
                i++;
                continue;
            }
            String name = tagName(html, i);
            if (name == null) {
                out.append(c);
                i++;
                continue;
            }
            boolean endTag = html.charAt(i + 1) == '/';
            int after = scanTagEnd(html, i);
            if (after < 0) {
                out.append(html, i, n);
                break;
            }
            String lower = name.toLowerCase(Locale.ROOT);
            if (isRawText(lower)) {
                // The content of these elements is text: skip it whole.
                int end = after;
                if (!endTag) {
                    end = rawTextEnd(lowerHtml, after, lower);
                }
                out.append(html, i, end);
                i = end;
                continue;
            }
            if (depth > 0 && (lower.equals("head") || lower.equals("body"))) {
                String placeholder = placeholders.get(lower);
                if (placeholder == null) {
                    placeholder = placeholder(lower, lowerHtml);
                    // The map gives the real name for the placeholder, as
                    // the conversion of a node does.
                    placeholders.put(placeholder, lower);
                }
                out.append('<');
                if (endTag) {
                    out.append('/');
                }
                int nameEnd = i + (endTag ? 2 : 1) + name.length();
                out.append(placeholder).append(html, nameEnd, after);
                i = after;
                continue;
            }
            if (lower.equals("svg") || lower.equals("math")) {
                depth = endTag ? Math.max(0, depth - 1) : depth + 1;
            }
            out.append(html, i, after);
            i = after;
        }
        return new Result(out.toString(), placeholders);
    }

    /**
     * A tag name which stands in for the given element and which the document
     * does not already use, so the parser cannot confuse it with real
     * content.
     */
    private static String placeholder(String tag, String lowerHtml) {
        for (int index = 0; index < 10; index++) {
            String candidate = "h2t" + tag + (index == 0 ? "" : Integer.toString(index));
            if (lowerHtml.indexOf("<" + candidate) < 0) {
                return candidate;
            }
        }
        return "h2t" + tag + "x";
    }

    /**
     * The end of the raw text element whose content starts at the given
     * position of the lowercased document.
     */
    private static int rawTextEnd(String lowerHtml, int from, String name) {
        int at = lowerHtml.indexOf("</" + name, from);
        if (at < 0) {
            return lowerHtml.length();
        }
        int end = lowerHtml.indexOf('>', at);
        if (end < 0) {
            return lowerHtml.length();
        }
        return end + 1;
    }

    /**
     * The name of the tag at the position, or null if there is none. A tag
     * name runs until white space, a solidus, the end of the tag or the end
     * of the document, and keeps the original case.
     */
    private static String tagName(String html, int i) {
        int at = i + (i + 1 < html.length() && html.charAt(i + 1) == '/' ? 2 : 1);
        if (at >= html.length() || !Character.isLetter(html.charAt(at))) {
            return null;
        }
        int end = at + 1;
        while (end < html.length() && !isNameEnd(html.charAt(end))) {
            end++;
        }
        return html.substring(at, end);
    }

    /** The position after the end of the tag, or -1 if it does not end. */
    private static int scanTagEnd(String html, int i) {
        int n = html.length();
        int at = i + 1;
        boolean quoted = false;
        char quote = 0;
        while (at < n) {
            char c = html.charAt(at);
            if (quoted) {
                if (c == quote) {
                    quoted = false;
                }
            } else if (c == '"' || c == '\'') {
                quoted = true;
                quote = c;
            } else if (c == '>') {
                return at + 1;
            }
            at++;
        }
        return -1;
    }

    private static boolean isNameEnd(char c) {
        return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
                || c == '/' || c == '>';
    }

    private static boolean isRawText(String name) {
        for (String candidate : RAW_TEXT) {
            if (candidate.equals(name)) {
                return true;
            }
        }
        return false;
    }
}
