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
 * A collection of utility functions.
 *
 * @module
 */

import { isWhitespace as isJavaWhitespace, newCharArray } from '../java/lang.js';

/** The value of an index that was not found. */
const NOT_FOUND = -1;

/**
 * Returns the {@code defaultValue} if {@code str} is empty.
 *
 * @param {?string} str the string to check.
 * @param {?string} fallback the value to return if {@code str} is empty.
 * @return {?string} {@code str} if not empty, {@code fallback} otherwise.
 */
export function defaultValue(str, fallback) {
    return isEmpty(str) ? fallback : str;
}

/**
 * Finds the index of the first non whitespace character in {@code text} starting at {@code startPos}.
 *
 * @param {?string} text the text to search.
 * @param {number} startPos the starting position.
 * @return {number} the index or -1 if none found.
 */
export function indexOfNonWhitespace(text, startPos) {
    if (isEmpty(text)) {
        return NOT_FOUND;
    }
    let idx = startPos;
    while (idx < text.length && isWhitespace(text.charAt(idx))) {
        idx++;
    }
    return idx < text.length ? idx : NOT_FOUND;
}

/**
 * Tests whether the given string is null or empty.
 *
 * @param {?string} str the string to test.
 * @return {boolean} whether the string is null or empty.
 */
export function isEmpty(str) {
    return str === null || str === undefined || str.length === 0;
}

/**
 * Tests whether a character is whitespace, which here includes the paragraph separator.
 *
 * @param {string} c the character to test.
 * @return {boolean} whether the character is whitespace.
 */
export function isWhitespace(c) {
    // Character.PARAGRAPH_SEPARATOR is the number of the general category, which compares with the character here.
    return isJavaWhitespace(c) || c.charCodeAt(0) === 14;
}

/**
 * Removes the leading whitespace from a string.
 *
 * @param {?string} s the string to trim.
 * @return {string} the string without leading whitespace.
 */
export function ltrim(s) {
    const pos = indexOfNonWhitespace(s, 0);
    return pos === NOT_FOUND ? '' : s.substring(pos);
}

/**
 * Creates a string of repeated characters.
 *
 * @param {number} len the length of the string.
 * @param {string} fillChar the character to fill with.
 * @return {string} the string.
 */
export function repeat(len, fillChar) {
    return newCharArray(len, fillChar);
}

/**
 * Creates a string of spaces.
 *
 * @param {number} len the length of the string.
 * @return {string} the string of spaces.
 */
export function repeatSpace(len) {
    return repeat(len, ' ');
}

/**
 * Removes the trailing whitespace from a string.
 *
 * @param {?string} s the string to trim.
 * @return {?string} the string without trailing whitespace.
 */
export function rtrim(s) {
    if (isEmpty(s)) {
        return s;
    }
    let pos = s.length;
    while (pos > 0 && isWhitespace(s.charAt(pos - 1))) {
        --pos;
    }
    return s.substring(0, pos);
}
