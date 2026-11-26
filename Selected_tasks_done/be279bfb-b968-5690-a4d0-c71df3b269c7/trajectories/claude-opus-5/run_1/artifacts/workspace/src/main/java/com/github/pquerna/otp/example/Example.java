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

import com.github.pquerna.otp.Algorithm;
import com.github.pquerna.otp.Digits;
import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.internal.Base32;
import com.github.pquerna.otp.internal.GoString;
import com.github.pquerna.otp.totp.Totp;

import java.awt.image.BufferedImage;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Instant;

import javax.imageio.ImageIO;

/** A demonstration of enrolling a user with a TOTP key and validating their first passcode. */
public final class Example {

    /** The file the QR code of the key is written to. */
    private static final String PNG_NAME = "qr-code.png";

    private Example() {
    }

    /** Prints the key and writes its QR code next to the program. */
    private static void display(Key key, byte[] data, PrintStream out) throws OtpException {
        out.print("Issuer:       " + key.issuer() + "\n");
        out.print("Account Name: " + key.accountName() + "\n");
        out.print("Secret:       " + key.secret() + "\n");
        out.print("Writing PNG to " + PNG_NAME + "....\n");
        try {
            Files.write(Path.of(PNG_NAME), data);
        } catch (IOException e) {
            // The Go program ignores a file it could not write, and so does this one: the user
            // still has the secret to type in.
        }
        out.print("\n");
        out.print("Please add your TOTP to your OTP Application now!\n");
        out.print("\n");
    }

    /** Asks the user for the passcode of their OTP application. */
    private static String promptForPasscode(InputStream in, PrintStream out) throws IOException {
        out.print("Enter Passcode: ");
        out.flush();
        StringBuilder text = new StringBuilder();
        int c;
        while ((c = in.read()) != -1) {
            text.append((char) c);
            if (c == '\n') {
                break;
            }
        }
        return new String(text.toString().getBytes(StandardCharsets.ISO_8859_1),
                StandardCharsets.UTF_8);
    }

    /**
     * Generates a passcode using a UTF-8 (not base32) secret and custom parameters.
     *
     * <p>Demo function, not used in main.</p>
     *
     * @param utf8string the secret of the key, as text rather than base32
     * @return the passcode of the current time
     */
    public static String generatePassCode(String utf8string) {
        String secret = Base32.encode(GoString.toUtf8(utf8string));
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

    /**
     * Enrolls a user and validates the passcode they read off their OTP application.
     *
     * @param args the arguments of the program, which it has none of
     * @throws OtpException if the key cannot be generated or drawn
     * @throws IOException if the passcode cannot be read
     */
    public static void main(String[] args) throws OtpException, IOException {
        Key key = Totp.generate(new Totp.GenerateOpts()
                .issuer("Example.com")
                .accountName("alice@example.com"));

        // Convert TOTP key into a PNG
        ByteArrayOutputStream buf = new ByteArrayOutputStream();
        BufferedImage image = key.image(200, 200);
        ImageIO.write(image, "png", buf);

        // display the QR code to the user.
        display(key, buf.toByteArray(), System.out);

        // Now Validate that the user's successfully added the passcode.
        System.out.print("Validating TOTP...\n");
        String passcode = promptForPasscode(System.in, System.out);
        boolean valid = Totp.validate(passcode, key.secret());
        if (valid) {
            System.err.print("Valid passcode!\n");
            System.exit(0);
        } else {
            System.err.print("Invalid passcode!\n");
            System.exit(1);
        }
    }
}
