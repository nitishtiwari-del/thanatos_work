/*
 * Copyright 2014 Paul Querna
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package com.github.pquerna.otp.example;

import com.github.pquerna.otp.Key;
import com.github.pquerna.otp.OtpException;
import com.github.pquerna.otp.totp.Totp;

import java.io.IOException;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Instant;

import javax.imageio.ImageIO;

/**
 * The example program of the library: it generates a TOTP key, writes its QR
 * code to {@code qr-code.png} and validates a passcode from standard input.
 */
public final class Example {

    private static final String ISSUER = "Example.com";
    private static final String ACCOUNT_NAME = "alice@example.com";
    private static final int SECRET_SIZE = 20;
    private static final int QR_SIZE = 200;
    private static final String QR_FILE = "qr-code.png";

    private Example() {
    }

    /**
     * Generates a key for the example issuer and account, writes its QR code to
     * {@code qr-code.png} and validates a passcode read from standard input.
     * As Go's example does, a step that fails stops the program the way
     * {@code panic} does: the error goes to standard error and the status is
     * two.
     *
     * @param args ignored
     */
    public static void main(String[] args) {
        Key key;
        try {
            key = Totp.generate(new Totp.GenerateOpts()
                    .issuer(ISSUER).accountName(ACCOUNT_NAME).secretSize(SECRET_SIZE));
        } catch (OtpException e) {
            panic(e.getMessage());
            return;
        }

        try (OutputStream out = Files.newOutputStream(Path.of(QR_FILE))) {
            if (!ImageIO.write(key.image(QR_SIZE, QR_SIZE), "png", out)) {
                panic("no PNG writer");
            }
        } catch (OtpException e) {
            panic(e.getMessage());
        } catch (IOException e) {
            panic("open " + QR_FILE + ": " + fileError(e));
        }

        StringBuilder out = new StringBuilder();
        out.append("Issuer:       ").append(key.issuer()).append('\n');
        out.append("Account Name: ").append(key.accountName()).append('\n');
        out.append("Secret:       ").append(key.secret()).append('\n');
        out.append("Writing PNG to qr-code.png....").append('\n');
        out.append('\n');
        out.append("Please add your TOTP to your OTP Application now!").append('\n');
        out.append('\n');
        out.append("Validating TOTP...").append('\n');
        out.append("Enter Passcode: ");
        System.out.print(out);
        System.out.flush();

        String passcode = readLine();
        if (Totp.validate(passcode, key.secret())) {
            System.err.println("Valid passcode!");
            System.exit(0);
        } else {
            System.err.println("Invalid passcode!");
            System.exit(1);
        }
    }

    /**
     * Renders the error of a failed write of the QR code file as the text Go's
     * {@code os} package puts after the file name: the error of the operating
     * system, in lower case, as Java names it.
     *
     * @param e the error the write failed with
     * @return the text of the error
     */
    private static String fileError(IOException e) {
        String reason = e.getMessage();
        if (e instanceof java.nio.file.AccessDeniedException) {
            reason = "permission denied";
        } else if (reason != null && reason.startsWith(QR_FILE)
                && reason.length() > QR_FILE.length() + 2) {
            // Java's file system exceptions put the file name first.
            reason = reason.substring(QR_FILE.length() + 2);
        }
        if (reason == null || reason.isEmpty()) {
            return "input/output error";
        }
        if (Character.isUpperCase(reason.charAt(0))) {
            reason = Character.toLowerCase(reason.charAt(0)) + reason.substring(1);
        }
        return reason;
    }

    /**
     * Reports a failed step as Go's {@code panic} does.
     *
     * @param message the text of the error
     */
    private static void panic(String message) {
        System.out.flush();
        System.err.println("panic: " + message);
        System.exit(2);
    }

    /**
     * Generates the current passcode of a key whose secret is the UTF-8 bytes
     * of the given text.
     *
     * @param utf8string the secret of the key, as text
     * @return the current passcode
     */
    public static String generatePassCode(String utf8string) {
        Key key;
        String passcode;
        try {
            key = Totp.generate(new Totp.GenerateOpts()
                    .issuer(ISSUER).accountName(ACCOUNT_NAME)
                    .secret(utf8string.getBytes(StandardCharsets.UTF_8)));
            passcode = Totp.generateCode(key.secret(), Instant.now());
        } catch (OtpException e) {
            throw new IllegalStateException(e.getMessage(), e);
        }
        return passcode;
    }

    /**
     * Reads a line from standard input, as Go's {@code bufio.Reader} does: the
     * line ends at a newline or at the end of the stream, and whatever was
     * read before an error is still what the caller validates.
     */
    private static String readLine() {
        InputStreamReader reader = new InputStreamReader(System.in, StandardCharsets.UTF_8);
        StringBuilder sb = new StringBuilder();
        try {
            while (true) {
                int c = reader.read();
                if (c < 0) {
                    return sb.toString();
                }
                if (c == '\n') {
                    return sb.toString();
                }
                sb.append((char) c);
            }
        } catch (IOException e) {
            return sb.toString();
        }
    }
}
