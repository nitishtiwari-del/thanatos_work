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

package com.github.pquerna.otp.internal;

/**
 * The formatting of Go's {@code fmt} package the library depends on.
 */
public final class GoFmt {

    /**
     * The largest number Go's format parser lets a width grow to before it reads another digit.
     * Past it the parser gives up and no longer recognises the verb that follows the width.
     */
    private static final long MAX_PARTIAL_WIDTH = 1_000_000L;

    private GoFmt() {
    }

    /**
     * Formats a number with a given width, as Go's {@code fmt.Sprintf("%0<width>d", value)} does:
     * a positive width zero fills the number on the left, a negative width is read by Go as the
     * flag that left justifies it and fills it with blanks on the right.
     *
     * @param width the width written into the format string
     * @param value the number to format
     * @return the formatted number
     */
    public static String zeroPadded(long width, int value) {
        long absWidth = width < 0 ? -width : width;
        if (absWidth < 0 || absWidth / 10 > MAX_PARTIAL_WIDTH) {
            return "%!(NOVERB)%!(EXTRA int32=" + value + ")";
        }
        String number = Integer.toString(value);
        int fill = (int) absWidth - number.length();
        if (fill <= 0) {
            return number;
        }
        StringBuilder out = new StringBuilder((int) absWidth);
        if (width < 0) {
            out.append(number);
            out.append(" ".repeat(fill));
            return out.toString();
        }
        boolean negative = value < 0;
        if (negative) {
            out.append('-');
        }
        out.append("0".repeat(fill));
        out.append(negative ? number.substring(1) : number);
        return out.toString();
    }
}
