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

package com.github.pquerna.otp.hotp;

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import org.junit.jupiter.api.Test;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;

import static org.junit.jupiter.api.Assertions.assertDoesNotThrow;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Tests for {@link Hotp}, RFC 4226 one time passcodes.
 */
class HotpTest {

    /**
     * The RFC 4226 test secret, "12345678901234567890" as base32.
     */
    private static final String RFC_SECRET = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ";

    /**
     * The RFC 4226 Appendix D test values.
     */
    private static final String[] RFC_CODES = {
            "755224", "287082", "359152", "969429", "338314",
            "254676", "287922", "162583", "399871", "520489"};

    @Test
    void validateRFCMatrix() {
        for (int counter = 0; counter < RFC_CODES.length; counter++) {
            assertTrue(Hotp.validate(RFC_CODES[counter], counter, RFC_SECRET),
                    "counter " + counter + " rejected");
            assertFalse(Hotp.validate(RFC_CODES[counter], counter + 1, RFC_SECRET),
                    "counter " + (counter + 1) + " accepted");
        }
        // The default validation uses six digits and HMAC-SHA-1.
        assertTrue(Hotp.validate("755224", 0, RFC_SECRET));
        assertFalse(Hotp.validate("8457936", 0, RFC_SECRET));
        assertFalse(Hotp.validate("!!", 0, RFC_SECRET));
    }

    @Test
    void generateRFCMatrix() {
        for (int i = 0; i < RFC_CODES.length; i++) {
            final long counter = i;
            String code = assertDoesNotThrow(() -> Hotp.generateCode(RFC_SECRET, counter));
            assertEquals(RFC_CODES[i], code, "counter " + counter);
        }
        // A large counter keeps the same bits Go's uint64 has.
        assertEquals("094451", assertDoesNotThrow(() -> Hotp.generateCode(RFC_SECRET, -1L)));
        assertEquals("755224", assertDoesNotThrow(() -> Hotp.generateCode(RFC_SECRET, 0L)));
    }

    @Test
    void generateCodeCustom() {
        // Every digit count zero fills the reduced value, and every digest
        // gives its own code.
        for (Digits digits : new Digits[]{Digits.of(6), Digits.of(7), Digits.of(8), Digits.of(10)}) {
            for (Algorithm algorithm : Algorithm.values()) {
                if (algorithm == Algorithm.MD5) {
                    continue;
                }
                String code = assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 0,
                        new Hotp.ValidateOpts().digits(digits).algorithm(algorithm)));
                assertEquals(digits.length(), code.length(), algorithm + " " + digits);
            }
        }
        assertEquals("755224", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 0,
                new Hotp.ValidateOpts().digits(Digits.of(6)).algorithm(Algorithm.SHA1))));
        assertEquals("4755224", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 0,
                new Hotp.ValidateOpts().digits(Digits.of(7)).algorithm(Algorithm.SHA1))));
        assertEquals("84755224", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 0,
                new Hotp.ValidateOpts().digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        assertEquals("63094451", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, -1L,
                new Hotp.ValidateOpts().digits(Digits.of(8)).algorithm(Algorithm.SHA1))));
        // Every width of the same truncated value, reduced and zero filled to
        // that width; the leading zeroes are part of the code.
        String[][] widths = {
                {"1", "4", "2", "2", "9"},
                {"2", "24", "82", "52", "89"},
                {"3", "224", "082", "152", "489"},
                {"4", "5224", "7082", "9152", "0489"},
                {"5", "55224", "87082", "59152", "20489"},
                {"6", "755224", "287082", "359152", "520489"},
                {"7", "4755224", "4287082", "7359152", "5520489"},
                {"8", "84755224", "94287082", "37359152", "45520489"},
                {"9", "284755224", "094287082", "137359152", "645520489"},
                {"10", "1284755224", "1094287082", "0137359152", "0645520489"},
                {"12", "001284755224", "001094287082", "000137359152", "000645520489"},
                {"18", "000000001284755224", "000000001094287082", "000000000137359152", "000000000645520489"},
        };
        long[] counters = {0, 1, 2, 9};
        for (String[] row : widths) {
            Digits digits = Digits.of(Long.parseLong(row[0]));
            for (int i = 0; i < counters.length; i++) {
                final long counter = counters[i];
                final String expected = row[1 + i];
                Hotp.ValidateOpts opts = new Hotp.ValidateOpts()
                        .digits(digits).algorithm(Algorithm.SHA1);
                String code = assertDoesNotThrow(() -> Hotp.generateCodeCustom(
                        RFC_SECRET, counter, opts), "digits " + row[0]);
                assertEquals(expected, code, "digits " + row[0] + " counter " + counter);
                assertTrue(assertDoesNotThrow(() -> Hotp.validateCustom(
                        code, counter, RFC_SECRET, opts)), "digits " + row[0]);
            }
        }
        // The Steam encoder uses its own alphabet, least significant first.
        assertEquals("GG5F5", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 0,
                new Hotp.ValidateOpts().digits(Digits.of(5)).encoder(Encoder.STEAM))));
        assertEquals("PV9M4J", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 1,
                new Hotp.ValidateOpts().digits(Digits.of(6)).encoder(Encoder.STEAM))));
        assertEquals("B26KJ", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 2,
                new Hotp.ValidateOpts().digits(Digits.of(5)).encoder(Encoder.STEAM))));
        // A digit count of zero means six digits when a code is generated.
        assertEquals("755224", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 0,
                new Hotp.ValidateOpts().digits(Digits.of(0)).algorithm(Algorithm.SHA1))));
        // A secret that is not base32 is refused.
        OtpException e = assertThrows(OtpException.class, () -> Hotp.generateCodeCustom("!!!!", 0,
                new Hotp.ValidateOpts().digits(Digits.SIX)));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, e);
        assertEquals("Decoding of secret as base32 failed.", e.getMessage());
        // Options that were never set behave like Go's zero values.
        assertEquals("755224", assertDoesNotThrow(() -> Hotp.generateCodeCustom(RFC_SECRET, 0,
                new Hotp.ValidateOpts().digits(Digits.of(6)).algorithm(Algorithm.SHA1))));
    }

    @Test
    void validateInvalid() {
        // A passcode whose length is not the digit count is refused before the
        // secret is even looked at.
        for (String bad : new String[]{"", " ", "12345", "1234567", "12345678"}) {
            OtpException e = assertThrows(OtpException.class,
                    () -> Hotp.validateCustom(bad, 0, RFC_SECRET,
                            new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1)));
            assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, e);
            assertEquals("Input length unexpected", e.getMessage());
        }
        // The length is measured after trimming, and in bytes.
        OtpException utf8 = assertThrows(OtpException.class,
                () -> Hotp.validateCustom("١٢٣٤٥٦", 0, RFC_SECRET,
                        new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, utf8);
        // A secret that is not base32 is the other shared error.
        OtpException e = assertThrows(OtpException.class,
                () -> Hotp.validateCustom("755224", 0, "!!!!",
                        new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, e);
        // The length check comes first.
        OtpException both = assertThrows(OtpException.class,
                () -> Hotp.validateCustom("7", 0, "!!!!",
                        new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, both);
        // The validate shortcut hides every error.
        assertFalse(Hotp.validate("7", 0, "!!!!"));
        assertFalse(Hotp.validate("755224", 0, "!!!!"));
        assertFalse(Hotp.validate("", 0, RFC_SECRET));
        assertFalse(Hotp.validate("123456", 0, ""));
    }

    @Test
    void validatePadding() {
        // White space around a passcode is trimmed, so a padded code validates.
        for (String padded : new String[]{" 755224", "755224 ", " 755224 ", "\t755224\n"}) {
            assertTrue(Hotp.validate(padded, 0, RFC_SECRET), "padded " + padded + " rejected");
        }
        assertTrue(assertDoesNotThrow(() -> Hotp.validateCustom(" 755224 ", 0, RFC_SECRET,
                new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1))));
        // A wrong code is still wrong once trimmed.
        assertFalse(assertDoesNotThrow(() -> Hotp.validateCustom(" 755225 ", 0, RFC_SECRET,
                new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1))));
        // A shorter code padded with spaces is the wrong length after trimming.
        OtpException e = assertThrows(OtpException.class,
                () -> Hotp.validateCustom("  7552  ", 0, RFC_SECRET,
                        new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, e);

        // A secret may carry the base32 padding of Go's padded decoder: any
        // number of '=' that completes the quantum decodes to the same bytes.
        // A key of nothing but zero bytes gives one code whatever its length,
        // because HMAC pads the key with zeroes up to its block size.
        for (String zero : new String[]{"AA", "AA=", "AA==", "AA======", "AAAA", "AAAAA",
                "AAAAA=", "AAAAA==", "AAAAAAA", "AAAAAAA=", "AAAAAAAA"}) {
            assertEquals("328482", assertDoesNotThrow(() -> Hotp.generateCode(zero, 0)),
                    "secret " + zero);
        }
        assertEquals("559234", assertDoesNotThrow(() -> Hotp.generateCode("77======", 0)));
        assertEquals("653083", assertDoesNotThrow(() -> Hotp.generateCode("7777==", 0)));
        // A partial quantum of the wrong length is refused, whatever the
        // padding around it: only one, three, four and five bits worth of
        // characters are missing from a whole quantum.
        for (String bad : new String[]{"A", "AAA", "AAAAAA", "AAAAAA=", "AAAAAA==",
                "AAAAAAA==", "AAAAAAAAA", "AAAAAAAA=", "AAAAAAAA==", "7777777======"}) {
            OtpException err = assertThrows(OtpException.class,
                    () -> Hotp.generateCode(bad, 0), "secret " + bad);
            assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, err);
        }
        // Padding after a whole quantum is refused: the RFC secret is exactly
        // one quantum long, so every '=' after it is wrong.
        for (String bad : new String[]{RFC_SECRET + "=", RFC_SECRET + "==", RFC_SECRET + "======"}) {
            OtpException err = assertThrows(OtpException.class,
                    () -> Hotp.generateCode(bad, 0), "secret " + bad);
            assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, err);
        }
        // The padding that belongs to a shorter secret is kept: this one ends
        // with two spare characters, which take their own padding.
        assertEquals("891490", assertDoesNotThrow(() -> Hotp.generateCode(
                "GEZDGNBVGY3TQOJQAA=====", 0)));
        assertEquals("891490", assertDoesNotThrow(() -> Hotp.generateCode(
                "GEZDGNBVGY3TQOJQAA=", 0)));
    }

    @Test
    void validateLowerCaseSecret() {
        // The secret is upper cased before it is decoded, and surrounded
        // white space is trimmed, exactly as Google Authenticator prints them.
        assertTrue(Hotp.validate("755224", 0, RFC_SECRET.toLowerCase()),
                "lower case secret rejected");
        assertTrue(Hotp.validate("755224", 0, " " + RFC_SECRET.toLowerCase() + " "),
                "padded lower case secret rejected");
        assertTrue(assertDoesNotThrow(() -> Hotp.validateCustom("287082", 1,
                RFC_SECRET.toLowerCase(),
                new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1))));
        // A short secret is filled out to a whole number of base32 quanta
        // with padding before it is decoded, so these all decode; a full
        // quantum of only padding does not.
        assertFalse(Hotp.validate("755224", 0, "AA"));
        assertFalse(Hotp.validate("755224", 0, "AA="));
        assertFalse(Hotp.validate("755224", 0, "AA======"));
        assertFalse(Hotp.validate("755224", 0, "AAAA"));
        assertFalse(Hotp.validate("755224", 0, "AAAAAAA"));
        assertFalse(Hotp.validate("755224", 0, "AAAAAAAA"));
        // They decode to all zero bytes, so every one of them gives the same
        // code, and it is not the RFC one.
        assertEquals("328482", assertDoesNotThrow(() -> Hotp.generateCode("AA", 0)));
        assertEquals("328482", assertDoesNotThrow(() -> Hotp.generateCode("AAAA", 0)));
        assertEquals("328482", assertDoesNotThrow(() -> Hotp.generateCode("AAAAAAA", 0)));
        assertFalse(Hotp.validate("755224", 0, "A"));
        assertFalse(Hotp.validate("755224", 0, "AAA"));
        assertFalse(Hotp.validate("755224", 0, "AAAAAA"));
        assertFalse(Hotp.validate("755224", 0, "AAAAAA=="));
        // Padding that starts a whole new quantum is refused.
        assertFalse(Hotp.validate("755224", 0, RFC_SECRET + "="));
        assertFalse(Hotp.validate("755224", 0, RFC_SECRET + "=="));
        // Two characters decode to a single byte, so a code can be made.
        assertEquals("559234", assertDoesNotThrow(() -> Hotp.generateCode("77", 0)));
    }

    @Test
    void validateTrimming() {
        // Go's strings.TrimSpace removes the Unicode white space around a
        // passcode and a secret: the ASCII space characters, the narrow and
        // the ideographic ones. The zero width characters are not white space.
        for (String space : new String[]{"\t", "\n", "\u000b", "\u000c", "\r", " ",
                "\u00a0", "\u1680", "\u2000", "\u2028", "\u2029", "\u202f",
                "\u205f", "\u3000"}) {
            assertTrue(Hotp.validate(space + "755224" + space, 0, RFC_SECRET),
                    "passcode wrapped in U+" + Integer.toHexString(space.charAt(0)).toUpperCase());
            assertEquals("755224", assertDoesNotThrow(() -> Hotp.generateCode(
                    space + RFC_SECRET + space, 0)),
                    "secret wrapped in U+" + Integer.toHexString(space.charAt(0)).toUpperCase());
        }
        for (String notSpace : new String[]{"\u200b", "\u200c", "\u200d", "\u2060", "\ufeff"}) {
            assertFalse(Hotp.validate(notSpace + "755224", 0, RFC_SECRET),
                    "U+" + Integer.toHexString(notSpace.charAt(0)).toUpperCase());
            assertFalse(Hotp.validate("755224", 0, notSpace + RFC_SECRET));
        }
        // Only the ends are trimmed, never the middle.
        assertFalse(Hotp.validate(" 7 5 5 2 2 4 ", 0, RFC_SECRET));
        assertFalse(Hotp.validate("755224", 0, "GEZD GNBVGY3TQOJQGEZDGNBVGY3TQOJQ"));
    }

    @Test
    void generate() throws IOException {
        // An issuer and an account name are required, in that order.
        OtpException noIssuer = assertThrows(OtpException.class, () -> Hotp.generate(
                new Hotp.GenerateOpts().accountName("alice@example.com")));
        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER, noIssuer);
        assertEquals("Issuer must be set", noIssuer.getMessage());
        OtpException noAccount = assertThrows(OtpException.class, () -> Hotp.generate(
                new Hotp.GenerateOpts().issuer("Example.com")));
        assertSame(OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME, noAccount);
        assertEquals("AccountName must be set", noAccount.getMessage());
        // Both missing: the issuer is reported first.
        OtpException neither = assertThrows(OtpException.class, () -> Hotp.generate(
                new Hotp.GenerateOpts()));
        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER, neither);

        // A key with a fixed secret has a URL with the query in Go's order.
        byte[] secret = "12345678901234567890".getBytes(StandardCharsets.US_ASCII);
        Key key = assertDoesNotThrow(() -> Hotp.generate(new Hotp.GenerateOpts()
                .issuer("Example.com").accountName("alice@example.com").secret(secret)));
        assertEquals("otpauth://hotp/Example.com:alice@example.com?algorithm=SHA1&digits=6"
                + "&issuer=Example.com&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", key.url());
        assertEquals("hotp", key.type());
        assertEquals("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", key.secret());
        assertEquals(Digits.SIX, key.digits());
        assertEquals(Algorithm.SHA1, key.algorithm());
        assertEquals(Encoder.DEFAULT, key.encoder());
        // The HOTP URL has no period and no counter.
        assertFalse(key.url().contains("period="));
        assertFalse(key.url().contains("counter="));
        // Options change the URL.
        Key custom = assertDoesNotThrow(() -> Hotp.generate(new Hotp.GenerateOpts()
                .issuer("Example.com").accountName("alice@example.com").secret(secret)
                .digits(Digits.of(8)).algorithm(Algorithm.SHA256)));
        assertEquals("otpauth://hotp/Example.com:alice@example.com?algorithm=SHA256&digits=8"
                + "&issuer=Example.com&secret=GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", custom.url());

        // A reader with too few bytes reports the end of stream, and the secret
        // of a key with no secret option is read from the reader.
        OtpException short1 = assertThrows(OtpException.class, () -> Hotp.generate(
                new Hotp.GenerateOpts().issuer("E").accountName("a").secretSize(20)
                        .rand(reader(new byte[10], 0, null))));
        assertEquals("unexpected EOF", short1.getMessage());
        OtpException empty = assertThrows(OtpException.class, () -> Hotp.generate(
                new Hotp.GenerateOpts().issuer("E").accountName("a").secretSize(20)
                        .rand(reader(new byte[0], 0, null))));
        assertEquals("EOF", empty.getMessage());
        OtpException failed = assertThrows(OtpException.class, () -> Hotp.generate(
                new Hotp.GenerateOpts().issuer("E").accountName("a").secretSize(20)
                        .rand(reader(new byte[5], 0, "boom"))));
        assertEquals("boom", failed.getMessage());
        // A reader that offers the secret a few bytes at a time is fine.
        Key fromReader = assertDoesNotThrow(() -> Hotp.generate(new Hotp.GenerateOpts()
                .issuer("E").accountName("a").secretSize(4).rand(reader(new byte[]{1, 2, 3, 4}, 3, null))));
        assertEquals("AEBAGBA", fromReader.secret());
        assertEquals("otpauth://hotp/E:a?algorithm=SHA1&digits=6&issuer=E&secret=AEBAGBA",
                fromReader.url());
        // A reader error after the whole secret is read is ignored.
        Key full = assertDoesNotThrow(() -> Hotp.generate(new Hotp.GenerateOpts()
                .issuer("E").accountName("a").secretSize(2).rand(reader(new byte[]{1, 2, 3}, 2, "boom"))));
        assertEquals("AEBA", full.secret());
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
