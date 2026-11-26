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
 * Contains useful helper methods for classes within this package.
 *
 * @module
 */

import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/OptionFormatter.js';

/**
 * Tests whether the given string is null or empty.
 *
 * @param {?string} str The string to test.
 * @return {boolean} Whether the given string is null or empty.
 */
export function isEmpty(str) {
    return str === null || str === undefined || str.length === 0;
}

/**
 * Removes the leading and trailing quotes from {@code str}. E.g. if str is '"one two"', then 'one two' is returned.
 *
 * @param {?string} str The string from which the leading and trailing quotes should be removed.
 * @return {?string} The string without the leading and trailing quotes.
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
 * Removes the hyphens from the beginning of {@code str} and return the new String.
 *
 * @param {?string} str The string from which the hyphens should be removed.
 * @return {?string} the new String.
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

/**
 * Removes the first element equal to the given one, as {@code List.remove(Object)} does. Strings compare by their
 * value and every other element by identity, which is how the option keys and option groups of a required option list
 * compare in Java.
 *
 * @param {Array<*>} list the list to remove from.
 * @param {*} element the element to remove.
 * @return {boolean} whether an element was removed.
 */
export function removeElement(list, element) {
    const index = list.indexOf(element);
    if (index < 0) {
        return false;
    }
    list.splice(index, 1);
    return true;
}
