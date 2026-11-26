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
 * The definition of how to display Option attributes.
 *
 * @module
 */

import { defaultValue, isEmpty } from './Util.js';

/** The default delimiters of an optional argument. */
const DEFAULT_OPTIONAL_DELIMITERS = ['[', ']'];

/** The default delimiters of an argument name. */
const DEFAULT_ARG_NAME_DELIMITERS = ['<', '>'];

/** The default argument name. */
export const DEFAULT_ARG_NAME = 'arg';

/** The default prefix of the syntax line. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';

/** The default prefix of a short option. */
export const DEFAULT_OPT_PREFIX = '-';

/** The default prefix of a long option. */
export const DEFAULT_LONG_OPT_PREFIX = '--';

/** The default separator between the short and the long name of an option. */
export const DEFAULT_OPT_SEPARATOR = ', ';

/** The default separator between an option and its argument. */
export const DEFAULT_OPT_ARG_SEPARATOR = ' ';

/**
 * A simple description of a deprecated option.
 *
 * @param {import('../cli/Option.js').Option} option the option.
 * @return {string} the description.
 */
export const SIMPLE_DEPRECATED_FORMAT = option => `[Deprecated] ${defaultValue(option.getDescription(), '')}`;

/**
 * A description of a deprecated option that lists its deprecation attributes.
 *
 * @param {import('../cli/Option.js').Option} option the option.
 * @return {string} the description.
 */
export const COMPLEX_DEPRECATED_FORMAT = option => {
    let sb = '[Deprecated';
    const attr = option.getDeprecated();
    if (attr.isForRemoval()) {
        sb += ' for removal';
    }
    if (!isEmpty(attr.getSince())) {
        sb += ` since ${attr.getSince()}`;
    }
    if (!isEmpty(attr.getDescription())) {
        sb += `. ${attr.getDescription()}`;
    }
    sb += ']';
    if (!isEmpty(option.getDescription())) {
        sb += ` ${option.getDescription()}`;
    }
    return sb;
};

/**
 * A description that does not mention the deprecation of the option.
 *
 * @param {import('../cli/Option.js').Option} option the option.
 * @return {string} the description.
 */
export const NO_DEPRECATED_FORMAT = option => defaultValue(option.getDescription(), '');

/**
 * Builds {@code OptionFormatter} instances.
 */
export class Builder {
    /**
     * Constructs a builder, copying the values of a formatter when one is given.
     *
     * @param {OptionFormatter} [optionFormatter] the formatter to copy.
     */
    constructor(optionFormatter) {
        if (optionFormatter === undefined) {
            this.argNameDelimiters = [...DEFAULT_ARG_NAME_DELIMITERS];
            this.defaultArgName = DEFAULT_ARG_NAME;
            this.deprecatedFormatFunction = NO_DEPRECATED_FORMAT;
            this.longOptPrefix = DEFAULT_LONG_OPT_PREFIX;
            this.optPrefix = DEFAULT_OPT_PREFIX;
            this.optSeparator = DEFAULT_OPT_SEPARATOR;
            this.optArgSeparator = DEFAULT_OPT_ARG_SEPARATOR;
            this.optionalDelimiters = [...DEFAULT_OPTIONAL_DELIMITERS];
            this.syntaxFormatFunction = null;
            return;
        }
        // The copy constructor of Java copies every value but the separator between an option and its argument,
        // which it leaves unset, so that a formatter built from a copy writes "null" in its place.
        this.optArgSeparator = null;
        this.optionalDelimiters = [...optionFormatter.optionalDelimiters];
        this.argNameDelimiters = [...optionFormatter.argNameDelimiters];
        this.defaultArgName = optionFormatter.defaultArgName;
        this.optPrefix = optionFormatter.optPrefix;
        this.longOptPrefix = optionFormatter.longOptPrefix;
        this.optSeparator = optionFormatter.optSeparator;
        this.deprecatedFormatFunction = optionFormatter.deprecatedFormatFunction;
        this.syntaxFormatFunction = optionFormatter.syntaxFormatFunction;
    }

    /**
     * Builds a formatter for an option.
     *
     * @param {import('../cli/Option.js').Option} option the option to format.
     * @return {OptionFormatter} the formatter.
     */
    build(option) {
        return new OptionFormatter(option, this);
    }

    /**
     * Returns nothing, as a formatter needs an option to be built.
     *
     * @return {null} null.
     */
    get() {
        return null;
    }

    /**
     * Sets the delimiters of an argument name.
     *
     * @param {?string} begin the beginning delimiter.
     * @param {?string} end the ending delimiter.
     * @return {Builder} this.
     */
    setArgumentNameDelimiters(begin, end) {
        this.argNameDelimiters[0] = defaultValue(begin, '');
        this.argNameDelimiters[1] = defaultValue(end, '');
        return this;
    }

    /**
     * Sets the default argument name.
     *
     * @param {?string} name the default argument name.
     * @return {Builder} this.
     */
    setDefaultArgName(name) {
        this.defaultArgName = defaultValue(name, DEFAULT_ARG_NAME);
        return this;
    }

    /**
     * Sets the function that describes a deprecated option.
     *
     * @param {?function(import('../cli/Option.js').Option): string} deprecatedFormatFunction the function.
     * @return {Builder} this.
     */
    setDeprecatedFormatFunction(deprecatedFormatFunction) {
        this.deprecatedFormatFunction = deprecatedFormatFunction;
        return this;
    }

    /**
     * Sets the prefix of a long option.
     *
     * @param {?string} prefix the prefix.
     * @return {Builder} this.
     */
    setLongOptPrefix(prefix) {
        this.longOptPrefix = defaultValue(prefix, '');
        return this;
    }

    /**
     * Sets the separator between an option and its argument.
     *
     * @param {?string} optArgSeparator the separator.
     * @return {Builder} this.
     */
    setOptArgSeparator(optArgSeparator) {
        this.optArgSeparator = defaultValue(optArgSeparator, '');
        return this;
    }

    /**
     * Sets the delimiters of an optional argument.
     *
     * @param {?string} begin the beginning delimiter.
     * @param {?string} end the ending delimiter.
     * @return {Builder} this.
     */
    setOptionalDelimiters(begin, end) {
        this.optionalDelimiters[0] = defaultValue(begin, '');
        this.optionalDelimiters[1] = defaultValue(end, '');
        return this;
    }

    /**
     * Sets the prefix of a short option.
     *
     * @param {?string} optPrefix the prefix.
     * @return {Builder} this.
     */
    setOptPrefix(optPrefix) {
        this.optPrefix = defaultValue(optPrefix, '');
        return this;
    }

    /**
     * Sets the separator between the short and the long name of an option.
     *
     * @param {?string} optSeparator the separator.
     * @return {Builder} this.
     */
    setOptSeparator(optSeparator) {
        this.optSeparator = defaultValue(optSeparator, '');
        return this;
    }

    /**
     * Sets the function that lays out the syntax of an option.
     *
     * @param {?function(OptionFormatter, ?boolean): string} syntaxFormatFunction the function.
     * @return {Builder} this.
     */
    setSyntaxFormatFunction(syntaxFormatFunction) {
        this.syntaxFormatFunction = syntaxFormatFunction;
        return this;
    }

    /**
     * Wraps an argument name in the delimiters of this builder.
     *
     * @param {?string} argName the argument name.
     * @return {string} the delimited argument name.
     */
    toArgName(argName) {
        return this.argNameDelimiters[0] + defaultValue(argName, '') + this.argNameDelimiters[1];
    }
}

/**
 * The definition of how to display Option attributes.
 */
export class OptionFormatter {
    /**
     * Constructs a formatter for an option.
     *
     * @param {import('../cli/Option.js').Option} option the option to format.
     * @param {Builder} builder the builder with the display values.
     */
    constructor(option, builder) {
        this.optionalDelimiters = builder.optionalDelimiters;
        this.argNameDelimiters = builder.argNameDelimiters;
        this.defaultArgName = builder.defaultArgName;
        this.optPrefix = builder.optPrefix;
        this.longOptPrefix = builder.longOptPrefix;
        this.optSeparator = builder.optSeparator;
        this.optArgSeparator = builder.optArgSeparator;
        this.deprecatedFormatFunction = builder.deprecatedFormatFunction;
        this.option = option;
        this.syntaxFormatFunction = builder.syntaxFormatFunction !== null ? builder.syntaxFormatFunction
            : (formatter, required) => {
                let buff = defaultValue(formatter.getOpt(), formatter.getLongOpt());
                const argName = formatter.getArgName();
                if (!isEmpty(argName)) {
                    buff += this.optArgSeparator + argName;
                }
                const requiredFlag = required === null || required === undefined
                    ? formatter.isRequired() : required;
                return requiredFlag ? buff : formatter.toOptional(buff);
            };
    }

    /**
     * Creates a builder.
     *
     * @return {Builder} a new builder.
     */
    static builder() {
        return new Builder();
    }

    /**
     * Creates a formatter with the default values for an option.
     *
     * @param {import('../cli/Option.js').Option} option the option to format.
     * @return {OptionFormatter} the formatter.
     */
    static from(option) {
        return new Builder().build(option);
    }

    /**
     * Gets the argument name, wrapped in its delimiters.
     *
     * @return {string} the argument name, empty when the option takes no argument.
     */
    getArgName() {
        return this.option.hasArg()
            ? this.argNameDelimiters[0] + defaultValue(this.option.getArgName(), this.defaultArgName)
                + this.argNameDelimiters[1]
            : '';
    }

    /**
     * Gets the short and the long name of the option, with their separator.
     *
     * @return {string} both names of the option.
     */
    getBothOpt() {
        const lOpt = this.getLongOpt();
        let sb = this.getOpt();
        if (sb.length > 0 && !isEmpty(lOpt)) {
            sb += this.optSeparator;
        }
        return sb + this.getLongOpt();
    }

    /**
     * Gets the description of the option, the one its deprecation calls for when it is deprecated.
     *
     * @return {string} the description.
     */
    getDescription() {
        return this.option.isDeprecated() ? this.deprecatedFormatFunction(this.option)
            : defaultValue(this.option.getDescription(), '');
    }

    /**
     * Gets the long name of the option with its prefix.
     *
     * @return {string} the long name, empty when the option has none.
     */
    getLongOpt() {
        return isEmpty(this.option.getLongOpt()) ? '' : this.longOptPrefix + this.option.getLongOpt();
    }

    /**
     * Gets the short name of the option with its prefix.
     *
     * @return {string} the short name, empty when the option has none.
     */
    getOpt() {
        return isEmpty(this.option.getOpt()) ? '' : this.optPrefix + this.option.getOpt();
    }

    /**
     * Gets the version the option was added in.
     *
     * @return {string} the version, or the long option prefix when the option does not say.
     */
    getSince() {
        return defaultValue(this.option.getSince(), DEFAULT_LONG_OPT_PREFIX);
    }

    /**
     * Tests whether the option is required.
     *
     * @return {boolean} whether the option is required.
     */
    isRequired() {
        return this.option.isRequired();
    }

    /**
     * Wraps text in the delimiters of an optional argument.
     *
     * @param {?string} text the text to wrap.
     * @return {string} the wrapped text, empty when there is no text.
     */
    toOptional(text) {
        if (isEmpty(text)) {
            return '';
        }
        return this.optionalDelimiters[0] + text + this.optionalDelimiters[1];
    }

    /**
     * Lays out the syntax of the option.
     *
     * @param {boolean} [isRequired] whether to lay the option out as a required one.
     * @return {string} the syntax of the option.
     */
    toSyntaxOption(isRequired) {
        return this.syntaxFormatFunction(this, isRequired === undefined ? this.isRequired() : isRequired);
    }
}
