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

package com.github.pquerna.otp.hotp;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.eatthepath.otp.TimeBasedOneTimePasswordGenerator;
import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.internal.Base32;

import org.junit.jupiter.api.Test;

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;

import javax.crypto.spec.SecretKeySpec;

/** Tests of the counter based passcodes of RFC 4226. */
class HotpTest {

    /** The characters of a Steam Guard code, in the order of their values. */
    private static final String STEAM_ALPHABET = "23456789BCDFGHJKMNPQRTVWXY";

    /** A case of the test matrix: a counter, the passcode it gives and how. */
    private record Tc(long counter, String totp, Algorithm mode, String secret) {
    }

    private static final String SEC_SHA1 =
            Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

    private static final Tc[] RFC_MATRIX_TCS = {
            new Tc(0, "755224", Algorithm.SHA1, SEC_SHA1),
            new Tc(1, "287082", Algorithm.SHA1, SEC_SHA1),
            new Tc(2, "359152", Algorithm.SHA1, SEC_SHA1),
            new Tc(3, "969429", Algorithm.SHA1, SEC_SHA1),
            new Tc(4, "338314", Algorithm.SHA1, SEC_SHA1),
            new Tc(5, "254676", Algorithm.SHA1, SEC_SHA1),
            new Tc(6, "287922", Algorithm.SHA1, SEC_SHA1),
            new Tc(7, "162583", Algorithm.SHA1, SEC_SHA1),
            new Tc(8, "399871", Algorithm.SHA1, SEC_SHA1),
            new Tc(9, "520489", Algorithm.SHA1, SEC_SHA1),
    };

    /** Test values from http://tools.ietf.org/html/rfc4226#appendix-D */
    @Test
    void validateRFCMatrix() throws Exception {
        for (Tc tx : RFC_MATRIX_TCS) {
            boolean valid = Hotp.validateCustom(tx.totp(), tx.counter(), tx.secret(),
                    opts(Digits.SIX, tx.mode()));
            assertTrue(valid, "unexpected totp failure totp=" + tx.totp() + " mode=" + tx.mode()
                    + " counter=" + tx.counter());
        }

        // a passcode of another counter, digest or secret is not valid
        assertFalse(Hotp.validateCustom("755224", 1, SEC_SHA1,
                opts(Digits.SIX, Algorithm.SHA1)));
        assertFalse(Hotp.validateCustom("755224", 0, SEC_SHA1,
                opts(Digits.SIX, Algorithm.SHA256)));
        assertFalse(Hotp.validateCustom("755224", 0, Base32.encode(
                "02345678901234567890".getBytes(StandardCharsets.UTF_8)),
                opts(Digits.SIX, Algorithm.SHA1)));

        // a passcode is trimmed before it is measured and compared
        assertTrue(Hotp.validateCustom(" 755224\n", 0, SEC_SHA1,
                opts(Digits.SIX, Algorithm.SHA1)));
        assertTrue(Hotp.validateCustom("\u00a0755224\u3000", 0, SEC_SHA1,
                opts(Digits.SIX, Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH,
                assertThrows(OtpException.class, () -> Hotp.validateCustom("75522 4", 0, SEC_SHA1,
                        opts(Digits.SIX, Algorithm.SHA1))),
                "a space inside a passcode is not removed, which makes it too long");
    }

    @Test
    void generateRFCMatrix() throws Exception {
        for (Tc tx : RFC_MATRIX_TCS) {
            String passcode = Hotp.generateCodeCustom(tx.secret(), tx.counter(),
                    opts(Digits.SIX, tx.mode()));
            assertEquals(tx.totp(), passcode);
        }

        // the codes of every digest, counter and length, against an independent implementation
        for (Algorithm algorithm : new Algorithm[] {Algorithm.SHA1, Algorithm.SHA256,
                Algorithm.SHA512}) {
            for (long counter : new long[] {0, 1, 9, 255, 256, 65536, 1L << 32,
                    1000000000000L}) {
                for (int length : new int[] {6, 7, 8}) {
                    String expected = independentCode(SEC_SHA1, counter, algorithm, length);
                    assertEquals(expected, Hotp.generateCodeCustom(SEC_SHA1, counter,
                            opts(Digits.of(length), algorithm)),
                            "algorithm=" + algorithm + " counter=" + counter
                                    + " digits=" + length);
                }
            }
        }

        // the secrets longer than the block of the hash, which HMAC shortens before it pads
        for (int size : new int[] {63, 64, 65, 127, 128, 129, 200}) {
            byte[] raw = new byte[size];
            for (int i = 0; i < size; i++) {
                raw[i] = (byte) (i + 1);
            }
            String secret = Base32.encode(raw);
            for (Algorithm algorithm : new Algorithm[] {Algorithm.SHA1, Algorithm.SHA256,
                    Algorithm.SHA512}) {
                assertEquals(independentCode(secret, 7, algorithm, 8),
                        Hotp.generateCodeCustom(secret, 7, opts(Digits.EIGHT, algorithm)),
                        "a secret of " + size + " bytes with " + algorithm);
            }
        }

        // the counters above the times an instant can hold, which the generator of java-otp
        // cannot be asked for, against the codes of the original library
        assertEquals("292799", Hotp.generateCodeCustom(SEC_SHA1, 72623859790382856L,
                opts(Digits.SIX, Algorithm.SHA1)));
        assertEquals("181742", Hotp.generateCodeCustom(SEC_SHA1, Long.MAX_VALUE,
                opts(Digits.SIX, Algorithm.SHA1)));
        assertEquals("094451", Hotp.generateCodeCustom(SEC_SHA1, -1L,
                opts(Digits.SIX, Algorithm.SHA1)),
                "a counter of all ones is the largest unsigned one");

        // a code is filled with zeros up to the number of digits asked for
        String zeroFilled = Hotp.generateCodeCustom(SEC_SHA1, 2,
                opts(Digits.of(10), Algorithm.SHA1));
        assertEquals("0137359152", zeroFilled);
        assertEquals(zeroFilled.substring(2), Hotp.generateCodeCustom(SEC_SHA1, 2,
                opts(Digits.EIGHT, Algorithm.SHA1)),
                "fewer digits are the remainder of the value by a power of ten");
        assertEquals("4", Hotp.generateCodeCustom(SEC_SHA1, 0,
                opts(Digits.of(1), Algorithm.SHA1)),
                "a single digit is the remainder of the value by ten");
        assertEquals("755224", Hotp.generateCodeCustom(SEC_SHA1, 0,
                opts(Digits.of(0), Algorithm.SHA1)),
                "digits that were never set are the six of Google Authenticator");

        // the Steam encoder writes the same value in its own alphabet
        for (long counter : new long[] {0, 1, 42}) {
            String decimal = Hotp.generateCodeCustom(SEC_SHA1, counter,
                    opts(Digits.of(10), Algorithm.SHA1));
            long value = Long.parseLong(decimal);
            StringBuilder expected = new StringBuilder();
            for (int i = 0; i < 5; i++) {
                expected.append(STEAM_ALPHABET.charAt((int) (value % STEAM_ALPHABET.length())));
                value /= STEAM_ALPHABET.length();
            }
            Hotp.ValidateOpts steam = opts(Digits.of(5), Algorithm.SHA1);
            steam.encoder(Encoder.STEAM);
            String code = Hotp.generateCodeCustom(SEC_SHA1, counter, steam);
            assertEquals(expected.toString(), code, "the Steam code of counter " + counter);
            assertEquals(5, code.length());
        }

        // an empty secret is a key of no bytes, which HMAC accepts
        assertEquals(6, Hotp.generateCodeCustom("", 0,
                opts(Digits.SIX, Algorithm.SHA1)).length());

        // the shortcut uses six digits and SHA1
        assertEquals(Hotp.generateCodeCustom(SEC_SHA1, 7,
                opts(Digits.SIX, Algorithm.SHA1)),
                Hotp.generateCode(SEC_SHA1, 7));
        assertEquals("162583", Hotp.generateCode(SEC_SHA1, 7));
    }

    @Test
    void generateCodeCustom() throws Exception {
        String secSha1 = Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

        OtpException thrown = assertThrows(OtpException.class,
                () -> Hotp.generateCodeCustom("foo", 1, opts()));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, thrown,
                "Decoding of secret as base32 failed.");

        String code = Hotp.generateCodeCustom(secSha1, 1, opts());
        assertEquals(6, code.length(), "Code should be 6 digits when we have not an error.");

        // the secret of a key is base32, padded and decoded the way Go's encoding does it
        assertEquals("MZXW6===", Base32.encode("foo".getBytes(StandardCharsets.UTF_8)));
        assertEquals("MZXW6", Base32.encodeNoPadding("foo".getBytes(StandardCharsets.UTF_8)));
        assertEquals("", Base32.encode(new byte[0]));
        assertEquals("", Base32.encodeNoPadding(new byte[0]));
        assertEquals("AA======", Base32.encode(new byte[1]));
        assertEquals("AA", Base32.encodeNoPadding(new byte[1]));
        assertEquals("MY======", Base32.encode("f".getBytes(StandardCharsets.UTF_8)));
        assertEquals("MZXQ====", Base32.encode("fo".getBytes(StandardCharsets.UTF_8)));
        assertEquals("MZXW6YQ=", Base32.encode("foob".getBytes(StandardCharsets.UTF_8)));
        assertEquals("MZXW6YTB", Base32.encode("fooba".getBytes(StandardCharsets.UTF_8)));
        assertEquals("MZXW6YTBOI======",
                Base32.encode("foobar".getBytes(StandardCharsets.UTF_8)));
        assertEquals("MZXW6YTBOI",
                Base32.encodeNoPadding("foobar".getBytes(StandardCharsets.UTF_8)));
        assertArrayEquals("fooba".getBytes(StandardCharsets.UTF_8), Base32.decode("MZXW6YTB"));
        assertArrayEquals("foobar".getBytes(StandardCharsets.UTF_8),
                Base32.decodeNoPadding("MZXW6YTBOI"));
        assertArrayEquals("foo".getBytes(StandardCharsets.UTF_8), Base32.decode("MZXW6==="));
        assertArrayEquals("foo".getBytes(StandardCharsets.UTF_8),
                Base32.decodeNoPadding("MZXW6"));
        assertArrayEquals("foo".getBytes(StandardCharsets.UTF_8), Base32.decode("MZ\nXW6==="),
                "newlines are stripped before decoding");
        assertArrayEquals(new byte[0], Base32.decode(""));
        assertArrayEquals(new byte[0], Base32.decodeNoPadding(""));
        assertArrayEquals(new byte[0], Base32.decodeNoPadding("MZX"),
                "three characters do not carry a whole byte more than two");

        assertEquals("illegal base32 data at input byte 0",
                assertThrows(IllegalArgumentException.class, () -> Base32.decode("MZXW6"))
                        .getMessage());
        assertEquals("illegal base32 data at input byte 7",
                assertThrows(IllegalArgumentException.class, () -> Base32.decode("MZXW6=="))
                        .getMessage());
        assertEquals("illegal base32 data at input byte 5",
                assertThrows(IllegalArgumentException.class,
                        () -> Base32.decode("MZXW6===MZXW6===")).getMessage());
        assertEquals("illegal base32 data at input byte 0",
                assertThrows(IllegalArgumentException.class, () -> Base32.decode("mzxw6==="))
                        .getMessage(), "the alphabet holds upper case letters only");
        assertEquals("illegal base32 data at input byte 1",
                assertThrows(IllegalArgumentException.class, () -> Base32.decodeNoPadding("M!"))
                        .getMessage());
        assertThrows(IllegalArgumentException.class, () -> Base32.decodeNoPadding("MZXW6==="),
                "an unpadded encoding has no padding to decode");
    }

    @Test
    void validateInvalid() throws Exception {
        String secSha1 = Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

        OtpException six = assertThrows(OtpException.class, () -> Hotp.validateCustom("foo", 11,
                secSha1, opts(Digits.SIX, Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, six,
                "Expected Invalid length error.");

        OtpException eight = assertThrows(OtpException.class, () -> Hotp.validateCustom("foo", 11,
                secSha1, opts(Digits.EIGHT, Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, eight,
                "Expected Invalid length error.");

        boolean valid = Hotp.validateCustom("000000", 11, secSha1,
                opts(Digits.SIX, Algorithm.SHA1));
        assertFalse(valid, "Valid should be false.");

        valid = Hotp.validate("000000", 11, secSha1);
        assertFalse(valid, "Valid should be false.");

        // the length of a passcode is measured in bytes, against the digits as they were given
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH,
                assertThrows(OtpException.class, () -> Hotp.validateCustom("755224", 0, secSha1,
                        opts())),
                "options that were never set ask for no digits at all");
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH,
                assertThrows(OtpException.class, () -> Hotp.validateCustom("\u00e9\u00e9", 0,
                        secSha1, opts(Digits.of(2), Algorithm.SHA1))),
                "two accented letters are four bytes long");
        assertFalse(Hotp.validateCustom("\u00e9\u00e9", 0, secSha1,
                opts(Digits.of(4), Algorithm.SHA1)),
                "a passcode of the right length is still compared");

        // the shortcut asks for six digits of SHA1 and swallows the errors of the custom call
        assertTrue(Hotp.validate("755224", 0, secSha1));
        assertFalse(Hotp.validate("84755224", 0, secSha1), "the shortcut wants six digits");
        assertFalse(Hotp.validate("foo", 11, secSha1), "an unusable passcode is not valid");
        assertFalse(Hotp.validate("755224", 0, "foo"), "an unusable secret is not valid");
        assertTrue(Hotp.validate("287082", 1, secSha1));
    }

    /** This tests for issue #10 - secrets without padding */
    @Test
    void validatePadding() throws Exception {
        boolean valid = Hotp.validateCustom("831097", 0, "JBSWY3DPEHPK3PX",
                opts(Digits.SIX, Algorithm.SHA1));
        assertTrue(valid, "Valid should be true.");

        // the padding is added to the secret as it is needed, and the secret is trimmed first
        assertTrue(Hotp.validateCustom("831097", 0, "JBSWY3DPEHPK3PX=",
                opts(Digits.SIX, Algorithm.SHA1)));
        assertTrue(Hotp.validateCustom("831097", 0, " JBSWY3DPEHPK3PX ",
                opts(Digits.SIX, Algorithm.SHA1)));
        assertTrue(Hotp.validateCustom("831097", 0, "\u00a0JBSWY3DPEHPK3PX\u2028",
                opts(Digits.SIX, Algorithm.SHA1)),
                "the spaces of Unicode are trimmed as well");
        assertTrue(Hotp.validateCustom("831097", 0, "JBSWY3DPEHPK3PX\n",
                opts(Digits.SIX, Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32,
                assertThrows(OtpException.class, () -> Hotp.validateCustom("831097", 0,
                        "JBSWY3DPEHPK3PX\u200b", opts(Digits.SIX, Algorithm.SHA1))),
                "a zero width space is not trimmed and does not decode");
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32,
                assertThrows(OtpException.class, () -> Hotp.validateCustom("831097", 0,
                        "JBSWY3DPEHPK3P", opts(Digits.SIX, Algorithm.SHA1))),
                "fourteen characters of base32 do not decode, padded or not");
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32,
                assertThrows(OtpException.class, () -> Hotp.validateCustom("831097", 0,
                        "JBSWY3DPEHPK3PXP========",
                        opts(Digits.SIX, Algorithm.SHA1))),
                "a secret of a whole number of quanta is left as it is, padding and all");
    }

    @Test
    void validateLowerCaseSecret() throws Exception {
        boolean valid = Hotp.validateCustom("831097", 0, "jbswy3dpehpk3px",
                opts(Digits.SIX, Algorithm.SHA1));
        assertTrue(valid, "Valid should be true.");

        // the secret is upper cased before it is decoded, which base32 itself does not do
        assertTrue(Hotp.validateCustom("831097", 0, "JbSwY3dPeHpK3pX",
                opts(Digits.SIX, Algorithm.SHA1)));
        assertThrows(IllegalArgumentException.class, () -> Base32.decode("jbswy3dpehpk3px="));
        assertArrayEquals(Base32.decode("JBSWY3DPEHPK3PX="),
                Base32.decode("JBSWY3DPEHPK3PX="));
    }

    @Test
    void generate() throws Exception {
        Key k = Hotp.generate(generateOpts("SnakeOil", "alice@example.com"));
        assertEquals("SnakeOil", k.issuer(), "Extracting Issuer");
        assertEquals("alice@example.com", k.accountName(), "Extracting Account Name");
        assertEquals(16, k.secret().length(), "Secret is 16 bytes long as base32.");

        k = Hotp.generate(generateOpts("Snake Oil", "alice@example.com"));
        assertTrue(k.toString().contains("issuer=Snake%20Oil"), k.toString());

        Hotp.GenerateOpts larger = generateOpts("SnakeOil", "alice@example.com");
        larger.secretSize(20);
        k = Hotp.generate(larger);
        assertEquals(32, k.secret().length(), "Secret is 32 bytes long as base32.");

        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER,
                assertThrows(OtpException.class,
                        () -> Hotp.generate(generateOpts("", "alice@example.com"))),
                "generate missing issuer");

        assertSame(OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME,
                assertThrows(OtpException.class,
                        () -> Hotp.generate(generateOpts("Foobar, Inc", ""))),
                "generate missing account name.");

        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER,
                assertThrows(OtpException.class, () -> Hotp.generate(generateOpts("", ""))),
                "the issuer is the first option that is looked at");

        Hotp.GenerateOpts odd = generateOpts("SnakeOil", "alice@example.com");
        // anything that is not divisible by 5, really
        odd.secretSize(17);
        k = Hotp.generate(odd);
        assertFalse(k.secret().contains("="), "Secret has no escaped characters.");

        Hotp.GenerateOpts given = generateOpts("SnakeOil", "alice@example.com");
        given.secret("helloworld".getBytes(StandardCharsets.UTF_8));
        k = Hotp.generate(given);
        byte[] sec = Base32.decodeNoPadding(k.secret());
        assertArrayEquals("helloworld".getBytes(StandardCharsets.UTF_8), sec,
                "Specified Secret was not kept");

        // the URL of a key, with its parameters in order and its spaces escaped as %20
        assertEquals("otpauth://hotp/SnakeOil:alice@example.com"
                + "?algorithm=SHA1&digits=6&issuer=SnakeOil&secret=NBSWY3DPO5XXE3DE",
                Hotp.generate(given).url());
        Hotp.GenerateOpts spaced = generateOpts("Snake Oil", "alice@example.com");
        spaced.secret("helloworld".getBytes(StandardCharsets.UTF_8));
        assertEquals("otpauth://hotp/Snake%20Oil:alice@example.com"
                + "?algorithm=SHA1&digits=6&issuer=Snake%20Oil&secret=NBSWY3DPO5XXE3DE",
                Hotp.generate(spaced).url());
        Hotp.GenerateOpts escaped = generateOpts("a/b?c&d=e", "x y+z%");
        escaped.secret("helloworld".getBytes(StandardCharsets.UTF_8));
        Key escapedKey = Hotp.generate(escaped);
        assertEquals("otpauth://hotp/a/b%3Fc&d=e:x%20y+z%25"
                + "?algorithm=SHA1&digits=6&issuer=a%2Fb%3Fc&d=e&secret=NBSWY3DPO5XXE3DE",
                escapedKey.url());
        assertEquals("a/b?c", escapedKey.issuer(), "the query ends the issuer at its ampersand");
        Hotp.GenerateOpts unicode = generateOpts("\u00e9", "\u65e5");
        unicode.secret("helloworld".getBytes(StandardCharsets.UTF_8));
        assertEquals("otpauth://hotp/%C3%A9:%E6%97%A5"
                + "?algorithm=SHA1&digits=6&issuer=%C3%A9&secret=NBSWY3DPO5XXE3DE",
                Hotp.generate(unicode).url());

        // the digits and the algorithm of the options are written into the URL
        Hotp.GenerateOpts custom = generateOpts("SnakeOil", "alice@example.com");
        custom.secret("helloworld".getBytes(StandardCharsets.UTF_8));
        custom.digits(Digits.EIGHT);
        custom.algorithm(Algorithm.SHA512);
        Key customKey = Hotp.generate(custom);
        assertEquals("otpauth://hotp/SnakeOil:alice@example.com"
                + "?algorithm=SHA512&digits=8&issuer=SnakeOil&secret=NBSWY3DPO5XXE3DE",
                customKey.url());
        assertEquals(Digits.EIGHT, customKey.digits());
        assertEquals(Algorithm.SHA512, customKey.algorithm());

        // the secret is read from the reader, which a key of its own leaves unused
        Hotp.GenerateOpts read = generateOpts("SnakeOil", "alice@example.com");
        read.rand(new ByteArrayInputStream(new byte[10]));
        assertEquals("AAAAAAAAAAAAAAAA", Hotp.generate(read).secret());
        Hotp.GenerateOpts chunked = generateOpts("SnakeOil", "alice@example.com");
        chunked.rand(chunks(new byte[10], 3));
        assertEquals("AAAAAAAAAAAAAAAA", Hotp.generate(chunked).secret(),
                "the reader is read until the secret is full");
        Hotp.GenerateOpts sized = generateOpts("SnakeOil", "alice@example.com");
        sized.secretSize(17);
        sized.rand(new ByteArrayInputStream(new byte[17]));
        assertEquals("AAAAAAAAAAAAAAAAAAAAAAAAAAAA", Hotp.generate(sized).secret());
        Hotp.GenerateOpts unused = generateOpts("SnakeOil", "alice@example.com");
        unused.secret("helloworld".getBytes(StandardCharsets.UTF_8));
        unused.rand(failing("boom"));
        assertEquals("NBSWY3DPO5XXE3DE", Hotp.generate(unused).secret());

        // the errors of the reader, as io.ReadFull reports them
        assertEquals("EOF", generateError(new ByteArrayInputStream(new byte[0])));
        assertEquals("unexpected EOF", generateError(new ByteArrayInputStream(new byte[9])));
        assertEquals("boom", generateError(failing("boom")));

        // a key without a reader of its own has a secret of its own
        Key first = Hotp.generate(generateOpts("SnakeOil", "alice@example.com"));
        Key second = Hotp.generate(generateOpts("SnakeOil", "alice@example.com"));
        assertNotEquals(first.secret(), second.secret(), "the secret is random");

        // a generated key is one that can be validated
        Key usable = Hotp.generate(generateOpts("SnakeOil", "alice@example.com"));
        String code = Hotp.generateCode(usable.secret(), 1);
        assertTrue(Hotp.validate(code, 1, usable.secret()));
        assertEquals("hotp", usable.type());
    }

    /** Returns the message of the error generating a key with a reader fails with. */
    private static String generateError(InputStream reader) {
        Hotp.GenerateOpts opts = generateOpts("SnakeOil", "alice@example.com");
        opts.rand(reader);
        return assertThrows(OtpException.class, () -> Hotp.generate(opts)).getMessage();
    }

    /** Returns a reader that serves its bytes a few at a time. */
    private static InputStream chunks(byte[] data, int chunk) {
        return new InputStream() {
            private final ByteArrayInputStream source = new ByteArrayInputStream(data);

            @Override
            public int read() {
                return source.read();
            }

            @Override
            public int read(byte[] buffer, int offset, int length) {
                return source.read(buffer, offset, Math.min(length, chunk));
            }
        };
    }

    /** Returns a reader that fails as soon as it is read. */
    private static InputStream failing(String message) {
        return new InputStream() {
            @Override
            public int read() throws IOException {
                throw new IOException(message);
            }

            @Override
            public int read(byte[] buffer, int offset, int length) throws IOException {
                throw new IOException(message);
            }
        };
    }

    /**
     * Returns the passcode of a counter as java-otp builds it, which is an implementation of
     * RFC 4226 this library has nothing to do with. Its time based generator counts the time
     * steps of an instant, so a step of a second makes the counter the instant itself.
     */
    private static String independentCode(String secret, long counter, Algorithm algorithm,
            int length) throws Exception {
        String name = switch (algorithm) {
            case SHA256 -> TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA256;
            case SHA512 -> TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA512;
            default -> TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA1;
        };
        TimeBasedOneTimePasswordGenerator generator =
                new TimeBasedOneTimePasswordGenerator(Duration.ofSeconds(1), length, name);
        int code = generator.generateOneTimePassword(
                new SecretKeySpec(Base32.decode(secret), "RAW"), Instant.ofEpochSecond(counter));
        StringBuilder text = new StringBuilder(Integer.toString(code));
        while (text.length() < length) {
            text.insert(0, '0');
        }
        return text.toString();
    }

    /** Returns options for a passcode of the given digits and digest. */
    private static Hotp.ValidateOpts opts(Digits digits, Algorithm algorithm) {
        return new Hotp.ValidateOpts().digits(digits).algorithm(algorithm);
    }

    /** Returns options for a passcode with everything left at its default. */
    private static Hotp.ValidateOpts opts() {
        return new Hotp.ValidateOpts();
    }

    /** Returns options for a new key of an issuer and an account. */
    private static Hotp.GenerateOpts generateOpts(String issuer, String accountName) {
        return new Hotp.GenerateOpts().issuer(issuer).accountName(accountName);
    }
}
