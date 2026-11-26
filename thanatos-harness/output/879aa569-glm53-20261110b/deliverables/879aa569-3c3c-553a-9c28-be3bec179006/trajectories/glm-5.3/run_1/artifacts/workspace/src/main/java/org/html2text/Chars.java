// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

/**
 * Character and string helpers matching the Rust semantics of the original
 * code: Rust's {@code char::is_whitespace} (the Unicode White_Space property,
 * which includes no-break space), the whitespace extensions used by the
 * renderer, and Rust's trim operations.
 */
public final class Chars {
    private Chars() {
    }

    /** Whether a character has the Unicode White_Space property (Rust's is_whitespace). */
    public static boolean isWhitespace(char c) {
        if ((c >= '\t' && c <= '\r') || c == ' ' || c == '\u0085' || c == '\u00a0') {
            return true;
        }
        return c == '\u1680' || (c >= '\u2000' && c <= '\u200a') || c == '\u2028'
                || c == '\u2029' || c == '\u202f' || c == '\u205f' || c == '\u3000';
    }

    /** Whether a code point has the Unicode White_Space property. */
    public static boolean isWhitespace(int cp) {
        if (cp > 0xffff) {
            return false;
        }
        return isWhitespace((char) cp);
    }

    /**
     * Whether this character always takes space: true for non-whitespace
     * and for no-break space.
     */
    public static boolean alwaysTakesSpace(char c) {
        if (c == '\u00a0') {
            return true;
        }
        return !isWhitespace(c);
    }

    /** Whether this code point always takes space. */
    public static boolean alwaysTakesSpace(int cp) {
        if (cp == 0xa0) {
            return true;
        }
        return !isWhitespace(cp);
    }

    /**
     * Whether a word before this character is allowed: true for most
     * whitespace, zero-width space, but not no-break space.
     */
    public static boolean isWordbreakPoint(char c) {
        if (c == '\u00a0') {
            return false;
        }
        if (c == '\u200b') {
            return true;
        }
        return isWhitespace(c);
    }

    /** Whether a word before this code point is allowed. */
    public static boolean isWordbreakPoint(int cp) {
        if (cp == 0xa0) {
            return false;
        }
        if (cp == 0x200b) {
            return true;
        }
        return isWhitespace(cp);
    }

    /** Trim characters which are not always taking space from both ends. */
    public static String trimCollapsibleWs(String s) {
        int start = 0;
        int end = s.length();
        while (start < end && !alwaysTakesSpace(s.charAt(start))) {
            start++;
        }
        while (end > start && !alwaysTakesSpace(s.charAt(end - 1))) {
            end--;
        }
        return s.substring(start, end);
    }

    /** Rust's {@code str::trim}: remove White_Space from both ends. */
    public static String trim(String s) {
        int start = 0;
        int end = s.length();
        while (start < end && isWhitespace(s.charAt(start))) {
            start++;
        }
        while (end > start && isWhitespace(s.charAt(end - 1))) {
            end--;
        }
        return s.substring(start, end);
    }

    /** Rust's {@code str::trim_start}: remove White_Space from the start. */
    public static String trimStart(String s) {
        int start = 0;
        int end = s.length();
        while (start < end && isWhitespace(s.charAt(start))) {
            start++;
        }
        return s.substring(start, end);
    }

    /** Rust's {@code str::trim_end}: remove White_Space from the end. */
    public static String trimEnd(String s) {
        int end = s.length();
        while (end > 0 && isWhitespace(s.charAt(end - 1))) {
            end--;
        }
        return s.substring(0, end);
    }

    /** Rust's {@code str::split_whitespace}: split on White_Space. */
    public static String[] splitWhitespace(String s) {
        java.util.List<String> result = new java.util.ArrayList<>();
        int i = 0;
        int len = s.length();
        while (i < len) {
            while (i < len && isWhitespace(s.charAt(i))) {
                i++;
            }
            int start = i;
            while (i < len && !isWhitespace(s.charAt(i))) {
                i++;
            }
            if (i > start) {
                result.add(s.substring(start, i));
            }
        }
        return result.toArray(new String[0]);
    }
}
