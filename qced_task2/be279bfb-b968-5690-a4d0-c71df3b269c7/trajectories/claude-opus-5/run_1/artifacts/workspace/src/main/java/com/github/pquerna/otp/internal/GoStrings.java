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

import java.nio.ByteBuffer;
import java.nio.charset.CharacterCodingException;
import java.nio.charset.CharsetDecoder;
import java.nio.charset.CodingErrorAction;
import java.nio.charset.StandardCharsets;

/**
 * String operations with the semantics of the Go standard library.
 *
 * <p>A Go string is a sequence of bytes, usually holding UTF-8 text. Byte sequences are carried
 * here either as {@code byte[]} or as a <em>byte string</em>: a {@link String} whose characters are
 * all in the range 0..255 and each stand for one byte. Byte strings let the index and substring
 * operations of Go's {@code strings} package be written directly.
 */
public final class GoStrings {

    private GoStrings() {
    }

    /**
     * Returns the UTF-8 bytes of a string, as Go's {@code []byte(s)} conversion does.
     *
     * <p>A character that is not part of a valid surrogate pair cannot be encoded as UTF-8 and is
     * replaced by U+FFFD, the replacement character Go uses for the same purpose.
     *
     * @param s the string to encode
     * @return the UTF-8 bytes of the string
     */
    public static byte[] bytes(String s) {
        return replaceLoneSurrogates(s).getBytes(StandardCharsets.UTF_8);
    }

    /**
     * Returns the number of bytes in the UTF-8 encoding of a string, as Go's {@code len(s)} does.
     *
     * @param s the string to measure
     * @return the number of bytes
     */
    public static int byteLength(String s) {
        return bytes(s).length;
    }

    /** Decodes UTF-8 bytes into a string, replacing bytes that are not valid UTF-8 by U+FFFD. */
    private static String fromBytes(byte[] b) {
        CharsetDecoder decoder = StandardCharsets.UTF_8.newDecoder()
                .onMalformedInput(CodingErrorAction.REPLACE)
                .onUnmappableCharacter(CodingErrorAction.REPLACE);
        try {
            return decoder.decode(ByteBuffer.wrap(b)).toString();
        } catch (CharacterCodingException e) {
            throw new IllegalStateException("UTF-8 decoding with replacement cannot fail", e);
        }
    }

    /** Returns the byte string holding the given bytes, one character per byte. */
    private static String byteString(byte[] b) {
        return new String(b, StandardCharsets.ISO_8859_1);
    }

    /** Returns the bytes of a byte string. */
    private static byte[] toBytes(String byteString) {
        return byteString.getBytes(StandardCharsets.ISO_8859_1);
    }

    /**
     * Returns the byte string holding the UTF-8 bytes of a string.
     *
     * @param s the string to encode
     * @return the byte string of its UTF-8 bytes
     */
    public static String toByteString(String s) {
        return byteString(bytes(s));
    }

    /**
     * Decodes a byte string as UTF-8, replacing bytes that are not valid UTF-8 by U+FFFD.
     *
     * @param byteString the bytes to decode, one character per byte
     * @return the decoded string
     */
    public static String fromByteString(String byteString) {
        return fromBytes(toBytes(byteString));
    }

    /**
     * Removes leading and trailing white space, as Go's {@code strings.TrimSpace} does.
     *
     * <p>The characters removed are the ones Go's {@code unicode.IsSpace} reports: the ASCII space
     * characters, U+0085, U+00A0 and the code points with the Unicode White_Space property.
     *
     * @param s the string to trim
     * @return the string without leading and trailing white space
     */
    public static String trimSpace(String s) {
        int start = 0;
        int end = s.length();
        while (start < end) {
            int cp = s.codePointAt(start);
            if (!isSpace(cp)) {
                break;
            }
            start += Character.charCount(cp);
        }
        while (end > start) {
            int cp = s.codePointBefore(end);
            if (!isSpace(cp)) {
                break;
            }
            end -= Character.charCount(cp);
        }
        return s.substring(start, end);
    }

    /** Reports whether a code point is white space, as Go's {@code unicode.IsSpace} does. */
    private static boolean isSpace(int cp) {
        switch (cp) {
            case '\t':
            case '\n':
            case 0x0B:
            case '\f':
            case '\r':
            case ' ':
            case 0x85:
            case 0xA0:
            case 0x1680:
            case 0x2028:
            case 0x2029:
            case 0x202F:
            case 0x205F:
            case 0x3000:
                return true;
            default:
                return cp >= 0x2000 && cp <= 0x200A;
        }
    }

    /**
     * Maps every code point to upper case, as Go's {@code strings.ToUpper} does.
     *
     * <p>Go applies the simple, one to one case mapping of Unicode, so a character never turns into
     * several characters the way {@link String#toUpperCase()} can map one to many.
     *
     * @param s the string to map
     * @return the string in upper case
     */
    public static String toUpper(String s) {
        StringBuilder out = new StringBuilder(s.length());
        int i = 0;
        while (i < s.length()) {
            int cp = s.codePointAt(i);
            out.appendCodePoint(Character.toUpperCase(cp));
            i += Character.charCount(cp);
        }
        return out.toString();
    }

    /**
     * Maps every code point to lower case, as Go's {@code strings.ToLower} does, with the simple,
     * one to one case mapping of Unicode.
     *
     * @param s the string to map
     * @return the string in lower case
     */
    public static String toLower(String s) {
        StringBuilder out = new StringBuilder(s.length());
        int i = 0;
        while (i < s.length()) {
            int cp = s.codePointAt(i);
            out.appendCodePoint(Character.toLowerCase(cp));
            i += Character.charCount(cp);
        }
        return out.toString();
    }

    private static String replaceLoneSurrogates(String s) {
        StringBuilder out = null;
        int i = 0;
        while (i < s.length()) {
            char c = s.charAt(i);
            boolean pair = Character.isHighSurrogate(c)
                    && i + 1 < s.length()
                    && Character.isLowSurrogate(s.charAt(i + 1));
            boolean lone = !pair && (Character.isHighSurrogate(c) || Character.isLowSurrogate(c));
            if (lone && out == null) {
                out = new StringBuilder(s.length()).append(s, 0, i);
            }
            if (out != null) {
                if (lone) {
                    out.append('\uFFFD');
                } else {
                    out.append(c);
                    if (pair) {
                        out.append(s.charAt(i + 1));
                    }
                }
            }
            i += pair ? 2 : 1;
        }
        return out == null ? s : out.toString();
    }
}
