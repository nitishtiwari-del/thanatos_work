/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.  The ASF licenses this file to You under the
  Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The helpers the help package shares.
 */

/** The value a search for a position that does not exist answers. */
export const NOT_FOUND = -1;

/**
 * Answers a string, or a default one when the string is empty.
 *
 * @param {string|null} str the string
 * @param {string|null} defaultValue the default string
 * @returns {string|null} the string, or the default one
 */
export function defaultValue(str, defaultValue) {
  return isEmpty(str) ? defaultValue : str;
}

/**
 * Answers the index of the first character of text that is not whitespace.
 *
 * @param {string} text the text
 * @param {number} startPos the index the search begins at
 * @returns {number} the index, or {@link NOT_FOUND} when the text holds whitespace only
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
 * Tests whether a string is {@code null} or empty.
 *
 * @param {string|null} str the string
 * @returns {boolean} whether the string is empty
 */
export function isEmpty(str) {
  return str === null || str === undefined || str.length === 0;
}

/**
 * Tests whether a character is whitespace, as the runtime's {@code Character.isWhitespace} does, with the
 * paragraph separator the original adds.
 *
 * @param {string} c the character
 * @returns {boolean} whether the character is whitespace
 */
export function isWhitespace(c) {
  return javaIsWhitespace(c) || c === '\u2029';
}

/**
 * Answers a string with the whitespace of the beginning removed.
 *
 * @param {string} s the string
 * @returns {string} the string without the leading whitespace
 */
export function ltrim(s) {
  const pos = indexOfNonWhitespace(s, 0);
  return pos === NOT_FOUND ? '' : s.substring(pos);
}

/**
 * Answers a string of the length the count names, of the character given.
 *
 * @param {number} len the number of characters
 * @param {string} fillChar the character to repeat
 * @returns {string} the string
 */
export function repeat(len, fillChar) {
  return fillChar.repeat(len);
}

/**
 * Answers a string of spaces of the length the count names.
 *
 * @param {number} len the number of spaces
 * @returns {string} the string of spaces
 */
export function repeatSpace(len) {
  return repeat(len, ' ');
}

/**
 * Answers a string with the whitespace of the end removed.
 *
 * @param {string} s the string
 * @returns {string} the string without the trailing whitespace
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

/**
 * Tests whether a character is whitespace, as the runtime's {@code Character.isWhitespace} does: a tab, a line
 * feed, a vertical tabulation, a form feed, a carriage return, a file, group, record or unit separator, a next
 * line, a line or paragraph separator, or a space that is not non-breaking.
 *
 * @param {string} c the character
 * @returns {boolean} whether the character is whitespace
 */
function javaIsWhitespace(c) {
  const code = c.codePointAt(0);
  if (code === 0xa0 || code === 0x2007 || code === 0x202f) {
    return false;
  }
  return code === 0x20 || code === 0x85 || code === 0x1680 || code === 0x2028 || code === 0x2029
    || code === 0x205f || code === 0x3000 || code >= 0x09 && code <= 0x0d
    || code >= 0x1c && code <= 0x1f || code >= 0x2000 && code <= 0x200a;
}
