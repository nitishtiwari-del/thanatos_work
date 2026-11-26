// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text;

/**
 * Helpers for widths and other sizes, which the original counts in {@code usize}.
 *
 * <p>Sizes are held in a {@code long} and read as unsigned 64 bit numbers, so that {@code +},
 * {@code -} and {@code *} wrap exactly as they do in the original (which is built without
 * overflow checks); the operations which differ for unsigned numbers - comparison, division and
 * conversion to an index - are provided here.
 */
public final class Usize {

    /** The largest size, {@code usize::MAX}. */
    public static final long MAX = -1L;

    private Usize() {
    }

    /**
     * Returns whether {@code a} is less than {@code b}.
     *
     * @param a the left operand
     * @param b the right operand
     * @return the comparison result
     */
    public static boolean lt(long a, long b) {
        return Long.compareUnsigned(a, b) < 0;
    }

    /**
     * Returns whether {@code a} is less than or equal to {@code b}.
     *
     * @param a the left operand
     * @param b the right operand
     * @return the comparison result
     */
    public static boolean le(long a, long b) {
        return Long.compareUnsigned(a, b) <= 0;
    }

    /**
     * Returns whether {@code a} is greater than {@code b}.
     *
     * @param a the left operand
     * @param b the right operand
     * @return the comparison result
     */
    public static boolean gt(long a, long b) {
        return Long.compareUnsigned(a, b) > 0;
    }

    /**
     * Returns whether {@code a} is greater than or equal to {@code b}.
     *
     * @param a the left operand
     * @param b the right operand
     * @return the comparison result
     */
    public static boolean ge(long a, long b) {
        return Long.compareUnsigned(a, b) >= 0;
    }

    /**
     * Returns the smaller of two sizes.
     *
     * @param a the first size
     * @param b the second size
     * @return the smaller size
     */
    public static long min(long a, long b) {
        return lt(a, b) ? a : b;
    }

    /**
     * Returns the larger of two sizes.
     *
     * @param a the first size
     * @param b the second size
     * @return the larger size
     */
    public static long max(long a, long b) {
        return gt(a, b) ? a : b;
    }

    /**
     * Returns {@code a / b}.
     *
     * @param a the dividend
     * @param b the divisor
     * @return the quotient
     */
    public static long div(long a, long b) {
        return Long.divideUnsigned(a, b);
    }

    /**
     * Returns {@code a - b}, or zero if that would be negative.
     *
     * @param a the left operand
     * @param b the right operand
     * @return the saturating difference
     */
    public static long saturatingSub(long a, long b) {
        return ge(a, b) ? a - b : 0;
    }

    /**
     * Returns the size as an {@code int} index.
     *
     * @param value the size to convert
     * @return the size as an int
     * @throws OutOfMemoryError if the size is too large to be an index
     */
    public static int toIndex(long value) {
        if (value < 0 || value > Integer.MAX_VALUE) {
            throw new OutOfMemoryError("size too large: " + Long.toUnsignedString(value));
        }
        return (int) value;
    }

    /**
     * Returns a string of {@code count} spaces.
     *
     * @param count how many spaces
     * @return the spaces
     */
    public static String spaces(long count) {
        return " ".repeat(toIndex(count));
    }

    /**
     * Returns {@code text} repeated {@code count} times.
     *
     * @param text the string to repeat
     * @param count how many copies
     * @return the repeated string
     */
    public static String repeat(String text, long count) {
        return text.repeat(toIndex(count));
    }
}
