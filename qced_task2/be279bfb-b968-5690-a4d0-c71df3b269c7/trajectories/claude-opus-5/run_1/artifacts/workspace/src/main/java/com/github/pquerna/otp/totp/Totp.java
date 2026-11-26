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

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.hotp.Hotp;
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.internal.GoStrconv;
import com.github.pquerna.otp.internal.GoStrings;
import com.github.pquerna.otp.internal.GoUrl;
import com.github.pquerna.otp.internal.GoValues;
import com.github.pquerna.otp.internal.Secrets;
import java.io.InputStream;
import java.time.Instant;

/**
 * TOTP, the time based one time passcode of RFC 6238.
 */
public final class Totp {

    /** The number of seconds a passcode is valid for when no period was asked for. */
    private static final long DEFAULT_PERIOD = 30;

    /** The number of secret bytes a new key gets when no size was asked for. */
    private static final int DEFAULT_SECRET_SIZE = 20;

    private Totp() {
    }

    /**
     * Validates a TOTP using the current time. A shortcut for {@link #validateCustom}, it uses a
     * configuration that is compatible with Google-Authenticator and most clients.
     *
     * @param passcode the passcode to check
     * @param secret the base32 secret of the key
     * @return whether the passcode is one of the passcodes of the key around now
     */
    public static boolean validate(String passcode, String secret) {
        try {
            return validateCustom(passcode, secret, Instant.now(),
                    new ValidateOpts()
                            .period(30)
                            .skew(1)
                            .digits(Digits.SIX)
                            .algorithm(Algorithm.SHA1));
        } catch (OtpException invalidInput) {
            // Go's Validate drops the error and reports the passcode as invalid.
            return false;
        }
    }

    /**
     * Creates a TOTP token using the given time. A shortcut for {@link #generateCodeCustom}, it
     * uses a configuration that is compatible with Google-Authenticator and most clients.
     *
     * @param secret the base32 secret of the key
     * @param t the point in time of the passcode
     * @return the passcode
     * @throws OtpException when the secret is not valid base32
     */
    public static String generateCode(String secret, Instant t) throws OtpException {
        return generateCodeCustom(secret, t,
                new ValidateOpts()
                        .period(30)
                        .skew(1)
                        .digits(Digits.SIX)
                        .algorithm(Algorithm.SHA1));
    }

    /**
     * Takes a timepoint and produces a passcode using a secret and the provided opts. Under the
     * hood, this is making an adapted call to {@link Hotp#generateCodeCustom}.
     *
     * @param secret the base32 secret of the key
     * @param t the point in time of the passcode
     * @param opts the period, digits, algorithm and encoder of the passcode
     * @return the passcode
     * @throws OtpException when the secret is not valid base32
     */
    public static String generateCodeCustom(String secret, Instant t, ValidateOpts opts)
            throws OtpException {
        long period = periodOf(opts.period);
        long counter = (long) counterOf(t, period);
        return Hotp.generateCodeCustom(secret, counter, hotpOpts(opts));
    }

    /**
     * Validates a TOTP given a user specified time and custom options. Most users should use
     * {@link #validate} to provide an interpolatable TOTP experience.
     *
     * @param passcode the passcode to check
     * @param secret the base32 secret of the key
     * @param t the point in time the passcode is checked against
     * @param opts the period, skew, digits, algorithm and encoder of the passcode
     * @return whether the passcode is one of the passcodes of the key within the skew
     * @throws OtpException the error the check of a counter reports
     */
    public static boolean validateCustom(
            String passcode, String secret, Instant t, ValidateOpts opts) throws OtpException {
        long period = periodOf(opts.period);
        long counter = (long) counterOf(t, period);

        if (Hotp.validateCustom(passcode, counter, secret, hotpOpts(opts))) {
            return true;
        }
        for (int i = 1; i <= opts.skew; i++) {
            if (Hotp.validateCustom(passcode, counter + i, secret, hotpOpts(opts))
                    || Hotp.validateCustom(passcode, counter - i, secret, hotpOpts(opts))) {
                return true;
            }
        }
        return false;
    }

    /**
     * Generates a new TOTP Key.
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

        long period = periodOf(opts.period);
        int secretSize = opts.secretSize == 0 ? DEFAULT_SECRET_SIZE : opts.secretSize;
        Digits digits = opts.digits == null || opts.digits.value() == 0 ? Digits.SIX : opts.digits;
        Algorithm algorithm = opts.algorithm == null ? Algorithm.SHA1 : opts.algorithm;

        // otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP&issuer=Example
        GoValues values = new GoValues();
        byte[] secret = opts.secret != null && opts.secret.length != 0
                ? opts.secret
                : Secrets.read(opts.rand, secretSize);
        values.set("secret", Base32.encodeNoPadding(secret));
        values.set("issuer", GoStrings.toByteString(opts.issuer));
        values.set("period", GoStrconv.formatUint(period));
        values.set("algorithm", algorithm.toString());
        values.set("digits", digits.toString());

        GoUrl url = GoUrl.of("otpauth", "totp",
                GoStrings.toByteString("/" + opts.issuer + ":" + opts.accountName),
                values.encodeQuery());
        return Key.fromUrl(GoStrings.fromByteString(url.string()));
    }

    /**
     * Returns the counter of a point in time, the way Go divides the seconds since the epoch by
     * the period: as floating point numbers, with the period read as an unsigned number.
     */
    private static double counterOf(Instant t, long period) {
        return Math.floor((double) t.getEpochSecond() / unsignedToDouble(period));
    }

    private static long periodOf(long period) {
        return period == 0 ? DEFAULT_PERIOD : period;
    }

    private static double unsignedToDouble(long value) {
        if (value >= 0) {
            return value;
        }
        return (double) (value >>> 1) * 2.0 + (value & 1);
    }

    private static Hotp.ValidateOpts hotpOpts(ValidateOpts opts) {
        return new Hotp.ValidateOpts()
                .digits(opts.digits)
                .algorithm(opts.algorithm)
                .encoder(opts.encoder);
    }

    /** Options for {@link Totp#validateCustom} and {@link Totp#generateCodeCustom}. */
    public static final class ValidateOpts {

        private long period;
        private int skew;
        private Digits digits;
        private Algorithm algorithm;
        private Encoder encoder;

        /** Creates options that hold the default of every setting. */
        public ValidateOpts() {
        }

        /**
         * Sets the number of seconds a TOTP hash is valid for. Defaults to 30 seconds.
         *
         * @param period the period, as an unsigned number of seconds
         * @return these options
         */
        public ValidateOpts period(long period) {
            this.period = period;
            return this;
        }

        /**
         * Sets the periods before or after the current time to allow. A value of 1 allows up to
         * one period of either side of the specified time. Defaults to 0 allowed skews. Values
         * greater than 1 are likely sketchy.
         *
         * @param skew the number of periods to allow on either side
         * @return these options
         */
        public ValidateOpts skew(int skew) {
            this.skew = skew;
            return this;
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

    /**
     * Options for {@link Totp#generate}. The default values are compatible with
     * Google-Authenticator.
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
         * Sets the number of seconds a TOTP hash is valid for. Defaults to 30 seconds.
         *
         * @param period the period, as an unsigned number of seconds
         * @return these options
         */
        public GenerateOpts period(long period) {
            this.period = period;
            return this;
        }

        /**
         * Sets the size in bytes of the generated secret. Defaults to 20 bytes.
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
         * Sets the reader to use for generating the TOTP key.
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
