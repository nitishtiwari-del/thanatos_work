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
 * org.apache.commons.cli.help.Util.
 */

import { isWhitespace as characterIsWhitespace } from '../java/character.js';
import { NegativeArraySizeException } from '../java/errors.js';

/** The paragraph separator character. */
const PARAGRAPH_SEPARATOR = ' ';

/**
 * The text, or the default value when the text is null or empty.
 * @param {?string} str the text
 * @param {string} defaultValue the default value
 * @returns {string} the text or the default value
 */
export function defaultValue(str, defaultValue) {
    return isEmpty(str) ? defaultValue : str;
}

/**
 * The index of the first character that is not whitespace.
 * @param {?string} text the text
 * @param {number} startPos the position the search starts at
 * @returns {number} the index, or -1 when there is none
 */
export function indexOfNonWhitespace(text, startPos) {
    if (isEmpty(text)) {
        return -1;
    }
    // the line ends before the max wrap pos or a new line char found
    let idx = startPos;
    while (idx < text.length && isWhitespace(text[idx])) {
        idx++;
    }
    return idx < text.length ? idx : -1;
}

/**
 * Tests whether the text is null or empty.
 * @param {?string} str the text
 * @returns {boolean} whether the text is null or empty
 */
export function isEmpty(str) {
    return str === null || str === undefined || str.length === 0;
}

/**
 * Tests whether the character is whitespace the wrapping breaks at: the
 * whitespace of Character.isWhitespace and the paragraph separator.
 * @param {string} c the character
 * @returns {boolean} whether the character is whitespace
 */
export function isWhitespace(c) {
    return characterIsWhitespace(c) || c === PARAGRAPH_SEPARATOR;
}

/**
 * Removes the leading whitespace of the string.
 * @param {?string} s the string
 * @returns {string} the string without the leading whitespace
 */
export function ltrim(s) {
    const pos = indexOfNonWhitespace(s, 0);
    return pos === -1 ? '' : s.substring(pos);
}

/**
 * Repeats the character.
 * @param {number} len the number of repetitions
 * @param {string} fillChar the character to repeat
 * @returns {string} the padding
 * @throws {NegativeArraySizeException} when len is negative
 */
export function repeat(len, fillChar) {
    if (len < 0) {
        // new char[len] throws for a negative length
        throw new NegativeArraySizeException(`${len}`);
    }
    return fillChar.repeat(len);
}

/**
 * Repeats the space character.
 * @param {number} len the number of repetitions
 * @returns {string} the padding
 */
export function repeatSpace(len) {
    return repeat(len, ' ');
}

/**
 * Removes the trailing whitespace of the string.
 * @param {?string} s the string
 * @returns {?string} the string without the trailing whitespace
 */
export function rtrim(s) {
    if (isEmpty(s)) {
        return s;
    }
    let pos = s.length;
    while (pos > 0 && isWhitespace(s[pos - 1])) {
        --pos;
    }
    return s.substring(0, pos);
}
