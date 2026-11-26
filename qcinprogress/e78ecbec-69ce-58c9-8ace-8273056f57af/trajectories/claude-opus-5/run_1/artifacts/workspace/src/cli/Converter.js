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
 * The conversions to call when turning the text of an option value into a value of its type. A converter is a function
 * of one string that may throw.
 *
 * @module
 */

import { ClassNotFoundException, NullPointerException } from '../java/errors.js';
import { JavaDouble, JavaLong } from '../java/values.js';
import { JavaFile, JavaPath } from '../java/io.js';
import { JavaUrl } from '../java/net.js';
import { parseDate } from '../java/time.js';
import { parseDouble, parseLong } from '../java/numbers.js';

/**
 * The default converter. Does nothing.
 *
 * @param {?string} string the string to convert.
 * @return {?string} the string itself.
 */
export const DEFAULT = string => string;

/**
 * Class name converter. Calls {@code Class.forName(String)}.
 *
 * @param {?string} string the class name.
 * @return {never} the class, which the command never finds.
 */
export const CLASS = string => {
    if (string === null) {
        throw new NullPointerException(null);
    }
    throw new ClassNotFoundException(string);
};

/**
 * File name converter. Calls {@code new File(String)}.
 *
 * @param {?string} string the file name.
 * @return {JavaFile} the file.
 */
export const FILE = string => new JavaFile(string);

/**
 * Path converter. Calls {@code Paths.get(String)}.
 *
 * @param {?string} string the path name.
 * @return {JavaPath} the path.
 */
export const PATH = string => new JavaPath(string);

/**
 * Number converter. Converts to a Double if a decimal point ('.') is in the string or a Long otherwise.
 *
 * @param {?string} string the number.
 * @return {JavaDouble|JavaLong} the number.
 */
export const NUMBER = string => {
    if (string === null) {
        throw new NullPointerException(null);
    }
    return string.indexOf('.') !== -1 ? new JavaDouble(parseDouble(string)) : new JavaLong(parseLong(string));
};

/**
 * Converts a class name to an instance of the class. Uses the Class converter to find the class and then calls the
 * default constructor.
 *
 * @param {?string} string the class name.
 * @return {never} the instance, which the command never creates.
 */
export const OBJECT = string => CLASS(string);

/**
 * Creates a URL. Calls {@code new URL(String)}.
 *
 * @param {?string} string the URL.
 * @return {JavaUrl} the URL.
 */
export const URL = string => new JavaUrl(string);

/**
 * Converts to a date using the format string "EEE MMM dd HH:mm:ss zzz yyyy".
 *
 * @param {?string} string the date.
 * @return {import('../java/time.js').JavaDate} the date.
 */
export const DATE = string => {
    if (string === null) {
        throw new NullPointerException(null);
    }
    return parseDate(string);
};
