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

/**
 * Base32 as Go's {@code encoding/base32} implements it, in the standard encoding of RFC 4648
 * both with its padding, like {@code base32.StdEncoding}, and without it, like
 * {@code base32.StdEncoding.WithPadding(base32.NoPadding)}.
 */
public final class Base32 {

    private static final String ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";

    private static final char PAD = '=';

    /** The value of every byte of the alphabet, or -1 for a byte that is not in it. */
    private static final int[] DECODE_MAP = new int[256];

    /**
     * The number of bytes a quantum of a given number of base32 characters decodes to. Go writes
     * nothing at all for the lengths that do not carry a whole byte more than the length below
     * them, that is for one, three and six characters.
     */
    private static final int[] DECODED_BYTES = {0, 0, 1, 0, 2, 3, 0, 4, 5};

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
     * Encodes bytes in the standard base32 encoding, padded to a multiple of eight characters.
     *
     * @param src the bytes to encode
     * @return the encoding
     */
    public static String encode(byte[] src) {
        return encode(src, true);
    }

    /**
     * Encodes bytes in the standard base32 encoding, without any padding.
     *
     * @param src the bytes to encode
     * @return the encoding
     */
    public static String encodeNoPadding(byte[] src) {
        return encode(src, false);
    }

    /**
     * Decodes a padded standard base32 encoding.
     *
     * @param text the encoding to decode
     * @return the decoded bytes
     * @throws IllegalArgumentException where Go returns an error, with Go's message
     */
    public static byte[] decode(String text) {
        return decodeGoString(GoString.fromText(text), true);
    }

    /**
     * Decodes an unpadded standard base32 encoding.
     *
     * @param text the encoding to decode
     * @return the decoded bytes
     * @throws IllegalArgumentException where Go returns an error, with Go's message
     */
    public static byte[] decodeNoPadding(String text) {
        return decodeGoString(GoString.fromText(text), false);
    }

    /**
     * Decodes a base32 encoding held as a byte string, which is what Go decodes: the offset of an
     * error counts bytes.
     *
     * @param goString the encoding to decode, as a byte string
     * @param padded whether the encoding is padded
     * @return the decoded bytes
     * @throws IllegalArgumentException where Go returns an error, with Go's message
     */
    public static byte[] decodeGoString(String goString, boolean padded) {
        byte[] src = new byte[goString.length()];
        for (int i = 0; i < goString.length(); i++) {
            src[i] = (byte) goString.charAt(i);
        }
        return decodeBytes(src, padded);
    }

    private static String encode(byte[] src, boolean padded) {
        StringBuilder out = new StringBuilder((src.length + 4) / 5 * 8);
        int pos = 0;
        while (pos < src.length) {
            int remaining = Math.min(5, src.length - pos);
            long group = 0;
            for (int i = 0; i < 5; i++) {
                group <<= 8;
                if (i < remaining) {
                    group |= src[pos + i] & 0xFF;
                }
            }
            int characters = (remaining * 8 + 4) / 5;
            for (int i = 0; i < 8; i++) {
                if (i < characters) {
                    out.append(ALPHABET.charAt((int) ((group >> (35 - 5 * i)) & 0x1F)));
                } else if (padded) {
                    out.append(PAD);
                }
            }
            pos += remaining;
        }
        return out.toString();
    }

    /** Decodes bytes, as {@code Encoding.decode} does after newlines have been stripped. */
    private static byte[] decodeBytes(byte[] input, boolean padded) {
        byte[] src = stripNewlines(input);
        byte[] dst = new byte[src.length / 8 * 5 + 5];
        int srci = 0;
        int dsti = 0;
        int olen = src.length;
        boolean end = false;

        while (srci < src.length && !end) {
            // Decode quantum using the base32 alphabet
            int[] dbuf = new int[8];
            int dlen = 8;

            for (int j = 0; j < 8; ) {
                int remaining = src.length - srci;
                if (remaining == 0) {
                    if (padded) {
                        // We have reached the end and are missing padding
                        throw corrupt(olen - remaining - j);
                    }
                    // We have reached the end and are not expecting any padding
                    dlen = j;
                    end = true;
                    break;
                }
                int in = src[srci] & 0xFF;
                srci++;
                remaining = src.length - srci;
                if (padded && in == PAD && j >= 2 && remaining < 8) {
                    // We've reached the end and there's padding
                    if (remaining + j < 8 - 1) {
                        // not enough padding
                        throw corrupt(olen);
                    }
                    for (int k = 0; k < 8 - 1 - j; k++) {
                        if (remaining > k && src[srci + k] != PAD) {
                            // incorrect padding
                            throw corrupt(olen - remaining + k - 1);
                        }
                    }
                    dlen = j;
                    end = true;
                    // 7, 5 and 2 are not valid padding lengths, and so 1, 3 and 6 are not valid
                    // dlen values. See RFC 4648 Section 6 "Base 32 Encoding" listing the five
                    // valid padding lengths, and Section 9 "Illustrations and Examples" for an
                    // illustration for how the 1st, 3rd and 6th base32 src bytes do not yield
                    // enough information to decode a dst byte.
                    if (dlen == 1 || dlen == 3 || dlen == 6) {
                        throw corrupt(olen - (src.length - srci) - 1);
                    }
                    break;
                }
                dbuf[j] = DECODE_MAP[in];
                if (dbuf[j] < 0) {
                    throw corrupt(olen - (src.length - srci) - 1);
                }
                j++;
            }

            // Pack 8x 5-bit source blocks into 5 byte destination quantum
            long group = 0;
            for (int i = 0; i < 8; i++) {
                group = (group << 5) | (i < dlen ? dbuf[i] : 0);
            }
            int bytes = DECODED_BYTES[dlen];
            for (int i = 0; i < bytes; i++) {
                dst[dsti + i] = (byte) ((group >> (32 - 8 * i)) & 0xFF);
            }
            dsti += bytes;
        }

        byte[] out = new byte[dsti];
        System.arraycopy(dst, 0, out, 0, dsti);
        return out;
    }

    /** Removes the carriage returns and newlines of the input, as {@code stripNewlines} does. */
    private static byte[] stripNewlines(byte[] src) {
        byte[] out = new byte[src.length];
        int n = 0;
        for (byte b : src) {
            if (b == '\r' || b == '\n') {
                continue;
            }
            out[n] = b;
            n++;
        }
        byte[] stripped = new byte[n];
        System.arraycopy(out, 0, stripped, 0, n);
        return stripped;
    }

    private static IllegalArgumentException corrupt(int offset) {
        return new IllegalArgumentException("illegal base32 data at input byte " + offset);
    }
}
