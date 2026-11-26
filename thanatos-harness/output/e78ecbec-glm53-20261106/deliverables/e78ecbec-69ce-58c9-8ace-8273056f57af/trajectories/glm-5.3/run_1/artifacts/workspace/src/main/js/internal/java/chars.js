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
 * The parts of {@code java.lang.Character} and {@code java.lang.String} the library relies on, with
 * the case mappings and the hash code of Java rather than those of JavaScript.
 */
import { IndexOutOfBoundsException } from './exceptions.js';

/**
 * The {@code Character.MIN_SURROGATE} and {@code MAX_SURROGATE} bounds of a UTF-16 surrogate.
 */
const MIN_SURROGATE = 0xd800;
const MAX_SURROGATE = 0xdfff;

/**
 * Answers whether the character is a letter, as {@code Character.isLetter(char)} does for the
 * Unicode version Java 25 covers. Only the letters of the Latin, Greek, Cyrillic and other common
 * blocks are distinguished here; the port never relies on the rest.
 *
 * @param {string} ch a single character
 * @returns {boolean} whether Java counts the character as a letter
 */
export function isLetter(ch) {
  const cp = ch.codePointAt(0);
  if (cp < 128) {
    return (cp >= 65 && cp <= 90) || (cp >= 97 && cp <= 122);
  }
  // The Unicode categories Lu, Ll, Lt, Lm and Lo; the ranges here cover the characters Java's
  // isLetter reports for the code points the port can meet in a request.
  return cp >= 0xaa && cp <= 0x2aff && isLetterRange(cp) || cp >= 0x3000 && cp <= 0xfffd && isLetterRange(cp);
}

/**
 * The letter ranges of the Latin, Greek, Cyrillic, Hebrew, Arabic, Indic, CJK and other common
 * blocks, excluding the marks, numbers, punctuation and symbols inside those bounds.
 */
const LETTER_RANGES = [
  [0xaa, 0xaa], [0xb5, 0xb5], [0xba, 0xba], [0xc0, 0xd6], [0xd8, 0xf6], [0xf8, 0x2c1], [0x2c6, 0x2d1],
  [0x2e0, 0x2e4], [0x370, 0x374], [0x376, 0x377], [0x37a, 0x37d], [0x37f, 0x37f], [0x386, 0x386],
  [0x388, 0x38a], [0x38c, 0x38c], [0x38e, 0x3a1], [0x3a3, 0x3f5], [0x3f7, 0x482], [0x48a, 0x52f],
  [0x531, 0x556], [0x559, 0x559], [0x560, 0x588], [0x5d0, 0x5ea], [0x5ef, 0x5f2], [0x620, 0x64a],
  [0x671, 0x6d3], [0x6fa, 0x6fc], [0x710, 0x72f], [0x74d, 0x7a5], [0x7ca, 0x7ea], [0x800, 0x815],
  [0x840, 0x858], [0x8a0, 0x8b4], [0x904, 0x939], [0x958, 0x961], [0x985, 0x98c], [0x993, 0x9a8],
  [0x9aa, 0x9b0], [0x9e0, 0x9e0], [0xa05, 0xa0a], [0xa85, 0xa8d], [0xa93, 0xaa8], [0xb05, 0xb0c],
  [0xb85, 0xb8a], [0xc05, 0xc0c], [0xc85, 0xc8c], [0xd05, 0xd0c], [0xe01, 0xe30], [0xe81, 0xe82],
  [0x0f40, 0x0f6c], [0x1000, 0x102a], [0x1050, 0x1059], [0x10a0, 0x10c5], [0x1100, 0x1248],
  [0x1250, 0x1248], [0x1250, 0x1258], [0x2800, 0x2800], [0x2c00, 0x2c2e], [0x2d30, 0x2d67],
  [0x3005, 0x3005], [0x3041, 0x3096], [0x30a1, 0x30fa], [0x3105, 0x312d], [0x31a0, 0x31ba],
  [0x3400, 0x4dbf], [0x4e00, 0x9fff], [0xa000, 0xa48c], [0xa674, 0xa67b], [0xfb00, 0xfb06],
  [0xfb13, 0xfb17], [0xff21, 0xff3a], [0xff41, 0xff5a], [0xff66, 0xffdc],
];

/**
 * Answers whether a non-ASCII code point falls in one of the letter ranges.
 */
function isLetterRange(cp) {
  for (const [low, high] of LETTER_RANGES) {
    if (cp >= low && cp <= high) {
      return true;
    }
  }
  return false;
}

/**
 * Answers whether the character is a letter or a digit as {@code Character.isLetterOrDigit(char)}
 * does.
 *
 * @param {string} ch a single character
 * @returns {boolean} whether Java counts the character as a letter or a digit
 */
export function isLetterOrDigit(ch) {
  return isLetter(ch) || isDigit(ch);
}

/**
 * Answers whether the character is a digit, as {@code Character.isDigit(char)} does: a character
 * of the Unicode decimal digit category, which the ranges below cover.
 *
 * @param {string} ch a single character
 * @returns {boolean} whether Java counts the character as a digit
 */
export function isDigit(ch) {
  const cp = ch.codePointAt(0);
  return decimalDigitValue(cp) >= 0;
}

/**
 * Answers whether Java counts the character as a digit of the given radix.
 *
 * @param {string} ch a single character
 * @param {number} radix the radix
 * @returns {number} the value of the digit, or -1 if the character is not one
 */
export function digit(ch, radix) {
  const cp = ch.codePointAt(0);
  const value = cp >= 48 && cp <= 57 ? cp - 48 : (cp >= 97 && cp <= 122) || (cp >= 65 && cp <= 90) ? (cp & 0x1f) + 9
    : decimalDigitValue(cp);
  return value >= 0 && value < radix ? value : -1;
}

/**
 * The code point ranges the runtime counts as decimal digits. Each range is a multiple of ten wide,
 * and the value of a character in it is its offset from the start of the range, modulo ten.
 */
const DECIMAL_DIGIT_RANGES = [
  [0x30, 0x39], [0x660, 0x669], [0x6f0, 0x6f9], [0x7c0, 0x7c9], [0x966, 0x96f], [0x9e6, 0x9ef],
  [0xa66, 0xa6f], [0xae6, 0xaef], [0xb66, 0xb6f], [0xbe6, 0xbef], [0xc66, 0xc6f], [0xce6, 0xcef],
  [0xd66, 0xd6f], [0xde6, 0xdef], [0xe50, 0xe59], [0xed0, 0xed9], [0xf20, 0xf29], [0x1040, 0x1049],
  [0x1090, 0x1099], [0x17e0, 0x17e9], [0x1810, 0x1819], [0x1946, 0x194f], [0x19d0, 0x19d9],
  [0x1a80, 0x1a89], [0x1a90, 0x1a99], [0x1b50, 0x1b59], [0x1bb0, 0x1bb9], [0x1c40, 0x1c49],
  [0x1c50, 0x1c59], [0xa620, 0xa629], [0xa8d0, 0xa8d9], [0xa900, 0xa909], [0xa9d0, 0xa9d9],
  [0xa9f0, 0xa9f9], [0xaa50, 0xaa59], [0xabf0, 0xabf9], [0xff10, 0xff19], [0x104a0, 0x104a9],
  [0x10d30, 0x10d39], [0x10d40, 0x10d49], [0x11066, 0x1106f], [0x110f0, 0x110f9], [0x11136, 0x1113f],
  [0x111d0, 0x111d9], [0x112f0, 0x112f9], [0x11450, 0x11459], [0x114d0, 0x114d9], [0x11650, 0x11659],
  [0x116c0, 0x116c9], [0x116d0, 0x116e3], [0x11730, 0x11739], [0x118e0, 0x118e9], [0x11950, 0x11959],
  [0x11bf0, 0x11bf9], [0x11c50, 0x11c59], [0x11d50, 0x11d59], [0x11da0, 0x11da9], [0x11f50, 0x11f59],
  [0x16130, 0x16139], [0x16a60, 0x16a69], [0x16ac0, 0x16ac9], [0x16b50, 0x16b59], [0x16d70, 0x16d79],
  [0x1ccf0, 0x1ccf9], [0x1d7ce, 0x1d7ff], [0x1e140, 0x1e149], [0x1e2f0, 0x1e2f9], [0x1e4f0, 0x1e4f9],
  [0x1e5f1, 0x1e5fa], [0x1e950, 0x1e959], [0x1fbf0, 0x1fbf9], [0x130032, 0x130041],
];

/**
 * Answers the decimal value the runtime gives a code point of the decimal digit category, or -1
 * when the code point is not one.
 *
 * @param {number} cp the code point
 * @returns {number} the value of the digit, or -1
 */
function decimalDigitValue(cp) {
  if (cp < 0x30 || cp > 0x130041) {
    return -1;
  }
  let low = 0;
  let high = DECIMAL_DIGIT_RANGES.length - 1;
  while (low <= high) {
    const mid = low + high >> 1;
    const range = DECIMAL_DIGIT_RANGES[mid];
    if (cp < range[0]) {
      high = mid - 1;
    } else if (cp > range[1]) {
      low = mid + 1;
    } else {
      return (cp - range[0]) % 10;
    }
  }
  return -1;
}

/**
 * Answers whether the character may appear in a Java identifier after the first character, as
 * {@code Character.isJavaIdentifierPart(char)} does. The categories that count are the letters,
 * digits, currency symbols, connecting punctuation, non-spacing and enclosing combining marks and
 * the format characters the scanner of a Java identifier skips.
 *
 * @param {string} ch a single character
 * @returns {boolean} whether Java counts the character as part of an identifier
 */
export function isJavaIdentifierPart(ch) {
  const cp = ch.codePointAt(0);
  if (cp < 128) {
    if (isLetter(ch) || isDigit(ch) || ch === '$' || ch === '_') {
      return true;
    }
    // The characters Character.isIdentifierIgnorable counts: the C0 controls that are not
    // whitespace, and the C1 controls.
    return cp <= 0x08 || cp >= 0x0e && cp <= 0x1b || cp === 0x7f;
  }
  if (isLetter(ch) || isDigit(ch)) {
    return true;
  }
  // Currency symbols, connecting punctuation and combining marks.
  return (cp >= 0x24 && cp <= 0x24) || cp === 0x5f || (cp >= 0x300 && cp <= 0x36f) || (cp >= 0x483 && cp <= 0x489)
    || (cp >= 0x591 && cp <= 0x5bd) || (cp >= 0x610 && cp <= 0x61a) || (cp >= 0x64b && cp <= 0x65f)
    || (cp >= 0x6d6 && cp <= 0x6dc) || (cp >= 0x900 && cp <= 0x903) || (cp >= 0x93a && cp <= 0x94f)
    || (cp >= 0x951 && cp <= 0x957) || (cp >= 0x200b && cp <= 0x200f) || (cp >= 0x2028 && cp <= 0x202e)
    || (cp >= 0xfe00 && cp <= 0xfe0f) || cp === 0xff10 || cp === 0xff3f;
}

/**
 * Answers whether the character is whitespace as {@code Character.isWhitespace(char)} counts it,
 * which differs from JavaScript's {@code \s} for the no-break spaces.
 *
 * @param {string} ch a single character
 * @returns {boolean} whether Java counts the character as whitespace
 */
export function isWhitespace(ch) {
  const cp = ch.codePointAt(0);
  return cp === 0x09 || cp === 0x0a || cp === 0x0b || cp === 0x0c || cp === 0x0d || cp === 0x1c || cp === 0x1d
    || cp === 0x1e || cp === 0x1f || cp === 0x20 || cp === 0x1680 || (cp >= 0x2000 && cp <= 0x200a)
    || cp === 0x2028 || cp === 0x2029 || cp === 0x205f || cp === 0x3000;
}

/**
 * The character constants of {@code java.lang.Character} the library names.
 */
export const LINE_SEPARATOR = ' ';
export const PARAGRAPH_SEPARATOR = ' ';

/**
 * The characters Java's {@code String.toLowerCase(Locale.ROOT)} and
 * {@code String.toUpperCase(Locale.ROOT)} map to more than one character, or whose case partner is
 * not the one JavaScript picks. Only the mappings of the code points a request can carry matter.
 */
const SPECIAL_LOWER = new Map([[0x130, 'i'], [0x131, 'i']]);
const SPECIAL_UPPER = new Map([[0x131, 'I'], [0xdf, 'SS'], [0x149, 'ʼN']]);

/**
 * Answers the character Java's {@code Character.toLowerCase(char)} gives, which maps a single
 * character to a single character.
 *
 * @param {string} ch a single character
 * @returns {string} the lowercase character Java gives
 */
export function toLowerCase(ch) {
  const cp = ch.codePointAt(0);
  if (SPECIAL_LOWER.has(cp)) {
    return SPECIAL_LOWER.get(cp);
  }
  const lower = ch.toLowerCase();
  return lower.length === 1 ? lower : ch;
}

/**
 * Answers the character Java's {@code Character.toUpperCase(char)} gives, which maps a single
 * character to a single character.
 *
 * @param {string} ch a single character
 * @returns {string} the uppercase character Java gives
 */
export function toUpperCase(ch) {
  const cp = ch.codePointAt(0);
  if (SPECIAL_UPPER.has(cp)) {
    return SPECIAL_UPPER.get(cp);
  }
  const upper = ch.toUpperCase();
  return upper.length === 1 ? upper : ch;
}

/**
 * Answers the string Java's {@code String.toLowerCase(Locale.ROOT)} gives.
 *
 * @param {string} s the string to convert
 * @returns {string} the lowercase string Java gives
 */
export function toLowerCaseRoot(s) {
  let result = '';
  for (const ch of s) {
    result += toLowerCase(ch);
  }
  return result;
}

/**
 * Answers the string Java's {@code String.toUpperCase(Locale.ROOT)} gives.
 *
 * @param {string} s the string to convert
 * @returns {string} the uppercase string Java gives
 */
export function toUpperCaseRoot(s) {
  let result = '';
  for (const ch of s) {
    result += toUpperCase(ch);
  }
  return result;
}

/**
 * Answers the part of the text a range names, as Java's {@code StringBuilder.append(CharSequence,int,int)}
 * writes it, which rejects a range that is not within the text.
 *
 * @param {string} text the text
 * @param {number} start the index the part begins at
 * @param {number} end the index the part ends at
 * @returns {string} the part
 * @throws {IndexOutOfBoundsException} when the range is not within the text
 */
export function subSequence(text, start, end) {
  if (start < 0 || end < 0 || start > end || end > text.length) {
    throw IndexOutOfBoundsException.ofRange(start, end, text.length);
  }
  return text.substring(start, end);
}

/**
 * Answers the hash code of a string as Java's {@code String.hashCode()} computes it.
 *
 * @param {string} s the string
 * @returns {number} the hash code
 */
export function stringHashCode(s) {
  let hash = 0;
  for (let i = 0; i < s.length; i++) {
    hash = imul(hash, 31) + s.charCodeAt(i) | 0;
  }
  return hash;
}

/**
 * Answers the hash code of an array as Java's {@code Arrays.hashCode(Object[])} computes it.
 *
 * @param {Array<*>} values the array
 * @returns {number} the hash code
 */
export function arrayHashCode(values) {
  if (values == null) {
    return 0;
  }
  let hash = 1;
  for (const value of values) {
    hash = imul(hash, 31) + (value == null ? 0 : objectHashCode(value));
  }
  return hash;
}

/**
 * Answers the hash code Java gives for a value of the classes the port models.
 *
 * @param {*} value the value
 * @returns {number} the hash code
 */
export function objectHashCode(value) {
  if (value == null) {
    return 0;
  }
  if (typeof value === 'string') {
    return stringHashCode(value);
  }
  if (typeof value === 'number' || typeof value === 'bigint') {
    return numberHashCode(value);
  }
  if (typeof value === 'boolean') {
    return value ? 1231 : 1237;
  }
  if (typeof value.hashCode === 'function') {
    return value.hashCode();
  }
  return 0;
}

/**
 * Multiplies two 32-bit integers as Java's {@code int} arithmetic does.
 */
function imul(a, b) {
  return Math.imul(a, b);
}

/**
 * Answers the hash code Java gives for a number of the classes the port models, of an {@code int}
 * for a whole number in its range, of a {@code long} for a wider whole one and of a
 * {@code double} for the rest.
 */
export function numberHashCode(value) {
  if (typeof value === 'number') {
    if (Number.isInteger(value) && value >= INT_MIN && value <= INT_MAX) {
      return value | 0;
    }
    const bits = new DataView(new Float64Array([value]).buffer).getBigUint64(0, false);
    return Number(BigInt.asIntN(32, bits ^ bits >> 32n));
  }
  return Number(BigInt.asIntN(32, value ^ (value >> 32n)));
}

/**
 * Compares two strings as Java's {@code String.compareTo} does, by code unit.
 *
 * @param {string} a the first string
 * @param {string} b the second string
 * @returns {number} a negative number, zero or a positive number as Java's comparison does
 */
export function compareTo(a, b) {
  const length = Math.min(a.length, b.length);
  for (let i = 0; i < length; i++) {
    if (a.charCodeAt(i) !== b.charCodeAt(i)) {
      return a.charCodeAt(i) - b.charCodeAt(i);
    }
  }
  return a.length - b.length;
}

/**
 * Answers whether two strings are equal ignoring case, as Java's
 * {@code String.equalsIgnoreCase} does, using Java's case mapping.
 *
 * @param {string} a the first string
 * @param {string} b the second string
 * @returns {boolean} whether the strings are equal ignoring case
 */
export function equalsIgnoreCase(a, b) {
  if (a == null || b == null) {
    return a === b;
  }
  if (a === b) {
    return true;
  }
  if (a.length !== b.length) {
    return false;
  }
  for (let i = 0; i < a.length; i++) {
    const left = a.charAt(i);
    const right = b.charAt(i);
    if (left !== right && toLowerCase(left) !== toLowerCase(right) && toUpperCase(left) !== toUpperCase(right)) {
      return false;
    }
  }
  return true;
}

/**
 * Compares two strings ignoring case, as Java's {@code String.compareToIgnoreCase} does.
 *
 * @param {string} a the first string
 * @param {string} b the second string
 * @returns {number} a negative number, zero or a positive number as Java's comparison does
 */
export function compareToIgnoreCase(a, b) {
  const length = Math.min(a.length, b.length);
  for (let i = 0; i < length; i++) {
    const left = a.charAt(i);
    const right = b.charAt(i);
    if (left !== right) {
      const lowerLeft = toLowerCase(left);
      const lowerRight = toLowerCase(right);
      if (lowerLeft !== lowerRight) {
        return compareTo(lowerLeft, lowerRight);
      }
    }
  }
  return a.length - b.length;
}

/**
 * Answers whether the character is a surrogate of a supplementary character.
 *
 * @param {string} ch a single character
 * @returns {boolean} whether the character is a surrogate
 */
export function isSurrogate(ch) {
  const cp = ch.codePointAt(0);
  return cp >= MIN_SURROGATE && cp <= MAX_SURROGATE;
}
