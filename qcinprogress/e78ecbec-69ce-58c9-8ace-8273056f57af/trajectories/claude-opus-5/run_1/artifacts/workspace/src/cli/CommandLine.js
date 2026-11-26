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
 * Represents a list of arguments parsed against a {@link Options} descriptor.
 *
 * <p>
 * It allows querying of a boolean {@code hasOption(String optionName)}, in addition to retrieving the
 * {@code getOptionValue(String optionName)} for options requiring arguments.
 * </p>
 *
 * <p>
 * The queries take the option they are about as its short name, its name, the option itself or the group it belongs
 * to. A Java {@code char} and a Java {@code String} are both a JavaScript string, and the overloads that take a
 * {@code char} pass it on as a string of one character, so the two collapse into one method here.
 * </p>
 *
 * @module
 */

import { JavaArray } from '../java/values.js';
import { JavaProperties } from '../java/collections.js';
import { Option } from './Option.js';
import { OptionGroup } from './OptionGroup.js';
import { ParseException } from './ParseException.js';
import { println, printlnErr } from '../java/system.js';
import { nullPointer, requireNonNull } from '../java/errors.js';
import { stripLeadingHyphens } from './Util.js';

/**
 * The handler of deprecated options a command line uses when none is given: it prints the notice of the option to
 * standard output.
 *
 * @param {Option} option the deprecated option.
 */
export const DEPRECATED_HANDLER = option => println(option.toDeprecatedString());

/**
 * Turns a default value or a supplier of one into a supplier, which is what the command line works with.
 *
 * @param {*} defaultValue the default value, a supplier of it, or nothing at all.
 * @return {function(): *} the supplier.
 */
function toSupplier(defaultValue) {
    if (defaultValue === undefined) {
        return () => null;
    }
    if (typeof defaultValue === 'function') {
        return defaultValue;
    }
    return () => defaultValue;
}

/**
 * Builds {@code CommandLine} instances.
 */
export class Builder {
    /** Constructs a new instance. */
    constructor() {
        this.args = [];
        this.options = [];
        this.deprecatedHandler = DEPRECATED_HANDLER;
    }

    /**
     * Adds a left-over unrecognized option or argument.
     *
     * @param {?string} arg the unrecognized option or argument.
     * @return {Builder} this.
     */
    addArg(arg) {
        if (arg !== null) {
            this.args.push(arg);
        }
        return this;
    }

    /**
     * Adds an option to the command line.
     *
     * @param {?Option} option the processed option.
     * @return {Builder} this.
     */
    addOption(option) {
        if (option !== null) {
            this.options.push(option);
        }
        return this;
    }

    /**
     * Creates the new instance.
     *
     * @return {CommandLine} the new instance.
     */
    build() {
        return this.get();
    }

    /**
     * Creates the new instance.
     *
     * @return {CommandLine} the new instance.
     */
    get() {
        return new CommandLine(this.args, this.options, this.deprecatedHandler);
    }

    /**
     * Sets the deprecated option handler.
     *
     * @param {?function(Option): void} deprecatedHandler the handler.
     * @return {Builder} this.
     */
    setDeprecatedHandler(deprecatedHandler) {
        this.deprecatedHandler = deprecatedHandler;
        return this;
    }
}

/**
 * Represents a list of arguments parsed against an {@link Options} descriptor.
 */
export class CommandLine {
    /**
     * Constructs a new instance.
     *
     * @param {string[]} [args] the left-over arguments.
     * @param {Option[]} [options] the processed options.
     * @param {?function(Option): void} [deprecatedHandler] the deprecated option handler.
     */
    constructor(args = [], options = [], deprecatedHandler = DEPRECATED_HANDLER) {
        this.args = requireNonNull(args, 'args');
        this.options = requireNonNull(options, 'options');
        this.deprecatedHandler = deprecatedHandler;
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
     * Adds a left-over unrecognized option or argument.
     *
     * @param {?string} arg the unrecognized option or argument.
     */
    addArg(arg) {
        if (arg !== null) {
            this.args.push(arg);
        }
    }

    /**
     * Adds an option to the command line.
     *
     * @param {?Option} option the processed option.
     */
    addOption(option) {
        if (option !== null) {
            this.options.push(option);
        }
    }

    /**
     * Gets any left-over non-recognized options and arguments.
     *
     * @return {string[]} remaining items passed in but not parsed as a list.
     */
    getArgList() {
        return this.args;
    }

    /**
     * Gets any left-over non-recognized options and arguments.
     *
     * @return {string[]} remaining items passed in but not parsed as an array.
     */
    getArgs() {
        return [...this.args];
    }

    /**
     * Gets the number of times an option appeared on the command line.
     *
     * @param {string|?Option} option the option or its name.
     * @return {number} the number of times the option appeared.
     */
    getOptionCount(option) {
        const target = typeof option === 'string' ? this.resolveOption(option) : option;
        return this.options.filter(candidate => target !== null && candidate.equals(target)).length;
    }

    /**
     * Gets the {@code Object} type of this {@code Option}.
     *
     * @param {?string} optionName the name of the option.
     * @return {*} the value of the option converted to its type, or null when the conversion failed.
     */
    getOptionObject(optionName) {
        try {
            return this.getParsedOptionValue(optionName);
        } catch (error) {
            if (error instanceof ParseException) {
                printlnErr(`Exception found converting ${optionName} to desired type: ${error.getMessage()}`);
                return null;
            }
            throw error;
        }
    }

    /**
     * Gets the option properties of an option, read as a list of key and value pairs.
     *
     * @param {?string|Option} option the option or its name.
     * @return {JavaProperties} the Properties mapped by the option.
     */
    getOptionProperties(option) {
        const props = new JavaProperties();
        this.options.forEach(processedOption => {
            if (!(option instanceof Option) && option === null) {
                nullPointer();
            }
            const matches = option instanceof Option
                ? processedOption.equals(option)
                : option === processedOption.getOpt() || option === processedOption.getLongOpt();
            if (matches) {
                this.processPropertiesFromValues(props, processedOption.getValuesList());
            }
        });
        return props;
    }

    /**
     * Gets an array of the processed {@link Option}s.
     *
     * @return {Option[]} an array of the processed {@link Option}s.
     */
    getOptions() {
        return [...this.options];
    }

    /**
     * Gets the first argument of an option, or a default when the option has none.
     *
     * @param {?string|Option|OptionGroup} option the option, its name or the group it belongs to.
     * @param {?string|function(): ?string} [defaultValue] the default value or a supplier of it.
     * @return {?string} the value of the argument, or the default.
     */
    getOptionValue(option, defaultValue) {
        const values = this.getOptionValues(option);
        const answer = values === null ? null : values[0];
        if (defaultValue === undefined) {
            return answer;
        }
        return answer !== null ? answer : toSupplier(defaultValue)();
    }

    /**
     * Gets the array of values of an option.
     *
     * @param {?string|Option|OptionGroup} option the option, its name or the group it belongs to.
     * @return {?string[]} the values of the argument, or null when the option is not set.
     */
    getOptionValues(option) {
        if (option instanceof OptionGroup) {
            return option.isSelected() ? this.getOptionValues(option.getSelected()) : null;
        }
        const target = option instanceof Option ? option : this.resolveOption(option);
        if (target === null) {
            return null;
        }
        const values = [];
        this.options.forEach(processedOption => {
            if (processedOption.equals(target)) {
                if (target.isDeprecated()) {
                    this.handleDeprecated(target);
                }
                values.push(...processedOption.getValuesList());
            }
        });
        return values.length === 0 ? null : values;
    }

    /**
     * Gets a version of this option converted to a particular type.
     *
     * @param {?string|Option|OptionGroup} option the option, its name or the group it belongs to.
     * @param {*} [defaultValue] the default value or a supplier of it.
     * @return {*} the value parsed into a particular object, or the default.
     */
    getParsedOptionValue(option, defaultValue) {
        const supplier = toSupplier(defaultValue);
        if (option instanceof OptionGroup) {
            return option.isSelected() ? this.getParsedOptionValue(option.getSelected(), supplier) : supplier();
        }
        const target = option instanceof Option ? option : this.resolveOption(option);
        if (target === null) {
            return supplier();
        }
        const value = this.getOptionValue(target);
        try {
            if (value === null) {
                return supplier();
            }
            return target.getConverter()(value);
        } catch (error) {
            throw ParseException.wrap(error);
        }
    }

    /**
     * Gets a version of this option converted to an array of a particular type.
     *
     * @param {?string|Option|OptionGroup} option the option, its name or the group it belongs to.
     * @param {*} [defaultValue] the default values or a supplier of them.
     * @return {*} the values parsed into an array of objects, or the default.
     */
    getParsedOptionValues(option, defaultValue) {
        const supplier = toSupplier(defaultValue);
        if (option instanceof OptionGroup) {
            return option.isSelected() ? this.getParsedOptionValues(option.getSelected(), supplier) : supplier();
        }
        const target = option instanceof Option ? option : this.resolveOption(option);
        if (target === null) {
            return supplier();
        }
        const clazz = target.getType();
        const values = this.getOptionValues(target);
        if (values === null) {
            return supplier();
        }
        try {
            return new JavaArray(clazz.arrayClass().getName(),
                values.map(value => clazz.cast(target.getConverter()(value))));
        } catch (error) {
            throw ParseException.wrap(error);
        }
    }

    /**
     * Handles a deprecated option.
     *
     * @param {Option} option a deprecated option.
     */
    handleDeprecated(option) {
        if (this.deprecatedHandler !== null && this.deprecatedHandler !== undefined) {
            this.deprecatedHandler(option);
        }
    }

    /**
     * Tests whether an option has been set.
     *
     * @param {?string|Option|OptionGroup} option the option, its name or the group it belongs to.
     * @return {boolean} whether the option has been set.
     */
    hasOption(option) {
        if (option instanceof OptionGroup) {
            return option.isSelected() ? this.hasOption(option.getSelected()) : false;
        }
        const target = option instanceof Option ? option : this.resolveOption(option);
        if (target === null) {
            return false;
        }
        const result = this.options.some(candidate => candidate.equals(target));
        if (result && target.isDeprecated()) {
            this.handleDeprecated(target);
        }
        return result;
    }

    /**
     * Returns an iterator over the Option members of this CommandLine.
     *
     * @return {Iterator<Option>} an iterator over the processed {@link Option} members.
     */
    iterator() {
        return this.options[Symbol.iterator]();
    }

    /**
     * Reads a list of values as pairs of a key and a value into properties.
     *
     * @param {JavaProperties} props the properties to fill.
     * @param {string[]} values the values to read.
     */
    processPropertiesFromValues(props, values) {
        for (let i = 0; i < values.length; i += 2) {
            props.put(values[i], i + 1 < values.length ? values[i + 1] : 'true');
        }
    }

    /**
     * Retrieves the option object given the long or short option as a String.
     *
     * @param {?string} optionName short or long name of the option, may be null.
     * @return {?Option} Canonicalized option.
     */
    resolveOption(optionName) {
        const actual = stripLeadingHyphens(optionName);
        if (actual !== null && actual !== undefined) {
            return this.options.find(option => actual === option.getOpt() || actual === option.getLongOpt()) ?? null;
        }
        return null;
    }
}
