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

package com.github.pquerna.otp;

/**
 * Thrown when a one time passcode cannot be generated or validated.
 *
 * <p>Errors that Go models with a shared sentinel value are exposed as the
 * static sentinel instances of this class; callers compare them by reference,
 * as Go compares errors with {@code ==}. Any other failure is an
 * {@code OtpException} whose {@link #getMessage()} is the error text of the
 * original library.</p>
 */
public class OtpException extends Exception {

    private static final long serialVersionUID = 1L;

    /**
     * Shared sentinel: the secret is not valid base32.
     */
    public static final OtpException ERR_VALIDATE_SECRET_INVALID_BASE32 =
            new OtpException("Decoding of secret as base32 failed.");

    /**
     * Shared sentinel: the passcode has an unexpected length.
     */
    public static final OtpException ERR_VALIDATE_INPUT_INVALID_LENGTH =
            new OtpException("Input length unexpected");

    /**
     * Shared sentinel: no issuer was given.
     */
    public static final OtpException ERR_GENERATE_MISSING_ISSUER =
            new OtpException("Issuer must be set");

    /**
     * Shared sentinel: no account name was given.
     */
    public static final OtpException ERR_GENERATE_MISSING_ACCOUNT_NAME =
            new OtpException("AccountName must be set");

    /**
     * Creates a new exception.
     *
     * @param message the error text
     */
    public OtpException(String message) {
        super(message);
    }

    /**
     * Creates a new exception with a cause.
     *
     * @param message the error text
     * @param cause the failure that caused this exception
     */
    public OtpException(String message, Throwable cause) {
        super(message, cause);
    }
}
