// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

/**
 * The display width of characters and strings, in terminal cells.
 *
 * <p>This is the measure the original implementation took from the {@code unicode-width} crate:
 * the width of a character comes from the Unicode Character Database (see
 * {@link UnicodeWidthData}), and the width of a string is the sum of the widths of its
 * characters with a few sequences measured as a single unit (emoji presentation sequences,
 * emoji ZWJ sequences, emoji modifier sequences and a small number of ligatures).
 */
public final class UnicodeWidth {

    /** The width of a character which has no width at all, such as a C0 control. */
    public static final int NO_WIDTH = -1;

    private static final int ZERO_WIDTH_SPACE = 0x200B;
    private static final int VARIATION_SELECTOR_15 = 0xFE0E;
    private static final int VARIATION_SELECTOR_16 = 0xFE0F;
    private static final int ZERO_WIDTH_JOINER = 0x200D;
    private static final int KHMER_COENG = 0x17D2;
    private static final int KHMER_SIGN_BEYYAL = 0x17D8;
    private static final int EMOJI_MODIFIER_FIRST = 0x1F3FB;
    private static final int EMOJI_MODIFIER_LAST = 0x1F3FF;

    private UnicodeWidth() {
    }

    /**
     * Returns the width of a single code point in cells, or {@link #NO_WIDTH} if the code point
     * has no width at all (the C0 and C1 control characters).
     *
     * @param codePoint the code point to measure
     * @return the width in cells, or {@link #NO_WIDTH}
     */
    public static int charWidth(int codePoint) {
        if (codePoint < 0x20 || (codePoint >= 0x7F && codePoint < 0xA0)) {
            return NO_WIDTH;
        }
        if (codePoint < 0x7F) {
            return 1;
        }
        if (codePoint == KHMER_SIGN_BEYYAL) {
            return 3;
        }
        if (inTable(UnicodeWidthData.ZERO_WIDTH, codePoint)) {
            return 0;
        }
        if (inTable(UnicodeWidthData.WIDE, codePoint)) {
            return 2;
        }
        return 1;
    }

    /**
     * Returns the width of a code point in cells, treating a code point with no width as zero.
     *
     * @param codePoint the code point to measure
     * @return the width in cells
     */
    public static int charWidthOrZero(int codePoint) {
        int width = charWidth(codePoint);
        return width == NO_WIDTH ? 0 : width;
    }

    /**
     * Returns the display width of a string in cells.
     *
     * @param text the string to measure
     * @return the width in cells
     */
    public static int strWidth(String text) {
        // The sequences are recognised by walking the string from right to left, carrying what is
        // known about the characters to the right in `follow`.
        int total = 0;
        Follow follow = Follow.NONE;
        boolean vs16 = false;
        boolean vs15 = false;
        boolean zwjChain = false;
        int index = text.length();
        while (index > 0) {
            int codePoint = text.codePointBefore(index);
            index -= Character.charCount(codePoint);

            if (codePoint == VARIATION_SELECTOR_16) {
                vs16 = true;
                vs15 = false;
                continue;
            }
            if (codePoint == VARIATION_SELECTOR_15) {
                vs15 = true;
                vs16 = false;
                continue;
            }
            if (codePoint == ZERO_WIDTH_JOINER) {
                zwjChain = follow == Follow.EMOJI_PRESENTATION;
                follow = Follow.NONE;
                vs16 = false;
                vs15 = false;
                continue;
            }

            int width = charWidthOrZero(codePoint);
            boolean emojiPresentation = inTable(UnicodeWidthData.EMOJI_PRESENTATION, codePoint);
            if (inTable(UnicodeWidthData.VARIATION_SEQUENCE_BASE, codePoint)) {
                if (vs16) {
                    width = 2;
                    emojiPresentation = true;
                } else if (vs15) {
                    width = 1;
                    emojiPresentation = false;
                }
            }
            vs16 = false;
            vs15 = false;

            if (codePoint >= EMOJI_MODIFIER_FIRST && codePoint <= EMOJI_MODIFIER_LAST) {
                // A modifier belongs to the base before it, so it stays in the chain.
                total += zwjChain ? 0 : width;
                follow = Follow.EMOJI_MODIFIER;
                continue;
            }
            if (follow == Follow.EMOJI_MODIFIER
                    && inTable(UnicodeWidthData.EMOJI_MODIFIER_BASE, codePoint)) {
                follow = Follow.EMOJI_PRESENTATION;
                zwjChain = false;
                continue;
            }
            if (zwjChain && emojiPresentation) {
                // This unit of the sequence is covered by the width counted to the right; the
                // chain continues only if the character before it is another joiner.
                follow = Follow.EMOJI_PRESENTATION;
                zwjChain = false;
                continue;
            }
            if (follow == Follow.ALEF && inTable(UnicodeWidthData.LAM, codePoint)) {
                follow = Follow.NONE;
                continue;
            }
            if (follow == Follow.KHMER_CONSONANT && codePoint == KHMER_COENG) {
                total -= 1;
                follow = Follow.NONE;
                continue;
            }
            if (follow == Follow.LISU_TONE && inTable(UnicodeWidthData.LISU_LETTER, codePoint)) {
                follow = Follow.NONE;
                continue;
            }

            zwjChain = false;
            total += width;
            if (emojiPresentation) {
                follow = Follow.EMOJI_PRESENTATION;
            } else if (inTable(UnicodeWidthData.ALEF, codePoint)) {
                follow = Follow.ALEF;
            } else if (inTable(UnicodeWidthData.KHMER_CONSONANT, codePoint)) {
                follow = Follow.KHMER_CONSONANT;
            } else if (inTable(UnicodeWidthData.LISU_TONE, codePoint)) {
                follow = Follow.LISU_TONE;
            } else {
                follow = Follow.NONE;
            }
        }
        return Math.max(total, 0);
    }

    /**
     * Returns whether this code point is a zero width space, which the renderer drops.
     *
     * @param codePoint the code point to test
     * @return true for U+200B
     */
    public static boolean isZeroWidthSpace(int codePoint) {
        return codePoint == ZERO_WIDTH_SPACE;
    }

    private static boolean inTable(int[] table, int codePoint) {
        int low = 0;
        int high = table.length / 2 - 1;
        while (low <= high) {
            int mid = (low + high) >>> 1;
            if (codePoint < table[mid * 2]) {
                high = mid - 1;
            } else if (codePoint > table[mid * 2 + 1]) {
                low = mid + 1;
            } else {
                return true;
            }
        }
        return false;
    }

    /** What is known about the characters to the right of the one being measured. */
    private enum Follow {
        NONE,
        EMOJI_PRESENTATION,
        EMOJI_MODIFIER,
        ALEF,
        KHMER_CONSONANT,
        LISU_TONE,
    }
}
