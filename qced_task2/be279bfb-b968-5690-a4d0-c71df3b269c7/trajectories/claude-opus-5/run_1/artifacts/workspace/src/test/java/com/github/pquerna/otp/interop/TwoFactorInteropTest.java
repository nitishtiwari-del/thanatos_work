/*
 *  Copyright 2018 Paul Querna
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

package com.github.pquerna.otp.interop;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.eatthepath.otp.TimeBasedOneTimePasswordGenerator;
import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.totp.Totp;
import java.security.InvalidKeyException;
import java.time.Duration;
import java.time.Instant;
import javax.crypto.spec.SecretKeySpec;
import org.junit.jupiter.api.Test;

/**
 * Checks the passcodes of this library against the independent implementation of
 * {@code com.eatthepath:java-otp}.
 */
class TwoFactorInteropTest {

    @Test
    void twoFactor() throws OtpException, InvalidKeyException {
        Key key = Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com")
                .accountName("alice@example.com")
                .algorithm(Algorithm.SHA512));
        assertNotNull(key);
        assertEquals("Example.com:alice@example.com", key.issuer() + ":" + key.accountName());

        TimeBasedOneTimePasswordGenerator generator = new TimeBasedOneTimePasswordGenerator(
                Duration.ofSeconds(30), 6, TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA512);
        SecretKeySpec secret = new SecretKeySpec(Base32.decodeNoPadding(key.secret()), "RAW");

        Instant now = Instant.now();
        String code = generator.generateOneTimePasswordString(secret, now);
        assertEquals(6, code.length());

        boolean valid = Totp.validateCustom(code, key.secret(), now,
                new Totp.ValidateOpts()
                        .period(30)
                        .skew(1)
                        .digits(Digits.SIX)
                        .algorithm(Algorithm.SHA512));
        assertTrue(valid);

        // The same passcode of a different key is rejected.
        Key other = Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com")
                .accountName("bob@example.com")
                .algorithm(Algorithm.SHA512));
        assertFalse(Totp.validateCustom(code, other.secret(), now,
                new Totp.ValidateOpts()
                        .period(30)
                        .skew(1)
                        .digits(Digits.SIX)
                        .algorithm(Algorithm.SHA512)));
    }
}
