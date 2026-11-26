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
 * TypeHandler handles the pluggable conversion of option values: the mapping
 * of classes to converters, the default conversion when an option has none,
 * and the factory methods for the values of each type. The port of
 * org.apache.commons.cli.TypeHandler.
 */

import * as Converter from './converter.js';
import { ParseException } from './parse-exception.js';
import { requireNonNull, IllegalArgumentException, UnsupportedOperationException, JavaError, NamedError,
    NumberFormatException } from '../java/errors.js';
import {
    CLASS_BYTE, CLASS_CHARACTER, CLASS_CLASS, CLASS_DATE, CLASS_DOUBLE, CLASS_FILE, CLASS_FLOAT, CLASS_INTEGER,
    CLASS_LONG, CLASS_NUMBER, CLASS_OBJECT, CLASS_SHORT, CLASS_URL, CLASS_FILE_INPUT_STREAM,
    JByte, JCharacter, JDouble, JFloat, JInteger, JLong, JShort, INT_MAX, INT_MIN, parseIntValue as parseIntText,
    parseLongValue as parseLongText, parseByteValue as parseByteText, parseShortValue as parseShortText,
    parseDouble as parseDoubleText, parseFloatValue as parseFloatText,
} from '../java/numbers.js';
import { CLASS_BIGINTEGER, CLASS_BIGDECIMAL, parseBigInteger, parseBigDecimal } from '../java/bignum.js';
import { CLASS_CHAR_SEQUENCE, CLASS_PATH_INTERFACE } from '../java/classes.js';
import { File } from '../java/file.js';
import { charAt } from '../java/strings.js';
import { JDate } from '../java/date.js';
import { URL } from '../java/url.js';
import { digit } from '../java/character.js';

/** Value of hex conversion of strings. */
const HEX_RADIX = 16;

/**
 * Creates a default converter map.
 * @returns {Map} a default converter map
 */
export function createDefaultMap() {
    const map = new Map();
    map.set(CLASS_OBJECT, Converter.OBJECT);
    map.set(CLASS_CLASS, Converter.CLASS);
    map.set(CLASS_DATE, Converter.DATE);
    map.set(CLASS_FILE, Converter.FILE);
    map.set(CLASS_PATH_INTERFACE, Converter.PATH);
    map.set(CLASS_NUMBER, Converter.NUMBER);
    map.set(CLASS_URL, Converter.URL);
    map.set(CLASS_FILE_INPUT_STREAM, openFileStream);
    map.set(CLASS_LONG, parseLong);
    map.set(CLASS_INTEGER, parseInteger);
    map.set(CLASS_SHORT, parseShort);
    map.set(CLASS_BYTE, parseByte);
    map.set(CLASS_CHARACTER, parseCharacter);
    map.set(CLASS_DOUBLE, parseDoubleValue);
    map.set(CLASS_FLOAT, parseFloatValue);
    map.set(CLASS_BIGINTEGER, bigInteger);
    map.set(CLASS_BIGDECIMAL, bigDecimal);
    return map;
}

/**
 * Map of Class to Converter. For each entry, that Class' type must match the
 * Converter's first type.
 */
export class TypeHandler {
    /**
     * Constructs an instance from the given converter map, or a default
     * initialized one when no map is given.
     * @param {Map} [converterMap] the converter map, not null
     */
    constructor(converterMap) {
        /**
         * The converters of the classes, by class.
         */
        this.converterMap = converterMap === undefined
            ? createDefaultMap()
            : requireNonNull(converterMap, 'converterMap');
    }

    /**
     * Gets the registered converter for the Class, or the default Converter if
     * absent.
     * @param {Object} clazz The Class to get the Converter for
     * @returns {Function} the registered converter if any, the default otherwise
     */
    getConverter(clazz) {
        const converter = this.converterMap.get(clazz);
        return converter === undefined ? Converter.DEFAULT : converter;
    }
}

/** The default TypeHandler. */
const DEFAULT = new TypeHandler();

/**
 * Gets the default TypeHandler.
 * @returns {TypeHandler} the default TypeHandler
 */
export function getDefault() {
    return DEFAULT;
}

/**
 * Returns the class whose name is className.
 * @param {string} className the class name
 * @returns {Object} The class if it is found
 * @throws {ParseException} if the class could not be found
 */
export function createClass(className) {
    return createValue(className, CLASS_CLASS);
}

/**
 * Returns the date represented by string.
 * @param {string} string the date string
 * @returns {JDate} The date if string is a valid date string, otherwise return null
 */
export function createDate(string) {
    return createValueUnchecked(string, CLASS_DATE);
}

/**
 * Returns the File represented by string.
 * @param {string} string the File location
 * @returns {File} The file represented by string
 */
export function createFile(string) {
    return createValueUnchecked(string, CLASS_FILE);
}

/**
 * Creates the File[] represented by string.
 * @param {string} string the paths to the files
 * @returns {never} nothing
 * @throws {UnsupportedOperationException} always
 * @deprecated Without replacement.
 */
export function createFiles(string) {
    // to implement/port:
    // return FileW.findFiles(string);
    throw new UnsupportedOperationException('Not yet implemented');
}

/**
 * Creates a number from a String. If a '.' is present, it creates a Double,
 * otherwise a Long.
 * @param {string} string the value
 * @returns {Object} the number represented by string
 * @throws {ParseException} if string is not a number
 * @deprecated Use createValue(String, Class).
 */
export function createNumber(string) {
    return createValue(string, CLASS_NUMBER);
}

/**
 * Creates an Object from the class name and empty constructor.
 * @param {string} className the argument value
 * @returns {Object} the initialized object
 * @throws {ParseException} if the class could not be found or the object could not be created
 * @deprecated Use createValue(String, Class).
 */
export function createObject(className) {
    return createValue(className, CLASS_OBJECT);
}

/**
 * Creates the URL represented by string.
 * @param {string} string the URL string
 * @returns {URL} The URL in string is well-formed
 * @throws {ParseException} if the URL in string is not well-formed
 */
export function createURL(string) {
    return createValue(string, CLASS_URL);
}

/**
 * Creates the Object of type clazz with the value of string.
 * @param {string} string the command line value
 * @param {Object} clazz the class representing the type of argument
 * @returns {Object} The instance of clazz initialized with the value of string
 * @throws {ParseException} if the value creation for the given class threw an exception
 */
export function createValue(string, clazz) {
    try {
        return getDefault().getConverter(clazz)(string);
    } catch (e) {
        // Only a Java exception is caught here; the port's own bugs surface
        throw ParseException.wrap(requireJavaError(e));
    }
}

/**
 * Creates the Object of type obj with the value of string, the deprecated
 * overload that takes the Class as an Object.
 * @param {string} string the command line value
 * @param {Object} obj the type of argument
 * @returns {Object} The instance of obj initialized with the value of string
 * @throws {ParseException} if the value creation for the given object type failed
 * @deprecated Use createValue(String, Class).
 */
export function createValueAsObject(string, obj) {
    return createValue(string, obj);
}

/**
 * Delegates to createValue(String, Class) throwing IllegalArgumentException
 * instead of ParseException.
 * @param {string} string the command line value
 * @param {Object} clazz the class representing the type of argument
 * @returns {Object} The instance of clazz initialized with the value of string
 * @throws {IllegalArgumentException} if the value creation for the given class threw an exception
 */
function createValueUnchecked(string, clazz) {
    try {
        return createValue(string, clazz);
    } catch (e) {
        if (e instanceof ParseException) {
            throw new IllegalArgumentException(e);
        }
        throw e;
    }
}

/**
 * Returns the opened FileInputStream represented by string.
 * @param {string} string the file location
 * @returns {never} nothing
 * @throws {ParseException} if the file is not exist or not readable
 * @deprecated Use createValue(String, Class).
 */
export function openFile(string) {
    return createValue(string, CLASS_FILE_INPUT_STREAM);
}

/**
 * The converter for FileInputStream the default map holds: opening a file
 * depends on the file system, which the port has none of.
 * @param {string} string the file name
 * @returns {never} nothing
 */
function openFileStream(string) {
    throw new NamedError('java.io.FileNotFoundException', string === null || string === undefined ? null : string);
}

/**
 * Rethrows the exception when it is not one of the Java exceptions a catch of
 * Exception sees.
 */
function requireJavaError(e) {
    if (!(e instanceof JavaError)) {
        throw e;
    }
    return e;
}

/**
 * Long.parseLong.
 */
function parseLong(string) {
    return new JLong(parseLongText(string));
}

/**
 * Integer.parseInt.
 */
function parseInteger(string) {
    return new JInteger(parseIntText(string));
}

/**
 * Short.parseShort.
 */
function parseShort(string) {
    return new JShort(parseShortText(string));
}

/**
 * Byte.parseByte.
 */
function parseByte(string) {
    return new JByte(parseByteText(string));
}

/**
 * The Character converter of the default map: a "\\u" escape of a hex value, or
 * the first character.
 */
function parseCharacter(string) {
    return new JCharacter(string.startsWith('\\u')
        ? toChars(parseIntWithRadix(string.substring(2), HEX_RADIX))
        : charAt(string, 0));
}

/**
 * Character.toChars: the character of a valid code point.
 * @param {number} codePoint the code point
 * @returns {string} the character
 * @throws {IllegalArgumentException} when the code point is not valid
 */
function toChars(codePoint) {
    if (codePoint >= 0 && codePoint <= 0x10ffff) {
        return String.fromCodePoint(codePoint);
    }
    throw new IllegalArgumentException(`Not a valid Unicode code point: 0x${hexDigits(codePoint, 4)}`);
}

/**
 * The text String.format("%04X", value) gives: at least four upper-case hex
 * digits.
 * @param {number} value the value
 * @param {number} width the minimum number of digits
 * @returns {string} the hex text
 */
function hexDigits(value, width) {
    let digits = (value >>> 0).toString(16).toUpperCase();
    if (digits.length < width) {
        digits = '0'.repeat(width - digits.length) + digits;
    }
    return digits;
}

/**
 * Integer.parseInt with a radix, for the hex escapes of the Character
 * converter, with the message that gives.
 */
function parseIntWithRadix(s, radix) {
    let sign = 1;
    let i = 0;
    if (s !== null && s !== undefined && s.length > 0 && (s[0] === '+' || s[0] === '-')) {
        if (s[0] === '-') {
            sign = -1;
        }
        i = 1;
    }
    let value = 0;
    if (i < s.length) {
        for (; i < s.length; i++) {
            const d = digit(s[i], radix);
            if (d < 0) {
                throw new NumberFormatException(`For input string: "${s}" under radix ${radix}`);
            }
            value = value * radix + d;
            if (sign > 0 ? value > INT_MAX : value > -INT_MIN) {
                throw new NumberFormatException(`For input string: "${s}" under radix ${radix}`);
            }
        }
    } else {
        throw new NumberFormatException(`For input string: "${s}" under radix ${radix}`);
    }
    return sign * value;
}

/**
 * Double.parseDouble.
 */
function parseDoubleValue(string) {
    return new JDouble(parseDoubleText(string));
}

/**
 * Float.parseFloat.
 */
function parseFloatValue(string) {
    return new JFloat(parseFloatText(string));
}

/**
 * new BigInteger(string).
 */
function bigInteger(string) {
    return parseBigInteger(string);
}

/**
 * new BigDecimal(string).
 */
function bigDecimal(string) {
    return parseBigDecimal(string);
}
