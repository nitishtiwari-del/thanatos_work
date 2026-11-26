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

import java.io.IOException;
import java.io.InputStream;
import java.security.SecureRandom;

/** The secret of a new key, read the way Go's {@code io.ReadFull} reads it. */
public final class Random {

    /** The source Go's {@code crypto/rand.Reader} stands for. */
    private static final SecureRandom SECURE_RANDOM = new SecureRandom();

    private Random() {
    }

    /**
     * Reads exactly as many bytes as asked for.
     *
     * @param reader the reader to read from, or null for a secure random source
     * @param size the number of bytes to read
     * @return the bytes
     * @throws GoException if the reader fails or ends early
     */
    public static byte[] read(InputStream reader, int size) throws GoException {
        byte[] buffer = new byte[size];
        if (reader == null) {
            SECURE_RANDOM.nextBytes(buffer);
            return buffer;
        }
        int read = 0;
        while (read < size) {
            int count;
            try {
                count = reader.read(buffer, read, size - read);
            } catch (IOException e) {
                throw new GoException(GoString.fromText(String.valueOf(e.getMessage())));
            }
            if (count < 0) {
                // The reader is at its end: io.ReadFull tells a reader that gave nothing at all
                // from one that stopped in the middle of the buffer.
                throw new GoException(read == 0 ? "EOF" : "unexpected EOF");
            }
            read += count;
        }
        return buffer;
    }
}
