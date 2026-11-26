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
 * java.math.BigInteger and java.math.BigDecimal as far as the library's
 * converters use them: construction from a string with the exact error
 * messages, and toString with BigDecimal's plain and scientific notation.
 */

import { NumberFormatException, NullPointerException } from './errors.js';
import { JNumber, JClass, INT_MAX, INT_MIN } from './numbers.js';
import { digit } from './character.js';

/** java.math.BigInteger. */
export class JBigInteger extends JNumber {
    /** @param {bigint} value */
    constructor(value) {
        super();
        this.value = value;
    }
    getClass() { return CLASS_BIGINTEGER; }
    toString() { return this.value.toString(); }
    intValue() { return Number(this.value); }
}

/** java.math.BigDecimal. */
export class JBigDecimal extends JNumber {
    /**
     * @param {bigint} unscaled the unscaled value
     * @param {number} scale the scale
     */
    constructor(unscaled, scale) {
        super();
        this.unscaled = unscaled;
        this.scale = scale;
    }
    getClass() { return CLASS_BIGDECIMAL; }
    toString() {
        return bigDecimalToString(this.unscaled, this.scale);
    }
    doubleValue() { return Number(this.toString()); }
}

export const CLASS_BIGINTEGER = new JClass('java.math.BigInteger', false);
export const CLASS_BIGDECIMAL = new JClass('java.math.BigDecimal', false);

/**
 * Parses a string as a BigInteger the way the constructor does: the sign is
 * checked over the whole string, leading zeros are skipped and the digits are
 * parsed in groups of nine, which is what the error message reports.
 * @param {string} s the input
 * @returns {JBigInteger} the parsed value
 * @throws {NumberFormatException} when the input is not an integer
 */
export function parseBigInteger(s) {
    if (s === null || s === undefined) {
        throw new NullPointerException(null);
    }
    const len = s.length;
    let cursor = 0;
    let sign = 1n;
    const minus = s.lastIndexOf('-');
    const plus = s.lastIndexOf('+');
    if (minus >= 0) {
        if (minus !== 0 || plus >= 0) {
            throw new NumberFormatException('Illegal embedded sign character');
        }
        sign = -1n;
        cursor = 1;
    } else if (plus >= 0) {
        if (plus !== 0) {
            throw new NumberFormatException('Illegal embedded sign character');
        }
        cursor = 1;
    }
    if (cursor === len) {
        throw new NumberFormatException('Zero length BigInteger');
    }
    // Skip leading zeros.
    while (cursor < len && digit(s[cursor], 10) === 0) {
        cursor += 1;
    }
    if (cursor === len) {
        return new JBigInteger(0n);
    }
    // The digits are parsed in groups of nine, the first group shorter.
    const numDigits = len - cursor;
    let groupLen = numDigits % 9;
    if (groupLen === 0) {
        groupLen = 9;
    }
    let value = 0n;
    while (cursor < len) {
        const group = s.substring(cursor, cursor + groupLen);
        const groupValue = parseGroup(group);
        value = value * 1000000000n + BigInt(groupValue);
        cursor += groupLen;
        groupLen = 9;
    }
    return new JBigInteger(sign * value);
}

/**
 * Parses one group of digits, the way Long.parseLong reports a group that is
 * not a run of decimal digits.
 * @param {string} group the group
 * @returns {number} the value of the group
 * @throws {NumberFormatException} when the group is not a run of digits
 */
function parseGroup(group) {
    let value = 0;
    for (let i = 0; i < group.length; i++) {
        const d = digit(group[i], 10);
        if (d < 0) {
            throw new NumberFormatException(`For input string: "${group}"`);
        }
        value = value * 10 + d;
    }
    return value;
}

/**
 * Parses a string as a BigDecimal the way the constructor does, with its error
 * messages and its limits on the exponent.
 * @param {string} s the input
 * @returns {JBigDecimal} the parsed value
 * @throws {NumberFormatException} when the input is not a decimal number
 */
export function parseBigDecimal(s) {
    if (s === null || s === undefined) {
        throw new NullPointerException(null);
    }
    const len = s.length;
    if (len === 0) {
        throw new NumberFormatException(null);
    }
    let i = 0;
    let sign = 1n;
    if (s[i] === '+' || s[i] === '-') {
        if (s[i] === '-') {
            sign = -1n;
        }
        i += 1;
    }
    // The constructor parses short numbers with a compact parser and falls
    // back to another for the rest, which reports an offending character
    // without naming it.
    const badChar = len - i > 18
        ? 'Character array is missing \"e\" notation exponential mark.'
        : null;
    let digits = '';
    let scale = 0;
    let sawDot = false;
    let sawDigit = false;
    let exponent = null;
    for (; i < len; i++) {
        const c = s[i];
        if (c === '.') {
            if (sawDot) {
                throw new NumberFormatException('Character array contains more than one decimal point.');
            }
            sawDot = true;
            continue;
        }
        if (c === 'e' || c === 'E') {
            // The exponent: a sign and a run of digits, then nothing else.
            let j = i + 1;
            let exponentSign = 1;
            if (j < len && (s[j] === '+' || s[j] === '-')) {
                exponentSign = s[j] === '-' ? -1 : 1;
                j += 1;
            }
            let exponentDigits = '';
            for (; j < len; j++) {
                const d = digit(s[j], 10);
                if (d < 0) {
                    throw new NumberFormatException('Not a digit.');
                }
                exponentDigits += String(d);
            }
            if (exponentDigits.length === 0) {
                throw new NumberFormatException(null);
            }
            exponent = parseExponent(exponentDigits, exponentSign);
            break;
        }
        const d = digit(c, 10);
        if (d < 0) {
            throw new NumberFormatException(badChar ?? `Character ${c} is neither a decimal digit number, `
                + `decimal point, nor "e" notation exponential mark.`);
        }
        digits += String(d);
        sawDigit = true;
        if (sawDot) {
            scale += 1;
        }
    }
    if (!sawDigit) {
        throw new NumberFormatException('No digits found.');
    }
    if (exponent !== null) {
        const adjusted = scale - exponent;
        if (adjusted > INT_MAX || adjusted < INT_MIN) {
            throw new NumberFormatException('Exponent overflow.');
        }
        scale = adjusted;
    }
    return new JBigDecimal(sign * BigInt(digits), scale);
}

/**
 * Parses the digits of an exponent with its sign: leading zeros are skipped and
 * more than ten remaining digits are refused, the way the constructor does.
 * @param {string} digits the exponent digits
 * @param {number} sign the sign of the exponent
 * @returns {number} the value of the exponent
 * @throws {NumberFormatException} when the exponent has too many digits
 */
function parseExponent(digits, sign) {
    let start = 0;
    while (start < digits.length - 1 && digits[start] === '0') {
        start += 1;
    }
    const rest = digits.substring(start);
    if (rest.length > 10) {
        throw new NumberFormatException('Too many nonzero exponent digits.');
    }
    return sign * Number(rest);
}

/**
 * Formats an unscaled value and scale the way BigDecimal.toString does.
 * @param {bigint} unscaled the unscaled value
 * @param {number} scale the scale
 * @returns {string} the formatted value
 */
function bigDecimalToString(unscaled, scale) {
    const negative = unscaled < 0n;
    const digits = (negative ? -unscaled : unscaled).toString();
    if (scale === 0) {
        return (negative ? '-' : '') + digits;
    }
    const coeffLen = digits.length;
    const adjusted = -scale + coeffLen - 1;
    let body;
    if (scale >= 0 && adjusted >= -6) {
        const pad = scale - coeffLen;
        if (pad >= 0) {
            body = `0.${'0'.repeat(pad)}${digits}`;
        } else {
            body = `${digits.slice(0, -pad)}.${digits.slice(-pad)}`;
        }
    } else {
        const frac = coeffLen !== 1 ? `.${digits.slice(1)}` : '';
        body = `${digits[0]}${frac}E${adjusted > 0 ? '+' : ''}${adjusted}`;
    }
    return (negative ? '-' : '') + body;
}
