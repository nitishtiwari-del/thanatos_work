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
 * The formatter of a single option, the port of
 * org.apache.commons.cli.help.OptionFormatter: the pieces of the help texts
 * one option contributes.
 */

import { isEmpty, defaultValue } from './util.js';
import { format } from '../java/formatter.js';

/** The delimiters around an argument name. */
const DEFAULT_ARG_NAME_DELIMITERS = ['<', '>'];

/** The delimiters around an optional part. */
const DEFAULT_OPTIONAL_DELIMITERS = ['[', ']'];

/** The name of an argument when the option gives none. */
export const DEFAULT_ARG_NAME = 'arg';

/** The "deprecated" notice with the description of the option. */
export const SIMPLE_DEPRECATED_FORMAT = (o) => `[Deprecated] ${defaultValue(o.getDescription(), '')}`;

/** The "deprecated" notice with the attributes of the option. */
export const COMPLEX_DEPRECATED_FORMAT = (o) => {
    let sb = '[Deprecated';
    const attr = o.getDeprecated();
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
    if (!isEmpty(o.getDescription())) {
        sb += ` ${o.getDescription()}`;
    }
    return sb;
};

/** The description of the option, whatever its deprecation. */
export const NO_DEPRECATED_FORMAT = (o) => defaultValue(o.getDescription(), '');

/** The prefix of a usage line. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';

/** The prefix of a short option. */
export const DEFAULT_OPT_PREFIX = '-';

/** The prefix of a long option. */
export const DEFAULT_LONG_OPT_PREFIX = '--';

/** The separator between the short and the long name. */
export const DEFAULT_OPT_SEPARATOR = ', ';

/** The separator between the option and its argument name. */
export const DEFAULT_OPT_ARG_SEPARATOR = ' ';

/**
 * Creates a new Builder.
 * @returns {Builder} a new Builder
 */
export function builder() {
    return new Builder();
}

/**
 * Creates an OptionFormatter for the option with the default settings.
 * @param {Object} option the option
 * @returns {OptionFormatter} the formatter
 */
export function from(option) {
    return new Builder().build(option);
}

/**
 * Builds OptionFormatter instances.
 */
export class Builder {
    /**
     * Constructs a new builder with the default settings, or with the settings
     * of the given formatter.
     * @param {OptionFormatter} [optionFormatter] the formatter to copy
     */
    constructor(optionFormatter) {
        if (optionFormatter === undefined) {
            /** The delimiters around an argument name. */
            this.argNameDelimiters = ['<', '>'];
            /** The name of an argument when the option gives none. */
            this.defaultArgName = DEFAULT_ARG_NAME;
            /** How a deprecated option's description is formatted. */
            this.deprecatedFormatFunction = NO_DEPRECATED_FORMAT;
            /** The prefix of a long option. */
            this.longOptPrefix = DEFAULT_LONG_OPT_PREFIX;
            /** The prefix of a short option. */
            this.optPrefix = DEFAULT_OPT_PREFIX;
            /** The separator between the short and the long name. */
            this.optSeparator = DEFAULT_OPT_SEPARATOR;
            /** The separator between the option and its argument name. */
            this.optArgSeparator = DEFAULT_OPT_ARG_SEPARATOR;
            /** The delimiters around an optional part. */
            this.optionalDelimiters = ['[', ']'];
            /** How the usage syntax of an option is formatted. */
            this.syntaxFormatFunction = null;
            return;
        }
        this.optionalDelimiters = [...optionFormatter.optionalDelimiters];
        this.argNameDelimiters = [...optionFormatter.argNameDelimiters];
        this.defaultArgName = optionFormatter.defaultArgName;
        this.optPrefix = optionFormatter.optPrefix;
        this.longOptPrefix = optionFormatter.longOptPrefix;
        this.optSeparator = optionFormatter.optSeparator;
        // The original's copy constructor leaves the argument separator at its
        // default; its defect is kept.
        this.optArgSeparator = DEFAULT_OPT_ARG_SEPARATOR;
        this.deprecatedFormatFunction = optionFormatter.deprecatedFormatFunction;
        this.syntaxFormatFunction = optionFormatter.syntaxFormatFunction;
    }

    /**
     * Builds an OptionFormatter for the option with this builder's settings.
     * @param {Object} option the option
     * @returns {OptionFormatter} the formatter
     */
    build(option) {
        return new OptionFormatter(option, this);
    }

    /**
     * Returns null, the way the original's get() does.
     * @returns {null} always null
     */
    get() {
        return null;
    }

    /**
     * Sets the delimiters around an argument name.
     * @param {?string} begin the delimiter before the name
     * @param {?string} end the delimiter after the name
     * @returns {Builder} this instance
     */
    setArgumentNameDelimiters(begin, end) {
        this.argNameDelimiters[0] = defaultValue(begin, '');
        this.argNameDelimiters[1] = defaultValue(end, '');
        return this;
    }

    /**
     * Sets the name of an argument when the option gives none.
     * @param {?string} name the argument name
     * @returns {Builder} this instance
     */
    setDefaultArgName(name) {
        this.defaultArgName = defaultValue(name, DEFAULT_ARG_NAME);
        return this;
    }

    /**
     * Sets how a deprecated option's description is formatted.
     * @param {Function} deprecatedFormatFunction the format function
     * @returns {Builder} this instance
     */
    setDeprecatedFormatFunction(deprecatedFormatFunction) {
        this.deprecatedFormatFunction = deprecatedFormatFunction;
        return this;
    }

    /**
     * Sets the prefix of a long option.
     * @param {?string} prefix the prefix
     * @returns {Builder} this instance
     */
    setLongOptPrefix(prefix) {
        this.longOptPrefix = defaultValue(prefix, '');
        return this;
    }

    /**
     * Sets the separator between the option and its argument name.
     * @param {?string} optArgSeparator the separator
     * @returns {Builder} this instance
     */
    setOptArgSeparator(optArgSeparator) {
        this.optArgSeparator = defaultValue(optArgSeparator, '');
        return this;
    }

    /**
     * Sets the delimiters around an optional part.
     * @param {?string} begin the delimiter before the part
     * @param {?string} end the delimiter after the part
     * @returns {Builder} this instance
     */
    setOptionalDelimiters(begin, end) {
        this.optionalDelimiters[0] = defaultValue(begin, '');
        this.optionalDelimiters[1] = defaultValue(end, '');
        return this;
    }

    /**
     * Sets the prefix of a short option.
     * @param {?string} optPrefix the prefix
     * @returns {Builder} this instance
     */
    setOptPrefix(optPrefix) {
        this.optPrefix = defaultValue(optPrefix, '');
        return this;
    }

    /**
     * Sets the separator between the short and the long name.
     * @param {?string} optSeparator the separator
     * @returns {Builder} this instance
     */
    setOptSeparator(optSeparator) {
        this.optSeparator = defaultValue(optSeparator, '');
        return this;
    }

    /**
     * Sets how the usage syntax of an option is formatted.
     * @param {Function} syntaxFormatFunction the format function
     * @returns {Builder} this instance
     */
    setSyntaxFormatFunction(syntaxFormatFunction) {
        this.syntaxFormatFunction = syntaxFormatFunction;
        return this;
    }

    /**
     * Renders the argument name with this builder's delimiters.
     * @param {?string} argName the argument name
     * @returns {string} the argument name with its delimiters
     */
    toArgName(argName) {
        return this.argNameDelimiters[0] + defaultValue(argName, '') + this.argNameDelimiters[1];
    }
}

/**
 * The formatter of a single option: its names, its argument name, its
 * description and its part of the usage syntax.
 */
export class OptionFormatter {
    /**
     * The builder of the formatters.
     * @type {typeof Builder}
     */
    static Builder = Builder;

    /**
     * Creates a new builder.
     * @returns {Builder} a new builder
     */
    static builder() {
        return builder();
    }

    /**
     * Constructs the formatter from an option with the default builder.
     * @param {Object} option the option to format
     * @returns {OptionFormatter} the formatter for the option
     */
    static from(option) {
        return from(option);
    }

    /**
     * Constructs a new formatter for the option with the builder's settings.
     * @param {Object} option the option
     * @param {Builder} builder the builder
     */
    constructor(option, builder) {
        /** The delimiters around an optional part. */
        this.optionalDelimiters = builder.optionalDelimiters;
        /** The delimiters around an argument name. */
        this.argNameDelimiters = builder.argNameDelimiters;
        /** The name of an argument when the option gives none. */
        this.defaultArgName = builder.defaultArgName;
        /** The prefix of a short option. */
        this.optPrefix = builder.optPrefix;
        /** The prefix of a long option. */
        this.longOptPrefix = builder.longOptPrefix;
        /** The separator between the short and the long name. */
        this.optSeparator = builder.optSeparator;
        /** The separator between the option and its argument name. */
        this.optArgSeparator = builder.optArgSeparator;
        /** How a deprecated option's description is formatted. */
        this.deprecatedFormatFunction = builder.deprecatedFormatFunction;
        /** The option. */
        this.option = option;
        /** How the usage syntax of an option is formatted. */
        this.syntaxFormatFunction = builder.syntaxFormatFunction !== null && builder.syntaxFormatFunction !== undefined
            ? builder.syntaxFormatFunction
            : (o, required) => {
                let buff = defaultValue(o.getOpt(), o.getLongOpt());
                const argName = o.getArgName();
                if (!isEmpty(argName)) {
                    buff += o.optArgSeparator + argName;
                }
                const requiredFlg = required === null || required === undefined ? o.isRequired() : required;
                return requiredFlg ? buff : o.toOptional(buff);
            };
    }

    /**
     * The argument name of the option with its delimiters, or the empty string
     * when the option takes no argument.
     * @returns {string} the argument name
     */
    getArgName() {
        return this.option.hasArg()
            ? this.argNameDelimiters[0] + defaultValue(this.option.getArgName(), this.defaultArgName)
                + this.argNameDelimiters[1]
            : '';
    }

    /**
     * The short and the long name of the option, separated by this formatter's
     * separator.
     * @returns {string} both names
     */
    getBothOpt() {
        const lOpt = this.getLongOpt();
        let sb = this.getOpt();
        if (sb.length > 0 && !isEmpty(lOpt)) {
            sb += this.optSeparator;
        }
        // sb will not be empty as Option requires at least one of opt or longOpt.
        return sb + this.getLongOpt();
    }

    /**
     * The description of the option, formatted with the deprecation format
     * function when the option is deprecated.
     * @returns {string} the description
     */
    getDescription() {
        return this.option.isDeprecated()
            ? this.deprecatedFormatFunction(this.option) : defaultValue(this.option.getDescription(), '');
    }

    /**
     * The long name of the option with its prefix, or the empty string.
     * @returns {string} the long name
     */
    getLongOpt() {
        return isEmpty(this.option.getLongOpt()) ? '' : this.longOptPrefix + this.option.getLongOpt();
    }

    /**
     * The short name of the option with its prefix, or the empty string.
     * @returns {string} the short name
     */
    getOpt() {
        return isEmpty(this.option.getOpt()) ? '' : this.optPrefix + this.option.getOpt();
    }

    /**
     * The version the option was added in, or the long option prefix when the
     * option gives none.
     * @returns {string} the version
     */
    getSince() {
        return defaultValue(this.option.getSince(), DEFAULT_LONG_OPT_PREFIX);
    }

    /**
     * Tests whether the option is required.
     * @returns {boolean} whether the option is required
     */
    isRequired() {
        return this.option.isRequired();
    }

    /**
     * Wraps the text in the delimiters of an optional part.
     * @param {string} text the text
     * @returns {string} the wrapped text
     */
    toOptional(text) {
        if (isEmpty(text)) {
            return '';
        }
        return this.optionalDelimiters[0] + text + this.optionalDelimiters[1];
    }

    /**
     * The part of the usage syntax this option contributes, with the
     * requirement of the option.
     * @returns {string} the usage syntax
     */
    toSyntaxOption() {
        return this.toSyntaxOptionWithRequired(this.isRequired());
    }

    /**
     * The part of the usage syntax this option contributes.
     * @param {boolean} isRequired whether the option is required
     * @returns {string} the usage syntax
     */
    toSyntaxOptionWithRequired(isRequired) {
        return this.syntaxFormatFunction(this, isRequired);
    }
}
