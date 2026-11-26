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

package com.github.pquerna.otp.totp;

import static org.junit.jupiter.api.Assertions.assertArrayEquals;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.hotp.Hotp;
import com.github.pquerna.otp.internal.Base32;
import java.io.ByteArrayInputStream;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Test;

class TotpTest {

    /** A test case of the RFC 6238 matrix: a time, the passcode, the algorithm and the secret. */
    private record Tc(long ts, String totp, Algorithm mode, String secret) {
    }

    private static final String SEC_SHA1 =
            Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

    private static final String SEC_SHA256 = Base32.encode(
            "12345678901234567890123456789012".getBytes(StandardCharsets.UTF_8));

    private static final String SEC_SHA512 = Base32.encode(
            "1234567890123456789012345678901234567890123456789012345678901234"
                    .getBytes(StandardCharsets.UTF_8));

    private static final List<Tc> RFC_MATRIX_TCS = List.of(
            new Tc(59, "94287082", Algorithm.SHA1, SEC_SHA1),
            new Tc(59, "46119246", Algorithm.SHA256, SEC_SHA256),
            new Tc(59, "90693936", Algorithm.SHA512, SEC_SHA512),
            new Tc(1111111109L, "07081804", Algorithm.SHA1, SEC_SHA1),
            new Tc(1111111109L, "68084774", Algorithm.SHA256, SEC_SHA256),
            new Tc(1111111109L, "25091201", Algorithm.SHA512, SEC_SHA512),
            new Tc(1111111111L, "14050471", Algorithm.SHA1, SEC_SHA1),
            new Tc(1111111111L, "67062674", Algorithm.SHA256, SEC_SHA256),
            new Tc(1111111111L, "99943326", Algorithm.SHA512, SEC_SHA512),
            new Tc(1234567890L, "89005924", Algorithm.SHA1, SEC_SHA1),
            new Tc(1234567890L, "91819424", Algorithm.SHA256, SEC_SHA256),
            new Tc(1234567890L, "93441116", Algorithm.SHA512, SEC_SHA512),
            new Tc(2000000000L, "69279037", Algorithm.SHA1, SEC_SHA1),
            new Tc(2000000000L, "90698825", Algorithm.SHA256, SEC_SHA256),
            new Tc(2000000000L, "38618901", Algorithm.SHA512, SEC_SHA512),
            new Tc(20000000000L, "65353130", Algorithm.SHA1, SEC_SHA1),
            new Tc(20000000000L, "77737706", Algorithm.SHA256, SEC_SHA256),
            new Tc(20000000000L, "47863826", Algorithm.SHA512, SEC_SHA512));

    /**
     * Test vectors from http://tools.ietf.org/html/rfc6238#appendix-B
     *
     * <p>NOTE -- the test vectors are documented as having the SAME secret -- this is WRONG -- they
     * have a variable secret depending upon the hmac algorithm:
     * http://www.rfc-editor.org/errata_search.php?rfc=6238 this only took a few hours of head/desk
     * interaction to figure out.
     */
    @Test
    void validateRFCMatrix() throws OtpException {
        for (Tc tx : RFC_MATRIX_TCS) {
            boolean valid = Totp.validateCustom(tx.totp(), tx.secret(),
                    Instant.ofEpochSecond(tx.ts()),
                    new Totp.ValidateOpts().digits(Digits.EIGHT).algorithm(tx.mode()));
            assertTrue(valid, String.format("unexpected totp failure totp=%s mode=%s ts=%d",
                    tx.totp(), tx.mode(), tx.ts()));
        }
    }

    @Test
    void generateRFCTCs() throws OtpException {
        for (Tc tx : RFC_MATRIX_TCS) {
            String passcode = Totp.generateCodeCustom(tx.secret(), Instant.ofEpochSecond(tx.ts()),
                    new Totp.ValidateOpts().digits(Digits.EIGHT).algorithm(tx.mode()));
            assertEquals(tx.totp(), passcode);
        }
    }

    @Test
    void validateSkew() throws OtpException {
        List<Tc> tests = List.of(
                new Tc(29, "94287082", Algorithm.SHA1, SEC_SHA1),
                new Tc(59, "94287082", Algorithm.SHA1, SEC_SHA1),
                new Tc(61, "94287082", Algorithm.SHA1, SEC_SHA1));

        for (Tc tx : tests) {
            boolean valid = Totp.validateCustom(tx.totp(), tx.secret(),
                    Instant.ofEpochSecond(tx.ts()),
                    new Totp.ValidateOpts()
                            .digits(Digits.EIGHT)
                            .algorithm(tx.mode())
                            .skew(1));
            assertTrue(valid, String.format("unexpected totp failure totp=%s mode=%s ts=%d",
                    tx.totp(), tx.mode(), tx.ts()));
        }
    }

    @Test
    void generate() throws OtpException {
        Key k = Totp.generate(new Totp.GenerateOpts()
                .issuer("SnakeOil")
                .accountName("alice@example.com"));
        assertEquals("SnakeOil", k.issuer(), "Extracting Issuer");
        assertEquals("alice@example.com", k.accountName(), "Extracting Account Name");
        assertEquals(32, k.secret().length(), "Secret is 32 bytes long as base32.");
        assertEquals(30L, k.period(), "The default period is 30 seconds.");
        assertTrue(k.url().contains("period=30"), k.url());

        Key spaced = Totp.generate(new Totp.GenerateOpts()
                .issuer("Snake Oil")
                .accountName("alice@example.com"));
        assertTrue(spaced.toString().contains("issuer=Snake%20Oil"), spaced.toString());

        Key larger = Totp.generate(new Totp.GenerateOpts()
                .issuer("SnakeOil")
                .accountName("alice@example.com")
                .secretSize(20));
        assertEquals(32, larger.secret().length(), "Secret is 32 bytes long as base32.");

        Key odd = Totp.generate(new Totp.GenerateOpts()
                .issuer("SnakeOil")
                .accountName("alice@example.com")
                .secretSize(13));
        assertFalse(odd.secret().contains("="), "Secret has no escaped characters.");

        Key fixed = Totp.generate(new Totp.GenerateOpts()
                .issuer("SnakeOil")
                .accountName("alice@example.com")
                .secret("helloworld".getBytes(StandardCharsets.UTF_8)));
        assertArrayEquals("helloworld".getBytes(StandardCharsets.UTF_8),
                Base32.decodeNoPadding(fixed.secret()), "Specified Secret was not kept");
    }

    @Test
    void googleLowerCaseSecret() throws OtpException {
        Key w = Key.fromUrl("otpauth://totp/Google%3Afoo%40example.com"
                + "?secret=qlt6vmy6svfx4bt4rpmisaiyol6hihca&issuer=Google");
        assertEquals("qlt6vmy6svfx4bt4rpmisaiyol6hihca", w.secret());

        Instant n = Instant.now();
        String code = Totp.generateCode(w.secret(), n);

        assertTrue(Totp.validate(code, w.secret()));
    }

    @Test
    void steamSecret() throws OtpException {
        Key w = Key.fromUrl("otpauth://totp/username%20steam:username"
                + "?secret=qlt6vmy6svfx4bt4rpmisaiyol6hihca&period=30&digits=5"
                + "&issuer=username%20steam&encoder=steam");
        assertEquals("qlt6vmy6svfx4bt4rpmisaiyol6hihca", w.secret());
        assertEquals(Encoder.STEAM, w.encoder());
        assertEquals(5, w.digits().length());

        Instant n = Instant.now();
        Totp.ValidateOpts opts = new Totp.ValidateOpts()
                .period(w.period())
                .digits(w.digits())
                .encoder(w.encoder());
        String code = Totp.generateCodeCustom(w.secret(), n, opts);

        assertEquals(w.digits().length(), code.length());
        assertTrue(Totp.validateCustom(code, w.secret(), n, opts));
    }

    @Test
    void skewWindowWrapsAroundZero() throws OtpException {
        // The counter before the one of the epoch is the largest unsigned 64 bit number.
        String before = Hotp.generateCodeCustom(SEC_SHA1, -1L,
                new Hotp.ValidateOpts().digits(Digits.EIGHT));
        assertEquals("63094451", before);
        assertTrue(Totp.validateCustom(before, SEC_SHA1, Instant.EPOCH,
                new Totp.ValidateOpts().digits(Digits.EIGHT).skew(1)));
        assertFalse(Totp.validateCustom(before, SEC_SHA1, Instant.EPOCH,
                new Totp.ValidateOpts().digits(Digits.EIGHT).skew(0)));
    }

    @Test
    void validateReportsCounterErrors() {
        OtpException shortPasscode = assertThrows(OtpException.class,
                () -> Totp.validateCustom("1234", SEC_SHA1, Instant.ofEpochSecond(59),
                        new Totp.ValidateOpts().digits(Digits.EIGHT).skew(2)));
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH, shortPasscode);

        OtpException badSecret = assertThrows(OtpException.class,
                () -> Totp.validateCustom("94287082", "not base32", Instant.ofEpochSecond(59),
                        new Totp.ValidateOpts().digits(Digits.EIGHT).skew(2)));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32, badSecret);

        assertFalse(Totp.validate("1234", SEC_SHA1), "the shortcut drops the error");
    }

    @Test
    void counterUsesFloatDivision() throws OtpException {
        // Go divides the seconds since the epoch by the period as float64 numbers, which loses
        // the last bit of a time this large.
        Instant t = Instant.ofEpochSecond(9007199254740993L);
        String expected = Hotp.generateCodeCustom(SEC_SHA1, 9007199254740992L,
                new Hotp.ValidateOpts().digits(Digits.EIGHT));
        assertEquals("86860690", expected);
        assertEquals(expected, Totp.generateCodeCustom(SEC_SHA1, t,
                new Totp.ValidateOpts().period(1).digits(Digits.EIGHT)));
        assertTrue(Totp.validateCustom(expected, SEC_SHA1, t,
                new Totp.ValidateOpts().period(1).digits(Digits.EIGHT)));
    }

    @Test
    void largePeriods() throws OtpException {
        // A period of 2^63 seconds or more is an unsigned number, so the counter of any time
        // after the epoch is zero.
        String atZero = Hotp.generateCodeCustom(SEC_SHA1, 0,
                new Hotp.ValidateOpts().digits(Digits.EIGHT));
        assertEquals("84755224", atZero);
        assertEquals(atZero, Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(59),
                new Totp.ValidateOpts().period(Long.MIN_VALUE).digits(Digits.EIGHT)));
        assertTrue(Totp.validateCustom(atZero, SEC_SHA1, Instant.ofEpochSecond(59),
                new Totp.ValidateOpts().period(Long.MIN_VALUE).digits(Digits.EIGHT)));

        Key key = Totp.generate(new Totp.GenerateOpts()
                .issuer("Iss")
                .accountName("acct")
                .period(Long.MIN_VALUE)
                .secret("helloworld".getBytes(StandardCharsets.UTF_8)));
        assertEquals("otpauth://totp/Iss:acct?algorithm=SHA1&digits=6&issuer=Iss"
                + "&period=9223372036854775808&secret=NBSWY3DPO5XXE3DE", key.url());
        assertEquals(Long.MIN_VALUE, key.period());
    }

    @Test
    void defaultPeriodAndTruncatedTime() throws OtpException {
        String atCounterOne = Hotp.generateCodeCustom(SEC_SHA1, 1,
                new Hotp.ValidateOpts().digits(Digits.EIGHT));
        assertEquals("94287082", atCounterOne);
        // An unset period is 30 seconds, not 60: the counter of second 59 is one.
        assertEquals(atCounterOne, Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(59),
                new Totp.ValidateOpts().digits(Digits.EIGHT)));
        assertEquals("84755224", Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(59),
                new Totp.ValidateOpts().period(60).digits(Digits.EIGHT)));

        // The time is read as whole seconds, rounded down.
        assertEquals("84755224", Totp.generateCodeCustom(SEC_SHA1,
                Instant.ofEpochSecond(29, 600000000),
                new Totp.ValidateOpts().digits(Digits.EIGHT)));
    }

    @Test
    void validateShortcutAllowsOnePeriodOfSkew() throws OtpException {
        String secret = "qlt6vmy6svfx4bt4rpmisaiyol6hihca";
        Instant previousPeriod = Instant.now().minusSeconds(30);
        String code = Totp.generateCodeCustom(secret, previousPeriod,
                new Totp.ValidateOpts().period(30).digits(Digits.SIX));
        assertTrue(Totp.validate(code, secret), "the passcode of the previous period is accepted");
    }

    @Test
    void generateMissingFields() {
        OtpException missingIssuer = assertThrows(OtpException.class,
                () -> Totp.generate(new Totp.GenerateOpts().accountName("alice@example.com")));
        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER, missingIssuer);

        OtpException missingAccountName = assertThrows(OtpException.class,
                () -> Totp.generate(new Totp.GenerateOpts().issuer("Iss")));
        assertSame(OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME, missingAccountName);
    }

    @Test
    void generateSecretSize() throws OtpException {
        // The default secret size of a TOTP key is twenty bytes.
        Key twenty = Totp.generate(new Totp.GenerateOpts()
                .issuer("Iss")
                .accountName("acct")
                .rand(new ByteArrayInputStream("01234567890123456789".getBytes(StandardCharsets.UTF_8))));
        assertEquals("GAYTEMZUGU3DOOBZGAYTEMZUGU3DOOBZ", twenty.secret());

        // A secret that was handed over is kept, however short it is.
        Key single = Totp.generate(new Totp.GenerateOpts()
                .issuer("Iss")
                .accountName("acct")
                .secret(new byte[]{1})
                .rand(new ByteArrayInputStream(new byte[0])));
        assertEquals("AE", single.secret());
    }
}
