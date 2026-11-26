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
 * The collection of the options that describe the possible options of a command line, which is the main entry point
 * into the library.
 */

import { Option } from './Option.js';
import { IllegalArgumentException } from '../../../../internal/java/exceptions.js';
import { stripLeadingHyphens } from './Util.js';

/**
 * The collection of the options of a command line: the options by their short and long keys, the required ones and the
 * groups they belong to.
 */
export class Options {
  #shortOpts = new Map();
  #longOpts = new Map();
  #requiredOpts = [];
  #optionGroups = new Map();

  /**
   * Adds an option instance.
   *
   * @param {Option} opt the option that is to be added
   * @returns {Options} the resulting options instance
   */
  addOption(optOrShort, longOptOrHasArgOrDescription, hasArgOrDescription, description) {
    if (optOrShort instanceof Option) {
      const opt = optOrShort;
      const key = opt.getKey();
      // add it to the long option list
      if (opt.hasLongOpt()) {
        this.#longOpts.set(opt.getLongOpt(), opt);
      }
      // if the option is required add it to the required list
      if (opt.isRequired()) {
        const index = this.#requiredOpts.indexOf(key);
        if (index !== -1) {
          this.#requiredOpts.splice(index, 1);
        }
        this.#requiredOpts.push(key);
      }
      this.#shortOpts.set(key, opt);
      return this;
    }
    // The overloads that construct the option from its names.
    switch (arguments.length) {
      case 2:
        // addOption(String opt, String description)
        this.addOption(new Option(optOrShort, null, false, longOptOrHasArgOrDescription));
        return this;
      case 3:
        // addOption(String opt, boolean hasArg, String description)
        this.addOption(new Option(optOrShort, null, longOptOrHasArgOrDescription, hasArgOrDescription));
        return this;
      default:
        // addOption(String opt, String longOpt, boolean hasArg, String description)
        this.addOption(new Option(optOrShort, longOptOrHasArgOrDescription, hasArgOrDescription, description));
        return this;
    }
  }

  /**
   * Adds the option group. An option cannot be required if it is in an option group, either the group is required or
   * nothing is required, so the options of the group are set to optional.
   *
   * @param {import('./OptionGroup.js').OptionGroup} optionGroup the option group that is to be added
   * @returns {Options} the resulting options instance
   */
  addOptionGroup(optionGroup) {
    if (optionGroup.isRequired()) {
      this.#requiredOpts.push(optionGroup);
    }
    optionGroup.getOptions().forEach(option => {
      // an option cannot be required if it is in an option group, either the group is required or nothing is required
      option.setRequired(false);
      const key = option.getKey();
      const index = this.#requiredOpts.indexOf(key);
      if (index !== -1) {
        this.#requiredOpts.splice(index, 1);
      }
      this.addOption(option);
      this.#optionGroups.set(key, optionGroup);
    });
    return this;
  }

  /**
   * Adds the options of another collection of options to this one.
   *
   * @param {Options} options the options to add
   * @returns {Options} the resulting options instance
   * @throws {IllegalArgumentException} when an option in the other options already exists in this one
   */
  addOptions(options) {
    options.getOptions().forEach(opt => {
      if (this.hasOption(opt.getKey())) {
        throw new IllegalArgumentException(`Duplicate key: ${opt.getKey()}`);
      }
      this.addOption(opt);
    });
    options.getOptionGroups().forEach(group => this.addOptionGroup(group));
    return this;
  }

  /**
   * Adds an option with a short and a long name that is set as required.
   *
   * @param {string} opt the short name of the option
   * @param {string} longOpt the long name of the option
   * @param {boolean} hasArg whether an argument is required after this option
   * @param {string} description the self-documenting description
   * @returns {Options} the resulting options instance
   */
  addRequiredOption(opt, longOpt, hasArg, description) {
    const option = new Option(opt, longOpt, hasArg, description);
    option.setRequired(true);
    this.addOption(option);
    return this;
  }

  /**
   * The options with a long name that starts with the name.
   *
   * @param {string} opt the partial name of the option
   * @returns {string[]} the options matching the partial name, or an empty list when none matches
   */
  getMatchingOptions(opt) {
    const clean = stripLeadingHyphens(opt);
    if (this.#longOpts.has(clean)) {
      // for a perfect match return the single option only
      return [clean];
    }
    const matchingOpts = [];
    this.#longOpts.forEach((option, longOpt) => {
      if (longOpt.startsWith(clean)) {
        matchingOpts.push(longOpt);
      }
    });
    return matchingOpts;
  }

  /**
   * The option that matches the long or short name, in which the leading hyphens are ignored.
   *
   * @param {string} opt the short or long name of the option
   * @returns {Option} the option the name represents
   */
  getOption(opt) {
    const clean = stripLeadingHyphens(opt);
    return this.#shortOpts.get(clean) ?? this.#longOpts.get(clean) ?? null;
  }

  /**
   * The option group the option belongs to.
   *
   * @param {Option} option the option whose group is being queried
   * @returns {import('./OptionGroup.js').OptionGroup|null} the group the option is part of, or null
   */
  getOptionGroup(option) {
    return this.#optionGroups.get(option.getKey()) ?? null;
  }

  /**
   * The option groups that are members of this instance, without the duplicates the keys map holds.
   *
   * @returns {Array} the option groups
   */
  getOptionGroups() {
    return [...new Set(this.#optionGroups.values())];
  }

  /** The options in this set, in the order they were added under their short keys. */
  getOptions() {
    return [...this.#shortOpts.values()];
  }

  /** The required options, which are the keys of the options and the groups that are required. */
  getRequiredOptions() {
    return [...this.#requiredOpts];
  }

  /**
   * Tests whether the named option is a member of this options by its long name.
   *
   * @param {string} opt the long name of the option
   * @returns {boolean} whether the named option is a member
   */
  hasLongOption(opt) {
    return this.#longOpts.has(stripLeadingHyphens(opt));
  }

  /**
   * Tests whether the named option is a member of this options.
   *
   * @param {string} opt the short or long name of the option
   * @returns {boolean} whether the named option is a member
   */
  hasOption(opt) {
    const clean = stripLeadingHyphens(opt);
    return this.#shortOpts.has(clean) || this.#longOpts.has(clean);
  }

  /**
   * Tests whether the named option is a member of this options by its short name.
   *
   * @param {string} opt the short name of the option
   * @returns {boolean} whether the named option is a member
   */
  hasShortOption(opt) {
    return this.#shortOpts.has(stripLeadingHyphens(opt));
  }

  /** The options for use by the help formatter. */
  helpOptions() {
    return [...this.#shortOpts.values()];
  }

  /** The stringified form of this object, as the Java class writes it. */
  toString() {
    return `[ Options: [ short ${mapToString(this.#shortOpts)} ] [ long ${mapToString(this.#longOpts)} ]`;
  }
}

/**
 * The string a Java map gives, the entries as {@code key=value} between braces, as {@code AbstractMap.toString} writes
 * them.
 */
function mapToString(map) {
  const entries = [...map.entries()].map(([key, value]) => `${key}=${value}`);
  return `{${entries.join(', ')}}`;
}
