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

import com.github.pquerna.otp.OtpException;
import java.io.IOException;
import java.io.InputStream;
import java.security.SecureRandom;

/**
 * The secret of a new key, read from the source of randomness a caller chose.
 */
public final class Secrets {

    private static final SecureRandom SECURE_RANDOM = new SecureRandom();

    private Secrets() {
    }

    /**
     * Reads the bytes of a secret.
     *
     * @param rand the source to read from, or {@code null} for a cryptographically secure one, as
     *     Go reads from {@code crypto/rand.Reader}
     * @param size the number of bytes to read
     * @return the secret
     * @throws OtpException when the source ends early or cannot be read, with the text of the
     *     error Go's {@code io.ReadFull} reports
     */
    public static byte[] read(InputStream rand, int size) throws OtpException {
        byte[] secret = new byte[size];
        if (rand == null) {
            SECURE_RANDOM.nextBytes(secret);
            return secret;
        }

        int read = 0;
        while (read < size) {
            int count;
            try {
                count = rand.read(secret, read, size - read);
            } catch (IOException e) {
                throw new OtpException(e.getMessage(), e);
            }
            if (count < 0) {
                throw new OtpException(read == 0 ? "EOF" : "unexpected EOF");
            }
            read += count;
        }
        return secret;
    }
}
