/*
  Licensed to the Apache Software Foundation (ASF) under one or more
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * Base for exceptions thrown during parsing of a command-line.
 *
 * @module
 */

import { JavaThrowable, UnsupportedOperationException } from '../java/errors.js';

/**
 * Base for exceptions thrown during parsing of a command-line.
 */
export class ParseException extends JavaThrowable {
    /**
     * Constructs a new exception with the specified detail message, or with the string form of a cause.
     *
     * @param {?string|JavaThrowable} message the detail message, or the cause whose string form becomes the message.
     * @param {string} [javaClass] the binary name of the Java class of this exception.
     */
    constructor(message, javaClass = 'org.apache.commons.cli.ParseException') {
        if (message instanceof JavaThrowable) {
            super(javaClass, message.toString(), message);
        } else {
            super(javaClass, message);
        }
    }

    /**
     * Converts any throwable into a ParseException, letting an {@code UnsupportedOperationException} through.
     *
     * @param {JavaThrowable} error the throwable to wrap.
     * @return {ParseException} the wrapped throwable.
     */
    static wrap(error) {
        if (error instanceof UnsupportedOperationException) {
            throw error;
        }
        if (error instanceof ParseException) {
            return error;
        }
        return new ParseException(error);
    }
}
