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

package com.github.pquerna.otp.internal;

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;

/**
 * The {@code otpauth://} URL the HOTP and TOTP generators build, escaped the way
 * the Go generators escape it.
 */
public final class KeyUrl {

    private KeyUrl() {
    }

    /**
     * Builds the URL of a generated key.
     *
     * @param type the kind of key, {@code totp} or {@code hotp}
     * @param issuer the issuer
     * @param accountName the account name
     * @param secret the secret, as raw bytes
     * @param digits the digit count
     * @param algorithm the digest
     * @param period the period in seconds
     * @param withPeriod whether the URL has a period value
     * @return the URL
     */
    public static String build(String type, String issuer, String accountName, byte[] secret,
            Digits digits, Algorithm algorithm, long period, boolean withPeriod) {
        StringBuilder sb = new StringBuilder();
        sb.append("otpauth://").append(type).append('/');
        sb.append(GoUri.escapePath(issuer + ":" + accountName));
        sb.append("?algorithm=").append(GoUri.escapePathSegment(algorithm.toString()));
        sb.append("&digits=").append(GoUri.escapePathSegment(digits.toString()));
        sb.append("&issuer=").append(GoUri.escapePathSegment(issuer));
        if (withPeriod) {
            sb.append("&period=").append(GoUri.escapePathSegment(Long.toUnsignedString(period)));
        }
        sb.append("&secret=").append(GoUri.escapePathSegment(Base32.encodeNoPadding(secret)));
        return sb.toString();
    }
}
