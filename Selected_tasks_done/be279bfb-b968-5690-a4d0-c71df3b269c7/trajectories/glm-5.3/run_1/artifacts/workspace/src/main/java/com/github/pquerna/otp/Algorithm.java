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

import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;

/**
 * The digest used to calculate a one time passcode.
 */
public enum Algorithm {

    /**
     * HMAC-SHA-1, the value required by RFC 4226 and RFC 6238.
     */
    SHA1("SHA1", "SHA-1"),

    /**
     * HMAC-SHA-256.
     */
    SHA256("SHA256", "SHA-256"),

    /**
     * HMAC-SHA-512.
     */
    SHA512("SHA512", "SHA-512"),

    /**
     * HMAC-MD5.
     */
    MD5("MD5", "MD5");

    private final String name;
    private final String jcaName;

    Algorithm(String name, String jcaName) {
        this.name = name;
        this.jcaName = jcaName;
    }

    /**
     * Returns the name of the algorithm, as used in an otpauth URL.
     *
     * @return the algorithm name, for example {@code "SHA1"}
     */
    @Override
    public String toString() {
        return this.name;
    }

    /**
     * Returns a new digest for this algorithm.
     *
     * @return a fresh {@link java.security.MessageDigest} instance
     */
    public MessageDigest hash() {
        try {
            return MessageDigest.getInstance(this.jcaName);
        } catch (NoSuchAlgorithmException e) {
            // Every JRE is required to provide SHA-1, SHA-256, SHA-512 and MD5.
            throw new IllegalStateException("unsupported digest: " + this.jcaName, e);
        }
    }
}
