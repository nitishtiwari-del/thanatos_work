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

/**
 * Implements both HOTP and TOTP based one time passcodes in a Google Authenticator compatible
 * manner.
 *
 * <p>When adding a TOTP for a user, you must store the "secret" value persistently. It is
 * recommended to store the secret in an encrypted field in your datastore. Due to how TOTP works,
 * it is not possible to store a hash for the secret value like you would a password.</p>
 *
 * <p>To enroll a user, you must first generate an OTP for them. Google Authenticator supports
 * using a QR code as an enrollment method:</p>
 *
 * <pre>{@code
 * Key key = Totp.generate(new Totp.GenerateOpts()
 *         .issuer("Example.com")
 *         .accountName("alice@example.com"));
 *
 * // Convert TOTP key into a QR code encoded as a PNG image.
 * ByteArrayOutputStream buf = new ByteArrayOutputStream();
 * ImageIO.write(key.image(200, 200), "png", buf);
 *
 * // display the QR code to the user.
 * display(buf.toByteArray());
 *
 * // Now Validate that the user's successfully added the passcode.
 * String passcode = promptForPasscode();
 * boolean valid = Totp.validate(passcode, key.secret());
 *
 * if (valid) {
 *     // User successfully used their TOTP, save it to your backend!
 *     storeSecret("alice@example.com", key.secret());
 * }
 * }</pre>
 *
 * <p>Validating a TOTP passcode is very easy, just prompt the user for a passcode and retrieve the
 * associated user's previously stored secret.</p>
 *
 * <pre>{@code
 * String passcode = promptForPasscode();
 * String secret = getSecret("alice@example.com");
 *
 * boolean valid = Totp.validate(passcode, secret);
 *
 * if (valid) {
 *     // Success! continue login process.
 * }
 * }</pre>
 */
package com.github.pquerna.otp;
