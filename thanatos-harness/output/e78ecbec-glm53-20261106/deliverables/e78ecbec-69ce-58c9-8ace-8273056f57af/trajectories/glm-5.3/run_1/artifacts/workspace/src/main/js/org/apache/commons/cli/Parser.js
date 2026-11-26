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
 * The abstract parser the deprecated parsers extend: it flattens the tokens of a command line into the tokens that
 * name options and their values, then processes those.
 */

import { stripLeadingAndTrailingQuotes } from './Util.js';
import { EQUAL } from './Util.js';
import { AlreadySelectedException, AmbiguousOptionException, MissingArgumentException, MissingOptionException,
  ParseException, UnrecognizedOptionException } from './exceptions.js';
import { Option } from './Option.js';
import { Options } from './Options.js';
import { Builder as CommandLineBuilder } from './CommandLine.js';

/**
 * The parser of a command line that flattens the arguments first, as the deprecated parsers do.
 */
export class Parser {
  cmd;
  options;
  requiredOptions;

  /**
   * Throws a missing option exception when a required option has not been provided.
   *
   * @throws {MissingOptionException} when a required option is missing
   */
  checkRequiredOptions() {
    if (this.getRequiredOptions().length !== 0) {
      throw new MissingOptionException([...this.getRequiredOptions()]);
    }
  }

  /**
   * Flattens the arguments of a command line into the tokens that name options and their values.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments
   * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
   * @returns {Array<string>} the flattened tokens
   * @throws {ParseException} when the arguments do not flatten
   */
  flatten(options, argumentList, stopAtNonOption) {
    throw new Error('not implemented');
  }

  /**
   * Answers the options the parser parses.
   *
   * @returns {Options} the options
   */
  getOptions() {
    return this.options;
  }

  /**
   * Answers the required options the parser has not seen.
   *
   * @returns {Array} the required options
   */
  getRequiredOptions() {
    return this.requiredOptions;
  }

  /**
   * Parses the arguments according to the options.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments, which may be {@code null}
   * @returns {CommandLine} the command line
   * @throws {ParseException} when the arguments do not parse
   */
  parse(options, argumentList) {
    return this.parseWithStop(options, argumentList, null, false);
  }

  /**
   * Parses the arguments according to the options, with the properties of the default options.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments, which may be {@code null}
   * @param {JavaProperties|null} properties the option name-value pairs
   * @returns {CommandLine} the command line
   * @throws {ParseException} when the arguments do not parse
   */
  parseWithProperties(options, argumentList, properties) {
    return this.parseWithStop(options, argumentList, properties, false);
  }

  /**
   * Parses the arguments according to the options, with the properties of the default options and whether an
   * unrecognized argument stops the parsing.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments, which may be {@code null}
   * @param {JavaProperties|null} properties the option name-value pairs
   * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
   * @returns {CommandLine} the command line
   * @throws {ParseException} when the arguments do not parse
   */
  parseWithStop(options, argumentList, properties = null, stopAtNonOption = false) {
    for (const option of options.helpOptions()) {
      option.clearValues();
    }
    for (const optionGroup of options.getOptionGroups()) {
      optionGroup.setSelected(null);
    }
    this.setOptions(options);
    this.cmd = new CommandLineBuilder().get();
    let eatTheRest = false;
    const tokenList = this.flatten(this.getOptions(), argumentList === null ? [] : argumentList, stopAtNonOption);
    const iterator = listIterator(tokenList);
    while (iterator.hasNext()) {
      const token = iterator.next();
      if (token !== null) {
        if (token === '--') {
          eatTheRest = true;
        } else if (token === '-') {
          if (stopAtNonOption) {
            eatTheRest = true;
          } else {
            this.cmd.addArg(token);
          }
        } else if (token.startsWith('-')) {
          if (stopAtNonOption && !this.getOptions().hasOption(token)) {
            eatTheRest = true;
            this.cmd.addArg(token);
          } else {
            this.processOption(token, iterator);
          }
        } else {
          this.cmd.addArg(token);
          if (stopAtNonOption) {
            eatTheRest = true;
          }
        }
        if (eatTheRest) {
          iterator.forEachRemaining(str => {
            if (str !== '--') {
              this.cmd.addArg(str);
            }
          });
        }
      }
    }
    this.processProperties(properties);
    this.checkRequiredOptions();
    return this.cmd;
  }

  /**
   * Processes the values of an option, from the tokens that follow it.
   *
   * @param {Option} opt the option
   * @param {Object} iter the iterator over the remaining tokens
   * @throws {ParseException} when the option expects an argument it does not receive
   */
  processArgs(opt, iter) {
    while (iter.hasNext()) {
      const str = iter.next();
      if (this.getOptions().hasOption(str) && str.startsWith('-')) {
        iter.previous();
        break;
      }
      try {
        opt.processValue(stripLeadingAndTrailingQuotes(str));
      } catch (e) {
        iter.previous();
        break;
      }
    }
    if (opt.isValuesEmpty() && !opt.hasOptionalArg()) {
      throw new MissingArgumentException(opt);
    }
  }

  /**
   * Processes a token that names an option, with the values that follow it.
   *
   * @param {string} arg the token
   * @param {Object} iter the iterator over the remaining tokens
   * @throws {ParseException} when the token names no option the parser knows
   */
  processOption(arg, iter) {
    const hasOption = this.getOptions().hasOption(arg);
    if (!hasOption) {
      throw new UnrecognizedOptionException(`Unrecognized option: ${arg}`, arg);
    }
    const opt = this.getOptions().getOption(arg).clone();
    this.updateRequiredOptions(opt);
    if (opt.hasArg()) {
      this.processArgs(opt, iter);
    }
    this.cmd.addOption(opt);
  }

  /**
   * Processes the properties that name the default options.
   *
   * @param {JavaProperties|null} properties the properties, which may be {@code null}
   * @throws {ParseException} when a property names an option the parser does not know
   */
  processProperties(properties) {
    if (properties === null) {
      return;
    }
    for (const option of properties.propertyNames()) {
      const opt = this.options.getOption(option);
      if (opt === null) {
        throw new UnrecognizedOptionException('Default option wasn\'t defined', option);
      }
      const optionGroup = this.options.getOptionGroup(opt);
      const selected = optionGroup !== null && optionGroup.isSelected();
      if (!this.cmd.hasOption(option) && !selected) {
        const value = properties.getProperty(option);
        if (opt.hasArg()) {
          if (opt.isValuesEmpty()) {
            try {
              opt.processValue(value);
            } catch (e) {
              // the value the property gives does not convert, which the original leaves alone
            }
          }
        } else if (!(equalsIgnoreCase(value, 'yes') || equalsIgnoreCase(value, 'true')
          || equalsIgnoreCase(value, '1'))) {
          continue;
        }
        this.cmd.addOption(opt);
        this.updateRequiredOptions(opt);
      }
    }
  }

  /**
   * Sets the options the parser parses.
   *
   * @param {Options} options the options
   */
  setOptions(options) {
    this.options = options;
    this.requiredOptions = [...options.getRequiredOptions()];
  }

  /**
   * Removes the option or its group from the required options, and makes the option the selected one of its group.
   *
   * @param {Option} opt the option
   * @throws {AlreadySelectedException} when another option of the group is already selected
   */
  updateRequiredOptions(opt) {
    if (opt.isRequired()) {
      removeOne(this.getRequiredOptions(), opt.getKey());
    }
    if (this.getOptions().getOptionGroup(opt) !== null) {
      const optionGroup = this.getOptions().getOptionGroup(opt);
      if (optionGroup.isRequired()) {
        removeOne(this.getRequiredOptions(), optionGroup);
      }
      optionGroup.setSelected(opt);
    }
  }
}

/**
 * Removes the first element equal to the given one from a list.
 *
 * @param {Array} list the list
 * @param {*} value the value to remove
 */
function removeOne(list, value) {
  const index = list.indexOf(value);
  if (index >= 0) {
    list.splice(index, 1);
  }
}

/**
 * Answers whether a string equals another one, whatever the case of their letters is.
 *
 * @param {string} value the string
 * @param {string} other the other string
 * @returns {boolean} whether the strings are equal
 */
function equalsIgnoreCase(value, other) {
  return value.toLowerCase() === other.toLowerCase();
}

/**
 * Answers an iterator over a list that moves both ways.
 *
 * @param {Array} list the list
 * @returns {Object} the iterator, with {@code hasNext}, {@code next}, {@code previous} and
 *         {@code forEachRemaining}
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
    previous() {
      return list[--index];
    },
    forEachRemaining(consumer) {
      while (index < list.length) {
        consumer(list[index++]);
      }
    },
  };
}

/**
 * The index of the first equal sign of a token, as the parsers share it.
 *
 * @param {string} token the token
 * @returns {number} the index, or -1 when the token has none
 */
export function indexOfEqual(token) {
  return token.indexOf(EQUAL);
}
