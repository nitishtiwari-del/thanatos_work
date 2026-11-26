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
 * java.util.Formatter as String.format uses it, for the conversions the help
 * writers reach through HelpAppendable.appendFormat and the ones the library
 * itself formats with. The exceptions carry the binary names and messages of
 * the Java class library, and the floating point conversions round the
 * shortest decimal representation of the value half up.
 */

import {
    DuplicateFormatFlagsException,
    FormatFlagsConversionMismatchException,
    IllegalFormatCodePointException,
    IllegalFormatConversionException,
    IllegalFormatFlagsException,
    IllegalFormatPrecisionException,
    MissingFormatArgumentException,
    MissingFormatWidthException,
    UnknownFormatConversionException,
} from './errors.js';
import { lineSeparator } from './system.js';
import { JBigDecimal, JBigInteger } from './bignum.js';
import {
    JBoolean,
    JByte,
    JCharacter,
    JDouble,
    JFloat,
    JInteger,
    JLong,
    JShort,
    shortestDoubleDigits,
    shortestFloatDigits,
} from './numbers.js';
import { roundHalfUpOnDigits } from './rounding.js';

/** The regular expression of a format specifier. */
const SPECIFIER = /%(\d+\$)?([-#+ 0,(<]*)(\d+)?(?:\.(\d+))?([tT])?([a-zA-Z%])/y;

/** The order the formatter's flags print in. */
const FLAG_ORDER = '-#+ 0,(';

/**
 * The checks the formatter makes for a conversion, in the order it makes them,
 * split at the argument it fetches first. Each entry is one check: that the
 * left aligned or zero padded conversion has a width, that the precision is
 * allowed, that the plus and space flags or the left align and zero pad flags
 * are not combined, or that the given flags are not used, in which case the
 * exception names the flags in FLAG_ORDER.
 */
const CHECKS = {
    s: [['width', '-'], ['bad', '+', ' ', '0', ',', '('], ['combo'], ['bad', '#']],
    S: [['width', '-'], ['bad', '+', ' ', '0', ',', '('], ['combo'], ['bad', '#']],
    b: [['bad', '#'], ['width', '-'], ['bad', '+', ' ', '0', ',', '('], ['combo']],
    B: [['bad', '#'], ['width', '-'], ['bad', '+', ' ', '0', ',', '('], ['combo']],
    h: [['bad', '#'], ['width', '-'], ['bad', '+', ' ', '0', ',', '('], ['combo']],
    H: [['bad', '#'], ['width', '-'], ['bad', '+', ' ', '0', ',', '('], ['combo']],
    c: [['precision'], ['bad', '#', '+', ' ', '0', ',', '('], ['combo'], ['width', '-']],
    C: [['precision'], ['bad', '#', '+', ' ', '0', ',', '('], ['combo'], ['width', '-']],
    d: [['width', '-', '0'], ['precision'], ['combo'], ['bad', '#']],
    o: [['width', '-', '0'], ['precision'], ['combo'], ['bad', ','], ['argument'], ['bad', '+', ' ', '(']],
    x: [['width', '-', '0'], ['precision'], ['combo'], ['bad', ','], ['argument'], ['bad', '+', ' ', '(']],
    X: [['width', '-', '0'], ['precision'], ['combo'], ['bad', ','], ['argument'], ['bad', '+', ' ', '(']],
    e: [['width', '-', '0'], ['combo'], ['bad', ',']],
    E: [['width', '-', '0'], ['combo'], ['bad', ',']],
    g: [['width', '-', '0'], ['combo'], ['bad', '#']],
    G: [['width', '-', '0'], ['combo'], ['bad', '#']],
    f: [['width', '-', '0'], ['combo']],
    F: [['width', '-', '0'], ['combo']],
    a: [['width', '-', '0'], ['combo'], ['bad', ',', '(']],
    A: [['width', '-', '0'], ['combo'], ['bad', ',', '(']],
};

/**
 * Formats the arguments with the format string, as String.format does.
 * @param {string} format the format string
 * @param {Object[]} args the arguments
 * @returns {string} the formatted text
 */
export function format(format, args = []) {
    let out = '';
    let i = 0;
    let next = 0;
    let last = -1;
    while (i < format.length) {
        const percent = format.indexOf('%', i);
        if (percent < 0) {
            return out + format.slice(i);
        }
        out += format.slice(i, percent);
        const specifier = parseSpecifier(format, percent);
        const { text, index, flags, width, precision, conversion, datePrefix } = specifier;
        if (conversion === '%' || conversion === 'n') {
            const literal = conversion === '%' ? '%' : lineSeparator;
            out += pad(literal, flags, width, false);
            i = percent + text.length;
            continue;
        }
        const postChecks = prePrintChecks(flags, width, precision, conversion, text);
        let arg;
        if (index > 0) {
            if (index - 1 >= args.length) {
                throw new MissingFormatArgumentException(`Format specifier '${text}'`);
            }
            arg = args[index - 1];
            last = index - 1;
        } else if (flags.includes('<')) {
            if (last < 0) {
                throw new MissingFormatArgumentException(`Format specifier '${text}'`);
            }
            arg = args[last];
        } else {
            if (next >= args.length) {
                throw new MissingFormatArgumentException(`Format specifier '${text}'`);
            }
            arg = args[next];
            last = next;
            next += 1;
        }
        postPrintChecks(postChecks, flags, width, precision, conversion, text);
        out += print(arg, flags, width, precision, conversion, datePrefix);
        i = percent + text.length;
    }
    return out;
}

/**
 * Parses the format specifier starting at the percent sign.
 * @param {string} format the format string
 * @param {number} start the index of the percent sign
 * @returns {{text: string, index: number, flags: string, width: number,
 *            precision: number, conversion: string, datePrefix: string}} the parts
 * @throws {UnknownFormatConversionException} when the specifier is not valid
 */
function parseSpecifier(format, start) {
    SPECIFIER.lastIndex = start;
    const match = SPECIFIER.exec(format);
    if (!match || match.index !== start) {
        const c = start + 1 < format.length ? format[start + 1] : '%';
        throw new UnknownFormatConversionException(`Conversion = '${c}'`);
    }
    const flags = match[2];
    const seen = new Set();
    for (const f of flags) {
        if (seen.has(f)) {
            throw new DuplicateFormatFlagsException(`Flags = '${f}'`);
        }
        seen.add(f);
    }
    const conversion = match[6];
    // The specifier text the formatter prints in its errors writes the flags
    // in the order its Flags class keeps them.
    const flagsStart = (match[1] ? match[1].length : 0) + 1;
    const text = match[0].slice(0, flagsStart) + [...flags].sort(flagOrder).join('')
        + match[0].slice(flagsStart + flags.length);
    return {
        text,
        index: match[1] ? Number(match[1].slice(0, -1)) : 0,
        flags,
        width: match[3] !== undefined ? Number(match[3]) : -1,
        precision: match[4] !== undefined ? Number(match[4]) : -1,
        conversion,
        datePrefix: match[5] || '',
    };
}

/**
 * Performs the checks the formatter makes for a conversion before it looks
 * for the argument, in the order it makes them, and returns the checks that
 * come after the argument.
 * @param {string} flags the flags
 * @param {number} width the width, or -1
 * @param {number} precision the precision, or -1
 * @param {string} conversion the conversion character
 * @param {string} text the specifier text
 * @returns {Array[]} the checks that follow the argument
 */
function prePrintChecks(flags, width, precision, conversion, text) {
    const checks = CHECKS[conversion] || [];
    let argumentAt = checks.length;
    for (let i = 0; i < checks.length; i++) {
        if (checks[i][0] === 'argument') {
            argumentAt = i;
            break;
        }
        runCheck(checks[i], flags, width, precision, conversion, text);
    }
    return checks.slice(argumentAt + 1);
}

/**
 * Performs the checks the formatter makes after it has the argument.
 * @param {Array[]} checks the checks to run
 * @param {string} flags the flags
 * @param {number} width the width, or -1
 * @param {number} precision the precision, or -1
 * @param {string} conversion the conversion character
 * @param {string} text the specifier text
 */
function postPrintChecks(checks, flags, width, precision, conversion, text) {
    for (const check of checks) {
        runCheck(check, flags, width, precision, conversion, text);
    }
}

/**
 * Runs one check of a conversion.
 * @param {Array} check the check
 * @param {string} flags the flags
 * @param {number} width the width, or -1
 * @param {number} precision the precision, or -1
 * @param {string} conversion the conversion character
 * @param {string} text the specifier text
 */
function runCheck(check, flags, width, precision, conversion, text) {
    if (check[0] === 'width' && width < 0 && [...flags].some((f) => check.includes(f))) {
        throw new MissingFormatWidthException(text);
    }
    if (check[0] === 'precision' && precision >= 0) {
        throw new IllegalFormatPrecisionException(precision);
    }
    if (check[0] === 'bad') {
        const bad = check.slice(1).filter((f) => flags.includes(f)).sort(flagOrder).join('');
        if (bad !== '') {
            throw new FormatFlagsConversionMismatchException(`Conversion = ${conversion}, Flags = ${bad}`);
        }
    }
    if (check[0] === 'combo' && flags.includes('+') && flags.includes(' ')
        || check[0] === 'combo' && flags.includes('-') && flags.includes('0')) {
        throw new IllegalFormatFlagsException(`Flags = '${[...flags].sort(flagOrder).join('')}'`);
    }
}

/**
 * Prints one argument with one conversion.
 * @param {Object} arg the argument, may be null
 * @param {string} flags the flags
 * @param {number} width the width, or -1
 * @param {number} precision the precision, or -1
 * @param {string} conversion the conversion character
 * @param {string} datePrefix the date prefix, or the empty string
 * @returns {string} the formatted argument
 */
function print(arg, flags, width, precision, conversion, datePrefix) {
    if (datePrefix) {
        // The date conversions take no argument the front end can build.
        throw new IllegalFormatConversionException(`${conversion} != ${argClassName(arg)}`);
    }
    let body = formatBody(arg, flags, width, precision, conversion);
    if (/[A-Z]/.test(conversion)) {
        body = body.toUpperCase();
    }
    if (flags.includes('0') && !flags.includes('-') && !/^NaN|Infinity/.test(body)) {
        return pad(body, flags, width, true);
    }
    return pad(body, flags, width, false);
}

/**
 * Formats the body of an argument before the width is applied.
 * @param {Object} arg the argument
 * @param {string} flags the flags
 * @param {number} width the width
 * @param {number} precision the precision
 * @param {string} conversion the conversion character
 * @returns {string} the formatted body
 */
function formatBody(arg, flags, width, precision, conversion) {
    switch (conversion) {
        case 'b':
        case 'B':
            return toPrecision(formatBoolean(arg), precision);
        case 'h':
        case 'H':
            return toPrecision(formatHashCode(arg), precision);
        case 's':
        case 'S': {
            let s = valueOf(arg);
            if (conversion === 'S') {
                s = s.toUpperCase();
            }
            return toPrecision(s, precision);
        }
        case 'c':
        case 'C':
            return formatCharacter(arg, conversion);
        case 'd':
            return formatDecimal(arg, flags);
        case 'o':
            return formatRadix(arg, flags, conversion);
        case 'x':
            return formatRadix(arg, flags, conversion);
        case 'X':
            return formatRadix(arg, flags, conversion);
        case 'f':
            return formatFixed(arg, flags, precision);
        case 'e':
        case 'E':
            return formatScientific(arg, flags, precision);
        case 'g':
        case 'G':
            return formatGeneral(arg, flags, precision);
        case 'a':
        case 'A':
            return formatHexFloat(arg, conversion);
        default:
            throw new UnknownFormatConversionException(`Conversion = '${conversion}'`);
    }
}

/**
 * Truncates the text to the precision.
 * @param {string} s the text
 * @param {number} precision the precision, or -1
 * @returns {string} the truncated text
 */
function toPrecision(s, precision) {
    if (precision >= 0 && s.length > precision) {
        return s.slice(0, precision);
    }
    return s;
}

/**
 * The String.valueOf of an argument.
 * @param {Object} arg the argument
 * @returns {string} the value as a string
 */
function valueOf(arg) {
    if (arg === null || arg === undefined) {
        return 'null';
    }
    if (typeof arg === 'string') {
        return arg;
    }
    return String(arg);
}

/**
 * The binary class name of an argument.
 * @param {Object} arg the argument
 * @returns {string} the class name
 */
function argClassName(arg) {
    if (arg === null || arg === undefined) {
        return 'null';
    }
    if (typeof arg === 'string') {
        return 'java.lang.String';
    }
    if (typeof arg.getClass === 'function') {
        return arg.getClass().getName();
    }
    return 'java.lang.Object';
}

/**
 * Formats a boolean argument.
 * @param {Object} arg the argument
 * @returns {string} the formatted value
 */
function formatBoolean(arg) {
    if (arg === null || arg === undefined) {
        return 'false';
    }
    if (arg instanceof JBoolean) {
        return arg.value ? 'true' : 'false';
    }
    return 'true';
}

/**
 * Formats the hash code of an argument.
 * @param {Object} arg the argument
 * @returns {string} the formatted hash code
 */
function formatHashCode(arg) {
    if (arg === null || arg === undefined) {
        return 'null';
    }
    return (hashCode(arg) >>> 0).toString(16);
}

/**
 * The hashCode of an argument.
 * @param {Object} arg the argument
 * @returns {number} the hash code
 */
function hashCode(arg) {
    if (typeof arg === 'string') {
        let h = 0;
        for (let i = 0; i < arg.length; i++) {
            h = (Math.imul(h, 31) + arg.charCodeAt(i)) | 0;
        }
        return h;
    }
    if (arg instanceof JCharacter) {
        return arg.value.charCodeAt(0);
    }
    if (arg instanceof JBoolean) {
        return arg.value ? 1231 : 1237;
    }
    if (arg instanceof JByte || arg instanceof JShort || arg instanceof JInteger) {
        return arg.value;
    }
    if (arg instanceof JLong) {
        const v = arg.value;
        return Number((v ^ (v >> 32n)) & 0xffffffffn) | 0;
    }
    if (arg instanceof JDouble || arg instanceof JFloat) {
        const bits = doubleBits(arg.value);
        return Number((bits ^ (bits >> 32n)) & 0xffffffffn) | 0;
    }
    if (arg instanceof JBigInteger) {
        return bigIntegerHashCode(arg.value);
    }
    if (arg instanceof JBigDecimal) {
        return (bigIntegerHashCodeOf(arg.unscaled) * 31 + arg.scale) | 0;
    }
    return 0;
}

/**
 * The bits of a double.
 * @param {number} value the double
 * @returns {bigint} the bits
 */
function doubleBits(value) {
    const buffer = new DataView(new ArrayBuffer(8));
    buffer.setFloat64(0, value);
    const high = buffer.getUint32(0);
    const low = buffer.getUint32(4);
    return (BigInt(high) << 32n) | BigInt(low);
}

/**
 * The BigInteger.hashCode of a value.
 * @param {bigint} value the value
 * @returns {number} the hash code
 */
function bigIntegerHashCodeOf(value) {
    if (value === 0n) {
        return 0;
    }
    const sign = value < 0n ? -1 : 1;
    let h = sign;
    // BigInteger walks the magnitude's int words from the least significant.
    const magnitude = value < 0n ? -value : value;
    const words = [];
    let m = magnitude;
    while (m > 0n) {
        words.push(m & 0xffffffffn);
        m >>= 32n;
    }
    for (let i = words.length - 1; i >= 0; i--) {
        h = (Math.imul(h, 31) + Number(words[i])) | 0;
    }
    return h;
}

/**
 * Formats a character argument.
 * @param {Object} arg the argument
 * @param {string} conversion the conversion character
 * @returns {string} the formatted character
 * @throws {IllegalFormatConversionException} when the argument is not a character
 * @throws {IllegalFormatCodePointException} when the code point is not valid
 */
function formatCharacter(arg, conversion) {
    if (arg === null || arg === undefined) {
        return 'null';
    }
    if (arg instanceof JCharacter) {
        return arg.value;
    }
    if (arg instanceof JByte || arg instanceof JShort || arg instanceof JInteger) {
        const code = arg.value;
        if (!isValidCodePoint(code)) {
            throw new IllegalFormatCodePointException(`Code point = 0x${code.toString(16)}`);
        }
        return String.fromCodePoint(code);
    }
    throw new IllegalFormatConversionException(`${conversion} != ${argClassName(arg)}`);
}

/**
 * Tests whether the code point is valid.
 * @param {number} code the code point
 * @returns {boolean} whether the code point is valid
 */
function isValidCodePoint(code) {
    return code >= 0 && code <= 0x10ffff && !(code >= 0xd800 && code <= 0xdfff);
}

/**
 * Formats an integer argument in decimal.
 * @param {Object} arg the argument
 * @param {string} flags the flags
 * @returns {string} the formatted value
 * @throws {IllegalFormatConversionException} when the argument is not an integer
 */
function formatDecimal(arg, flags) {
    if (arg === null || arg === undefined) {
        return 'null';
    }
    let value;
    if (arg instanceof JByte || arg instanceof JShort || arg instanceof JInteger) {
        value = BigInt(arg.value);
    } else if (arg instanceof JLong || arg instanceof JBigInteger) {
        value = arg.value;
    } else {
        throw new IllegalFormatConversionException(`d != ${argClassName(arg)}`);
    }
    const negative = value < 0n;
    let digits = (negative ? -value : value).toString();
    if (flags.includes(',')) {
        digits = group(digits);
    }
    let body;
    if (negative) {
        body = flags.includes('(') ? `(${digits})` : `-${digits}`;
    } else if (flags.includes('+')) {
        body = `+${digits}`;
    } else if (flags.includes(' ')) {
        body = ` ${digits}`;
    } else {
        body = digits;
    }
    return body;
}

/**
 * Formats an integer argument in octal or hexadecimal.
 * @param {Object} arg the argument
 * @param {string} flags the flags
 * @param {string} conversion the conversion character
 * @returns {string} the formatted value
 * @throws {IllegalFormatConversionException} when the argument is not an integer
 */
function formatRadix(arg, flags, conversion) {
    if (arg === null || arg === undefined) {
        return 'null';
    }
    let value;
    let bits;
    if (arg instanceof JByte) {
        value = BigInt(arg.value);
        bits = 8n;
    } else if (arg instanceof JShort) {
        value = BigInt(arg.value);
        bits = 16n;
    } else if (arg instanceof JInteger) {
        value = BigInt(arg.value);
        bits = 32n;
    } else if (arg instanceof JLong) {
        value = arg.value;
        bits = 64n;
    } else if (arg instanceof JBigInteger) {
        value = arg.value;
        bits = null;
    } else {
        throw new IllegalFormatConversionException(`${conversion} != ${argClassName(arg)}`);
    }
    const radix = conversion === 'o' ? 8 : 16;
    let digits;
    if (bits !== null) {
        const mask = (1n << bits) - 1n;
        digits = (value & mask).toString(radix);
    } else if (value < 0n) {
        // A negative BigInteger prints as two's complement of its magnitude.
        const magnitude = -value;
        const width = ((magnitude.toString(16).length + 15) >> 4) << 4;
        digits = ((1n << BigInt(width)) + value).toString(radix);
    } else {
        digits = value.toString(radix);
    }
    let prefix = '';
    if (flags.includes('#')) {
        prefix = conversion === 'o' ? '0' : conversion === 'x' ? '0x' : '0X';
    }
    let body = prefix + digits;
    if (conversion === 'X') {
        body = body.toUpperCase();
    }
    return body;
}

/**
 * Groups the digits with commas.
 * @param {string} digits the digits
 * @returns {string} the grouped digits
 */
function group(digits) {
    const parts = [];
    let i = digits.length;
    while (i > 3) {
        parts.unshift(digits.slice(i - 3, i));
        i -= 3;
    }
    parts.unshift(digits.slice(0, i));
    return parts.join(',');
}

/**
 * Formats a floating point argument with %f.
 * @param {Object} arg the argument
 * @param {string} flags the flags
 * @param {number} precision the precision, or -1
 * @returns {string} the formatted value
 * @throws {IllegalFormatConversionException} when the argument is not a float
 */
function formatFixed(arg, flags, precision) {
    const p = precision < 0 ? 6 : precision;
    const value = floatValue(arg, 'f');
    if (typeof value !== 'number') {
        return value;
    }
    if (!Number.isFinite(value)) {
        return nonFinite(value, flags, false);
    }
    const negative = floatValueSign(arg, value);
    const { digits, pointPos } = decimalDigits(arg, Math.abs(value));
    const rounded = roundHalfUpOnDigits(digits, pointPos, -p);
    const plain = decimalForm(rounded, p, flags.includes('#') || p > 0, flags.includes(','));
    return applySign(negative, plain, flags);
}

/**
 * Formats a floating point argument with %e.
 * @param {Object} arg the argument
 * @param {string} flags the flags
 * @param {number} precision the precision, or -1
 * @returns {string} the formatted value
 * @throws {IllegalFormatConversionException} when the argument is not a float
 */
function formatScientific(arg, flags, precision) {
    const p = precision < 0 ? 6 : precision;
    const value = floatValue(arg, 'e');
    if (typeof value !== 'number') {
        return value;
    }
    if (!Number.isFinite(value)) {
        return nonFinite(value, flags, false);
    }
    const negative = floatValueSign(arg, value);
    const { digits, pointPos } = decimalDigits(arg, Math.abs(value));
    const significant = roundSignificant(digits, pointPos, p + 1);
    const fraction = p === 0 ? '' : `.${significant.digits.slice(1).padEnd(p, '0')}`;
    const body = `${significant.digits[0]}${fraction}e${exponentPart(significant.exponent)}`;
    return applySign(negative, body, flags);
}

/**
 * Formats a floating point argument with %g.
 * @param {Object} arg the argument
 * @param {string} flags the flags
 * @param {number} precision the precision, or -1
 * @returns {string} the formatted value
 * @throws {IllegalFormatConversionException} when the argument is not a float
 */
function formatGeneral(arg, flags, precision) {
    let p = precision < 0 ? 6 : precision;
    if (p === 0) {
        p = 1;
    }
    const value = floatValue(arg, 'g');
    if (typeof value !== 'number') {
        return value;
    }
    if (!Number.isFinite(value)) {
        return nonFinite(value, flags, false);
    }
    const negative = floatValueSign(arg, value);
    const { digits, pointPos } = decimalDigits(arg, Math.abs(value));
    const significant = roundSignificant(digits, pointPos, p);
    let body;
    if (significant.exponent < -4 || significant.exponent >= p) {
        const fraction = p === 1 ? '' : `.${significant.digits.slice(1).padEnd(p - 1, '0')}`;
        body = `${significant.digits[0]}${fraction}e${exponentPart(significant.exponent)}`;
    } else {
        const decimals = p - 1 - significant.exponent;
        body = decimalForm(significant.digits, decimals, decimals > 0, false);
    }
    return applySign(negative, body, flags);
}

/**
 * The digits and decimal point position the floating conversions round: the
 * shortest decimal representation of a double, widened from a float, or the
 * exact digits of a BigDecimal.
 * @param {Object} arg the argument
 * @param {number} value the magnitude of the value
 * @returns {{digits: string, pointPos: number}} the digits and point position
 */
function decimalDigits(arg, value) {
    if (arg instanceof JBigDecimal) {
        const unscaled = arg.unscaled;
        if (unscaled === 0n) {
            return { digits: '0', pointPos: 1 - arg.scale };
        }
        const digits = (unscaled < 0n ? -unscaled : unscaled).toString();
        return { digits, pointPos: digits.length - arg.scale };
    }
    if (value === 0) {
        return { digits: '0', pointPos: 1 };
    }
    return shortestDoubleDigits(value);
}

/**
 * Tests whether a floating point value prints as negative.
 * @param {Object} arg the argument
 * @param {number} value the value
 * @returns {boolean} whether the value is negative
 */
function floatValueSign(arg, value) {
    if (arg instanceof JBigDecimal) {
        return arg.unscaled < 0n;
    }
    return Object.is(value, -0) || value < 0;
}

/**
 * The exponent part of an %e or %g conversion, with the sign and two digits.
 * @param {number} exponent the decimal exponent
 * @returns {string} the exponent part
 */
function exponentPart(exponent) {
    const sign = exponent < 0 ? '-' : '+';
    return `${sign}${String(Math.abs(exponent)).padStart(2, '0')}`;
}

/**
 * Formats a floating point argument with %a.
 * @param {Object} arg the argument
 * @param {string} conversion the conversion character
 * @returns {string} the formatted value
 * @throws {IllegalFormatConversionException} when the argument is not a float
 */
function formatHexFloat(arg, conversion) {
    const value = floatValue(arg, 'a');
    if (typeof value !== 'number') {
        return value;
    }
    if (Number.isNaN(value)) {
        return conversion === 'A' ? 'NAN' : 'NaN';
    }
    if (!Number.isFinite(value)) {
        return conversion === 'A' ? (value < 0 ? '-INFINITY' : 'INFINITY') : (value < 0 ? '-Infinity' : 'Infinity');
    }
    const bits = doubleBits(value);
    const sign = value < 0 || Object.is(value, -0) ? '-' : '';
    const biased = Number((bits >> 52n) & 0x7ffn);
    const fraction = bits & 0xfffffffffffffn;
    let leading;
    let exponent;
    if (value === 0) {
        leading = '0';
        exponent = 0;
    } else if (biased === 0) {
        leading = '0';
        exponent = -1022;
    } else {
        leading = '1';
        exponent = biased - 1023;
    }
    let fractionDigits = fraction.toString(16).padStart(13, '0');
    fractionDigits = fractionDigits.replace(/0+$/, '');
    if (fractionDigits === '') {
        fractionDigits = '0';
    }
    const body = `${sign}0x${leading}.${fractionDigits}p${exponent}`;
    return conversion === 'A' ? body.toUpperCase() : body;
}

/**
 * The NaN or Infinity string of a conversion.
 * @param {number} value the value
 * @param {string} flags the flags
 * @param {boolean} upper whether the conversion is upper case
 * @returns {string} the formatted value
 */
function nonFinite(value, flags, upper) {
    let s;
    if (Number.isNaN(value)) {
        s = upper ? 'NAN' : 'NaN';
    } else if (value > 0) {
        s = upper ? 'INFINITY' : 'Infinity';
    } else {
        s = upper ? '-INFINITY' : '-Infinity';
    }
    if (value < 0 && flags.includes('(')) {
        return `(${s.slice(1)})`;
    }
    return s;
}

/**
 * The double value of a floating point argument, or the string "null" for a
 * null argument.
 * @param {Object} arg the argument
 * @param {string} conversion the conversion character
 * @returns {number|string} the value, or "null"
 * @throws {IllegalFormatConversionException} when the argument is not a float
 */
function floatValue(arg, conversion) {
    if (arg === null || arg === undefined) {
        return 'null';
    }
    if (arg instanceof JFloat || arg instanceof JDouble) {
        return arg.value;
    }
    if (conversion === 'a' || conversion === 'A') {
        throw new IllegalFormatConversionException(`${conversion} != ${argClassName(arg)}`);
    }
    if (arg instanceof JBigDecimal) {
        return arg.doubleValue();
    }
    throw new IllegalFormatConversionException(`${conversion} != ${argClassName(arg)}`);
}

/**
 * Rounds a magnitude, given as digits and a point position, to the given
 * number of significant digits, half up.
 * @param {string} digits the digits of the value
 * @param {number} pointPos the number of digits before the decimal point
 * @param {number} count the number of digits to keep
 * @returns {{digits: string, exponent: number}} the digits and the decimal
 *          exponent of the first digit
 */
function roundSignificant(digits, pointPos, count) {
    if (stripLeadingZeros(digits) === '0') {
        return { digits: '0'.repeat(count), exponent: 0 };
    }
    const de = pointPos - count;
    const rounded = roundHalfUpOnDigits(digits, pointPos, de);
    let result = stripLeadingZeros(rounded);
    let exponent = pointPos - 1;
    if (result.length > count) {
        // The rounding carried into a new digit.
        result = result.slice(0, count);
        exponent += 1;
    }
    return { digits: result, exponent };
}

/**
 * Removes the leading zeros of a digit string.
 * @param {string} digits the digits
 * @returns {string} the digits without leading zeros
 */
function stripLeadingZeros(digits) {
    const stripped = digits.replace(/^0+/, '');
    return stripped === '' ? '0' : stripped;
}

/**
 * Formats rounded digits as a decimal with the given number of places.
 * @param {string} digits the digits of the magnitude
 * @param {number} decimals the number of places after the point
 * @param {boolean} showPoint whether to show the decimal point when there are
 *        no places
 * @param {boolean} grouping whether to group the integer part with commas
 * @returns {string} the formatted magnitude
 */
function decimalForm(digits, decimals, showPoint, grouping) {
    const magnitude = stripLeadingZeros(digits);
    let intPart;
    let fracPart;
    if (decimals <= 0) {
        intPart = magnitude;
        fracPart = showPoint ? '.' : '';
    } else if (magnitude.length <= decimals) {
        intPart = '0';
        fracPart = `.${'0'.repeat(decimals - magnitude.length)}${magnitude}`;
    } else {
        intPart = magnitude.slice(0, magnitude.length - decimals);
        fracPart = `.${magnitude.slice(magnitude.length - decimals)}`;
    }
    if (grouping) {
        intPart = group(intPart);
    }
    return intPart + fracPart;
}

/**
 * Applies the sign and the sign flags to a formatted magnitude.
 * @param {boolean} negative whether the value is negative
 * @param {string} body the formatted magnitude
 * @param {string} flags the flags
 * @returns {string} the signed value
 */
function applySign(negative, body, flags) {
    if (negative) {
        return flags.includes('(') ? `(${body})` : `-${body}`;
    }
    if (flags.includes('+')) {
        return `+${body}`;
    }
    if (flags.includes(' ')) {
        return ` ${body}`;
    }
    return body;
}

/**
 * Pads the body to the width.
 * @param {string} body the formatted body
 * @param {string} flags the flags
 * @param {number} width the width, or -1
 * @param {boolean} zero whether to pad with zeros
 * @returns {string} the padded body
 */
function pad(body, flags, width, zero) {
    if (width < 0 || body.length >= width) {
        return body;
    }
    const fill = width - body.length;
    if (zero && !flags.includes('-')) {
        // Zero padding goes behind the sign and the radix prefix.
        let index = 0;
        if (body.length > 0 && '-+( '.includes(body[0])) {
            index = 1;
        } else if (body.startsWith('0x') || body.startsWith('0X')) {
            index = 2;
        }
        return body.slice(0, index) + '0'.repeat(fill) + body.slice(index);
    }
    if (flags.includes('-')) {
        return body + ' '.repeat(fill);
    }
    return ' '.repeat(fill) + body;
}

/**
 * Compares two flag characters by the order the formatter prints them in.
 * @param {string} a the first flag
 * @param {string} b the second flag
 * @returns {number} the comparison result
 */
function flagOrder(a, b) {
    return FLAG_ORDER.indexOf(a) - FLAG_ORDER.indexOf(b);
}
