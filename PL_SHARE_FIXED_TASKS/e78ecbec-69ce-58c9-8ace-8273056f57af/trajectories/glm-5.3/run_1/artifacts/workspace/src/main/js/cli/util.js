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
 * Useful helper methods for the classes of this package, the port of
 * org.apache.commons.cli.Util.
 */

import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/option-formatter.js';
import { toLowerCase, toUpperCase } from '../java/character.js';

/**
 * An empty immutable string array.
 * @type {string[]}
 */
export const EMPTY_STRING_ARRAY = [];

/**
 * Compares two strings the way String.equalsIgnoreCase does: the same length
 * and every character equal in one of its cases.
 * @param {?string} one the first string
 * @param {?string} other the other string
 * @returns {boolean} whether the two strings are equal, ignoring case
 */
export function equalsIgnoreCase(one, other) {
    if (one === other) {
        return true;
    }
    if (one === null || one === undefined || other === null || other === undefined
        || one.length !== other.length) {
        return false;
    }
    for (let i = 0; i < one.length; i++) {
        if (toLowerCase(one[i]) !== toLowerCase(other[i]) && toUpperCase(one[i]) !== toUpperCase(other[i])) {
            return false;
        }
    }
    return true;
}

/**
 * Tests whether the given array is null or empty.
 * @param {Array} array the array to test
 * @returns {boolean} whether the given array is null or empty
 */
export function isEmptyArray(array) {
    return array === null || array === undefined || array.length === 0;
}

/**
 * Tests whether the given string is null or empty.
 * @param {?string} str the string to test
 * @returns {boolean} whether the given string is null or empty
 */
export function isEmpty(str) {
    return str === null || str === undefined || str.length === 0;
}

/**
 * Removes the leading and trailing quotes from the string: if it is
 * {@code "\"one two\""} then {@code "one two"} is returned.
 * @param {?string} str the string to strip the quotes from
 * @returns {?string} the string without the leading and trailing quotes
 */
export function stripLeadingAndTrailingQuotes(str) {
    if (isEmpty(str)) {
        return str;
    }
    const length = str.length;
    if (length > 1 && str.startsWith('"') && str.endsWith('"') && str.substring(1, length - 1).indexOf('"') === -1) {
        return str.substring(1, length - 1);
    }
    return str;
}

/**
 * Removes the hyphens from the beginning of the string.
 * @param {?string} str the string to remove the hyphens from
 * @returns {?string} the new string
 */
export function stripLeadingHyphens(str) {
    if (isEmpty(str)) {
        return str;
    }
    if (str.startsWith(DEFAULT_LONG_OPT_PREFIX)) {
        return str.substring(2);
    }
    if (str.startsWith(DEFAULT_OPT_PREFIX)) {
        return str.substring(1);
    }
    return str;
}
