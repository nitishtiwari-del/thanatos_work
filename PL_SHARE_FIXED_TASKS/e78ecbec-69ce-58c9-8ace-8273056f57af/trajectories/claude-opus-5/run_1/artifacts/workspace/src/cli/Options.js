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
 * Main entry-point into the library.
 *
 * <p>
 * Options represents a collection of {@link Option} objects, which describe the possible options for a command-line.
 * </p>
 *
 * @module
 */

import { removeElement, stripLeadingHyphens } from './Util.js';
import { IllegalArgumentException, nullPointer } from '../java/errors.js';
import { Option } from './Option.js';

/**
 * Prints a map of options as {@code AbstractMap.toString} does.
 *
 * @param {Map<string, Option>} map the map to print.
 * @return {string} the printed map.
 */
function mapToString(map) {
    return `{${[...map.entries()].map(([key, option]) => `${key}=${option}`).join(', ')}}`;
}

/**
 * A collection of {@link Option} objects.
 */
export class Options {
    /** Constructs a new instance. */
    constructor() {
        this.shortOpts = new Map();
        this.longOpts = new Map();
        this.requiredOpts = [];
        this.optionGroups = new Map();
    }

    /**
     * Adds an option, either an {@link Option} instance or the short name, long name, argument flag and description
     * of one.
     *
     * @param {...*} args the option, or the arguments of one of the {@code addOption} overloads.
     * @return {Options} this.
     */
    addOption(...args) {
        if (args.length > 1) {
            return this.addOption(new Option(...args));
        }
        const option = args[0];
        const key = option.getKey();
        if (option.hasLongOpt()) {
            this.longOpts.set(option.getLongOpt(), option);
        }
        if (option.isRequired()) {
            removeElement(this.requiredOpts, key);
            this.requiredOpts.push(key);
        }
        this.shortOpts.set(key, option);
        return this;
    }

    /**
     * Adds an option group, whose options are no longer required on their own.
     *
     * @param {import('./OptionGroup.js').OptionGroup} optionGroup the OptionGroup that is required.
     * @return {Options} this.
     */
    addOptionGroup(optionGroup) {
        if (optionGroup.isRequired()) {
            this.requiredOpts.push(optionGroup);
        }
        optionGroup.getOptions().forEach(option => {
            option.setRequired(false);
            const key = option.getKey();
            removeElement(this.requiredOpts, key);
            this.addOption(option);
            this.optionGroups.set(key, optionGroup);
        });
        return this;
    }

    /**
     * Adds the options of another instance, which may not hold any of the options of this one.
     *
     * @param {Options} options the options to add.
     * @return {Options} this.
     */
    addOptions(options) {
        options.getOptions().forEach(option => {
            if (this.hasOption(option.getKey())) {
                throw new IllegalArgumentException(`Duplicate key: ${option.getKey()}`);
            }
            this.addOption(option);
        });
        options.getOptionGroups().forEach(group => this.addOptionGroup(group));
        return this;
    }

    /**
     * Adds an option that is required.
     *
     * @param {?string} opt the short name of the Option.
     * @param {?string} longOpt the long name of the Option.
     * @param {boolean} hasArg whether the Option takes an argument.
     * @param {?string} description the description of the Option.
     * @return {Options} this.
     */
    addRequiredOption(opt, longOpt, hasArg, description) {
        const option = new Option(opt, longOpt, hasArg, description);
        option.setRequired(true);
        this.addOption(option);
        return this;
    }

    /**
     * Gets the options with a long name starting with the name specified.
     *
     * @param {?string} opt the partial name of the option.
     * @return {string[]} the options matching the partial name specified, or an empty list if none matches.
     */
    getMatchingOptions(opt) {
        const clean = stripLeadingHyphens(opt);
        if (this.longOpts.has(clean)) {
            return [clean];
        }
        const matchingOpts = [];
        this.longOpts.forEach((option, longOpt) => {
            if (clean === null) {
                nullPointer();
            }
            if (longOpt.startsWith(clean)) {
                matchingOpts.push(longOpt);
            }
        });
        return matchingOpts;
    }

    /**
     * Gets the {@link Option} matching the long or short name specified.
     *
     * @param {?string} opt short or long name of the {@link Option}.
     * @return {?Option} the option represented by opt.
     */
    getOption(opt) {
        const clean = stripLeadingHyphens(opt);
        const option = this.shortOpts.get(clean);
        return option === undefined ? this.longOpts.get(clean) ?? null : option;
    }

    /**
     * Gets the OptionGroup the {@code option} belongs to.
     *
     * @param {Option} option the option whose OptionGroup is requested.
     * @return {?import('./OptionGroup.js').OptionGroup} the OptionGroup, or null if the option is not in one.
     */
    getOptionGroup(option) {
        return this.optionGroups.get(option.getKey()) ?? null;
    }

    /**
     * Gets the option groups, each one once.
     *
     * <p>
     * Java holds them in a hash set, so the order of more than one group is the order of their identity hash codes,
     * which this port does not try to reproduce.
     * </p>
     *
     * @return {Array<import('./OptionGroup.js').OptionGroup>} the option groups.
     */
    getOptionGroups() {
        return [...new Set(this.optionGroups.values())];
    }

    /**
     * Gets a read-only list of options in this set.
     *
     * @return {Option[]} read-only Collection of {@link Option} objects in this descriptor.
     */
    getOptions() {
        return this.helpOptions();
    }

    /**
     * Gets the required options and option groups.
     *
     * @return {Array<*>} the required options and option groups.
     */
    getRequiredOptions() {
        return this.requiredOpts;
    }

    /**
     * Tests whether the named {@link Option} is a member of this {@link Options}.
     *
     * @param {?string} opt long name of the {@link Option}.
     * @return {boolean} whether the named {@link Option} is a member of this {@link Options}.
     */
    hasLongOption(opt) {
        return this.longOpts.has(stripLeadingHyphens(opt));
    }

    /**
     * Tests whether the named {@link Option} is a member of this {@link Options}.
     *
     * @param {?string} opt short or long name of the {@link Option}.
     * @return {boolean} whether the named {@link Option} is a member of this {@link Options}.
     */
    hasOption(opt) {
        const clean = stripLeadingHyphens(opt);
        return this.shortOpts.has(clean) || this.longOpts.has(clean);
    }

    /**
     * Tests whether the named {@link Option} is a member of this {@link Options}.
     *
     * @param {?string} opt short name of the {@link Option}.
     * @return {boolean} whether the named {@link Option} is a member of this {@link Options}.
     */
    hasShortOption(opt) {
        return this.shortOpts.has(stripLeadingHyphens(opt));
    }

    /**
     * Returns the Options for use by the HelpFormatter.
     *
     * @return {Option[]} the List of Options.
     */
    helpOptions() {
        return [...this.shortOpts.values()];
    }

    /**
     * Prints the options, short ones and long ones apart.
     *
     * @return {string} the printed options.
     */
    toString() {
        return `[ Options: [ short ${mapToString(this.shortOpts)} ] [ long ${mapToString(this.longOpts)} ]`;
    }
}
