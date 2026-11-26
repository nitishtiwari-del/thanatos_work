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

package com.github.pquerna.otp.totp;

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
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.time.Instant;

import javax.crypto.spec.SecretKeySpec;

/** Tests of the time based passcodes of RFC 6238. */
class TotpTest {

    /** A case of the test matrix: a time, the passcode it gives and how. */
    private record Tc(long ts, String totp, Algorithm mode, String secret) {
    }

    private static final String SEC_SHA1 =
            Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

    private static final String SEC_SHA256 = Base32.encode(
            "12345678901234567890123456789012".getBytes(StandardCharsets.UTF_8));

    private static final String SEC_SHA512 = Base32.encode(
            ("1234567890123456789012345678901234567890123456789012345678901234")
                    .getBytes(StandardCharsets.UTF_8));

    private static final Tc[] RFC_MATRIX_TCS = {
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
            new Tc(20000000000L, "47863826", Algorithm.SHA512, SEC_SHA512),
    };

    /**
     * Test vectors from http://tools.ietf.org/html/rfc6238#appendix-B
     *
     * <p>NOTE -- the test vectors are documented as having the SAME secret -- this is WRONG --
     * they have a variable secret depending upon the hmac algorithm:
     * http://www.rfc-editor.org/errata_search.php?rfc=6238 this only took a few hours of head/desk
     * interaction to figure out.</p>
     */
    @Test
    void validateRFCMatrix() throws Exception {
        for (Tc tx : RFC_MATRIX_TCS) {
            boolean valid = Totp.validateCustom(tx.totp(), tx.secret(),
                    Instant.ofEpochSecond(tx.ts()), opts(Digits.EIGHT, tx.mode()));
            assertTrue(valid, "unexpected totp failure totp=" + tx.totp() + " mode=" + tx.mode()
                    + " ts=" + tx.ts());
        }

        // without a skew, only the period of the passcode itself is accepted
        assertFalse(Totp.validateCustom("94287082", SEC_SHA1, Instant.ofEpochSecond(29),
                opts(Digits.EIGHT, Algorithm.SHA1)));
        assertFalse(Totp.validateCustom("94287082", SEC_SHA256, Instant.ofEpochSecond(59),
                opts(Digits.EIGHT, Algorithm.SHA1)), "the secret of another digest");

        // the length of the passcode is checked before anything else, and the error of a counter
        // of the window ends the whole validation
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH,
                assertThrows(OtpException.class, () -> Totp.validateCustom("9428708", SEC_SHA1,
                        Instant.ofEpochSecond(59), opts(Digits.EIGHT, Algorithm.SHA1))));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32,
                assertThrows(OtpException.class, () -> Totp.validateCustom("94287082", "foo",
                        Instant.ofEpochSecond(59), opts(Digits.EIGHT, Algorithm.SHA1))));

        // the shortcut asks for six digits of SHA1, a period of thirty seconds and a skew of one
        Instant when = Instant.now();
        String now = Totp.generateCode(SEC_SHA1, when);
        assertEquals(6, now.length());
        assertTrue(Totp.validate(now, SEC_SHA1));
        assertTrue(Totp.validate(Totp.generateCode(SEC_SHA1, when.plusSeconds(30)), SEC_SHA1),
                "the shortcut allows a skew of one period");
        assertFalse(Totp.validate(Totp.generateCode(SEC_SHA1, when.minusSeconds(90)), SEC_SHA1),
                "three periods ago is outside the window of the shortcut");
        assertFalse(Totp.validate("94287082", SEC_SHA1), "the shortcut wants six digits");
        assertFalse(Totp.validate(now, "foo"), "an unusable secret is not valid");
    }

    @Test
    void generateRFCTCs() throws Exception {
        for (Tc tx : RFC_MATRIX_TCS) {
            String passcode = Totp.generateCodeCustom(tx.secret(),
                    Instant.ofEpochSecond(tx.ts()), opts(Digits.EIGHT, tx.mode()));
            assertEquals(tx.totp(), passcode);
        }

        // the time is counted in whole periods of seconds, and the rest of an instant is ignored
        assertEquals(Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(30),
                opts(Digits.EIGHT, Algorithm.SHA1)),
                Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(59, 999999999),
                        opts(Digits.EIGHT, Algorithm.SHA1)));
        assertNotEquals(Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(29),
                opts(Digits.EIGHT, Algorithm.SHA1)),
                Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(30),
                        opts(Digits.EIGHT, Algorithm.SHA1)));
        assertEquals("94287082", Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(59, 1),
                opts(Digits.EIGHT, Algorithm.SHA1)));

        // a period of its own, and a period that was never set, which is thirty seconds
        Totp.ValidateOpts thirty = opts(Digits.EIGHT, Algorithm.SHA1);
        thirty.period(30);
        assertEquals("94287082", Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(59),
                thirty));
        Totp.ValidateOpts sixty = opts(Digits.EIGHT, Algorithm.SHA1);
        sixty.period(60);
        assertEquals(independentCode(SEC_SHA1, 59, 60, Algorithm.SHA1, 8),
                Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(59), sixty));
        Totp.ValidateOpts second = opts(Digits.EIGHT, Algorithm.SHA1);
        second.period(1);
        assertEquals(independentCode(SEC_SHA1, 1234567890L, 1, Algorithm.SHA1, 8),
                Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(1234567890L), second));

        // a period of all ones is an unsigned number large enough to hold any time in one period
        Totp.ValidateOpts huge = opts(Digits.EIGHT, Algorithm.SHA1);
        huge.period(-1L);
        assertEquals(independentCode(SEC_SHA1, 0, 1, Algorithm.SHA1, 8),
                Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(59), huge),
                "the counter of a period of 2^64-1 is zero");

        // the codes of every digest, period and length, against an independent implementation
        for (Algorithm algorithm : new Algorithm[] {Algorithm.SHA1, Algorithm.SHA256,
                Algorithm.SHA512}) {
            for (long period : new long[] {1, 7, 30, 90, 3600}) {
                for (int length : new int[] {6, 7, 8}) {
                    Totp.ValidateOpts custom = opts(Digits.of(length), algorithm);
                    custom.period(period);
                    for (long ts : new long[] {0, 1, 59, 1234567890L, 2000000000L}) {
                        assertEquals(independentCode(SEC_SHA1, ts, period, algorithm, length),
                                Totp.generateCodeCustom(SEC_SHA1, Instant.ofEpochSecond(ts),
                                        custom),
                                "algorithm=" + algorithm + " period=" + period
                                        + " digits=" + length + " ts=" + ts);
                    }
                }
            }
        }

        // the shortcut asks for six digits of SHA1 and a period of thirty seconds
        assertEquals("287082", Totp.generateCode(SEC_SHA1, Instant.ofEpochSecond(59)));
    }

    @Test
    void validateSkew() throws Exception {
        String secSha1 = Base32.encode("12345678901234567890".getBytes(StandardCharsets.UTF_8));

        Tc[] tests = {
                new Tc(29, "94287082", Algorithm.SHA1, secSha1),
                new Tc(59, "94287082", Algorithm.SHA1, secSha1),
                new Tc(61, "94287082", Algorithm.SHA1, secSha1),
        };

        for (Tc tx : tests) {
            Totp.ValidateOpts skewed = opts(Digits.EIGHT, tx.mode());
            skewed.skew(1);
            boolean valid = Totp.validateCustom(tx.totp(), tx.secret(),
                    Instant.ofEpochSecond(tx.ts()), skewed);
            assertTrue(valid, "unexpected totp failure totp=" + tx.totp() + " mode=" + tx.mode()
                    + " ts=" + tx.ts());
        }

        // a skew of one period reaches one period in either direction and no further
        Totp.ValidateOpts one = opts(Digits.EIGHT, Algorithm.SHA1);
        one.skew(1);
        String later = Totp.generateCodeCustom(secSha1, Instant.ofEpochSecond(120),
                opts(Digits.EIGHT, Algorithm.SHA1));
        assertTrue(Totp.validateCustom(later, secSha1, Instant.ofEpochSecond(90), one),
                "a passcode of one period later is inside the window");
        assertFalse(Totp.validateCustom(later, secSha1, Instant.ofEpochSecond(59), one),
                "a passcode of three periods later is outside the window");
        assertFalse(Totp.validateCustom("94287082", secSha1, Instant.ofEpochSecond(91), one),
                "two periods later is outside the window");
        assertTrue(Totp.validateCustom("94287082", secSha1, Instant.ofEpochSecond(90 - 1), one));

        // a window of two periods reaches further
        Totp.ValidateOpts two = opts(Digits.EIGHT, Algorithm.SHA1);
        two.skew(2);
        assertTrue(Totp.validateCustom("94287082", secSha1, Instant.ofEpochSecond(0), two));
        assertTrue(Totp.validateCustom("94287082", secSha1, Instant.ofEpochSecond(119), two));
        assertFalse(Totp.validateCustom("94287082", secSha1, Instant.ofEpochSecond(120), two));

        // the window of a period of its own
        Totp.ValidateOpts minute = opts(Digits.EIGHT, Algorithm.SHA1);
        minute.skew(1);
        minute.period(60);
        String code = Totp.generateCodeCustom(secSha1, Instant.ofEpochSecond(3600), minute);
        assertTrue(Totp.validateCustom(code, secSha1, Instant.ofEpochSecond(3600 + 59), minute));
        assertTrue(Totp.validateCustom(code, secSha1, Instant.ofEpochSecond(3600 - 1), minute));
        assertFalse(Totp.validateCustom(code, secSha1, Instant.ofEpochSecond(3600 + 120),
                minute));

        // the errors of the window are the errors of the passcode and the secret
        assertSame(OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH,
                assertThrows(OtpException.class, () -> Totp.validateCustom("9428708", secSha1,
                        Instant.ofEpochSecond(59), one)));
        assertSame(OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32,
                assertThrows(OtpException.class, () -> Totp.validateCustom("94287082", "foo!",
                        Instant.ofEpochSecond(59), one)));
    }

    @Test
    void generate() throws Exception {
        Key k = Totp.generate(generateOpts("SnakeOil", "alice@example.com"));
        assertEquals("SnakeOil", k.issuer(), "Extracting Issuer");
        assertEquals("alice@example.com", k.accountName(), "Extracting Account Name");
        assertEquals(32, k.secret().length(), "Secret is 32 bytes long as base32.");

        k = Totp.generate(generateOpts("Snake Oil", "alice@example.com"));
        assertTrue(k.toString().contains("issuer=Snake%20Oil"), k.toString());

        Totp.GenerateOpts larger = generateOpts("SnakeOil", "alice@example.com");
        larger.secretSize(20);
        k = Totp.generate(larger);
        assertEquals(32, k.secret().length(), "Secret is 32 bytes long as base32.");

        Totp.GenerateOpts odd = generateOpts("SnakeOil", "alice@example.com");
        // anything that is not divisible by 5, really
        odd.secretSize(13);
        k = Totp.generate(odd);
        assertFalse(k.secret().contains("="), "Secret has no escaped characters.");

        Totp.GenerateOpts given = generateOpts("SnakeOil", "alice@example.com");
        given.secret("helloworld".getBytes(StandardCharsets.UTF_8));
        k = Totp.generate(given);
        byte[] sec = Base32.decodeNoPadding(k.secret());
        assertArrayEquals("helloworld".getBytes(StandardCharsets.UTF_8), sec,
                "Specified Secret was not kept");

        assertSame(OtpException.ERR_GENERATE_MISSING_ISSUER,
                assertThrows(OtpException.class,
                        () -> Totp.generate(generateOpts("", "alice@example.com"))));
        assertSame(OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME,
                assertThrows(OtpException.class,
                        () -> Totp.generate(generateOpts("Foobar, Inc", ""))));

        // the URL of a key, which carries the period a TOTP key rotates with
        assertEquals("otpauth://totp/Snake%20Oil:alice@example.com"
                + "?algorithm=SHA1&digits=6&issuer=Snake%20Oil&period=30"
                + "&secret=NBSWY3DPO5XXE3DE", Totp.generate(spaced()).url());
        assertEquals(30, Totp.generate(spaced()).period());

        Totp.GenerateOpts custom = generateOpts("Snake Oil", "alice@example.com");
        custom.secret("helloworld".getBytes(StandardCharsets.UTF_8));
        custom.period(-1L);
        custom.digits(Digits.EIGHT);
        custom.algorithm(Algorithm.SHA512);
        Key unsigned = Totp.generate(custom);
        assertEquals("otpauth://totp/Snake%20Oil:alice@example.com"
                + "?algorithm=SHA512&digits=8&issuer=Snake%20Oil"
                + "&period=18446744073709551615&secret=NBSWY3DPO5XXE3DE", unsigned.url(),
                "a period of all ones is written as an unsigned number");
        assertEquals(-1L, unsigned.period());
        assertEquals(Digits.EIGHT, unsigned.digits());

        // the secret is read from the reader, and its failures are passed on
        Totp.GenerateOpts read = generateOpts("SnakeOil", "alice@example.com");
        read.rand(new ByteArrayInputStream(new byte[20]));
        assertEquals("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", Totp.generate(read).secret());
        Totp.GenerateOpts short_ = generateOpts("SnakeOil", "alice@example.com");
        short_.rand(new ByteArrayInputStream(new byte[19]));
        assertEquals("unexpected EOF",
                assertThrows(OtpException.class, () -> Totp.generate(short_)).getMessage());
        Totp.GenerateOpts none = generateOpts("SnakeOil", "alice@example.com");
        none.rand(new ByteArrayInputStream(new byte[0]));
        assertEquals("EOF",
                assertThrows(OtpException.class, () -> Totp.generate(none)).getMessage());

        assertNotEquals(Totp.generate(generateOpts("SnakeOil", "alice@example.com")).secret(),
                Totp.generate(generateOpts("SnakeOil", "alice@example.com")).secret(),
                "the secret is random");

        Key usable = Totp.generate(generateOpts("SnakeOil", "alice@example.com"));
        assertEquals("totp", usable.type());
        assertTrue(Totp.validate(Totp.generateCode(usable.secret(), Instant.now()),
                usable.secret()));
    }

    @Test
    void googleLowerCaseSecret() throws Exception {
        Key w = Key.fromUrl("otpauth://totp/Google%3Afoo%40example.com"
                + "?secret=qlt6vmy6svfx4bt4rpmisaiyol6hihca&issuer=Google");
        String sec = w.secret();
        assertEquals("qlt6vmy6svfx4bt4rpmisaiyol6hihca", sec);

        Instant n = Instant.now();
        String code = Totp.generateCode(w.secret(), n);

        boolean valid = Totp.validate(code, w.secret());
        assertTrue(valid);

        // the code of a lower case secret is the code of the upper case one
        assertEquals(Totp.generateCode(w.secret().toUpperCase(java.util.Locale.ROOT), n), code);
        assertEquals("Google", w.issuer());
        assertEquals("foo@example.com", w.accountName());
    }

    @Test
    void steamSecret() throws Exception {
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

        boolean valid = Totp.validateCustom(code, w.secret(), n, opts);
        assertTrue(valid);

        // a Steam code is written in the alphabet of Steam Guard, and only there
        for (int i = 0; i < code.length(); i++) {
            assertTrue("23456789BCDFGHJKMNPQRTVWXY".indexOf(code.charAt(i)) >= 0,
                    "the code " + code + " is written in the alphabet of Steam Guard");
        }
        assertNotEquals(Totp.generateCodeCustom(w.secret(), n,
                new Totp.ValidateOpts().period(w.period()).digits(w.digits())), code,
                "the encoder of Steam writes another code than the default one");
        assertEquals("username steam", w.issuer());
        assertEquals("username", w.accountName());
    }

    /** Returns options for a passcode of the given digits and digest. */
    private static Totp.ValidateOpts opts(Digits digits, Algorithm algorithm) {
        return new Totp.ValidateOpts().digits(digits).algorithm(algorithm);
    }

    /** Returns options for a new key of an issuer and an account. */
    private static Totp.GenerateOpts generateOpts(String issuer, String accountName) {
        return new Totp.GenerateOpts().issuer(issuer).accountName(accountName);
    }

    /** Returns options for a new key with a spelled out secret and a space in its issuer. */
    private static Totp.GenerateOpts spaced() {
        return generateOpts("Snake Oil", "alice@example.com")
                .secret("helloworld".getBytes(StandardCharsets.UTF_8));
    }

    /**
     * Returns the passcode of a time as java-otp builds it, which is an implementation of
     * RFC 6238 this library has nothing to do with.
     */
    private static String independentCode(String secret, long ts, long period,
            Algorithm algorithm, int length) throws Exception {
        String name = switch (algorithm) {
            case SHA256 -> TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA256;
            case SHA512 -> TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA512;
            default -> TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA1;
        };
        TimeBasedOneTimePasswordGenerator generator =
                new TimeBasedOneTimePasswordGenerator(Duration.ofSeconds(period), length, name);
        int code = generator.generateOneTimePassword(
                new SecretKeySpec(Base32.decode(secret), "RAW"), Instant.ofEpochSecond(ts));
        StringBuilder text = new StringBuilder(Integer.toString(code));
        while (text.length() < length) {
            text.insert(0, '0');
        }
        return text.toString();
    }
}
