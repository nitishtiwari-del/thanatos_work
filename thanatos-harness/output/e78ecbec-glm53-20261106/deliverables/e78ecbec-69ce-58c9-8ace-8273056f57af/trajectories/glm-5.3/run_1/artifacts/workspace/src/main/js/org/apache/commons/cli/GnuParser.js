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
 * The deprecated Gnu parser, which flattens the arguments of a command line the way GNU programs take them.
 */

import { stripLeadingHyphens } from './Util.js';
import { EQUAL } from './Util.js';
import { indexOfEqual, Parser } from './Parser.js';

/**
 * The parser the deprecated GNU-like parsers use.
 */
export class GnuParser extends Parser {
  /**
   * Flattens the arguments of a command line into the tokens that name options and their values.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments
   * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
   * @returns {Array<string>} the flattened tokens
   */
  flatten(options, argumentList, stopAtNonOption) {
    const tokens = [];
    let eatTheRest = false;
    for (let i = 0; i < argumentList.length; i++) {
      const arg = argumentList[i];
      if (arg !== null) {
        if (arg === '--') {
          eatTheRest = true;
          tokens.push('--');
        } else if (arg === '-') {
          tokens.push('-');
        } else if (arg.startsWith('-')) {
          const opt = stripLeadingHyphens(arg);
          if (options.hasOption(opt)) {
            tokens.push(arg);
          } else {
            const equalPos = indexOfEqual(opt);
            if (equalPos !== -1 && options.hasOption(opt.substring(0, equalPos))) {
              tokens.push(arg.substring(0, arg.indexOf(EQUAL))); // --foo
              tokens.push(arg.substring(arg.indexOf(EQUAL) + 1)); // value
            } else if (options.hasOption(arg.substring(0, 2))) {
              tokens.push(arg.substring(0, 2)); // -D
              tokens.push(arg.substring(2)); // property=value
            } else {
              eatTheRest = stopAtNonOption;
              tokens.push(arg);
            }
          }
        } else {
          tokens.push(arg);
        }
        if (eatTheRest) {
          for (i++; i < argumentList.length; i++) {
            tokens.push(argumentList[i]);
          }
        }
      }
    }
    return tokens;
  }
}
