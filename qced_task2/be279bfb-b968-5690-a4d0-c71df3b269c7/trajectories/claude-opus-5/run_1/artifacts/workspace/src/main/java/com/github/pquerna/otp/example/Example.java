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

package com.github.pquerna.otp.example;

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.internal.GoStrings;
import com.github.pquerna.otp.totp.Totp;
import java.awt.image.BufferedImage;
import java.io.BufferedReader;
import java.io.File;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import javax.imageio.ImageIO;

/**
 * Enrolls a new TOTP key and validates a passcode for it.
 */
public final class Example {

    private static final String QR_CODE_FILE = "qr-code.png";

    private Example() {
    }

    /**
     * Generates a TOTP key, writes its QR code and checks a passcode typed by the user.
     *
     * @param args ignored
     * @throws OtpException when the key or its QR code cannot be generated
     * @throws IOException when the QR code cannot be written
     */
    public static void main(String[] args) throws OtpException, IOException {
        Key key = Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com")
                .accountName("alice@example.com"));

        // Convert TOTP key into a PNG
        BufferedImage image = key.image(200, 200);

        // display the QR code to the user.
        display(key, image);

        // Now Validate that the user's successfully added the passcode.
        System.out.println("Validating TOTP...");
        String passcode = promptForPasscode();
        if (Totp.validate(passcode, key.secret())) {
            System.err.println("Valid passcode!");
            System.exit(0);
        } else {
            System.err.println("Invalid passcode!");
            System.exit(1);
        }
    }

    /**
     * Generates a passcode using a UTF-8 (not base32) secret and custom parameters.
     *
     * <p>A demonstration of the library, not used by {@link #main}.
     *
     * @param utf8string the secret, as text rather than base32
     * @return the passcode of that secret for the current time
     */
    public static String generatePassCode(String utf8string) {
        String secret = Base32.encode(GoStrings.bytes(utf8string));
        try {
            return Totp.generateCodeCustom(secret, Instant.now(), new Totp.ValidateOpts()
                    .period(30)
                    .skew(1)
                    .digits(Digits.SIX)
                    .algorithm(Algorithm.SHA512));
        } catch (OtpException e) {
            throw new IllegalStateException(e);
        }
    }

    private static void display(Key key, BufferedImage image) throws IOException {
        System.out.println("Issuer:       " + key.issuer());
        System.out.println("Account Name: " + key.accountName());
        System.out.println("Secret:       " + key.secret());
        System.out.println("Writing PNG to " + QR_CODE_FILE + "....");
        ImageIO.write(image, "png", new File(QR_CODE_FILE));
        System.out.println("");
        System.out.println("Please add your TOTP to your OTP Application now!");
        System.out.println("");
    }

    private static String promptForPasscode() throws IOException {
        BufferedReader reader =
                new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
        System.out.print("Enter Passcode: ");
        System.out.flush();
        String line = reader.readLine();
        return line == null ? "" : line;
    }
}
