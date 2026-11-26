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

package com.github.pquerna.otp.internal;

import java.nio.charset.StandardCharsets;

/**
 * RFC 4648 base32, as Go's {@code encoding/base32} standard encoding behaves,
 * including its error texts and their input byte offsets.
 */
public final class Base32 {

    private Base32() {
    }

    private static final byte[] ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
            .getBytes(StandardCharsets.UTF_8);

    /** Number of bytes emitted per number of data characters in a quantum. */
    private static final int[] EMITTED = {0, 0, 1, 0, 2, 3, 0, 4, 5};

    /**
     * Encodes bytes with the padded standard encoding.
     *
     * @param src bytes to encode
     * @return the encoded text
     */
    public static String encode(byte[] src) {
        int quanta = (src.length + 4) / 5;
        int chars = quanta * 8;
        byte[] out = new byte[chars];
        int di = 0;
        int si = 0;
        while (src.length - si >= 5) {
            encodeQuantum(src, si, 5, out, di);
            si += 5;
            di += 8;
        }
        int rem = src.length - si;
        if (rem > 0) {
            int n = encodeQuantum(src, si, rem, out, di);
            for (int i = n; i < 8; i++) {
                out[di + i] = '=';
            }
        }
        return new String(out, StandardCharsets.UTF_8);
    }

    /**
     * Encodes bytes without padding.
     *
     * @param src bytes to encode
     * @return the encoded text
     */
    public static String encodeNoPadding(byte[] src) {
        int rem = src.length % 5;
        int chars = src.length / 5 * 8 + (rem == 0 ? 0 : (rem * 8 + 4) / 5);
        byte[] out = new byte[chars];
        int di = 0;
        int si = 0;
        while (src.length - si >= 5) {
            encodeQuantum(src, si, 5, out, di);
            si += 5;
            di += 8;
        }
        if (rem > 0) {
            encodeQuantum(src, si, rem, out, di);
        }
        return new String(out, StandardCharsets.UTF_8);
    }

    /**
     * Encodes the given number of source bytes as the characters of one quantum
     * and returns the number of characters written.
     */
    private static int encodeQuantum(byte[] src, int si, int n, byte[] out, int di) {
        long v = 0;
        for (int i = 0; i < n; i++) {
            v |= (src[si + i] & 0xFFL) << (32 - 8 * i);
        }
        int chars = (n * 8 + 4) / 5;
        for (int i = 0; i < chars; i++) {
            out[di + i] = ALPHABET[(int) ((v >> (35 - 5 * i)) & 0x1F)];
        }
        return chars;
    }

    /**
     * Decodes text produced by the padded standard encoding.
     *
     * @param src text to decode
     * @return the decoded bytes
     * @throws IllegalArgumentException with Go's error text when the text is invalid
     */
    public static byte[] decode(String src) {
        return decodeInternal(src, true);
    }

    /**
     * Decodes text produced by the unpadded standard encoding.
     *
     * @param src text to decode
     * @return the decoded bytes
     * @throws IllegalArgumentException with Go's error text when the text is invalid
     */
    public static byte[] decodeNoPadding(String src) {
        return decodeInternal(src, false);
    }

    private static byte[] decodeInternal(String src, boolean padded) {
        // Go's encoding/base32 strips newlines before decoding; offsets refer
        // to the stripped input.
        byte[] in = stripNewlines(src.getBytes(StandardCharsets.UTF_8));
        java.io.ByteArrayOutputStream out = new java.io.ByteArrayOutputStream();
        int n = in.length;
        int si = 0;
        while (si < n) {
            int qstart = si;
            int[] dbuf = new int[8];
            int j = 0;
            boolean pad = false;
            while (j < 8) {
                if (si + j >= n) {
                    if (j == 0) {
                        return out.toByteArray();
                    }
                    if (padded) {
                        throw corrupt(qstart);
                    }
                    emit(out, dbuf, j);
                    return out.toByteArray();
                }
                byte c = in[si + j];
                if (padded && c == '=') {
                    pad = true;
                    break;
                }
                int v = decodeMap(c);
                if (v < 0) {
                    throw corrupt(si + j);
                }
                dbuf[j] = v;
                j++;
            }
            if (!pad) {
                emit(out, dbuf, 8);
                si = qstart + 8;
                continue;
            }
            int p = qstart + j;
            if (j == 0 || j == 1) {
                throw corrupt(p);
            }
            // No more than j characters may follow the padded quantum.
            if (n - (qstart + 8) > j) {
                throw corrupt(p);
            }
            // The quantum must be complete.
            if (n < qstart + 8) {
                throw corrupt(n);
            }
            for (int k = p + 1; k < qstart + 8; k++) {
                if (in[k] != '=') {
                    throw corrupt(k - 1);
                }
            }
            if (j == 3 || j == 6) {
                throw corrupt(p);
            }
            emit(out, dbuf, j);
            return out.toByteArray();
        }
        return out.toByteArray();
    }

    private static IllegalArgumentException corrupt(int offset) {
        return new IllegalArgumentException(
                "illegal base32 data at input byte " + offset);
    }

    private static void emit(java.io.ByteArrayOutputStream out, int[] dbuf, int dlen) {
        int n = EMITTED[dlen];
        long bits = 0;
        for (int k = 0; k < dlen; k++) {
            bits = (bits << 5) | dbuf[k];
        }
        bits = bits << (5 * (8 - dlen));
        for (int i = 0; i < n; i++) {
            out.write((int) ((bits >> (32 - 8 * i)) & 0xFF));
        }
    }

    private static int decodeMap(byte c) {
        if (c >= 'A' && c <= 'Z') {
            return c - 'A';
        }
        if (c >= '2' && c <= '7') {
            return c - '2' + 26;
        }
        return -1;
    }

    private static byte[] stripNewlines(byte[] in) {
        int n = 0;
        for (byte b : in) {
            if (b != '\r' && b != '\n') {
                n++;
            }
        }
        if (n == in.length) {
            return in;
        }
        byte[] out = new byte[n];
        int j = 0;
        for (byte b : in) {
            if (b != '\r' && b != '\n') {
                out[j++] = b;
            }
        }
        return out;
    }
}
