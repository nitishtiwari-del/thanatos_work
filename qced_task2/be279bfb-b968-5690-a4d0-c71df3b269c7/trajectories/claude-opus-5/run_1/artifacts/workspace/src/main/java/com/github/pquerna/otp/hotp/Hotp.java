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

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.internal.GoHmac;
import com.github.pquerna.otp.internal.GoStrings;
import com.github.pquerna.otp.internal.GoUrl;
import com.github.pquerna.otp.internal.GoValues;
import com.github.pquerna.otp.internal.Secrets;
import java.io.InputStream;
import java.nio.ByteBuffer;

/**
 * HOTP, the counter based one time passcode of RFC 4226.
 */
public final class Hotp {

    /** The character set used by Steam Guard codes. */
    private static final String STEAM_ALPHABET = "23456789BCDFGHJKMNPQRTVWXY";

    /** The number of secret bytes a new key gets when no size was asked for. */
    private static final int DEFAULT_SECRET_SIZE = 10;

    private Hotp() {
    }

    /**
     * Validates a HOTP passcode given a counter and secret. This is a shortcut for
     * {@link #validateCustom}, with parameters that are compatible with Google-Authenticator.
     *
     * @param passcode the passcode to check
     * @param counter the counter of the passcode, as an unsigned 64 bit number
     * @param secret the base32 secret of the key
     * @return whether the passcode is the one the key produces
     */
    public static boolean validate(String passcode, long counter, String secret) {
        try {
            return validateCustom(passcode, counter, secret,
                    new ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
        } catch (OtpException invalidInput) {
            // Go's Validate drops the error and reports the passcode as invalid.
            return false;
        }
    }

    /**
     * Creates a HOTP passcode given a counter and secret. This is a shortcut for
     * {@link #generateCodeCustom}, with parameters that are compatible with
     * Google-Authenticator.
     *
     * @param secret the base32 secret of the key
     * @param counter the counter of the passcode, as an unsigned 64 bit number
     * @return the passcode
     * @throws OtpException when the secret is not valid base32
     */
    public static String generateCode(String secret, long counter) throws OtpException {
        return generateCodeCustom(secret, counter,
                new ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
    }

    /**
     * Uses a counter and secret value and options struct to create a passcode.
     *
     * @param secret the base32 secret of the key, which may miss its padding and be in lower case
     * @param counter the counter of the passcode, as an unsigned 64 bit number
     * @param opts the digits, algorithm and encoder of the passcode
     * @return the passcode
     * @throws OtpException {@link OtpException#ERR_VALIDATE_SECRET_INVALID_BASE32} when the secret
     *     is not valid base32
     */
    public static String generateCodeCustom(String secret, long counter, ValidateOpts opts)
            throws OtpException {
        Digits digits = withDefault(opts.digits);
        byte[] secretBytes = decodeSecret(secret);

        byte[] sum = GoHmac.sum(algorithmOf(opts.algorithm), secretBytes,
                ByteBuffer.allocate(Long.BYTES).putLong(counter).array());

        // "Dynamic truncation" in RFC 4226, http://tools.ietf.org/html/rfc4226#section-5.4
        int offset = sum[sum.length - 1] & 0xF;
        long value = ((sum[offset] & 0x7F) << 24)
                | ((sum[offset + 1] & 0xFF) << 16)
                | ((sum[offset + 2] & 0xFF) << 8)
                | (sum[offset + 3] & 0xFF);

        int length = digits.length();
        if (opts.encoder == Encoder.STEAM) {
            StringBuilder passcode = new StringBuilder(Math.max(length, 0));
            long remaining = value;
            for (int i = 0; i < length; i++) {
                passcode.append(STEAM_ALPHABET.charAt((int) (remaining % STEAM_ALPHABET.length())));
                remaining /= STEAM_ALPHABET.length();
            }
            return passcode.toString();
        }
        return digits.format((int) (value % (long) Math.pow(10, length)));
    }

    /**
     * Validates an HOTP with customizable options. Most users should use {@link #validate}.
     *
     * @param passcode the passcode to check; leading and trailing white space is removed
     * @param counter the counter of the passcode, as an unsigned 64 bit number
     * @param secret the base32 secret of the key
     * @param opts the digits, algorithm and encoder of the passcode
     * @return whether the passcode is the one the key produces
     * @throws OtpException {@link OtpException#ERR_VALIDATE_INPUT_INVALID_LENGTH} when the
     *     passcode is not as long as the digits ask for, or the error of the code generation
     */
    public static boolean validateCustom(
            String passcode, long counter, String secret, ValidateOpts opts) throws OtpException {
        String trimmed = GoStrings.trimSpace(passcode);

        if (GoStrings.byteLength(trimmed) != lengthOf(opts.digits)) {
            throw OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH;
        }

        String expected = generateCodeCustom(secret, counter, opts);
        return constantTimeEquals(GoStrings.bytes(expected), GoStrings.bytes(trimmed));
    }

    /**
     * Creates a new HOTP Key.
     *
     * @param opts the issuer, account name and parameters of the new key
     * @return the new key
     * @throws OtpException {@link OtpException#ERR_GENERATE_MISSING_ISSUER} or
     *     {@link OtpException#ERR_GENERATE_MISSING_ACCOUNT_NAME} when those are not set, or the
     *     error of the source the secret is read from
     */
    public static Key generate(GenerateOpts opts) throws OtpException {
        if (opts.issuer == null || opts.issuer.isEmpty()) {
            throw OtpException.ERR_GENERATE_MISSING_ISSUER;
        }
        if (opts.accountName == null || opts.accountName.isEmpty()) {
            throw OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME;
        }

        int secretSize = opts.secretSize == 0 ? DEFAULT_SECRET_SIZE : opts.secretSize;
        Digits digits = withDefault(opts.digits);
        Algorithm algorithm = algorithmOf(opts.algorithm);

        // otpauth://hotp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP&issuer=Example
        GoValues values = new GoValues();
        byte[] secret = opts.secret != null && opts.secret.length != 0
                ? opts.secret
                : Secrets.read(opts.rand, secretSize);
        values.set("secret", Base32.encodeNoPadding(secret));
        values.set("issuer", GoStrings.toByteString(opts.issuer));
        values.set("algorithm", algorithm.toString());
        values.set("digits", digits.toString());

        GoUrl url = GoUrl.of("otpauth", "hotp",
                GoStrings.toByteString("/" + opts.issuer + ":" + opts.accountName),
                values.encodeQuery());
        return Key.fromUrl(GoStrings.fromByteString(url.string()));
    }

    /**
     * Decodes the secret of a key, as lenient as the Go library is about its padding and its case.
     */
    private static byte[] decodeSecret(String secret) throws OtpException {
        // As noted in issue #10 and #17 this adds support for TOTP secrets that are missing their
        // padding.
        String padded = GoStrings.trimSpace(secret);
        int n = GoStrings.byteLength(padded) % 8;
        if (n != 0) {
            padded = padded + "=".repeat(8 - n);
        }

        // As noted in issue #24 Google has started producing base32 in lower case, but the
        // standard encoding (and the RFC) expect a dictionary of only upper case letters.
        padded = GoStrings.toUpper(padded);

        try {
            return Base32.decode(padded);
        } catch (IllegalArgumentException notBase32) {
            // Whatever is wrong with the secret, callers are told about it with the one shared
            // error the Go library reports, so that they can compare it by identity.
            throw OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32;
        }
    }

    private static Digits withDefault(Digits digits) {
        return digits == null || digits.value() == 0 ? Digits.SIX : digits;
    }

    private static int lengthOf(Digits digits) {
        return digits == null ? 0 : digits.length();
    }

    private static Algorithm algorithmOf(Algorithm algorithm) {
        return algorithm == null ? Algorithm.SHA1 : algorithm;
    }

    private static boolean constantTimeEquals(byte[] expected, byte[] actual) {
        if (expected.length != actual.length) {
            return false;
        }
        int difference = 0;
        for (int i = 0; i < expected.length; i++) {
            difference |= expected[i] ^ actual[i];
        }
        return difference == 0;
    }

    /** Options for {@link Hotp#validateCustom} and {@link Hotp#generateCodeCustom}. */
    public static final class ValidateOpts {

        private Digits digits;
        private Algorithm algorithm;
        private Encoder encoder;

        /** Creates options that hold the default of every setting. */
        public ValidateOpts() {
        }

        /**
         * Sets the digits as part of the input. Defaults to 6.
         *
         * @param digits the number of digits of the passcode
         * @return these options
         */
        public ValidateOpts digits(Digits digits) {
            this.digits = digits;
            return this;
        }

        /**
         * Sets the algorithm to use for HMAC. Defaults to SHA1.
         *
         * @param algorithm the hash of the HMAC
         * @return these options
         */
        public ValidateOpts algorithm(Algorithm algorithm) {
            this.algorithm = algorithm;
            return this;
        }

        /**
         * Sets the encoder to use for the output code.
         *
         * @param encoder the encoder of the passcode
         * @return these options
         */
        public ValidateOpts encoder(Encoder encoder) {
            this.encoder = encoder;
            return this;
        }
    }

    /** Options for {@link Hotp#generate}. */
    public static final class GenerateOpts {

        private String issuer;
        private String accountName;
        private int secretSize;
        private byte[] secret;
        private Digits digits;
        private Algorithm algorithm;
        private InputStream rand;

        /** Creates options that hold the default of every setting. */
        public GenerateOpts() {
        }

        /**
         * Sets the name of the issuing organization or company.
         *
         * @param issuer the name of the issuer
         * @return these options
         */
        public GenerateOpts issuer(String issuer) {
            this.issuer = issuer;
            return this;
        }

        /**
         * Sets the name of the user's account, an email address for example.
         *
         * @param accountName the name of the account
         * @return these options
         */
        public GenerateOpts accountName(String accountName) {
            this.accountName = accountName;
            return this;
        }

        /**
         * Sets the size in bytes of the generated secret. Defaults to 10 bytes.
         *
         * @param secretSize the number of bytes of the secret
         * @return these options
         */
        public GenerateOpts secretSize(int secretSize) {
            this.secretSize = secretSize;
            return this;
        }

        /**
         * Sets the secret to store. Defaults to a randomly generated secret of the secret size.
         * You should generally leave this empty.
         *
         * @param secret the bytes of the secret
         * @return these options
         */
        public GenerateOpts secret(byte[] secret) {
            this.secret = secret;
            return this;
        }

        /**
         * Sets the digits to request. Defaults to 6.
         *
         * @param digits the number of digits of the passcode
         * @return these options
         */
        public GenerateOpts digits(Digits digits) {
            this.digits = digits;
            return this;
        }

        /**
         * Sets the algorithm to use for HMAC. Defaults to SHA1.
         *
         * @param algorithm the hash of the HMAC
         * @return these options
         */
        public GenerateOpts algorithm(Algorithm algorithm) {
            this.algorithm = algorithm;
            return this;
        }

        /**
         * Sets the reader to use for generating the HOTP key.
         *
         * @param rand the source of the secret, or {@code null} for a secure one
         * @return these options
         */
        public GenerateOpts rand(InputStream rand) {
            this.rand = rand;
            return this;
        }
    }
}
