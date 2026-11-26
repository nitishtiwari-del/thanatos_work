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

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;


/**
 * The one time passcode calculation shared by the HOTP and TOTP packages, as
 * the Go library implements it in {@code hotp/hotp.go}.
 */
public final class Otp {

    /**
     * The alphabet the Steam mobile application uses instead of digits.
     */
    private static final char[] STEAM_CHARS = "23456789BCDFGHJKMNPQRTVWXY".toCharArray();

    private Otp() {
    }

    /**
     * Calculates a one time passcode value, without a digit count.
     *
     * @param secret the secret, as decoded base32
     * @param counter the counter, eight bytes big endian
     * @param algorithm the digest to use
     * @return the truncated passcode value, at most 31 bits
     */
    public static long calculate(byte[] secret, long counter, Algorithm algorithm) {
        String hmacName = macName(algorithm);
        try {
            javax.crypto.Mac mac = javax.crypto.Mac.getInstance(hmacName);
            mac.init(new javax.crypto.spec.SecretKeySpec(
                    secret.length == 0 ? new byte[blockSize(algorithm)] : secret, hmacName));
            mac.update(new byte[]{
                    (byte) (counter >>> 56),
                    (byte) (counter >>> 48),
                    (byte) (counter >>> 40),
                    (byte) (counter >>> 32),
                    (byte) (counter >>> 24),
                    (byte) (counter >>> 16),
                    (byte) (counter >>> 8),
                    (byte) counter});
            byte[] hsum = mac.doFinal();
            // "Dynamic truncation" in RFC 4226, section 5.3.
            int off = hsum[hsum.length - 1] & 0xf;
            return (long) (hsum[off] & 0x7f) << 24
                    | (hsum[off + 1] & 0xff) << 16
                    | (hsum[off + 2] & 0xff) << 8
                    | (hsum[off + 3] & 0xff);
        } catch (java.security.GeneralSecurityException e) {
            throw new IllegalStateException("unsupported digest: " + algorithm, e);
        }
    }

    /**
     * Returns the block size of a digest, which an empty HMAC key is padded to,
     * as Go's empty key is.
     */
    private static int blockSize(Algorithm algorithm) {
        return algorithm == Algorithm.SHA512 ? 128 : 64;
    }

    /**
     * Returns the name of the HMAC a digest gives, as the JCA names it.
     */
    private static String macName(Algorithm algorithm) {
        switch (algorithm) {
            case SHA1:
                return "HmacSHA1";
            case SHA256:
                return "HmacSHA256";
            case SHA512:
                return "HmacSHA512";
            default:
                return "HmacMD5";
        }
    }

    /**
     * Formats a passcode value the way the Go library does: the default encoder
     * reduces the value to the digit count and zero pads it, the Steam encoder
     * writes the value in its base 26 alphabet.
     *
     * @param value the passcode value
     * @param digits the digit count, never zero here
     * @param encoder the encoder to use
     * @return the passcode
     */
    public static String format(long value, Digits digits, Encoder encoder) {
        if (encoder == Encoder.STEAM) {
            StringBuilder sb = new StringBuilder();
            for (int i = 0; i < digits.length(); i++) {
                sb.append(STEAM_CHARS[(int) (value % 26)]);
                value /= 26;
            }
            return sb.toString();
        }
        return digits.format((int) (value % powerOfTen(digits.length())));
    }

    /**
     * Returns ten to the power of a digit count, as Go's
     * {@code Digits.Format} caller computes it; a count that does not fit the
     * power overflows exactly the way Go's integers do.
     */
    private static long powerOfTen(int digits) {
        long mod = 1;
        for (int i = 0; i < digits; i++) {
            mod *= 10;
        }
        return mod;
    }

    /**
     * Decodes and normalizes a secret the way the Go library does: surrounding
     * white space is removed, ASCII lower case letters become upper case, and
     * the unpadded base32 encoding reads the result.
     *
     * @param secret the secret as the caller passed it
     * @return the decoded secret
     * @throws IllegalArgumentException when the secret is not valid base32
     */
    public static byte[] decodeSecret(String secret) {
        String normalized = GoStr.toUpperAscii(GoStr.trimSpace(secret));
        // The Go library reads the secret with the padded encoding, after
        // filling the text out to a whole number of quanta with padding.
        int pad = (8 - normalized.length() % 8) % 8;
        StringBuilder sb = new StringBuilder(normalized.length() + pad);
        sb.append(normalized);
        for (int i = 0; i < pad; i++) {
            sb.append('=');
        }
        return Base32.decode(sb.toString());
    }

    /**
     * Compares two passcodes in constant time, as Go's
     * {@code subtle.ConstantTimeCompare} does.
     *
     * @param a one passcode
     * @param b the other passcode
     * @return whether the two passcodes are equal
     */
    public static boolean constantTimeEquals(String a, String b) {
        byte[] x = a.getBytes(java.nio.charset.StandardCharsets.UTF_8);
        byte[] y = b.getBytes(java.nio.charset.StandardCharsets.UTF_8);
        if (x.length != y.length) {
            return false;
        }
        int v = 0;
        for (int i = 0; i < x.length; i++) {
            v |= x[i] ^ y[i];
        }
        return v == 0;
    }
}
