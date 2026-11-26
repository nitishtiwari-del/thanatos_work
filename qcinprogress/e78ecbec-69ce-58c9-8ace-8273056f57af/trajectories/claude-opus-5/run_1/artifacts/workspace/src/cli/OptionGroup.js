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
 * A group of mutually exclusive options.
 *
 * @module
 */

import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/OptionFormatter.js';
import { AlreadySelectedException } from './AlreadySelectedException.js';
import { SP } from './Char.js';

/**
 * A group of mutually exclusive options.
 */
export class OptionGroup {
    /** Constructs a new instance. */
    constructor() {
        this.optionMap = new Map();
        this.selected = null;
        this.required = false;
    }

    /**
     * Adds the specified {@code Option} to this group.
     *
     * @param {import('./Option.js').Option} option the option to add to this group.
     * @return {OptionGroup} this option group with the option added.
     */
    addOption(option) {
        this.optionMap.set(option.getKey(), option);
        return this;
    }

    /**
     * Gets the names of the options in this group as a collection.
     *
     * @return {string[]} the names of the options in this group as a collection.
     */
    getNames() {
        return [...this.optionMap.keys()];
    }

    /**
     * Gets the options in this group as a collection.
     *
     * @return {Array<import('./Option.js').Option>} the options in this group as a collection.
     */
    getOptions() {
        return [...this.optionMap.values()];
    }

    /**
     * Gets the selected option name.
     *
     * @return {?string} the selected option name.
     */
    getSelected() {
        return this.selected;
    }

    /**
     * Tests whether this option group is required.
     *
     * @return {boolean} whether this option group is required.
     */
    isRequired() {
        return this.required;
    }

    /**
     * Tests whether an option of this group has been selected.
     *
     * @return {boolean} whether an option of this group has been selected.
     */
    isSelected() {
        return this.selected !== null;
    }

    /**
     * Sets whether this group is required.
     *
     * @param {boolean} required whether this group is required.
     */
    setRequired(required) {
        this.required = required;
    }

    /**
     * Sets the selected option of this group to {@code option}.
     *
     * @param {?import('./Option.js').Option} option the option that is selected.
     * @throws {AlreadySelectedException} if an option from this group has already been selected.
     */
    setSelected(option) {
        if (option === null) {
            this.selected = null;
            return;
        }
        if (this.selected !== null && this.selected !== option.getKey()) {
            throw new AlreadySelectedException(this, option);
        }
        this.selected = option.getKey();
    }

    /**
     * Prints the group, naming every option in it.
     *
     * @return {string} the printed group.
     */
    toString() {
        const parts = this.getOptions().map(option => {
            let text = option.getOpt() !== null
                ? `${DEFAULT_OPT_PREFIX}${option.getOpt()}`
                : `${DEFAULT_LONG_OPT_PREFIX}${option.getLongOpt()}`;
            if (option.getDescription() !== null) {
                text += `${SP}${option.getDescription()}`;
            }
            return text;
        });
        return `[${parts.join(', ')}]`;
    }
}
