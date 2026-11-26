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

package com.github.pquerna.otp;

import com.github.pquerna.otp.internal.GoStrconv;
import com.github.pquerna.otp.internal.GoStrings;
import com.github.pquerna.otp.internal.GoUrl;
import com.github.pquerna.otp.internal.GoValues;
import com.github.pquerna.otp.internal.Qr;
import java.awt.image.BufferedImage;

/**
 * Key represents a TOTP or HOTP key.
 */
public final class Key {

    private final String orig;
    private final GoUrl url;

    private Key(String orig, GoUrl url) {
        this.orig = orig;
        this.url = url;
    }

    /**
     * Creates a new Key from a TOTP or HOTP url.
     *
     * <p>The URL format is documented
     * <a href="https://github.com/google/google-authenticator/wiki/Key-Uri-Format">here</a>.
     *
     * @param orig the OTP URL; leading and trailing white space is removed
     * @return the key the URL describes
     * @throws OtpException when the URL cannot be parsed
     */
    public static Key fromUrl(String orig) throws OtpException {
        String s = GoStrings.trimSpace(orig);
        return new Key(s, GoUrl.parse(GoStrings.toByteString(s)));
    }

    /** Returns the URL the key was created from. */
    @Override
    public String toString() {
        return orig;
    }

    /**
     * Returns a QR-Code image of the specified width and height, suitable for use by many clients
     * like Google-Authenticator to enroll a user's TOTP/HOTP key.
     *
     * @param width the width of the image in pixels
     * @param height the height of the image in pixels
     * @return the QR code, with a sample of zero for its dark pixels
     * @throws OtpException when the key does not fit into a QR code, or the image is too small to
     *     hold one
     */
    public BufferedImage image(int width, int height) throws OtpException {
        return Qr.image(orig, width, height);
    }

    /**
     * Returns "hotp" or "totp".
     *
     * @return the type of the key, which is the host of its URL
     */
    public String type() {
        return GoStrings.fromByteString(url.host());
    }

    /**
     * Returns the name of the issuing organization.
     *
     * @return the issuer parameter of the URL, or the label in front of the colon of its path
     */
    public String issuer() {
        String issuer = query().get("issuer");
        if (!issuer.isEmpty()) {
            return GoStrings.fromByteString(issuer);
        }

        String label = labelBytes();
        int colon = label.indexOf(':');
        if (colon == -1) {
            return "";
        }
        return GoStrings.fromByteString(label.substring(0, colon));
    }

    /**
     * Returns the name of the user's account.
     *
     * @return the part of the label of the URL behind the colon
     */
    public String accountName() {
        String label = labelBytes();
        int colon = label.indexOf(':');
        if (colon == -1) {
            return GoStrings.fromByteString(label);
        }
        return GoStrings.fromByteString(label.substring(colon + 1));
    }

    /**
     * Returns the opaque secret for this Key.
     *
     * @return the base32 secret of the URL
     */
    public String secret() {
        return GoStrings.fromByteString(query().get("secret"));
    }

    /**
     * Returns a tiny int representing the rotation time in seconds.
     *
     * @return the period, keeping all 64 bits of Go's unsigned integer
     */
    public long period() {
        Long period = GoStrconv.parseUint(query().get("period"));
        if (period != null) {
            return period;
        }
        // If no period is defined 30 seconds is the default per (rfc6238)
        return 30;
    }

    /**
     * Returns a tiny int representing the number of OTP digits.
     *
     * @return the digits parameter of the URL, or six when it is absent or invalid
     */
    public Digits digits() {
        Long digits = GoStrconv.parseUint(query().get("digits"));
        if (digits != null) {
            return Digits.of(digits);
        }
        // Six is the most common value.
        return Digits.SIX;
    }

    /**
     * Returns the algorithm used or the default (SHA1).
     *
     * @return the algorithm parameter of the URL, matched without regard to case
     */
    public Algorithm algorithm() {
        switch (lowerCaseParameter("algorithm")) {
            case "md5":
                return Algorithm.MD5;
            case "sha256":
                return Algorithm.SHA256;
            case "sha512":
                return Algorithm.SHA512;
            default:
                return Algorithm.SHA1;
        }
    }

    /**
     * Returns the encoder used or the default ("").
     *
     * @return the encoder parameter of the URL, matched without regard to case
     */
    public Encoder encoder() {
        if ("steam".equals(lowerCaseParameter("encoder"))) {
            return Encoder.STEAM;
        }
        return Encoder.DEFAULT;
    }

    /**
     * Returns the OTP URL as a string.
     *
     * @return the URL, printed the way Go's net/url prints it
     */
    public String url() {
        return GoStrings.fromByteString(url.string());
    }

    /** Returns the path of the URL without its leading slash, as a byte string. */
    private String labelBytes() {
        String path = url.path();
        return path.startsWith("/") ? path.substring(1) : path;
    }

    private String lowerCaseParameter(String name) {
        return GoStrings.toLower(GoStrings.fromByteString(query().get(name)));
    }

    private GoValues query() {
        return url.query();
    }
}
