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
 *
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
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.totp.Totp;

import org.junit.jupiter.api.Test;

import java.time.Duration;
import java.time.Instant;

import javax.crypto.spec.SecretKeySpec;

/** A test of the passcodes of this library against an implementation it shares no code with. */
class TwoFactorInteropTest {

    @Test
    void twoFactor() throws Exception {
        Key key = Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com")
                .accountName("alice@example.com")
                .algorithm(Algorithm.SHA512));
        assertNotNull(key);

        // java-otp has no reader of key URLs, so the label of the key is read off its accessors
        String label = key.issuer() + ":" + key.accountName();
        assertEquals("Example.com:alice@example.com", label);
        assertEquals("totp", key.type());
        assertEquals(30, key.period());

        TimeBasedOneTimePasswordGenerator generator = new TimeBasedOneTimePasswordGenerator(
                Duration.ofSeconds(key.period()), key.digits().length(),
                TimeBasedOneTimePasswordGenerator.TOTP_ALGORITHM_HMAC_SHA512);
        SecretKeySpec secret = new SecretKeySpec(Base32.decode(key.secret()), "RAW");
        Instant now = Instant.now();
        String code = generator.generateOneTimePasswordString(secret, now);
        assertFalse(code.isEmpty());

        boolean valid = Totp.validateCustom(code, key.secret(), now, new Totp.ValidateOpts()
                .period(30)
                .skew(1)
                .digits(Digits.SIX)
                .algorithm(Algorithm.SHA512));
        assertTrue(valid);

        // the passcodes of both implementations are the same, period after period
        for (long step = 0; step < 4; step++) {
            Instant when = now.plusSeconds(30 * step);
            assertEquals(generator.generateOneTimePasswordString(secret, when),
                    Totp.generateCodeCustom(key.secret(), when, new Totp.ValidateOpts()
                            .period(30)
                            .digits(Digits.SIX)
                            .algorithm(Algorithm.SHA512)),
                    "the passcode of step " + step);
        }
    }
}
