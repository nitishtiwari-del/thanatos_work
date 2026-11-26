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
 * The parsing and printing of the Java primitive wrappers: {@code Integer.parseInt} and its siblings, with the
 * messages of the {@code NumberFormatException}s they throw, and {@code Double.toString} and {@code Float.toString},
 * which print the shortest decimal that reads back as the same value.
 *
 * @module
 */

import { NullPointerException, NumberFormatException } from './errors.js';
import { digit, trim } from './lang.js';

/** The bounds of the integral types, as the Java wrappers define them. */
const INTEGRAL_RANGES = {
    byte: [-128n, 127n],
    short: [-32768n, 32767n],
    int: [-2147483648n, 2147483647n],
    long: [-9223372036854775808n, 9223372036854775807n],
};

/**
 * Builds the message of {@code NumberFormatException.forInputString}.
 *
 * @param {string} value the string that could not be parsed.
 * @param {number} radix the radix used.
 * @return {NumberFormatException} the exception to throw.
 */
function forInputString(value, radix) {
    return new NumberFormatException(`For input string: "${value}"${radix === 10 ? '' : ` under radix ${radix}`}`);
}

/**
 * Parses an integral value in a radix, the common part of {@code Integer.parseInt} and {@code Long.parseLong}.
 *
 * @param {?string} value the string to parse.
 * @param {number} radix the radix.
 * @param {string} type the name of the integral type, a key of {@code INTEGRAL_RANGES}.
 * @return {bigint} the value.
 */
function parseIntegral(value, radix, type) {
    if (value === null) {
        throw new NumberFormatException('Cannot parse null string');
    }
    const [min, max] = INTEGRAL_RANGES[type];
    if (value.length === 0) {
        throw forInputString(value, radix);
    }
    let index = 0;
    let negative = false;
    const first = value.charAt(0);
    if (first < '0') {
        if (first === '-') {
            negative = true;
        } else if (first !== '+') {
            throw forInputString(value, radix);
        }
        if (value.length === 1) {
            throw forInputString(value, radix);
        }
        index++;
    }
    let result = 0n;
    const limit = negative ? min : -max;
    const bigRadix = BigInt(radix);
    while (index < value.length) {
        const d = digit(value.charAt(index++), radix);
        if (d < 0) {
            throw forInputString(value, radix);
        }
        result = result * bigRadix - BigInt(d);
        if (result < limit) {
            throw forInputString(value, radix);
        }
    }
    return negative ? result : -result;
}

/**
 * Parses an {@code int}, as {@code Integer.parseInt(String, int)} does.
 *
 * @param {?string} value the string to parse.
 * @param {number} [radix] the radix, ten by default.
 * @return {number} the value.
 */
export function parseInt(value, radix = 10) {
    return Number(parseIntegral(value, radix, 'int'));
}

/**
 * Parses a {@code long}, as {@code Long.parseLong(String, int)} does.
 *
 * @param {?string} value the string to parse.
 * @param {number} [radix] the radix, ten by default.
 * @return {bigint} the value.
 */
export function parseLong(value, radix = 10) {
    return parseIntegral(value, radix, 'long');
}

/**
 * Parses a {@code short} or a {@code byte}, as {@code Short.parseShort} and {@code Byte.parseByte} do: through
 * {@code Integer.parseInt} and then a range check of its own.
 *
 * @param {?string} value the string to parse.
 * @param {number} radix the radix.
 * @param {string} type either "short" or "byte".
 * @return {number} the value.
 */
function parseSmall(value, radix, type) {
    const parsed = parseIntegral(value, radix, 'int');
    const [min, max] = INTEGRAL_RANGES[type];
    if (parsed < min || parsed > max) {
        throw new NumberFormatException(`Value out of range. Value:"${value}" Radix:${radix}`);
    }
    return Number(parsed);
}

/**
 * Parses a {@code short}, as {@code Short.parseShort(String, int)} does.
 *
 * @param {?string} value the string to parse.
 * @param {number} [radix] the radix, ten by default.
 * @return {number} the value.
 */
export function parseShort(value, radix = 10) {
    return parseSmall(value, radix, 'short');
}

/**
 * Parses a {@code byte}, as {@code Byte.parseByte(String, int)} does.
 *
 * @param {?string} value the string to parse.
 * @param {number} [radix] the radix, ten by default.
 * @return {number} the value.
 */
export function parseByte(value, radix = 10) {
    return parseSmall(value, radix, 'byte');
}

/**
 * Parses a {@code boolean}, as {@code Boolean.parseBoolean(String)} does.
 *
 * @param {?string} value the string to parse.
 * @return {boolean} whether the string is "true", ignoring case.
 */
export function parseBoolean(value) {
    return value !== null && value.toLowerCase() === 'true';
}

/** A decimal floating-point literal, as {@code FloatingDecimal.readJavaFormatString} accepts it. */
const DECIMAL_LITERAL = /^[+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?[fFdD]?$/;

/** A hexadecimal floating-point literal, whose binary exponent Java requires. */
const HEX_LITERAL = /^([+-]?)0[xX]([0-9a-fA-F]*)(?:\.([0-9a-fA-F]*))?[pP]([+-]?\d+)[fFdD]?$/;

/**
 * Rounds a value of the form {@code mantissa * 2**exponent} to the nearest {@code double}, half to even.
 *
 * @param {bigint} mantissa the non-negative mantissa.
 * @param {number} exponent the binary exponent.
 * @return {number} the closest double.
 */
function scaleByPowerOfTwo(mantissa, exponent) {
    if (mantissa === 0n) {
        return 0;
    }
    // Keep 54 significant bits plus a sticky bit, so that the final rounding is correct.
    let bits = mantissa.toString(2).length;
    let shift = 0;
    if (bits > 60) {
        shift = bits - 60;
        const mask = (1n << BigInt(shift)) - 1n;
        const sticky = (mantissa & mask) === 0n ? 0n : 1n;
        mantissa = (mantissa >> BigInt(shift)) | sticky;
        bits = mantissa.toString(2).length;
    }
    return Number(mantissa) * 2 ** (exponent + shift);
}

/**
 * Parses a {@code double}, as {@code Double.parseDouble(String)} does.
 *
 * @param {?string} value the string to parse.
 * @return {number} the value.
 */
export function parseDouble(value) {
    if (value === null) {
        throw new NullPointerException(null);
    }
    const text = trim(value);
    if (text.length === 0) {
        throw new NumberFormatException('empty String');
    }
    const sign = text.charAt(0) === '-' ? -1 : 1;
    const body = text.charAt(0) === '-' || text.charAt(0) === '+' ? text.substring(1) : text;
    if (body === 'NaN') {
        return Number.NaN;
    }
    if (body === 'Infinity') {
        return sign * Number.POSITIVE_INFINITY;
    }
    const hex = HEX_LITERAL.exec(text);
    if (hex !== null) {
        const [, hexSign, whole, fraction = '', exponent] = hex;
        if (whole.length === 0 && fraction.length === 0) {
            throw forInputString(text, 10);
        }
        const mantissa = BigInt(`0x0${whole}${fraction}`);
        const scaled = scaleByPowerOfTwo(mantissa, Number.parseInt(exponent, 10) - 4 * fraction.length);
        return hexSign === '-' ? -scaled : scaled;
    }
    // The digits of the value are read before anything else, so a second decimal point there names itself.
    const mantissa = /^[0-9.]*/.exec(body)[0];
    if (mantissa.split('.').length > 2) {
        throw new NumberFormatException('multiple points');
    }
    if (!DECIMAL_LITERAL.test(text)) {
        throw forInputString(text, 10);
    }
    return Number.parseFloat(text);
}

/**
 * Parses a {@code float}, as {@code Float.parseFloat(String)} does.
 *
 * @param {?string} value the string to parse.
 * @return {number} the value, rounded to the precision of a float.
 */
export function parseFloat(value) {
    return Math.fround(parseDouble(value));
}

/**
 * Splits a finite non-zero number into its shortest decimal representation.
 *
 * @param {number} value the number.
 * @param {number} [precision] the number of significant digits to keep, by default the shortest that reads back.
 * @return {{digits: string, exponent: number}} the significant digits without trailing zeros and the exponent of the
 *         first of them, so that the value is {@code 0.digits * 10**(exponent + 1)}.
 */
function decimalDigits(value, precision) {
    let text = precision === undefined ? Math.abs(value).toExponential()
        : Math.abs(value).toExponential(precision - 1);
    let digits = text.split('e')[0].replace('.', '').replace(/0+$/, '');
    if (precision === undefined && digits.length < 2) {
        // Java never picks a decimal of fewer than two digits, so a value of one digit takes the two-digit decimal
        // closest to it, which may carry a digit the shortest one does not.
        text = Math.abs(value).toExponential(1);
        digits = text.split('e')[0].replace('.', '').replace(/0+$/, '');
    }
    return { digits: digits.length === 0 ? '0' : digits, exponent: Number.parseInt(text.split('e')[1], 10) };
}

/**
 * Prints the digits of a floating-point value as {@code Double.toString} and {@code Float.toString} lay them out.
 *
 * @param {number} value the value, finite and not zero.
 * @param {string} digits the significant digits.
 * @param {number} exponent the decimal exponent of the first digit.
 * @return {string} the printed value.
 */
function layoutFloat(value, digits, exponent) {
    const sign = value < 0 ? '-' : '';
    if (exponent >= -3 && exponent < 7) {
        if (exponent >= 0) {
            const whole = digits.length > exponent + 1 ? digits.substring(0, exponent + 1) : digits.padEnd(exponent + 1, '0');
            const fraction = digits.length > exponent + 1 ? digits.substring(exponent + 1) : '0';
            return `${sign}${whole}.${fraction}`;
        }
        return `${sign}0.${'0'.repeat(-exponent - 1)}${digits}`;
    }
    const fraction = digits.length > 1 ? digits.substring(1) : '0';
    return `${sign}${digits.charAt(0)}.${fraction}E${exponent}`;
}

/**
 * Prints a {@code double}, as {@code Double.toString(double)} does.
 *
 * @param {number} value the value.
 * @return {string} the printed value.
 */
export function doubleToString(value) {
    if (Number.isNaN(value)) {
        return 'NaN';
    }
    if (value === Number.POSITIVE_INFINITY) {
        return 'Infinity';
    }
    if (value === Number.NEGATIVE_INFINITY) {
        return '-Infinity';
    }
    if (value === 0) {
        return Object.is(value, -0) ? '-0.0' : '0.0';
    }
    const { digits, exponent } = decimalDigits(value);
    return layoutFloat(value, digits, exponent);
}

/**
 * Finds the shortest decimal representation of a value that reads back as the same {@code float}.
 *
 * @param {number} value the value, a float.
 * @return {{digits: string, exponent: number}} the digits and the exponent of the first of them.
 */
function floatDigits(value) {
    for (let precision = 2; precision < 9; precision++) {
        const candidate = decimalDigits(value, precision);
        const text = `${candidate.digits}e${candidate.exponent - candidate.digits.length + 1}`;
        if (Math.fround(Number(text)) === Math.abs(value)) {
            return candidate;
        }
    }
    return decimalDigits(value, 9);
}

/**
 * Prints a {@code float}, as {@code Float.toString(float)} does.
 *
 * @param {number} value the value, a float.
 * @return {string} the printed value.
 */
export function floatToString(value) {
    if (Number.isNaN(value)) {
        return 'NaN';
    }
    if (value === Number.POSITIVE_INFINITY) {
        return 'Infinity';
    }
    if (value === Number.NEGATIVE_INFINITY) {
        return '-Infinity';
    }
    if (value === 0) {
        return Object.is(value, -0) ? '-0.0' : '0.0';
    }
    const { digits, exponent } = floatDigits(value);
    return layoutFloat(value, digits, exponent);
}

/**
 * Returns the shortest decimal digits of a {@code double} or {@code float}, the digits that the Java formatter rounds
 * when it prints a value with a precision.
 *
 * @param {number} value the value, finite and not zero.
 * @param {boolean} isFloat whether the value is a float.
 * @return {{digits: string, exponent: number}} the digits and the exponent of the first of them.
 */
export function shortestDigits(value, isFloat) {
    return isFloat ? floatDigits(value) : decimalDigits(value);
}

/**
 * Computes {@code Double.hashCode()}.
 *
 * @param {number} value the value.
 * @return {number} the hash code.
 */
export function doubleHashCode(value) {
    const buffer = new DataView(new ArrayBuffer(8));
    buffer.setFloat64(0, Number.isNaN(value) ? Number.NaN : value);
    return buffer.getInt32(0) ^ buffer.getInt32(4);
}

/**
 * Computes {@code Float.hashCode()}, which is the bit pattern of the float.
 *
 * @param {number} value the value.
 * @return {number} the hash code.
 */
export function floatHashCode(value) {
    const buffer = new DataView(new ArrayBuffer(4));
    buffer.setFloat32(0, Number.isNaN(value) ? Number.NaN : value);
    return buffer.getInt32(0);
}

/**
 * Computes {@code Long.hashCode()}.
 *
 * @param {bigint} value the value.
 * @return {number} the hash code.
 */
export function longHashCode(value) {
    const unsigned = BigInt.asUintN(64, value);
    return Number(BigInt.asIntN(32, unsigned ^ (unsigned >> 32n)));
}
