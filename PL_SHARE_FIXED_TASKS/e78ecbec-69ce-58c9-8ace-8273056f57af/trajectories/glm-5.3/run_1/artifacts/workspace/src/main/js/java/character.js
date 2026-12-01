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
 * The java.lang.Character behaviour the library relies on.
 */

/**
 * The simple upper case of the character, the way Character.toUpperCase maps
 * one character to one: the character itself when no single character maps to
 * it, unlike the full mapping of String.toUpperCase.
 * @param {string} c one UTF-16 code unit
 * @returns {string} the upper case character
 */
export function toUpperCase(c) {
    if (c.length !== 1) {
        return c;
    }
    const upper = c.toUpperCase();
    return upper.length === 1 ? upper : c;
}

/**
 * The simple lower case of the character, the way Character.toLowerCase maps
 * one character to one: the character itself when no single character maps to
 * it, unlike the full mapping of String.toLowerCase.
 * @param {string} c one UTF-16 code unit
 * @returns {string} the lower case character
 */
export function toLowerCase(c) {
    if (c.length !== 1) {
        return c;
    }
    // the only character whose full lower case is two characters while its
    // simple lower case is one
    if (c === 'İ') {
        return 'i';
    }
    const lower = c.toLowerCase();
    return lower.length === 1 ? lower : c;
}

/**
 * Tests whether the character may be part of a Java identifier as other than
 * the first character, as Character.isJavaIdentifierPart does.
 * @param {string} c one UTF-16 code unit
 * @returns {boolean} whether the character may be part of a Java identifier
 */
export function isJavaIdentifierPart(c) {

    const code = c.charCodeAt(0);
    // Ignorable characters: ISO control characters that are not whitespace,
    // and format characters.
    if (code <= 0x08 || (code >= 0x0e && code <= 0x1b) || (code >= 0x7f && code <= 0x9f)) {
        return true;
    }
    if (/\p{Cf}/u.test(c)) {
        return true;
    }
    return IDENTIFIER_PART.test(c);
}

// Character.isJavaIdentifierPart accepts letters, currency symbols, connector
// punctuation, digits, numeric letters, combining marks and non-spacing marks.
const IDENTIFIER_PART = /[\p{L}\p{Nl}\p{Nd}\p{Sc}\p{Pc}\p{Mn}\p{Mc}]/u;

/**
 * Tests whether the character is a Java identifier part or one of the
 * additional characters OptionValidator allows for the first character.
 * @param {string} c one UTF-16 code unit
 * @returns {boolean} whether the character starts an option name
 */
export function isJavaIdentifierStartForOption(c) {
    return isJavaIdentifierPart(c) || c === '?' || c === '@';
}

/**
 * Tests whether the character may follow the first character of an option name.
 * @param {string} c one UTF-16 code unit
 * @returns {boolean} whether the character may continue an option name
 */
export function isJavaIdentifierContinueForOption(c) {
    return isJavaIdentifierPart(c) || c === '-';
}

/**
 * Tests whether the character is ignorable in an identifier as
 * Character.isIdentifierIgnorable does.
 * @param {string} c one UTF-16 code unit
 * @returns {boolean} whether the character is ignorable
 */
export function isIdentifierIgnorable(c) {
    const code = c.charCodeAt(0);
    return code <= 0x08 || (code >= 0x0e && code <= 0x1b) || (code >= 0x7f && code <= 0x9f);
}

/**
 * Tests whether the character is whitespace as Character.isWhitespace does:
 * a space separator, line separator or paragraph separator that is not a
 * non-breaking space, or one of the whitespace control characters.
 * @param {string} c one UTF-16 code unit
 * @returns {boolean} whether the character is whitespace
 */
export function isWhitespace(c) {
    switch (c) {
        case '\t':
        case '\n':
        case '\v':
        case '\f':
        case '\r':
        case '\u001c':
        case '\u001d':
        case '\u001e':
        case '\u001f':
            return true;
        default:
            break;
    }
    if (/[\p{Zs}\p{Zl}\p{Zp}]/u.test(c)) {
        // Non-breaking spaces are not whitespace.
        return c !== ' ' && c !== ' ' && c !== ' ';
    }
    return false;
}

/**
 * Tests whether the character is a decimal digit in some script, as
 * Character.digit(c, 10) accepts.
 * @param {string} c one UTF-16 code unit
 * @returns {boolean} whether the character is a decimal digit
 */
export function isDecimalDigit(c) {
    return /\p{Nd}/u.test(c);
}

/**
 * Returns the numeric value of the character in the given radix, or -1 when the
 * character is not a digit in that radix, as Character.digit does.
 * @param {string} c one UTF-16 code unit
 * @param {number} radix the radix, 10 or 16
 * @returns {number} the digit value, or -1
 */
export function digit(c, radix) {
    const code = c.charCodeAt(0);
    if (code >= 0x30 && code <= 0x39) {
        const value = code - 0x30;
        return value < radix ? value : -1;
    }
    if (radix === 16) {
        const lowerCode = code | 0x20;
        if (lowerCode >= 0x61 && lowerCode <= 0x66) {
            return lowerCode - 0x61 + 10;
        }
        return -1;
    }
    return decimalDigitValue(c);
}

/**
 * Returns the numeric value of a Unicode decimal digit, or -1 when the
 * character is not a decimal digit. Every decimal digit block is a run of ten
 * consecutive code points whose first code point has the value zero, so the
 * value is the distance from the start of the run.
 * @param {string} c one UTF-16 code unit
 * @returns {number} the digit value, or -1
 */
function decimalDigitValue(c) {
    let code = c.charCodeAt(0);
    if (code === 0x19da) {
        // NEW TAI LUE DIGIT ONE stands outside its block.
        return 1;
    }
    if (!/\p{Nd}/u.test(c)) {
        return -1;
    }
    let value = 0;
    while (code > 0) {
        const previous = String.fromCharCode(code - 1);
        if (!/\p{Nd}/u.test(previous)) {
            break;
        }
        code -= 1;
        value += 1;
    }
    return value;
}
