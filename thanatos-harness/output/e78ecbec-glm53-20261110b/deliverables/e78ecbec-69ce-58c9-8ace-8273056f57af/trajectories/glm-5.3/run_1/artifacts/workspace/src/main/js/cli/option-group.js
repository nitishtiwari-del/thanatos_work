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
 * A group of mutually exclusive options, the port of
 * org.apache.commons.cli.OptionGroup.
 */

import { SP } from './char.js';
import { AlreadySelectedException } from './parse-exception.js';
import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/option-formatter.js';

/**
 * A group of mutually exclusive options. The options are kept in the order
 * they were added, the way the original's LinkedHashMap does.
 */
export class OptionGroup {
    constructor() {
        /**
         * Maps option names to options where the keys are option name and the
         * values are the options.
         */
        this.optionMap = new Map();
        /** The name of the selected option. */
        this.selected = null;
        /** Specifies whether this group is required. */
        this.required = false;
    }

    /**
     * Adds the given Option to this group.
     * @param {Object} option the option to add to this group
     * @returns {OptionGroup} this option group with the option added
     */
    addOption(option) {
        this.optionMap.set(option.getKey(), option);
        return this;
    }

    /**
     * Gets the names of the options in this group.
     * @returns {string[]} the names of the options in this group
     */
    getNames() {
        // the key set is the collection of names
        return [...this.optionMap.keys()];
    }

    /**
     * Gets the options in this group.
     * @returns {Object[]} the options in this group
     */
    getOptions() {
        // the values are the collection of options
        return [...this.optionMap.values()];
    }

    /**
     * Gets the selected option name. If the selected option is deprecated no
     * warning is logged.
     * @returns {?string} the selected option name
     */
    getSelected() {
        return this.selected;
    }

    /**
     * Tests whether this option group is required.
     * @returns {boolean} whether this option group is required
     */
    isRequired() {
        return this.required;
    }

    /**
     * Tests whether an option is selected. If an option is selected and is
     * deprecated no warning is logged.
     * @returns {boolean} whether an option is selected
     */
    isSelected() {
        return this.selected !== null;
    }

    /**
     * Sets whether this group is required.
     * @param {boolean} required whether this group is required
     */
    setRequired(required) {
        this.required = required;
    }

    /**
     * Sets the selected option of this group to the key of the given option, or
     * resets the selection when the option is null. If the selected option is
     * deprecated no warning is logged.
     * @param {?Object} option the option that is selected
     * @throws {AlreadySelectedException} when an option from this group has
     *         already been selected
     */
    setSelected(option) {
        if (option === null || option === undefined) {
            // reset the option previously selected
            this.selected = null;
            return;
        }
        // if no option has already been selected or the same option is being
        // reselected then set the selected member variable
        if (this.selected !== null && this.selected !== option.getKey()) {
            throw new AlreadySelectedException(this, option);
        }
        this.selected = option.getKey();
    }

    /**
     * Returns the stringified version of this OptionGroup.
     * @returns {string} the stringified representation of this group
     */
    toString() {
        let buff = '[';
        const options = this.getOptions();
        for (let i = 0; i < options.length; i++) {
            const option = options[i];
            if (option.getOpt() !== null && option.getOpt() !== undefined) {
                buff += DEFAULT_OPT_PREFIX;
                buff += option.getOpt();
            } else {
                buff += DEFAULT_LONG_OPT_PREFIX;
                buff += option.getLongOpt();
            }
            if (option.getDescription() !== null && option.getDescription() !== undefined) {
                buff += SP;
                buff += option.getDescription();
            }
            if (i < options.length - 1) {
                buff += ', ';
            }
        }
        buff += ']';
        return buff;
    }
}
