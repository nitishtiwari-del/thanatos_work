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

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.hotp.Hotp;
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.internal.GoException;
import com.github.pquerna.otp.internal.GoNumbers;
import com.github.pquerna.otp.internal.GoString;
import com.github.pquerna.otp.internal.GoUrl;
import com.github.pquerna.otp.internal.QueryValues;
import com.github.pquerna.otp.internal.Random;

import java.io.InputStream;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;

/** TOTP passcodes, the time based one time passcodes of RFC 6238. */
public final class Totp {

    /** The number of seconds a TOTP hash is valid for by default. */
    private static final long DEFAULT_PERIOD = 30;

    private Totp() {
    }

    /**
     * Validate a TOTP using the current time. A shortcut for {@link #validateCustom}, Validate
     * uses a configuration that is compatible with Google-Authenticator and most clients.
     *
     * @param passcode the passcode to validate
     * @param secret the secret of the key, in base32
     * @return whether the passcode is valid
     */
    public static boolean validate(String passcode, String secret) {
        try {
            return validateCustom(passcode, secret, Instant.now(), new ValidateOpts()
                    .period(DEFAULT_PERIOD)
                    .skew(1)
                    .digits(Digits.SIX)
                    .algorithm(Algorithm.SHA1));
        } catch (OtpException e) {
            // Validate drops the error of ValidateCustom, which only an unusable passcode or
            // secret can produce, and reports that the passcode is not valid.
            return false;
        }
    }

    /**
     * GenerateCode creates a TOTP token using the current time. A shortcut for
     * {@link #generateCodeCustom}, GenerateCode uses a configuration that is compatible with
     * Google-Authenticator and most clients.
     *
     * @param secret the secret of the key, in base32
     * @param t the time of the passcode
     * @return the passcode
     * @throws OtpException if the secret is not valid base32
     */
    public static String generateCode(String secret, Instant t) throws OtpException {
        return generateCodeCustom(secret, t, new ValidateOpts()
                .period(DEFAULT_PERIOD)
                .skew(1)
                .digits(Digits.SIX)
                .algorithm(Algorithm.SHA1));
    }

    /** ValidateOpts provides options for {@link #validateCustom}. */
    public static final class ValidateOpts {

        private long period;
        private int skew;
        private Digits digits = Digits.of(0);
        private Algorithm algorithm = Algorithm.SHA1;
        private Encoder encoder = Encoder.DEFAULT;

        /** Creates options that are all left at the values Go starts them with. */
        public ValidateOpts() {
        }

        /**
         * Sets the number of seconds a TOTP hash is valid for. Defaults to 30 seconds.
         *
         * @param period the period in seconds, as unsigned 64 bits
         * @return these options
         */
        public ValidateOpts period(long period) {
            this.period = period;
            return this;
        }

        /**
         * Sets the periods before or after the current time to allow. Value of 1 allows up to
         * Period of either side of the specified time. Defaults to 0 allowed skews. Values greater
         * than 1 are likely sketchy.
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
         * @param digits the digits of the passcode
         * @return these options
         */
        public ValidateOpts digits(Digits digits) {
            this.digits = digits;
            return this;
        }

        /**
         * Sets the algorithm to use for HMAC. Defaults to SHA1.
         *
         * @param algorithm the algorithm of the HMAC
         * @return these options
         */
        public ValidateOpts algorithm(Algorithm algorithm) {
            this.algorithm = algorithm;
            return this;
        }

        /**
         * Sets the encoder to use for output code.
         *
         * @param encoder the encoder of the passcode
         * @return these options
         */
        public ValidateOpts encoder(Encoder encoder) {
            this.encoder = encoder;
            return this;
        }

        /** Returns the options of the HOTP passcode these options stand for. */
        private Hotp.ValidateOpts hotp() {
            return new Hotp.ValidateOpts().digits(digits).algorithm(algorithm).encoder(encoder);
        }
    }

    /**
     * Takes a timepoint and produces a passcode using a secret and the provided opts. (Under the
     * hood, this is making an adapted call to {@link Hotp#generateCodeCustom}.)
     *
     * @param secret the secret of the key, in base32
     * @param t the time of the passcode
     * @param opts the options of the passcode
     * @return the passcode
     * @throws OtpException if the secret is not valid base32
     */
    public static String generateCodeCustom(String secret, Instant t, ValidateOpts opts)
            throws OtpException {
        long period = opts.period == 0 ? DEFAULT_PERIOD : opts.period;
        long counter = (long) Math.floor(
                (double) t.getEpochSecond() / GoNumbers.unsignedToDouble(period));
        return Hotp.generateCodeCustom(secret, counter, opts.hotp());
    }

    /**
     * Validates a TOTP given a user specified time and custom options. Most users should use
     * {@link #validate} to provide an interpolatable TOTP experience.
     *
     * @param passcode the passcode to validate
     * @param secret the secret of the key, in base32
     * @param t the time of the passcode
     * @param opts the options of the passcode
     * @return whether the passcode is valid
     * @throws OtpException if the passcode has an unexpected length, or the secret is not valid
     *     base32
     */
    public static boolean validateCustom(String passcode, String secret, Instant t,
            ValidateOpts opts) throws OtpException {
        long period = opts.period == 0 ? DEFAULT_PERIOD : opts.period;

        List<Long> counters = new ArrayList<>();
        long counter = (long) Math.floor(
                (double) t.getEpochSecond() / GoNumbers.unsignedToDouble(period));

        counters.add(counter);
        for (int i = 1; i <= opts.skew; i++) {
            counters.add(counter + i);
            counters.add(counter - i);
        }

        for (long candidate : counters) {
            if (Hotp.validateCustom(passcode, candidate, secret, opts.hotp())) {
                return true;
            }
        }

        return false;
    }

    /**
     * GenerateOpts provides options for {@link #generate}. The default values are compatible with
     * Google-Authenticator.
     */
    public static final class GenerateOpts {

        private String issuer = "";
        private String accountName = "";
        private long period;
        private int secretSize;
        private byte[] secret = new byte[0];
        private Digits digits = Digits.of(0);
        private Algorithm algorithm = Algorithm.SHA1;
        private InputStream rand;

        /** Creates options that are all left at the values Go starts them with. */
        public GenerateOpts() {
        }

        /**
         * Sets the name of the issuing Organization/Company.
         *
         * @param issuer the name of the issuer
         * @return these options
         */
        public GenerateOpts issuer(String issuer) {
            this.issuer = issuer;
            return this;
        }

        /**
         * Sets the name of the User's Account (eg, email address).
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
         * @param period the period in seconds, as unsigned 64 bits
         * @return these options
         */
        public GenerateOpts period(long period) {
            this.period = period;
            return this;
        }

        /**
         * Sets the size in bytes of the generated Secret. Defaults to 20 bytes.
         *
         * @param secretSize the size of the secret in bytes
         * @return these options
         */
        public GenerateOpts secretSize(int secretSize) {
            this.secretSize = secretSize;
            return this;
        }

        /**
         * Sets the secret to store. Defaults to a randomly generated secret of SecretSize. You
         * should generally leave this empty.
         *
         * @param secret the secret of the key
         * @return these options
         */
        public GenerateOpts secret(byte[] secret) {
            this.secret = secret;
            return this;
        }

        /**
         * Sets the digits to request. Defaults to 6.
         *
         * @param digits the digits of the passcodes
         * @return these options
         */
        public GenerateOpts digits(Digits digits) {
            this.digits = digits;
            return this;
        }

        /**
         * Sets the algorithm to use for HMAC. Defaults to SHA1.
         *
         * @param algorithm the algorithm of the HMAC
         * @return these options
         */
        public GenerateOpts algorithm(Algorithm algorithm) {
            this.algorithm = algorithm;
            return this;
        }

        /**
         * Sets the reader to use for generating TOTP Key.
         *
         * @param rand the reader of the random secret
         * @return these options
         */
        public GenerateOpts rand(InputStream rand) {
            this.rand = rand;
            return this;
        }
    }

    /**
     * Generate a new TOTP Key.
     *
     * @param opts the options of the key
     * @return the key
     * @throws OtpException if an option is missing, or the secret cannot be read
     */
    public static Key generate(GenerateOpts opts) throws OtpException {
        // url encode the Issuer/AccountName
        if (opts.issuer.isEmpty()) {
            throw OtpException.ERR_GENERATE_MISSING_ISSUER;
        }

        if (opts.accountName.isEmpty()) {
            throw OtpException.ERR_GENERATE_MISSING_ACCOUNT_NAME;
        }

        long period = opts.period == 0 ? DEFAULT_PERIOD : opts.period;
        int secretSize = opts.secretSize == 0 ? 20 : opts.secretSize;
        Digits digits = opts.digits.value() == 0 ? Digits.SIX : opts.digits;

        // otpauth://totp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP&issuer=Example

        String issuer = GoString.fromText(opts.issuer);
        QueryValues values = new QueryValues();
        if (opts.secret.length != 0) {
            values.set("secret", Base32.encodeNoPadding(opts.secret));
        } else {
            byte[] secret;
            try {
                secret = Random.read(opts.rand, secretSize);
            } catch (GoException e) {
                throw new OtpException(GoString.toText(e.getMessage()), e);
            }
            values.set("secret", Base32.encodeNoPadding(secret));
        }

        values.set("issuer", issuer);
        values.set("period", GoNumbers.formatUint64(period));
        values.set("algorithm", opts.algorithm.toString());
        values.set("digits", digits.toString());

        GoUrl url = GoUrl.of("otpauth", "totp",
                "/" + issuer + ":" + GoString.fromText(opts.accountName), values.encode());

        return Key.fromUrl(GoString.toText(url.string()));
    }
}
