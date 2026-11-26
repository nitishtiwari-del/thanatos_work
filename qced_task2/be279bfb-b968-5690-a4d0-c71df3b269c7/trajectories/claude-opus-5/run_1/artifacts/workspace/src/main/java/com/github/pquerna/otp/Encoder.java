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

/**
 * Encoder represents the encoding of the passcode a key produces.
 */
public enum Encoder {

    /** The decimal passcode of RFC 4226 and RFC 6238. */
    DEFAULT(""),

    /** The passcode alphabet of Steam Guard. */
    STEAM("steam");

    private final String name;

    Encoder(String name) {
        this.name = name;
    }

    /** Returns the name of the encoder, the way the OTP URL spells it. */
    @Override
    public String toString() {
        return name;
    }
}
