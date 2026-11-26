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
 * Allows Options to be created from a single String. The pattern contains
 * various single character flags and via an optional punctuation character,
 * their expected type. The port of org.apache.commons.cli.PatternOptionBuilder.
 */

import { Option } from './option.js';
import { Options } from './options.js';
import { SP } from './char.js';
import { createDefaultMap, TypeHandler } from './type-handler.js';
import { UNSUPPORTED, DEFAULT } from './converter.js';
import { CLASS_OBJECT, CLASS_STRING, CLASS_NUMBER, CLASS_CLASS, CLASS_DATE, CLASS_FILE_INPUT_STREAM,
    CLASS_FILE, CLASS_URL } from '../java/numbers.js';
import { CLASS_FILE_ARRAY } from '../java/classes.js';

/** String class */
export const STRING_VALUE = CLASS_STRING;

/** Object class */
export const OBJECT_VALUE = CLASS_OBJECT;

/** Number class */
export const NUMBER_VALUE = CLASS_NUMBER;

/** Date class */
export const DATE_VALUE = CLASS_DATE;

/** Class class */
export const CLASS_VALUE = CLASS_CLASS;

/** FileInputStream class */
export const EXISTING_FILE_VALUE = CLASS_FILE_INPUT_STREAM;

/** File class */
export const FILE_VALUE = CLASS_FILE;

/** File array class */
export const FILES_VALUE = CLASS_FILE_ARRAY;

/** URL class */
export const URL_VALUE = CLASS_URL;

/**
 * Retrieve the class that ch represents.
 * @param {string} ch the specified character
 * @returns {?Object} The class that ch represents
 * @deprecated Use getValueType(char).
 */
export function getValueClass(ch) {
    return getValueType(ch);
}

/**
 * Retrieve the class that ch represents.
 * @param {string} ch the specified character
 * @returns {?Object} The class that ch represents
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
        break;
    }
    return null;
}

/**
 * Returns whether ch is a value code, i.e. whether it represents a class in a
 * pattern.
 * @param {string} ch the specified character
 * @returns {boolean} true if ch is a value code, otherwise false
 */
export function isValueCode(ch) {
    return ch === '@' || ch === ':' || ch === '%' || ch === '+' || ch === '#' || ch === '<' || ch === '>'
        || ch === '*' || ch === '/' || ch === '!';
}

/**
 * Returns the Options instance represented by pattern.
 * @param {string} pattern the pattern string
 * @returns {Options} The Options instance
 */
export function parsePattern(pattern) {
    let opt = SP;
    let required = false;
    let type = null;
    let converter = DEFAULT;

    const options = new Options();

    for (let i = 0; i < pattern.length; i++) {
        const ch = pattern.charAt(i);

        // a value code comes after an option and specifies details about it
        if (!isValueCode(ch)) {
            if (opt !== SP) {
                // we have a previous one to deal with
                const option = Option.builder(String(opt))
                    .hasArg(type !== null)
                    .required(required)
                    .type(type)
                    .converter(converter)
                    .get();
                options.addOption(option);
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
            // Backward compatibility (probably).
            map.set(FILES_VALUE, UNSUPPORTED);
            converter = new TypeHandler(map).getConverter(getValueType(ch));
        }
    }

    if (opt !== SP) {
        const option = Option.builder(String(opt)).hasArg(type !== null).required(required).type(type).get();

        // we have a final one to deal with
        options.addOption(option);
    }

    return options;
}
