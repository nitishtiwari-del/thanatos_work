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
 * The deprecated Parser the PosixParser, GnuParser and BasicParser build on,
 * the port of org.apache.commons.cli.Parser: the arguments are flattened into
 * atomic tokens first, then each token is processed.
 */

import { CommandLine, builder } from './command-line.js';
import { AmbiguousOptionException, MissingArgumentException, MissingOptionException,
    UnrecognizedOptionException, AlreadySelectedException } from './parse-exception.js';
import { Option } from './option.js';
import { Options } from './options.js';
import { stripLeadingHyphens, stripLeadingAndTrailingQuotes, equalsIgnoreCase, EMPTY_STRING_ARRAY } from './util.js';
import { EQUAL } from './char.js';
import { JavaError } from '../java/errors.js';
import { equals as objectsEqual } from '../java/objects.js';
import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/option-formatter.js';

/**
 * An iterator over a token list with the previous() a ListIterator has.
 */
class TokenIterator {
    /**
     * @param {string[]} tokens the tokens
     */
    constructor(tokens) {
        this.tokens = tokens;
        this.index = 0;
    }

    /**
     * @returns {boolean} whether another token follows
     */
    hasNext() {
        return this.index < this.tokens.length;
    }

    /**
     * @returns {string} the next token
     */
    next() {
        return this.tokens[this.index++];
    }

    /**
     * @returns {string} the token the last next() gave again
     */
    previous() {
        this.index--;
        return this.tokens[this.index];
    }

    /**
     * Calls the consumer for every remaining token.
     * @param {Function} consumer the consumer
     */
    forEachRemaining(consumer) {
        while (this.index < this.tokens.length) {
            consumer(this.tokens[this.index++]);
        }
    }
}

/**
 * The base class of the deprecated parsers.
 */
export class Parser {
    /**
     * Constructs a new instance.
     */
    constructor() {
        /** CommandLine instance */
        this.cmd = null;
        /** Current Options */
        this.options = null;
        /** List of required options strings */
        this.requiredOptions = [];
    }

    /**
     * Throws a MissingOptionException if all of the required options are not
     * present.
     */
    checkRequiredOptions() {
        // if there are required options that have not been processed
        if (this.requiredOptions.length > 0) {
            throw new MissingOptionException(this.requiredOptions);
        }
    }

    /**
     * Subclasses must implement this method to reduce the arguments that have
     * been passed to the parse method.
     * @param {Options} opts The Options to parse the arguments by
     * @param {string[]} arguments The arguments that have to be flattened
     * @param {boolean} stopAtNonOption specifies whether to stop flattening when a non option has been encountered
     * @returns {string[]} a String array of the flattened arguments
     */
    flatten(opts, args, stopAtNonOption) {
        throw new Error('not implemented');
    }

    /**
     * Gets the options.
     * @returns {Options} the options
     */
    getOptions() {
        return this.options;
    }

    /**
     * Gets the required options.
     * @returns {Array} the required options
     */
    getRequiredOptions() {
        return this.requiredOptions;
    }

    /**
     * Parses the specified arguments based on the specified Options.
     * @param {Options} options the Options
     * @param {?string[]} arguments the arguments
     * @returns {CommandLine} the CommandLine
     */
    parse(options, args) {
        return this.parseWithPropertiesAndStop(options, args, null, false);
    }

    /**
     * Parses the specified arguments based on the specified Options.
     * @param {Options} options the Options
     * @param {?string[]} arguments the arguments
     * @param {boolean} stopAtNonOption if true an unrecognized argument stops the parsing
     * @returns {CommandLine} the CommandLine
     */
    parseWithStop(options, args, stopAtNonOption) {
        return this.parseWithPropertiesAndStop(options, args, null, stopAtNonOption);
    }

    /**
     * Parses the arguments according to the specified options and properties.
     * @param {Options} options the specified Options
     * @param {?string[]} arguments the command line arguments
     * @param {?Object} properties command line option name-value pairs
     * @returns {CommandLine} the list of atomic option and value tokens
     */
    parseWithProperties(options, args, properties) {
        return this.parseWithPropertiesAndStop(options, args, properties, false);
    }

    /**
     * Parses the arguments according to the specified options and properties.
     * @param {Options} options the specified Options
     * @param {?string[]} arguments the command line arguments
     * @param {?Object} properties command line option name-value pairs
     * @param {boolean} stopAtNonOption if true an unrecognized argument stops the parsing
     * @returns {CommandLine} the list of atomic option and value tokens
     */
    parseWithPropertiesAndStop(options, args, properties, stopAtNonOption) {
        // clear out the data in options in case it's been used before (CLI-71)
        for (const option of options.helpOptions()) {
            option.clearValues();
        }
        // clear the data from the groups
        for (const optionGroup of options.getOptionGroups()) {
            optionGroup.setSelected(null);
        }
        // initialize members
        this.setOptions(options);
        this.cmd = builder().get();
        let eatTheRest = false;
        const tokenList = this.flatten(this.getOptions(),
            args === null || args === undefined ? EMPTY_STRING_ARRAY : args, stopAtNonOption);
        const iterator = new TokenIterator(tokenList);
        // process each flattened token
        while (iterator.hasNext()) {
            const token = iterator.next();
            if (token !== null && token !== undefined) {
                // the value is the double-dash
                if (DEFAULT_LONG_OPT_PREFIX === token) {
                    eatTheRest = true;
                } else if (DEFAULT_OPT_PREFIX === token) {
                    // the value is a single dash
                    if (stopAtNonOption) {
                        eatTheRest = true;
                    } else {
                        this.cmd.addArg(token);
                    }
                } else if (token.startsWith(DEFAULT_OPT_PREFIX)) {
                    // the value is an option
                    if (stopAtNonOption && !this.getOptions().hasOption(token)) {
                        eatTheRest = true;
                        this.cmd.addArg(token);
                    } else {
                        this.processOption(token, iterator);
                    }
                } else {
                    // the value is an argument
                    this.cmd.addArg(token);
                    if (stopAtNonOption) {
                        eatTheRest = true;
                    }
                }
                // eat the remaining tokens
                if (eatTheRest) {
                    iterator.forEachRemaining((str) => {
                        // ensure only one double-dash is added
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
     * Processes the arguments of the option: every token that is not another
     * option becomes a value, and the missing argument is reported.
     * @param {Option} opt the option
     * @param {TokenIterator} iter the token iterator
     */
    processArgs(opt, iter) {
        // loop until an option is found
        while (iter.hasNext()) {
            const str = iter.next();
            // found an Option, not an argument
            if (this.getOptions().hasOption(str) && str.startsWith(DEFAULT_OPT_PREFIX)) {
                iter.previous();
                break;
            }
            // found a value
            try {
                opt.processValue(stripLeadingAndTrailingQuotes(str));
            } catch (exp) {
                if (!(exp instanceof JavaError)) {
                    throw exp;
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
     * Processes the option of a token.
     * @param {string} arg the option token
     * @param {TokenIterator} iter the token iterator
     */
    processOption(arg, iter) {
        const hasOption = this.getOptions().hasOption(arg);
        // if there is no option throw an UnrecognizedOptionException
        if (!hasOption) {
            throw new UnrecognizedOptionException(`Unrecognized option: ${arg}`, arg);
        }
        // get the option represented by arg
        const opt = this.getOptions().getOption(arg).clone();
        // update the required options and groups
        this.updateRequiredOptions(opt);
        // if the option takes an argument value
        if (opt.hasArg()) {
            this.processArgs(opt, iter);
        }
        // set the option on the command line
        this.cmd.addOption(opt);
    }

    /**
     * Processes the properties: the default options.
     * @param {?Object} properties the properties
     */
    processProperties(properties) {
        if (properties === null || properties === undefined) {
            return;
        }
        for (const e of properties.propertyNames()) {
            const option = String(e);
            const opt = this.options.getOption(option);
            if (opt === null || opt === undefined) {
                throw new UnrecognizedOptionException('Default option wasn\'t defined', option);
            }
            // if the option is part of a group, check if another option of the group has been selected
            const optionGroup = this.options.getOptionGroup(opt);
            const selected = optionGroup !== null && optionGroup !== undefined && optionGroup.isSelected();
            if (!this.cmd.hasOptionByName(option) && !selected) {
                // get the value from the properties instance
                const value = properties.getProperty(option);
                if (opt.hasArg()) {
                    if (opt.isValuesEmpty()) {
                        try {
                            opt.processValue(value);
                        } catch (exp) {
                            if (!(exp instanceof JavaError)) {
                                throw exp;
                            }
                            // if we cannot add the value don't worry about it
                        }
                    }
                } else if (!(equalsIgnoreCase('yes', value) || equalsIgnoreCase('true', value)
                    || equalsIgnoreCase('1', value))) {
                    // if the value is not yes, true or 1 then don't add the option to the CommandLine
                    continue;
                }
                this.cmd.addOption(opt);
                this.updateRequiredOptions(opt);
            }
        }
    }

    /**
     * Sets the options this parser works with.
     * @param {Options} options the options
     */
    setOptions(options) {
        this.options = options;
        this.requiredOptions = [...options.getRequiredOptions()];
    }

    /**
     * Removes the option or its group from the list of expected elements.
     * @param {Option} opt the option
     */
    updateRequiredOptions(opt) {
        // if the option is a required option remove the option from the requiredOptions list
        if (opt.isRequired()) {
            removeOne(this.requiredOptions, opt.getKey());
        }
        // if the option is in an OptionGroup make that option the selected option of the group
        if (this.getOptions().getOptionGroup(opt) !== null && this.getOptions().getOptionGroup(opt) !== undefined) {
            const optionGroup = this.getOptions().getOptionGroup(opt);
            if (optionGroup.isRequired()) {
                removeOne(this.requiredOptions, optionGroup);
            }
            optionGroup.setSelected(opt);
        }
    }
}

/**
 * Removes the first element equal to the given one, the way List.remove does.
 * @param {Array} list the list
 * @param {*} element the element
 * @returns {boolean} whether an element was removed
 */
function removeOne(list, element) {
    for (let i = 0; i < list.length; i++) {
        if (objectsEqual(element, list[i])) {
            list.splice(i, 1);
            return true;
        }
    }
    return false;
}
