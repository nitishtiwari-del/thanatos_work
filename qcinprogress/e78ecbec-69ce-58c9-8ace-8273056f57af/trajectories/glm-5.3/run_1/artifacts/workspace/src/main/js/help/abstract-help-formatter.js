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
 * The base of the help formatters, the port of
 * org.apache.commons.cli.help.AbstractHelpFormatter.
 */

import { builder as optionFormatterBuilder } from './option-formatter.js';
import { systemOut } from './text-help-appendable.js';
import { defaultValue, isEmpty } from './util.js';
import { Options } from '../cli/options.js';
import { NullPointerException, IllegalArgumentException } from '../java/errors.js';
import { compareToIgnoreCase } from '../java/strings.js';

/**
 * The comparator the options are sorted with by default: by their keys,
 * ignoring case.
 * @param {Object} opt1 the first option
 * @param {Object} opt2 the second option
 * @returns {number} the order of the two options
 */
export function DEFAULT_COMPARATOR(opt1, opt2) {
    return compareToIgnoreCase(opt1.getKey(), opt2.getKey());
}

/** The separator of the options of a group in the usage syntax. */
export const DEFAULT_OPTION_GROUP_SEPARATOR = ' | ';

/** The prefix of a usage line. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';

/**
 * The builder of the help formatters.
 */
export class Builder {
    /**
     * Constructs a new builder.
     */
    constructor() {
        /** The comparator the options are sorted with. */
        this.comparator = DEFAULT_COMPARATOR;
        /** The appendable the help is written to. */
        this.helpAppendable = systemOut();
        /** The builder of the formatters of the options. */
        this.optionFormatBuilder = optionFormatterBuilder();
        /** The separator of the options of a group. */
        this.optionGroupSeparator = DEFAULT_OPTION_GROUP_SEPARATOR;
    }

    /**
     * Gets the comparator the options are sorted with.
     * @returns {Function} the comparator
     */
    getComparator() {
        return this.comparator;
    }

    /**
     * Gets the appendable the help is written to.
     * @returns {Object} the appendable
     */
    getHelpAppendable() {
        return this.helpAppendable;
    }

    /**
     * Gets the builder of the formatters of the options.
     * @returns {Object} the option format builder
     */
    getOptionFormatBuilder() {
        return this.optionFormatBuilder;
    }

    /**
     * Gets the separator of the options of a group.
     * @returns {string} the separator
     */
    getOptionGroupSeparator() {
        return this.optionGroupSeparator;
    }

    /**
     * Sets the comparator the options are sorted with.
     * @param {Function} comparator the comparator
     * @returns {Builder} this instance
     */
    setComparator(comparator) {
        this.comparator = comparator;
        return this;
    }

    /**
     * Sets the appendable the help is written to; the system output when
     * null is given.
     * @param {?Object} helpAppendable the appendable
     * @returns {Builder} this instance
     */
    setHelpAppendable(helpAppendable) {
        this.helpAppendable = helpAppendable !== null && helpAppendable !== undefined
            ? helpAppendable : systemOut();
        return this;
    }

    /**
     * Sets the builder of the formatters of the options; a fresh builder when
     * null is given.
     * @param {?Object} optionFormatBuilder the option format builder
     * @returns {Builder} this instance
     */
    setOptionFormatBuilder(optionFormatBuilder) {
        this.optionFormatBuilder = optionFormatBuilder !== null && optionFormatBuilder !== undefined
            ? optionFormatBuilder : optionFormatterBuilder();
        return this;
    }

    /**
     * Sets the separator of the options of a group.
     * @param {?string} optionGroupSeparator the separator
     * @returns {Builder} this instance
     */
    setOptionGroupSeparator(optionGroupSeparator) {
        this.optionGroupSeparator = defaultValue(optionGroupSeparator, '');
        return this;
    }
}

/**
 * The base of the help formatters: the usage syntax, the help of the options
 * and the table of options.
 */
export class AbstractHelpFormatter {
    /**
     * Constructs a new formatter from the builder's settings.
     * @param {Builder} builder the builder
     */
    constructor(builder) {
        /** The appendable the help is written to. */
        this.helpAppendable = requireNonNull(builder.getHelpAppendable(), 'helpAppendable');
        /** The builder of the formatters of the options. */
        this.optionFormatBuilder = requireNonNull(builder.getOptionFormatBuilder(), 'optionFormatBuilder');
        /** The comparator the options are sorted with. */
        this.comparator = requireNonNull(builder.getComparator(), 'comparator');
        /** The separator of the options of a group. */
        this.optionGroupSeparator = defaultValue(builder.getOptionGroupSeparator(), '');
        /** The prefix of a usage line. */
        this.syntaxPrefix = DEFAULT_SYNTAX_PREFIX;
    }

    /**
     * Gets the comparator the options are sorted with.
     * @returns {Function} the comparator
     */
    getComparator() {
        return this.comparator;
    }

    /**
     * Gets the appendable the help is written to.
     * @returns {Object} the appendable
     */
    getHelpAppendable() {
        return this.helpAppendable;
    }

    /**
     * Gets the builder of the formatters of the options.
     * @returns {Object} the option format builder
     */
    getOptionFormatBuilder() {
        return this.optionFormatBuilder;
    }

    /**
     * Gets the formatter of a single option.
     * @param {Object} option the option
     * @returns {Object} the formatter
     */
    getOptionFormatter(option) {
        return this.optionFormatBuilder.build(option);
    }

    /**
     * Gets the separator of the options of a group.
     * @returns {string} the separator
     */
    getOptionGroupSeparator() {
        return this.optionGroupSeparator;
    }

    /**
     * Gets the appendable the help is written to.
     * @returns {Object} the appendable
     */
    getSerializer() {
        return this.helpAppendable;
    }

    /**
     * Gets the prefix of a usage line.
     * @returns {string} the prefix
     */
    getSyntaxPrefix() {
        return this.syntaxPrefix;
    }

    /**
     * Prints the help of the command line over the options of an iterable.
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {?string} header the header
     * @param {Object[]} options the options
     * @param {?string} footer the footer
     * @param {boolean} autoUsage whether the usage syntax is printed
     */
    printHelpIterable(cmdLineSyntax, header, options, footer, autoUsage) {
        const optionsObject = new Options();
        for (const option of options) {
            optionsObject.addOption(option);
        }
        this.printHelpOptions(cmdLineSyntax, header, optionsObject, footer, autoUsage);
    }

    /**
     * Prints the help of the command line over the options.
     * @param {string} cmdLineSyntax the syntax of the command line
     * @param {?string} header the header
     * @param {Options} options the options
     * @param {?string} footer the footer
     * @param {boolean} autoUsage whether the usage syntax is printed
     * @throws {IllegalArgumentException} when the command line syntax is empty
     */
    printHelpOptions(cmdLineSyntax, header, options, footer, autoUsage) {
        if (isEmpty(cmdLineSyntax)) {
            throw new IllegalArgumentException('cmdLineSyntax not provided');
        }
        if (autoUsage) {
            this.helpAppendable.appendParagraphFormat('%s %s %s',
                [this.syntaxPrefix, cmdLineSyntax, this.toSyntaxOptions(options)]);
        } else {
            this.helpAppendable.appendParagraphFormat('%s %s', [this.syntaxPrefix, cmdLineSyntax]);
        }
        if (!isEmpty(header)) {
            this.helpAppendable.appendParagraph(header);
        }
        this.helpAppendable.appendTable(this.getTableDefinition(options.getOptions()));
        if (!isEmpty(footer)) {
            this.helpAppendable.appendParagraph(footer);
        }
    }

    /**
     * Prints the table of the options, whichever iterable they are in.
     * @param {Object[]|Options|Object} options the options, or a table of them
     */
    printOptions(options) {
        if (options instanceof Options) {
            this.printOptionsTable(this.getTableDefinition(options.getOptions()));
        } else if (typeof options.columnTextStyles === 'function') {
            this.printOptionsTable(options);
        } else {
            this.printOptionsTable(this.getTableDefinition(options));
        }
    }

    /**
     * Prints the table of the options.
     * @param {Object} tableDefinition the table
     */
    printOptionsTable(tableDefinition) {
        this.helpAppendable.appendTable(tableDefinition);
    }

    /**
     * Sets the prefix of a usage line.
     * @param {string} prefix the prefix
     */
    setSyntaxPrefix(prefix) {
        this.syntaxPrefix = prefix;
    }

    /**
     * The options, sorted with this formatter's comparator.
     * @param {?Object[]|?Options} options the options
     * @returns {Object[]} the sorted options
     */
    sort(options) {
        if (options instanceof Options) {
            return this.sortIterable(options === null || options === undefined ? null : options.getOptions());
        }
        return this.sortIterable(options);
    }

    /**
     * The options of the iterable, sorted with this formatter's comparator.
     * @param {?Object[]} options the options
     * @returns {Object[]} the sorted options
     */
    sortIterable(options) {
        const result = [];
        if (options !== null && options !== undefined) {
            for (const option of options) {
                result.push(option);
            }
            if (this.comparator === null || this.comparator === undefined) {
                // List.sort(null) fails on the first comparison TimSort makes
                if (result.length > 1) {
                    throw new NullPointerException();
                }
            } else {
                result.sort(this.comparator);
            }
        }
        return result;
    }

    /**
     * Renders the argument name with the delimiters of the option format
     * builder.
     * @param {?string} argName the argument name
     * @returns {string} the argument name with its delimiters
     */
    toArgName(argName) {
        return this.optionFormatBuilder.toArgName(argName);
    }

    /**
     * The usage syntax of the options.
     * @param {Object[]|Options} options the options
     * @returns {string} the usage syntax
     */
    toSyntaxOptions(options) {
        if (options instanceof Options) {
            return this.toSyntaxOptionsWithLookup(options.getOptions(), (o) => options.getOptionGroup(o));
        }
        return this.toSyntaxOptionsWithLookup(options, () => null);
    }

    /**
     * The usage syntax of the options, with the group of every option looked
     * up.
     * @param {Object[]} options the options
     * @param {Function} lookup the lookup of the group of an option
     * @returns {string} the usage syntax
     */
    toSyntaxOptionsWithLookup(options, lookup) {
        // list of groups that have been processed.
        const processedGroups = [];
        const optList = this.sortIterable(options);
        let buff = '';
        let prefix = '';
        // iterate over the options
        for (const option of optList) {
            // get the next Option
            // check if the option is part of an OptionGroup
            const optionGroup = lookup(option);
            // if the option is part of a group
            if (optionGroup !== null && optionGroup !== undefined) {
                // and if the group has not already been processed
                if (!processedGroups.some((g) => g === optionGroup)) {
                    // add the group to the processed list
                    processedGroups.push(optionGroup);
                    // add the usage clause
                    buff += prefix + this.toSyntaxOptionsOfGroup(optionGroup);
                    prefix = ' ';
                }
                // otherwise the option was displayed in the group previously so ignore it.
            }
            // if the Option is not part of an OptionGroup
            else {
                buff += prefix + this.optionFormatBuilder.build(option).toSyntaxOption();
                prefix = ' ';
            }
        }
        return buff;
    }

    /**
     * The usage syntax of the options of a group.
     * @param {Object} group the group
     * @returns {string} the usage syntax
     */
    toSyntaxOptionsOfGroup(group) {
        let buff = '';
        const optList = this.sortIterable(group.getOptions());
        let formatter = null;
        // for each option in the OptionGroup
        for (let i = 0; i < optList.length; i++) {
            formatter = this.optionFormatBuilder.build(optList[i]);
            // whether the option is required or not is handled at group level
            buff += formatter.toSyntaxOptionWithRequired(true);
            if (i < optList.length - 1) {
                buff += this.optionGroupSeparator;
            }
        }
        if (formatter !== null) {
            return group.isRequired() ? buff : formatter.toOptional(buff);
        }
        return ''; // there were no entries in the group.
    }
}

/**
 * Throws a NullPointerException when the value is null, the way
 * Objects.requireNonNull does.
 * @param {*} v the value
 * @param {string} message the message
 * @returns {*} the value
 */
function requireNonNull(v, message) {
    if (v === null || v === undefined) {
        throw new NullPointerException(message);
    }
    return v;
}

