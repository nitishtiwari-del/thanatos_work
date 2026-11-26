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
 * The numbers of {@code java.lang} and {@code java.math} that the library converts option values to, with Java's
 * parsing rules, messages and string renderings. Every value knows the binary name of its Java class.
 */

import { NumberFormatException, IllegalArgumentException, NullPointerException,
  StringIndexOutOfBoundsException } from './exceptions.js';
import { digit, isDigit } from './chars.js';

/** The largest and smallest values of Java's {@code int}. */
export const INT_MAX = 0x7fffffff;
export const INT_MIN = -0x80000000;

/**
 * Answers the number a Java string of decimal digits stands for, or -1 if the character is not one.
 *
 * @param {string} ch a single character
 * @param {number} radix the radix
 * @returns {number} the value of the digit, or -1
 */
function digitValue(ch, radix) {
  return digit(ch, radix);
}

/**
 * Parses an {@code int} as Java's {@code Integer.parseInt(String)} does, with its error message.
 *
 * @param {string} s the string to parse
 * @returns {number} the parsed value
 * @throws {NumberFormatException} when the string is not an {@code int}
 */
export function parseInt(s) {
  const value = parseWide(s, 10);
  if (value < INT_MIN || value > INT_MAX) {
    throw NumberFormatException.forInputString(s);
  }
  return Number(value) | 0;
}

/**
 * Parses an {@code int} of the given radix as Java's {@code Integer.parseInt(String, int)} does.
 *
 * @param {string} s the string to parse
 * @param {number} radix the radix
 * @returns {number} the parsed value
 * @throws {NumberFormatException} when the string is not an {@code int} of the radix
 */
export function parseIntRadix(s, radix) {
  const value = parseWide(s, radix);
  if (value < INT_MIN || value > INT_MAX) {
    throw NumberFormatException.forInputString(s, radix);
  }
  return Number(value) | 0;
}

/**
 * Parses a {@code long} as Java's {@code Long.parseLong(String)} does, with its error message.
 *
 * @param {string} s the string to parse
 * @returns {bigint} the parsed value
 * @throws {NumberFormatException} when the string is not a {@code long}
 */
export function parseLong(s) {
  const value = parseWide(s, 10);
  if (value < -0x8000000000000000n || value > 0x7fffffffffffffffn) {
    throw NumberFormatException.forInputString(s);
  }
  return BigInt(value);
}

/**
 * Parses a signed integer of the given radix of any size, as Java's integer parsers do: no grouping, one optional
 * sign, at least one digit.
 *
 * @param {string} s the string to parse
 * @param {number} radix the radix
 * @returns {bigint} the parsed value
 * @throws {NumberFormatException} when the string is not a signed integer of the radix
 */
function parseWide(s, radix) {
  if (s == null) {
    throw NumberFormatException.forNullString();
  }
  if (s.length === 0) {
    throw NumberFormatException.forInputString(s, radix);
  }
  let cursor = 0;
  let negative = false;
  if (s.charAt(0) === '-') {
    negative = true;
    cursor = 1;
  } else if (s.charAt(0) === '+') {
    cursor = 1;
  }
  if (cursor === s.length) {
    throw NumberFormatException.forInputString(s, radix);
  }
  let value = 0n;
  for (let i = cursor; i < s.length; i++) {
    const digit = digitValue(s.charAt(i), radix);
    if (digit < 0) {
      throw NumberFormatException.forInputString(s, radix);
    }
    value = value * BigInt(radix) + BigInt(digit);
  }
  return negative ? -value : value;
}

/**
 * Parses a {@code byte} as Java's {@code Byte.parseByte(String)} does, with its out-of-range message.
 *
 * @param {string} s the string to parse
 * @returns {number} the parsed value
 * @throws {NumberFormatException} when the string is not a {@code byte}
 */
export function parseByte(s) {
  const value = parseInt(s);
  if (value < -128 || value > 127) {
    throw new NumberFormatException(`Value out of range. Value:"${s}" Radix:10`);
  }
  return value;
}

/**
 * Parses a {@code short} as Java's {@code Short.parseShort(String)} does, with its out-of-range message.
 *
 * @param {string} s the string to parse
 * @returns {number} the parsed value
 * @throws {NumberFormatException} when the string is not a {@code short}
 */
export function parseShort(s) {
  const value = parseInt(s);
  if (value < -0x8000 || value > 0x7fff) {
    throw new NumberFormatException(`Value out of range. Value:"${s}" Radix:10`);
  }
  return value;
}

/**
 * Parses a character as the library's {@code Character} converter does: {@code "\\u"} followed by hexadecimal digits,
 * or the first character.
 *
 * @param {string} s the string to parse
 * @returns {string} the character
 * @throws {NumberFormatException} when the hexadecimal digits are not a number
 */
export function parseCharacter(s) {
  if (s.startsWith('\\u')) {
    const digits = s.substring(2);
    const value = parseIntRadix(digits, 16);
    if (value < 0 || value > 0x10ffff) {
      throw new IllegalArgumentException(`Not a valid Unicode code point: 0x${toUnsignedHex(value)}`);
    }
    // the runtime turns a code point into its characters, whose first a lone surrogate is too
    return (value <= 0xffff ? String.fromCharCode(value) : String.fromCodePoint(value)).charAt(0);
  }
  if (s.length === 0) {
    throw new StringIndexOutOfBoundsException(0, 0);
  }
  return s.charAt(0);
}

/** Answers the hexadecimal rendering of a code point as Java prints it for an invalid one. */
function toUnsignedHex(value) {
  return (value < 0 ? BigInt.asUintN(32, BigInt(value)) : BigInt(value)).toString(16).toUpperCase();
}

/**
 * Parses a {@code double} as Java's {@code Double.parseDouble(String)} does: surrounding whitespace is allowed, and
 * the string may end in {@code d} or {@code f} and use hexadecimal notation.
 *
 * @param {string} s the string to parse
 * @returns {number} the parsed value
 * @throws {NumberFormatException} when the string is not a {@code double}
 */
export function parseDouble(s) {
  if (s == null) {
    throw new NullPointerException(null);
  }
  const trimmed = trim(s);
  if (trimmed.length === 0) {
    throw new NumberFormatException('empty String');
  }
  let rest = trimmed;
  let negative = false;
  if (rest.length > 0 && (rest.charAt(0) === '+' || rest.charAt(0) === '-')) {
    negative = rest.charAt(0) === '-';
    rest = rest.substring(1);
  }
  if (equalsIgnoreCase(rest, 'NaN')) {
    return NaN;
  }
  if (equalsIgnoreCase(rest, 'Infinity')) {
    return negative ? -Infinity : Infinity;
  }
  const body = rest.endsWith('d') || rest.endsWith('D') || rest.endsWith('f') || rest.endsWith('F')
    ? rest.substring(0, rest.length - 1) : rest;
  const value = parseDecimal(body, trimmed);
  return negative ? -value : value;
}

/**
 * Parses a {@code float} as Java's {@code Float.parseFloat(String)} does, rounding to the nearest {@code float}.
 *
 * @param {string} s the string to parse
 * @returns {number} the parsed value
 * @throws {NumberFormatException} when the string is not a {@code float}
 */
export function parseFloat(s) {
  return Math.fround(parseDouble(s));
}

/**
 * Parses a decimal or hexadecimal floating-point literal, as Java's {@code Double.parseDouble} does after the sign,
 * suffix and {@code NaN} or {@code Infinity} are handled.
 */
function parseDecimal(body, original) {
  if (body.length === 0) {
    throw NumberFormatException.forInputString(original);
  }
  if (body.startsWith('0x') || body.startsWith('0X')) {
    return parseHexFloat(body, original);
  }
  if (count(body, '.') > 1) {
    throw new NumberFormatException('multiple points');
  }
  let index = 0;
  let digits = 0;
  while (index < body.length && digitValue(body.charAt(index), 10) >= 0) {
    index++;
    digits++;
  }
  if (index < body.length && body.charAt(index) === '.') {
    index++;
    while (index < body.length && digitValue(body.charAt(index), 10) >= 0) {
      index++;
      digits++;
    }
  }
  if (digits === 0) {
    throw NumberFormatException.forInputString(original);
  }
  if (index < body.length && (body.charAt(index) === 'e' || body.charAt(index) === 'E')) {
    index++;
    if (index < body.length && (body.charAt(index) === '+' || body.charAt(index) === '-')) {
      index++;
    }
    let exponentDigits = 0;
    while (index < body.length && digitValue(body.charAt(index), 10) >= 0) {
      index++;
      exponentDigits++;
    }
    if (exponentDigits === 0) {
      throw NumberFormatException.forInputString(original);
    }
  }
  if (index !== body.length) {
    throw new NumberFormatException(`For input string: "${original}"`);
  }
  return Number(body);
}

/** Parses the hexadecimal floating-point literals Java's {@code Double.parseDouble} accepts. */
function parseHexFloat(body, original) {
  let rest = body.substring(2);
  let index = 0;
  let digits = 0;
  while (index < rest.length && digitValue(rest.charAt(index), 16) >= 0) {
    index++;
    digits++;
  }
  let fractionDigits = 0;
  if (index < rest.length && rest.charAt(index) === '.') {
    if (count(rest, '.') > 1) {
      throw new NumberFormatException('multiple points');
    }
    index++;
    while (index < rest.length && digitValue(rest.charAt(index), 16) >= 0) {
      index++;
      digits++;
      fractionDigits++;
    }
  }
  if (digits === 0) {
    throw NumberFormatException.forInputString(original);
  }
  const mantissaEnd = index;
  let exponent = 0;
  if (index < rest.length && (rest.charAt(index) === 'p' || rest.charAt(index) === 'P')) {
    index++;
    let negative = false;
    if (index < rest.length && (rest.charAt(index) === '+' || rest.charAt(index) === '-')) {
      negative = rest.charAt(index) === '-';
      index++;
    }
    let exponentDigits = 0;
    let value = 0;
    while (index < rest.length && digitValue(rest.charAt(index), 10) >= 0) {
      value = value * 10 + digitValue(rest.charAt(index), 10);
      index++;
      exponentDigits++;
    }
    if (exponentDigits === 0) {
      throw NumberFormatException.forInputString(original);
    }
    exponent = negative ? -value : value;
  } else {
    throw NumberFormatException.forInputString(original);
  }
  if (index !== rest.length) {
    throw NumberFormatException.forInputString(original);
  }
  const dot = rest.indexOf('.');
  const integerPart = dot >= 0 ? rest.substring(0, dot) : rest.substring(0, mantissaEnd);
  const fractionPart = dot >= 0 ? rest.substring(dot + 1, mantissaEnd) : '';
  const mantissa = integerPart.length + fractionPart.length === 0 ? 0 : Number('0x' + integerPart + fractionPart);
  return mantissa * Math.pow(2, exponent - 4 * fractionDigits);
}

/**
 * Answers the number of occurrences of a character in a string.
 *
 * @param {string} s the string
 * @param {string} c the character
 * @returns {number} the count
 */
function count(s, c) {
  let n = 0;
  for (let i = 0; i < s.length; i++) {
    if (s.charAt(i) === c) {
      n++;
    }
  }
  return n;
}

/** Answers whether the two strings are equal ignoring case. */
function equalsIgnoreCase(a, b) {
  if (a === b) {
    return true;
  }
  if (a.length !== b.length) {
    return false;
  }
  return a.toLowerCase() === b.toLowerCase();
}

/** Answers the string Java's {@code String.trim()} gives. */
function trim(s) {
  let start = 0;
  let end = s.length;
  while (start < end && s.charCodeAt(start) <= 0x20) {
    start++;
  }
  while (end > start && s.charCodeAt(end - 1) <= 0x20) {
    end--;
  }
  return s.substring(start, end);
}

/**
 * The constants the runtime scales a subnormal by when it renders one: the decimal exponent, which it takes from
 * the binary exponent alone, the factor its fixed point arithmetic multiplies with, and the significands it scales
 * by ten first, so that they do not render with a single digit. A {@code double} needs the two halves of a hundred
 * twenty eight bit factor, a {@code float} a single sixty four bit one.
 */
const SUBNORMAL_H10 = { double: -324, float: -45 };
const SUBNORMAL_G1 = { double: 5696189077778435540n, float: 6462348535570528709n + 1n };
const SUBNORMAL_G0 = 6557778377634271669n;
const SUBNORMAL_SHIFT = { double: 4n, float: 33n };
const SUBNORMAL_SCALED_BELOW = { double: 3n, float: 8n };

/**
 * Answers the runtime's scaling of {@code x} for a subnormal, in the fixed point arithmetic the runtime uses: the
 * quotient's low bit is set whenever the product leaves a remainder, which is why the values the runtime compares
 * are always odd, and which lets it tell the neighbours of the value apart without ever meeting an exact half.
 *
 * @param {boolean} isFloat whether a {@code float} is rendered, whose factor is a single sixty four bit number
 * @param {bigint} x the significand to scale
 * @returns {bigint} the scaled value
 */
function scaledSubnormal(isFloat, x) {
  const g1 = SUBNORMAL_G1[isFloat ? 'float' : 'double'];
  if (isFloat) {
    const high = BigInt.asUintN(64, g1 * x >> 64n);
    return BigInt.asUintN(32, high >> 31n | ((high & 0xffffffffn) >= 1n ? 1n : 0n));
  }
  const g0 = SUBNORMAL_G0;
  const high64 = v => BigInt.asUintN(64, v >> 64n);
  const t1 = high64(g0 * x);
  const lo = BigInt.asUintN(64, g1 * x);
  const t2 = high64(g1 * x);
  const mid = BigInt.asUintN(64, (lo >> 1n) + t1);
  const top = BigInt.asUintN(64, t2 + (mid >> 63n));
  return BigInt.asUintN(64, top | ((mid & (1n << 64n) - 1n) >= 1n ? 1n : 0n));
}

/**
 * Answers the digits a subnormal renders with, following the runtime's rendering exactly: it scales the value by
 * the power of ten the binary exponent names, whatever the value is, drops at most the last digit of the scaled
 * significand, and keeps the digit the interval accepts or, when it accepts both, the one the value lies closer
 * to. The runtime scales the smallest significands by ten first, which is why they render with two digits.
 *
 * @param {bigint} fraction the significand of the subnormal, at least one
 * @param {boolean} isFloat whether a {@code float} is rendered
 * @returns {{digits: string, exponent: number}} the digits and the position of their leading one
 */
function subnormalDigits(fraction, isFloat) {
  const kind = isFloat ? 'float' : 'double';
  const h10 = SUBNORMAL_H10[kind];
  // the runtime scales the smallest significands by ten and names the exponent one less
  const scaled = fraction < SUBNORMAL_SCALED_BELOW[kind];
  const c = scaled ? 10n * fraction : fraction;
  const p = scaled ? -1 : 0;
  const i = c & 1n;
  const c2 = c << 2n;
  const mMinus = c2 - 2n;
  const mPlus = c2 + 2n;
  const shift = SUBNORMAL_SHIFT[kind];
  const vb = scaledSubnormal(isFloat, c2 << shift);
  const vnb = scaledSubnormal(isFloat, mMinus << shift);
  const vpb = scaledSubnormal(isFloat, mPlus << shift);
  let s = vb >> 2n;
  if (s >= 100n) {
    // the last digit of the significand may vanish when the interval accepts the group without it
    const t = 10n * (s / 10n);
    const tp = t + 10n;
    const up = vnb + i <= t << 2n;
    const eq = (tp << 2n) + i <= vpb;
    if (up !== eq) {
      return digitsOf(up ? t : tp, h10);
    }
  }
  const sp1 = s + 1n;
  const upin = vnb + i <= s << 2n;
  const eqin = (sp1 << 2n) + i <= vpb;
  if (upin !== eqin) {
    return digitsOf(upin ? s : sp1, h10 + p);
  }
  // both neighbours lie in the interval: the value lies above or below their middle, and an exact half goes even
  const middle = (s + sp1) << 1n;
  return digitsOf(vb < middle || vb === middle && (s & 1n) === 0n ? s : sp1, h10 + p);
}

/**
 * Answers the decimal digits that identify a floating-point value, and the decimal exponent of the first digit, as
 * Java's {@code Double.toString} and {@code Float.toString} render them.
 *
 * @param {number} value the value to render
 * @param {Function} round the round-trip check, {@code Math.fround} for a {@code float}
 * @returns {{digits: string, exponent: number}} the digits and the exponent, where the value is
 *         {@code 0.digits * 10 ^ exponent}
 */
export function shortestDigits(value, round) {
  const isFloat = round === Math.fround;
  const fractionBits = isFloat ? 23 : 52;
  const maxDigits = isFloat ? 9 : 17;
  const view = new DataView(new ArrayBuffer(isFloat ? 4 : 8));
  let fraction;
  let biased;
  if (isFloat) {
    view.setFloat32(0, Math.abs(value));
    const bits = view.getUint32(0);
    fraction = BigInt(bits & 0x7fffff);
    biased = bits >>> 23 & 0xff;
  } else {
    view.setFloat64(0, Math.abs(value));
    const bits = view.getBigUint64(0);
    fraction = bits & (1n << 52n) - 1n;
    biased = Number(bits >> 52n & 0x7ffn);
  }
  let significand;
  let exponent;
  if (biased === 0) {
    significand = fraction;
    exponent = isFloat ? -149 : -1074;
  } else {
    significand = fraction | 1n << BigInt(fractionBits);
    exponent = biased - (isFloat ? 127 : 1023) - fractionBits;
  }
  if (significand === 0n) {
    return { digits: '0', exponent: 1 };
  }
  if (biased === 0) {
    return subnormalDigits(significand, isFloat);
  }
  // the interval of the decimals that parse back to the value, tighter below a power of two, where the previous
  // value is only half as far away, and not for the smallest value of the normal range
  const smallestNormal = biased !== 0 && significand === 1n << BigInt(fractionBits)
    && exponent === (isFloat ? -149 : -1074);
  const powerOfTwo = significand === 1n << BigInt(fractionBits) && !smallestNormal;
  const lowerCount = powerOfTwo ? 4n * significand - 1n : 2n * significand - 1n;
  const lowerShift = powerOfTwo ? 2 : 1;
  const upperCount = 2n * significand + 1n;
  const inclusive = (significand & 1n) === 0n;
  // the position of the value's leading decimal digit, the one with 10 ^ position no greater than the value
  let position = Math.floor(Math.log10(Math.abs(value)));
  while (compareScaled(1n, position, significand, exponent) > 0) {
    position--;
  }
  while (compareScaled(1n, position + 1, significand, exponent) <= 0) {
    position++;
  }
  for (let count = 1; count <= maxDigits; count++) {
    const scale = position - count + 1;
    const lower = floorScaled(significand, exponent, scale);
    const lowerIn = inInterval(lower, scale, lowerCount, exponent - lowerShift, upperCount, exponent - 1,
      inclusive);
    const upperIn = inInterval(lower + 1n, scale, lowerCount, exponent - lowerShift, upperCount, exponent - 1,
      inclusive);
    if (lowerIn && upperIn) {
      // both neighbours are inside the interval: the one the value is closest to, an exact half going to the even
      const middle = compareScaled(2n * lower + 1n, scale, significand, exponent + 1);
      const chosen = middle > 0 || middle === 0 && (lower & 1n) === 0n ? lower : lower + 1n;
      return digitsOf(chosen, scale);
    }
    if (lowerIn) {
      return digitsOf(lower, scale);
    }
    if (upperIn) {
      return digitsOf(lower + 1n, scale);
    }
  }
  // no shorter decimal names the value: the one with the most digits Java allows
  return digitsOf(floorScaled(significand, exponent, position - maxDigits + 1), position - maxDigits + 1);
}

/**
 * Answers whether a decimal {@code digits * 10 ^ scale} lies in the interval bounded by
 * {@code lowerCount * 2 ^ lowerExponent} and {@code upperCount * 2 ^ upperExponent}, the ends included only when
 * the boundaries of the value round to it.
 */
function inInterval(digits, scale, lowerCount, lowerExponent, upperCount, upperExponent, inclusive) {
  return compareScaled(digits, scale, lowerCount, lowerExponent) >= (inclusive ? 0 : 1)
    && compareScaled(digits, scale, upperCount, upperExponent) <= (inclusive ? 0 : -1);
}

/**
 * Answers the digits and the exponent that name {@code digits * 10 ^ scale}, with the digits Java's rendering keeps:
 * a plain fraction at least one digit long, a plain integer two digits long at the least, and any other value two,
 * and none of the zeros beyond that.
 */
function digitsOf(digits, scale) {
  const text = digits.toString();
  const exponent = scale + text.length;
  const leading = exponent - 1;
  const least = leading >= -3 && leading < 0 ? 1 : leading >= 0 && leading < 7 ? leading + 2 : 2;
  if (text.length <= least) {
    return { digits: text.padEnd(least, '0'), exponent };
  }
  let end = text.length;
  while (end > least && text.charAt(end - 1) === '0') {
    end--;
  }
  return { digits: end === text.length ? text : text.substring(0, end), exponent };
}

/**
 * Compares {@code digits * 10 ^ scale} with {@code count * 2 ^ exponent}.
 */
function compareScaled(digits, scale, count, exponent) {
  if (scale >= 0) {
    const left = digits * 10n ** BigInt(scale);
    if (exponent >= 0) {
      return compare(left, count << BigInt(exponent));
    }
    return compare(left << BigInt(-exponent), count);
  }
  const power = 10n ** BigInt(-scale);
  if (exponent >= 0) {
    return compare(digits, (count << BigInt(exponent)) * power);
  }
  return compare(digits << BigInt(-exponent), count * power);
}

/**
 * Answers {@code floor(significand * 2 ^ exponent / 10 ^ scale)}, all values positive.
 */
function floorScaled(significand, exponent, scale) {
  if (scale >= 0) {
    const power = 10n ** BigInt(scale);
    if (exponent >= 0) {
      return (significand << BigInt(exponent)) / power;
    }
    return significand / ((1n << BigInt(-exponent)) * power);
  }
  const power = 10n ** BigInt(-scale);
  if (exponent >= 0) {
    return (significand << BigInt(exponent)) * power;
  }
  return (significand * power) >> BigInt(-exponent);
}

function compare(left, right) {
  return left < right ? -1 : left > right ? 1 : 0;
}

/**
 * Renders a floating-point value the way Java renders it, in plain notation between 10^-3 and 10^7 and in scientific
 * notation outside that range.
 *
 * @param {number} value the value to render
 * @param {Function} round the round-trip check, {@code Math.fround} for a {@code float}
 * @returns {string} Java's rendering of the value
 */
function renderFloat(value, round) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (value === 0) {
    return Object.is(value, -0) ? '-0.0' : '0.0';
  }
  const sign = Object.is(value, -0) || value < 0 ? '-' : '';
  if (!Number.isFinite(value)) {
    return `${sign}Infinity`;
  }
  const { digits, exponent } = shortestDigits(value, round);
  if (exponent >= -2 && exponent <= 7) {
    if (exponent > 0) {
      const head = digits.substring(0, exponent);
      const tail = digits.substring(exponent);
      return `${sign}${head}.${tail.length === 0 ? '0' : tail}`;
    }
    return `${sign}0.${'0'.repeat(-exponent)}${digits}`;
  }
  const head = digits.charAt(0);
  const tail = digits.length > 1 ? `.${digits.substring(1)}` : '.0';
  return `${sign}${head}${tail}E${exponent - 1}`;
}

/**
 * Answers the string Java's {@code Double.toString(double)} gives.
 *
 * @param {number} value the value to render
 * @returns {string} Java's rendering
 */
export function doubleToString(value) {
  return renderFloat(value, v => v);
}

/**
 * Answers the string Java's {@code Float.toString(float)} gives.
 *
 * @param {number} value the value to render
 * @returns {string} Java's rendering
 */
export function floatToString(value) {
  return renderFloat(Math.fround(value), Math.fround);
}

/** A value of a Java class that wraps a number. */
class JavaNumberValue {
  /** The binary name of the Java class. */
  className;
  /** The value as a JavaScript number, or a {@code bigint} for the 64-bit and arbitrary-precision kinds. */
  value;
  /** The way Java renders this value in decimal, which the class defines. */
  renderer;

  constructor(className, value, renderer) {
    this.className = className;
    this.value = value;
    this.renderer = renderer;
  }

  toString() {
    return this.renderer(this.value);
  }

  equals(other) {
    return other instanceof JavaNumberValue && other.className === this.className && other.value === this.value;
  }
}

/** An {@code int} value, as {@code java.lang.Integer} gives it. */
export class Integer extends JavaNumberValue {
  constructor(value) {
    super('java.lang.Integer', value | 0, v => String(v));
  }

  hashCode() {
    return this.value;
  }
}

/** A {@code long} value, as {@code java.lang.Long} gives it. */
export class Long extends JavaNumberValue {
  constructor(value) {
    super('java.lang.Long', value, v => v.toString());
  }

  hashCode() {
    const value = this.value;
    return Number(BigInt.asIntN(32, value ^ (value >> 32n)));
  }
}

/** A {@code short} value, as {@code java.lang.Short} gives it. */
export class Short extends JavaNumberValue {
  constructor(value) {
    super('java.lang.Short', value, v => String(v));
  }

  hashCode() {
    return Number(BigInt.asIntN(16, BigInt(this.value)));
  }
}

/** A {@code byte} value, as {@code java.lang.Byte} gives it. */
export class Byte extends JavaNumberValue {
  constructor(value) {
    super('java.lang.Byte', value, v => String(v));
  }

  hashCode() {
    return Number(BigInt.asIntN(8, BigInt(this.value)));
  }
}

/** A {@code double} value, as {@code java.lang.Double} gives it. */
export class Double extends JavaNumberValue {
  constructor(value) {
    super('java.lang.Double', value, doubleToString);
  }

  hashCode() {
    const buffer = new ArrayBuffer(8);
    const view = new DataView(buffer);
    view.setFloat64(0, this.value);
    const bits = view.getBigUint64(0);
    return Number(BigInt.asIntN(32, bits ^ (bits >> 32n)));
  }
}

/** A {@code float} value, as {@code java.lang.Float} gives it. */
export class Float extends JavaNumberValue {
  constructor(value) {
    super('java.lang.Float', Math.fround(value), floatToString);
  }

  hashCode() {
    const bits = new Uint32Array(new Float32Array([this.value]).buffer)[0];
    return bits | 0;
  }
}

/** A {@code BigInteger} value, as {@code java.math.BigInteger} gives it. */
export class BigInteger extends JavaNumberValue {
  constructor(value) {
    super('java.math.BigInteger', value, v => v.toString());
  }

  hashCode() {
    let hash = 0;
    const magnitude = this.value < 0n ? -this.value : this.value;
    const words = [];
    let rest = magnitude;
    while (rest > 0n) {
      words.unshift(rest & 0xffffffffn);
      rest >>= 32n;
    }
    // the magnitude as the words Java's BigInteger keeps, most significant first
    for (const word of words.length === 0 ? [0n] : words) {
      hash = Math.imul(31, hash) + Number(BigInt.asIntN(32, word)) | 0;
    }
    return this.value < 0n ? -hash | 0 : hash;
  }
}

/**
 * A {@code BigDecimal} value: an unscaled value and a scale, as {@code java.math.BigDecimal} gives it.
 */
export class BigDecimal extends JavaNumberValue {
  /** The number of digits after the decimal point that the scale counts, negative for large values. */
  scale;

  constructor(value, scale) {
    super('java.math.BigDecimal', value, v => renderBigDecimal(v, scale));
    this.scale = scale;
  }

  hashCode() {
    const unscaled = this.value;
    if (unscaled >= -0x8000000000000000n && unscaled <= 0x7fffffffffffffffn) {
      // the unscaled value fits the long the class keeps
      return BigInt.asIntN(32, 31n * unscaled + BigInt(this.scale));
    }
    // the unscaled value needs the BigInteger of the class, whose hash the class combines with the scale
    return Math.imul(31, new BigInteger(unscaled).hashCode()) + this.scale | 0;
  }
}

/**
 * Answers the rendering of a {@code BigDecimal} value, which is plain when the scale is small and scientific when it
 * is not.
 *
 * @param {bigint} unscaled the unscaled value
 * @param {number} scale the scale
 * @returns {string} Java's rendering
 */
export function renderBigDecimal(unscaled, scale) {
  const sign = unscaled < 0n ? '-' : '';
  const digits = (unscaled < 0n ? -unscaled : unscaled).toString();
  const precision = digits.length === 0 ? 1 : digits.length;
  const adjusted = precision - 1 - scale;
  if (scale === 0) {
    return `${sign}${digits}`;
  }
  if (scale > 0 && adjusted >= -6) {
    if (scale >= precision) {
      return `${sign}0.${'0'.repeat(scale - precision)}${digits}`;
    }
    return `${sign}${digits.substring(0, precision - scale)}.${digits.substring(precision - scale)}`;
  }
  const mantissa = digits.length > 1 ? `${digits.charAt(0)}.${digits.substring(1)}` : digits;
  return `${sign}${mantissa}E${adjusted >= 0 ? '+' : ''}${adjusted}`;
}

/**
 * Answers the {@code BigDecimal} a Java string of decimal digits stands for, with Java's parsing rules and error
 * messages.
 *
 * @param {string} s the string to parse
 * @returns {BigDecimal} the parsed value
 * @throws {NumberFormatException} when the string is not a {@code BigDecimal}
 */
export function parseBigDecimal(s) {
  if (s == null) {
    throw new NullPointerException(null);
  }
  // the runtime reads the first character before it knows the length, so an empty value is the
  // error it reports without a message
  if (s.length === 0) {
    throw new NumberFormatException(null);
  }
  let offset = 0;
  let len = s.length;
  let negative = false;
  if (s.charAt(0) === '-' || s.charAt(0) === '+') {
    negative = s.charAt(0) === '-';
    offset = 1;
    len--;
  }
  if (len <= 18) {
    return parseCompactBigDecimal(s, offset, len, negative);
  }
  return parseWideBigDecimal(s, offset, len, negative);
}

/**
 * Parses the value the runtime holds in a {@code long}: at most eighteen characters. The mantissa's
 * digits are counted as the runtime counts them, and every character it rejects is the error it
 * reports for it.
 *
 * @param {string} s the string
 * @param {number} offset the first character of the value
 * @param {number} len the number of characters of the value
 * @param {boolean} negative whether the value is negative
 * @returns {BigDecimal} the value
 * @throws {NumberFormatException} when the value is not a {@code BigDecimal}
 */
function parseCompactBigDecimal(s, offset, len, negative) {
  let numDigits = 0;
  let scale = 0n;
  let coeff = 0n;
  let sawDot = false;
  while (len > 0) {
    const ch = s.charAt(offset);
    if (isDigit(ch)) {
      const value = digit(ch, 10);
      if (value === 0) {
        if (numDigits === 0) {
          numDigits = 1;
        } else if (coeff !== 0n) {
          coeff *= 10n;
          numDigits++;
        }
      } else {
        if (numDigits !== 1 || coeff !== 0n) {
          numDigits++;
        }
        coeff = coeff * 10n + BigInt(value);
      }
      if (sawDot) {
        scale++;
      }
    } else if (ch === '.') {
      if (sawDot) {
        throw new NumberFormatException('Character array contains more than one decimal point.');
      }
      sawDot = true;
    } else if (ch === 'e' || ch === 'E') {
      scale -= parseExp(s, offset, len);
      break;
    } else {
      throw new NumberFormatException(`Character ${ch} is neither a decimal digit number, decimal point, `
        + `nor "e" notation exponential mark.`);
    }
    offset++;
    len--;
  }
  if (numDigits === 0) {
    throw new NumberFormatException('No digits found.');
  }
  return new BigDecimal(negative ? -coeff : coeff, scaleOf(scale));
}

/**
 * Parses a value of more than eighteen characters, which the runtime reads into a buffer of digits
 * it turns into a {@code BigInteger}. A character the mantissa rejects is the error of the exponent
 * mark the runtime looks for.
 *
 * @param {string} s the string
 * @param {number} offset the first character of the value
 * @param {number} len the number of characters of the value
 * @param {boolean} negative whether the value is negative
 * @returns {BigDecimal} the value
 * @throws {NumberFormatException} when the value is not a {@code BigDecimal}
 */
function parseWideBigDecimal(s, offset, len, negative) {
  const buf = [];
  let numDigits = 0;
  let scale = 0n;
  let sawDot = false;
  while (len > 0) {
    const ch = s.charAt(offset);
    if (isDigit(ch)) {
      const value = digit(ch, 10);
      if (value === 0) {
        if (numDigits === 0) {
          buf[buf.length] = ch;
          numDigits = 1;
        } else if (buf.length !== 0) {
          buf[buf.length] = ch;
          numDigits++;
        }
      } else {
        if (numDigits !== 1 || buf.length !== 0) {
          numDigits++;
        }
        buf[buf.length] = ch;
      }
      if (sawDot) {
        scale++;
      }
    } else if (ch === '.') {
      if (sawDot) {
        throw new NumberFormatException('Character array contains more than one decimal point.');
      }
      sawDot = true;
    } else if (ch === 'e' || ch === 'E') {
      scale -= parseExp(s, offset, len);
      break;
    } else {
      throw new NumberFormatException('Character array is missing "e" notation exponential mark.');
    }
    offset++;
    len--;
  }
  if (numDigits === 0) {
    throw new NumberFormatException('No digits found.');
  }
  // the buffer holds the digits the runtime counted, whose leading zeros the first digit replaced
  const unscaled = BigInt((negative ? '-' : '') + (buf.length === 0 ? '0' : buf.join('')));
  return new BigDecimal(unscaled, scaleOf(scale));
}

/**
 * Parses the exponent of a {@code BigDecimal}, from the mark that starts it, as the runtime does.
 * The digits may have a sign, leading zeros are skipped while more than ten characters remain, and
 * more than ten characters of nonzero digits are an error, as is a character that is not a digit.
 *
 * @param {string} s the string
 * @param {number} offset the index of the exponent mark
 * @param {number} len the number of characters from the mark to the end
 * @returns {bigint} the value of the exponent
 * @throws {NumberFormatException} when the exponent is not one
 */
function parseExp(s, offset, len) {
  let exp = 0n;
  offset++;
  len--;
  let ch = charAtOrEnd(s, offset);
  let negative = false;
  if (ch === '-' || ch === '+') {
    negative = ch === '-';
    offset++;
    len--;
    ch = charAtOrEnd(s, offset);
  }
  if (len <= 0) {
    throw new NumberFormatException(null);
  }
  while (len > 10) {
    if (ch !== '0' && digit(ch, 10) !== 0) {
      break;
    }
    offset++;
    len--;
    ch = charAtOrEnd(s, offset);
  }
  if (len > 10) {
    throw new NumberFormatException('Too many nonzero exponent digits.');
  }
  for (;;) {
    let value;
    if (ch >= '0' && ch <= '9') {
      value = ch.charCodeAt(0) - 48;
    } else {
      value = digit(ch, 10);
      if (value < 0) {
        throw new NumberFormatException('Not a digit.');
      }
    }
    exp = exp * 10n + BigInt(value);
    if (len === 1) {
      break;
    }
    offset++;
    len--;
    ch = charAtOrEnd(s, offset);
  }
  return negative ? -exp : exp;
}

/**
 * Answers the character at an index of the string, where a read past the end is the error the
 * runtime reports without a message.
 *
 * @param {string} s the string
 * @param {number} index the index
 * @returns {string} the character
 * @throws {NumberFormatException} when the index is past the end
 */
function charAtOrEnd(s, index) {
  if (index >= s.length) {
    throw new NumberFormatException(null);
  }
  return s.charAt(index);
}

/**
 * Answers the scale the runtime keeps, which must fit an {@code int}.
 *
 * @param {number} scale the scale
 * @returns {number} the scale
 * @throws {NumberFormatException} when the scale does not fit
 */
function scaleOf(scale) {
  const value = Number(scale);
  if (!Number.isInteger(value) || value > INT_MAX || value < INT_MIN) {
    throw new NumberFormatException('Exponent overflow.');
  }
  return value;
}

/**
 * Answers the {@code BigInteger} a Java string of decimal digits stands for, with Java's parsing rules and error
 * messages.
 *
 * @param {string} s the string to parse
 * @returns {BigInteger} the parsed value
 * @throws {NumberFormatException} when the string is not a {@code BigInteger}
 */
export function parseBigInteger(s) {
  if (s == null) {
    throw new NullPointerException(null);
  }
  if (s.length === 0) {
    throw new NumberFormatException('Zero length BigInteger');
  }
  let cursor = 0;
  let negative = false;
  if (s.charAt(0) === '-' || s.charAt(0) === '+') {
    negative = s.charAt(0) === '-';
    cursor = 1;
  }
  if (cursor === s.length) {
    throw new NumberFormatException('Zero length BigInteger');
  }
  for (let i = cursor; i < s.length; i++) {
    if (s.charAt(i) === '-' || s.charAt(i) === '+') {
      throw new NumberFormatException('Illegal embedded sign character');
    }
  }
  while (cursor < s.length && digitValue(s.charAt(cursor), 10) === 0) {
    cursor++;
  }
  const digits = s.substring(cursor);
  if (digits.length === 0) {
    return new BigInteger(0n);
  }
  // the runtime reads the digits in groups of nine, and reports the group that is not a number
  let start = 0;
  let end = digits.length % 9;
  if (end === 0) {
    end = 9;
  }
  let value = 0n;
  for (;;) {
    for (let i = start; i < end; i++) {
      const digit = digitValue(digits.charAt(i), 10);
      if (digit < 0) {
        throw new NumberFormatException(`For input string: "${digits.substring(start, end)}"`);
      }
      value = value * 10n + BigInt(digit);
    }
    if (end === digits.length) {
      return new BigInteger(negative ? -value : value);
    }
    start = end;
    end = Math.min(end + 9, digits.length);
  }
}
