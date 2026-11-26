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
 * A group of mutually exclusive options.
 */

import { AlreadySelectedException } from './exceptions.js';
import { SP } from './Util.js';

/** The prefix of a long option as text renders it. */
export const DEFAULT_LONG_OPT_PREFIX = '--';
/** The prefix of an option as text renders it. */
export const DEFAULT_OPT_PREFIX = '-';

/**
 * A group of mutually exclusive options, which is required or optional, and of which one option may be selected.
 */
export class OptionGroup {
  #optionMap = new Map();
  #selected;
  #required = false;

  /**
   * Adds the option to this group, under its key.
   *
   * @param {import('./Option.js').Option} option the option to add to this group
   * @returns {OptionGroup} this option group with the option added
   */
  addOption(option) {
    this.#optionMap.set(option.getKey(), option);
    return this;
  }

  /** The names of the options in this group. */
  getNames() {
    return [...this.#optionMap.keys()];
  }

  /** The options in this group. */
  getOptions() {
    return [...this.#optionMap.values()];
  }

  /** The selected option name. */
  getSelected() {
    return this.#selected;
  }

  /** Whether this option group is required. */
  isRequired() {
    return this.#required;
  }

  /** Whether an option is selected. */
  isSelected() {
    return this.#selected !== null && this.#selected !== undefined;
  }

  /** Sets whether this group is required. */
  setRequired(required) {
    this.#required = required;
  }

  /**
   * Sets the selected option of this group to the option, or resets it when the option is null.
   *
   * @param {import('./Option.js').Option|null} option the option that is selected
   * @throws {AlreadySelectedException} when an option from this group has already been selected
   */
  setSelected(option) {
    if (option === null) {
      // reset the option previously selected
      this.#selected = null;
      return;
    }
    // if no option has already been selected or the same option is being reselected then set the selected member
    if (this.#selected !== null && this.#selected !== undefined && this.#selected !== option.getKey()) {
      throw new AlreadySelectedException(this, option);
    }
    this.#selected = option.getKey();
  }

  /** The stringified representation of this group. */
  toString() {
    let buff = '[';
    const options = this.getOptions();
    options.forEach((option, index) => {
      if (option.getOpt() !== null) {
        buff += `${DEFAULT_OPT_PREFIX}${option.getOpt()}`;
      } else {
        buff += `${DEFAULT_LONG_OPT_PREFIX}${option.getLongOpt()}`;
      }
      if (option.getDescription() !== null) {
        buff += SP + option.getDescription();
      }
      if (index < options.length - 1) {
        buff += ', ';
      }
    });
    return `${buff}]`;
  }
}
