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

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Encoder;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.internal.GoException;
import com.github.pquerna.otp.internal.GoString;
import com.github.pquerna.otp.internal.GoUrl;
import com.github.pquerna.otp.internal.Hmac;
import com.github.pquerna.otp.internal.QueryValues;
import com.github.pquerna.otp.internal.Random;

import java.io.InputStream;

/** HOTP passcodes, the counter based one time passcodes of RFC 4226. */
public final class Hotp {

    /** The character set used by Steam Guard codes. */
    private static final char[] STEAM_ALPHABET = {
            '2', '3', '4', '5', '6', '7', '8', '9', 'B', 'C',
            'D', 'F', 'G', 'H', 'J', 'K', 'M', 'N', 'P', 'Q',
            'R', 'T', 'V', 'W', 'X', 'Y',
    };

    private Hotp() {
    }

    /**
     * Validate a HOTP passcode given a counter and secret. This is a shortcut for
     * {@link #validateCustom}, with parameters that are compataible with Google-Authenticator.
     *
     * @param passcode the passcode to validate
     * @param counter the counter of the passcode, as unsigned 64 bits
     * @param secret the secret of the key, in base32
     * @return whether the passcode is valid
     */
    public static boolean validate(String passcode, long counter, String secret) {
        try {
            return validateCustom(passcode, counter, secret,
                    new ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
        } catch (OtpException e) {
            // Validate drops the error of ValidateCustom, which only an unusable passcode or
            // secret can produce, and reports that the passcode is not valid.
            return false;
        }
    }

    /** ValidateOpts provides options for {@link #validateCustom}. */
    public static final class ValidateOpts {

        private Digits digits = Digits.of(0);
        private Algorithm algorithm = Algorithm.SHA1;
        private Encoder encoder = Encoder.DEFAULT;

        /** Creates options that are all left at the values Go starts them with. */
        public ValidateOpts() {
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
    }

    /**
     * GenerateCode creates a HOTP passcode given a counter and secret. This is a shortcut for
     * {@link #generateCodeCustom}, with parameters that are compataible with
     * Google-Authenticator.
     *
     * @param secret the secret of the key, in base32
     * @param counter the counter of the passcode, as unsigned 64 bits
     * @return the passcode
     * @throws OtpException if the secret is not valid base32
     */
    public static String generateCode(String secret, long counter) throws OtpException {
        return generateCodeCustom(secret, counter,
                new ValidateOpts().digits(Digits.SIX).algorithm(Algorithm.SHA1));
    }

    /**
     * Uses a counter and secret value and options struct to create a passcode.
     *
     * @param secret the secret of the key, in base32
     * @param counter the counter of the passcode, as unsigned 64 bits
     * @param opts the options of the passcode
     * @return the passcode
     * @throws OtpException if the secret is not valid base32
     */
    public static String generateCodeCustom(String secret, long counter, ValidateOpts opts)
            throws OtpException {
        // Set default value
        Digits digits = opts.digits.value() == 0 ? Digits.SIX : opts.digits;

        // As noted in issue #10 and #17 this adds support for TOTP secrets that are missing their
        // padding.
        String trimmed = GoString.trimSpace(GoString.fromText(secret));
        int n = trimmed.length() % 8;
        if (n != 0) {
            trimmed = trimmed + "=".repeat(8 - n);
        }

        // As noted in issue #24 Google has started producing base32 in lower case, but the
        // StdEncoding (and the RFC), expect a dictionary of only upper case letters.
        trimmed = GoString.toUpper(trimmed);

        byte[] secretBytes;
        try {
            secretBytes = Base32.decodeGoString(trimmed, true);
        } catch (IllegalArgumentException e) {
            // Whatever is wrong with the secret, the caller is told the one error Go reports
            // here, which it shares between all of its callers.
            throw OtpException.ERR_VALIDATE_SECRET_INVALID_BASE32;
        }

        byte[] buf = new byte[8];
        for (int i = 0; i < 8; i++) {
            buf[i] = (byte) (counter >>> (56 - 8 * i));
        }
        byte[] sum = Hmac.sum(opts.algorithm, secretBytes, buf);

        // "Dynamic truncation" in RFC 4226
        // http://tools.ietf.org/html/rfc4226#section-5.4
        int offset = sum[sum.length - 1] & 0xF;
        long value = ((sum[offset] & 0x7F) << 24)
                | ((sum[offset + 1] & 0xFF) << 16)
                | ((sum[offset + 2] & 0xFF) << 8)
                | (sum[offset + 3] & 0xFF);

        long length = digits.value();
        if (opts.encoder == Encoder.STEAM) {
            StringBuilder passcode = new StringBuilder();
            long radix = STEAM_ALPHABET.length;
            for (long i = 0; i < length; i++) {
                long digit = value % radix;
                value /= radix;
                passcode.append(STEAM_ALPHABET[(int) digit]);
            }
            return passcode.toString();
        }
        int mod = (int) (value % powerOfTen(length));
        return digits.format(mod);
    }

    /** Returns ten to the power of an exponent, as {@code math.Pow10} does. */
    private static long powerOfTen(long exponent) {
        if (exponent < 0) {
            return 0;
        }
        return (long) Math.pow(10, exponent);
    }

    /**
     * Validates an HOTP with customizable options. Most users should use {@link #validate}.
     *
     * @param passcode the passcode to validate
     * @param counter the counter of the passcode, as unsigned 64 bits
     * @param secret the secret of the key, in base32
     * @param opts the options of the passcode
     * @return whether the passcode is valid
     * @throws OtpException if the passcode has an unexpected length, or the secret is not valid
     *     base32
     */
    public static boolean validateCustom(String passcode, long counter, String secret,
            ValidateOpts opts) throws OtpException {
        String trimmed = GoString.trimSpace(GoString.fromText(passcode));

        if (trimmed.length() != opts.digits.value()) {
            throw OtpException.ERR_VALIDATE_INPUT_INVALID_LENGTH;
        }

        String otpstr = generateCodeCustom(secret, counter, opts);

        return constantTimeEquals(GoString.fromText(otpstr), trimmed);
    }

    /**
     * Compares two byte strings in constant time, as {@code subtle.ConstantTimeCompare} does.
     */
    private static boolean constantTimeEquals(String left, String right) {
        if (left.length() != right.length()) {
            return false;
        }
        int difference = 0;
        for (int i = 0; i < left.length(); i++) {
            difference |= left.charAt(i) ^ right.charAt(i);
        }
        return difference == 0;
    }

    /** GenerateOpts provides options for {@link #generate}. */
    public static final class GenerateOpts {

        private String issuer = "";
        private String accountName = "";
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
         * Sets the size in size of the generated Secret. Defaults to 10 bytes.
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
         * Sets the reader to use for generating HOTP Key.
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
     * Creates a new HOTP Key.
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

        int secretSize = opts.secretSize == 0 ? 10 : opts.secretSize;
        Digits digits = opts.digits.value() == 0 ? Digits.SIX : opts.digits;

        // otpauth://hotp/Example:alice@google.com?secret=JBSWY3DPEHPK3PXP&issuer=Example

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
        values.set("algorithm", opts.algorithm.toString());
        values.set("digits", digits.toString());

        GoUrl url = GoUrl.of("otpauth", "hotp",
                "/" + issuer + ":" + GoString.fromText(opts.accountName), values.encode());

        return Key.fromUrl(GoString.toText(url.string()));
    }
}
