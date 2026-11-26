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
 * An error of the one time passcode library.
 *
 * <p>The four shared instances below stand for the errors the Go library declares as values, so
 * that a caller can tell them apart with {@code ==}, the way Go compares them.
 */
public class OtpException extends Exception {

    private static final long serialVersionUID = 1L;

    /** Error when attempting to convert the secret from base32 to raw bytes. */
    public static final OtpException ERR_VALIDATE_SECRET_INVALID_BASE32 =
            new OtpException("Decoding of secret as base32 failed.");

    /** The user provided passcode length was not expected. */
    public static final OtpException ERR_VALIDATE_INPUT_INVALID_LENGTH =
            new OtpException("Input length unexpected");

    /** When generating a Key, the Issuer must be set. */
    public static final OtpException ERR_GENERATE_MISSING_ISSUER =
            new OtpException("Issuer must be set");

    /** When generating a Key, the Account Name must be set. */
    public static final OtpException ERR_GENERATE_MISSING_ACCOUNT_NAME =
            new OtpException("AccountName must be set");

    /**
     * Creates an error.
     *
     * @param message the text of the error
     */
    public OtpException(String message) {
        super(message);
    }

    /**
     * Creates an error that was caused by another one.
     *
     * @param message the text of the error
     * @param cause the error this one was raised for
     */
    public OtpException(String message, Throwable cause) {
        super(message, cause);
    }
}
