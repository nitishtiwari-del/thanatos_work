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

import java.nio.charset.StandardCharsets;

/**
 * Go string semantics for Java strings.
 *
 * <p>A Go string is a sequence of bytes, usually holding UTF-8 text, and the standard library
 * indexes, slices and measures it by byte. To keep that behaviour, the helpers here work on a
 * <em>byte string</em>: a Java string whose characters are all in the range {@code 0..255}, one
 * character per byte of the Go string. {@link #fromText(String)} and {@link #toText(String)}
 * convert between Java text and that representation.</p>
 */
public final class GoString {

    /** The code points of Go's {@code unicode.White_Space} table, as pairs of range bounds. */
    private static final int[] WHITE_SPACE = {
            0x09, 0x0D, 0x20, 0x20, 0x85, 0x85, 0xA0, 0xA0, 0x1680, 0x1680, 0x2000, 0x200A,
            0x2028, 0x2029, 0x202F, 0x202F, 0x205F, 0x205F, 0x3000, 0x3000,
    };

    /** The rune Go decodes an invalid UTF-8 byte to, {@code utf8.RuneError}. */
    static final int RUNE_ERROR = 0xFFFD;

    private GoString() {
    }

    /**
     * Returns the byte string Go would see for the given Java text, that is its UTF-8 encoding
     * with one character per byte. Characters that are not part of a surrogate pair are encoded
     * like any other code point, which makes them invalid UTF-8, just as they are for Go.
     *
     * @param text the text to convert
     * @return the byte string of the text
     */
    public static String fromText(String text) {
        StringBuilder out = new StringBuilder(text.length() + 8);
        int i = 0;
        while (i < text.length()) {
            int cp = text.charAt(i);
            i++;
            if (Character.isHighSurrogate((char) cp) && i < text.length()
                    && Character.isLowSurrogate(text.charAt(i))) {
                cp = Character.toCodePoint((char) cp, text.charAt(i));
                i++;
            }
            appendRune(out, cp);
        }
        return out.toString();
    }

    /** Appends the UTF-8 encoding of a code point to a byte string. */
    static void appendRune(StringBuilder out, int cp) {
        if (cp < 0x80) {
            out.append((char) cp);
        } else if (cp < 0x800) {
            out.append((char) (0xC0 | (cp >> 6)));
            out.append((char) (0x80 | (cp & 0x3F)));
        } else if (cp < 0x10000) {
            out.append((char) (0xE0 | (cp >> 12)));
            out.append((char) (0x80 | ((cp >> 6) & 0x3F)));
            out.append((char) (0x80 | (cp & 0x3F)));
        } else {
            out.append((char) (0xF0 | (cp >> 18)));
            out.append((char) (0x80 | ((cp >> 12) & 0x3F)));
            out.append((char) (0x80 | ((cp >> 6) & 0x3F)));
            out.append((char) (0x80 | (cp & 0x3F)));
        }
    }

    /**
     * Returns the bytes Go would see for the given Java text, that is the bytes of
     * {@link #fromText(String)}.
     *
     * @param text the text to convert
     * @return the bytes of the text
     */
    public static byte[] toUtf8(String text) {
        String goString = fromText(text);
        byte[] bytes = new byte[goString.length()];
        for (int i = 0; i < goString.length(); i++) {
            bytes[i] = (byte) goString.charAt(i);
        }
        return bytes;
    }

    /**
     * Returns the Java text of a byte string, decoding it as UTF-8.
     *
     * @param goString the byte string to convert
     * @return the text of the byte string
     */
    public static String toText(String goString) {
        byte[] bytes = new byte[goString.length()];
        for (int i = 0; i < goString.length(); i++) {
            bytes[i] = (byte) goString.charAt(i);
        }
        return new String(bytes, StandardCharsets.UTF_8);
    }

    /**
     * Decodes the rune starting at {@code i}, as {@code utf8.DecodeRuneInString} does: an invalid
     * encoding yields {@code utf8.RuneError} with a width of one byte. The result packs the rune
     * in the upper 32 bits and its width in the lower ones.
     */
    static long decodeRune(String goString, int i) {
        int c = goString.charAt(i);
        if (c < 0x80) {
            return pack(c, 1);
        }
        int need;
        int min;
        int cp;
        if (c >= 0xC2 && c <= 0xDF) {
            need = 1;
            min = 0x80;
            cp = c & 0x1F;
        } else if (c >= 0xE0 && c <= 0xEF) {
            need = 2;
            min = 0x800;
            cp = c & 0x0F;
        } else if (c >= 0xF0 && c <= 0xF4) {
            need = 3;
            min = 0x10000;
            cp = c & 0x07;
        } else {
            return pack(RUNE_ERROR, 1);
        }
        if (i + need > goString.length() - 1) {
            return pack(RUNE_ERROR, 1);
        }
        for (int k = 1; k <= need; k++) {
            int cc = goString.charAt(i + k);
            if (cc < 0x80 || cc > 0xBF) {
                return pack(RUNE_ERROR, 1);
            }
            cp = (cp << 6) | (cc & 0x3F);
        }
        if (cp < min || (cp >= 0xD800 && cp <= 0xDFFF) || cp > 0x10FFFF) {
            return pack(RUNE_ERROR, 1);
        }
        return pack(cp, need + 1);
    }

    private static long pack(int rune, int width) {
        return (((long) rune) << 32) | width;
    }

    static int rune(long decoded) {
        return (int) (decoded >> 32);
    }

    static int width(long decoded) {
        return (int) (decoded & 0xFFFFFFFFL);
    }

    /** Reports whether a rune is a space, as {@code unicode.IsSpace} does. */
    static boolean isSpace(int rune) {
        for (int i = 0; i < WHITE_SPACE.length; i += 2) {
            if (rune >= WHITE_SPACE[i] && rune <= WHITE_SPACE[i + 1]) {
                return true;
            }
        }
        return false;
    }

    private static boolean isAsciiSpace(int c) {
        return c == '\t' || c == '\n' || c == '\u000B' || c == '\f' || c == '\r' || c == ' ';
    }

    /**
     * Removes leading and trailing white space from a byte string, as {@code strings.TrimSpace}
     * does: ASCII space is handled byte by byte and anything else rune by rune, through
     * {@code unicode.IsSpace}.
     *
     * @param goString the byte string to trim
     * @return the trimmed byte string
     */
    public static String trimSpace(String goString) {
        int start = 0;
        while (start < goString.length()) {
            int c = goString.charAt(start);
            if (c >= 0x80) {
                return trimRight(trimLeft(goString.substring(start)));
            }
            if (!isAsciiSpace(c)) {
                break;
            }
            start++;
        }
        int stop = goString.length();
        while (stop > start) {
            int c = goString.charAt(stop - 1);
            if (c >= 0x80) {
                return trimRight(goString.substring(start, stop));
            }
            if (!isAsciiSpace(c)) {
                break;
            }
            stop--;
        }
        return goString.substring(start, stop);
    }

    /** Removes leading spaces, as {@code strings.TrimLeftFunc(s, unicode.IsSpace)} does. */
    private static String trimLeft(String goString) {
        int i = 0;
        while (i < goString.length()) {
            long decoded = decodeRune(goString, i);
            if (!isSpace(rune(decoded))) {
                break;
            }
            i += width(decoded);
        }
        return goString.substring(i);
    }

    /** Removes trailing spaces, as {@code strings.TrimRightFunc(s, unicode.IsSpace)} does. */
    private static String trimRight(String goString) {
        int stop = goString.length();
        while (stop > 0) {
            long decoded = decodeRuneBefore(goString, stop);
            if (!isSpace(rune(decoded))) {
                break;
            }
            stop -= width(decoded);
        }
        return goString.substring(0, stop);
    }

    /** Decodes the last rune of {@code goString[0:end]}, as {@code utf8.DecodeLastRuneInString}. */
    private static long decodeRuneBefore(String goString, int end) {
        int start = end - 1;
        if (goString.charAt(start) < 0x80) {
            return pack(goString.charAt(start), 1);
        }
        int limit = Math.max(end - 4, 0);
        while (start >= limit) {
            int c = goString.charAt(start);
            if (c < 0x80 || c >= 0xC0) {
                break;
            }
            start--;
        }
        if (start < limit) {
            return pack(RUNE_ERROR, 1);
        }
        long decoded = decodeRune(goString, start);
        if (start + width(decoded) != end) {
            return pack(RUNE_ERROR, 1);
        }
        return decoded;
    }

    /**
     * Maps a byte string rune by rune, as {@code strings.ToUpper} does with
     * {@code unicode.ToUpper}.
     *
     * @param goString the byte string to map
     * @return the mapped byte string
     */
    public static String toUpper(String goString) {
        return map(goString, true);
    }

    /**
     * Maps a byte string rune by rune, as {@code strings.ToLower} does with
     * {@code unicode.ToLower}.
     *
     * @param goString the byte string to map
     * @return the mapped byte string
     */
    public static String toLower(String goString) {
        return map(goString, false);
    }

    private static String map(String goString, boolean upper) {
        StringBuilder out = new StringBuilder(goString.length());
        int i = 0;
        while (i < goString.length()) {
            long decoded = decodeRune(goString, i);
            int rune = rune(decoded);
            i += width(decoded);
            int mapped = upper ? Character.toUpperCase(rune) : Character.toLowerCase(rune);
            appendRune(out, mapped);
        }
        return out.toString();
    }
}
