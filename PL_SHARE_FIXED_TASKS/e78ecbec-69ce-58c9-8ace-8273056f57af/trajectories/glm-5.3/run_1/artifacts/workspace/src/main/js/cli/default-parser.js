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
 * Default parser. The port of org.apache.commons.cli.DefaultParser.
 */

import { CommandLine, builder as commandLineBuilder, DEPRECATED_HANDLER } from './command-line.js';
import { AmbiguousOptionException, MissingArgumentException, MissingOptionException,
    UnrecognizedOptionException, AlreadySelectedException } from './parse-exception.js';
import { Option, UNLIMITED_VALUES } from './option.js';
import { Options } from './options.js';
import { stripLeadingHyphens, stripLeadingAndTrailingQuotes, equalsIgnoreCase } from './util.js';
import { EQUAL } from './char.js';
import { NullPointerException, NumberFormatException } from '../java/errors.js';
import { parseDouble } from '../java/numbers.js';
import { equals as objectsEqual } from '../java/objects.js';
import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/option-formatter.js';

/**
 * Enum representing possible actions that may be done when a "non option" is
 * discovered during parsing.
 */
export const NonOptionAction = {
    /** Parsing continues and current token is ignored. */
    IGNORE: 'IGNORE',
    /** Parsing continues and current token is added to command line arguments. */
    SKIP: 'SKIP',
    /** Parsing will stop and remaining tokens are added to command line arguments. */
    STOP: 'STOP',
    /** Parsing will abort and exception is thrown. */
    THROW: 'THROW',
};

/**
 * The index of the equal sign in the token, or -1.
 * @param {string} token the token
 * @returns {number} the index of the equal sign
 */
export function indexOfEqual(token) {
    return token.indexOf(EQUAL);
}

/**
 * Builds DefaultParser instances using descriptive methods.
 */
export class Builder {
    /**
     * Constructs a new Builder for a DefaultParser instance.
     */
    constructor() {
        /** Flag indicating if partial matching of long options is supported. */
        this.allowPartialMatching = true;
        /** The deprecated option handler. */
        this.deprecatedHandler = DEPRECATED_HANDLER;
        /** Flag indicating if balanced leading and trailing double quotes should be stripped from option arguments. */
        this.stripLeadingAndTrailingQuotes = null;
    }

    /**
     * Builds a DefaultParser with the values declared by this Builder.
     * @returns {DefaultParser} the new DefaultParser
     * @deprecated Use get().
     */
    build() {
        return this.get();
    }

    /**
     * Builds a DefaultParser with the values declared by this Builder.
     * @returns {DefaultParser} the new DefaultParser
     */
    get() {
        return new DefaultParser(this.allowPartialMatching, this.stripLeadingAndTrailingQuotes,
            this.deprecatedHandler);
    }

    /**
     * Sets if partial matching of long options is supported.
     * @param {boolean} allowPartialMatching whether to allow partial matching of long options
     * @returns {Builder} this instance
     */
    setAllowPartialMatching(allowPartialMatching) {
        this.allowPartialMatching = allowPartialMatching;
        return this;
    }

    /**
     * Sets the deprecated option handler.
     * @param {?Function} deprecatedHandler the deprecated option handler
     * @returns {Builder} this instance
     */
    setDeprecatedHandler(deprecatedHandler) {
        this.deprecatedHandler = deprecatedHandler;
        return this;
    }

    /**
     * Sets if balanced leading and trailing double quotes should be stripped
     * from option arguments.
     * @param {?boolean} stripLeadingAndTrailingQuotes whether to strip them
     * @returns {Builder} this instance
     */
    setStripLeadingAndTrailingQuotes(stripLeadingAndTrailingQuotes) {
        this.stripLeadingAndTrailingQuotes = stripLeadingAndTrailingQuotes;
        return this;
    }
}

/**
 * Creates a new Builder to create a DefaultParser using descriptive methods.
 * @returns {Builder} a new Builder instance
 */
export function builder() {
    return new Builder();
}

/**
 * Default parser: the state of one parse, its options and the token it works
 * on.
 */
export class DefaultParser {
    /**
     * Creates a new DefaultParser instance with partial matching enabled, with
     * the given partial matching policy, or with all the builder settings.
     * @param {boolean} [allowPartialMatching] if partial matching of long options shall be enabled
     * @param {?boolean} [stripLeadingAndTrailingQuotes] if balanced outer double quotes should be stripped
     * @param {?Function} [deprecatedHandler] the deprecated option handler
     */
    constructor(allowPartialMatching, stripLeadingAndTrailingQuotes, deprecatedHandler) {
        if (allowPartialMatching === undefined && stripLeadingAndTrailingQuotes === undefined) {
            this.allowPartialMatching = true;
            this.stripLeadingAndTrailingQuotes = null;
            this.deprecatedHandler = deprecatedHandler === undefined
                ? DEPRECATED_HANDLER : deprecatedHandler;
        } else {
            this.allowPartialMatching = allowPartialMatching;
            this.stripLeadingAndTrailingQuotes = stripLeadingAndTrailingQuotes;
            this.deprecatedHandler = deprecatedHandler;
        }
        /** The command-line instance. */
        this.cmd = null;
        /** The current options. */
        this.options = null;
        /** Flag indicating how unrecognized tokens are handled. */
        this.stopAtNonOption = false;
        /** Action to happen when "non option" token is discovered. */
        this.nonOptionAction = null;
        /** The token currently processed. */
        this.currentToken = null;
        /** The last option parsed. */
        this.currentOption = null;
        /** Flag indicating if tokens should no longer be analyzed. */
        this.skipParsing = false;
        /** The required options and groups expected to be found. */
        this.expectedOpts = [];
    }

    /**
     * Adds token to command line.
     * @param {string} token the unrecognized option/argument
     */
    addArg(token) {
        this.cmd.addArg(token);
    }

    /**
     * Throws a MissingArgumentException if the current option didn't receive
     * the number of arguments expected.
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
     * Throws a MissingOptionException if all of the required options are not
     * present.
     */
    checkRequiredOptions() {
        // if there are required options that have not been processed
        if (this.expectedOpts.length > 0) {
            throw new MissingOptionException(this.expectedOpts);
        }
    }

    /**
     * Searches for a prefix that is the long name of an option (-Xmx512m).
     * @param {string} token the token
     * @returns {?string} the long prefix, or null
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
     * Gets a list of matching option strings for the given token, depending on
     * the selected partial matching policy.
     * @param {string} token the token (may contain leading dashes)
     * @returns {string[]} the list of matching option strings or an empty list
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
     * Breaks token into its constituent parts using the following algorithm.
     * @param {string} token The current token to be burst at the first non-Option encountered
     */
    handleConcatenatedOptions(token) {
        for (let i = 1; i < token.length; i++) {
            const ch = String(token.charAt(i));
            if (!this.options.hasOption(ch)) {
                this.handleUnknownToken(this.nonOptionAction === NonOptionAction.STOP && i > 1
                    ? token.substring(i) : token);
                break;
            }
            this.handleOption(this.options.getOption(ch));
            if (this.currentOption !== null && token.length !== i + 1) {
                // add the trail as an argument of the option
                this.currentOption.processValue(this.stripLeadingAndTrailingQuotesDefaultOff(token.substring(i + 1)));
                break;
            }
        }
    }

    /**
     * Handles the following tokens: --L --L=V --L V --l
     * @param {string} token the command line token to handle
     */
    handleLongOption(token) {
        if (indexOfEqual(token) === -1) {
            this.handleLongOptionWithoutEqual(token);
        } else {
            this.handleLongOptionWithEqual(token);
        }
    }

    /**
     * Handles the following tokens: --L=V -L=V --l=V -l=V
     * @param {string} token the command line token to handle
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
     * Handles the following tokens: --L -L --l -l
     * @param {string} token the command line token to handle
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
     * Handles an option: the previous option's arguments are checked, the copy
     * is added to the command line and the required options are updated.
     * @param {Option} option the option
     */
    handleOption(option) {
        // check the previous option before handling the next one
        this.checkRequiredArgs();
        const copy = option.clone();
        this.updateRequiredOptions(copy);
        this.cmd.addOption(copy);
        this.currentOption = copy.hasArg() ? copy : null;
    }

    /**
     * Sets the values of Options using the values in properties.
     * @param {?Properties} properties The value properties to be processed
     */
    handleProperties(properties) {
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
                // get the value from the properties
                const value = properties.getProperty(option);
                if (opt.hasArg()) {
                    if (opt.isValuesEmpty()) {
                        opt.processValue(this.stripLeadingAndTrailingQuotesDefaultOff(value));
                    }
                } else if (!(equalsIgnoreCase('yes', value) || equalsIgnoreCase('true', value)
                    || equalsIgnoreCase('1', value))) {
                    // if the value is not yes, true or 1 then don't add the option to the CommandLine
                    continue;
                }
                this.handleOption(opt);
                this.currentOption = null;
            }
        }
    }

    /**
     * Handles the following tokens: -S -SV -S V -S=V -S1S2 -S1S2 V -SV1=V2,
     * -L -LV -L V -L=V -l
     * @param {string} hyphenToken the command line token to handle
     */
    handleShortAndLongOption(hyphenToken) {
        const token = stripLeadingHyphens(hyphenToken);
        const pos = indexOfEqual(token);
        if (token.length === 1) {
            // -S
            if (this.options.hasShortOption(token)) {
                this.handleOption(this.options.getOption(token));
            } else {
                this.handleUnknownToken(hyphenToken);
            }
        } else if (pos === -1) {
            // no equal sign found (-xxx)
            if (this.options.hasShortOption(token)) {
                this.handleOption(this.options.getOption(token));
            } else if (this.getMatchingLongOptions(token).length > 0) {
                // -L or -l
                this.handleLongOptionWithoutEqual(hyphenToken);
            } else {
                // look for a long prefix (-Xmx512m)
                const opt = this.getLongPrefix(token);
                if (opt !== null && this.options.getOption(opt).acceptsArg()) {
                    this.handleOption(this.options.getOption(opt));
                    this.currentOption.processValue(this.stripLeadingAndTrailingQuotesDefaultOff(
                        token.substring(opt.length)));
                    this.currentOption = null;
                } else if (this.isJavaProperty(token)) {
                    // -SV1 (-Dflag)
                    this.handleOption(this.options.getOption(token.substring(0, 1)));
                    this.currentOption.processValue(this.stripLeadingAndTrailingQuotesDefaultOff(token.substring(1)));
                    this.currentOption = null;
                } else {
                    // -S1S2S3 or -S1S2V
                    this.handleConcatenatedOptions(hyphenToken);
                }
            }
        } else {
            // equal sign found (-xxx=yyy)
            const opt = token.substring(0, pos);
            const value = token.substring(pos + 1);
            if (opt.length === 1) {
                // -S=V
                const option = this.options.getOption(opt);
                if (option !== null && option !== undefined && option.acceptsArg()) {
                    this.handleOption(option);
                    this.currentOption.processValue(value);
                    this.currentOption = null;
                } else {
                    this.handleUnknownToken(hyphenToken);
                }
            } else if (this.isJavaProperty(opt)) {
                // -SV1=V2 (-Dkey=value)
                this.handleOption(this.options.getOption(opt.substring(0, 1)));
                this.currentOption.processValue(opt.substring(1));
                this.currentOption.processValue(value);
                this.currentOption = null;
            } else {
                // -L=V or -l=V
                this.handleLongOptionWithEqual(hyphenToken);
            }
        }
    }

    /**
     * Handles any command line token.
     * @param {?string} token the command line token to handle
     */
    handleToken(token) {
        if (token !== null && token !== undefined) {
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
     * Handles an unknown token: if the token starts with a dash an
     * UnrecognizedOptionException is thrown, otherwise the token is added to
     * the arguments of the command line.
     * @param {string} token the command line token to handle
     */
    handleUnknownToken(token) {
        if (token.startsWith(DEFAULT_OPT_PREFIX) && token.length > 1
            && this.nonOptionAction === NonOptionAction.THROW) {
            throw new UnrecognizedOptionException(`Unrecognized option: ${token}`, token);
        }
        if (!token.startsWith(DEFAULT_OPT_PREFIX) || DEFAULT_OPT_PREFIX === token
            || token.length > 1 && this.nonOptionAction !== NonOptionAction.IGNORE) {
            this.addArg(token);
        }
        if (this.nonOptionAction === NonOptionAction.STOP) {
            this.skipParsing = true;
        }
    }

    /**
     * Tests if the token is a valid argument.
     * @param {string} token the token
     * @returns {boolean} whether the token is an argument
     */
    isArgument(token) {
        return !this.isOption(token) || this.isNegativeNumber(token);
    }

    /**
     * Tests if the specified token is a Java-like property (-Dkey=value).
     * @param {string} token the token
     * @returns {boolean} whether the token names a property option
     */
    isJavaProperty(token) {
        const opt = token.length === 0 ? null : token.substring(0, 1);
        const option = this.options.getOption(opt);
        return option !== null && option !== undefined && (option.getArgs() >= 2
            || option.getArgs() === UNLIMITED_VALUES);
    }

    /**
     * Tests if the token looks like a long option.
     * @param {?string} token the token
     * @returns {boolean} whether the token looks like a long option
     */
    isLongOption(token) {
        if (token === null || token === undefined || !token.startsWith(DEFAULT_OPT_PREFIX) || token.length === 1) {
            return false;
        }
        const pos = indexOfEqual(token);
        const t = pos === -1 ? token : token.substring(0, pos);
        if (this.getMatchingLongOptions(t).length > 0) {
            // long or partial long options (--L, -L, --L=V, -L=V, --l, --l=V)
            return true;
        }
        if (this.getLongPrefix(token) !== null && !token.startsWith(DEFAULT_LONG_OPT_PREFIX)) {
            // -LV
            return true;
        }
        return false;
    }

    /**
     * Tests if the token is a negative number.
     * @param {string} token the token
     * @returns {boolean} whether the token is a negative number
     */
    isNegativeNumber(token) {
        try {
            parseDouble(token);
            return true;
        } catch (e) {
            if (e instanceof NumberFormatException) {
                return false;
            }
            throw e;
        }
    }

    /**
     * Tests if the token looks like an option.
     * @param {?string} token the token
     * @returns {boolean} whether the token looks like an option
     */
    isOption(token) {
        return this.isLongOption(token) || this.isShortOption(token);
    }

    /**
     * Tests if the token looks like a short option.
     * @param {?string} token the token
     * @returns {boolean} whether the token looks like a short option
     */
    isShortOption(token) {
        // short options (-S, -SV, -S=V, -SV1=V2, -S1S2)
        if (token === null || token === undefined || !token.startsWith(DEFAULT_OPT_PREFIX) || token.length === 1) {
            return false;
        }
        // remove leading "-" and "=value"
        const pos = indexOfEqual(token);
        const optName = pos === -1 ? token.substring(1) : token.substring(1, pos);
        if (this.options.hasShortOption(optName)) {
            return true;
        }
        // check for several concatenated short options
        return optName.length > 0 && this.options.hasShortOption(String(optName.charAt(0)));
    }

    /**
     * Parses the arguments according to the specified options, properties and
     * non option action.
     * @param {Options} options the specified Options
     * @param {?Properties} properties command line option name-value pairs
     * @param {?NonOptionAction} nonOptionAction the action for a non option token
     * @param {?string[]} arguments the command line arguments
     * @returns {CommandLine} the list of atomic option and value tokens
     */
    parseWithAction(options, properties, nonOptionAction, args) {
        if (options === null || options === undefined) {
            throw new NullPointerException('options');
        }
        this.options = options;
        this.nonOptionAction = nonOptionAction;
        this.skipParsing = false;
        this.currentOption = null;
        this.expectedOpts = [...options.getRequiredOptions()];
        // clear the data from the groups
        for (const optionGroup of options.getOptionGroups()) {
            optionGroup.setSelected(null);
        }
        this.cmd = commandLineBuilder().setDeprecatedHandler(this.deprecatedHandler).get();
        if (args !== null && args !== undefined) {
            for (const argument of args) {
                this.handleToken(argument);
            }
        }
        // check the arguments of the last option
        this.checkRequiredArgs();
        // add the default options
        this.handleProperties(properties);
        this.checkRequiredOptions();
        return this.cmd;
    }

    /**
     * Parses the arguments according to the specified options.
     * @param {Options} options the specified Options
     * @param {?string[]} arguments the command line arguments
     * @returns {CommandLine} the list of atomic option and value tokens
     */
    parse(options, args) {
        return this.parseWithProperties(options, args, null);
    }

    /**
     * Parses the arguments according to the specified options, with the
     * stopAtNonOption flag.
     * @param {Options} options the specified Options
     * @param {?string[]} arguments the command line arguments
     * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
     * @returns {CommandLine} the list of atomic option and value tokens
     */
    parseWithStop(options, args, stopAtNonOption) {
        return this.parseWithAction(options, null, stopAtNonOption ? NonOptionAction.STOP : NonOptionAction.THROW,
            args);
    }

    /**
     * Parses the arguments according to the specified options and properties.
     * @param {Options} options the specified Options
     * @param {?string[]} arguments the command line arguments
     * @param {?Properties} properties command line option name-value pairs
     * @returns {CommandLine} the list of atomic option and value tokens
     */
    parseWithProperties(options, args, properties) {
        return this.parseWithAction(options, properties, NonOptionAction.THROW, args);
    }

    /**
     * Parses the arguments according to the specified options and properties,
     * with the stopAtNonOption flag.
     * @param {Options} options the specified Options
     * @param {?string[]} arguments the command line arguments
     * @param {?Properties} properties command line option name-value pairs
     * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
     * @returns {CommandLine} the list of atomic option and value tokens
     */
    parseWithPropertiesAndStop(options, args, properties, stopAtNonOption) {
        return this.parseWithAction(options, properties,
            stopAtNonOption ? NonOptionAction.STOP : NonOptionAction.THROW, args);
    }

    /**
     * Strips balanced leading and trailing quotes if the
     * stripLeadingAndTrailingQuotes is set.
     * @param {string} token a string
     * @returns {string} token with the quotes stripped (if set)
     */
    stripLeadingAndTrailingQuotesDefaultOff(token) {
        if (this.stripLeadingAndTrailingQuotes !== null && this.stripLeadingAndTrailingQuotes) {
            return stripLeadingAndTrailingQuotes(token);
        }
        return token;
    }

    /**
     * Strips balanced leading and trailing quotes unless the
     * stripLeadingAndTrailingQuotes flag says not to.
     * @param {string} token a string
     * @returns {string} token with the quotes stripped (if set)
     */
    stripLeadingAndTrailingQuotesDefaultOn(token) {
        if (this.stripLeadingAndTrailingQuotes === null || this.stripLeadingAndTrailingQuotes) {
            return stripLeadingAndTrailingQuotes(token);
        }
        return token;
    }

    /**
     * Removes the option or its group from the list of expected elements.
     * @param {Option} option the option
     */
    updateRequiredOptions(option) {
        if (option.isRequired()) {
            removeOne(this.expectedOpts, option.getKey());
        }
        // if the option is in an OptionGroup make that option the selected option of the group
        if (this.options.getOptionGroup(option) !== null && this.options.getOptionGroup(option) !== undefined) {
            const optionGroup = this.options.getOptionGroup(option);
            if (optionGroup.isRequired()) {
                removeOne(this.expectedOpts, optionGroup);
            }
            optionGroup.setSelected(option);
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
