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
 */

package com.github.pquerna.otp;

import com.github.pquerna.otp.internal.GoFmt;

/**
 * Digits represents the number of digits present in the user's OTP passcode. Six and Eight are the
 * most common values.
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
     * Returns the digit count of a number.
     *
     * @param value the number of digits, keeping all 64 bits of Go's signed integer
     * @return the matching digit count
     */
    public static Digits of(long value) {
        return new Digits(value);
    }

    /**
     * Returns the number of digits.
     *
     * @return the digit count, keeping all 64 bits of Go's signed integer
     */
    public long value() {
        return value;
    }

    /**
     * Returns the number of characters for this Digits.
     *
     * @return the digit count
     */
    public int length() {
        return (int) value;
    }

    /**
     * Converts an integer into the zero-filled size for this Digits.
     *
     * @param in the number to format
     * @return the number, filled with zeroes up to the digit count
     */
    public String format(int in) {
        return GoFmt.zeroPadded(value, in);
    }

    @Override
    public boolean equals(Object other) {
        return other instanceof Digits && ((Digits) other).value == value;
    }

    @Override
    public int hashCode() {
        return Long.hashCode(value);
    }

    /** Returns the digit count in decimal. */
    @Override
    public String toString() {
        return Long.toString(value);
    }
}
