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

package com.github.pquerna.otp.hotp;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotSame;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.internal.Base32;
import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.List;
import org.junit.jupiter.api.Test;

class HotpTest {

    /** A test case of the RFC 4226 matrix: a counter, the passcode, the algorithm and the secret. */
    private record Tc(long counter, String totp, Algorithm mode, String secret) {
    }

    private static final String SEC_SHA1 =
            Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

    private static final List<Tc> RFC_MATRIX_TCS = List.of(
            new Tc(0, "755224", Algorithm.SHA1, SEC_SHA1),
            new Tc(1, "287082", Algorithm.SHA1, SEC_SHA1),
            new Tc(2, "359152", Algorithm.SHA1, SEC_SHA1),
            new Tc(3, "969429", Algorithm.SHA1, SEC_SHA1),
            new Tc(4, "338314", Algorithm.SHA1, SEC_SHA1),
            new Tc(5, "254676", Algorithm.SHA1, SEC_SHA1),
            new Tc(6, "287922", Algorithm.SHA1, SEC_SHA1),
            new Tc(7, "162583", Algorithm.SHA1, SEC_SHA1),
            new Tc(8, "399871", Algorithm.SHA1, SEC_SHA1),
            new Tc(9, "520489", Algorithm.SHA1, SEC_SHA1));

    /** Test values from http://tools.ietf.org/html/rfc4226#appendix-D */
    @Test
    void validateRFCMatrix() throws OtpException {
        for (Tc tx : RFC_MATRIX_TCS) {
            boolean valid = Hotp.validateCustom(tx.totp(), tx.counter(), tx.secret(),
                    new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(tx.mode()));
            assertTrue(valid, String.format("unexpected totp failure totp=%s mode=%s counter=%d",
                    tx.totp(), tx.mode(), tx.counter()));
        }
    }

    @Test
    void generateRFCMatrix() throws OtpException {
        for (Tc tx : RFC_MATRIX_TCS) {
            String passcode = Hotp.generateCodeCustom(tx.secret(), tx.counter(),
                    new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(tx.mode()));
            assertEquals(tx.totp(), passcode);
        }
    }

    @Test
    void generateCodeCustom() throws OtpException {
        String secSha1 = Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

        OtpException err = assertThrows(OtpException.class,
                () -> Hotp.generateCodeCustom("foo", 1, new Hotp.ValidateOpts()));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, err,
                "Decoding of secret as base32 failed.");

        String code = Hotp.generateCodeCustom(secSha1, 1, new Hotp.ValidateOpts());
        assertEquals(6, code.length(), "Code should be 6 digits when we have not an error.");
    }

    @Test
    void validateInvalid() throws OtpException {
        String secSha1 = Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

        OtpException sixDigits = assertThrows(OtpException.class,
                () -> Hotp.validateCustom("foo", 11, secSha1,
                        new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, sixDigits,
                "Expected Invalid length error.");

        OtpException eightDigits = assertThrows(OtpException.class,
                () -> Hotp.validateCustom("foo", 11, secSha1,
                        new Hotp.ValidateOpts().digits(Digits.EIGHT).algorithm(Algorithm.SHA1)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, eightDigits,
                "Expected Invalid length error.");

        boolean valid = Hotp.validateCustom("000000", 11, secSha1,
                new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
        assertFalse(valid, "Valid should be false.");

        assertFalse(Hotp.validate("000000", 11, secSha1), "Valid should be false.");
    }

    /** This tests for issue #10 - secrets without padding. */
    @Test
    void validatePadding() throws OtpException {
        boolean valid = Hotp.validateCustom("831097", 0, "JBSWY3DPEHPK3PX",
                new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
        assertTrue(valid, "Valid should be true.");
    }

    @Test
    void validateLowerCaseSecret() throws OtpException {
        boolean valid = Hotp.validateCustom("831097", 0, "jbswy3dpehpk3px",
                new Hotp.ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
        assertTrue(valid, "Valid should be true.");
    }

    @Test
    void generate() throws OtpException {
        Key k = Hotp.generate(new Hotp.GenerateOpts()
                .issuer("SnakeOil")
                .accountName("alice@example.com"));
        assertEquals("SnakeOil", k.issuer(), "Extracting Issuer");
        assertEquals("alice@example.com", k.accountName(), "Extracting Account Name");
        assertEquals(16, k.secret().length(), "Secret is 16 bytes long as base32.");

        Key spaced = Hotp.generate(new Hotp.GenerateOpts()
                .issuer("Snake Oil")
                .accountName("alice@example.com"));
        assertTrue(spaced.toString().contains("issuer=Snake%20Oil"), spaced.toString());

        Key larger = Hotp.generate(new Hotp.GenerateOpts()
                .issuer("SnakeOil")
                .accountName("alice@example.com")
                .secretSize(20));
        assertEquals(32, larger.secret().length(), "Secret is 32 bytes long as base32.");

        OtpException missingIssuer = assertThrows(OtpException.class,
                () -> Hotp.generate(new Hotp.GenerateOpts()
                        .issuer("")
                        .accountName("alice@example.com")));
        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER, missingIssuer, "generate missing issuer");

        OtpException missingAccountName = assertThrows(OtpException.class,
                () -> Hotp.generate(new Hotp.GenerateOpts()
                        .issuer("Foobar, Inc")
                        .accountName("")));
        assertSame(OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME, missingAccountName,
                "generate missing account name.");

        Key odd = Hotp.generate(new Hotp.GenerateOpts()
                .issuer("SnakeOil")
                .accountName("alice@example.com")
                .secretSize(17));
        assertFalse(odd.secret().contains("="), "Secret has no escaped characters.");

        Key fixed = Hotp.generate(new Hotp.GenerateOpts()
                .issuer("SnakeOil")
                .accountName("alice@example.com")
                .secret("helloworld".getBytes(StandardCharsets.UTF_8)));
        assertArrayEquals("helloworld".getBytes(StandardCharsets.UTF_8),
                Base32.decodeNoPadding(fixed.secret()), "Specified Secret was not kept");
    }

    @Test
    void truncationAndDigits() throws OtpException {
        // The offset of the dynamic truncation is the whole low nibble of the last byte of the
        // HMAC, and the top bit of the four bytes it points at is dropped.
        assertEquals("1094287082", code(SEC_SHA1, 1, Digits.of(10), Algorithm.SHA1));
        assertEquals("0137359152", code(SEC_SHA1, 2, Digits.of(10), Algorithm.SHA1));
        assertEquals("84755224", code(SEC_SHA1, 0, Digits.EIGHT, Algorithm.SHA1));
        assertEquals("26969429", code(SEC_SHA1, 3, Digits.EIGHT, Algorithm.SHA1));
        assertEquals("403154", code(SEC_SHA1, 10, Digits.SIX, Algorithm.SHA1));
        assertEquals("481090", code(SEC_SHA1, 11, Digits.SIX, Algorithm.SHA1));

        // The counter is hashed as eight big endian bytes of an unsigned number.
        assertEquals("094451", code(SEC_SHA1, -1L, Digits.SIX, Algorithm.SHA1));
        assertEquals("86860690", code(SEC_SHA1, 9007199254740992L, Digits.EIGHT, Algorithm.SHA1));
    }

    @Test
    void algorithms() throws OtpException {
        String sha256Secret = Base32.encode(
                "12345678901234567890123456789012".getBytes(StandardCharsets.UTF_8));
        String sha512Secret = Base32.encode(
                ("12345678901234567890123456789012345678901234567890123456789012"
                        + "34").getBytes(StandardCharsets.UTF_8));

        assertEquals("46119246", code(sha256Secret, 1, Digits.EIGHT, Algorithm.SHA256));
        assertEquals("90693936", code(sha512Secret, 1, Digits.EIGHT, Algorithm.SHA512));
        assertEquals("68084774", code(sha256Secret, 37037036, Digits.EIGHT, Algorithm.SHA256));
        assertEquals("25091201", code(sha512Secret, 37037036, Digits.EIGHT, Algorithm.SHA512));

        assertEquals("SHA1", Algorithm.SHA1.toString());
        assertEquals("SHA256", Algorithm.SHA256.toString());
        assertEquals("SHA512", Algorithm.SHA512.toString());
        assertEquals("MD5", Algorithm.MD5.toString());
    }

    @Test
    void algorithmHash() {
        assertEquals(20, Algorithm.SHA1.hash().getDigestLength());
        assertEquals(32, Algorithm.SHA256.hash().getDigestLength());
        assertEquals(64, Algorithm.SHA512.hash().getDigestLength());
        assertEquals(16, Algorithm.MD5.hash().getDigestLength());

        // Every call hands out a fresh hash, so that one caller cannot disturb another.
        MessageDigest first = Algorithm.SHA1.hash();
        MessageDigest second = Algorithm.SHA1.hash();
        assertNotSame(first, second);
        first.update("abc".getBytes(StandardCharsets.UTF_8));
        MessageDigest third = Algorithm.SHA1.hash();
        assertArrayEquals(Algorithm.SHA1.hash().digest("abc".getBytes(StandardCharsets.UTF_8)),
                first.digest());
        assertArrayEquals(Algorithm.SHA1.hash().digest(new byte[0]), third.digest());
    }

    @Test
    void steamEncoder() throws OtpException {
        assertEquals("GG5F5", steamCode(SEC_SHA1, 0, Digits.of(5)));
        assertEquals("GG5F566", steamCode(SEC_SHA1, 0, Digits.of(7)));
        assertEquals("PV9M4", steamCode(SEC_SHA1, 1, Digits.of(5)));
        assertEquals("C9PRW82", steamCode(SEC_SHA1, 7, Digits.of(7)));
    }

    @Test
    void validateShortcut() throws OtpException {
        assertTrue(Hotp.validate("755224", 0, SEC_SHA1));
        assertFalse(Hotp.validate("84755224", 0, SEC_SHA1),
                "the shortcut asks for six digits, so an eight digit passcode is invalid");
        assertFalse(Hotp.validate("755224", 1, SEC_SHA1));
        assertFalse(Hotp.validate("755224", 0, "not base32"));
    }

    @Test
    void secretWhiteSpaceAndCase() throws OtpException {
        // The secret is trimmed of the white space Go's strings.TrimSpace removes, which includes
        // the no-break space, and mapped to upper case one character at a time.
        assertEquals("831097", code(" \u00a0JBSWY3DPEHPK3PX\u00a0 ", 0, Digits.SIX, Algorithm.SHA1));
        assertEquals("831097", code("\njbswy3dpehpk3px\t", 0, Digits.SIX, Algorithm.SHA1));

        OtpException sharpS = assertThrows(OtpException.class,
                () -> Hotp.generateCodeCustom("\u00df", 0,
                        new Hotp.ValidateOpts().digits(Digits.SIX)));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, sharpS);
    }

    @Test
    void passcodeTrimming() throws OtpException {
        assertTrue(Hotp.validateCustom("  755224  ", 0, SEC_SHA1,
                new Hotp.ValidateOpts().digits(Digits.SIX)));
        assertTrue(Hotp.validateCustom("\u00a0755224\u00a0", 0, SEC_SHA1,
                new Hotp.ValidateOpts().digits(Digits.SIX)));

        OtpException unsetDigits = assertThrows(OtpException.class,
                () -> Hotp.validateCustom("755224", 0, SEC_SHA1, new Hotp.ValidateOpts()));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, unsetDigits,
                "without digits the passcode is expected to be empty");
    }

    @Test
    void base32Decoding() {
        assertEquals("NBSWY3DPO5XXE3DE", Base32.encode("helloworld".getBytes(StandardCharsets.UTF_8)));
        assertEquals("MZXW6===", Base32.encode("foo".getBytes(StandardCharsets.UTF_8)));
        assertEquals("MZXW6", Base32.encodeNoPadding("foo".getBytes(StandardCharsets.UTF_8)));

        assertArrayEquals("foo".getBytes(StandardCharsets.UTF_8), Base32.decode("MZXW6==="));
        assertArrayEquals("foo".getBytes(StandardCharsets.UTF_8), Base32.decode("MZ\r\nXW6==="));
        assertArrayEquals("foo".getBytes(StandardCharsets.UTF_8), Base32.decodeNoPadding("MZXW6"));
        assertArrayEquals("foo".getBytes(StandardCharsets.UTF_8), Base32.decodeNoPadding("M\rZXW\n6"));

        assertEquals("illegal base32 data at input byte 5", decodeError("MZXW6===", false));
        assertEquals("illegal base32 data at input byte 6", decodeError("AAAAAA==", true));
        assertEquals("illegal base32 data at input byte 3", decodeError("AA=", true));
        assertEquals("illegal base32 data at input byte 0", decodeError("mzxw6===", true));
    }

    @Test
    void generateReader() throws OtpException {
        Key key = Hotp.generate(new Hotp.GenerateOpts()
                .issuer("a/b;c,d")
                .accountName("alice@example.com")
                .secret("helloworld".getBytes(StandardCharsets.UTF_8)));
        assertEquals("otpauth://hotp/a/b;c,d:alice@example.com"
                + "?algorithm=SHA1&digits=6&issuer=a%2Fb%3Bc%2Cd&secret=NBSWY3DPO5XXE3DE",
                key.url());

        // The default secret size of a HOTP key is ten bytes, read with the semantics of
        // io.ReadFull: a reader that hands out less than asked for is read again.
        Key chunked = Hotp.generate(new Hotp.GenerateOpts()
                .issuer("Iss")
                .accountName("acct")
                .rand(oneByteAtATime("0123456789".getBytes(StandardCharsets.UTF_8))));
        assertEquals("GAYTEMZUGU3DOOBZ", chunked.secret());

        OtpException empty = assertThrows(OtpException.class,
                () -> Hotp.generate(new Hotp.GenerateOpts()
                        .issuer("Iss")
                        .accountName("acct")
                        .rand(new ByteArrayInputStream(new byte[0]))));
        assertEquals("EOF", empty.getMessage());

        OtpException partial = assertThrows(OtpException.class,
                () -> Hotp.generate(new Hotp.GenerateOpts()
                        .issuer("Iss")
                        .accountName("acct")
                        .rand(new ByteArrayInputStream(new byte[]{1, 2}))));
        assertEquals("unexpected EOF", partial.getMessage());

        OtpException broken = assertThrows(OtpException.class,
                () -> Hotp.generate(new Hotp.GenerateOpts()
                        .issuer("Iss")
                        .accountName("acct")
                        .rand(failingReader())));
        assertEquals("boom", broken.getMessage());
    }

    private static String code(String secret, long counter, Digits digits, Algorithm algorithm)
            throws OtpException {
        return Hotp.generateCodeCustom(secret, counter,
                new Hotp.ValidateOpts().digits(digits).algorithm(algorithm));
    }

    private static String steamCode(String secret, long counter, Digits digits) throws OtpException {
        return Hotp.generateCodeCustom(secret, counter,
                new Hotp.ValidateOpts().digits(digits).encoder(Encoder.STEAM));
    }

    private static String decodeError(String input, boolean padded) {
        return assertThrows(IllegalArgumentException.class,
                () -> {
                    if (padded) {
                        Base32.decode(input);
                    } else {
                        Base32.decodeNoPadding(input);
                    }
                }).getMessage();
    }

    private static InputStream oneByteAtATime(byte[] data) {
        return new ByteArrayInputStream(data) {
            @Override
            public synchronized int read(byte[] buffer, int off, int len) {
                return super.read(buffer, off, Math.min(len, 1));
            }
        };
    }

    private static InputStream failingReader() {
        return new InputStream() {
            @Override
            public int read() throws IOException {
                throw new IOException("boom");
            }

            @Override
            public int read(byte[] buffer, int off, int len) throws IOException {
                throw new IOException("boom");
            }
        };
    }
}
