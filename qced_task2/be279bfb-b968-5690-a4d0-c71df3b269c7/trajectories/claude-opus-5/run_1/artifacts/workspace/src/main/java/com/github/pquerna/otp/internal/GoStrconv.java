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
 * The parts of Go's {@code strconv} package the library depends on.
 */
public final class GoStrconv {

    private static final char[] LOWER_HEX = "0123456789abcdef".toCharArray();

    /** The rune Go's UTF-8 decoder returns for a byte that cannot start a valid sequence. */
    private static final int RUNE_ERROR = 0xFFFD;

    private GoStrconv() {
    }

    /**
     * Quotes a string the way Go's {@code strconv.Quote} does.
     *
     * <p>The result is a double quoted Go string literal: printable runes are written as they are,
     * everything else is escaped. Bytes that are not valid UTF-8 become {@code \xNN} escapes.
     *
     * @param s the string to quote
     * @return the quoted form of the UTF-8 bytes of {@code s}
     */
    public static String quote(String s) {
        return quoteBytes(GoStrings.toByteString(s));
    }

    /**
     * Quotes a byte string the way Go's {@code strconv.Quote} does.
     *
     * @param byteString the bytes to quote, one character per byte
     * @return the quoted form of those bytes
     */
    public static String quoteBytes(String byteString) {
        StringBuilder out = new StringBuilder(byteString.length() + 2);
        out.append('"');
        int i = 0;
        while (i < byteString.length()) {
            int width = runeWidth(byteString, i);
            int rune = runeAt(byteString, i, width);
            if (width == 1 && rune == RUNE_ERROR) {
                appendHexEscape(out, byteString.charAt(i));
            } else {
                appendEscapedRune(out, rune);
            }
            i += width;
        }
        out.append('"');
        return out.toString();
    }

    /**
     * Parses an unsigned 64 bit decimal number, as Go's {@code strconv.ParseUint(s, 10, 64)} does.
     *
     * @param s the text to parse
     * @return the value, keeping all 64 bits, or {@code null} where Go returns an error
     */
    public static Long parseUint(String s) {
        if (s.isEmpty()) {
            return null;
        }
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c < '0' || c > '9') {
                return null;
            }
        }
        try {
            return Long.parseUnsignedLong(s);
        } catch (NumberFormatException overflow) {
            return null;
        }
    }

    /**
     * Formats an unsigned 64 bit number, as Go's {@code strconv.FormatUint(v, 10)} does.
     *
     * @param v the number, whose 64 bits are read as unsigned
     * @return the number in decimal
     */
    public static String formatUint(long v) {
        return Long.toUnsignedString(v);
    }

    private static void appendEscapedRune(StringBuilder out, int rune) {
        if (rune == '"' || rune == '\\') {
            out.append('\\').append((char) rune);
            return;
        }
        if (GoPrintable.isPrint(rune)) {
            out.appendCodePoint(rune);
            return;
        }
        switch (rune) {
            case 0x07:
                out.append("\\a");
                return;
            case '\b':
                out.append("\\b");
                return;
            case '\f':
                out.append("\\f");
                return;
            case '\n':
                out.append("\\n");
                return;
            case '\r':
                out.append("\\r");
                return;
            case '\t':
                out.append("\\t");
                return;
            case 0x0B:
                out.append("\\v");
                return;
            default:
                break;
        }
        if (rune < ' ' || rune == 0x7F) {
            appendHexEscape(out, rune);
        } else if (rune < 0x10000) {
            out.append("\\u");
            appendHexDigits(out, rune, 4);
        } else {
            out.append("\\U");
            appendHexDigits(out, rune, 8);
        }
    }

    private static void appendHexEscape(StringBuilder out, int b) {
        out.append("\\x");
        appendHexDigits(out, b & 0xFF, 2);
    }

    private static void appendHexDigits(StringBuilder out, int value, int digits) {
        for (int shift = (digits - 1) * 4; shift >= 0; shift -= 4) {
            out.append(LOWER_HEX[(value >> shift) & 0xF]);
        }
    }

    /**
     * Returns the width in bytes of the rune encoded at {@code i}, as Go's
     * {@code utf8.DecodeRuneInString} reports it: 1 for a byte that does not start a valid UTF-8
     * sequence.
     */
    private static int runeWidth(String byteString, int i) {
        int b0 = byteString.charAt(i);
        if (b0 < 0x80) {
            return 1;
        }
        int expected;
        int lowerSecond = 0x80;
        int upperSecond = 0xBF;
        if (b0 >= 0xC2 && b0 <= 0xDF) {
            expected = 2;
        } else if (b0 >= 0xE0 && b0 <= 0xEF) {
            expected = 3;
            if (b0 == 0xE0) {
                lowerSecond = 0xA0;
            } else if (b0 == 0xED) {
                upperSecond = 0x9F;
            }
        } else if (b0 >= 0xF0 && b0 <= 0xF4) {
            expected = 4;
            if (b0 == 0xF0) {
                lowerSecond = 0x90;
            } else if (b0 == 0xF4) {
                upperSecond = 0x8F;
            }
        } else {
            return 1;
        }
        if (i + expected > byteString.length()) {
            return 1;
        }
        int b1 = byteString.charAt(i + 1);
        if (b1 < lowerSecond || b1 > upperSecond) {
            return 1;
        }
        for (int k = 2; k < expected; k++) {
            int bk = byteString.charAt(i + k);
            if (bk < 0x80 || bk > 0xBF) {
                return 1;
            }
        }
        return expected;
    }

    private static int runeAt(String byteString, int i, int width) {
        int b0 = byteString.charAt(i);
        switch (width) {
            case 1:
                return b0 < 0x80 ? b0 : RUNE_ERROR;
            case 2:
                return ((b0 & 0x1F) << 6) | (byteString.charAt(i + 1) & 0x3F);
            case 3:
                return ((b0 & 0x0F) << 12)
                        | ((byteString.charAt(i + 1) & 0x3F) << 6)
                        | (byteString.charAt(i + 2) & 0x3F);
            default:
                return ((b0 & 0x07) << 18)
                        | ((byteString.charAt(i + 1) & 0x3F) << 12)
                        | ((byteString.charAt(i + 2) & 0x3F) << 6)
                        | (byteString.charAt(i + 3) & 0x3F);
        }
    }
}
