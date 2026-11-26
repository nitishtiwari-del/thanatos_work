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
 * The base class of the command-line parsers that flatten the arguments before they walk them.
 *
 * @deprecated since 1.3, use the {@link DefaultParser} instead.
 * @module
 */

import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/OptionFormatter.js';
import { removeElement, stripLeadingAndTrailingQuotes } from './Util.js';
import { CommandLine } from './CommandLine.js';
import { RuntimeException } from '../java/errors.js';
import { MissingArgumentException } from './MissingArgumentException.js';
import { MissingOptionException } from './MissingOptionException.js';
import { UnrecognizedOptionException } from './UnrecognizedOptionException.js';

/**
 * Compares a string with a literal ignoring case, as {@code String.equalsIgnoreCase} does, which answers false for a
 * null argument.
 *
 * @param {string} literal the literal to compare with.
 * @param {?string} value the value to compare, which may be null.
 * @return {boolean} whether the two are equal ignoring case.
 */
function equalsIgnoreCase(literal, value) {
    return value !== null && value.toLowerCase() === literal.toLowerCase();
}

/**
 * Walks a list of tokens back and forth, as a {@code ListIterator} does.
 */
export class TokenIterator {
    /**
     * Constructs an iterator over a list of tokens.
     *
     * @param {Array<?string>} tokens the tokens to walk.
     */
    constructor(tokens) {
        this.tokens = tokens;
        this.cursor = 0;
    }

    /**
     * Tests whether there is another token.
     *
     * @return {boolean} whether the iterator has not reached the end.
     */
    hasNext() {
        return this.cursor < this.tokens.length;
    }

    /**
     * Returns the next token and steps over it.
     *
     * @return {?string} the next token.
     */
    next() {
        return this.tokens[this.cursor++];
    }

    /** Steps back over the token the iterator last returned. */
    previous() {
        this.cursor--;
    }

    /**
     * Returns the tokens that are left and steps to the end.
     *
     * @return {Array<?string>} the remaining tokens.
     */
    remaining() {
        const rest = this.tokens.slice(this.cursor);
        this.cursor = this.tokens.length;
        return rest;
    }
}

/**
 * The base class of the parsers that flatten their arguments first.
 */
export class Parser {
    /** Constructs a new instance. */
    constructor() {
        this.cmd = null;
        this.optionsHeld = null;
        this.requiredOptions = null;
    }

    /**
     * Throws a {@link MissingOptionException} if all of the required options are not present.
     *
     * @throws {MissingOptionException} if any of the required Options are not present.
     */
    checkRequiredOptions() {
        if (this.getRequiredOptions().length > 0) {
            throw new MissingOptionException(this.getRequiredOptions());
        }
    }

    /**
     * Subclasses must implement this method to reduce the {@code arguments} list to the tokens the parser walks.
     *
     * @param {import('./Options.js').Options} opts The Options to parse the arguments by.
     * @param {string[]} arguments_ The arguments that have to be flattened.
     * @param {boolean} stopAtNonOption specifies whether to stop flattening when a non option is found.
     * @return {Array<?string>} a String array of the flattened arguments.
     */
    flatten(opts, arguments_, stopAtNonOption) {
        void opts;
        void arguments_;
        void stopAtNonOption;
        throw new Error('flatten must be implemented by a subclass');
    }

    /**
     * Gets the options of this parser.
     *
     * @return {import('./Options.js').Options} the options.
     */
    getOptions() {
        return this.optionsHeld;
    }

    /**
     * Gets the required options that have not been seen yet.
     *
     * @return {Array<*>} the required options and option groups.
     */
    getRequiredOptions() {
        return this.requiredOptions;
    }

    /**
     * Parses the arguments according to the specified options and properties.
     *
     * @param {import('./Options.js').Options} options the specified Options.
     * @param {?string[]} arguments_ the command line arguments.
     * @param {?import('../java/collections.js').JavaProperties} [properties] command line option name-value pairs.
     * @param {boolean} [stopAtNonOption] whether to stop at the first non-option argument.
     * @return {CommandLine} the list of atomic option and value tokens.
     * @throws {ParseException} if there are any problems encountered while parsing the command line tokens.
     */
    parse(options, arguments_, properties = null, stopAtNonOption = false) {
        if (typeof properties === 'boolean') {
            return this.parse(options, arguments_, null, properties);
        }
        options.helpOptions().forEach(option => option.clearValues());
        options.getOptionGroups().forEach(optionGroup => optionGroup.setSelected(null));
        this.setOptions(options);
        this.cmd = CommandLine.builder().get();
        let eatTheRest = false;
        const iterator = new TokenIterator(this.flatten(this.getOptions(),
            arguments_ === null ? [] : arguments_, stopAtNonOption));
        while (iterator.hasNext()) {
            const token = iterator.next();
            if (token !== null) {
                if (DEFAULT_LONG_OPT_PREFIX === token) {
                    eatTheRest = true;
                } else if (DEFAULT_OPT_PREFIX === token) {
                    if (stopAtNonOption) {
                        eatTheRest = true;
                    } else {
                        this.cmd.addArg(token);
                    }
                } else if (token.startsWith(DEFAULT_OPT_PREFIX)) {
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
                    iterator.remaining().forEach(str => {
                        if (DEFAULT_LONG_OPT_PREFIX !== str) {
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
     * Processes the argument values for the specified Option.
     *
     * @param {import('./Option.js').Option} opt The current Option.
     * @param {TokenIterator} iter The iterator over the flattened command line Options.
     * @throws {ParseException} if an argument value is required and it has not been found.
     */
    processArgs(opt, iter) {
        while (iter.hasNext()) {
            const str = iter.next();
            if (this.getOptions().hasOption(str) && str.startsWith(DEFAULT_OPT_PREFIX)) {
                iter.previous();
                break;
            }
            try {
                opt.processValue(stripLeadingAndTrailingQuotes(str));
            } catch (error) {
                if (!(error instanceof RuntimeException)) {
                    throw error;
                }
                iter.previous();
                break;
            }
        }
        if (opt.isValuesEmpty() && !opt.hasOptionalArg()) {
            throw new MissingArgumentException(opt);
        }
    }

    /**
     * Processes the Option specified by {@code arg}.
     *
     * @param {string} arg The String value representing an Option.
     * @param {TokenIterator} iter The iterator over the flattened command line arguments.
     * @throws {ParseException} if {@code arg} does not represent an Option.
     */
    processOption(arg, iter) {
        if (!this.getOptions().hasOption(arg)) {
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
     * Sets the values of Options using the values in {@code properties}.
     *
     * @param {?import('../java/collections.js').JavaProperties} properties The value properties to be processed.
     * @throws {ParseException} if there are any problems encountered while processing the properties.
     */
    processProperties(properties) {
        if (properties === null) {
            return;
        }
        for (const option of properties.propertyNames()) {
            const opt = this.optionsHeld.getOption(option);
            if (opt === null) {
                throw new UnrecognizedOptionException("Default option wasn't defined", option);
            }
            const optionGroup = this.optionsHeld.getOptionGroup(opt);
            const selected = optionGroup !== null && optionGroup.isSelected();
            if (!this.cmd.hasOption(option) && !selected) {
                const value = properties.getProperty(option);
                if (opt.hasArg()) {
                    if (opt.isValuesEmpty()) {
                        try {
                            opt.processValue(value);
                        } catch (error) {
                            if (!(error instanceof RuntimeException)) {
                                throw error;
                            }
                        }
                    }
                } else if (!equalsIgnoreCase('yes', value) && !equalsIgnoreCase('true', value)
                        && !equalsIgnoreCase('1', value)) {
                    continue;
                }
                this.cmd.addOption(opt);
                this.updateRequiredOptions(opt);
            }
        }
    }

    /**
     * Sets the options of this parser and the required options it starts with.
     *
     * @param {import('./Options.js').Options} options the options.
     */
    setOptions(options) {
        this.optionsHeld = options;
        this.requiredOptions = [...options.getRequiredOptions()];
    }

    /**
     * Removes the option or its group from the list of expected elements.
     *
     * @param {import('./Option.js').Option} opt the option that was found.
     * @throws {ParseException} if the option belongs to a group of which another option was selected.
     */
    updateRequiredOptions(opt) {
        if (opt.isRequired()) {
            removeElement(this.getRequiredOptions(), opt.getKey());
        }
        if (this.getOptions().getOptionGroup(opt) !== null) {
            const optionGroup = this.getOptions().getOptionGroup(opt);
            if (optionGroup.isRequired()) {
                removeElement(this.getRequiredOptions(), optionGroup);
            }
            optionGroup.setSelected(opt);
        }
    }
}
