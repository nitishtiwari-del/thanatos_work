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

package com.github.pquerna.otp;

import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.internal.GoStr;
import com.github.pquerna.otp.internal.GoUri;
import com.github.pquerna.otp.internal.QrImage;

import java.awt.image.BufferedImage;

/**
 * A one time passcode key: the secret and every parameter an application needs
 * to generate passcodes for it, taken from an {@code otpauth://} URL.
 */
public final class Key {

    private final String orig;
    private final GoUri url;

    private Key(String orig, GoUri url) {
        this.orig = orig;
        this.url = url;
    }

    /**
     * Creates a key from an {@code otpauth://} URL.
     *
     * @param url the URL of the key
     * @return the key
     * @throws OtpException when the URL is malformed, with Go's error text
     */
    public static Key fromUrl(String url) throws OtpException {
        try {
            GoUri parsed = GoUri.parse(url);
            return new Key(parsed.trimmedURL(), parsed);
        } catch (GoUri.ParseException e) {
            throw new OtpException(e.getMessage());
        }
    }

    /**
     * Returns the URL the key was created from, with surrounding white space
     * removed.
     *
     * @return the URL
     */
    @Override
    public String toString() {
        return this.orig;
    }

    /**
     * Returns the URL of the key, as Go's {@code url.URL.String} writes it.
     *
     * @return the URL
     */
    public String url() {
        return this.url.string();
    }

    /**
     * Renders the key as a QR code image that an application can scan.
     *
     * @param width the width of the image in pixels
     * @param height the height of the image in pixels
     * @return the image
     * @throws OtpException when the key cannot be encoded, with Go's error text
     */
    public BufferedImage image(int width, int height) throws OtpException {
        return QrImage.image(this.orig, width, height);
    }

    /**
     * Returns the kind of key, {@code totp} or {@code hotp}: the host of the
     * URL.
     *
     * @return the kind of key
     */
    public String type() {
        return this.url.hostString();
    }

    /**
     * Returns the issuer of the key: the {@code issuer} query value when there
     * is one, otherwise the issuer part of the label in the URL path.
     *
     * @return the issuer
     */
    public String issuer() {
        String issuer = this.url.queryGet("issuer");
        if (!issuer.isEmpty()) {
            return issuer;
        }
        String label = label();
        int colon = label.indexOf(':');
        if (colon < 0) {
            return "";
        }
        return label.substring(0, colon);
    }

    /**
     * Returns the account name of the key: the account part of the label in the
     * URL path.
     *
     * @return the account name
     */
    public String accountName() {
        String label = label();
        int colon = label.indexOf(':');
        if (colon < 0) {
            return label;
        }
        return label.substring(colon + 1);
    }

    /**
     * Returns the label in the URL path, without its leading slash.
     *
     * @return the label
     */
    private String label() {
        String path = this.url.pathString();
        if (path.startsWith("/")) {
            return path.substring(1);
        }
        return path;
    }

    /**
     * Returns the secret of the key, as base32.
     *
     * @return the secret
     */
    public String secret() {
        return this.url.queryGet("secret");
    }

    /**
     * Returns how many seconds a passcode is valid for, thirty when the URL has
     * no usable {@code period} value.
     *
     * @return the period in seconds
     */
    public long period() {
        return parseUnsigned(this.url.queryGet("period"), 30);
    }

    /**
     * Returns how many characters a passcode has, six when the URL has no usable
     * {@code digits} value.
     *
     * @return the digit count
     */
    public Digits digits() {
        return Digits.of(parseUnsigned(this.url.queryGet("digits"), 6));
    }

    /**
     * Returns the digest of the key, SHA-1 when the URL has no usable
     * {@code algorithm} value.
     *
     * @return the digest
     */
    public Algorithm algorithm() {
        String algorithm = this.url.queryGet("algorithm");
        for (Algorithm value : Algorithm.values()) {
            if (value.toString().equalsIgnoreCase(algorithm)) {
                return value;
            }
        }
        return Algorithm.SHA1;
    }

    /**
     * Returns the encoder of the key, the digit encoder unless the URL asks for
     * the Steam one.
     *
     * @return the encoder
     */
    public Encoder encoder() {
        if (Encoder.STEAM.toString().equalsIgnoreCase(this.url.queryGet("encoder"))) {
            return Encoder.STEAM;
        }
        return Encoder.DEFAULT;
    }

    /**
     * Parses an unsigned decimal number as Go's {@code strconv.ParseUint}
     * does: a sign is not allowed, and a value outside the unsigned range
     * fails.
     *
     * @param s the text to parse
     * @param fallback the value to use when the text cannot be parsed
     * @return the parsed value, with the same bits as the Go result
     */
    private static long parseUnsigned(String s, long fallback) {
        if (s.isEmpty()) {
            return fallback;
        }
        if (s.charAt(0) < '0' || s.charAt(0) > '9') {
            return fallback;
        }
        for (int i = 1; i < s.length(); i++) {
            char c = s.charAt(i);
            if (c < '0' || c > '9') {
                return fallback;
            }
        }
        try {
            return Long.parseUnsignedLong(s, 10);
        } catch (NumberFormatException e) {
            return fallback;
        }
    }
}
