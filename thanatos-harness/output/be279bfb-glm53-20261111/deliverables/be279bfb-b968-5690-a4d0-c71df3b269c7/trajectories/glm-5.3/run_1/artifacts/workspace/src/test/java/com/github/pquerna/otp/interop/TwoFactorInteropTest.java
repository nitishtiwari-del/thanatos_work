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

package com.github.pquerna.otp.interop;

import com.eatthepath.otp.TimeBasedOneTimePasswordGenerator;
import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.totp.Totp;
import org.junit.jupiter.api.Test;

import javax.crypto.spec.SecretKeySpec;
import java.time.Duration;
import java.time.Instant;
import java.util.Locale;

import static org.junit.jupiter.api.Assertions.assertDoesNotThrow;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Checks the library's codes against {@code com.eatthepath:java-otp}, an
 * independent implementation of RFC 6238.
 */
class TwoFactorInteropTest {

    /**
     * The RFC 6238 test secret, "12345678901234567890" as base32.
     */
    private static final String RFC_SECRET = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ";

    @Test
    void twoFactor() throws Exception {
        // A key the library generates works with the other implementation.
        Key key = assertDoesNotThrow(() -> Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com").accountName("alice@example.com").secretSize(20)));
        assertEquals("Example.com", key.issuer());
        assertEquals("alice@example.com", key.accountName());
        byte[] secret = base32(key.secret());
        assertEquals(20, secret.length);
        checkAgreement(key, secret);

        // The RFC key agrees at every one of the RFC's own times.
        Key rfc = assertDoesNotThrow(() -> Key.fromUrl(
                "otpauth://totp/Example.com:alice@example.com?algorithm=SHA1&digits=8"
                        + "&issuer=Example.com&period=30&secret=" + RFC_SECRET));
        byte[] rfcSecret = base32(RFC_SECRET);
        checkAgreement(rfc, rfcSecret);

        // A code the other implementation writes validates with this library,
        // and a code this library writes validates with the other one.
        TimeBasedOneTimePasswordGenerator other = new TimeBasedOneTimePasswordGenerator(
                Duration.ofSeconds(30), 8, TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA1);
        for (long unix : new long[]{0L, 59L, 1111111109L, 2000000000L}) {
            Instant t = Instant.ofEpochSecond(unix);
            String mine = assertDoesNotThrow(() -> Totp.generateCodeCustom(RFC_SECRET, t,
                    new Totp.ValidateOpts().period(30).skew(0).digits(Digits.of(8))
                            .algorithm(Algorithm.SHA1)));
            String theirs = other.generateOneTimePasswordString(
                    new SecretKeySpec(rfcSecret, "HmacSHA1"), t, Locale.ROOT);
            assertEquals(theirs, mine, "time " + unix);
            assertTrue(assertDoesNotThrow(() -> Totp.validateCustom(theirs, RFC_SECRET, t,
                    new Totp.ValidateOpts().period(30).skew(0).digits(Digits.of(8))
                            .algorithm(Algorithm.SHA1))), "time " + unix);
        }

        // The label of a key the library generates carries the issuer and the
        // account name in the form the other implementation expects.
        String label = key.url().substring("otpauth://totp/".length());
        assertEquals("Example.com:alice@example.com", label.substring(0, label.indexOf('?')));
    }

    /**
     * Checks the codes of a key at a few times, using the other implementation
     * with the key's own period, length and digest.
     */
    private static void checkAgreement(Key key, byte[] secret) throws Exception {
        String algorithm;
        switch (key.algorithm()) {
            case SHA256:
                algorithm = TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA256;
                break;
            case SHA512:
                algorithm = TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA512;
                break;
            default:
                algorithm = TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA1;
                break;
        }
        TimeBasedOneTimePasswordGenerator other = new TimeBasedOneTimePasswordGenerator(
                Duration.ofSeconds(key.period()), (int) key.digits().value(), algorithm);
        SecretKeySpec keySpec = new SecretKeySpec(secret, algorithm);
        for (int i = 0; i < 5; i++) {
            Instant t = Instant.now().plusSeconds(i * key.period());
            String mine = assertDoesNotThrow(() -> Totp.generateCodeCustom(key.secret(), t,
                    new Totp.ValidateOpts().period(key.period()).skew(0)
                            .digits(key.digits()).algorithm(key.algorithm())));
            String theirs = other.generateOneTimePasswordString(keySpec, t, Locale.ROOT);
            assertEquals(theirs, mine, "offset " + i);
        }
    }

    /**
     * Decodes base32 without padding, the way the library reads a secret.
     */
    private static byte[] base32(String text) {
        String alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
        StringBuilder sb = new StringBuilder(text);
        while (sb.length() % 8 != 0) {
            sb.append('=');
        }
        StringBuilder bits = new StringBuilder();
        for (int i = 0; i < sb.length(); i++) {
            char c = sb.charAt(i);
            int value = c == '=' ? 0 : alphabet.indexOf(Character.toUpperCase(c));
            assertTrue(value >= 0, "bad base32 " + text);
            for (int b = 4; b >= 0; b--) {
                bits.append((char) ('0' + ((value >> b) & 1)));
            }
        }
        byte[] out = new byte[bits.length() / 8];
        for (int i = 0; i < out.length; i++) {
            out[i] = (byte) Integer.parseInt(bits.substring(i * 8, i * 8 + 8), 2);
        }
        return out;
    }
}
