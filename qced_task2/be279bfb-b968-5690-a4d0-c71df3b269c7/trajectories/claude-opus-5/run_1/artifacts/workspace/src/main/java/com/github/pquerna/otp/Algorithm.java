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

import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;

/**
 * Algorithm represents the hashing function to use in the HMAC operation needed for OTPs.
 */
public enum Algorithm {

    /**
     * SHA1 should be used for compatibility with Google Authenticator.
     *
     * <p>See <a href="https://github.com/pquerna/otp/issues/55">issue 55</a> for additional
     * details.
     */
    SHA1("SHA1", "SHA-1"),

    /** SHA256 as the HMAC hashing function. */
    SHA256("SHA256", "SHA-256"),

    /** SHA512 as the HMAC hashing function. */
    SHA512("SHA512", "SHA-512"),

    /** MD5 as the HMAC hashing function. */
    MD5("MD5", "MD5");

    private final String name;
    private final String digestName;

    Algorithm(String name, String digestName) {
        this.name = name;
        this.digestName = digestName;
    }

    /**
     * Returns a new, unused hash of this algorithm.
     *
     * @return a fresh {@link MessageDigest}, as Go's {@code Algorithm.Hash} returns a fresh
     *     {@code hash.Hash}
     */
    public MessageDigest hash() {
        try {
            return MessageDigest.getInstance(digestName);
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(digestName + " is required of every Java platform", e);
        }
    }

    /** Returns the name of the algorithm, the way the OTP URL spells it. */
    @Override
    public String toString() {
        return name;
    }
}
