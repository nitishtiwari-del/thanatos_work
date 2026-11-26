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

package com.github.pquerna.otp.internal;

import com.github.pquerna.otp.Algorithm;

import java.security.MessageDigest;

/**
 * HMAC as Go's {@code crypto/hmac} computes it, over the hashes of {@link Algorithm}, so that a
 * key of any length is accepted just as it is by Go.
 */
public final class Hmac {

    /** The inner padding of HMAC, as RFC 2104 defines it. */
    private static final byte IPAD = 0x36;

    /** The outer padding of HMAC, as RFC 2104 defines it. */
    private static final byte OPAD = 0x5C;

    private Hmac() {
    }

    /**
     * Returns the HMAC of a message under a key.
     *
     * @param algorithm the algorithm of the hash
     * @param key the key of the HMAC
     * @param message the message to authenticate
     * @return the HMAC
     */
    public static byte[] sum(Algorithm algorithm, byte[] key, byte[] message) {
        int blockSize = blockSize(algorithm);
        byte[] block = new byte[blockSize];
        if (key.length > blockSize) {
            byte[] hashed = algorithm.hash().digest(key);
            System.arraycopy(hashed, 0, block, 0, hashed.length);
        } else {
            System.arraycopy(key, 0, block, 0, key.length);
        }

        byte[] inner = new byte[blockSize];
        byte[] outer = new byte[blockSize];
        for (int i = 0; i < blockSize; i++) {
            inner[i] = (byte) (block[i] ^ IPAD);
            outer[i] = (byte) (block[i] ^ OPAD);
        }

        MessageDigest digest = algorithm.hash();
        digest.update(inner);
        byte[] innerSum = digest.digest(message);

        MessageDigest outerDigest = algorithm.hash();
        outerDigest.update(outer);
        return outerDigest.digest(innerSum);
    }

    /** Returns the block size of a hash, which is what HMAC pads its key to. */
    private static int blockSize(Algorithm algorithm) {
        return algorithm == Algorithm.SHA512 ? 128 : 64;
    }
}
