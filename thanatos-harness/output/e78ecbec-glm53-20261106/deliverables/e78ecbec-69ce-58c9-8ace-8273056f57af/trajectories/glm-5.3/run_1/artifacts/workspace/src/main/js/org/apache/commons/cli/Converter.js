/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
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
 * The converters of the library: each applies a conversion to a string, and raises the error the Java library raises
 * when the string is not a value of the type.
 */

import { Long, Integer, Short, Byte, Double, Float, BigInteger, BigDecimal, parseLong, parseInt, parseShort,
  parseByte, parseDouble, parseFloat, parseBigInteger, parseBigDecimal, parseCharacter } from '../../../../internal/java/numbers.js';
import { JDate, JFile, JPath, JURL, JChar } from '../../../../internal/java/objects.js';
import { MalformedURLException, TextParseException, NullPointerException, UnsupportedOperationException,
  ClassNotFoundException, FileNotFoundException } from '../../../../internal/java/exceptions.js';
import { parseDate } from '../../../../internal/java/dates.js';
import { parseURL } from '../../../../internal/java/urls.js';
import { parsePath } from '../../../../internal/java/paths.js';

/**
 * The default converter, which does nothing.
 */
export const DEFAULT = apply0(string => string);

/**
 * A class name converter, which looks a class up by its name. The classes the runtime defines are the ones the port
 * models, so a name it does not know is a class the runtime does not find.
 */
export const CLASS = apply0(string => {
  throw new ClassNotFoundException(string);
});

/**
 * A file name converter, which is the file of the path name.
 */
export const FILE = apply0(string => new JFile(string));

/**
 * A path converter, which parses the path the default file system gives.
 */
export const PATH = apply0(string => new JPath(parsePath(string)));

/**
 * A number converter, which converts to a double when the string holds a decimal point and to a long otherwise.
 */
export const NUMBER = apply0(string => (string.indexOf('.') !== -1 ? new Double(parseDouble(string)) : new Long(parseLong(string))));

/**
 * Converts a class name to an instance of the class, which needs the classes of the runtime.
 */
export const OBJECT = apply0(string => {
  CLASS.apply(string);
  return null;
});

/**
 * Creates a URL from the string, which must be absolute.
 */
export const URL = apply0(string => new JURL(parseURL(string)));

/**
 * Converts to a date with the format string {@code "EEE MMM dd HH:mm:ss zzz yyyy"}.
 */
export const DATE = apply0(string => {
  const time = parseDate(string);
  if (time === null) {
    throw new TextParseException(`Unparseable date: "${string}"`, 0);
  }
  return new JDate(time);
});

/**
 * The converter of a file input stream, which needs the file system.
 */
export const FILE_INPUT_STREAM = apply0(string => {
  throw new FileNotFoundException(`${string} (No such file or directory)`);
});

/**
 * The converters of the classes of the runtime, which parse the string as the class' {@code parse} method does.
 */
export const LONG = apply0(string => new Long(parseLong(string)));
export const INTEGER = apply0(string => new Integer(parseInt(string)));
export const SHORT = apply0(string => new Short(parseShort(string)));
export const BYTE = apply0(string => new Byte(parseByte(string)));
export const CHARACTER = apply0(string => new JChar(parseCharacter(string)));
export const DOUBLE = apply0(string => new Double(parseDouble(string)));
export const FLOAT = apply0(string => new Float(parseFloat(string)));
export const BIG_INTEGER = apply0(string => new BigInteger(parseBigInteger(string)));
export const BIG_DECIMAL = apply0(string => parseBigDecimal(string));

/**
 * Wraps a conversion so that a {@code null} string is the error the runtime raises for it.
 *
 * @param {(string) => *} convert the conversion
 * @returns {(string) => *} the converter, which raises the error of the conversion as it is
 */
function apply0(convert) {
  return {
    apply(string) {
      if (string === null) {
        throw new NullPointerException(null);
      }
      return convert(string);
    },
  };
}
