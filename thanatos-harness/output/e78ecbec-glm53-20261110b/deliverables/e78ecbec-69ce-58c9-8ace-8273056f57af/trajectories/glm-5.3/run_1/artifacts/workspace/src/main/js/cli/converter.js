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
 * The converters of the option values, the port of the Converter constants of
 * org.apache.commons.cli.Converter: functions from a String to a value, with
 * the exceptions the conversions of the Java runtime report.
 */

import { forName } from '../java/classes.js';
import { File, getPath } from '../java/file.js';
import { JDate, parseDate } from '../java/date.js';
import { JDouble, JLong } from '../java/numbers.js';
import { parseDouble, parseLongValue } from '../java/numbers.js';
import { URL as JURL } from '../java/url.js';
import { JStringBuilder } from '../java/strings.js';
import { NamedError, NullPointerException, UnsupportedOperationException } from '../java/errors.js';

/**
 * The default converter. Does nothing.
 * @param {?string} string the String to convert
 * @returns {?string} the same value
 */
export function DEFAULT(string) {
    return string;
}

/**
 * Class name converter. Calls Class.forName.
 * @param {string} string the class name
 * @returns {Object} the class
 */
export function CLASS(string) {
    return forName(string);
}

/**
 * File name converter. Calls new File(string).
 * @param {?string} string the file name
 * @returns {File} the file
 */
export function FILE(string) {
    return new File(string);
}

/**
 * Path converter. Calls Paths.get(string).
 * @param {?string} string the path
 * @returns {UnixPath} the path
 */
export function PATH(string) {
    return getPath(string);
}

/**
 * Number converter. Converts to a Double if a decimal point ('.') is in the
 * string or a Long otherwise.
 * @param {?string} string the value
 * @returns {JNumber} the number
 */
export function NUMBER(string) {
    if (string === null || string === undefined) {
        // The converter dereferences the string before it parses.
        throw new NullPointerException(null);
    }
    return string.indexOf('.') !== -1 ? new JDouble(parseDouble(string)) : parseLongValue(string);
}

/**
 * Converts a class name to an instance of the class. Uses the Class converter
 * to find the class and then calls the default constructor.
 * @param {string} string the class name
 * @returns {Object} the instance
 */
export function OBJECT(string) {
    return newInstance(CLASS(string));
}

/**
 * Creates a URL. Calls new URL(string).
 * @param {string} string the URL string
 * @returns {URL} the URL
 */
export function URL(string) {
    return new JURL(string);
}

/**
 * Converts to a date using the format string Form "EEE MMM dd HH:mm:ss zzz
 * yyyy".
 * @param {string} string the date text
 * @returns {JDate} the date
 */
export function DATE(string) {
    return parseDate(string);
}

/**
 * The converter to use for unimplemented data types.
 * @param {string} [string] the value
 * @returns {never} nothing
 */
export function UNSUPPORTED(string) {
    throw new UnsupportedOperationException('Not yet implemented');
}

/**
 * The no-argument constructor a Class.newInstance call goes through: the
 * classes the port models build their value, anything else reports the
 * NoSuchMethodException the runtime's getConstructor does.
 * @param {Object} clazz the class
 * @returns {Object} the new instance
 */
function newInstance(clazz) {
    if (clazz.getName() === 'java.lang.String') {
        return '';
    }
    if (clazz.getName() === 'java.lang.StringBuilder') {
        return new JStringBuilder('');
    }
    if (clazz.getName() === 'java.util.Date') {
        return new JDate(Date.now());
    }
    throw new NamedError('java.lang.NoSuchMethodException', `${clazz.getName()}.<init>()`);
}
