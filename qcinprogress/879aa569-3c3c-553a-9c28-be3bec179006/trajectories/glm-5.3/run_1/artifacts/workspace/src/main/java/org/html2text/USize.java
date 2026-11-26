// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text;

/**
 * Helpers for the original's {@code usize} and {@code u64} values, which are
 * unsigned. They are held in Java {@code long}s; addition, subtraction and
 * multiplication wrap the same way, but comparisons, division and remainder
 * need these unsigned versions. Division by zero panics in the original.
 */
public final class USize {
    private USize() {
    }

    /** The unsigned maximum value. */
    public static final long MAX = -1L;

    /** The unsigned maximum value, named as usize::MAX. */
    public static final long MAX_VALUE = MAX;

    /** The unsigned maximum, divided by ten. */
    private static final long MAX_TENTH = Long.divideUnsigned(MAX, 10);

    /** Compare two values as unsigned. */
    public static int cmp(long a, long b) {
        return Long.compareUnsigned(a, b);
    }

    /** Whether a is less than b, as unsigned. */
    public static boolean lt(long a, long b) {
        return Long.compareUnsigned(a, b) < 0;
    }

    /** Whether a is at most b, as unsigned. */
    public static boolean le(long a, long b) {
        return Long.compareUnsigned(a, b) <= 0;
    }

    /** Whether a is greater than b, as unsigned. */
    public static boolean gt(long a, long b) {
        return Long.compareUnsigned(a, b) > 0;
    }

    /** Whether a is at least b, as unsigned. */
    public static boolean ge(long a, long b) {
        return Long.compareUnsigned(a, b) >= 0;
    }

    /** The smaller of two values, as unsigned. */
    public static long min(long a, long b) {
        return Long.compareUnsigned(a, b) <= 0 ? a : b;
    }

    /** The larger of two values, as unsigned. */
    public static long max(long a, long b) {
        return Long.compareUnsigned(a, b) >= 0 ? a : b;
    }

    /** a - b, saturating at zero, as unsigned. */
    public static long saturatingSub(long a, long b) {
        return lt(a, b) ? 0 : a - b;
    }

    /** Unsigned division, panicking on zero as the original does. */
    public static long div(long a, long b) {
        if (b == 0) {
            throw RustPanic.of("attempt to divide by zero");
        }
        return Long.divideUnsigned(a, b);
    }

    /** Unsigned division, which panics only on a zero divisor. */
    public static long divideUnsigned(long a, long b) {
        if (b == 0) {
            throw RustPanic.of("attempt to divide by zero");
        }
        return Long.divideUnsigned(a, b);
    }

    /** Unsigned remainder, panicking on zero as the original does. */
    public static long rem(long a, long b) {
        if (b == 0) {
            throw RustPanic.of("attempt to calculate the remainder with a divisor of zero");
        }
        return Long.remainderUnsigned(a, b);
    }

    /** Parse an unsigned decimal value, as Rust's u64::from_str does. */
    public static Long parse(String text) {
        if (text.isEmpty()) {
            return null;
        }
        long result = 0;
        for (int i = 0; i < text.length(); i++) {
            char c = text.charAt(i);
            if (c < '0' || c > '9') {
                return null;
            }
            int digit = c - '0';
            if (Long.compareUnsigned(result, MAX_TENTH) > 0) {
                return null;
            }
            long next = result * 10;
            if (Long.compareUnsigned(next, MAX - digit) > 0) {
                return null;
            }
            result = next + digit;
        }
        return result;
    }

    /** Parse an unsigned decimal value with an optional sign, like usize::from_str. */
    /**
     * Parse a signed integer as Rust's {@code i64::from_str} does, or null.
     *
     * <p>Unlike {@link #parseUsize} this accepts a leading minus, so that
     * attributes such as {@code <ol start="-1">} keep their value.
     */
    public static Long parseI64(String text) {
        String s = text;
        boolean negative = false;
        if (s.isEmpty()) {
            return null;
        }
        if (s.charAt(0) == '+') {
            s = s.substring(1);
        } else if (s.charAt(0) == '-') {
            negative = true;
            s = s.substring(1);
        }
        Long magnitude = parse(s);
        if (magnitude == null) {
            return null;
        }
        if (negative) {
            if (magnitude < 0 && magnitude != Long.MIN_VALUE) {
                // Below i64::MIN the parse fails and the caller uses its default.
                return null;
            }
            return -magnitude;
        }
        if (magnitude < 0) {
            // Above i64::MAX the parse fails and the caller uses its default.
            return null;
        }
        return magnitude;
    }

    public static Long parseUsize(String text) {
        String s = text;
        if (s.isEmpty()) {
            return null;
        }
        if (s.charAt(0) == '+') {
            s = s.substring(1);
        } else if (s.charAt(0) == '-') {
            return null;
        }
        return parse(s);
    }
}
