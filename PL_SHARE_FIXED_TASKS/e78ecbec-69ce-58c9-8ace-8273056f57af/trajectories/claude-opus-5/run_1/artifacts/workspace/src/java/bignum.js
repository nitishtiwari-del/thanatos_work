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
 * {@code java.math.BigInteger} and {@code java.math.BigDecimal}: their string constructors, with the messages of the
 * {@code NumberFormatException}s they throw, and their {@code toString} layouts.
 *
 * @module
 */

import { NullPointerException, NumberFormatException } from './errors.js';
import { digit } from './lang.js';
import { doubleToString } from './numbers.js';

/** The number of decimal digits {@code BigInteger} parses in one group. */
const DIGITS_PER_INT = 9;

/**
 * An arbitrary-precision integer, {@code java.math.BigInteger}.
 */
export class JavaBigInteger {
    /**
     * Constructs a big integer from a value.
     *
     * @param {bigint} value the value.
     */
    constructor(value) {
        this.value = value;
        this.javaClass = 'java.math.BigInteger';
    }

    /**
     * Parses a big integer, as {@code new BigInteger(String)} does.
     *
     * @param {?string} text the string to parse.
     * @return {JavaBigInteger} the value.
     */
    static parse(text) {
        if (text === null) {
            throw new NullPointerException(null);
        }
        const length = text.length;
        if (length === 0) {
            throw new NumberFormatException('Zero length BigInteger');
        }
        let cursor = 0;
        let sign = 1n;
        const minus = text.lastIndexOf('-');
        const plus = text.lastIndexOf('+');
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
        if (cursor === length) {
            throw new NumberFormatException('Zero length BigInteger');
        }
        while (cursor < length && digit(text.charAt(cursor), 10) === 0) {
            cursor++;
        }
        if (cursor === length) {
            return new JavaBigInteger(0n);
        }
        // BigInteger parses the digits in groups of nine, so a malformed group names itself in the message.
        let magnitude = 0n;
        const numDigits = length - cursor;
        const firstGroupLength = numDigits % DIGITS_PER_INT;
        let group = text.substring(cursor, cursor + (firstGroupLength === 0 ? DIGITS_PER_INT : firstGroupLength));
        cursor += group.length;
        magnitude = JavaBigInteger.parseGroup(group);
        while (cursor < length) {
            group = text.substring(cursor, cursor + DIGITS_PER_INT);
            cursor += group.length;
            magnitude = magnitude * 1000000000n + JavaBigInteger.parseGroup(group);
        }
        return new JavaBigInteger(sign * magnitude);
    }

    /**
     * Parses one group of decimal digits, as {@code Integer.parseInt} does within the {@code BigInteger} constructor.
     *
     * @param {string} group the digits.
     * @return {bigint} the value of the group.
     */
    static parseGroup(group) {
        let value = 0n;
        for (const character of group) {
            const d = digit(character, 10);
            if (d < 0) {
                throw new NumberFormatException(`For input string: "${group}"`);
            }
            value = value * 10n + BigInt(d);
        }
        return value;
    }

    /**
     * Returns the decimal form of this value.
     *
     * @return {string} the value in decimal.
     */
    toString() {
        return this.value.toString();
    }

    /**
     * Computes {@code BigInteger.hashCode()}, which hashes the big-endian magnitude as 32-bit words.
     *
     * @return {number} the hash code.
     */
    hashCode() {
        const magnitude = this.value < 0n ? -this.value : this.value;
        let hash = 0;
        const words = [];
        for (let rest = magnitude; rest > 0n; rest >>= 32n) {
            words.unshift(Number(rest & 0xffffffffn));
        }
        for (const word of words) {
            hash = Math.imul(31, hash) + word | 0;
        }
        return Math.imul(hash, this.value < 0n ? -1 : this.value === 0n ? 0 : 1);
    }
}

/**
 * An arbitrary-precision signed decimal, {@code java.math.BigDecimal}: an unscaled value and a scale.
 */
export class JavaBigDecimal {
    /**
     * Constructs a big decimal.
     *
     * @param {bigint} unscaled the unscaled value.
     * @param {number} scale the scale, the number of digits to the right of the decimal point.
     */
    constructor(unscaled, scale) {
        this.unscaled = unscaled;
        this.scale = scale;
        this.javaClass = 'java.math.BigDecimal';
    }

    /**
     * Parses a big decimal, as {@code new BigDecimal(String)} does.
     *
     * @param {?string} text the string to parse.
     * @return {JavaBigDecimal} the value.
     */
    static parse(text) {
        if (text === null) {
            throw new NullPointerException(null);
        }
        if (text.length === 0) {
            // Java reads the characters of the value without looking at its length first, so an empty value raises an
            // exception of the array it reads, which it reports without a message of its own.
            throw new NumberFormatException(null);
        }
        let index = 0;
        let negative = false;
        if (text.charAt(0) === '-') {
            negative = true;
            index++;
        } else if (text.charAt(0) === '+') {
            index++;
        }
        // A value of at most eighteen digits is read into a long, which names the character it stops at; a longer
        // one is read into an array, which only says that it found no exponent mark.
        const compact = text.length - index <= 18;
        let digits = '';
        let dot = false;
        let scale = 0;
        let exponent = 0;
        while (index < text.length) {
            const character = text.charAt(index);
            const value = digit(character, 10);
            if (value >= 0) {
                digits += value;
                if (dot) {
                    scale++;
                }
                index++;
                continue;
            }
            if (character === '.') {
                if (dot) {
                    throw new NumberFormatException('Character array contains more than one decimal point.');
                }
                dot = true;
                index++;
                continue;
            }
            if (character !== 'e' && character !== 'E') {
                throw new NumberFormatException(compact
                    ? `Character ${character} is neither a decimal digit number, decimal point, nor "e" notation`
                        + ' exponential mark.'
                    : 'Character array is missing "e" notation exponential mark.');
            }
            exponent = JavaBigDecimal.parseExponent(text, index);
            index = text.length;
        }
        if (digits.length === 0) {
            throw new NumberFormatException('No digits found.');
        }
        scale -= exponent;
        if (scale < -2147483648 || scale > 2147483647) {
            throw new NumberFormatException('Scale out of range.');
        }
        const unscaled = BigInt(digits);
        return new JavaBigDecimal(negative ? -unscaled : unscaled, scale);
    }

    /**
     * Parses the exponent of a decimal literal, as {@code BigDecimal.parseExp} does.
     *
     * @param {string} text the whole literal.
     * @param {number} index the index of the exponent mark.
     * @return {number} the exponent.
     */
    static parseExponent(text, index) {
        let at = index + 1;
        let negative = false;
        if (text.charAt(at) === '-' || text.charAt(at) === '+') {
            negative = text.charAt(at) === '-';
            at++;
        }
        if (at >= text.length) {
            throw new NumberFormatException(null);
        }
        let exponent = 0n;
        for (; at < text.length; at++) {
            const d = digit(text.charAt(at), 10);
            if (d < 0) {
                throw new NumberFormatException('Not a digit.');
            }
            exponent = exponent * 10n + BigInt(d);
            if (exponent > 9223372036854775807n) {
                throw new NumberFormatException('Too many nonzero exponent digits.');
            }
        }
        const value = Number(negative ? -exponent : exponent);
        if (value < -2147483648 || value > 2147483647) {
            throw new NumberFormatException('Scale out of range.');
        }
        return value;
    }

    /**
     * Converts a {@code double} to a big decimal with the same value, as {@code new BigDecimal(double)} would, but
     * from the shortest decimal of the value, which is what the Java formatter rounds.
     *
     * @param {string} digits the significant decimal digits.
     * @param {number} exponent the decimal exponent of the first digit.
     * @param {boolean} negative whether the value is negative.
     * @return {JavaBigDecimal} the value.
     */
    static fromDigits(digits, exponent, negative) {
        const unscaled = BigInt(digits);
        return new JavaBigDecimal(negative ? -unscaled : unscaled, digits.length - 1 - exponent);
    }

    /**
     * Tests whether this value is negative.
     *
     * @return {boolean} whether the unscaled value is negative.
     */
    isNegative() {
        return this.unscaled < 0n;
    }

    /**
     * Returns the absolute value of this value.
     *
     * @return {JavaBigDecimal} the absolute value.
     */
    abs() {
        return this.unscaled < 0n ? new JavaBigDecimal(-this.unscaled, this.scale) : this;
    }

    /**
     * Returns the number of digits of the unscaled value, the precision.
     *
     * @return {number} the precision.
     */
    precision() {
        const digits = (this.unscaled < 0n ? -this.unscaled : this.unscaled).toString();
        return this.unscaled === 0n ? 1 : digits.length;
    }

    /**
     * Rounds this value to a scale, half away from zero, as {@code setScale(int, RoundingMode.HALF_UP)} does.
     *
     * @param {number} scale the scale of the result.
     * @return {JavaBigDecimal} the rounded value.
     */
    setScale(scale) {
        if (scale === this.scale) {
            return this;
        }
        if (scale > this.scale) {
            return new JavaBigDecimal(this.unscaled * 10n ** BigInt(scale - this.scale), scale);
        }
        const divisor = 10n ** BigInt(this.scale - scale);
        const negative = this.unscaled < 0n;
        const magnitude = negative ? -this.unscaled : this.unscaled;
        const quotient = magnitude / divisor;
        const remainder = magnitude % divisor;
        const rounded = remainder * 2n >= divisor ? quotient + 1n : quotient;
        return new JavaBigDecimal(negative ? -rounded : rounded, scale);
    }

    /**
     * Returns this value with the scale removed, in plain decimal digits.
     *
     * @return {string} the digits of the absolute value, with the point as a position.
     */
    unscaledDigits() {
        const magnitude = this.unscaled < 0n ? -this.unscaled : this.unscaled;
        return magnitude.toString();
    }

    /**
     * Returns the value as a {@code double}.
     *
     * @return {number} the value.
     */
    doubleValue() {
        return Number(`${this.unscaled}e${-this.scale}`);
    }

    /**
     * Formats this value as {@code BigDecimal.toString()} does, in scientific notation when the scale calls for it.
     *
     * @return {string} the printed value.
     */
    toString() {
        if (this.scale === 0) {
            return this.unscaled.toString();
        }
        const sign = this.unscaled < 0n ? '-' : '';
        const coefficient = this.unscaledDigits();
        const adjusted = -this.scale + (coefficient.length - 1);
        if (this.scale >= 0 && adjusted >= -6) {
            const pad = this.scale - coefficient.length;
            if (pad >= 0) {
                return `${sign}0.${'0'.repeat(pad)}${coefficient}`;
            }
            return `${sign}${coefficient.substring(0, -pad)}.${coefficient.substring(-pad)}`;
        }
        const mantissa = coefficient.length > 1
            ? `${coefficient.charAt(0)}.${coefficient.substring(1)}`
            : coefficient;
        return `${sign}${mantissa}E${adjusted > 0 ? '+' : ''}${adjusted}`;
    }

    /**
     * Formats this value without an exponent, as {@code BigDecimal.toPlainString()} does.
     *
     * @return {string} the printed value.
     */
    toPlainString() {
        const sign = this.unscaled < 0n ? '-' : '';
        const coefficient = this.unscaledDigits();
        if (this.scale === 0) {
            return `${sign}${coefficient}`;
        }
        if (this.scale < 0) {
            return `${sign}${coefficient}${'0'.repeat(-this.scale)}`;
        }
        if (coefficient.length > this.scale) {
            return `${sign}${coefficient.substring(0, coefficient.length - this.scale)}.`
                + `${coefficient.substring(coefficient.length - this.scale)}`;
        }
        return `${sign}0.${'0'.repeat(this.scale - coefficient.length)}${coefficient}`;
    }

    /**
     * Formats this value the way {@code String.valueOf(double)} would, used where the formatter falls back on a
     * double.
     *
     * @return {string} the printed value.
     */
    toDoubleString() {
        return doubleToString(this.doubleValue());
    }

    /**
     * Computes {@code BigDecimal.hashCode()}, which combines the unscaled value with the scale.
     *
     * @return {number} the hash code.
     */
    hashCode() {
        if (this.unscaled >= -9223372036854775808n && this.unscaled <= 9223372036854775807n) {
            const magnitude = BigInt.asUintN(64, this.unscaled < 0n ? -this.unscaled : this.unscaled);
            const temp = Math.imul(Number(BigInt.asIntN(32, magnitude >> 32n)), 31) + Number(magnitude & 0xffffffffn) | 0;
            return Math.imul(31, this.unscaled < 0n ? -temp : temp) + this.scale | 0;
        }
        return Math.imul(31, new JavaBigInteger(this.unscaled).hashCode()) + this.scale | 0;
    }
}
