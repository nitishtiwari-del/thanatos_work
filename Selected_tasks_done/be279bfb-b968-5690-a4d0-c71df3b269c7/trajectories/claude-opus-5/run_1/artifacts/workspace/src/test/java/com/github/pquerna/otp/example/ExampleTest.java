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

package com.github.pquerna.otp.example;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.totp.Totp;

import org.junit.jupiter.api.Test;

import java.nio.charset.StandardCharsets;
import java.time.Instant;

/** A test of the demonstration the example program carries. */
class ExampleTest {

    @Test
    void generatePassCode() throws Exception {
        String passcode = Example.generatePassCode("a UTF-8 secret, not base32");

        // the passcode of the base32 of the secret, with the parameters the demonstration uses
        String secret = Base32.encode(
                "a UTF-8 secret, not base32".getBytes(StandardCharsets.UTF_8));
        assertEquals(6, passcode.length());
        assertTrue(Totp.validateCustom(passcode, secret, Instant.now(), new Totp.ValidateOpts()
                .period(30)
                .skew(1)
                .digits(Digits.SIX)
                .algorithm(Algorithm.SHA512)), "the passcode of the current time");
    }
}
