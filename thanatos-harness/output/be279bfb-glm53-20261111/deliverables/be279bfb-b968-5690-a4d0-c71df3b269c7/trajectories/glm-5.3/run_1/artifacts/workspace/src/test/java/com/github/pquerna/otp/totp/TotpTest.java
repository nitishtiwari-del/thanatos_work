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

package com.github.pquerna.otp.totp;

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import org.junit.jupiter.api.Test;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.time.Instant;

import static org.junit.jupiter.api.Assertions.assertDoesNotThrow;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Tests for {@link Totp}, RFC 6238 one time passcodes.
 */
class TotpTest {

    /**
     * The RFC 6238 test secret, "12345678901234567890" as base32.
     */
    private static final String RFC_SECRET = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ";

    /**
     * The longer secrets RFC 6238 uses with SHA-256 and SHA-512.
     */
    private static final String RFC_SECRET_32 = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZA";
    private static final String RFC_SECRET_64 = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQGEZDGNA";

    /**
     * The RFC 6238 Appendix B test values: a time, and the eight digit code of
     * HMAC-SHA-1, HMAC-SHA-256 and HMAC-SHA-512 for it.
     */
    private static final long[] RFC_TIMES = {
            59L, 1111111109L, 1111111111L, 1234567890L, 2000000000L, 20000000000L};
    private static final String[] RFC_SHA1 = {
            "94287082", "07081804", "14050471", "89005924", "69279037", "65353130"};
    private static final String[] RFC_SHA256 = {
            "46119246", "68084774", "67062674", "91819424", "90698825", "77737706"};
    private static final String[] RFC_SHA512 = {
            "90693936", "25091201", "99943326", "93441116", "38618901", "47863826"};

    @Test
    void validateRFCMatrix() {
        for (int i = 0; i < RFC_TIMES.length; i++) {
            final long time = RFC_TIMES[i];
            final String[] codes = {RFC_SHA1[i], RFC_SHA256[i], RFC_SHA512[i]};
            final Algorithm[] algorithms = {Algorithm.SHA1, Algorithm.SHA256, Algorithm.SHA512};
            final String[] secrets = {RFC_SECRET, RFC_SECRET_32, RFC_SECRET_64};
            for (int d = 0; d < algorithms.length; d++) {
                final Algorithm algorithm = algorithms[d];
                final String code = codes[d];
                final String secret = secrets[d];
                assertTrue(assertDoesNotThrow(() -> Totp.validateCustom(code, secret,
                        Instant.ofEpochSecond(time), new Totp.ValidateOpts()
                                .period(30).skew(0).digits(Digits.of(8)).algorithm(algorithm))),
                        "time " + time + " " + algorithm);
                // One period later the code is no longer valid without skew.
                assertFalse(assertDoesNotThrow(() -> Totp.validateCustom(code, secret,
                        Instant.ofEpochSecond(time + 30), new Totp.ValidateOpts()
                                .period(30).skew(0).digits(Digits.of(8)).algorithm(algorithm))),
                        "time " + (time + 30) + " " + algorithm);
            }
        }
        // A code of the wrong length is refused.
        OtpException e = assertThrows(OtpException.class, () -> Totp.validateCustom("9428708",
                RFC_SECRET, Instant.ofEpochSecond(59), new Totp.ValidateOpts()
                        .period(30).skew(0).digits(Digits.of(8)).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, e);
        OtpException bad = assertThrows(OtpException.class, () -> Totp.validateCustom("94287082",
                "!!!!", Instant.ofEpochSecond(59), new Totp.ValidateOpts()
                        .period(30).skew(0).digits(Digits.of(8)).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, bad);
    }

    @Test
    void generateRFCTCs() {
        for (int i = 0; i < RFC_TIMES.length; i++) {
            final long time = RFC_TIMES[i];
            final int index = i;
            String code = assertDoesNotThrow(() -> Totp.generateCodeCustom(RFC_SECRET,
                    Instant.ofEpochSecond(time), new Totp.ValidateOpts()
                            .period(30).skew(0).digits(Digits.of(8)).algorithm(Algorithm.SHA1)));
            assertEquals(RFC_SHA1[index], code, "time " + time);
        }
        // The default code generator uses six digits and a thirty second
        // period, so the eight digit RFC value is truncated.
        assertEquals("081804", assertDoesNotThrow(() -> Totp.generateCodeCustom(RFC_SECRET,
                Instant.ofEpochSecond(1111111109), new Totp.ValidateOpts()
                        .period(30).digits(Digits.SIX).algorithm(Algorithm.SHA1))));
        assertEquals("07081804", assertDoesNotThrow(() -> Totp.generateCodeCustom(RFC_SECRET,
                Instant.ofEpochSecond(1111111109), new Totp.ValidateOpts()
                        .period(30).digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        // A period of zero means thirty seconds.
        assertEquals("07081804", assertDoesNotThrow(() -> Totp.generateCodeCustom(RFC_SECRET,
                Instant.ofEpochSecond(1111111109), new Totp.ValidateOpts()
                        .period(0).digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        // A period of one counts seconds.
        assertEquals("14510233", assertDoesNotThrow(() -> Totp.generateCodeCustom(RFC_SECRET,
                Instant.ofEpochSecond(1111111109), new Totp.ValidateOpts()
                        .period(1).digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
    }

    @Test
    void validateSkew() {
        // The code of counter zero is valid in the period that starts at the
        // epoch, and with a skew also in the periods either side of it.
        String first = "84755224";
        assertTrue(assertDoesNotThrow(() -> Totp.validateCustom(first, RFC_SECRET,
                Instant.ofEpochSecond(0), new Totp.ValidateOpts().period(30).skew(0)
                        .digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        for (int i = 0; i <= 2; i++) {
            final int skew = i;
            assertEquals(skew >= 1, assertDoesNotThrow(() -> Totp.validateCustom(first,
                    RFC_SECRET, Instant.ofEpochSecond(30), new Totp.ValidateOpts()
                            .period(30).skew(skew).digits(Digits.of(8)).algorithm(Algorithm.SHA1))),
                    "skew " + skew + " before");
            assertEquals(skew >= 2, assertDoesNotThrow(() -> Totp.validateCustom(first,
                    RFC_SECRET, Instant.ofEpochSecond(60), new Totp.ValidateOpts()
                            .period(30).skew(skew).digits(Digits.of(8)).algorithm(Algorithm.SHA1))),
                    "skew " + skew + " after");
        }
        // Three periods away needs a skew of three, and two is not enough.
        assertTrue(assertDoesNotThrow(() -> Totp.validateCustom(first, RFC_SECRET,
                Instant.ofEpochSecond(90), new Totp.ValidateOpts().period(30).skew(3)
                        .digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        assertFalse(assertDoesNotThrow(() -> Totp.validateCustom(first, RFC_SECRET,
                Instant.ofEpochSecond(90), new Totp.ValidateOpts().period(30).skew(2)
                        .digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        assertFalse(assertDoesNotThrow(() -> Totp.validateCustom(first, RFC_SECRET,
                Instant.ofEpochSecond(120), new Totp.ValidateOpts().period(30).skew(3)
                        .digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        // The RFC code of the first period validates with the skew the default
        // validation allows.
        assertTrue(assertDoesNotThrow(() -> Totp.validateCustom(RFC_SHA1[0], RFC_SECRET,
                Instant.ofEpochSecond(30), new Totp.ValidateOpts().period(30).skew(1)
                        .digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        // The validate shortcut allows one period of skew either way.
        String now = assertDoesNotThrow(() -> Totp.generateCode(RFC_SECRET, Instant.now()));
        assertTrue(Totp.validate(now, RFC_SECRET));
        assertTrue(Totp.validate(assertDoesNotThrow(() -> Totp.generateCode(RFC_SECRET,
                Instant.now().plusSeconds(30))), RFC_SECRET));
        assertFalse(Totp.validate(assertDoesNotThrow(() -> Totp.generateCode(RFC_SECRET,
                Instant.now().plusSeconds(60))), RFC_SECRET));
        // A wrong code is wrong.
        assertFalse(Totp.validate("123456", RFC_SECRET));
    }

    @Test
    void generate() throws IOException {
        // An issuer and an account name are required, in that order.
        OtpException noIssuer = assertThrows(OtpException.class, () -> Totp.generate(
                new Totp.GenerateOpts().accountName("alice@example.com")));
        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER, noIssuer);
        OtpException noAccount = assertThrows(OtpException.class, () -> Totp.generate(
                new Totp.GenerateOpts().issuer("Example.com")));
        assertSame(OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME, noAccount);

        byte[] secret = "12345678901234567890".getBytes(StandardCharsets.US_ASCII);
        Key key = assertDoesNotThrow(() -> Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com").accountName("alice@example.com").secret(secret)));
        assertEquals("otpauth://totp/Example.com:alice@example.com?algorithm=SHA1&digits=6"
                + "&issuer=Example.com&period=30&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ",
                key.url());
        assertEquals("totp", key.type());
        assertEquals(30L, key.period());
        assertEquals(Digits.SIX, key.digits());
        assertEquals(Algorithm.SHA1, key.algorithm());
        // The period and the other options are in the URL.
        Key custom = assertDoesNotThrow(() -> Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com").accountName("alice@example.com").secret(secret)
                .period(60).digits(Digits.of(8)).algorithm(Algorithm.SHA256)));
        assertEquals("otpauth://totp/Example.com:alice@example.com?algorithm=SHA256&digits=8"
                + "&issuer=Example.com&period=60&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ",
                custom.url());
        assertEquals(60L, custom.period());
        // A period of zero becomes thirty.
        Key zeroPeriod = assertDoesNotThrow(() -> Totp.generate(new Totp.GenerateOpts()
                .issuer("E").accountName("a").secret(secret).period(0)));
        assertEquals(30L, zeroPeriod.period());
        assertTrue(zeroPeriod.url().contains("period=30"));
        // The whole unsigned period range is written as such.
        Key huge = assertDoesNotThrow(() -> Totp.generate(new Totp.GenerateOpts()
                .issuer("E").accountName("a").secret(secret).period(-1L)));
        assertEquals("18446744073709551615", Long.toUnsignedString(huge.period()));
        assertTrue(huge.url().contains("period=18446744073709551615"));
        // The URL escapes values that need it.
        Key escaped = assertDoesNotThrow(() -> Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com").accountName("alice@example.com?").secret(secret)));
        assertEquals("otpauth://totp/Example.com:alice@example.com%3F"
                + "?algorithm=SHA1&digits=6&issuer=Example.com&period=30"
                + "&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", escaped.url());
        // The reader decides the secret, and its errors are reported.
        OtpException partial = assertThrows(OtpException.class, () -> Totp.generate(
                new Totp.GenerateOpts().issuer("E").accountName("a").secretSize(20)
                        .rand(reader(new byte[3], 0, null))));
        assertEquals("unexpected EOF", partial.getMessage());
        OtpException empty = assertThrows(OtpException.class, () -> Totp.generate(
                new Totp.GenerateOpts().issuer("E").accountName("a").secretSize(20)
                        .rand(reader(new byte[0], 0, null))));
        assertEquals("EOF", empty.getMessage());
        OtpException failed = assertThrows(OtpException.class, () -> Totp.generate(
                new Totp.GenerateOpts().issuer("E").accountName("a").secretSize(20)
                        .rand(reader(new byte[0], 0, "boom"))));
        assertEquals("boom", failed.getMessage());
        Key fromReader = assertDoesNotThrow(() -> Totp.generate(new Totp.GenerateOpts()
                .issuer("E").accountName("a").secretSize(4).rand(reader(new byte[]{1, 2, 3, 4}, 3, null))));
        assertEquals("AEBAGBA", fromReader.secret());
    }

    @Test
    void googleLowerCaseSecret() {
        // Google Authenticator prints the secret in lower case, and the RFC
        // secret in lower case still validates its codes.
        String lower = RFC_SECRET.toLowerCase();
        assertEquals("94287082", assertDoesNotThrow(() -> Totp.generateCodeCustom(lower,
                Instant.ofEpochSecond(59), new Totp.ValidateOpts()
                        .period(30).digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        assertTrue(assertDoesNotThrow(() -> Totp.validateCustom(RFC_SHA1[0], lower,
                Instant.ofEpochSecond(59), new Totp.ValidateOpts().period(30).skew(0)
                        .digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        // Surrounding white space is trimmed too.
        assertTrue(assertDoesNotThrow(() -> Totp.validateCustom(RFC_SHA1[0], " " + lower + "\t",
                Instant.ofEpochSecond(59), new Totp.ValidateOpts().period(30).skew(0)
                        .digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        // Padding that starts a whole new quantum is still refused.
        OtpException e = assertThrows(OtpException.class, () -> Totp.generateCodeCustom(
                RFC_SECRET + "==", Instant.ofEpochSecond(59), new Totp.ValidateOpts()
                        .period(30).digits(Digits.of(8)).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, e);
        // Padding that completes the quantum a secret ends in decodes to the
        // same bytes as no padding at all.
        for (String padded : new String[]{"AA", "AA=", "AA======"}) {
            assertEquals("30812658", assertDoesNotThrow(() -> Totp.generateCodeCustom(padded,
                    Instant.ofEpochSecond(59), new Totp.ValidateOpts()
                            .period(30).digits(Digits.of(8)).algorithm(Algorithm.SHA1))),
                    "secret " + padded);
        }
        assertEquals("96065875", assertDoesNotThrow(() -> Totp.generateCodeCustom("7777",
                Instant.ofEpochSecond(59), new Totp.ValidateOpts()
                        .period(30).digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        // A quantum that is short by the wrong amount is refused.
        for (String bad : new String[]{"AAAAAA", "A"}) {
            OtpException err = assertThrows(OtpException.class,
                    () -> Totp.generateCodeCustom(bad, Instant.ofEpochSecond(59),
                            new Totp.ValidateOpts().period(30).digits(Digits.of(8))
                                    .algorithm(Algorithm.SHA1)), "secret " + bad);
            assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, err);
        }
    }

    @Test
    void steamSecret() {
        // The Steam encoder uses five characters and its own alphabet.
        assertEquals("PV9M4", assertDoesNotThrow(() -> Totp.generateCodeCustom(RFC_SECRET,
                Instant.ofEpochSecond(59), new Totp.ValidateOpts().period(30)
                        .digits(Digits.of(5)).encoder(Encoder.STEAM).algorithm(Algorithm.SHA1))));
        // The lower case secret gives the same code.
        assertEquals("PV9M4", assertDoesNotThrow(() -> Totp.generateCodeCustom(
                RFC_SECRET.toLowerCase(), Instant.ofEpochSecond(59), new Totp.ValidateOpts()
                        .period(30).digits(Digits.of(5)).encoder(Encoder.STEAM)
                        .algorithm(Algorithm.SHA1))));
        assertTrue(assertDoesNotThrow(() -> Totp.validateCustom("PV9M4", RFC_SECRET,
                Instant.ofEpochSecond(59), new Totp.ValidateOpts().period(30).skew(0)
                        .digits(Digits.of(5)).encoder(Encoder.STEAM).algorithm(Algorithm.SHA1))));
        // Five characters is the length the Steam encoder checks for.
        OtpException e = assertThrows(OtpException.class, () -> Totp.validateCustom("PV9M",
                RFC_SECRET, Instant.ofEpochSecond(59), new Totp.ValidateOpts().period(30)
                        .skew(0).digits(Digits.of(5)).encoder(Encoder.STEAM)
                        .algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, e);
    }

    /**
     * A reader that serves bytes a few at a time, and ends with an error or with
     * the end of the stream.
     */
    private static InputStream reader(byte[] data, int chunk, String error) {
        return new InputStream() {
            private int position;

            @Override
            public int read(byte[] b, int off, int len) throws IOException {
                int n = Math.min(len, data.length - position);
                if (chunk > 0) {
                    n = Math.min(n, chunk);
                }
                if (n > 0) {
                    System.arraycopy(data, position, b, off, n);
                    position += n;
                    return n;
                }
                if (error != null) {
                    throw new IOException(error);
                }
                return -1;
            }

            @Override
            public int read() {
                return -1;
            }
        };
    }
}
