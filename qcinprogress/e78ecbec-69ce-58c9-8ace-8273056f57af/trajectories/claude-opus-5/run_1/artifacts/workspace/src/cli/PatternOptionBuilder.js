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
 * Allows Options to be created from a single String, where each character of the pattern names an option and the
 * character that follows it, when it is a value code, names its type.
 *
 * @module
 */

import { DEFAULT } from './Converter.js';
import {
    CLASS,
    DATE,
    FILE,
    FILE_ARRAY,
    FILE_INPUT_STREAM,
    NUMBER,
    OBJECT,
    STRING,
    URL,
} from '../java/classes.js';
import { TypeHandler, createDefaultMap } from './TypeHandler.js';
import { Option } from './Option.js';
import { Options } from './Options.js';
import { SP } from './Char.js';
import { UnsupportedOperationException } from '../java/errors.js';

/** String class, requires a file name. */
export const STRING_VALUE = STRING;

/** Object class, requires a class name. */
export const OBJECT_VALUE = OBJECT;

/** Number class. */
export const NUMBER_VALUE = NUMBER;

/** Date class. */
export const DATE_VALUE = DATE;

/** Class class. */
export const CLASS_VALUE = CLASS;

/** FileInputStream class, requires an existing file. */
export const EXISTING_FILE_VALUE = FILE_INPUT_STREAM;

/** File class. */
export const FILE_VALUE = FILE;

/** File array class. */
export const FILES_VALUE = FILE_ARRAY;

/** URL class. */
export const URL_VALUE = URL;

/**
 * The converter of the types that are not implemented.
 *
 * @param {string} string the value to convert.
 * @return {never} never returns.
 */
function unsupported(string) {
    void string;
    throw new UnsupportedOperationException('Not yet implemented');
}

/**
 * Gets the class the value code stands for.
 *
 * @param {string} ch the value code.
 * @return {?import('../java/classes.js').JavaClass} the class, or null when the character is no value code.
 */
export function getValueType(ch) {
    switch (ch) {
    case '@':
        return OBJECT_VALUE;
    case ':':
        return STRING_VALUE;
    case '%':
        return NUMBER_VALUE;
    case '+':
        return CLASS_VALUE;
    case '#':
        return DATE_VALUE;
    case '<':
        return EXISTING_FILE_VALUE;
    case '>':
        return FILE_VALUE;
    case '*':
        return FILES_VALUE;
    case '/':
        return URL_VALUE;
    default:
        return null;
    }
}

/**
 * Gets the class the value code stands for.
 *
 * @param {string} ch the value code.
 * @return {?import('../java/classes.js').JavaClass} the class, or null when the character is no value code.
 * @deprecated since 1.7.0, use {@link getValueType}.
 */
export function getValueClass(ch) {
    return getValueType(ch);
}

/**
 * Tests whether the specified character is a value code.
 *
 * @param {string} ch the character to test.
 * @return {boolean} whether the character is a value code.
 */
export function isValueCode(ch) {
    return ch === '@' || ch === ':' || ch === '%' || ch === '+' || ch === '#' || ch === '<' || ch === '>'
        || ch === '*' || ch === '/' || ch === '!';
}

/**
 * Parses the pattern string and builds the Options it describes.
 *
 * @param {string} pattern the pattern string.
 * @return {Options} the {@link Options} instance.
 */
export function parsePattern(pattern) {
    let opt = SP;
    let required = false;
    let type = null;
    let converter = DEFAULT;
    const options = new Options();
    for (let i = 0; i < pattern.length; i++) {
        const ch = pattern.charAt(i);
        if (!isValueCode(ch)) {
            if (opt !== SP) {
                options.addOption(Option.builder(opt)
                    .hasArg(type !== null)
                    .required(required)
                    .type(type)
                    .converter(converter)
                    .get());
                required = false;
                type = null;
                converter = DEFAULT;
            }
            opt = ch;
        } else if (ch === '!') {
            required = true;
        } else {
            type = getValueType(ch);
            const map = createDefaultMap();
            map.set(FILES_VALUE, unsupported);
            converter = new TypeHandler(map).getConverter(getValueType(ch));
        }
    }
    if (opt !== SP) {
        options.addOption(Option.builder(opt).hasArg(type !== null).required(required).type(type).get());
    }
    return options;
}
