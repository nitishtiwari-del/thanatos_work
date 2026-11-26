// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.dom;

import java.util.ArrayDeque;
import java.util.Deque;
import java.util.Locale;

/**
 * Rewrites the {@code select} elements of a document so that the tree a
 * general HTML parser builds from it matches the one the HTML5 tree builder
 * builds, in which the content of a {@code select} is parsed by its own
 * insertion mode.
 *
 * <p>In that insertion mode the elements of the document outside the
 * {@code select} stay open: an end tag for one of them is ignored, and
 * {@code </select>} closes every element open inside the {@code select}. A
 * start tag for {@code input}, {@code keygen}, {@code textarea} or another
 * {@code select} also closes the {@code select}.
 *
 * <p>A general parser instead stops at the boundaries of block elements, so
 * this class drops the end tags of the enclosing elements and closes the
 * elements still open at the end of the {@code select}.
 */
final class SelectTokens {
    private SelectTokens() {
    }

    /** The elements whose content is text, so no tag inside is markup. */
    private static final String[] RAW_TEXT = {
        "script", "style", "textarea", "title", "xmp", "iframe", "noembed",
        "noframes", "plaintext",
    };

    /** Whether a start tag closes the select insertion mode's element. */
    private static boolean closesSelect(String name) {
        return name.equals("input") || name.equals("keygen")
                || name.equals("textarea") || name.equals("select");
    }

    private static boolean isRawText(String name) {
        for (String candidate : RAW_TEXT) {
            if (candidate.equals(name)) {
                return true;
            }
        }
        return false;
    }

    /** Rewrite the select elements of the document. */
    static String rewrite(String html) {
        String lowerHtml = html.toLowerCase(Locale.ROOT);
        if (lowerHtml.indexOf("<select") < 0) {
            return html;
        }
        return rewrite(html, lowerHtml);
    }

    /** The rewriting, with the document already lowercased. */
    private static String rewrite(String html, String lowerHtml) {
        StringBuilder out = new StringBuilder(html.length());
        // The elements open inside the select being rewritten.
        Deque<String> open = new ArrayDeque<>();
        boolean inSelect = false;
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
                    end = rawTextEnd(html, after, lower);
                }
                out.append(html, i, end);
                i = end;
                continue;
            }
            if (!endTag) {
                if (lower.equals("select")) {
                    // A select start tag closes the select and starts
                    // another.
                    closeOpen(out, open);
                    inSelect = true;
                } else if (closesSelect(lower)) {
                    // These start tags close the select.
                    closeOpen(out, open);
                    inSelect = false;
                } else if (inSelect) {
                    if (html.charAt(after - 1) != '/') {
                        open.push(lower);
                    }
                }
                out.append(html, i, after);
                i = after;
                continue;
            }
            if (!inSelect) {
                // Outside a select the token is left as it is.
                out.append(html, i, after);
                i = after;
                continue;
            }
            switch (lower) {
                case "select":
                    closeOpen(out, open);
                    out.append(html, i, after);
                    inSelect = false;
                    break;
                default:
                    if (open.contains(lower)) {
                        // The element was opened inside the select, so the
                        // token closes it as usual.
                        out.append(html, i, after);
                        while (!open.isEmpty() && !open.pop().equals(lower)) {
                            // Also close the elements opened after it.
                        }
                    }
                    // Otherwise the select insertion mode ignores the token.
                    break;
            }
            i = after;
        }
        return out.toString();
    }

    /** Close the elements still open, innermost first. */
    private static void closeOpen(StringBuilder out, Deque<String> open) {
        for (String name : open) {
            out.append("</").append(name).append('>');
        }
        open.clear();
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

    /** Whether a character ends a tag name. */
    private static boolean isNameEnd(char c) {
        return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r'
                || c == '/' || c == '>';
    }
}
