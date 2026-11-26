/*
 *  Copyright 2014 Paul Querna
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 *
 */

package com.github.pquerna.otp.internal;

import java.util.OptionalLong;

/** The parts of Go's {@code strconv} and {@code fmt} packages this library relies on. */
public final class GoNumbers {

    /** The largest magnitude {@code fmt} accepts while reading a width, {@code fmt.tooLarge}. */
    private static final int MAX_WIDTH = 1000000;

    /** The value above which multiplying by ten overflows an unsigned 64-bit number. */
    private static final long PARSE_UINT_CUTOFF = Long.divideUnsigned(-1L, 10) + 1;

    private GoNumbers() {
    }

    /**
     * Parses an unsigned 64-bit decimal number, as {@code strconv.ParseUint(s, 10, 64)} does: the
     * string must be a non-empty run of decimal digits whose value fits in 64 bits. No sign is
     * permitted.
     *
     * @param goString the number to parse, as a byte string
     * @return the parsed value, or an empty result where Go returns an error
     */
    public static OptionalLong parseUint64(String goString) {
        if (goString.isEmpty()) {
            return OptionalLong.empty();
        }
        long value = 0;
        for (int i = 0; i < goString.length(); i++) {
            int c = goString.charAt(i);
            if (c < '0' || c > '9') {
                return OptionalLong.empty();
            }
            if (Long.compareUnsigned(value, PARSE_UINT_CUTOFF) >= 0) {
                return OptionalLong.empty();
            }
            value *= 10;
            long next = value + (c - '0');
            if (Long.compareUnsigned(next, value) < 0) {
                return OptionalLong.empty();
            }
            value = next;
        }
        return OptionalLong.of(value);
    }

    /**
     * Parses a decimal number as {@code strconv.Atoi} does on a string short enough for its fast
     * path: an optional sign followed by at least one decimal digit.
     *
     * @param goString the number to parse, as a byte string
     * @return the parsed value, or an empty result where Go returns an error
     */
    public static OptionalLong atoi(String goString) {
        if (goString.isEmpty()) {
            return OptionalLong.empty();
        }
        int i = 0;
        char first = goString.charAt(0);
        boolean negative = first == '-';
        if (negative || first == '+') {
            i++;
            if (i >= goString.length()) {
                return OptionalLong.empty();
            }
        }
        long value = 0;
        for (; i < goString.length(); i++) {
            int c = goString.charAt(i);
            if (c < '0' || c > '9') {
                return OptionalLong.empty();
            }
            value = value * 10 + (c - '0');
        }
        return OptionalLong.of(negative ? -value : value);
    }

    /**
     * Formats an unsigned 64-bit value, as {@code strconv.FormatUint(v, 10)} does.
     *
     * @param value the value to format, as unsigned 64 bits
     * @return the decimal number
     */
    public static String formatUint64(long value) {
        return Long.toUnsignedString(value);
    }

    /**
     * Formats a 32-bit value with the zero-filling format string Go's {@code Digits.Format} builds
     * from a width, that is {@code fmt.Sprintf(fmt.Sprintf("%%0%dd", width), value)}. A negative
     * width leaves a '-' in the format string, which {@code fmt} reads as the left-justify flag
     * that turns zero filling off, and a width too long for {@code fmt} swallows the verb along
     * with it, leaving the argument unused.
     *
     * @param width the number of characters to fill up to
     * @param value the value to format
     * @return the formatted value
     */
    public static String zeroFill(long width, int value) {
        String digits = Integer.toString(value);
        boolean negative = digits.startsWith("-");
        if (negative) {
            digits = digits.substring(1);
        }
        String decimals = Long.toString(width);
        boolean leftJustify = decimals.startsWith("-");
        if (leftJustify) {
            decimals = decimals.substring(1);
        }
        long parsed = parseWidth(decimals);
        if (parsed < 0) {
            return "%!(NOVERB)%!(EXTRA int32=" + value + ")";
        }
        int paddedWidth = (int) parsed;
        StringBuilder out = new StringBuilder();
        if (negative) {
            out.append('-');
        }
        if (leftJustify) {
            out.append(digits);
            while (out.length() < paddedWidth) {
                out.append(' ');
            }
            return out.toString();
        }
        for (int i = out.length() + digits.length(); i < paddedWidth; i++) {
            out.append('0');
        }
        out.append(digits);
        return out.toString();
    }

    /**
     * Reads a width out of a format string, as {@code fmt.parsenum} does, including its guard
     * against crazy long numbers.
     *
     * @return the width, or -1 where {@code fmt} gives up on the format string
     */
    private static long parseWidth(String decimals) {
        long num = 0;
        for (int i = 0; i < decimals.length(); i++) {
            if (num > MAX_WIDTH) {
                return -1;
            }
            num = num * 10 + (decimals.charAt(i) - '0');
        }
        return num;
    }

    /**
     * Returns the double Go's {@code float64()} conversion gives for an unsigned 64-bit value.
     *
     * @param value the value to convert, as unsigned 64 bits
     * @return the value as a double
     */
    public static double unsignedToDouble(long value) {
        if (value >= 0) {
            return value;
        }
        return Double.parseDouble(Long.toUnsignedString(value));
    }
}
