/*
 * Copyright 2014 Paul Querna
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package com.github.pquerna.otp;

import java.util.Locale;
import java.util.Objects;

/**
 * How many characters a one time passcode has.
 *
 * <p>The library treats the digit count as a plain number: it may be any value
 * the original Go library accepts, including one outside the usual six and
 * eight, and it is used both as the width of a formatted passcode and as the
 * number of characters that are compared when one is validated.</p>
 */
public final class Digits {

    /**
     * Six digits, the length RFC 4226 and RFC 6238 require.
     */
    public static final Digits SIX = new Digits(6);

    /**
     * Eight digits, the length the Steam mobile application uses.
     */
    public static final Digits EIGHT = new Digits(8);

    private final long value;

    private Digits(long value) {
        this.value = value;
    }

    /**
     * Creates a digit count from a number.
     *
     * @param value the number of characters a passcode has
     * @return a new digit count
     */
    public static Digits of(long value) {
        return new Digits(value);
    }

    /**
     * Returns the number of characters a passcode has.
     *
     * @return the digit count
     */
    public long value() {
        return this.value;
    }

    /**
     * Returns the number of characters a passcode has, as Go's
     * {@code Digits.Length} does.
     *
     * @return the digit count as an {@code int}
     */
    public int length() {
        return (int) this.value;
    }

    /**
     * Formats a passcode value with this many characters, as Go's
     * {@code Digits.Format} does: the value is padded with zeroes, or with
     * spaces to the right for a negative count, and a count of zero pads with
     * nothing.
     *
     * @param in the passcode value
     * @return the formatted passcode
     */
    public String format(int in) {
        if (this.value < 0) {
            return String.format(Locale.ROOT, "%-" + (-this.value) + "d", in);
        }
        if (this.value == 0) {
            return String.format(Locale.ROOT, "%d", in);
        }
        if (this.value == 6) {
            return String.format(Locale.ROOT, "%06d", in);
        }
        if (this.value == 8) {
            return String.format(Locale.ROOT, "%08d", in);
        }
        return String.format(Locale.ROOT, "%0" + this.value + "d", in);
    }

    /**
     * Returns the digit count as a decimal number, as Go's
     * {@code Digits.String} does.
     *
     * @return the digit count in decimal
     */
    @Override
    public String toString() {
        return Long.toString(this.value);
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof Digits)) {
            return false;
        }
        return this.value == ((Digits) other).value;
    }

    @Override
    public int hashCode() {
        return Objects.hashCode(this.value);
    }
}
