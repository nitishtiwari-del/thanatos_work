// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

import java.util.ArrayList;
import java.util.List;

/**
 * Character and string helpers with the behaviour the original relies on.
 *
 * <p>Whitespace is the Unicode {@code White_Space} property, which is what the original's
 * character and string methods use, and which differs from {@link Character#isWhitespace}.
 */
public final class Chars {

    private static final char NO_BREAK_SPACE = '\u00A0';
    private static final char ZERO_WIDTH_SPACE = '\u200B';

    private Chars() {
    }

    /**
     * Returns whether a code point has the Unicode {@code White_Space} property.
     *
     * @param codePoint the code point to test
     * @return true if it is whitespace
     */
    public static boolean isWhitespace(int codePoint) {
        return switch (codePoint) {
            case 0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x20, 0x85, 0xA0, 0x1680, 0x2028, 0x2029,
                 0x202F, 0x205F, 0x3000 -> true;
            default -> codePoint >= 0x2000 && codePoint <= 0x200A;
        };
    }

    /**
     * Returns whether this character always takes space, which is true for anything which is not
     * whitespace, and for the non-breaking space.
     *
     * @param codePoint the code point to test
     * @return true if the character always takes space
     */
    public static boolean alwaysTakesSpace(int codePoint) {
        return codePoint == NO_BREAK_SPACE || !isWhitespace(codePoint);
    }

    /**
     * Returns whether a word may be broken before this character, which is true for most
     * whitespace (but not the non-breaking space) and for the zero width space.
     *
     * @param codePoint the code point to test
     * @return true if a line may be broken here
     */
    public static boolean isWordbreakPoint(int codePoint) {
        if (codePoint == NO_BREAK_SPACE) {
            return false;
        }
        if (codePoint == ZERO_WIDTH_SPACE) {
            return true;
        }
        return isWhitespace(codePoint);
    }

    /**
     * Trims leading and trailing whitespace, except for hard spaces.
     *
     * @param text the text to trim
     * @return the trimmed text
     */
    public static String trimCollapsibleWs(String text) {
        int start = 0;
        int end = text.length();
        while (start < end) {
            int codePoint = text.codePointAt(start);
            if (alwaysTakesSpace(codePoint)) {
                break;
            }
            start += Character.charCount(codePoint);
        }
        while (end > start) {
            int codePoint = text.codePointBefore(end);
            if (alwaysTakesSpace(codePoint)) {
                break;
            }
            end -= Character.charCount(codePoint);
        }
        return text.substring(start, end);
    }

    /**
     * Trims leading and trailing whitespace.
     *
     * @param text the text to trim
     * @return the trimmed text
     */
    public static String trim(String text) {
        int start = 0;
        int end = text.length();
        while (start < end) {
            int codePoint = text.codePointAt(start);
            if (!isWhitespace(codePoint)) {
                break;
            }
            start += Character.charCount(codePoint);
        }
        while (end > start) {
            int codePoint = text.codePointBefore(end);
            if (!isWhitespace(codePoint)) {
                break;
            }
            end -= Character.charCount(codePoint);
        }
        return text.substring(start, end);
    }

    /**
     * Returns the index of the first character which is not whitespace.
     *
     * @param text the text to scan
     * @return the index where the text proper starts
     */
    public static int trimStartIndex(String text) {
        int start = 0;
        while (start < text.length()) {
            int codePoint = text.codePointAt(start);
            if (!isWhitespace(codePoint)) {
                break;
            }
            start += Character.charCount(codePoint);
        }
        return start;
    }

    /**
     * Returns the index after the last character which is not the given character.
     *
     * @param text the text to scan
     * @param trailing the character to trim
     * @return the index where the trailing run starts
     */
    public static int trimEndMatchesIndex(String text, char trailing) {
        int end = text.length();
        while (end > 0 && text.charAt(end - 1) == trailing) {
            end--;
        }
        return end;
    }

    /**
     * Splits text on runs of whitespace, dropping empty pieces.
     *
     * @param text the text to split
     * @return the pieces
     */
    public static List<String> splitWhitespace(String text) {
        List<String> result = new ArrayList<>();
        int index = 0;
        while (index < text.length()) {
            int codePoint = text.codePointAt(index);
            if (isWhitespace(codePoint)) {
                index += Character.charCount(codePoint);
                continue;
            }
            int start = index;
            while (index < text.length()) {
                int next = text.codePointAt(index);
                if (isWhitespace(next)) {
                    break;
                }
                index += Character.charCount(next);
            }
            result.add(text.substring(start, index));
        }
        return result;
    }
}
