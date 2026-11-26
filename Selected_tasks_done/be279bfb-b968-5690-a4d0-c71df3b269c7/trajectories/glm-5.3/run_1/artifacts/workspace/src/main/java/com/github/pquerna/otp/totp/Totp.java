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
import com.github.pquerna.otp.hotp.Hotp;
import com.github.pquerna.otp.internal.GoStr;
import com.github.pquerna.otp.internal.KeyUrl;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.security.SecureRandom;
import java.time.Instant;

/**
 * One time passcodes with a time based counter, RFC 6238.
 */
public final class Totp {

    private Totp() {
    }

    /**
     * Validates a passcode with six digits, HMAC-SHA-1 and a thirty second
     * period, ignoring any error.
     *
     * @param passcode the passcode to check
     * @param secret the secret, as base32
     * @return whether the passcode is valid
     */
    public static boolean validate(String passcode, String secret) {
        try {
            return validateCustom(passcode, secret, Instant.now(), new ValidateOpts()
                    .period(30).skew(1).digits(Digits.SIX).algorithm(Algorithm.SHA1));
        } catch (OtpException e) {
            return false;
        }
    }

    /**
     * Generates a six digit HMAC-SHA-1 passcode for the current time.
     *
     * @param secret the secret, as base32
     * @param t the time the passcode is valid for
     * @return the passcode
     * @throws OtpException when the secret is not valid base32
     */
    public static String generateCode(String secret, Instant t) throws OtpException {
        return generateCodeCustom(secret, t,
                new ValidateOpts().digits(Digits.SIX).period(30).skew(1).algorithm(Algorithm.SHA1));
    }

    /**
     * Generates a passcode with the given options.
     *
     * @param secret the secret, as base32
     * @param t the time the passcode is valid for
     * @param opts the options to use
     * @return the passcode
     * @throws OtpException when the secret is not valid base32
     */
    public static String generateCodeCustom(String secret, Instant t, Totp.ValidateOpts opts)
            throws OtpException {
        long period = opts.period;
        if (period == 0) {
            period = 30;
        }
        long counter = counter(t.getEpochSecond(), period);
        return Hotp.generateCodeCustom(secret, counter, hotpOpts(opts));
    }

    /**
     * Validates a passcode with the given options, allowing the counters around
     * the current one.
     *
     * @param passcode the passcode to check
     * @param secret the secret, as base32
     * @param t the time the passcode is valid for
     * @param opts the options to use
     * @return whether the passcode is valid
     * @throws OtpException when the passcode has an unexpected length or the
     *         secret is not valid base32
     */
    public static boolean validateCustom(String passcode, String secret, Instant t,
            Totp.ValidateOpts opts) throws OtpException {
        long period = opts.period;
        if (period == 0) {
            period = 30;
        }
        long counter = counter(t.getEpochSecond(), period);
        int skew = opts.skew;
        for (int i = -skew; i <= skew; i++) {
            if (Hotp.validateCustom(passcode, counter + i, secret, hotpOpts(opts))) {
                return true;
            }
        }
        return false;
    }

    /**
     * Returns the counter of a time, as the Go library computes it: the seconds
     * divided by the period in floating point, then cut to an integer.
     */
    private static long counter(long seconds, long period) {
        return (long) ((double) seconds / toUnsignedDouble(period));
    }

    /**
     * Returns a value as Go's float64 conversion of a uint64 does: the whole 64
     * bits are the value, so a negative {@code long} is the large positive
     * number it holds.
     */
    private static double toUnsignedDouble(long value) {
        if (value >= 0) {
            return (double) value;
        }
        return Double.parseDouble(Long.toUnsignedString(value));
    }

    /**
     * Converts the TOTP options to the HOTP options the Go library passes on.
     */
    private static Hotp.ValidateOpts hotpOpts(ValidateOpts opts) {
        return new Hotp.ValidateOpts()
                .digits(opts.digits)
                .algorithm(opts.algorithm)
                .encoder(opts.encoder);
    }

    /**
     * Generates a key with a new random secret.
     *
     * @param opts the options to use
     * @return the new key
     * @throws OtpException when a required option is missing or the source of
     *         randomness fails
     */
    public static Key generate(Totp.GenerateOpts opts) throws OtpException {
        String issuer = opts.issuer == null ? "" : opts.issuer;
        if (issuer.isEmpty()) {
            throw OtpException.ERR_GENERATE_MISSING_ISSUER;
        }
        String accountName = opts.accountName == null ? "" : opts.accountName;
        if (accountName.isEmpty()) {
            throw OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME;
        }
        long period = opts.period;
        if (period == 0) {
            period = 30;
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
        String url = KeyUrl.build("totp", issuer, accountName, secret, digits, algorithm, period, true);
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

        private long period;
        private int skew;
        private Digits digits;
        private Algorithm algorithm;
        private Encoder encoder;

        /**
         * Sets how many seconds a passcode is valid for; an unset period
         * behaves like the Go zero value.
         *
         * @param period the period in seconds
         * @return these options
         */
        public ValidateOpts period(long period) {
            this.period = period;
            return this;
        }

        /**
         * Sets how many counters around the current one a passcode is accepted
         * for.
         *
         * @param skew the number of counters on either side
         * @return these options
         */
        public ValidateOpts skew(int skew) {
            this.skew = skew;
            return this;
        }

        /**
         * Sets the digit count.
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
        private long period;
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
         * Sets how many seconds a passcode is valid for.
         *
         * @param period the period in seconds, thirty when unset
         * @return these options
         */
        public GenerateOpts period(long period) {
            this.period = period;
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
