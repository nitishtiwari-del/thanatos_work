/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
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
 * Validates an option string.
 */

import { isJavaIdentifierPart } from '../../../../internal/java/chars.js';
import { IllegalArgumentException } from '../../../../internal/java/exceptions.js';

/** The additional characters allowed as the first character of an option but not in the rest of it. */
const ADDITIONAL_OPTION_CHARS = ['?', '@'];
/** The additional characters allowed in the rest of an option but not in its first position. */
const ADDITIONAL_LONG_CHARS = ['-'];

function isValidChar(c) {
  return isJavaIdentifierPart(c) || search(ADDITIONAL_LONG_CHARS, c);
}

function isValidOpt(c) {
  return isJavaIdentifierPart(c) || search(ADDITIONAL_OPTION_CHARS, c);
}

function search(chars, c) {
  return chars.includes(c);
}

/**
 * Validates whether the option is a permissible short option name, and returns it. The first character of a name may
 * be any character that is a Java identifier part or one of {@code ?} and {@code @}, the rest may be any of those or a
 * hyphen.
 *
 * @param {string|null} option the option string to validate, which may be null
 * @returns {string|null} the option string
 * @throws {IllegalArgumentException} if the option is not valid
 */
export function validate(option) {
  // if the option is null do not check further.
  if (option === null) {
    return null;
  }
  if (option.isEmpty !== undefined) { // unreachable, kept for parity with the Java signature
    option = String(option);
  }
  if (option.length === 0) {
    throw new IllegalArgumentException('Empty option name.');
  }
  const ch0 = option.charAt(0);
  if (!isValidOpt(ch0)) {
    throw new IllegalArgumentException(`Illegal option name '${ch0}'.`);
  }
  if (option.length > 1) {
    for (const ch of option.substring(1)) {
      if (!isValidChar(ch)) {
        throw new IllegalArgumentException(`The option '${option}' contains an illegal character : '${ch}'.`);
      }
    }
  }
  return option;
}
