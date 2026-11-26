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
 * The formatter of a single option: its names, its argument and its description, in the forms the help output asks
 * for.
 */

import { defaultValue, isEmpty } from './Util.js';
import { DeprecatedAttributes } from '../DeprecatedAttributes.js';
import { Option } from '../Option.js';

/** The delimiters the name of an argument is written between by default. */
const DEFAULT_ARG_NAME_DELIMITERS = ['<', '>'];
/** The delimiters an optional element is written between by default. */
const DEFAULT_OPTIONAL_DELIMITERS = ['[', ']'];
/** The default name of an argument. */
export const DEFAULT_ARG_NAME = 'arg';
/** The format of the description of a deprecated option that marks it deprecated and keeps its description. */
export const SIMPLE_DEPRECATED_FORMAT = option => `[Deprecated] ${defaultValue(option.getDescription(), '')}`;
/** The format of the description of a deprecated option that lists its deprecation attributes. */
export const COMPLEX_DEPRECATED_FORMAT = option => {
  const sb = ['[Deprecated'];
  const attr = option.getDeprecated();
  if (attr.isForRemoval()) {
    sb.push(' for removal');
  }
  if (!isEmpty(attr.getSince())) {
    sb.push(` since ${attr.getSince()}`);
  }
  if (!isEmpty(attr.getDescription())) {
    sb.push(`. ${attr.getDescription()}`);
  }
  sb.push(']');
  if (!isEmpty(option.getDescription())) {
    sb.push(` ${option.getDescription()}`);
  }
  return sb.join('');
};
/** The format of the description of a deprecated option that keeps its description alone. */
export const NO_DEPRECATED_FORMAT = option => defaultValue(option.getDescription(), '');
/** The prefix of the syntax line. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';
/** The prefix of the short name of an option. */
export const DEFAULT_OPT_PREFIX = '-';
/** The prefix of the long name of an option. */
export const DEFAULT_LONG_OPT_PREFIX = '--';
/** The separator of the short and the long name of an option. */
export const DEFAULT_OPT_SEPARATOR = ', ';
/** The separator of an option and the name of its argument. */
export const DEFAULT_OPT_ARG_SEPARATOR = ' ';

/**
 * Builds a formatter of an option.
 */
export class Builder {
  #argNameDelimiters = [...DEFAULT_ARG_NAME_DELIMITERS];
  #defaultArgName = DEFAULT_ARG_NAME;
  #deprecatedFormatFunction = NO_DEPRECATED_FORMAT;
  #longOptPrefix = DEFAULT_LONG_OPT_PREFIX;
  #optPrefix = DEFAULT_OPT_PREFIX;
  #optSeparator = DEFAULT_OPT_SEPARATOR;
  #optArgSeparator = DEFAULT_OPT_ARG_SEPARATOR;
  #optionalDelimiters = [...DEFAULT_OPTIONAL_DELIMITERS];
  #syntaxFormatFunction;

  /**
   * Constructs a builder, or one that copies the values a formatter holds.
   *
   * @param {OptionFormatter} [optionFormatter] the formatter to copy the values of
   */
  constructor(optionFormatter) {
    if (optionFormatter instanceof OptionFormatter) {
      this.#optionalDelimiters = [...optionFormatter.optionalDelimiters];
      this.#argNameDelimiters = [...optionFormatter.argNameDelimiters];
      this.#defaultArgName = optionFormatter.defaultArgName;
      this.#optPrefix = optionFormatter.optPrefix;
      this.#longOptPrefix = optionFormatter.longOptPrefix;
      this.#optSeparator = optionFormatter.optSeparator;
      this.#deprecatedFormatFunction = optionFormatter.deprecatedFormatFunction;
      this.#syntaxFormatFunction = optionFormatter.syntaxFormatFunction;
      this.#optArgSeparator = optionFormatter.optArgSeparator;
    }
  }

  /**
   * Builds the formatter of an option.
   *
   * @param {Option} option the option
   * @returns {OptionFormatter} the formatter
   */
  build(option) {
    return new OptionFormatter(option, this);
  }

  /**
   * The values the builder holds, for the formatter it builds. The formatter reads them, as the nested class the
   * original reads them from its builder.
   *
   * @returns {Object} the values of the formatter
   */
  snapshot() {
    return {
      argNameDelimiters: [...this.#argNameDelimiters],
      defaultArgName: this.#defaultArgName,
      deprecatedFormatFunction: this.#deprecatedFormatFunction,
      longOptPrefix: this.#longOptPrefix,
      optPrefix: this.#optPrefix,
      optSeparator: this.#optSeparator,
      optArgSeparator: this.#optArgSeparator,
      optionalDelimiters: [...this.#optionalDelimiters],
      syntaxFormatFunction: this.#syntaxFormatFunction,
    };
  }

  /**
   * Answers the formatter this builder's values build, which is none, as the deprecated terminal does.
   *
   * @returns {null} nothing
   */
  get() {
    return null;
  }

  /**
   * Sets the delimiters the name of an argument is written between.
   *
   * @param {string} begin the delimiter before the name
   * @param {string} end the delimiter after the name
   * @returns {Builder} this builder
   */
  setArgumentNameDelimiters(begin, end) {
    this.#argNameDelimiters[0] = defaultValue(begin, '');
    this.#argNameDelimiters[1] = defaultValue(end, '');
    return this;
  }

  /**
   * Sets the name an argument takes when the option gives none.
   *
   * @param {string} name the default name of an argument
   * @returns {Builder} this builder
   */
  setDefaultArgName(name) {
    this.#defaultArgName = defaultValue(name, DEFAULT_ARG_NAME);
    return this;
  }

  /**
   * Sets the format of the description of a deprecated option.
   *
   * @param {function(Option): string} deprecatedFormatFunction the format function
   * @returns {Builder} this builder
   */
  setDeprecatedFormatFunction(deprecatedFormatFunction) {
    this.#deprecatedFormatFunction = deprecatedFormatFunction;
    return this;
  }

  /**
   * Sets the prefix of the long name of an option.
   *
   * @param {string} prefix the prefix
   * @returns {Builder} this builder
   */
  setLongOptPrefix(prefix) {
    this.#longOptPrefix = defaultValue(prefix, '');
    return this;
  }

  /**
   * Sets the separator of an option and the name of its argument.
   *
   * @param {string} optArgSeparator the separator
   * @returns {Builder} this builder
   */
  setOptArgSeparator(optArgSeparator) {
    this.#optArgSeparator = defaultValue(optArgSeparator, '');
    return this;
  }

  /**
   * Sets the delimiters an optional element is written between.
   *
   * @param {string} begin the delimiter before the element
   * @param {string} end the delimiter after the element
   * @returns {Builder} this builder
   */
  setOptionalDelimiters(begin, end) {
    this.#optionalDelimiters[0] = defaultValue(begin, '');
    this.#optionalDelimiters[1] = defaultValue(end, '');
    return this;
  }

  /**
   * Sets the prefix of the short name of an option.
   *
   * @param {string} optPrefix the prefix
   * @returns {Builder} this builder
   */
  setOptPrefix(optPrefix) {
    this.#optPrefix = defaultValue(optPrefix, '');
    return this;
  }

  /**
   * Sets the separator of the short and the long name of an option.
   *
   * @param {string} optSeparator the separator
   * @returns {Builder} this builder
   */
  setOptSeparator(optSeparator) {
    this.#optSeparator = defaultValue(optSeparator, '');
    return this;
  }

  /**
   * Sets the format of the syntax form of an option.
   *
   * @param {function(OptionFormatter, boolean): string} syntaxFormatFunction the format function
   * @returns {Builder} this builder
   */
  setSyntaxFormatFunction(syntaxFormatFunction) {
    this.#syntaxFormatFunction = syntaxFormatFunction;
    return this;
  }

  /**
   * Answers the name of an argument, written between the delimiters.
   *
   * @param {string} argName the name of the argument
   * @returns {string} the written name
   */
  toArgName(argName) {
    return this.#argNameDelimiters[0] + defaultValue(argName, '') + this.#argNameDelimiters[1];
  }
}

/**
 * The formatter of a single option.
 */
export class OptionFormatter {
  #argNameDelimiters;
  #defaultArgName;
  #deprecatedFormatFunction;
  #longOptPrefix;
  #optPrefix;
  #optSeparator;
  #optArgSeparator;
  #optionalDelimiters;
  #syntaxFormatFunction;
  #option;

  /**
   * Constructs the formatter of an option, with the values a builder holds.
   *
   * @param {Option} option the option
   * @param {Builder} builder the builder of the formatter
   */
  constructor(option, builder) {
    const spec = builder instanceof Builder ? builder.snapshot() : builder;
    this.optionalDelimiters = [...spec.optionalDelimiters];
    this.argNameDelimiters = [...spec.argNameDelimiters];
    this.defaultArgName = spec.defaultArgName;
    this.optPrefix = spec.optPrefix;
    this.longOptPrefix = spec.longOptPrefix;
    this.optSeparator = spec.optSeparator;
    this.optArgSeparator = spec.optArgSeparator;
    this.deprecatedFormatFunction = spec.deprecatedFormatFunction;
    this.#option = option;
    this.syntaxFormatFunction = spec.syntaxFormatFunction !== null
      && spec.syntaxFormatFunction !== undefined ? spec.syntaxFormatFunction : (formatter, required) => {
        const buff = [];
        const argName = formatter.getArgName();
        buff.push(defaultValue(formatter.getOpt(), formatter.getLongOpt()));
        if (!isEmpty(argName)) {
          buff.push(this.optArgSeparator);
          buff.push(argName);
        }
        const requiredFlg = required === null || required === undefined ? formatter.isRequired()
          : required;
        return requiredFlg ? buff.join('') : formatter.toOptional(buff.join(''));
      };
  }

  /**
   * Answers a builder of a formatter of an option.
   *
   * @returns {Builder} a new builder
   */
  static builder() {
    return new Builder();
  }

  /**
   * Answers the formatter of an option, with the default values.
   *
   * @param {Option} option the option
   * @returns {OptionFormatter} the formatter
   */
  static from(option) {
    return new Builder().build(option);
  }

  /**
   * Answers the name of the option's argument, wrapped in the delimiters.
   *
   * @returns {string} the argument name
   */
  getArgName() {
    return this.#option.hasArg()
      ? this.argNameDelimiters[0] + defaultValue(this.#option.getArgName(), this.defaultArgName)
        + this.argNameDelimiters[1]
      : '';
  }

  /**
   * Answers the short and the long name of the option, separated by the separator.
   *
   * @returns {string} both names
   */
  getBothOpt() {
    const lOpt = this.getLongOpt();
    const sb = [this.getOpt()];
    if (sb[0].length > 0 && !isEmpty(lOpt)) {
      sb.push(this.optSeparator);
    }
    sb.push(this.getLongOpt());
    return sb.join('');
  }

  /**
   * Answers the description of the option, in the format of a deprecated option when it is one.
   *
   * @returns {string} the description
   */
  getDescription() {
    return this.#option.isDeprecated() ? this.deprecatedFormatFunction(this.#option)
      : defaultValue(this.#option.getDescription(), '');
  }

  /**
   * Answers the long name of the option, with its prefix, or an empty string when it has none.
   *
   * @returns {string} the long name
   */
  getLongOpt() {
    return isEmpty(this.#option.getLongOpt()) ? '' : this.longOptPrefix + this.#option.getLongOpt();
  }

  /**
   * Answers the short name of the option, with its prefix, or an empty string when it has none.
   *
   * @returns {string} the short name
   */
  getOpt() {
    return isEmpty(this.#option.getOpt()) ? '' : this.optPrefix + this.#option.getOpt();
  }

  /**
   * Answers the option this formatter formats.
   *
   * @returns {Option} the option
   */
  getOption() {
    return this.#option;
  }

  /**
   * Answers the version the option is deprecated since, or the default the original answers.
   *
   * @returns {string} the version
   */
  getSince() {
    return defaultValue(this.#option.getSince(), DEFAULT_LONG_OPT_PREFIX);
  }

  /**
   * Tests whether the option is required.
   *
   * @returns {boolean} whether the option is required
   */
  isRequired() {
    return this.#option.isRequired();
  }

  /**
   * Answers the text written between the delimiters of an optional element.
   *
   * @param {string} text the text
   * @returns {string} the optional text
   */
  toOptional(text) {
    if (isEmpty(text)) {
      return '';
    }
    return this.optionalDelimiters[0] + text + this.optionalDelimiters[1];
  }

  /**
   * Answers the syntax form of the option, whether it is required.
   *
   * @returns {string} the syntax form
   */
  toSyntaxOption() {
    return this.toSyntaxOptionWith(this.isRequired());
  }

  /**
   * Answers the syntax form of the option, in the requiredness given.
   *
   * @param {boolean} isRequired whether the syntax form is required
   * @returns {string} the syntax form
   */
  toSyntaxOptionWith(isRequired) {
    return this.syntaxFormatFunction(this, isRequired);
  }
}
