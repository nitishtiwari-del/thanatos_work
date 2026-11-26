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
 * The deprecated Posix parser, which flattens the arguments into the tokens that name options and their values.
 */

import { AmbiguousOptionException } from './exceptions.js';
import { indexOfEqual, Parser } from './Parser.js';

/**
 * The parser the deprecated Posix-like parsers use.
 */
export class PosixParser extends Parser {
  #tokens = [];
  #eatTheRest = false;
  #currentOption;
  #options;

  /**
   * Adds the tokens an iterator holds when the parser eats the rest of the command line.
   *
   * @param {Object} iter the iterator over the remaining tokens
   */
  #addRemaining(iter) {
    if (this.#eatTheRest) {
      iter.forEachRemaining(token => this.#tokens.push(token));
    }
  }

  /**
   * Bursts a token into the tokens of the short options it holds, until one names no option.
   *
   * @param {string} token the token
   * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
   */
  #burstToken(token, stopAtNonOption) {
    for (let i = 1; i < token.length; i++) {
      const ch = token.charAt(i);
      if (!this.#options.hasOption(ch)) {
        if (stopAtNonOption) {
          this.#processNonOptionToken(token.substring(i), true);
        } else {
          this.#tokens.push(token);
        }
        break;
      }
      this.#tokens.push(`-${ch}`);
      this.#currentOption = this.#options.getOption(ch);
      if (this.#currentOption.hasArg() && token.length !== i + 1) {
        this.#tokens.push(token.substring(i + 1));
        break;
      }
    }
  }

  /**
   * Flattens the arguments of a command line into the tokens that name options and their values.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments
   * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
   * @returns {Array<string>} the flattened tokens
   * @throws {ParseException} when a token names options ambiguously
   */
  flatten(options, argumentList, stopAtNonOption) {
    this.#init();
    this.#options = options;
    const iter = listIterator(argumentList);
    while (iter.hasNext()) {
      const token = iter.next();
      if (token !== null) {
        if (token === '-' || token === '--') {
          this.#tokens.push(token);
        } else if (token.startsWith('--')) {
          const pos = indexOfEqual(token);
          const opt = pos === -1 ? token : token.substring(0, pos); // --foo
          const matchingOpts = options.getMatchingOptions(opt);
          if (matchingOpts.length === 0) {
            this.#processNonOptionToken(token, stopAtNonOption);
          } else if (matchingOpts.length > 1) {
            throw new AmbiguousOptionException(opt, matchingOpts);
          } else {
            this.#currentOption = options.getOption(matchingOpts[0]);
            this.#tokens.push(`--${this.#currentOption.getLongOpt()}`);
            if (pos !== -1) {
              this.#tokens.push(token.substring(pos + 1));
            }
          }
        } else if (token.startsWith('-')) {
          if (token.length === 2 || options.hasOption(token)) {
            this.#processOptionToken(token, stopAtNonOption);
          } else if (options.getMatchingOptions(token).length !== 0) {
            const matchingOpts = options.getMatchingOptions(token);
            if (matchingOpts.length > 1) {
              throw new AmbiguousOptionException(token, matchingOpts);
            }
            const opt = options.getOption(matchingOpts[0]);
            this.#processOptionToken(`-${opt.getLongOpt()}`, stopAtNonOption);
          } else {
            this.#burstToken(token, stopAtNonOption);
          }
        } else {
          this.#processNonOptionToken(token, stopAtNonOption);
        }
      }
      this.#addRemaining(iter);
    }
    return [...this.#tokens];
  }

  /**
   * Resets the state of the parser.
   */
  #init() {
    this.#eatTheRest = false;
    this.#tokens.length = 0;
  }

  /**
   * Processes a token that names no option.
   *
   * @param {string} value the token
   * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
   */
  #processNonOptionToken(value, stopAtNonOption) {
    if (stopAtNonOption && (this.#currentOption === null || this.#currentOption === undefined
      || !this.#currentOption.hasArg())) {
      this.#eatTheRest = true;
      this.#tokens.push('--');
    }
    this.#tokens.push(value);
  }

  /**
   * Processes a token that names an option.
   *
   * @param {string} token the token
   * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
   */
  #processOptionToken(token, stopAtNonOption) {
    if (stopAtNonOption && !this.#options.hasOption(token)) {
      this.#eatTheRest = true;
    }
    if (this.#options.hasOption(token)) {
      this.#currentOption = this.#options.getOption(token);
    }
    this.#tokens.push(token);
  }
}

/**
 * Answers an iterator over a list that moves both ways.
 *
 * @param {Array} list the list
 * @returns {Object} the iterator, with {@code hasNext}, {@code next} and {@code forEachRemaining}
 */
function listIterator(list) {
  let index = 0;
  return {
    hasNext() {
      return index < list.length;
    },
    next() {
      return list[index++];
    },
    forEachRemaining(consumer) {
      while (index < list.length) {
        consumer(list[index++]);
      }
    },
  };
}
