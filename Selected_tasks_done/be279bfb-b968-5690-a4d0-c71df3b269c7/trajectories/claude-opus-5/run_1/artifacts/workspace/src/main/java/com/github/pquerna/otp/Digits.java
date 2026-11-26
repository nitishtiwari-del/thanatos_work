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

package com.github.pquerna.otp;

import com.github.pquerna.otp.internal.GoNumbers;

/**
 * Digits represents the number of digits present in the user's OTP passcode. Six and Eight are the
 * most common values.
 *
 * <p>Go holds the number in an {@code int}, which is 64 bits wide on the platforms this library
 * runs on, so a {@code Digits} carries a {@code long}.</p>
 */
public final class Digits {

    /** Six digits, the most common value. */
    public static final Digits SIX = new Digits(6);

    /** Eight digits. */
    public static final Digits EIGHT = new Digits(8);

    private final long value;

    private Digits(long value) {
        this.value = value;
    }

    /**
     * Returns the digits of a number.
     *
     * @param value the number of digits
     * @return the digits
     */
    public static Digits of(long value) {
        if (value == 6) {
            return SIX;
        }
        if (value == 8) {
            return EIGHT;
        }
        return new Digits(value);
    }

    /**
     * Returns the number of digits.
     *
     * @return the number of digits
     */
    public long value() {
        return value;
    }

    /**
     * Returns the number of characters for this Digits.
     *
     * @return the number of characters
     */
    public int length() {
        return (int) value;
    }

    /**
     * Converts an integer into the zero-filled size for this Digits.
     *
     * @param in the integer to format
     * @return the formatted integer
     */
    public String format(int in) {
        return GoNumbers.zeroFill(value, in);
    }

    @Override
    public String toString() {
        return Long.toString(value);
    }

    @Override
    public boolean equals(Object other) {
        return other instanceof Digits && ((Digits) other).value == value;
    }

    @Override
    public int hashCode() {
        return Long.hashCode(value);
    }
}
