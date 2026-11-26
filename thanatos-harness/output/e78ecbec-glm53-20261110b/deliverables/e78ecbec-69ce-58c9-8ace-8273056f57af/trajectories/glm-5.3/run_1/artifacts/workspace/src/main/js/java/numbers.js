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
 * The boxed Java number types the library's converters produce, and the
 * parsing behaviour of Byte.parseByte, Short.parseShort, Integer.parseInt,
 * Long.parseLong, Float.parseFloat, Double.parseDouble and String.valueOf.
 */

import { ClassCastException, NumberFormatException, NullPointerException } from './errors.js';
import { digit } from './character.js';

const INT_MAX = 0x7fffffff;
const INT_MIN = -0x80000000;
const LONG_MAX = 0x7fffffffffffffffn;
const LONG_MIN = -0x8000000000000000n;

export { INT_MAX, INT_MIN, LONG_MAX, LONG_MIN };

/** Marker for Java objects. */
export class JObject {
    toString() {
        return this.getClass().getName();
    }
}

/** Base class of the boxed Java numbers. */
export class JNumber extends JObject {
    /** The value of the boxed number. */
    value;
}

/**
 * The value a boxed number constructor takes: the value of another boxed
 * number, or the primitive value itself.
 * @param {number|bigint|JNumber} value the value
 * @returns {number|bigint} the primitive value
 */
function unbox(value) {
    return value instanceof JNumber ? value.value : value;
}

/** java.lang.Byte. */
export class JByte extends JNumber {
    /** @param {number|JNumber} value */
    constructor(value) {
        super();
        this.value = unbox(value) | 0;
    }
    getClass() { return CLASS_BYTE; }
    toString() { return String(this.value); }
    intValue() { return this.value; }
}

/** java.lang.Short. */
export class JShort extends JNumber {
    /** @param {number|JNumber} value */
    constructor(value) {
        super();
        this.value = unbox(value) | 0;
    }
    getClass() { return CLASS_SHORT; }
    toString() { return String(this.value); }
    intValue() { return this.value; }
}

/** java.lang.Integer. */
export class JInteger extends JNumber {
    /** @param {number|JNumber} value */
    constructor(value) {
        super();
        this.value = unbox(value) | 0;
    }
    getClass() { return CLASS_INTEGER; }
    toString() { return String(this.value); }
    intValue() { return this.value; }
    longValue() { return BigInt(this.value); }
}

/** java.lang.Long. */
export class JLong extends JNumber {
    /** @param {bigint|number|JNumber} value */
    constructor(value) {
        super();
        const v = unbox(value);
        this.value = typeof v === 'bigint' ? v : BigInt(Math.trunc(v));
    }
    getClass() { return CLASS_LONG; }
    toString() { return this.value.toString(); }
    intValue() { return Number(this.value); }
    longValue() { return this.value; }
}

/** java.lang.Float. */
export class JFloat extends JNumber {
    /** @param {number|JNumber} value */
    constructor(value) {
        super();
        this.value = unbox(value);
    }
    getClass() { return CLASS_FLOAT; }
    toString() { return floatToString(this.value); }
    doubleValue() { return this.value; }
}

/** java.lang.Double. */
export class JDouble extends JNumber {
    /** @param {number|JNumber} value */
    constructor(value) {
        super();
        this.value = unbox(value);
    }
    getClass() { return CLASS_DOUBLE; }
    toString() { return doubleToString(this.value); }
    doubleValue() { return this.value; }
}

/** java.lang.Boolean. */
export class JBoolean extends JObject {
    constructor(value) {
        super();
        this.value = value;
    }
    getClass() { return CLASS_BOOLEAN; }
    toString() { return this.value ? 'true' : 'false'; }
}

/** java.lang.Character. */
export class JCharacter extends JObject {
    constructor(value) {
        super();
        this.value = value;
    }
    getClass() { return CLASS_CHARACTER; }
    toString() { return this.value; }
}

/**
 * A minimal java.lang.Class with the behaviour the library and the front end
 * use: the binary name, whether the class is an interface, the instance test,
 * whether it is an array class, and casting.
 */
export class JClass extends JObject {
    /**
     * @param {string} name the binary name
     * @param {boolean} isInterface whether the class is an interface
     * @param {function(Object): boolean} [instanceTest] tests whether a value is an instance
     * @param {boolean} [isArray] whether this is the class of an array
     */
    constructor(name, isInterface, instanceTest, isArray) {
        super();
        this.name = name;
        this.isInterface = isInterface;
        this.instanceTest = instanceTest;
        this.isArray = isArray === true;
    }
    getName() { return this.name; }
    getClass() { return CLASS_CLASS; }
    toString() { return `${this.isInterface ? 'interface ' : 'class '}${this.name}`; }
    /** Casts the value, throwing ClassCastException the way Class.cast does. */
    cast(o) {
        if (o !== null && o !== undefined && !this.isInstance(o)) {
            throw new ClassCastException(`Cannot cast ${classOf(o).getName()} to ${this.name}`);
        }
        return o;
    }
    isInstance(o) {
        if (this.instanceTest) {
            return this.instanceTest(o);
        }
        return o !== null && o !== undefined && typeof o.getClass === 'function' && o.getClass() === this;
    }
}

/**
 * A Java array whose component class the port needs to know, the values of
 * Array.newInstance and the Object[] parameters of the front end.
 */
export class JArray extends JObject {
    /**
     * @param {JClass} clazz the class of the array itself, such as
     *        {@code [Ljava.lang.Object;}
     * @param {Object[]} items the elements
     */
    constructor(clazz, items) {
        super();
        this.clazz = clazz;
        this.items = items;
    }
    getClass() { return this.clazz; }
    toString() {
        return `${this.clazz.name}@${toHexString(identityHashCode(this))}`;
    }
}

/** The counter behind the identity hash codes of the values the port builds. */
let nextIdentityHash = 0;

/**
 * The identity hash code of a value the port built: a stable stand-in for the
 * JVM's, which only appears in the identity-based text of objects and arrays
 * that the contract excludes.
 * @param {Object} o the value
 * @returns {number} the identity hash code
 */
function identityHashCode(o) {
    if (o.$identityHash === undefined) {
        nextIdentityHash += 1;
        o.$identityHash = nextIdentityHash;
    }
    return o.$identityHash;
}

/**
 * The text Integer.toHexString gives.
 * @param {number} n the value
 * @returns {string} the hex text
 */
function toHexString(n) {
    return (n >>> 0).toString(16);
}

/**
 * The class object for a boxed type, so that getClass() is cheap.
 * @param {string} name the binary name
 * @param {function(Object): boolean} [instanceTest] tests whether a value is an instance
 * @returns {JClass} the class object
 */
function boxedClass(name, instanceTest) {
    return new JClass(name, false, instanceTest);
}

/** True when the value is a Java String, which the port writes as a JS string. */
function isString(o) {
    return typeof o === 'string';
}

/** True when the value is any Java object at all. */
function isAnyObject(o) {
    return o !== null && o !== undefined;
}

/** True when the value is a Java Number. */
function isNumber(o) {
    return o instanceof JNumber;
}

export const CLASS_CLASS = boxedClass('java.lang.Class');
export const CLASS_BYTE = boxedClass('java.lang.Byte');
export const CLASS_SHORT = boxedClass('java.lang.Short');
export const CLASS_INTEGER = boxedClass('java.lang.Integer');
export const CLASS_LONG = boxedClass('java.lang.Long');
export const CLASS_FLOAT = boxedClass('java.lang.Float');
export const CLASS_DOUBLE = boxedClass('java.lang.Double');
export const CLASS_BOOLEAN = boxedClass('java.lang.Boolean');
export const CLASS_CHARACTER = boxedClass('java.lang.Character');
export const CLASS_STRING = boxedClass('java.lang.String', isString);
export const CLASS_NUMBER = boxedClass('java.lang.Number', isNumber);
export const CLASS_OBJECT = boxedClass('java.lang.Object', isAnyObject);
export const CLASS_STRING_BUILDER = boxedClass('java.lang.StringBuilder');
export const CLASS_DATE = boxedClass('java.util.Date');
export const CLASS_URL = boxedClass('java.net.URL');
export const CLASS_FILE = boxedClass('java.io.File');
export const CLASS_FILE_INPUT_STREAM = boxedClass('java.io.FileInputStream');
export const CLASS_PATH = boxedClass('sun.nio.fs.UnixPath');

/**
 * The class of a value the library built: the Java class it stands for, with
 * the primitive types of JavaScript mapped to the classes their values are.
 * @param {*} o the value
 * @returns {JClass} the class
 */
export function classOf(o) {
    if (typeof o === 'string') {
        return CLASS_STRING;
    }
    if (typeof o === 'boolean') {
        return CLASS_BOOLEAN;
    }
    if (typeof o === 'number') {
        return CLASS_DOUBLE;
    }
    if (typeof o === 'bigint') {
        return CLASS_LONG;
    }
    return o.getClass();
}

/**
 * Parses a decimal integer the way Integer.parseInt and Long.parseLong do with
 * radix 10, using Character.digit so Unicode digits are accepted.
 * @param {string} s the input, may be null
 * @returns {bigint} the signed value
 * @throws {NumberFormatException} when the input is not an integer
 */
export function parseDecimalInteger(s) {
    let sign = 1n;
    let i = 0;
    let digits = '';
    if (s === null || s === undefined) {
        throw new NumberFormatException('Cannot parse null string');
    }
    if (s.length > 0 && (s[0] === '+' || s[0] === '-')) {
        if (s[0] === '-') {
            sign = -1n;
        }
        i = 1;
    }
    for (; i < s.length; i++) {
        const d = digit(s[i], 10);
        if (d < 0) {
            throw new NumberFormatException(`For input string: "${s}"`);
        }
        digits += String(d);
    }
    if (digits.length === 0) {
        throw new NumberFormatException(`For input string: "${s}"`);
    }
    return sign * BigInt(digits);
}

/**
 * Parses a string as a Java int.
 * @param {string} s the input
 * @returns {JInteger} the parsed int
 * @throws {NumberFormatException} when the input is not an int
 */
export function parseIntValue(s) {
    const value = parseDecimalInteger(s);
    if (value > BigInt(INT_MAX) || value < BigInt(INT_MIN)) {
        throw new NumberFormatException(`For input string: "${s}"`);
    }
    return new JInteger(Number(value));
}

/**
 * Parses a string as a Java long.
 * @param {string} s the input
 * @returns {JLong} the parsed long
 * @throws {NumberFormatException} when the input is not a long
 */
export function parseLongValue(s) {
    const value = parseDecimalInteger(s);
    if (value > LONG_MAX || value < LONG_MIN) {
        throw new NumberFormatException(`For input string: "${s}"`);
    }
    return new JLong(value);
}

/**
 * Parses a string as a Java byte, the way Byte.parseByte does: parses an int
 * first and then checks the byte range.
 * @param {string} s the input
 * @returns {JByte} the parsed byte
 * @throws {NumberFormatException} when the input is not a byte
 */
export function parseByteValue(s) {
    const value = parseDecimalInteger(s);
    if (value > BigInt(INT_MAX) || value < BigInt(INT_MIN)) {
        throw new NumberFormatException(`For input string: "${s}"`);
    }
    if (value > 127n || value < -128n) {
        throw new NumberFormatException(`Value out of range. Value:"${s}" Radix:10`);
    }
    return new JByte(Number(value));
}

/**
 * Parses a string as a Java short, the way Short.parseShort does: parses an int
 * first and then checks the short range.
 * @param {string} s the input
 * @returns {JShort} the parsed short
 * @throws {NumberFormatException} when the input is not a short
 */
export function parseShortValue(s) {
    const value = parseDecimalInteger(s);
    if (value > BigInt(INT_MAX) || value < BigInt(INT_MIN)) {
        throw new NumberFormatException(`For input string: "${s}"`);
    }
    if (value > 32767n || value < -32768n) {
        throw new NumberFormatException(`Value out of range. Value:"${s}" Radix:10`);
    }
    return new JShort(Number(value));
}

/**
 * Parses a string the way Float.parseFloat does: the input is parsed as a
 * double and then narrowed to a float, so out-of-range values become
 * infinities rather than errors.
 * @param {string} s the input
 * @returns {number} the parsed float
 * @throws {NumberFormatException} when the input is not a floating point literal
 */
export function parseFloatValue(s) {
    return Math.fround(parseDouble(s));
}

/**
 * Parses a string the way Double.parseDouble does, accepting a decimal or
 * hexadecimal floating point literal, Infinity, NaN, leading and trailing
 * whitespace and an f, F, d or D suffix.
 * @param {string} s the input
 * @returns {number} the parsed double
 * @throws {NumberFormatException} when the input is not a floating point literal
 */
export function parseDouble(s) {
    if (s === null || s === undefined) {
        throw new NullPointerException(null);
    }
    let text = trimJavaWhitespace(s);
    if (text.length === 0) {
        throw new NumberFormatException('empty String');
    }
    let sign = 1;
    if (text[0] === '+' || text[0] === '-') {
        sign = text[0] === '-' ? -1 : 1;
        text = text.slice(1);
    }
    if (text === 'NaN') {
        return NaN;
    }
    if (text === 'Infinity') {
        return sign * Infinity;
    }
    if (text.length > 1 && text[0] === '0' && (text[1] === 'x' || text[1] === 'X')) {
        return sign * parseHexFloat(text.slice(2), s);
    }
    return sign * parseDecimalFloat(text, s);
}

/**
 * Removes the leading and trailing whitespace a Java string parser skips.
 * @param {string} s the input
 * @returns {string} the trimmed text
 */
function trimJavaWhitespace(s) {
    let start = 0;
    let end = s.length;
    while (start < end && isJavaWhitespace(s[start])) {
        start += 1;
    }
    while (end > start && isJavaWhitespace(s[end - 1])) {
        end -= 1;
    }
    return s.slice(start, end);
}

/**
 * Tests a character with Character.isWhitespace.
 * @param {string} c one UTF-16 code unit
 * @returns {boolean} whether the character is whitespace
 */
function isJavaWhitespace(c) {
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
    return /[\p{Zs}\p{Zl}\p{Zp}]/u.test(c) && c !== ' ' && c !== ' ' && c !== ' ';
}

/**
 * The value of an ASCII hexadecimal digit, or -1 for any other character.
 * Double.parseDouble only accepts the ASCII digits in a hexadecimal literal.
 * @param {string} c one UTF-16 code unit
 * @returns {number} the digit value, or -1
 */
function hexDigitValue(c) {
    if (c >= '0' && c <= '9') {
        return c.charCodeAt(0) - 48;
    }
    if (c >= 'a' && c <= 'f') {
        return c.charCodeAt(0) - 87;
    }
    if (c >= 'A' && c <= 'F') {
        return c.charCodeAt(0) - 55;
    }
    return -1;
}

/** The ASCII hexadecimal digits, in order of their values. */
const HEX_DIGITS = '0123456789abcdef';

/**
 * Parses the significand and binary exponent of a hexadecimal floating point
 * literal, whose digits the Java parsers only take in ASCII.
 * @param {string} text the text after the 0x prefix
 * @param {string} original the original input, for the exception message
 * @returns {number} the parsed value
 * @throws {NumberFormatException} when the literal is not valid
 */
function parseHexFloat(text, original) {
    let digits = '';
    let fractionDigits = 0;
    let i = 0;
    let sawDot = false;
    for (; i < text.length; i++) {
        const c = text[i];
        if (c === '.') {
            if (sawDot) {
                throw new NumberFormatException('multiple points');
            }
            sawDot = true;
            continue;
        }
        const d = hexDigitValue(c);
        if (d < 0) {
            break;
        }
        digits += HEX_DIGITS[d];
        if (sawDot) {
            fractionDigits += 1;
        }
    }
    if (digits.length === 0) {
        throw new NumberFormatException(`For input string: "${original}"`);
    }
    if (i >= text.length || (text[i] !== 'p' && text[i] !== 'P')) {
        throw new NumberFormatException(`For input string: "${original}"`);
    }
    i += 1;
    let exponentSign = 1;
    if (i < text.length && (text[i] === '+' || text[i] === '-')) {
        exponentSign = text[i] === '-' ? -1 : 1;
        i += 1;
    }
    let exponentDigits = '';
    for (; i < text.length; i++) {
        const c = text[i];
        if (c < '0' || c > '9') {
            break;
        }
        exponentDigits += c;
    }
    if (exponentDigits.length === 0) {
        throw new NumberFormatException(`For input string: "${original}"`);
    }
    i = skipFloatSuffix(text, i);
    if (i !== text.length) {
        throw new NumberFormatException(`For input string: "${original}"`);
    }
    return hexValue(digits, fractionDigits, exponentSign * Number(exponentDigits));
}

/**
 * The value a hexadecimal significand has when scaled by a power of two,
 * rounded to the nearest double the way Double.parseDouble does.
 * @param {string} digits the significand as hexadecimal digits
 * @param {number} fractionDigits the number of digits after the point
 * @param {number} exponent the binary exponent
 * @returns {number} the value
 */
function hexValue(digits, fractionDigits, exponent) {
    const significand = BigInt(`0x${digits}`);
    if (significand === 0n) {
        return 0;
    }
    const scale = exponent - 4 * fractionDigits;
    const bits = significand.toString(2).length;
    if (scale + bits - 1 >= 1024) {
        return Infinity;
    }
    if (scale + bits <= -1075) {
        return 0;
    }
    if (scale >= 0) {
        return Number((significand << BigInt(scale)).toString());
    }
    // Scaling by 2^-k is scaling by 5^k and then by 10^-k, which leaves an
    // exact decimal that the string parser rounds correctly.
    return Number(`${(significand * 5n ** BigInt(-scale)).toString()}e${scale}`);
}

/**
 * Skips an f, F, d or D suffix of a floating point literal.
 * @param {string} text the literal text
 * @param {number} i the current index
 * @returns {number} the index after the suffix
 */
function skipFloatSuffix(text, i) {
    if (i < text.length && (text[i] === 'f' || text[i] === 'F' || text[i] === 'd' || text[i] === 'D')) {
        return i + 1;
    }
    return i;
}

/**
 * Parses a decimal floating point literal, whose digits Double.parseDouble
 * only takes in ASCII.
 * @param {string} text the text after the sign
 * @param {string} original the original input, for the exception message
 * @returns {number} the parsed value
 * @throws {NumberFormatException} when the literal is not valid
 */
function parseDecimalFloat(text, original) {
    let intPart = '';
    let fracPart = '';
    let i = 0;
    let sawDot = false;
    for (; i < text.length; i++) {
        const c = text[i];
        if (c === '.') {
            if (sawDot) {
                throw new NumberFormatException('multiple points');
            }
            sawDot = true;
            continue;
        }
        if (c < '0' || c > '9') {
            break;
        }
        if (sawDot) {
            fracPart += c;
        } else {
            intPart += c;
        }
    }
    if (intPart.length + fracPart.length === 0) {
        throw new NumberFormatException(`For input string: "${original}"`);
    }
    let exponent = '';
    if (i < text.length && (text[i] === 'e' || text[i] === 'E')) {
        let j = i + 1;
        let exponentSign = '';
        if (j < text.length && (text[j] === '+' || text[j] === '-')) {
            exponentSign = text[j];
            j += 1;
        }
        let exponentDigits = '';
        for (; j < text.length; j++) {
            const c = text[j];
            if (c < '0' || c > '9') {
                break;
            }
            exponentDigits += c;
        }
        if (exponentDigits.length === 0) {
            throw new NumberFormatException(`For input string: "${original}"`);
        }
        exponent = `e${exponentSign}${exponentDigits}`;
        i = j;
    }
    i = skipFloatSuffix(text, i);
    if (i !== text.length) {
        throw new NumberFormatException(`For input string: "${original}"`);
    }
    return Number(`${intPart}.${fracPart}${exponent}`);
}

/**
 * Formats a double the way Double.toString does: of the decimals that read
 * back as the value, the one closest to it among those of the least length,
 * or, when a decimal of one digit reads back, among those of one or two
 * digits, in plain notation for 1e-3 <= |d| < 1e7 and in computerized
 * scientific notation otherwise.
 * @param {number} d the value
 * @returns {string} the formatted value
 */
export function doubleToString(d) {
    return floatishToString(d, shortestDoubleDigits);
}

/**
 * Formats a float the way Float.toString does.
 * @param {number} f the value
 * @returns {string} the formatted value
 */
export function floatToString(f) {
    return floatishToString(f, shortestFloatDigits);
}

/**
 * Reformats a decimal as Double.toString and Float.toString do.
 * @param {number} d the value
 * @param {function(number): {digits: string, pointPos: number}} digitsOf
 *        the function giving the digits of the value
 * @returns {string} the formatted value
 */
function floatishToString(d, digitsOf) {
    if (Number.isNaN(d)) {
        return 'NaN';
    }
    if (d === Infinity) {
        return 'Infinity';
    }
    if (d === -Infinity) {
        return '-Infinity';
    }
    if (d === 0) {
        return Object.is(d, -0) ? '-0.0' : '0.0';
    }
    const abs = Math.abs(d);
    const { digits, pointPos } = digitsOf(abs);
    let body;
    if (abs >= 1e-3 && abs < 1e7) {
        let intPart;
        let fracPart;
        if (pointPos <= 0) {
            intPart = '0';
            fracPart = '0'.repeat(-pointPos) + digits;
        } else if (pointPos >= digits.length) {
            intPart = digits + '0'.repeat(pointPos - digits.length);
            fracPart = '0';
        } else {
            intPart = digits.slice(0, pointPos);
            fracPart = digits.slice(pointPos);
        }
        body = `${intPart}.${fracPart}`;
    } else {
        const frac = digits.length > 1 ? digits.slice(1) : '0';
        body = `${digits[0]}.${frac}E${pointPos - 1}`;
    }
    return d < 0 ? `-${body}` : body;
}

/**
 * The digits of a double, and the position of the decimal point among them.
 * @param {number} value the positive value
 * @returns {{digits: string, pointPos: number}} the digits and point position
 */
export function shortestDoubleDigits(value) {
    return shortestDigits(value, 17, identity);
}

/**
 * The digits of a float, and the position of the decimal point among them.
 * @param {number} value the positive value
 * @returns {{digits: string, pointPos: number}} the digits and point position
 */
export function shortestFloatDigits(value) {
    return shortestDigits(value, 9, Math.fround);
}

/** The value itself. */
function identity(value) {
    return value;
}

/**
 * The decimal that reads back as the value and is closest to it, among those
 * of the least length that do, or of one or two digits when one digit
 * suffices, as the documentation of Double.toString requires. Ties go to the
 * even significand.
 * @param {number} value the positive value
 * @param {number} maxDigits the most digits the type ever needs
 * @param {function(number): number} narrow rounds a decimal to the type
 * @returns {{digits: string, pointPos: number}} the digits and point position
 */
function shortestDigits(value, maxDigits, narrow) {
    const parts = doubleParts(value);
    let candidates = null;
    for (let length = 1; length <= maxDigits; length++) {
        candidates = decimalsThatRead(value, length, narrow, parts);
        if (candidates !== null) {
            if (length === 1) {
                const twoDigit = decimalsThatRead(value, 2, narrow, parts);
                if (twoDigit !== null) {
                    candidates = candidates.concat(twoDigit);
                }
            }
            break;
        }
    }
    if (candidates === null) {
        // The maximum length always suffices; this only guards against it.
        return splitExponential(value.toExponential());
    }
    let best = candidates[0];
    for (const candidate of candidates) {
        if (closer(candidate, best)) {
            best = candidate;
        }
    }
    return { digits: String(best.significand), pointPos: best.pointPos };
}

/**
 * Whether one decimal that reads back as the value is closer to it than
 * another, with ties going to the even significand.
 * @param {Object} candidate the candidate
 * @param {Object} best the closest so far
 * @returns {boolean} whether the candidate is closer
 */
function closer(candidate, best) {
    const left = candidate.numerator * best.denominator;
    const right = best.numerator * candidate.denominator;
    if (left !== right) {
        return left < right;
    }
    return candidate.significand % 2n === 0n && best.significand % 2n !== 0n;
}

/**
 * The decimals of the given number of digits that read back as the value, or
 * null when none does. Only the nearest one and its two neighbours can read
 * back, so those are the only ones to try. A significand that is a multiple
 * of ten is the decimal of fewer digits, which the shorter length finds, so
 * it is not a decimal of this length.
 * @param {number} value the positive value
 * @param {number} length the number of digits
 * @param {function(number): number} narrow rounds a decimal to the type
 * @param {Object} parts the significand and exponent of the value
 * @returns {?Array<Object>} the decimals that read back, or null
 */
function decimalsThatRead(value, length, narrow, parts) {
    const { significand, decade } = roundedDecimal(value, length);
    const low = 10n ** BigInt(length - 1);
    const scale = decade - length + 1;
    const neighbours = significand > low
        ? [[significand - 1n, scale], [significand, scale], [significand + 1n, scale]]
        : [[10n ** BigInt(length) - 1n, scale - 1], [significand, scale], [significand + 1n, scale]];
    const found = [];
    for (const [s, g] of neighbours) {
        if (s < 1n || s % 10n === 0n) {
            continue;
        }
        const decimal = Number(`${s}e${g}`);
        if (narrow(decimal) === value) {
            found.push({
                significand: s,
                pointPos: g + s.toString().length,
                ...exactDistance(s, g, parts),
            });
        }
    }
    return found.length === 0 ? null : found;
}

/**
 * The distance between a decimal and a value, exactly: both are scaled by the
 * power of ten and of two that makes the decimal a whole number, which works
 * even when every decimal near a subnormal is the same double. The two
 * powers of ten are kept apart, so that the distances of decimals of
 * different lengths stay comparable.
 * @param {bigint} significand the digits of the decimal
 * @param {number} scale the power of ten the significand is scaled by
 * @param {Object} parts the significand and exponent of the value
 * @returns {{numerator: bigint, denominator: bigint}} the distance as a ratio
 */
function exactDistance(significand, scale, parts) {
    const tenPow = Math.max(0, -scale);
    const twoPow = Math.max(0, -parts.exponent);
    const lhs = significand * 10n ** BigInt(Math.max(0, scale)) * 2n ** BigInt(twoPow);
    const rhs = parts.significand * 2n ** BigInt(Math.max(0, parts.exponent)) * 10n ** BigInt(tenPow);
    return {
        numerator: lhs > rhs ? lhs - rhs : rhs - lhs,
        denominator: 10n ** BigInt(tenPow),
    };
}

/**
 * The significand and exponent a positive finite double is made of, so that
 * its exact value can be compared with a decimal.
 * @param {number} value the positive finite value
 * @returns {{significand: bigint, exponent: number}} the significand and exponent
 */
function doubleParts(value) {
    partsView.setFloat64(0, value);
    const bits = partsView.getBigUint64(0);
    const biased = Number((bits >> 52n) & 0x7ffn);
    const fraction = bits & 0xfffffffffffffn;
    if (biased === 0) {
        return { significand: fraction, exponent: -1074 };
    }
    return { significand: fraction + 0x10000000000000n, exponent: biased - 1075 };
}

/** The buffer the bits of a double are read through. */
const partsBuffer = new ArrayBuffer(8);
const partsView = new DataView(partsBuffer);

/**
 * The decimal of the given number of digits closest to the value, as the
 * rounded exponential notation of the value gives it.
 * @param {number} value the positive value
 * @param {number} length the number of digits
 * @returns {{significand: bigint, decade: number}} the digits and the decade
 */
function roundedDecimal(value, length) {
    const exponential = value.toExponential(length - 1);
    const e = exponential.indexOf('e');
    return {
        significand: BigInt(exponential.slice(0, e).replace('.', '')),
        decade: Number(exponential.slice(e + 1)),
    };
}

/**
 * Splits an exponential notation string into digits and point position.
 * @param {string} exponential a string such as "1.25e+3"
 * @returns {{digits: string, pointPos: number}} the digits and point position
 */
function splitExponential(exponential) {
    const [coefficient, exponentPart] = exponential.split('e');
    const exponent = Number(exponentPart);
    const [intPart, fracPart = ''] = coefficient.split('.');
    return { digits: intPart + fracPart, pointPos: exponent + 1 };
}
