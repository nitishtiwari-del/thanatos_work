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
 * The default parser of the command line, which walks the arguments one by one.
 *
 * @module
 */

import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/OptionFormatter.js';
import { removeElement, stripLeadingAndTrailingQuotes, stripLeadingHyphens } from './Util.js';
import { AmbiguousOptionException } from './AmbiguousOptionException.js';
import { CommandLine, DEPRECATED_HANDLER } from './CommandLine.js';
import { EQUAL } from './Char.js';
import { MissingArgumentException } from './MissingArgumentException.js';
import { MissingOptionException } from './MissingOptionException.js';
import { NumberFormatException, requireNonNull } from '../java/errors.js';
import { UNLIMITED_VALUES } from './Option.js';
import { UnrecognizedOptionException } from './UnrecognizedOptionException.js';
import { parseDouble } from '../java/numbers.js';

/**
 * What a parser does with an argument that is not an option.
 *
 * @enum {string}
 */
export const NonOptionAction = {
    /** Ignores the argument. */
    IGNORE: 'IGNORE',
    /** Skips the argument, keeping it as a left-over one. */
    SKIP: 'SKIP',
    /** Stops parsing, keeping the rest as left-over arguments. */
    STOP: 'STOP',
    /** Throws for an argument that looks like an option. */
    THROW: 'THROW',
};

/**
 * Finds the index of the equal sign of a token.
 *
 * @param {string} token the token to search.
 * @return {number} the index of the equal sign, or -1.
 */
export function indexOfEqual(token) {
    return token.indexOf(EQUAL);
}

/**
 * Builds {@code DefaultParser} instances.
 */
export class Builder {
    /** Constructs a new instance. */
    constructor() {
        this.allowPartialMatching = true;
        this.deprecatedHandler = DEPRECATED_HANDLER;
        this.stripLeadingAndTrailingQuotes = null;
    }

    /**
     * Builds the parser.
     *
     * @return {DefaultParser} the new parser.
     */
    build() {
        return this.get();
    }

    /**
     * Builds the parser.
     *
     * @return {DefaultParser} the new parser.
     */
    get() {
        return new DefaultParser(this.allowPartialMatching, this.stripLeadingAndTrailingQuotes,
            this.deprecatedHandler);
    }

    /**
     * Sets whether the parser recognizes the first token of a long option as a whole option.
     *
     * @param {boolean} allowPartialMatching whether to allow partial matching of long options.
     * @return {Builder} this.
     */
    setAllowPartialMatching(allowPartialMatching) {
        this.allowPartialMatching = allowPartialMatching;
        return this;
    }

    /**
     * Sets the handler of deprecated options.
     *
     * @param {?function(import('./Option.js').Option): void} deprecatedHandler the handler.
     * @return {Builder} this.
     */
    setDeprecatedHandler(deprecatedHandler) {
        this.deprecatedHandler = deprecatedHandler;
        return this;
    }

    /**
     * Sets whether the parser strips the leading and trailing quotes of values.
     *
     * @param {?boolean} stripLeadingAndTrailingQuotes whether to strip quotes, or null for the default of each place.
     * @return {Builder} this.
     */
    setStripLeadingAndTrailingQuotes(stripLeadingAndTrailingQuotes) {
        this.stripLeadingAndTrailingQuotes = stripLeadingAndTrailingQuotes;
        return this;
    }
}

/**
 * The default parser of the command line.
 */
export class DefaultParser {
    /**
     * Constructs a new instance.
     *
     * @param {boolean} [allowPartialMatching] whether long options may be given by a prefix.
     * @param {?boolean} [stripLeadingAndTrailingQuotes] whether to strip quotes from values.
     * @param {?function(import('./Option.js').Option): void} [deprecatedHandler] the handler of deprecated options.
     */
    constructor(allowPartialMatching = true, stripLeadingAndTrailingQuotes = null,
        deprecatedHandler = DEPRECATED_HANDLER) {
        this.cmd = null;
        this.options = null;
        this.nonOptionAction = null;
        this.currentToken = null;
        this.currentOption = null;
        this.skipParsing = false;
        this.expectedOpts = null;
        this.allowPartialMatching = allowPartialMatching;
        this.stripLeadingAndTrailingQuotes = stripLeadingAndTrailingQuotes;
        this.deprecatedHandler = deprecatedHandler;
    }

    /**
     * Creates a new builder.
     *
     * @return {Builder} a new builder.
     */
    static builder() {
        return new Builder();
    }

    /**
     * Adds a left-over argument to the command line.
     *
     * @param {string} token the argument.
     */
    addArg(token) {
        this.cmd.addArg(token);
    }

    /**
     * Throws a {@link MissingArgumentException} if the current option is missing an argument.
     *
     * @throws {MissingArgumentException} if the current option requires more arguments.
     */
    checkRequiredArgs() {
        if (this.currentOption !== null && this.currentOption.requiresArg()) {
            if (this.isJavaProperty(this.currentOption.getKey()) && this.currentOption.getValuesList().length === 1) {
                return;
            }
            throw new MissingArgumentException(this.currentOption);
        }
    }

    /**
     * Throws a {@link MissingOptionException} if all of the required options are not present.
     *
     * @throws {MissingOptionException} if any of the required options are not present.
     */
    checkRequiredOptions() {
        if (this.expectedOpts.length > 0) {
            throw new MissingOptionException(this.expectedOpts);
        }
    }

    /**
     * Searches for a prefix that is the long name of an option.
     *
     * @param {string} token the token to search in.
     * @return {?string} the found prefix, or null.
     */
    getLongPrefix(token) {
        const t = stripLeadingHyphens(token);
        let opt = null;
        for (let i = t.length - 2; i > 1; i--) {
            const prefix = t.substring(0, i);
            if (this.options.hasLongOption(prefix)) {
                opt = prefix;
                break;
            }
        }
        return opt;
    }

    /**
     * Gets the long options that match a token.
     *
     * @param {?string} token the token to match.
     * @return {string[]} the matching long option names.
     */
    getMatchingLongOptions(token) {
        if (this.allowPartialMatching) {
            return this.options.getMatchingOptions(token);
        }
        const matches = [];
        if (this.options.hasLongOption(token)) {
            matches.push(this.options.getOption(token).getLongOpt());
        }
        return matches;
    }

    /**
     * Breaks {@code token} into its constituent parts using the following algorithm.
     *
     * @param {string} token The current token to be burst at the first non-Option.
     * @throws {ParseException} if there are any problems encountered while parsing the command line token.
     */
    handleConcatenatedOptions(token) {
        for (let i = 1; i < token.length; i++) {
            const ch = token.charAt(i);
            if (!this.options.hasOption(ch)) {
                this.handleUnknownToken(this.nonOptionAction === NonOptionAction.STOP && i > 1
                    ? token.substring(i) : token);
                break;
            }
            this.handleOption(this.options.getOption(ch));
            if (this.currentOption !== null && token.length !== i + 1) {
                this.currentOption.processValue(
                    this.stripLeadingAndTrailingQuotesDefaultOff(token.substring(i + 1)));
                break;
            }
        }
    }

    /**
     * Handles the following tokens: --L --L=V --L V --l.
     *
     * @param {string} token the command line token to handle.
     * @throws {ParseException} if there are any problems encountered while parsing the command line token.
     */
    handleLongOption(token) {
        if (indexOfEqual(token) === -1) {
            this.handleLongOptionWithoutEqual(token);
        } else {
            this.handleLongOptionWithEqual(token);
        }
    }

    /**
     * Handles the following tokens: --L=V -L=V --l=V -l=V.
     *
     * @param {string} token the command line token to handle.
     * @throws {ParseException} if there are any problems encountered while parsing the command line token.
     */
    handleLongOptionWithEqual(token) {
        const pos = indexOfEqual(token);
        const value = token.substring(pos + 1);
        const opt = token.substring(0, pos);
        const matchingOpts = this.getMatchingLongOptions(opt);
        if (matchingOpts.length === 0) {
            this.handleUnknownToken(this.currentToken);
        } else if (matchingOpts.length > 1 && !this.options.hasLongOption(opt)) {
            throw new AmbiguousOptionException(opt, matchingOpts);
        } else {
            const key = this.options.hasLongOption(opt) ? opt : matchingOpts[0];
            const option = this.options.getOption(key);
            if (option.acceptsArg()) {
                this.handleOption(option);
                this.currentOption.processValue(this.stripLeadingAndTrailingQuotesDefaultOff(value));
                this.currentOption = null;
            } else {
                this.handleUnknownToken(this.currentToken);
            }
        }
    }

    /**
     * Handles the following tokens: --L -L --l -l.
     *
     * @param {string} token the command line token to handle.
     * @throws {ParseException} if there are any problems encountered while parsing the command line token.
     */
    handleLongOptionWithoutEqual(token) {
        const matchingOpts = this.getMatchingLongOptions(token);
        if (matchingOpts.length === 0) {
            this.handleUnknownToken(this.currentToken);
        } else if (matchingOpts.length > 1 && !this.options.hasLongOption(token)) {
            throw new AmbiguousOptionException(token, matchingOpts);
        } else {
            const key = this.options.hasLongOption(token) ? token : matchingOpts[0];
            this.handleOption(this.options.getOption(key));
        }
    }

    /**
     * Adds a copy of the option to the command line.
     *
     * @param {import('./Option.js').Option} option the option to add.
     * @throws {ParseException} if the option is missing an argument or breaks its group.
     */
    handleOption(option) {
        this.checkRequiredArgs();
        const copy = option.clone();
        this.updateRequiredOptions(copy);
        this.cmd.addOption(copy);
        this.currentOption = copy.hasArg() ? copy : null;
    }

    /**
     * Sets the values of the options from the properties, for the options the arguments did not set.
     *
     * @param {?import('../java/collections.js').JavaProperties} properties the properties to read.
     * @throws {ParseException} if a property names an option that is not defined.
     */
    handleProperties(properties) {
        if (properties === null) {
            return;
        }
        for (const option of properties.propertyNames()) {
            const opt = this.options.getOption(option);
            if (opt === null) {
                throw new UnrecognizedOptionException("Default option wasn't defined", option);
            }
            const optionGroup = this.options.getOptionGroup(opt);
            const selected = optionGroup !== null && optionGroup.isSelected();
            if (!this.cmd.hasOption(option) && !selected) {
                const value = properties.getProperty(option);
                if (opt.hasArg()) {
                    if (opt.isValuesEmpty()) {
                        opt.processValue(this.stripLeadingAndTrailingQuotesDefaultOff(value));
                    }
                } else if (!DefaultParser.isTrue(value)) {
                    continue;
                }
                this.handleOption(opt);
                this.currentOption = null;
            }
        }
    }

    /**
     * Tests whether a property value asks for an option without an argument to be set.
     *
     * @param {?string} value the value of the property.
     * @return {boolean} whether the value means yes.
     */
    static isTrue(value) {
        if (value === null) {
            return false;
        }
        const lower = value.toLowerCase();
        return lower === 'yes' || lower === 'true' || lower === '1';
    }

    /**
     * Handles the following tokens: -S -SV -S V -S=V -S1S2 -S1S2 V -SV1=V2 -L -LV -L V -L=V -l.
     *
     * @param {string} hyphenToken the command line token to handle.
     * @throws {ParseException} if there are any problems encountered while parsing the command line token.
     */
    handleShortAndLongOption(hyphenToken) {
        const token = stripLeadingHyphens(hyphenToken);
        const pos = indexOfEqual(token);
        if (token.length === 1) {
            if (this.options.hasShortOption(token)) {
                this.handleOption(this.options.getOption(token));
            } else {
                this.handleUnknownToken(hyphenToken);
            }
        } else if (pos === -1) {
            if (this.options.hasShortOption(token)) {
                this.handleOption(this.options.getOption(token));
            } else if (this.getMatchingLongOptions(token).length !== 0) {
                this.handleLongOptionWithoutEqual(hyphenToken);
            } else {
                const opt = this.getLongPrefix(token);
                if (opt !== null && this.options.getOption(opt).acceptsArg()) {
                    this.handleOption(this.options.getOption(opt));
                    this.currentOption.processValue(
                        this.stripLeadingAndTrailingQuotesDefaultOff(token.substring(opt.length)));
                    this.currentOption = null;
                } else if (this.isJavaProperty(token)) {
                    this.handleOption(this.options.getOption(token.substring(0, 1)));
                    this.currentOption.processValue(
                        this.stripLeadingAndTrailingQuotesDefaultOff(token.substring(1)));
                    this.currentOption = null;
                } else {
                    this.handleConcatenatedOptions(hyphenToken);
                }
            }
        } else {
            const opt = token.substring(0, pos);
            const value = token.substring(pos + 1);
            if (opt.length === 1) {
                const option = this.options.getOption(opt);
                if (option !== null && option.acceptsArg()) {
                    this.handleOption(option);
                    this.currentOption.processValue(value);
                    this.currentOption = null;
                } else {
                    this.handleUnknownToken(hyphenToken);
                }
            } else if (this.isJavaProperty(opt)) {
                this.handleOption(this.options.getOption(opt.substring(0, 1)));
                this.currentOption.processValue(opt.substring(1));
                this.currentOption.processValue(value);
                this.currentOption = null;
            } else {
                this.handleLongOptionWithEqual(hyphenToken);
            }
        }
    }

    /**
     * Handles any command line token.
     *
     * @param {?string} token the command line token to handle.
     * @throws {ParseException} if there are any problems encountered while parsing the command line token.
     */
    handleToken(token) {
        if (token !== null) {
            this.currentToken = token;
            if (this.skipParsing) {
                this.addArg(token);
            } else if (DEFAULT_LONG_OPT_PREFIX === token) {
                this.skipParsing = true;
            } else if (this.currentOption !== null && this.currentOption.acceptsArg() && this.isArgument(token)) {
                this.currentOption.processValue(this.stripLeadingAndTrailingQuotesDefaultOn(token));
            } else if (token.startsWith(DEFAULT_LONG_OPT_PREFIX)) {
                this.handleLongOption(token);
            } else if (token.startsWith(DEFAULT_OPT_PREFIX) && DEFAULT_OPT_PREFIX !== token) {
                this.handleShortAndLongOption(token);
            } else {
                this.handleUnknownToken(token);
            }
            if (this.currentOption !== null && !this.currentOption.acceptsArg()) {
                this.currentOption = null;
            }
        }
    }

    /**
     * Handles a token that is not an option the options know.
     *
     * @param {string} token the command line token to handle.
     * @throws {ParseException} if the token looks like an option and the action is to throw.
     */
    handleUnknownToken(token) {
        if (token.startsWith(DEFAULT_OPT_PREFIX) && token.length > 1
            && this.nonOptionAction === NonOptionAction.THROW) {
            throw new UnrecognizedOptionException(`Unrecognized option: ${token}`, token);
        }
        if (!token.startsWith(DEFAULT_OPT_PREFIX) || token === DEFAULT_OPT_PREFIX
            || token.length > 1 && this.nonOptionAction !== NonOptionAction.IGNORE) {
            this.addArg(token);
        }
        if (this.nonOptionAction === NonOptionAction.STOP) {
            this.skipParsing = true;
        }
    }

    /**
     * Tests whether the token is an argument of the current option.
     *
     * @param {string} token the token to test.
     * @return {boolean} whether the token is an argument.
     */
    isArgument(token) {
        return !this.isOption(token) || this.isNegativeNumber(token);
    }

    /**
     * Tests whether the token looks like a Java property, such as -Dkey=value.
     *
     * @param {string} token the token to test.
     * @return {boolean} whether the first character of the token names an option that takes many values.
     */
    isJavaProperty(token) {
        const opt = token.length === 0 ? null : token.substring(0, 1);
        const option = this.options.getOption(opt);
        return option !== null && (option.getArgs() >= 2 || option.getArgs() === UNLIMITED_VALUES);
    }

    /**
     * Tests whether the token is a long option.
     *
     * @param {?string} token the token to test.
     * @return {boolean} whether the token is a long option.
     */
    isLongOption(token) {
        if (token === null || !token.startsWith(DEFAULT_OPT_PREFIX) || token.length === 1) {
            return false;
        }
        const pos = indexOfEqual(token);
        const t = pos === -1 ? token : token.substring(0, pos);
        if (this.getMatchingLongOptions(t).length !== 0) {
            return true;
        }
        return this.getLongPrefix(token) !== null && !token.startsWith(DEFAULT_LONG_OPT_PREFIX);
    }

    /**
     * Tests whether the token is a negative number.
     *
     * @param {string} token the token to test.
     * @return {boolean} whether the token reads as a number.
     */
    isNegativeNumber(token) {
        try {
            parseDouble(token);
            return true;
        } catch (error) {
            if (error instanceof NumberFormatException) {
                return false;
            }
            throw error;
        }
    }

    /**
     * Tests whether the token is an option.
     *
     * @param {?string} token the token to test.
     * @return {boolean} whether the token is an option.
     */
    isOption(token) {
        return this.isLongOption(token) || this.isShortOption(token);
    }

    /**
     * Tests whether the token is a short option.
     *
     * @param {?string} token the token to test.
     * @return {boolean} whether the token is a short option.
     */
    isShortOption(token) {
        if (token === null || !token.startsWith(DEFAULT_OPT_PREFIX) || token.length === 1) {
            return false;
        }
        const pos = indexOfEqual(token);
        const optName = pos === -1 ? token.substring(1) : token.substring(1, pos);
        if (this.options.hasShortOption(optName)) {
            return true;
        }
        return optName.length > 0 && this.options.hasShortOption(optName.charAt(0));
    }

    /**
     * Parses the arguments according to the specified options and properties.
     *
     * @param {import('./Options.js').Options} options the specified Options.
     * @param {?string[]} arguments_ the command line arguments.
     * @param {?import('../java/collections.js').JavaProperties|boolean} [properties] command line option name-value
     *        pairs, or whether to stop at the first argument that is not an option.
     * @param {boolean} [stopAtNonOption] whether to stop at the first argument that is not an option.
     * @return {CommandLine} the list of atomic option and value tokens.
     * @throws {ParseException} if there are any problems encountered while parsing the command line tokens.
     */
    parse(options, arguments_, properties = null, stopAtNonOption = false) {
        if (typeof properties === 'boolean') {
            return this.parse(options, arguments_, null, properties);
        }
        return this.parseArguments(options, properties,
            stopAtNonOption ? NonOptionAction.STOP : NonOptionAction.THROW, arguments_);
    }

    /**
     * Parses the arguments with an action for the arguments that are not options.
     *
     * @param {import('./Options.js').Options} options the specified Options.
     * @param {?import('../java/collections.js').JavaProperties} properties command line option name-value pairs.
     * @param {?string} nonOptionAction what to do with an argument that is not an option.
     * @param {?string[]} arguments_ the command line arguments.
     * @return {CommandLine} the list of atomic option and value tokens.
     * @throws {ParseException} if there are any problems encountered while parsing the command line tokens.
     */
    parseArguments(options, properties, nonOptionAction, arguments_) {
        this.options = requireNonNull(options, 'options');
        this.nonOptionAction = nonOptionAction;
        this.skipParsing = false;
        this.currentOption = null;
        this.expectedOpts = [...options.getRequiredOptions()];
        options.getOptionGroups().forEach(optionGroup => optionGroup.setSelected(null));
        this.cmd = CommandLine.builder().setDeprecatedHandler(this.deprecatedHandler).get();
        if (arguments_ !== null) {
            arguments_.forEach(argument => this.handleToken(argument));
        }
        this.checkRequiredArgs();
        this.handleProperties(properties);
        this.checkRequiredOptions();
        return this.cmd;
    }

    /**
     * Strips the quotes of a value when the parser was told to, which it is not by default.
     *
     * @param {?string} token the value to strip.
     * @return {?string} the value.
     */
    stripLeadingAndTrailingQuotesDefaultOff(token) {
        if (this.stripLeadingAndTrailingQuotes !== null && this.stripLeadingAndTrailingQuotes) {
            return stripLeadingAndTrailingQuotes(token);
        }
        return token;
    }

    /**
     * Strips the quotes of a value unless the parser was told not to, which it is by default.
     *
     * @param {?string} token the value to strip.
     * @return {?string} the value.
     */
    stripLeadingAndTrailingQuotesDefaultOn(token) {
        if (this.stripLeadingAndTrailingQuotes === null || this.stripLeadingAndTrailingQuotes) {
            return stripLeadingAndTrailingQuotes(token);
        }
        return token;
    }

    /**
     * Removes the option or its group from the list of expected elements.
     *
     * @param {import('./Option.js').Option} option the option that was found.
     * @throws {import('./AlreadySelectedException.js').AlreadySelectedException} if the group of the option already
     *         has a selection.
     */
    updateRequiredOptions(option) {
        if (option.isRequired()) {
            removeElement(this.expectedOpts, option.getKey());
        }
        if (this.options.getOptionGroup(option) !== null) {
            const optionGroup = this.options.getOptionGroup(option);
            if (optionGroup.isRequired()) {
                removeElement(this.expectedOpts, optionGroup);
            }
            optionGroup.setSelected(option);
        }
    }
}
