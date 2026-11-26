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
 * The main entry-point into the library: a collection of Option objects which
 * describe the possible options for a command-line. The port of
 * org.apache.commons.cli.Options.
 */

import { Option } from './option.js';
import { stripLeadingHyphens } from './util.js';
import { IllegalArgumentException } from '../java/errors.js';
import { NullPointerException } from '../java/errors.js';
import { equals as objectsEqual } from '../java/objects.js';

/**
 * Main entry-point into the library. Options represents a collection of Option
 * objects, which describe the possible options for a command-line. It may
 * flexibly parse long and short options, with or without values.
 */
export class Options {
    constructor() {
        /** A map of the options with the short key. */
        this.shortOpts = new Map();
        /** A map of the options with the long key. */
        this.longOpts = new Map();
        /**
         * The required options. This can contain either a String (addOption)
         * or an OptionGroup (addOptionGroup).
         */
        this.requiredOpts = [];
        /** A map of the option groups, by option key. */
        this.optionGroups = new Map();
    }

    /**
     * Adds an option instance, or an option with the parameter lists of the
     * overloads addOption(String, String), addOption(String, boolean, String)
     * and addOption(String, String, boolean, String).
     * @param {Object|?string} option the Option to add, or the short name
     * @param {string|boolean} [longOptOrHasArg] the long name, or the argument flag
     * @param {boolean|string} [hasArgOrDescription] the argument flag, or the description
     * @param {?string} [description] the description
     * @returns {Options} the resulting Options instance
     */
    addOption(option, longOptOrHasArg, hasArgOrDescription, description) {
        if (option instanceof Option) {
            const key = option.getKey();
            // add it to the long option list
            if (option.hasLongOpt()) {
                this.longOpts.set(option.getLongOpt(), option);
            }
            // if the option is required add it to the required list
            if (option.isRequired()) {
                if (this.requiredOpts.includes(key)) {
                    this.requiredOpts.splice(this.requiredOpts.indexOf(key), 1);
                }
                this.requiredOpts.push(key);
            }
            this.shortOpts.set(key, option);
            return this;
        }
        if (typeof longOptOrHasArg === 'boolean') {
            // addOption(String, boolean, String)
            this.addOption(new Option(option, null, longOptOrHasArg, hasArgOrDescription));
        } else if (typeof hasArgOrDescription === 'boolean') {
            // addOption(String, String, boolean, String)
            this.addOption(new Option(option, longOptOrHasArg, hasArgOrDescription, description));
        } else {
            // addOption(String, String)
            this.addOption(new Option(option, longOptOrHasArg));
        }
        return this;
    }

    /**
     * Adds the specified option group. An Option cannot be required if it is in
     * an OptionGroup, either the group is required or nothing is required: the
     * options in the given group are set to optional.
     * @param {Object} optionGroup the OptionGroup that is to be added
     * @returns {Options} the resulting Options instance
     */
    addOptionGroup(optionGroup) {
        if (optionGroup.isRequired()) {
            this.requiredOpts.push(optionGroup);
        }
        for (const option of optionGroup.getOptions()) {
            // an Option cannot be required if it is in an OptionGroup, either
            // the group is required or nothing is required
            option.setRequired(false);
            const key = option.getKey();
            removeFirst(this.requiredOpts, key);
            this.addOption(option);
            this.optionGroups.set(key, optionGroup);
        }
        return this;
    }

    /**
     * Adds options to this option. If any Option in the given options already
     * exists in this Options an IllegalArgumentException is thrown.
     * @param {Options} options the options to add
     * @returns {Options} the resulting Options instance
     */
    addOptions(options) {
        for (const opt of options.getOptions()) {
            if (this.hasOption(opt.getKey())) {
                throw new IllegalArgumentException(`Duplicate key: ${opt.getKey()}`);
            }
            this.addOption(opt);
        }
        for (const group of options.getOptionGroups()) {
            this.addOptionGroup(group);
        }
        return this;
    }

    /**
     * Adds an option that contains a short-name and a long-name and that is
     * set as required.
     * @param {?string} opt the short single-character name of the option
     * @param {?string} longOpt the long multi-character name of the option
     * @param {boolean} hasArg whether an argument is required after this option
     * @param {?string} description the self-documenting description
     * @returns {Options} the resulting Options instance
     */
    addRequiredOption(opt, longOpt, hasArg, description) {
        const option = new Option(opt, longOpt, hasArg, description);
        option.setRequired(true);
        this.addOption(option);
        return this;
    }

    /**
     * Gets the options with a long name starting with the name specified.
     * @param {?string} opt the partial name of the option
     * @returns {string[]} the options matching the partial name specified
     */
    getMatchingOptions(opt) {
        const clean = stripLeadingHyphens(opt);
        const matchingOpts = [];
        // for a perfect match return the single option only
        if (this.longOpts.has(clean)) {
            return [clean];
        }
        for (const longOpt of this.longOpts.keys()) {
            if (clean === null || clean === undefined) {
                // String.startsWith(null) throws
                throw new NullPointerException(null);
            }
            if (longOpt.startsWith(clean)) {
                matchingOpts.push(longOpt);
            }
        }
        return matchingOpts;
    }

    /**
     * Gets the Option matching the long or short name specified. The leading
     * hyphens in the name are ignored (up to 2).
     * @param {?string} opt the short or long name of the Option
     * @returns {?Object} the option represented by opt
     */
    getOption(opt) {
        const clean = stripLeadingHyphens(opt);
        const option = this.shortOpts.get(clean) !== undefined ? this.shortOpts.get(clean) : null;
        if (option !== null) {
            return option;
        }
        const longOption = this.longOpts.get(clean);
        return longOption !== undefined ? longOption : null;
    }

    /**
     * Gets the OptionGroup the given option belongs to.
     * @param {Object} option the option whose OptionGroup is being queried
     * @returns {?Object} the OptionGroup if the option is part of one
     */
    getOptionGroup(option) {
        const group = this.optionGroups.get(option.getKey());
        return group !== undefined ? group : null;
    }

    /**
     * Gets the OptionGroups that are members of this Options instance, each
     * group once, in the order their first member was added.
     * @returns {Object[]} a collection of OptionGroup instances
     */
    getOptionGroups() {
        // The optionGroups map has duplicates in its values. The original uses
        // a HashSet to filter them out; the identity of the groups gives their
        // iteration order, which nothing observable depends on, so they are
        // kept in first-mention order here.
        const groups = [];
        for (const group of this.optionGroups.values()) {
            if (!groups.some((g) => g === group)) {
                groups.push(group);
            }
        }
        return groups;
    }

    /**
     * Gets a list of the options in this set, in declaration order.
     * @returns {Object[]} the Option objects in this descriptor
     */
    getOptions() {
        return [...this.helpOptions()];
    }

    /**
     * Gets the required options: strings for simple options and OptionGroups
     * for required option groups.
     * @returns {Array} the required options
     */
    getRequiredOptions() {
        return [...this.requiredOpts];
    }

    /**
     * Tests whether the named Option is a member of this Options by long name.
     * @param {?string} opt the long name of the Option
     * @returns {boolean} true if the named Option is a member of this Options
     */
    hasLongOption(opt) {
        const clean = stripLeadingHyphens(opt);
        return this.longOpts.has(clean);
    }

    /**
     * Tests whether the named Option is a member of this Options.
     * @param {?string} opt the short or long name of the Option
     * @returns {boolean} true if the named Option is a member of this Options
     */
    hasOption(opt) {
        const clean = stripLeadingHyphens(opt);
        return this.shortOpts.has(clean) || this.longOpts.has(clean);
    }

    /**
     * Tests whether the named Option is a member of this Options by short name.
     * @param {?string} opt the short name of the Option
     * @returns {boolean} true if the named Option is a member of this Options
     */
    hasShortOption(opt) {
        const clean = stripLeadingHyphens(opt);
        return this.shortOpts.has(clean);
    }

    /**
     * Returns the Options for use by the HelpFormatter.
     * @returns {Object[]} the list of Options
     */
    helpOptions() {
        return [...this.shortOpts.values()];
    }

    /**
     * Dump state, suitable for debugging.
     * @returns {string} the stringified form of this object
     */
    toString() {
        let buf = '[ Options: [ short ';
        buf += mapToString(this.shortOpts);
        buf += ' ] [ long ';
        buf += mapToString(this.longOpts);
        buf += ' ]';
        return buf;
    }
}

/**
 * Renders a map the way AbstractMap.toString does.
 * @param {Map} map the map
 * @returns {string} the text
 */
function mapToString(map) {
    const parts = [];
    for (const [key, value] of map) {
        parts.push(`${key}=${value}`);
    }
    return `{${parts.join(', ')}}`;
}

/**
 * Removes the first element equal to the given one, the way List.remove does:
 * the given value's equals decides.
 */
function removeFirst(list, value) {
    const index = list.findIndex((e) => objectsEqual(value, e));
    if (index !== -1) {
        list.splice(index, 1);
    }
}
