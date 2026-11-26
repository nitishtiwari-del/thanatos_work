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

package com.github.pquerna.otp;

import com.github.pquerna.otp.internal.GoException;
import com.github.pquerna.otp.internal.GoNumbers;
import com.github.pquerna.otp.internal.GoString;
import com.github.pquerna.otp.internal.GoUrl;
import com.github.pquerna.otp.internal.QrEncoder;

import java.awt.image.BufferedImage;
import java.util.OptionalLong;

/** Key represents an TOTP or HTOP key. */
public final class Key {

    /** The default rotation time in seconds, per RFC 6238. */
    private static final long DEFAULT_PERIOD = 30;

    private final String original;
    private final GoUrl url;

    private Key(String original, GoUrl url) {
        this.original = original;
        this.url = url;
    }

    /**
     * Creates a new Key from an TOTP or HOTP url.
     *
     * <p>The URL format is documented here:
     * https://github.com/google/google-authenticator/wiki/Key-Uri-Format</p>
     *
     * @param original the URL of the key
     * @return the key
     * @throws OtpException if the URL cannot be parsed
     */
    public static Key fromUrl(String original) throws OtpException {
        String trimmed = GoString.trimSpace(GoString.fromText(original));
        try {
            return new Key(trimmed, GoUrl.parse(trimmed));
        } catch (GoException e) {
            throw new OtpException(GoString.toText(e.getMessage()), e);
        }
    }

    @Override
    public String toString() {
        return GoString.toText(original);
    }

    /**
     * Returns an QR-Code image of the specified width and height, suitable for use by many clients
     * like Google-Authenricator to enroll a user's TOTP/HOTP key.
     *
     * @param width the width of the image in pixels
     * @param height the height of the image in pixels
     * @return the image
     * @throws OtpException if the key does not fit a QR code, or the image is too small for one
     */
    public BufferedImage image(int width, int height) throws OtpException {
        try {
            return QrEncoder.encode(original).scale(width, height);
        } catch (GoException e) {
            throw new OtpException(GoString.toText(e.getMessage()), e);
        }
    }

    /**
     * Returns "hotp" or "totp".
     *
     * @return the type of the key
     */
    public String type() {
        return GoString.toText(url.host());
    }

    /**
     * Returns the name of the issuing organization.
     *
     * @return the issuer, or the empty string if the key has none
     */
    public String issuer() {
        String issuer = url.query().get("issuer");
        if (!issuer.isEmpty()) {
            return GoString.toText(issuer);
        }
        String path = trimPrefix(url.path(), "/");
        int colon = path.indexOf(':');
        if (colon == -1) {
            return "";
        }
        return GoString.toText(path.substring(0, colon));
    }

    /**
     * Returns the name of the user's account.
     *
     * @return the account name
     */
    public String accountName() {
        String path = trimPrefix(url.path(), "/");
        int colon = path.indexOf(':');
        if (colon == -1) {
            return GoString.toText(path);
        }
        return GoString.toText(path.substring(colon + 1));
    }

    /**
     * Returns the opaque secret for this Key.
     *
     * @return the secret
     */
    public String secret() {
        return GoString.toText(url.query().get("secret"));
    }

    /**
     * Returns a tiny int representing the rotation time in seconds.
     *
     * @return the period of the key, or thirty seconds if it has none
     */
    public long period() {
        OptionalLong period = GoNumbers.parseUint64(url.query().get("period"));
        if (period.isPresent()) {
            return period.getAsLong();
        }
        // If no period is defined 30 seconds is the default per (rfc6238)
        return DEFAULT_PERIOD;
    }

    /**
     * Returns a tiny int representing the number of OTP digits.
     *
     * @return the digits of the key, or six digits if it has none
     */
    public Digits digits() {
        OptionalLong digits = GoNumbers.parseUint64(url.query().get("digits"));
        if (digits.isPresent()) {
            return Digits.of(digits.getAsLong());
        }
        // Six is the most common value.
        return Digits.SIX;
    }

    /**
     * Returns the algorithm used or the default (SHA1).
     *
     * @return the algorithm of the key
     */
    public Algorithm algorithm() {
        String algorithm = GoString.toLower(url.query().get("algorithm"));
        return switch (algorithm) {
            case "md5" -> Algorithm.MD5;
            case "sha256" -> Algorithm.SHA256;
            case "sha512" -> Algorithm.SHA512;
            default -> Algorithm.SHA1;
        };
    }

    /**
     * Returns the encoder used or the default ("").
     *
     * @return the encoder of the key
     */
    public Encoder encoder() {
        String encoder = GoString.toLower(url.query().get("encoder"));
        return "steam".equals(encoder) ? Encoder.STEAM : Encoder.DEFAULT;
    }

    /**
     * Returns the OTP URL as a string.
     *
     * @return the URL of the key
     */
    public String url() {
        return GoString.toText(url.string());
    }

    /** Removes a prefix from a string, as {@code strings.TrimPrefix} does. */
    private static String trimPrefix(String s, String prefix) {
        return s.startsWith(prefix) ? s.substring(prefix.length()) : s;
    }
}
