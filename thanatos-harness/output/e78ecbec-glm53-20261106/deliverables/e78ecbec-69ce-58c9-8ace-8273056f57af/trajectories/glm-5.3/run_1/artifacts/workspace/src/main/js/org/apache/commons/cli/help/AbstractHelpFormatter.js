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
 * The help formatter the library's help package builds on: it holds the comparator the options are sorted with, the
 * appendable the help is written to, the builder of the formatters of the options and the separator of the groups of
 * the syntax line.
 */

import { IllegalArgumentException, NullPointerException } from '../../../../../internal/java/exceptions.js';
import { defaultValue, isEmpty } from './Util.js';
import { systemOut } from './TextHelpAppendable.js';
import { Builder as OptionFormatterBuilder } from './OptionFormatter.js';
import { Option } from '../Option.js';
import { Options } from '../Options.js';

/** The comparator the options are sorted with by default, by their keys, whatever the case of their letters is. */
export const DEFAULT_COMPARATOR = (opt1, opt2) => compareToIgnoreCase(opt1.getKey(), opt2.getKey());
/** The separator of the options of a group in the syntax line. */
export const DEFAULT_OPTION_GROUP_SEPARATOR = ' | ';
/** The prefix of the syntax line. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';

/**
 * Compares two strings, whatever the case of their letters is.
 *
 * @param {string} left the first string
 * @param {string} right the second string
 * @returns {number} a negative number, zero or a positive number as the first is less, equal or greater
 */
function compareToIgnoreCase(left, right) {
  const a = left.toLowerCase();
  const b = right.toLowerCase();
  return a < b ? -1 : a > b ? 1 : 0;
}

/**
 * The builder of a help formatter.
 */
export class Builder {
  #comparator = DEFAULT_COMPARATOR;
  #helpAppendable;
  #optionFormatBuilder;
  #optionGroupSeparator = DEFAULT_OPTION_GROUP_SEPARATOR;

  /**
   * Constructs a builder with the defaults the formatter holds.
   */
  constructor() {
    this.#helpAppendable = systemOut();
    this.#optionFormatBuilder = new OptionFormatterBuilder();
  }

  /**
   * The comparator the options are sorted with.
   *
   * @returns {function(Option, Option): number} the comparator
   */
  getComparator() {
    return this.#comparator;
  }

  /**
   * The appendable the help is written to.
   *
   * @returns {Object} the appendable
   */
  getHelpAppendable() {
    return this.#helpAppendable;
  }

  /**
   * The builder of the formatters of the options.
   *
   * @returns {OptionFormatterBuilder} the builder
   */
  getOptionFormatBuilder() {
    return this.#optionFormatBuilder;
  }

  /**
   * The separator of the groups of the syntax line.
   *
   * @returns {string} the separator
   */
  getOptionGroupSeparator() {
    return this.#optionGroupSeparator;
  }

  /**
   * The values the builder holds, for the formatter it builds.
   *
   * @returns {Object} the values of the formatter
   */
  snapshot() {
    return {
      comparator: this.#comparator,
      helpAppendable: this.#helpAppendable,
      optionFormatBuilder: this.#optionFormatBuilder,
      optionGroupSeparator: this.#optionGroupSeparator,
    };
  }

  /**
   * Sets the comparator the options are sorted with.
   *
   * @param {function(Option, Option): number|null} comparator the comparator
   * @returns {Builder} this builder
   */
  setComparator(comparator) {
    this.#comparator = comparator;
    return this;
  }

  /**
   * Sets the appendable the help is written to, or the system output when it is {@code null}.
   *
   * @param {Object|null} helpAppendable the appendable
   * @returns {Builder} this builder
   */
  setHelpAppendable(helpAppendable) {
    this.#helpAppendable = helpAppendable !== null && helpAppendable !== undefined ? helpAppendable
      : systemOut();
    return this;
  }

  /**
   * Sets the builder of the formatters of the options, or a new one when it is {@code null}.
   *
   * @param {OptionFormatterBuilder|null} optionFormatBuilder the builder
   * @returns {Builder} this builder
   */
  setOptionFormatBuilder(optionFormatBuilder) {
    this.#optionFormatBuilder = optionFormatBuilder !== null && optionFormatBuilder !== undefined
      ? optionFormatBuilder : new OptionFormatterBuilder();
    return this;
  }

  /**
   * Sets the separator of the groups of the syntax line, or an empty string when it is {@code null}.
   *
   * @param {string|null} optionGroupSeparator the separator
   * @returns {Builder} this builder
   */
  setOptionGroupSeparator(optionGroupSeparator) {
    this.#optionGroupSeparator = defaultValue(optionGroupSeparator, '');
    return this;
  }
}

/**
 * The help formatter the library's help package builds on.
 */
export class AbstractHelpFormatter {
  #comparator;
  #helpAppendable;
  #optionFormatBuilder;
  #optionGroupSeparator;
  syntaxPrefix = DEFAULT_SYNTAX_PREFIX;

  /**
   * Constructs a help formatter with the values a builder holds.
   *
   * @param {Builder} builder the builder of the formatter
   */
  constructor(builder) {
    const spec = builder instanceof Builder ? builder.snapshot() : builder;
    if (spec.helpAppendable === null || spec.helpAppendable === undefined) {
      throw new NullPointerException('helpAppendable');
    }
    if (spec.optionFormatBuilder === null || spec.optionFormatBuilder === undefined) {
      throw new NullPointerException('optionFormatBuilder');
    }
    if (spec.comparator === null || spec.comparator === undefined) {
      throw new NullPointerException('comparator');
    }
    this.#helpAppendable = spec.helpAppendable;
    this.#optionFormatBuilder = spec.optionFormatBuilder;
    this.#comparator = spec.comparator;
    this.#optionGroupSeparator = defaultValue(spec.optionGroupSeparator, '');
  }

  /**
   * The comparator the options are sorted with.
   *
   * @returns {function(Option, Option): number} the comparator
   */
  getComparator() {
    return this.#comparator;
  }

  /**
   * The appendable the help is written to.
   *
   * @returns {Object} the appendable
   */
  getHelpAppendable() {
    return this.#helpAppendable;
  }

  /**
   * The formatter of an option, from the builder this formatter holds.
   *
   * @param {Option} option the option
   * @returns {OptionFormatter} the formatter
   */
  getOptionFormatter(option) {
    return this.#optionFormatBuilder.build(option);
  }

  /**
   * The builder of the formatters of the options this formatter holds.
   *
   * @returns {OptionFormatterBuilder} the builder
   */
  getOptionFormatBuilder() {
    return this.#optionFormatBuilder;
  }

  /**
   * The separator of the groups of the syntax line.
   *
   * @returns {string} the separator
   */
  getOptionGroupSeparator() {
    return this.#optionGroupSeparator;
  }

  /**
   * The appendable the help is written to.
   *
   * @returns {Object} the appendable
   */
  getSerializer() {
    return this.#helpAppendable;
  }

  /**
   * The prefix of the syntax line.
   *
   * @returns {string} the prefix
   */
  getSyntaxPrefix() {
    return this.syntaxPrefix;
  }

  /**
   * Answers the definition of the table of the options.
   *
   * @param {Array<Option>} options the options
   * @returns {Object} the definition of the table
   */
  getTableDefinition(options) {
    throw new Error('not implemented');
  }

  /**
   * Writes the help of a command line, with a header and a footer, and the options of an iterable.
   *
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Iterable<Option>} options the options
   * @param {string|null} footer the footer
   * @param {boolean} autoUsage whether the syntax line holds the options
   */
  printHelp(cmdLineSyntax, header, options, footer, autoUsage) {
    const optionsObject = new Options();
    for (const option of options) {
      optionsObject.addOption(option);
    }
    this.printHelpWithOptions(cmdLineSyntax, header, optionsObject, footer, autoUsage);
  }

  /**
   * Writes the help of a command line, with a header and a footer, and the options.
   *
   * @param {string} cmdLineSyntax the syntax of the command line
   * @param {string|null} header the header
   * @param {Options} options the options
   * @param {string|null} footer the footer
   * @param {boolean} autoUsage whether the syntax line holds the options
   */
  printHelpWithOptions(cmdLineSyntax, header, options, footer, autoUsage) {
    if (isEmpty(cmdLineSyntax)) {
      throw new IllegalArgumentException('cmdLineSyntax not provided');
    }
    if (autoUsage) {
      this.#helpAppendable.appendParagraphFormat('%s %s %s', [this.syntaxPrefix, cmdLineSyntax,
        this.toSyntaxOptions(options)]);
    } else {
      this.#helpAppendable.appendParagraphFormat('%s %s', [this.syntaxPrefix, cmdLineSyntax]);
    }
    if (!isEmpty(header)) {
      this.#helpAppendable.appendParagraph(header);
    }
    this.#helpAppendable.appendTable(this.getTableDefinition(options.getOptions()));
    if (!isEmpty(footer)) {
      this.#helpAppendable.appendParagraph(footer);
    }
  }

  /**
   * Writes the table of the options, from its definition.
   *
   * @param {Object} tableDefinition the definition of the table
   */
  printOptionsFromTable(tableDefinition) {
    this.#helpAppendable.appendTable(tableDefinition);
  }

  /**
   * Writes the table of the options.
   *
   * @param {Options|Array<Option>} options the options, or the set of them
   */
  printOptions(options) {
    if (options instanceof Options) {
      this.printOptionsWithIterable(options.getOptions());
    } else {
      this.printOptionsFromTable(this.getTableDefinition([...options]));
    }
  }

  /**
   * Writes the table of the options, from an iterable of them.
   *
   * @param {Iterable<Option>} options the options
   */
  printOptionsWithIterable(options) {
    this.printOptionsFromTable(this.getTableDefinition([...options]));
  }

  /**
   * Sets the prefix of the syntax line.
   *
   * @param {string} prefix the prefix
   */
  setSyntaxPrefix(prefix) {
    this.syntaxPrefix = prefix;
  }

  /**
   * Answers the options sorted with the comparator this formatter holds.
   *
   * @param {Options|Iterable<Option>|null} options the options, or the set of them
   * @returns {Array<Option>} the sorted options
   */
  sort(options) {
    const result = [];
    if (options !== null && options !== undefined) {
      for (const option of options instanceof Options ? options.getOptions() : options) {
        result.push(option);
      }
      result.sort(this.#comparator);
    }
    return result;
  }

  /**
   * Answers the name of an argument, in the form the formatter of the options writes it.
   *
   * @param {string} argName the name of the argument
   * @returns {string} the written name
   */
  toArgName(argName) {
    return this.#optionFormatBuilder.toArgName(argName);
  }

  /**
   * Answers the options of the syntax line.
   *
   * @param {Iterable<Option>|Options} options the options
   * @returns {string} the options of the syntax line
   */
  toSyntaxOptions(options) {
    return this.toSyntaxOptionsWithLookup(options, () => null);
  }

  /**
   * Answers the options of the syntax line, with the groups of the options looked up.
   *
   * @param {Iterable<Option>|Options} options the options
   * @param {function(Option): OptionGroup} lookup the lookup of the group of an option
   * @returns {string} the options of the syntax line
   */
  toSyntaxOptionsWithLookup(options, lookup) {
    const processedGroups = [];
    const optList = this.sort(options instanceof Options ? options.getOptions() : options);
    const buff = [];
    let prefix = '';
    for (const option of optList) {
      const optionGroup = lookup(option);
      if (optionGroup !== null && optionGroup !== undefined) {
        if (!processedGroups.includes(optionGroup)) {
          processedGroups.push(optionGroup);
          buff.push(prefix, this.toSyntaxOptionsOfGroup(optionGroup));
          prefix = ' ';
        }
      } else {
        buff.push(prefix, this.#optionFormatBuilder.build(option).toSyntaxOption());
        prefix = ' ';
      }
    }
    return buff.join('');
  }

  /**
   * Answers the options of a group, for the syntax line.
   *
   * @param {OptionGroup} group the group
   * @returns {string} the options of the group
   */
  toSyntaxOptionsOfGroup(group) {
    const buff = [];
    const optList = this.sort(group.getOptions());
    let formatter = null;
    const iter = optList[Symbol.iterator]();
    let entry = iter.next();
    while (!entry.done) {
      formatter = this.#optionFormatBuilder.build(entry.value);
      buff.push(formatter.toSyntaxOptionWith(true));
      entry = iter.next();
      if (!entry.done) {
        buff.push(this.#optionGroupSeparator);
      }
    }
    if (formatter !== null) {
      return group.isRequired() ? buff.join('') : formatter.toOptional(buff.join(''));
    }
    // the group held no options
    return '';
  }

  /**
   * Answers the options of the syntax line, with the groups of the set of options.
   *
   * @param {Options} options the options
   * @returns {string} the options of the syntax line
   */
  toSyntaxOptionsOfOptions(options) {
    return this.toSyntaxOptionsWithLookup(options.getOptions(), option => options.getOptionGroup(option));
  }
}
