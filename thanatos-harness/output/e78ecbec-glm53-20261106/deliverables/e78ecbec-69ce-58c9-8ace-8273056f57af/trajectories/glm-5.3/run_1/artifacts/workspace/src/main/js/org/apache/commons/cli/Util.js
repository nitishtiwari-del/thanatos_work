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
 * Character constants the library works with, and the helpers of the package.
 */

/** Apostrophe. */
export const APOS = '\'';
/** Carriage return. */
export const CR = '\r';
/** Equal sign. */
export const EQUAL = '=';
/** Line feed. */
export const LF = '\n';
/** Space. */
export const SP = ' ';
/** Tab. */
export const TAB = '\t';

/** The prefix of a long option as text renders it. */
const DEFAULT_LONG_OPT_PREFIX = '--';
/** The prefix of an option as text renders it. */
const DEFAULT_OPT_PREFIX = '-';

/**
 * Tests whether the given string is null or empty.
 *
 * @param {string|null} str the string to test
 * @returns {boolean} whether the string is null or empty
 */
export function isEmpty(str) {
  return str === null || str.length === 0;
}

/**
 * Removes the leading and trailing quotes from the string. For example if the string is {@code "one two"}, then
 * {@code one two} is returned.
 *
 * @param {string} str the string from which the leading and trailing quotes are removed
 * @returns {string} the string without the leading and trailing quotes
 */
export function stripLeadingAndTrailingQuotes(str) {
  if (isEmpty(str)) {
    return str;
  }
  const length = str.length;
  if (length > 1 && str.startsWith('"') && str.endsWith('"') && !str.substring(1, length - 1).includes('"')) {
    return str.substring(1, length - 1);
  }
  return str;
}

/**
 * Removes the hyphens from the beginning of the string and returns the new string.
 *
 * @param {string} str the string from which the hyphens are removed
 * @returns {string} the new string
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
