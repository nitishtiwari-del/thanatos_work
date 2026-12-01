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
 * TypeHandler will handle the pluggable conversion and verification of Option types. It handles the mapping of
 * classes to converters, and provides the default conversion methods when converters are not explicitly set.
 *
 * @module
 */

import * as Converter from './Converter.js';
import {
    BIG_DECIMAL,
    BIG_INTEGER,
    BYTE,
    CHARACTER,
    CLASS,
    DATE,
    DOUBLE,
    FILE,
    FILE_INPUT_STREAM,
    FLOAT,
    INTEGER,
    LONG,
    NUMBER,
    OBJECT,
    PATH,
    SHORT,
    URL,
} from '../java/classes.js';
import {
    IllegalArgumentException,
    NullPointerException,
    UnsupportedOperationException,
    requireNonNull,
} from '../java/errors.js';
import {
    JavaByte,
    JavaCharacter,
    JavaDouble,
    JavaFloat,
    JavaInteger,
    JavaLong,
    JavaShort,
} from '../java/values.js';
import { JavaBigDecimal, JavaBigInteger } from '../java/bignum.js';
import { ParseException } from './ParseException.js';
import { charAt } from '../java/lang.js';
import { openFileInputStream } from '../java/io.js';
import { parseByte, parseDouble, parseFloat, parseInt, parseLong, parseShort } from '../java/numbers.js';

/** Value of hex conversion of strings. */
const HEX_RADIX = 16;

/**
 * Converts a code point to the first of the characters that make it up, as {@code Character.toChars} does.
 *
 * @param {number} codePoint the code point.
 * @return {string} the first UTF-16 code unit of the code point.
 */
function firstChar(codePoint) {
    if (codePoint < 0 || codePoint > 0x10ffff) {
        throw new IllegalArgumentException(
            `Not a valid Unicode code point: 0x${codePoint.toString(16).toUpperCase()}`);
    }
    return String.fromCodePoint(codePoint).charAt(0);
}

/**
 * Creates a default converter map.
 *
 * @return {Map<import('../java/classes.js').JavaClass, function(string): *>} a default converter map.
 */
export function createDefaultMap() {
    return new Map([
        [OBJECT, Converter.OBJECT],
        [CLASS, Converter.CLASS],
        [DATE, Converter.DATE],
        [FILE, Converter.FILE],
        [PATH, Converter.PATH],
        [NUMBER, Converter.NUMBER],
        [URL, Converter.URL],
        [FILE_INPUT_STREAM, string => openFileInputStream(string)],
        [LONG, string => new JavaLong(parseLong(string))],
        [INTEGER, string => new JavaInteger(parseInt(string))],
        [SHORT, string => new JavaShort(parseShort(string))],
        [BYTE, string => new JavaByte(parseByte(string))],
        [CHARACTER, string => {
            if (string === null) {
                throw new NullPointerException(null);
            }
            return new JavaCharacter(string.startsWith('\\u')
                ? firstChar(parseInt(string.substring(2), HEX_RADIX))
                : charAt(string, 0));
        }],
        [DOUBLE, string => new JavaDouble(parseDouble(string))],
        [FLOAT, string => new JavaFloat(parseFloat(string))],
        [BIG_INTEGER, string => JavaBigInteger.parse(string)],
        [BIG_DECIMAL, string => JavaBigDecimal.parse(string)],
    ]);
}

/**
 * Handles the pluggable conversion of option values.
 */
export class TypeHandler {
    /**
     * Constructs an instance with a converter map, the default one when none is given.
     *
     * @param {Map<import('../java/classes.js').JavaClass, function(string): *>} [converterMap] the converter map, not
     *        null.
     */
    constructor(converterMap = createDefaultMap()) {
        this.converterMap = requireNonNull(converterMap, 'converterMap');
    }

    /**
     * Gets the registered converter for the Class, or the default converter if absent.
     *
     * @param {?import('../java/classes.js').JavaClass} clazz The Class to get the Converter for.
     * @return {function(string): *} the registered converter if any, the default one otherwise.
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
 *
 * @return {TypeHandler} the default TypeHandler.
 */
export function getDefault() {
    return DEFAULT;
}

/**
 * Creates the Object of type {@code clazz} with the value of {@code string}.
 *
 * @param {?string} string the command line value.
 * @param {?import('../java/classes.js').JavaClass} clazz the class representing the type of argument.
 * @return {*} The instance of {@code clazz} initialized with the value of {@code string}.
 * @throws {ParseException} if the value creation for the given class threw an exception.
 */
export function createValue(string, clazz) {
    try {
        return getDefault().getConverter(clazz)(string);
    } catch (error) {
        throw ParseException.wrap(error);
    }
}

/**
 * Delegates to {@link createValue} throwing IllegalArgumentException instead of ParseException.
 *
 * @param {?string} string the command line value.
 * @param {import('../java/classes.js').JavaClass} clazz the class representing the type of argument.
 * @return {*} The instance of {@code clazz} initialized with the value of {@code string}.
 */
function createValueUnchecked(string, clazz) {
    try {
        return createValue(string, clazz);
    } catch (error) {
        if (error instanceof ParseException) {
            throw new IllegalArgumentException(error);
        }
        throw error;
    }
}

/**
 * Returns the class whose name is {@code className}.
 *
 * @param {?string} className the class name.
 * @return {*} The class if it is found.
 */
export function createClass(className) {
    return createValue(className, CLASS);
}

/**
 * Returns the date represented by {@code string}.
 *
 * @param {?string} string the date string.
 * @return {*} The date if {@code string} is a valid date string.
 */
export function createDate(string) {
    return createValueUnchecked(string, DATE);
}

/**
 * Returns the File represented by {@code string}.
 *
 * @param {?string} string the File location.
 * @return {*} The file represented by {@code string}.
 */
export function createFile(string) {
    return createValueUnchecked(string, FILE);
}

/**
 * Creates the File[] represented by {@code string}.
 *
 * @param {?string} string the paths to the files.
 * @return {never} never returns.
 * @throws {UnsupportedOperationException} always.
 */
export function createFiles(string) {
    void string;
    throw new UnsupportedOperationException('Not yet implemented');
}

/**
 * Creates a number from a String. If a '.' is present, it creates a Double, otherwise a Long.
 *
 * @param {?string} string the value.
 * @return {*} the number represented by {@code string}.
 * @throws {ParseException} if {@code string} is not a number.
 */
export function createNumber(string) {
    return createValue(string, NUMBER);
}

/**
 * Creates an Object from the class name and empty constructor.
 *
 * @param {?string} className the argument value.
 * @return {*} the initialized object.
 * @throws {ParseException} if the class could not be found or the object could not be created.
 */
export function createObject(className) {
    return createValue(className, OBJECT);
}

/**
 * Creates the URL represented by {@code string}.
 *
 * @param {?string} string the URL string.
 * @return {*} The URL in {@code string} is well-formed.
 * @throws {ParseException} if the URL in {@code string} is not well-formed.
 */
export function createURL(string) {
    return createValue(string, URL);
}

/**
 * Returns the opened FileInputStream represented by {@code string}.
 *
 * @param {?string} string the file location.
 * @return {*} The file input stream represented by {@code string}.
 * @throws {ParseException} if the file does not exist or is not readable.
 */
export function openFile(string) {
    return createValue(string, FILE_INPUT_STREAM);
}
