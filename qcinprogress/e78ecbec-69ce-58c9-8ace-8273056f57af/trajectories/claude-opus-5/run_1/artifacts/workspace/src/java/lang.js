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
 * The parts of {@code java.lang} the library relies on: the character classification of {@code Character}, the hashing
 * and comparison of {@code String} and {@code Object}, and the bounds checks that make the runtime throw.
 *
 * <p>
 * Java strings are sequences of UTF-16 code units, like JavaScript strings, so a Java {@code char} is one code unit of
 * a JavaScript string and the index arithmetic of both languages agrees.
 * </p>
 *
 * @module
 */

import { IndexOutOfBoundsException, NegativeArraySizeException, StringIndexOutOfBoundsException } from './errors.js';

/** The largest {@code int}. */
export const INT_MAX_VALUE = 2147483647;

/** The smallest {@code int}. */
export const INT_MIN_VALUE = -2147483648;

/** Characters of the general categories Zs, Zl and Zp, which Java calls space characters. */
const SPACE_CHAR = /^[\p{Zs}\p{Zl}\p{Zp}]$/u;

/** The characters that may appear in a Java identifier after its first character, apart from ignorable ones. */
const IDENTIFIER_PART = /^[\p{L}\p{Sc}\p{Pc}\p{Nd}\p{Nl}\p{Mn}\p{Mc}]$/u;

/** The general category Nd, the decimal digits. */
const DECIMAL_DIGIT = /^\p{Nd}$/u;

/** The general category Cf, whose characters are ignorable in Java identifiers. */
const FORMAT_CHAR = /^\p{Cf}$/u;

/**
 * Tests whether a character is white space, as {@code Character.isWhitespace(char)} does: a space character that is
 * not a non-breaking space, or one of the ASCII separator and control characters Java counts as white space.
 *
 * @param {string} ch one UTF-16 code unit.
 * @return {boolean} whether the character is white space.
 */
export function isWhitespace(ch) {
    const code = ch.charCodeAt(0);
    if (code === 0x20) {
        return true;
    }
    if (code >= 0x09 && code <= 0x0d || code >= 0x1c && code <= 0x1f) {
        return true;
    }
    if (code === 0xa0 || code === 0x2007 || code === 0x202f) {
        return false;
    }
    return SPACE_CHAR.test(ch);
}

/**
 * Tests whether a character is ignorable in a Java identifier, as {@code Character.isIdentifierIgnorable(char)} does.
 *
 * @param {string} ch one UTF-16 code unit.
 * @return {boolean} whether the character is ignorable.
 */
export function isIdentifierIgnorable(ch) {
    const code = ch.charCodeAt(0);
    if (code <= 0x08 || code >= 0x0e && code <= 0x1b || code >= 0x7f && code <= 0x9f) {
        return true;
    }
    return FORMAT_CHAR.test(ch);
}

/**
 * Tests whether a character may appear in a Java identifier after its first character, as
 * {@code Character.isJavaIdentifierPart(char)} does.
 *
 * @param {string} ch one UTF-16 code unit.
 * @return {boolean} whether the character is allowed.
 */
export function isJavaIdentifierPart(ch) {
    return IDENTIFIER_PART.test(ch) || isIdentifierIgnorable(ch);
}

/**
 * Converts a character to upper case as {@code Character.toUpperCase(char)} does, which leaves a character whose upper
 * case is not one character alone.
 *
 * @param {string} ch one UTF-16 code unit.
 * @return {string} the upper-case character.
 */
export function toUpperCase(ch) {
    const upper = ch.toUpperCase();
    return upper.length === 1 ? upper : ch;
}

/**
 * Converts a character to lower case as {@code Character.toLowerCase(char)} does, which leaves a character whose lower
 * case is not one character alone.
 *
 * @param {string} ch one UTF-16 code unit.
 * @return {string} the lower-case character.
 */
export function toLowerCase(ch) {
    const lower = ch.toLowerCase();
    return lower.length === 1 ? lower : ch;
}

/**
 * Returns the numeric value of a digit in a radix, as {@code Character.digit(char, int)} does, or -1 when the
 * character is not a digit of that radix.
 *
 * @param {string} ch one UTF-16 code unit.
 * @param {number} radix the radix.
 * @return {number} the value of the digit, or -1.
 */
export function digit(ch, radix) {
    const code = ch.charCodeAt(0);
    let value = -1;
    if (code >= 0x30 && code <= 0x39) {
        value = code - 0x30;
    } else if (code >= 0x41 && code <= 0x5a) {
        value = code - 0x41 + 10;
    } else if (code >= 0x61 && code <= 0x7a) {
        value = code - 0x61 + 10;
    } else if (DECIMAL_DIGIT.test(ch)) {
        // The decimal digits of the other scripts count too: each block of ten begins with its own zero.
        value = 0;
        while (value < 9 && DECIMAL_DIGIT.test(String.fromCharCode(code - value - 1))) {
            value++;
        }
    }
    return value < radix ? value : -1;
}

/**
 * Compares two strings ignoring case, as {@code String.compareToIgnoreCase(String)} does: character by character,
 * through upper case and then lower case.
 *
 * @param {string} left the first string.
 * @param {string} right the second string.
 * @return {number} a negative number, zero or a positive number.
 */
export function compareToIgnoreCase(left, right) {
    const limit = Math.min(left.length, right.length);
    for (let i = 0; i < limit; i++) {
        let c1 = left.charAt(i);
        let c2 = right.charAt(i);
        if (c1 !== c2) {
            c1 = toLowerCase(toUpperCase(c1));
            c2 = toLowerCase(toUpperCase(c2));
            if (c1 !== c2) {
                return c1.charCodeAt(0) - c2.charCodeAt(0);
            }
        }
    }
    return left.length - right.length;
}

/**
 * Computes {@code String.hashCode()}.
 *
 * @param {string} value the string.
 * @return {number} the hash code, as a signed 32-bit integer.
 */
export function stringHashCode(value) {
    let hash = 0;
    for (let i = 0; i < value.length; i++) {
        hash = Math.imul(31, hash) + value.charCodeAt(i) | 0;
    }
    return hash;
}

/**
 * Computes {@code Objects.hash(Object...)}, which is {@code Arrays.hashCode(Object[])}.
 *
 * @param {...?number} hashes the hash codes of the elements, null for a null element.
 * @return {number} the hash code, as a signed 32-bit integer.
 */
export function arrayHashCode(...hashes) {
    let result = 1;
    for (const hash of hashes) {
        result = Math.imul(31, result) + (hash === null ? 0 : hash) | 0;
    }
    return result;
}

/**
 * Removes leading and trailing characters that are not greater than a space, as {@code String.trim()} does.
 *
 * @param {string} value the string.
 * @return {string} the trimmed string.
 */
export function trim(value) {
    let start = 0;
    let end = value.length;
    while (start < end && value.charCodeAt(start) <= 0x20) {
        start++;
    }
    while (start < end && value.charCodeAt(end - 1) <= 0x20) {
        end--;
    }
    return value.substring(start, end);
}

/**
 * Builds a string of repeated characters, as {@code new String(new char[len])} filled with the character does, and
 * throws like the JVM when the length is negative.
 *
 * @param {number} len the length of the string.
 * @param {string} fillChar the character to repeat.
 * @return {string} the string.
 */
export function newCharArray(len, fillChar) {
    if (len < 0) {
        throw new NegativeArraySizeException(String(len));
    }
    return fillChar.repeat(len);
}

/**
 * Returns the character at an index, as {@code String.charAt(int)} does.
 *
 * @param {string} value the string.
 * @param {number} index the index.
 * @return {string} the character.
 */
export function charAt(value, index) {
    if (index < 0 || index >= value.length) {
        throw new StringIndexOutOfBoundsException(`Index ${index} out of bounds for length ${value.length}`);
    }
    return value.charAt(index);
}

/**
 * Returns the element at an index of a list, as {@code List.get(int)} does.
 *
 * @template T
 * @param {T[]} list the list.
 * @param {number} index the index.
 * @return {T} the element.
 */
export function listGet(list, index) {
    if (index < 0 || index >= list.length) {
        throw new IndexOutOfBoundsException(`Index ${index} out of bounds for length ${list.length}`);
    }
    return list[index];
}

/**
 * Narrows a floating-point value to an {@code int}, as a cast in Java does: a value out of range saturates and a
 * value that is not a number becomes zero.
 *
 * @param {number} value the value to narrow.
 * @return {number} the int.
 */
export function toInt(value) {
    if (Number.isNaN(value)) {
        return 0;
    }
    if (value >= INT_MAX_VALUE) {
        return INT_MAX_VALUE;
    }
    if (value <= INT_MIN_VALUE) {
        return INT_MIN_VALUE;
    }
    return Math.trunc(value);
}

/**
 * Returns a part of a string, as {@code String.substring(int, int)} does, which insists on an ordered range.
 *
 * @param {string} value the string.
 * @param {number} begin the index of the first character.
 * @param {number} end the index after the last character.
 * @return {string} the part of the string.
 */
export function substring(value, begin, end) {
    if (begin < 0 || end > value.length || begin > end) {
        throw new StringIndexOutOfBoundsException(`begin ${begin}, end ${end}, length ${value.length}`);
    }
    return value.substring(begin, end);
}

/**
 * A {@code StringBuilder}, the {@code Appendable} the help package writes to.
 */
export class StringBuilder {
    /**
     * Constructs a builder over an initial text.
     *
     * @param {string} [initial] the initial content.
     */
    constructor(initial = '') {
        this.value = initial;
    }

    /**
     * Appends text, or a part of it, as {@code Appendable.append} does.
     *
     * @param {?string} text the text to append, which appends "null" when it is null.
     * @param {number} [start] the index of the first character to append.
     * @param {number} [end] the index after the last character to append.
     * @return {StringBuilder} this.
     */
    append(text, start, end) {
        const value = text === null ? 'null' : text;
        if (start === undefined) {
            this.value += value;
            return this;
        }
        if (start < 0 || start > end || end > value.length) {
            throw new IndexOutOfBoundsException(`Range [${start}, ${end}) out of bounds for length ${value.length}`);
        }
        this.value += value.substring(start, end);
        return this;
    }

    /**
     * Returns the content of this builder.
     *
     * @return {string} the content.
     */
    toString() {
        return this.value;
    }
}

/**
 * Sorts a list in place with a comparator, as {@code List.sort(Comparator)} does with its stable sort.
 *
 * @template T
 * @param {T[]} list the list to sort.
 * @param {?function(T, T): number} comparator the comparator, or null to keep the order.
 * @return {T[]} the list.
 */
export function sort(list, comparator) {
    if (comparator !== null) {
        list.sort(comparator);
    }
    return list;
}
