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
 * The class that drives the help output: it sorts the options, lays out their syntax and hands the parts of the help
 * page to a {@link HelpAppendable}.
 *
 * @module
 */

import { defaultValue, isEmpty } from './Util.js';
import { OptionFormatter } from './OptionFormatter.js';
import { Options } from '../cli/Options.js';
import { StringBuilder } from '../java/lang.js';
import { TextHelpAppendable } from './TextHelpAppendable.js';
import { IllegalArgumentException, requireNonNull } from '../java/errors.js';
import { compareToIgnoreCase } from '../java/lang.js';
import { print } from '../java/system.js';

/**
 * The comparator that sorts options by their key, ignoring case.
 *
 * @param {import('../cli/Option.js').Option} opt1 the first option.
 * @param {import('../cli/Option.js').Option} opt2 the second option.
 * @return {number} the order of the two options.
 */
export const DEFAULT_COMPARATOR = (opt1, opt2) => compareToIgnoreCase(opt1.getKey(), opt2.getKey());

/** The default separator between the options of a group. */
export const DEFAULT_OPTION_GROUP_SEPARATOR = ' | ';

/** The default prefix of the syntax line. */
export const DEFAULT_SYNTAX_PREFIX = 'usage: ';

/**
 * Creates the appendable that writes to standard output, the one a formatter uses when it is given no other.
 *
 * @return {TextHelpAppendable} the appendable.
 */
export function systemOut() {
    return new TextHelpAppendable({
        append(text, start, end) {
            // Buffering the whole page and printing it at once would change nothing that can be seen, because the
            // stream of the command collects everything anyway.
            const value = text === null ? 'null' : text;
            print(start === undefined ? value : new StringBuilder().append(value, start, end).toString());
            return this;
        },
    });
}

/**
 * Builds help formatters.
 */
export class Builder {
    /** Constructs a builder with the default values. */
    constructor() {
        this.comparator = DEFAULT_COMPARATOR;
        this.helpAppendable = systemOut();
        this.optionFormatBuilder = OptionFormatter.builder();
        this.optionGroupSeparator = DEFAULT_OPTION_GROUP_SEPARATOR;
    }

    /**
     * Gets the comparator that sorts the options.
     *
     * @return {?function(import('../cli/Option.js').Option, import('../cli/Option.js').Option): number} the
     *         comparator.
     */
    getComparator() {
        return this.comparator;
    }

    /**
     * Gets the appendable the help is written to.
     *
     * @return {*} the appendable.
     */
    getHelpAppendable() {
        return this.helpAppendable;
    }

    /**
     * Gets the builder of the option formatters.
     *
     * @return {*} the builder.
     */
    getOptionFormatBuilder() {
        return this.optionFormatBuilder;
    }

    /**
     * Gets the separator between the options of a group.
     *
     * @return {?string} the separator.
     */
    getOptionGroupSeparator() {
        return this.optionGroupSeparator;
    }

    /**
     * Sets the comparator that sorts the options.
     *
     * @param {?function(import('../cli/Option.js').Option, import('../cli/Option.js').Option): number} comparator the
     *        comparator.
     * @return {Builder} this.
     */
    setComparator(comparator) {
        this.comparator = comparator;
        return this;
    }

    /**
     * Sets the appendable the help is written to.
     *
     * @param {*} helpAppendable the appendable, or null for the one that writes to standard output.
     * @return {Builder} this.
     */
    setHelpAppendable(helpAppendable) {
        this.helpAppendable = helpAppendable !== null && helpAppendable !== undefined ? helpAppendable : systemOut();
        return this;
    }

    /**
     * Sets the builder of the option formatters.
     *
     * @param {*} optionFormatBuilder the builder, or null for the default one.
     * @return {Builder} this.
     */
    setOptionFormatBuilder(optionFormatBuilder) {
        this.optionFormatBuilder = optionFormatBuilder !== null && optionFormatBuilder !== undefined
            ? optionFormatBuilder : OptionFormatter.builder();
        return this;
    }

    /**
     * Sets the separator between the options of a group.
     *
     * @param {?string} optionGroupSeparator the separator.
     * @return {Builder} this.
     */
    setOptionGroupSeparator(optionGroupSeparator) {
        this.optionGroupSeparator = defaultValue(optionGroupSeparator, '');
        return this;
    }
}

/**
 * The base of the help formatters.
 */
export class AbstractHelpFormatter {
    /**
     * Constructs a formatter from a builder.
     *
     * @param {Builder} builder the builder.
     */
    constructor(builder) {
        this.helpAppendable = requireNonNull(builder.getHelpAppendable(), 'helpAppendable');
        this.optionFormatBuilder = requireNonNull(builder.getOptionFormatBuilder(), 'optionFormatBuilder');
        this.comparator = requireNonNull(builder.getComparator(), 'comparator');
        this.optionGroupSeparator = defaultValue(builder.getOptionGroupSeparator(), '');
        this.syntaxPrefix = DEFAULT_SYNTAX_PREFIX;
    }

    /**
     * Gets the comparator that sorts the options.
     *
     * @return {function(import('../cli/Option.js').Option, import('../cli/Option.js').Option): number} the
     *         comparator.
     */
    getComparator() {
        return this.comparator;
    }

    /**
     * Gets the appendable the help is written to.
     *
     * @return {*} the appendable.
     */
    getHelpAppendable() {
        return this.helpAppendable;
    }

    /**
     * Gets the builder of the option formatters.
     *
     * @return {*} the builder.
     */
    getOptionFormatBuilder() {
        return this.optionFormatBuilder;
    }

    /**
     * Gets the formatter of an option.
     *
     * @param {import('../cli/Option.js').Option} option the option.
     * @return {OptionFormatter} the formatter.
     */
    getOptionFormatter(option) {
        return this.optionFormatBuilder.build(option);
    }

    /**
     * Gets the separator between the options of a group.
     *
     * @return {string} the separator.
     */
    getOptionGroupSeparator() {
        return this.optionGroupSeparator;
    }

    /**
     * Gets the appendable the help is written to.
     *
     * @return {*} the appendable.
     */
    getSerializer() {
        return this.helpAppendable;
    }

    /**
     * Gets the prefix of the syntax line.
     *
     * @return {?string} the prefix.
     */
    getSyntaxPrefix() {
        return this.syntaxPrefix;
    }

    /**
     * Gets the table that lays out a list of options.
     *
     * @param {Array<import('../cli/Option.js').Option>} options the options.
     * @return {import('./TableDefinition.js').TableDefinition} the table.
     */
    getTableDefinition(options) {
        void options;
        throw new Error('getTableDefinition must be implemented by a subclass');
    }

    /**
     * Prints the help for a command line.
     *
     * @param {?string} cmdLineSyntax the syntax of the command line.
     * @param {?string} header the text to print before the options.
     * @param {Options|Array<import('../cli/Option.js').Option>} options the options to describe.
     * @param {?string} footer the text to print after the options.
     * @param {boolean} autoUsage whether to print the syntax of the options on the syntax line.
     */
    printHelp(cmdLineSyntax, header, options, footer, autoUsage) {
        if (!(options instanceof Options)) {
            const optionsObject = new Options();
            options.forEach(option => optionsObject.addOption(option));
            this.printHelp(cmdLineSyntax, header, optionsObject, footer, autoUsage);
            return;
        }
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
     * Prints the options, as a list of options, an {@link Options} or a table.
     *
     * @param {Options|Array<import('../cli/Option.js').Option>|import('./TableDefinition.js').TableDefinition}
     *        options the options or the table to print.
     */
    printOptions(options) {
        if (options instanceof Options) {
            this.printOptions(options.getOptions());
            return;
        }
        if (Array.isArray(options)) {
            this.printOptions(this.getTableDefinition(options));
            return;
        }
        this.helpAppendable.appendTable(options);
    }

    /**
     * Sets the prefix of the syntax line.
     *
     * @param {?string} prefix the prefix.
     */
    setSyntaxPrefix(prefix) {
        this.syntaxPrefix = prefix;
    }

    /**
     * Sorts a list of options with the comparator of this formatter.
     *
     * @param {?Options|?Array<import('../cli/Option.js').Option>} options the options to sort.
     * @return {Array<import('../cli/Option.js').Option>} the sorted options.
     */
    sort(options) {
        if (options instanceof Options) {
            return this.sort(options.getOptions());
        }
        const result = [];
        if (options !== null && options !== undefined) {
            options.forEach(option => result.push(option));
            result.sort(this.comparator);
        }
        return result;
    }

    /**
     * Wraps an argument name in the delimiters of the option formatters.
     *
     * @param {?string} argName the argument name.
     * @return {string} the delimited argument name.
     */
    toArgName(argName) {
        return this.optionFormatBuilder.toArgName(argName);
    }

    /**
     * Lays out the syntax of a list of options, of an {@link Options} or of one group.
     *
     * @param {Options|Array<import('../cli/Option.js').Option>|import('../cli/OptionGroup.js').OptionGroup} options
     *        the options to lay out.
     * @param {function(import('../cli/Option.js').Option): ?import('../cli/OptionGroup.js').OptionGroup} [lookup] the
     *        function that finds the group of an option.
     * @return {string} the syntax of the options.
     */
    toSyntaxOptions(options, lookup) {
        if (options instanceof Options) {
            return this.toSyntaxOptions(options.getOptions(), option => options.getOptionGroup(option));
        }
        if (!Array.isArray(options)) {
            return this.toGroupSyntaxOptions(options);
        }
        const find = lookup === undefined ? () => null : lookup;
        const processedGroups = [];
        const optList = this.sort(options);
        let buff = '';
        let prefix = '';
        for (const option of optList) {
            const optionGroup = find(option);
            if (optionGroup !== null) {
                if (!processedGroups.includes(optionGroup)) {
                    processedGroups.push(optionGroup);
                    buff += prefix + this.toGroupSyntaxOptions(optionGroup);
                    prefix = ' ';
                }
            } else {
                buff += prefix + this.optionFormatBuilder.build(option).toSyntaxOption();
                prefix = ' ';
            }
        }
        return buff;
    }

    /**
     * Lays out the syntax of the options of one group, the overload of {@code toSyntaxOptions} that takes a group.
     *
     * @param {import('../cli/OptionGroup.js').OptionGroup} group the group to lay out.
     * @return {string} the syntax of the group.
     */
    toGroupSyntaxOptions(group) {
        let buff = '';
        const optList = this.sort(group.getOptions());
        let formatter = null;
        for (let i = 0; i < optList.length; i++) {
            formatter = this.optionFormatBuilder.build(optList[i]);
            buff += formatter.toSyntaxOption(true);
            if (i < optList.length - 1) {
                buff += this.optionGroupSeparator;
            }
        }
        if (formatter !== null) {
            return group.isRequired() ? buff : formatter.toOptional(buff);
        }
        return '';
    }
}
