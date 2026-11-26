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
 * {@code String.format}: the {@code java.util.Formatter} of the English locale, which the help package uses to lay
 * out paragraphs, lists and styles and which a request may drive with a format string of its own.
 *
 * @module
 */

import {
    DuplicateFormatFlagsException,
    FormatFlagsConversionMismatchException,
    IllegalFormatArgumentIndexException,
    IllegalFormatCodePointException,
    IllegalFormatConversionException,
    IllegalFormatFlagsException,
    IllegalFormatPrecisionException,
    IllegalFormatWidthException,
    MissingFormatArgumentException,
    MissingFormatWidthException,
    NullPointerException,
    UnknownFormatConversionException,
} from './errors.js';
import { JavaBigDecimal } from './bignum.js';
import {
    JavaBoolean,
    JavaCharacter,
    JavaDouble,
    JavaFloat,
    JavaInt,
    JavaLong,
    classNameOf,
    javaHashCode,
    javaToString,
} from './values.js';
import { JavaDate, MONTHS, SHORT_MONTHS, SHORT_WEEKDAYS, WEEKDAYS, fieldsOf } from './time.js';
import { shortestDigits } from './numbers.js';

/** The line separator of the platform, which the conversion 'n' writes. */
export const LINE_SEPARATOR = '\n';

/** The conversions that take no argument. */
const TEXT_CONVERSIONS = 'n%';

/** The conversions that print any object. */
const GENERAL_CONVERSIONS = 'bBsShH';

/** The conversions that print a character. */
const CHARACTER_CONVERSIONS = 'cC';

/** The conversions that print an integral value. */
const INTEGER_CONVERSIONS = 'doxX';

/** The conversions that print a floating-point value. */
const FLOAT_CONVERSIONS = 'eEfgGaA';

/** The suffixes of the date and time conversions. */
const DATE_TIME_CONVERSIONS = 'HIklMSLNpzZsQBbhAaCYyjmdeRTrDFc';

/** The flags, in the order {@code Flags.toString} prints them. */
const FLAG_ORDER = '-^#+ 0,(<';

/** The flags a format specifier may ask for. */
const FLAGS = '-#+ 0,(<';

/** The pattern of a format specifier, as {@code Formatter} matches one that is not a bare conversion. */
const SPECIFIER = /%(\d+\$)?([-#+ 0,(<]*)?(\d+)?(\.\d+)?([tT])?([a-zA-Z%])/g;

/**
 * Tests whether a character is a conversion the formatter knows.
 *
 * @param {string} conversion the character after the percent sign.
 * @return {boolean} whether the conversion is valid on its own.
 */
function isValidConversion(conversion) {
    return GENERAL_CONVERSIONS.includes(conversion) || INTEGER_CONVERSIONS.includes(conversion)
        || FLOAT_CONVERSIONS.includes(conversion) || TEXT_CONVERSIONS.includes(conversion)
        || CHARACTER_CONVERSIONS.includes(conversion) || conversion === 't';
}

/**
 * One format specifier of a format string.
 */
class Specifier {
    /**
     * Constructs a specifier.
     *
     * @param {string} conversion the conversion character.
     * @param {?string[]} [parts] the groups of the specifier pattern, absent for a bare conversion.
     */
    constructor(conversion, parts = null) {
        this.flags = new Set();
        this.width = -1;
        this.precision = -1;
        this.index = -1;
        this.dateTime = false;
        this.upperCase = false;
        this.conversion = conversion;
        if (parts !== null) {
            this.readParts(parts);
        }
        if (!this.dateTime && this.conversion >= 'A' && this.conversion <= 'Z') {
            // A conversion in upper case asks for its result in upper case and stands for the lower-case one.
            this.upperCase = true;
            this.conversion = this.conversion.toLowerCase();
        }
        if (this.dateTime) {
            this.checkDateTime();
        } else if (GENERAL_CONVERSIONS.includes(this.conversion)) {
            this.checkGeneral();
        } else if (CHARACTER_CONVERSIONS.includes(this.conversion)) {
            this.checkCharacter();
        } else if (INTEGER_CONVERSIONS.includes(this.conversion)) {
            this.checkInteger();
        } else if (FLOAT_CONVERSIONS.includes(this.conversion)) {
            this.checkFloat();
        } else if (TEXT_CONVERSIONS.includes(this.conversion)) {
            this.checkText();
        } else {
            throw new UnknownFormatConversionException(`Conversion = '${this.conversion}'`);
        }
    }

    /**
     * Reads the index, the flags, the width and the precision of a matched specifier.
     *
     * @param {string[]} parts the groups of the specifier pattern.
     */
    readParts(parts) {
        const [, index, flags, width, precision, dateTime, conversion] = parts;
        if (index !== undefined) {
            this.index = Number.parseInt(index.substring(0, index.length - 1), 10);
            if (this.index <= 0) {
                throw new IllegalFormatArgumentIndexException(`Illegal format argument index = ${this.index}`);
            }
        }
        for (const flag of flags ?? '') {
            if (!FLAGS.includes(flag)) {
                throw new UnknownFormatConversionException(`Conversion = '${flag}'`);
            }
            if (this.flags.has(flag)) {
                throw new DuplicateFormatFlagsException(`Flags = '${flag}'`);
            }
            this.flags.add(flag);
        }
        if (width !== undefined) {
            this.width = Number.parseInt(width, 10);
        }
        if (precision !== undefined) {
            this.precision = Number.parseInt(precision.substring(1), 10);
        }
        if (dateTime !== undefined) {
            this.dateTime = true;
            if (dateTime === 'T') {
                this.upperCase = true;
            }
        }
        this.conversion = conversion;
    }

    /**
     * Tests whether a flag was asked for.
     *
     * @param {string} flag the flag character.
     * @return {boolean} whether the specifier has the flag.
     */
    has(flag) {
        return this.flags.has(flag);
    }

    /**
     * Formats the flags as {@code Flags.toString} does, which is how an exception names them.
     *
     * @return {string} the flags in their canonical order.
     */
    flagString() {
        return [...FLAG_ORDER].filter(flag => this.flags.has(flag)).join('');
    }

    /**
     * Formats the specifier as {@code FormatSpecifier.toString} does, which is how an exception names it.
     *
     * @return {string} the specifier.
     */
    toString() {
        let result = `%${this.flagString()}`;
        if (this.index > 0) {
            result += `${this.index}$`;
        }
        if (this.width !== -1) {
            result += String(this.width);
        }
        if (this.precision !== -1) {
            result += `.${this.precision}`;
        }
        if (this.dateTime) {
            result += this.upperCase === true ? 'T' : 't';
        }
        return result + (this.upperCase === true ? this.conversion.toUpperCase() : this.conversion);
    }

    /**
     * Throws when a flag does not go with the conversion.
     *
     * @param {...string} bad the flags that are not allowed.
     */
    checkBadFlags(...bad) {
        for (const flag of bad) {
            if (this.has(flag)) {
                throw new FormatFlagsConversionMismatchException(
                    `Conversion = ${this.conversion}, Flags = ${flag}`);
            }
        }
    }

    /** Checks a general conversion, which prints any object. */
    checkGeneral() {
        if ((this.conversion === 'b' || this.conversion === 'h') && this.has('#')) {
            throw new FormatFlagsConversionMismatchException(`Conversion = ${this.conversion}, Flags = #`);
        }
        if (this.width === -1 && this.has('-')) {
            throw new MissingFormatWidthException(this.toString());
        }
        this.checkBadFlags('+', ' ', '0', ',', '(');
    }

    /** Checks a character conversion. */
    checkCharacter() {
        if (this.precision !== -1) {
            throw new IllegalFormatPrecisionException(String(this.precision));
        }
        if (this.width === -1 && this.has('-')) {
            throw new MissingFormatWidthException(this.toString());
        }
        this.checkBadFlags('#', '+', ' ', '0', ',', '(');
    }

    /** Checks the flags a numeric conversion may not combine. */
    checkNumeric() {
        if (this.width === -1 && (this.has('-') || this.has('0'))) {
            throw new MissingFormatWidthException(this.toString());
        }
        if (this.has('+') && this.has(' ') || this.has('-') && this.has('0')) {
            throw new IllegalFormatFlagsException(`Flags = '${this.flagString()}'`);
        }
    }

    /** Checks an integral conversion. */
    checkInteger() {
        this.checkNumeric();
        if (this.precision !== -1) {
            throw new IllegalFormatPrecisionException(String(this.precision));
        }
        if (this.conversion === 'd') {
            this.checkBadFlags('#');
        } else {
            this.checkBadFlags(',');
        }
    }

    /** Checks a floating-point conversion. */
    checkFloat() {
        this.checkNumeric();
        if (this.conversion === 'a') {
            this.checkBadFlags('(', ',');
        } else if (this.conversion === 'e') {
            this.checkBadFlags(',');
        } else if (this.conversion === 'g') {
            this.checkBadFlags('#');
        }
    }

    /** Checks a conversion that takes no argument. */
    checkText() {
        if (this.precision !== -1) {
            throw new IllegalFormatPrecisionException(String(this.precision));
        }
        if (this.conversion === '%') {
            if (this.flags.size > 1 || this.flags.size === 1 && !this.has('-')) {
                throw new IllegalFormatFlagsException(`Flags = '${this.flagString()}'`);
            }
            if (this.width === -1 && this.has('-')) {
                throw new MissingFormatWidthException(this.toString());
            }
        } else {
            if (this.width !== -1) {
                throw new IllegalFormatWidthException(String(this.width));
            }
            if (this.flags.size > 0) {
                throw new IllegalFormatFlagsException(`Flags = '${this.flagString()}'`);
            }
        }
    }

    /** Checks a date or time conversion. */
    checkDateTime() {
        if (this.precision !== -1) {
            throw new IllegalFormatPrecisionException(String(this.precision));
        }
        if (!DATE_TIME_CONVERSIONS.includes(this.conversion)) {
            throw new UnknownFormatConversionException(`Conversion = 't${this.conversion}'`);
        }
        this.checkBadFlags('#', '+', ' ', '0', ',', '(');
        if (this.width === -1 && this.has('-')) {
            throw new MissingFormatWidthException(this.toString());
        }
    }
}

/**
 * Pads a value to the width of a specifier, as {@code Formatter.appendJustified} does.
 *
 * @param {Specifier} specifier the specifier.
 * @param {string} value the value to pad.
 * @return {string} the padded value.
 */
function justify(specifier, value) {
    if (specifier.width === -1 || value.length >= specifier.width) {
        return value;
    }
    const padding = ' '.repeat(specifier.width - value.length);
    return specifier.has('-') ? value + padding : padding + value;
}

/**
 * Writes the sign a negative value opens with.
 *
 * @param {Specifier} specifier the specifier.
 * @param {boolean} negative whether the value is negative.
 * @return {string} the leading sign.
 */
function leadingSign(specifier, negative) {
    if (!negative) {
        if (specifier.has('+')) {
            return '+';
        }
        return specifier.has(' ') ? ' ' : '';
    }
    return specifier.has('(') ? '(' : '-';
}

/**
 * Writes the sign a negative value closes with.
 *
 * @param {Specifier} specifier the specifier.
 * @param {boolean} negative whether the value is negative.
 * @return {string} the trailing sign.
 */
function trailingSign(specifier, negative) {
    return negative && specifier.has('(') ? ')' : '';
}

/**
 * Narrows the width a magnitude may use by the parenthesis a negative value closes with.
 *
 * @param {Specifier} specifier the specifier.
 * @param {number} width the width.
 * @param {boolean} negative whether the value is negative.
 * @return {number} the adjusted width.
 */
function adjustWidth(specifier, width, negative) {
    return width !== -1 && negative && specifier.has('(') ? width - 1 : width;
}

/**
 * Writes the digits of a magnitude, grouping them and padding them with zeros as the specifier asks, as
 * {@code Formatter.localizedMagnitude} does.
 *
 * @param {string} prefix what is already written, which the zero padding counts.
 * @param {string} value the digits, with a decimal point when there is a fraction.
 * @param {number} offset the index of the first digit to write.
 * @param {Specifier} specifier the specifier.
 * @param {number} width the width to pad the whole to.
 * @return {string} the prefix with the magnitude.
 */
function localizedMagnitude(prefix, value, offset, specifier, width) {
    let digits = '';
    let dot = value.length;
    for (let at = offset; at < value.length; at++) {
        if (value.charAt(at) === '.') {
            dot = at;
            break;
        }
    }
    const group = specifier.has(',');
    for (let at = offset; at < value.length; at++) {
        if (at === dot) {
            digits += '.';
            continue;
        }
        digits += value.charAt(at);
        if (group && at !== dot - 1 && (dot - at) % 3 === 1) {
            digits += ',';
        }
    }
    let result = prefix + digits;
    if (width > 0 && specifier.has('0')) {
        while (result.length < width) {
            result = prefix + '0'.repeat(width - result.length) + digits;
        }
    }
    return result;
}

/**
 * Rounds the digits of a floating-point value to a number of significant digits, half away from zero, as
 * {@code FormattedFloatingDecimal.applyPrecision} does.
 *
 * @param {string} digits the significant digits.
 * @param {number} exponent the decimal exponent, so that the value is {@code 0.digits * 10**exponent}.
 * @param {number} precision the number of digits to keep.
 * @return {{digits: string, exponent: number}} the rounded digits, padded with zeros to their former length.
 */
function applyPrecision(digits, exponent, precision) {
    if (precision >= digits.length || precision < 0) {
        return { digits, exponent };
    }
    if (precision === 0) {
        return digits.charAt(0) >= '5'
            ? { digits: `1${'0'.repeat(digits.length - 1)}`, exponent: exponent + 1 }
            : { digits: '0'.repeat(digits.length), exponent };
    }
    if (digits.charAt(precision) < '5') {
        return { digits: digits.substring(0, precision) + '0'.repeat(digits.length - precision), exponent };
    }
    let at = precision - 1;
    while (at >= 0 && digits.charAt(at) === '9') {
        at--;
    }
    if (at < 0) {
        return { digits: `1${'0'.repeat(digits.length - 1)}`, exponent: exponent + 1 };
    }
    const raised = String.fromCharCode(digits.charCodeAt(at) + 1);
    return { digits: digits.substring(0, at) + raised + '0'.repeat(digits.length - at - 1), exponent };
}

/**
 * Lays out a value as a plain decimal with a number of fraction digits, as
 * {@code FormattedFloatingDecimal.fillDecimal} does.
 *
 * @param {number} precision the number of fraction digits.
 * @param {string} digits the significant digits.
 * @param {number} exponent the decimal exponent.
 * @return {string} the mantissa.
 */
function fillDecimal(precision, digits, exponent) {
    if (exponent > 0) {
        if (exponent >= digits.length) {
            const whole = digits + '0'.repeat(exponent - digits.length);
            return precision > 0 ? `${whole}.${'0'.repeat(precision)}` : whole;
        }
        const fraction = Math.min(digits.length - exponent, precision);
        const whole = digits.substring(0, exponent);
        return fraction > 0 ? `${whole}.${digits.substring(exponent, exponent + fraction)}` : whole;
    }
    if (precision <= 0) {
        return '0';
    }
    const zeros = Math.min(-exponent, precision);
    const kept = Math.max(0, Math.min(digits.length, precision - zeros));
    const fraction = '0'.repeat(zeros) + digits.substring(0, kept);
    return `0.${fraction.padEnd(precision, '0')}`;
}

/**
 * Lays out a value in scientific notation, as {@code FormattedFloatingDecimal.fillScientific} does.
 *
 * @param {number} precision the number of fraction digits of the mantissa.
 * @param {string} digits the significant digits.
 * @param {number} exponent the decimal exponent.
 * @return {{mantissa: string, exponent: string}} the mantissa and the exponent, the latter with its sign and at least
 *         two digits.
 */
function fillScientific(precision, digits, exponent) {
    const fraction = Math.min(digits.length - 1, precision);
    const mantissa = fraction > 0 ? `${digits.charAt(0)}.${digits.substring(1, 1 + fraction)}` : digits.charAt(0);
    const value = exponent - 1;
    const sign = value < 0 ? '-' : '+';
    return { mantissa, exponent: sign + String(Math.abs(value)).padStart(2, '0') };
}

/**
 * Adds the zeros a precision calls for, as {@code Formatter.addZeros} does.
 *
 * @param {string} mantissa the mantissa.
 * @param {number} precision the number of fraction digits wanted.
 * @return {string} the mantissa with its fraction filled out.
 */
function addZeros(mantissa, precision) {
    const dot = mantissa.indexOf('.');
    const present = dot < 0 ? 0 : mantissa.length - dot - 1;
    if (present === precision) {
        return mantissa;
    }
    return (dot < 0 ? `${mantissa}.` : mantissa) + '0'.repeat(precision - present);
}

/**
 * Prints the bits of a double in hexadecimal, as {@code Double.toHexString} does without its "0x", rounding the
 * significand to a number of hexadecimal digits when one is asked for.
 *
 * @param {number} value the value, finite and not negative.
 * @param {number} precision the number of hexadecimal fraction digits, or zero for all of them.
 * @return {string} the significand and the binary exponent.
 */
function hexSignificand(value, precision) {
    if (value === 0) {
        return '0.0p0';
    }
    const view = new DataView(new ArrayBuffer(8));
    view.setFloat64(0, value);
    const bits = view.getBigUint64(0);
    const subnormal = (bits >> 52n & 0x7ffn) === 0n;
    let exponent = subnormal ? -1022 : Number(bits >> 52n & 0x7ffn) - 1023;
    let fraction = bits & 0x000fffffffffffffn;
    if (precision > 0 && precision < 13) {
        // Round the significand half to even at the digit the precision keeps.
        const dropped = BigInt(4 * (13 - precision));
        let significand = fraction | (subnormal ? 0n : 0x0010000000000000n);
        const rest = significand & (1n << dropped) - 1n;
        const half = 1n << dropped - 1n;
        significand >>= dropped;
        if (rest > half || rest === half && (significand & 1n) === 1n) {
            significand += 1n;
        }
        significand <<= dropped;
        if (significand > 0x001fffffffffffffn) {
            significand >>= 1n;
            exponent++;
        }
        fraction = significand & 0x000fffffffffffffn;
    }
    const digits = (fraction | 0x1000000000000000n).toString(16).substring(3);
    const trimmed = digits === '0000000000000' ? '0'
        : precision > 0 && precision < 13 ? digits.substring(0, precision) : digits.replace(/0{1,12}$/, '');
    return `${subnormal ? '0.' : '1.'}${trimmed}p${exponent}`;
}

/**
 * Formats a floating-point value, as the private {@code print(StringBuilder, double, ...)} of the formatter does.
 *
 * @param {Specifier} specifier the specifier.
 * @param {string} sign the leading sign already written.
 * @param {number} value the absolute value.
 * @param {boolean} negative whether the value was negative.
 * @param {boolean} isFloat whether the value came from a float.
 * @return {string} the sign and the value.
 */
function printFloatValue(specifier, sign, value, negative, isFloat) {
    const conversion = specifier.conversion;
    if (conversion === 'a') {
        const precision = specifier.precision === -1 ? 0 : Math.max(1, specifier.precision);
        const text = hexSignificand(value, precision);
        const exponentAt = text.indexOf('p');
        const body = (precision === 0 ? text.substring(0, exponentAt)
            : addZeros(text.substring(0, exponentAt), precision)) + text.substring(exponentAt);
        let result = sign + (specifier.upperCase === true ? '0X' : '0x');
        if (specifier.has('0') && specifier.width !== -1) {
            result += '0'.repeat(Math.max(0, specifier.width - text.length - 2));
        }
        return result + (specifier.upperCase === true ? body.toUpperCase() : body);
    }
    // A zero has the single digit 0 and the decimal exponent 0, as the floating-point converter reports it.
    const { digits, exponent } = value === 0 ? { digits: '0', exponent: -1 } : shortestDigits(value, isFloat);
    const decimalExponent = exponent + 1;
    if (conversion === 'e') {
        const precision = specifier.precision === -1 ? 6 : specifier.precision;
        const rounded = applyPrecision(digits, decimalExponent, precision + 1);
        // A zero keeps the exponent "+00" however its digits were rounded.
        return scientificForm(specifier, sign, value === 0 ? { digits: rounded.digits, exponent: 1 } : rounded,
            precision, negative);
    }
    if (conversion === 'f') {
        const precision = specifier.precision === -1 ? 6 : specifier.precision;
        const rounded = applyPrecision(digits, decimalExponent, decimalExponent + precision);
        let mantissa = addZeros(fillDecimal(precision, rounded.digits, rounded.exponent), precision);
        if (specifier.has('#') && precision === 0) {
            mantissa += '.';
        }
        return localizedMagnitude(sign, mantissa, 0, specifier, adjustWidth(specifier, specifier.width, negative));
    }
    // The general conversion picks the decimal or the scientific layout from the exponent after rounding. A zero
    // counts as having one digit before the point, so that it keeps one fraction digit fewer than the precision.
    let precision = specifier.precision === -1 ? 6 : Math.max(1, specifier.precision);
    const rounded = value === 0 ? { digits: '0', exponent: 1 } : applyPrecision(digits, decimalExponent, precision);
    if (value !== 0 && (rounded.exponent - 1 < -4 || rounded.exponent - 1 >= precision)) {
        return scientificForm(specifier, sign, rounded, precision - 1, negative);
    }
    const fractionDigits = precision - rounded.exponent;
    let mantissa = addZeros(fillDecimal(fractionDigits, rounded.digits, rounded.exponent), fractionDigits);
    if (specifier.has('#') && fractionDigits === 0) {
        mantissa += '.';
    }
    return localizedMagnitude(sign, mantissa, 0, specifier, adjustWidth(specifier, specifier.width, negative));
}

/**
 * Lays out a value in scientific notation and pads it, the tail both the scientific and the general conversion share.
 *
 * @param {Specifier} specifier the specifier.
 * @param {string} sign the leading sign already written.
 * @param {{digits: string, exponent: number}} rounded the digits and the decimal exponent, already rounded.
 * @param {number} precision the number of fraction digits of the mantissa.
 * @param {boolean} negative whether the value was negative.
 * @return {string} the sign and the value.
 */
function scientificForm(specifier, sign, rounded, precision, negative) {
    const filled = fillScientific(precision, rounded.digits, rounded.exponent);
    let mantissa = addZeros(filled.mantissa, precision);
    if (specifier.has('#') && precision === 0) {
        mantissa += '.';
    }
    let width = specifier.width;
    if (width !== -1) {
        width = adjustWidth(specifier, width - filled.exponent.length - 1, negative);
    }
    return `${localizedMagnitude(sign, mantissa, 0, specifier, width)}`
        + `${specifier.upperCase === true ? 'E' : 'e'}${filled.exponent.charAt(0)}`
        + `${filled.exponent.substring(1)}`;
}

/**
 * Formats a big decimal, which the formatter rounds exactly instead of through the digits of a double.
 *
 * @param {Specifier} specifier the specifier.
 * @param {string} sign the leading sign already written.
 * @param {JavaBigDecimal} value the absolute value.
 * @param {boolean} negative whether the value was negative.
 * @return {string} the sign and the value.
 */
function printBigDecimal(specifier, sign, value, negative) {
    const conversion = specifier.conversion;
    if (conversion === 'a') {
        failConversion(specifier, value);
    }
    const digits = value.unscaledDigits();
    const exponent = digits.length - value.scale;
    if (conversion === 'f') {
        const precision = specifier.precision === -1 ? 6 : specifier.precision;
        let mantissa = value.setScale(precision).toPlainString();
        if (precision === 0 && specifier.has('#')) {
            mantissa += '.';
        }
        return localizedMagnitude(sign, mantissa, 0, specifier, adjustWidth(specifier, specifier.width, negative));
    }
    if (conversion === 'e') {
        const precision = specifier.precision === -1 ? 6 : specifier.precision;
        const rounded = value.unscaled === 0n
            ? { digits: '0', exponent: 1 }
            : applyPrecision(digits, exponent, precision + 1);
        return scientificForm(specifier, sign, rounded, precision, negative);
    }
    const precision = specifier.precision === -1 ? 6 : Math.max(1, specifier.precision);
    // The general conversion compares the value itself, not its rounding, with the bounds of the decimal layout.
    const plain = value.unscaled === 0n
        || exponent - 1 >= -4 && exponent - 1 < precision;
    if (!plain) {
        return scientificForm(specifier, sign, applyPrecision(digits, exponent, precision), precision - 1, negative);
    }
    const fractionDigits = precision - (value.unscaled === 0n ? 0 : exponent);
    const mantissa = value.setScale(Math.max(0, fractionDigits)).toPlainString();
    return localizedMagnitude(sign, mantissa, 0, specifier, adjustWidth(specifier, specifier.width, negative));
}

/**
 * Throws the exception a conversion raises for an argument of the wrong type.
 *
 * @param {Specifier} specifier the specifier.
 * @param {*} argument the argument.
 * @return {never} never returns.
 */
function failConversion(specifier, argument) {
    throw new IllegalFormatConversionException(`${specifier.conversion} != ${classNameOf(argument)}`);
}

/**
 * Formats an integral value.
 *
 * @param {Specifier} specifier the specifier.
 * @param {bigint} value the value.
 * @param {number} bits the width of the type of the value in bits.
 * @return {string} the formatted value.
 */
function printIntegral(specifier, value, bits) {
    if (specifier.conversion === 'd') {
        const negative = value < 0n;
        const text = value.toString();
        const sign = leadingSign(specifier, negative);
        const width = adjustWidth(specifier, specifier.width, negative);
        return justify(specifier,
            localizedMagnitude(sign, text, negative ? 1 : 0, specifier, width) + trailingSign(specifier, negative));
    }
    specifier.checkBadFlags('(', ' ', '+');
    const unsigned = value < 0n ? value + (1n << BigInt(bits)) : value;
    const radix = specifier.conversion === 'o' ? 8 : 16;
    let text = unsigned.toString(radix);
    const length = specifier.has('#') ? text.length + (radix === 8 ? 1 : 2) : text.length;
    let result = '';
    if (specifier.has('#')) {
        result += radix === 8 ? '0' : specifier.upperCase === true ? '0X' : '0x';
    }
    if (specifier.has('0') && specifier.width !== -1) {
        result += '0'.repeat(Math.max(0, specifier.width - length));
    }
    if (specifier.upperCase === true) {
        text = text.toUpperCase();
    }
    return justify(specifier, result + text);
}

/**
 * Formats one argument for a date or time conversion.
 *
 * @param {Specifier} specifier the specifier.
 * @param {*} argument the argument.
 * @return {string} the formatted field.
 */
function printDateTime(specifier, argument) {
    if (argument === null) {
        return printText(specifier, 'null');
    }
    let exact;
    if (argument instanceof JavaLong) {
        exact = argument.value;
    } else if (argument instanceof JavaDate) {
        exact = BigInt(argument.millis);
    } else {
        failConversion(specifier, argument);
    }
    const millis = Number(exact);
    const fields = fieldsOf(millis);
    // The second and the milliseconds within it are read from the exact value, which a number may round.
    const secondOfEpoch = exact >= 0n ? exact / 1000n : (exact - 999n) / 1000n;
    const millisOfSecond = Number(exact - secondOfEpoch * 1000n);
    const pad = (value, width) => String(value).padStart(width, '0');
    const hour12 = fields.hours % 12 === 0 ? 12 : fields.hours % 12;
    let text;
    switch (specifier.conversion) {
    case 'H': text = pad(fields.hours, 2); break;
    case 'I': text = pad(hour12, 2); break;
    case 'k': text = String(fields.hours); break;
    case 'l': text = String(hour12); break;
    case 'M': text = pad(fields.minutes, 2); break;
    case 'S': text = pad(fields.seconds, 2); break;
    case 'L': text = pad(millisOfSecond, 3); break;
    case 'N': text = pad(millisOfSecond * 1000000, 9); break;
    case 'p': text = fields.hours < 12 ? 'am' : 'pm'; break;
    case 'z': text = '+0000'; break;
    case 'Z': text = 'UTC'; break;
    case 's': text = secondOfEpoch.toString(); break;
    case 'Q': text = exact.toString(); break;
    case 'B': text = MONTHS[fields.month - 1]; break;
    case 'b':
    case 'h': text = SHORT_MONTHS[fields.month - 1]; break;
    case 'A': text = WEEKDAYS[fields.dayOfWeek]; break;
    case 'a': text = SHORT_WEEKDAYS[fields.dayOfWeek]; break;
    case 'C': text = pad(Math.trunc(fields.year / 100), 2); break;
    case 'Y': text = pad(fields.year, 4); break;
    case 'y': text = pad(fields.year % 100, 2); break;
    case 'j': text = pad(dayOfYear(fields), 3); break;
    case 'm': text = pad(fields.month, 2); break;
    case 'd': text = pad(fields.day, 2); break;
    case 'e': text = String(fields.day); break;
    case 'R': text = `${pad(fields.hours, 2)}:${pad(fields.minutes, 2)}`; break;
    case 'T': text = `${pad(fields.hours, 2)}:${pad(fields.minutes, 2)}:${pad(fields.seconds, 2)}`; break;
    case 'r': text = `${pad(hour12, 2)}:${pad(fields.minutes, 2)}:${pad(fields.seconds, 2)} `
        + `${fields.hours < 12 ? 'AM' : 'PM'}`; break;
    case 'D': text = `${pad(fields.month, 2)}/${pad(fields.day, 2)}/${pad(fields.year % 100, 2)}`; break;
    case 'F': text = `${pad(fields.year, 4)}-${pad(fields.month, 2)}-${pad(fields.day, 2)}`; break;
    default: text = `${SHORT_WEEKDAYS[fields.dayOfWeek]} ${SHORT_MONTHS[fields.month - 1]} ${pad(fields.day, 2)} `
        + `${pad(fields.hours, 2)}:${pad(fields.minutes, 2)}:${pad(fields.seconds, 2)} UTC ${fields.year}`;
    }
    return printText(specifier, text);
}

/**
 * Counts the days from the first of January.
 *
 * @param {{year: number, month: number, day: number}} fields the date.
 * @return {number} the day of the year, from one.
 */
function dayOfYear(fields) {
    const lengths = [31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
    const leap = fields.year % 4 === 0 && (fields.year % 100 !== 0 || fields.year % 400 === 0);
    let days = fields.day;
    for (let month = 1; month < fields.month; month++) {
        days += lengths[month - 1] + (month === 2 && leap ? 1 : 0);
    }
    return days;
}

/**
 * Formats one argument for one specifier.
 *
 * @param {Specifier} specifier the specifier.
 * @param {*} argument the argument.
 * @return {string} the formatted argument.
 */
function printArgument(specifier, argument) {
    if (specifier.dateTime) {
        return printDateTime(specifier, argument);
    }
    const conversion = specifier.conversion;
    if (conversion === 'b') {
        const value = argument === null ? 'false'
            : argument instanceof JavaBoolean ? argument.toString() : 'true';
        return printText(specifier, value);
    }
    if (conversion === 's') {
        if (specifier.has('#')) {
            // Only an argument that formats itself may ask for its alternate form.
            throw new FormatFlagsConversionMismatchException('Conversion = s, Flags = #');
        }
        return printText(specifier, javaToString(argument));
    }
    if (conversion === 'h') {
        return printText(specifier, argument === null ? 'null'
            : (javaHashCode(argument) >>> 0).toString(16));
    }
    if (conversion === 'c') {
        if (argument === null) {
            return printText(specifier, 'null');
        }
        if (argument instanceof JavaCharacter) {
            return printText(specifier, argument.value);
        }
        if (argument instanceof JavaInt) {
            if (argument.value < 0 || argument.value > 0x10ffff) {
                throw new IllegalFormatCodePointException(
                    `Code point = 0x${(argument.value >>> 0).toString(16)}`);
            }
            return printText(specifier, String.fromCodePoint(argument.value));
        }
        return failConversion(specifier, argument);
    }
    if (INTEGER_CONVERSIONS.includes(conversion)) {
        if (argument === null) {
            return printText(specifier, 'null');
        }
        if (argument instanceof JavaInt) {
            return printIntegral(specifier, BigInt(argument.value), argument.bits);
        }
        if (argument instanceof JavaLong) {
            return printIntegral(specifier, argument.value, 64);
        }
        if (argument.javaClass === 'java.math.BigInteger') {
            return printBigInteger(specifier, argument.value);
        }
        return failConversion(specifier, argument);
    }
    if (argument === null) {
        return printText(specifier, 'null');
    }
    if (argument instanceof JavaFloat || argument instanceof JavaDouble) {
        const value = argument.value;
        if (Number.isNaN(value)) {
            return justify(specifier, specifier.upperCase === true ? 'NAN' : 'NaN');
        }
        const negative = value < 0 || Object.is(value, -0);
        const sign = leadingSign(specifier, negative);
        if (!Number.isFinite(value)) {
            return justify(specifier, sign + (specifier.upperCase === true ? 'INFINITY' : 'Infinity')
                + trailingSign(specifier, negative));
        }
        return justify(specifier, printFloatValue(specifier, sign, Math.abs(value), negative,
            argument instanceof JavaFloat) + trailingSign(specifier, negative));
    }
    if (argument instanceof JavaBigDecimal) {
        const negative = argument.isNegative();
        const sign = leadingSign(specifier, negative);
        return justify(specifier, printBigDecimal(specifier, sign, argument.abs(), negative)
            + trailingSign(specifier, negative));
    }
    return failConversion(specifier, argument);
}

/**
 * Formats a big integer for an integral conversion.
 *
 * @param {Specifier} specifier the specifier.
 * @param {bigint} value the value.
 * @return {string} the formatted value.
 */
function printBigInteger(specifier, value) {
    const negative = value < 0n;
    const magnitude = negative ? -value : value;
    const sign = leadingSign(specifier, negative);
    if (specifier.conversion === 'd') {
        const width = adjustWidth(specifier, specifier.width, negative);
        return justify(specifier, localizedMagnitude(sign, magnitude.toString(), 0, specifier, width)
            + trailingSign(specifier, negative));
    }
    const radix = specifier.conversion === 'o' ? 8 : 16;
    let text = magnitude.toString(radix);
    let prefix = sign;
    if (specifier.has('#')) {
        prefix += radix === 8 ? '0' : specifier.upperCase === true ? '0X' : '0x';
    }
    if (specifier.upperCase === true) {
        text = text.toUpperCase();
    }
    if (specifier.has('0') && specifier.width !== -1) {
        const length = prefix.length + text.length + (negative && specifier.has('(') ? 1 : 0);
        prefix += '0'.repeat(Math.max(0, specifier.width - length));
    }
    return justify(specifier, prefix + text + trailingSign(specifier, negative));
}

/**
 * Prints a string, cutting it to the precision and padding it to the width.
 *
 * @param {Specifier} specifier the specifier.
 * @param {string} value the value.
 * @return {string} the formatted value.
 */
function printText(specifier, value) {
    let text = value;
    if (specifier.precision !== -1 && specifier.precision < text.length) {
        text = text.substring(0, specifier.precision);
    }
    if (specifier.upperCase === true) {
        text = text.toUpperCase();
    }
    return justify(specifier, text);
}

/**
 * Formats a string, as {@code String.format(String, Object...)} does in the English locale.
 *
 * @param {?string} format the format string.
 * @param {Array<*>} args the arguments.
 * @return {string} the formatted string.
 */
export function format(formatString, args) {
    if (formatString === null) {
        throw new NullPointerException(null);
    }
    let result = '';
    let at = 0;
    let lastIndex = -1;
    let ordinary = 0;
    while (at < formatString.length) {
        const percent = formatString.indexOf('%', at);
        if (percent < 0) {
            result += formatString.substring(at);
            break;
        }
        result += formatString.substring(at, percent);
        at = percent + 1;
        if (at >= formatString.length) {
            throw new UnknownFormatConversionException("Conversion = '%'");
        }
        const conversion = formatString.charAt(at);
        let specifier;
        if (isValidConversion(conversion) && conversion !== 't') {
            specifier = new Specifier(conversion);
            at++;
        } else {
            SPECIFIER.lastIndex = percent;
            const parts = SPECIFIER.exec(formatString);
            if (parts === null || parts.index !== percent) {
                throw new UnknownFormatConversionException(`Conversion = '${conversion}'`);
            }
            specifier = new Specifier(conversion, parts);
            at = percent + parts[0].length;
        }
        if (specifier.conversion === '%') {
            result += justify(specifier, '%');
            continue;
        }
        if (specifier.conversion === 'n') {
            result += LINE_SEPARATOR;
            continue;
        }
        let argument;
        if (specifier.has('<')) {
            if (lastIndex < 0) {
                throw new MissingFormatArgumentException(`Format specifier '${specifier.toString()}'`);
            }
            argument = args[lastIndex];
        } else if (specifier.index > 0) {
            lastIndex = specifier.index - 1;
            if (lastIndex >= args.length) {
                throw new MissingFormatArgumentException(`Format specifier '${specifier.toString()}'`);
            }
            argument = args[lastIndex];
        } else {
            lastIndex = ordinary++;
            if (lastIndex >= args.length) {
                throw new MissingFormatArgumentException(`Format specifier '${specifier.toString()}'`);
            }
            argument = args[lastIndex];
        }
        result += printArgument(specifier, argument);
    }
    return result;
}
