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

package com.github.pquerna.otp.internal;

import com.github.pquerna.otp.Algorithm;
import java.security.MessageDigest;

/**
 * The keyed hash of RFC 2104, as Go's {@code crypto/hmac} computes it over an
 * {@link Algorithm}.
 */
public final class GoHmac {

    private static final int INNER_PAD = 0x36;

    private static final int OUTER_PAD = 0x5C;

    private GoHmac() {
    }

    /**
     * Returns the HMAC of a message.
     *
     * @param algorithm the hash to key
     * @param key the key, which may be empty
     * @param message the bytes to authenticate
     * @return the keyed hash of the message
     */
    public static byte[] sum(Algorithm algorithm, byte[] key, byte[] message) {
        int blockSize = blockSize(algorithm);
        byte[] shortened = key.length > blockSize ? algorithm.hash().digest(key) : key;

        byte[] inner = new byte[blockSize];
        byte[] outer = new byte[blockSize];
        for (int i = 0; i < blockSize; i++) {
            byte b = i < shortened.length ? shortened[i] : 0;
            inner[i] = (byte) (b ^ INNER_PAD);
            outer[i] = (byte) (b ^ OUTER_PAD);
        }

        MessageDigest innerHash = algorithm.hash();
        innerHash.update(inner);
        innerHash.update(message);

        MessageDigest outerHash = algorithm.hash();
        outerHash.update(outer);
        outerHash.update(innerHash.digest());
        return outerHash.digest();
    }

    /** Returns the block size in bytes of the hash the algorithm names. */
    private static int blockSize(Algorithm algorithm) {
        return algorithm == Algorithm.SHA512 ? 128 : 64;
    }
}
