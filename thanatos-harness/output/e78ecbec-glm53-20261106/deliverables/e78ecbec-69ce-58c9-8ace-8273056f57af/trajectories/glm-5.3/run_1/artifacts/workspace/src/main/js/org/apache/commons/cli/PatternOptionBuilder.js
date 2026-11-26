/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.  The ASF licenses this file to You under the
  Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * Allows Options to be created from a pattern. The pattern specifies the short name of each option, whether it takes
 * an argument and the class of the value it converts to, one character for the option and one value code for each of
 * the rest.
 */

import { TYPE } from '../../../../internal/java/objects.js';
import { UnsupportedOperationException } from '../../../../internal/java/exceptions.js';
import * as Converter from './Converter.js';
import { Option } from './Option.js';
import { Options } from './Options.js';
import { TypeHandler, createDefaultMap } from './TypeHandler.js';

/** The class of the values a value code names. */
const VALUE_TYPES = new Map([
  ['@', TYPE.OBJECT],
  [':', TYPE.STRING],
  ['%', TYPE.NUMBER],
  ['+', TYPE.CLASS],
  ['#', TYPE.DATE],
  ['<', TYPE.FILE_INPUT_STREAM],
  ['>', TYPE.FILE],
  ['*', TYPE.FILES],
  ['/', TYPE.URL],
]);

/** The value of a space, the option the pattern has not begun. */
const SP = ' ';

/**
 * Answers the class that a value code represents, as the deprecated method does.
 *
 * @param {string} ch the value code
 * @returns {*} the class the value code represents
 */
export function getValueClass(ch) {
  return getValueType(ch);
}

/**
 * Answers the class that a value code represents.
 *
 * @param {string} ch the value code
 * @returns {*} the class the value code represents
 */
export function getValueType(ch) {
  return VALUE_TYPES.has(ch) ? VALUE_TYPES.get(ch) : null;
}

/**
 * Tests whether a character is a value code, that is, whether it represents a class in a pattern.
 *
 * @param {string} ch the character
 * @returns {boolean} whether the character is a value code
 */
export function isValueCode(ch) {
  return VALUE_TYPES.has(ch) || ch === '!';
}

/**
 * Answers the options a pattern represents.
 *
 * @param {string} pattern the pattern string
 * @returns {Options} the options
 */
export function parsePattern(pattern) {
  let opt = SP;
  let required = false;
  let type = null;
  let converter = Converter.DEFAULT;
  const options = new Options();
  for (let i = 0; i < pattern.length; i++) {
    const ch = pattern.charAt(i);
    // a value code comes after an option and specifies details about it
    if (!isValueCode(ch)) {
      if (opt !== SP) {
        // the pattern has a previous option to deal with
        options.addOption(Option.builder(opt).hasArgWith(type !== null).requiredWith(required).type(type)
          .converter(converter).get());
        required = false;
        type = null;
        converter = Converter.DEFAULT;
      }
      opt = ch;
    } else if (ch === '!') {
      required = true;
    } else {
      type = getValueType(ch);
      const map = createDefaultMap();
      // for backward compatibility, a file array is not implemented
      map.set(TYPE.FILES, {
        apply() {
          throw new UnsupportedOperationException('Not yet implemented');
        },
      });
      converter = new TypeHandler(map).getConverter(getValueType(ch));
    }
  }
  if (opt !== SP) {
    // the pattern has a final option to deal with
    options.addOption(Option.builder(opt).hasArgWith(type !== null).requiredWith(required).type(type).get());
  }
  return options;
}
