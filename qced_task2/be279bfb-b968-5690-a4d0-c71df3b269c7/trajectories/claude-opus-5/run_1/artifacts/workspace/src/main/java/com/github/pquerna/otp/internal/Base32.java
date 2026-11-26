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
 * Base32 as Go's {@code encoding/base32} package implements it, with the standard RFC 4648
 * alphabet, both with and without the {@code =} padding of {@code base32.StdEncoding}.
 */
public final class Base32 {

    private static final String ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";

    private static final char PAD = '=';

    /** Maps a byte of input to its 5 bit value, or to -1 when it is not part of the alphabet. */
    private static final int[] DECODE_MAP = new int[256];

    static {
        for (int i = 0; i < DECODE_MAP.length; i++) {
            DECODE_MAP[i] = -1;
        }
        for (int i = 0; i < ALPHABET.length(); i++) {
            DECODE_MAP[ALPHABET.charAt(i)] = i;
        }
    }

    private Base32() {
    }

    /**
     * Encodes bytes as padded base32, as Go's {@code base32.StdEncoding.EncodeToString} does.
     *
     * @param src the bytes to encode
     * @return the base32 text, padded with {@code =} to a multiple of eight characters
     */
    public static String encode(byte[] src) {
        return encode(src, true);
    }

    /**
     * Encodes bytes as base32 without padding, as Go's
     * {@code base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString} does.
     *
     * @param src the bytes to encode
     * @return the base32 text without any {@code =} padding
     */
    public static String encodeNoPadding(byte[] src) {
        return encode(src, false);
    }

    /**
     * Decodes padded base32, as Go's {@code base32.StdEncoding.DecodeString} does.
     *
     * <p>Carriage returns and line feeds are ignored. Every other deviation from the encoding is an
     * error, reported at the same input byte Go reports.
     *
     * @param s the base32 text
     * @return the decoded bytes
     * @throws IllegalArgumentException where Go returns {@code base32.CorruptInputError}
     */
    public static byte[] decode(String s) {
        return decode(s, true);
    }

    /**
     * Decodes base32 without padding, as Go's
     * {@code base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString} does.
     *
     * @param s the base32 text
     * @return the decoded bytes
     * @throws IllegalArgumentException where Go returns {@code base32.CorruptInputError}
     */
    public static byte[] decodeNoPadding(String s) {
        return decode(s, false);
    }

    private static String encode(byte[] src, boolean padded) {
        StringBuilder out = new StringBuilder((src.length + 4) / 5 * 8);
        for (int off = 0; off < src.length; off += 5) {
            int group = Math.min(5, src.length - off);
            long bits = 0;
            for (int i = 0; i < 5; i++) {
                bits <<= 8;
                if (i < group) {
                    bits |= src[off + i] & 0xFF;
                }
            }
            int chars = (group * 8 + 4) / 5;
            for (int i = 0; i < 8; i++) {
                if (i < chars) {
                    out.append(ALPHABET.charAt((int) ((bits >>> (35 - 5 * i)) & 0x1F)));
                } else if (padded) {
                    out.append(PAD);
                }
            }
        }
        return out.toString();
    }

    private static byte[] decode(String s, boolean padded) {
        byte[] src = stripNewlines(GoStrings.bytes(s));
        int olen = src.length;
        byte[] dst = new byte[olen / 8 * 5 + 5];
        int n = 0;
        int pos = 0;
        boolean end = false;
        while (pos < src.length && !end) {
            int[] quantum = new int[8];
            int dlen = 8;
            int j = 0;
            while (j < 8) {
                if (pos == src.length) {
                    if (padded) {
                        throw corrupt(olen - j);
                    }
                    dlen = j;
                    end = true;
                    break;
                }
                int in = src[pos++] & 0xFF;
                int remaining = src.length - pos;
                if (padded && in == PAD && j >= 2 && remaining < 8) {
                    if (remaining + j < 7) {
                        throw corrupt(olen);
                    }
                    for (int k = 0; k < 7 - j; k++) {
                        if (remaining > k && src[pos + k] != PAD) {
                            throw corrupt(olen - remaining + k - 1);
                        }
                    }
                    dlen = j;
                    end = true;
                    if (dlen == 1 || dlen == 3 || dlen == 6) {
                        throw corrupt(olen - remaining - 1);
                    }
                    break;
                }
                int value = DECODE_MAP[in];
                if (value < 0) {
                    throw corrupt(olen - remaining - 1);
                }
                quantum[j] = value;
                j++;
            }
            n += unpack(quantum, dlen, dst, n);
        }
        byte[] out = new byte[n];
        System.arraycopy(dst, 0, out, 0, n);
        return out;
    }

    /**
     * Writes the bytes held by a quantum of {@code dlen} base32 characters and returns how many
     * were written. Lengths of one, three and six characters hold no whole byte and write nothing,
     * as Go's decoder leaves them out.
     */
    private static int unpack(int[] quantum, int dlen, byte[] dst, int off) {
        switch (dlen) {
            case 8:
                dst[off + 4] = (byte) (quantum[6] << 5 | quantum[7]);
                dst[off + 3] = (byte) (quantum[4] << 7 | quantum[5] << 2 | quantum[6] >> 3);
                dst[off + 2] = (byte) (quantum[3] << 4 | quantum[4] >> 1);
                dst[off + 1] = (byte) (quantum[1] << 6 | quantum[2] << 1 | quantum[3] >> 4);
                dst[off] = (byte) (quantum[0] << 3 | quantum[1] >> 2);
                return 5;
            case 7:
                dst[off + 3] = (byte) (quantum[4] << 7 | quantum[5] << 2 | quantum[6] >> 3);
                dst[off + 2] = (byte) (quantum[3] << 4 | quantum[4] >> 1);
                dst[off + 1] = (byte) (quantum[1] << 6 | quantum[2] << 1 | quantum[3] >> 4);
                dst[off] = (byte) (quantum[0] << 3 | quantum[1] >> 2);
                return 4;
            case 5:
                dst[off + 2] = (byte) (quantum[3] << 4 | quantum[4] >> 1);
                dst[off + 1] = (byte) (quantum[1] << 6 | quantum[2] << 1 | quantum[3] >> 4);
                dst[off] = (byte) (quantum[0] << 3 | quantum[1] >> 2);
                return 3;
            case 4:
                dst[off + 1] = (byte) (quantum[1] << 6 | quantum[2] << 1 | quantum[3] >> 4);
                dst[off] = (byte) (quantum[0] << 3 | quantum[1] >> 2);
                return 2;
            case 2:
                dst[off] = (byte) (quantum[0] << 3 | quantum[1] >> 2);
                return 1;
            default:
                return 0;
        }
    }

    private static byte[] stripNewlines(byte[] src) {
        int n = 0;
        byte[] out = new byte[src.length];
        for (byte b : src) {
            if (b != '\r' && b != '\n') {
                out[n++] = b;
            }
        }
        if (n == src.length) {
            return out;
        }
        byte[] stripped = new byte[n];
        System.arraycopy(out, 0, stripped, 0, n);
        return stripped;
    }

    private static IllegalArgumentException corrupt(int offset) {
        return new IllegalArgumentException("illegal base32 data at input byte " + offset);
    }
}
