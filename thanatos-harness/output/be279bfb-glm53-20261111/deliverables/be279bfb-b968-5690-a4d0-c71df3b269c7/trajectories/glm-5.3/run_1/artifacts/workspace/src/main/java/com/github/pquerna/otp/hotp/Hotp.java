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
import com.github.pquerna.otp.internal.KeyUrl;
import com.github.pquerna.otp.internal.Otp;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.security.SecureRandom;

/**
 * One time passcodes with a plain counter, RFC 4226.
 */
public final class Hotp {

    private Hotp() {
    }

    /**
     * Validates a passcode with six digits and HMAC-SHA-1, ignoring any error.
     *
     * @param passcode the passcode to check
     * @param counter the counter the passcode was made for
     * @param secret the secret, as base32
     * @return whether the passcode is valid
     */
    public static boolean validate(String passcode, long counter, String secret) {
        try {
            return validateCustom(passcode, counter, secret,
                    new ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
        } catch (OtpException e) {
            return false;
        }
    }

    /**
     * Generates a six digit HMAC-SHA-1 passcode.
     *
     * @param secret the secret, as base32
     * @param counter the counter to make the passcode for
     * @return the passcode
     * @throws OtpException when the secret is not valid base32
     */
    public static String generateCode(String secret, long counter) throws OtpException {
        return generateCodeCustom(secret, counter,
                new ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
    }

    /**
     * Generates a passcode with the given options.
     *
     * @param secret the secret, as base32
     * @param counter the counter to make the passcode for
     * @param opts the options to use
     * @return the passcode
     * @throws OtpException when the secret is not valid base32
     */
    public static String generateCodeCustom(String secret, long counter, Hotp.ValidateOpts opts)
            throws OtpException {
        Digits digits = opts.digits == null ? Digits.of(0) : opts.digits;
        // The Go library normalizes an unset digit count before it formats.
        if (digits.value() == 0) {
            digits = Digits.SIX;
        }
        byte[] secretBytes;
        try {
            secretBytes = Otp.decodeSecret(secret);
        } catch (IllegalArgumentException e) {
            throw OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32;
        }
        long value = Otp.calculate(secretBytes, counter,
                opts.algorithm == null ? Algorithm.SHA1 : opts.algorithm);
        return Otp.format(value, digits, opts.encoder == null ? Encoder.DEFAULT : opts.encoder);
    }

    /**
     * Validates a passcode with the given options.
     *
     * @param passcode the passcode to check
     * @param counter the counter the passcode was made for
     * @param secret the secret, as base32
     * @param opts the options to use
     * @return whether the passcode is valid
     * @throws OtpException when the passcode has an unexpected length or the
     *         secret is not valid base32
     */
    public static boolean validateCustom(String passcode, long counter, String secret,
            Hotp.ValidateOpts opts) throws OtpException {
        Digits digits = opts.digits == null ? Digits.of(0) : opts.digits;
        passcode = com.github.pquerna.otp.internal.GoStr.trimSpace(passcode);
        byte[] passcodeBytes = passcode.getBytes(StandardCharsets.UTF_8);
        if (passcodeBytes.length != digits.value()) {
            throw OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH;
        }
        byte[] secretBytes;
        try {
            secretBytes = Otp.decodeSecret(secret);
        } catch (IllegalArgumentException e) {
            throw OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32;
        }
        long value = Otp.calculate(secretBytes, counter,
                opts.algorithm == null ? Algorithm.SHA1 : opts.algorithm);
        String expected = Otp.format(value, digits,
                opts.encoder == null ? Encoder.DEFAULT : opts.encoder);
        return Otp.constantTimeEquals(passcode, expected);
    }

    /**
     * Generates a key with a new random secret.
     *
     * @param opts the options to use
     * @return the new key
     * @throws OtpException when a required option is missing or the source of
     *         randomness fails
     */
    public static Key generate(Hotp.GenerateOpts opts) throws OtpException {
        String issuer = opts.issuer == null ? "" : opts.issuer;
        if (issuer.isEmpty()) {
            throw OtpException.ERR_GENERATE_MISSING_ISSUER;
        }
        String accountName = opts.accountName == null ? "" : opts.accountName;
        if (accountName.isEmpty()) {
            throw OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME;
        }
        Digits digits = opts.digits == null ? Digits.of(0) : opts.digits;
        if (digits.value() == 0) {
            digits = Digits.SIX;
        }
        Algorithm algorithm = opts.algorithm == null ? Algorithm.SHA1 : opts.algorithm;
        int secretSize = opts.secretSize;
        if (secretSize == 0) {
            secretSize = 20;
        }
        InputStream rand = opts.rand == null ? new SecureRandomInputStream() : opts.rand;
        byte[] secret = opts.secret == null ? new byte[0] : opts.secret;
        if (secret.length == 0) {
            secret = new byte[secretSize];
            try {
                int n = 0;
                while (n < secret.length) {
                    int r = rand.read(secret, n, secret.length - n);
                    if (r < 0) {
                        throw new OtpException(n == 0 ? "EOF" : "unexpected EOF");
                    }
                    n += r;
                }
            } catch (IOException e) {
                throw new OtpException(e.getMessage(), e);
            }
        }
        String url = KeyUrl.build("hotp", issuer, accountName, secret, digits, algorithm, 0, false);
        return Key.fromUrl(url);
    }

    /**
     * A source of randomness that never blocks, as Go's {@code rand.Reader}.
     */
    static final class SecureRandomInputStream extends InputStream {
        private final SecureRandom random = new SecureRandom();

        @Override
        public int read(byte[] b, int off, int len) {
            byte[] buf = new byte[len];
            random.nextBytes(buf);
            System.arraycopy(buf, 0, b, off, len);
            return len;
        }

        @Override
        public int read() {
            return random.nextInt() & 0xff;
        }
    }

    /**
     * The options a passcode is generated or validated with.
     */
    public static final class ValidateOpts {

        private Digits digits;
        private Algorithm algorithm;
        private Encoder encoder;

        /**
         * Sets the digit count; an unset count behaves like the Go zero value.
         *
         * @param digits the digit count
         * @return these options
         */
        public ValidateOpts digits(Digits digits) {
            this.digits = digits;
            return this;
        }

        /**
         * Sets the digest.
         *
         * @param algorithm the digest
         * @return these options
         */
        public ValidateOpts algorithm(Algorithm algorithm) {
            this.algorithm = algorithm;
            return this;
        }

        /**
         * Sets the encoder.
         *
         * @param encoder the encoder
         * @return these options
         */
        public ValidateOpts encoder(Encoder encoder) {
            this.encoder = encoder;
            return this;
        }
    }

    /**
     * The options a key is generated with.
     */
    public static final class GenerateOpts {

        private String issuer;
        private String accountName;
        private int secretSize;
        private byte[] secret;
        private Digits digits;
        private Algorithm algorithm;
        private InputStream rand;

        /**
         * Sets the issuer, which is required.
         *
         * @param issuer the issuer, for example {@code Example.com}
         * @return these options
         */
        public GenerateOpts issuer(String issuer) {
            this.issuer = issuer;
            return this;
        }

        /**
         * Sets the account name, which is required.
         *
         * @param accountName the account name, for example {@code alice@example.com}
         * @return these options
         */
        public GenerateOpts accountName(String accountName) {
            this.accountName = accountName;
            return this;
        }

        /**
         * Sets how many bytes of secret to read from the source of randomness.
         *
         * @param secretSize the number of bytes, twenty when unset
         * @return these options
         */
        public GenerateOpts secretSize(int secretSize) {
            this.secretSize = secretSize;
            return this;
        }

        /**
         * Sets the secret to store; an unset or empty secret is replaced by
         * random bytes.
         *
         * @param secret the secret
         * @return these options
         */
        public GenerateOpts secret(byte[] secret) {
            this.secret = secret;
            return this;
        }

        /**
         * Sets the digit count of the key.
         *
         * @param digits the digit count
         * @return these options
         */
        public GenerateOpts digits(Digits digits) {
            this.digits = digits;
            return this;
        }

        /**
         * Sets the digest of the key.
         *
         * @param algorithm the digest
         * @return these options
         */
        public GenerateOpts algorithm(Algorithm algorithm) {
            this.algorithm = algorithm;
            return this;
        }

        /**
         * Sets the source of randomness; an unset source is a secure one.
         *
         * @param rand the source to read the secret from
         * @return these options
         */
        public GenerateOpts rand(InputStream rand) {
            this.rand = rand;
            return this;
        }
    }
}
