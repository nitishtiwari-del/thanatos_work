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
 * Validates an Option string.
 *
 * @module
 */

import { IllegalArgumentException } from '../java/errors.js';
import { isJavaIdentifierPart } from '../java/lang.js';

/** The additional characters allowed as the first character in the option but not in the rest of the option. */
export const ADDITIONAL_OPTION_CHARS = ['?', '@'];

/** The additional characters allowed in the rest of the option but not in the first position. */
export const ADDITIONAL_LONG_CHARS = ['-'];

/**
 * Returns whether the specified character is a valid character: a character of a Java identifier or a hyphen.
 *
 * @param {string} ch the character to validate.
 * @return {boolean} true if {@code ch} is a valid character.
 */
function isValidChar(ch) {
    return isJavaIdentifierPart(ch) || ADDITIONAL_LONG_CHARS.includes(ch);
}

/**
 * Returns whether the specified character is a valid Option: a character of a Java identifier, '?' or '@'.
 *
 * @param {string} ch the option to validate.
 * @return {boolean} true if {@code ch} is valid.
 */
function isValidOpt(ch) {
    return isJavaIdentifierPart(ch) || ADDITIONAL_OPTION_CHARS.includes(ch);
}

/**
 * Validates whether {@code option} is a permissible Option shortOpt.
 *
 * <p>
 * In case {@code option} is {@code null} no further validation is performed.
 * </p>
 *
 * @param {?string} option The option string to validate, may be null.
 * @return {?string} the option.
 * @throws {IllegalArgumentException} if the Option is not valid.
 */
export function validate(option) {
    if (option === null) {
        return null;
    }
    if (option.length === 0) {
        throw new IllegalArgumentException('Empty option name.');
    }
    const first = option.charAt(0);
    if (!isValidOpt(first)) {
        throw new IllegalArgumentException(`Illegal option name '${first}'.`);
    }
    if (option.length > 1) {
        for (let i = 1; i < option.length; i++) {
            const ch = option.charAt(i);
            if (!isValidChar(ch)) {
                throw new IllegalArgumentException(`The option '${option}' contains an illegal character : '${ch}'.`);
            }
        }
    }
    return option;
}
