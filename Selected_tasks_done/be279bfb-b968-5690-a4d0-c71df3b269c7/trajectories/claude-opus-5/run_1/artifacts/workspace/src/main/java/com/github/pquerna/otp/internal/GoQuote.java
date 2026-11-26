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

/** Go's {@code strconv.Quote}, which error messages built with {@code %q} are made of. */
public final class GoQuote {

    private static final String LOWER_HEX = "0123456789abcdef";

    private GoQuote() {
    }

    /**
     * Returns a double-quoted Go string literal of a byte string, as {@code strconv.Quote} does:
     * printable runes are kept, the quote and the backslash are always escaped, the control
     * characters Go has short escapes for use them, and anything else becomes a hexadecimal or a
     * code point escape. Bytes that are not valid UTF-8 are escaped one by one.
     *
     * @param goString the byte string to quote
     * @return the quoted byte string
     */
    public static String quote(String goString) {
        StringBuilder out = new StringBuilder(goString.length() + 2);
        out.append('"');
        int i = 0;
        while (i < goString.length()) {
            int c = goString.charAt(i);
            long decoded = c >= 0x80 ? GoString.decodeRune(goString, i) : (((long) c) << 32) | 1;
            int rune = (int) (decoded >> 32);
            int width = (int) (decoded & 0xFFFFFFFFL);
            if (width == 1 && rune == GoString.RUNE_ERROR) {
                out.append("\\x").append(LOWER_HEX.charAt(c >> 4)).append(LOWER_HEX.charAt(c & 0xF));
                i++;
                continue;
            }
            appendEscapedRune(out, rune);
            i += width;
        }
        out.append('"');
        return out.toString();
    }

    private static void appendEscapedRune(StringBuilder out, int rune) {
        if (rune == '"' || rune == '\\') {
            out.append('\\').append((char) rune);
            return;
        }
        if (GoPrintable.isPrint(rune)) {
            GoString.appendRune(out, rune);
            return;
        }
        switch (rune) {
            case 0x07 -> out.append("\\a");
            case '\b' -> out.append("\\b");
            case '\f' -> out.append("\\f");
            case '\n' -> out.append("\\n");
            case '\r' -> out.append("\\r");
            case '\t' -> out.append("\\t");
            case 0x0B -> out.append("\\v");
            default -> {
                if (rune < ' ' || rune == 0x7F) {
                    out.append("\\x");
                    appendHex(out, rune, 2);
                } else if (rune < 0x10000) {
                    out.append("\\u");
                    appendHex(out, rune, 4);
                } else {
                    out.append("\\U");
                    appendHex(out, rune, 8);
                }
            }
        }
    }

    private static void appendHex(StringBuilder out, int value, int digits) {
        for (int shift = (digits - 1) * 4; shift >= 0; shift -= 4) {
            out.append(LOWER_HEX.charAt((value >> shift) & 0xF));
        }
    }
}
