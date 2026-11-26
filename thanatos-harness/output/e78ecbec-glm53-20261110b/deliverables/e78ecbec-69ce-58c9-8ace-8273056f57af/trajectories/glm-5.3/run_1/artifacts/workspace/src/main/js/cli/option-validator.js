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
 * Validates an option string, the port of
 * org.apache.commons.cli.OptionValidator.
 */

import { isJavaIdentifierPart } from '../java/character.js';
import { format } from '../java/formatter.js';
import { IllegalArgumentException } from '../java/errors.js';

/**
 * The additional characters allowed as the first character of an option but
 * not in the rest of it.
 * @type {string}
 */
export const ADDITIONAL_OPTION_CHARS = '?@';

/**
 * The additional characters allowed in the rest of an option but not as its
 * first character.
 * @type {string}
 */
export const ADDITIONAL_LONG_CHARS = '-';

/**
 * Tests whether the character is a valid character for the rest of an option.
 * @param {string} c the character
 * @returns {boolean} whether the character is valid
 */
function isValidChar(c) {
    return isJavaIdentifierPart(c) || ADDITIONAL_LONG_CHARS.indexOf(c) !== -1;
}

/**
 * Tests whether the character is a valid first character of an option.
 * @param {string} c the character
 * @returns {boolean} whether the character is valid
 */
function isValidOpt(c) {
    return isJavaIdentifierPart(c) || ADDITIONAL_OPTION_CHARS.indexOf(c) !== -1;
}

/**
 * Validates whether the option is a permissible option name: a single
 * character that is a Java identifier part, '?' or '@', or several characters
 * the first of which is one of those and the rest of which are valid
 * characters. An empty name is rejected, a null name is returned unchanged.
 * @param {?string} option the option string to validate, may be null
 * @returns {?string} the option string
 * @throws {IllegalArgumentException} when the option is not valid
 */
export function validate(option) {
    // if the option is null, do not check further
    if (option === null || option === undefined) {
        return null;
    }
    if (option.length === 0) {
        throw new IllegalArgumentException('Empty option name.');
    }
    const ch0 = option[0];
    if (!isValidOpt(ch0)) {
        throw new IllegalArgumentException(format("Illegal option name '%s'.", [ch0]));
    }
    // handle the multi-character option
    if (option.length > 1) {
        for (let i = 1; i < option.length; i++) {
            if (!isValidChar(option[i])) {
                throw new IllegalArgumentException(format("The option '%s' contains an illegal character : '%s'.", [option, option[i]]));
            }
        }
    }
    return option;
}
