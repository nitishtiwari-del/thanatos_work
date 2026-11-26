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
 * Represents a list of arguments parsed against an Options descriptor. The
 * port of org.apache.commons.cli.CommandLine.
 */

import { Option } from './option.js';
import { OptionGroup } from './option-group.js';
import { ParseException } from './parse-exception.js';
import { stripLeadingHyphens } from './util.js';
import { Properties } from '../java/hashtable.js';
import { JArray, JClass } from '../java/numbers.js';
import { stderrln, stdoutln } from '../java/system.js';
import { JavaError } from '../java/errors.js';
import { equals as objectsEqual } from '../java/objects.js';

/**
 * A consumer that prints an Option to System.out: the default handler of the
 * builders.
 * @param {Option} o the deprecated option
 */
export function DEPRECATED_HANDLER(o) {
    stdoutln(o.toDeprecatedString());
}

/**
 * A nested builder class to create a CommandLine instance using descriptive
 * methods.
 */
export class Builder {
    /**
     * Constructs a new instance.
     */
    constructor() {
        /** The unrecognized options/arguments */
        this.args = [];
        /** The processed options */
        this.options = [];
        /** Deprecated Option handler. */
        this.deprecatedHandler = DEPRECATED_HANDLER;
    }

    /**
     * Adds a left-over unrecognized option/argument.
     * @param {?string} arg the unrecognized option/argument
     * @returns {Builder} this Builder instance for method chaining
     */
    addArg(arg) {
        if (arg !== null && arg !== undefined) {
            this.args.push(arg);
        }
        return this;
    }

    /**
     * Adds an option to the command line. The values of the option are stored.
     * @param {?Option} option the processed option
     * @returns {Builder} this Builder instance for method chaining
     */
    addOption(option) {
        if (option !== null && option !== undefined) {
            this.options.push(option);
        }
        return this;
    }

    /**
     * Creates a new instance.
     * @returns {CommandLine} a new instance
     * @deprecated Use get().
     */
    build() {
        return this.get();
    }

    /**
     * Creates a new instance.
     * @returns {CommandLine} a new instance
     */
    get() {
        return new CommandLine(this.args, this.options, this.deprecatedHandler);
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
}

/**
 * Creates a new builder.
 * @returns {Builder} a new builder
 */
export function builder() {
    return new Builder();
}

/**
 * The command line the parsers build: the left-over arguments and the options
 * that were parsed.
 */
export class CommandLine {
    /**
     * Creates a command line, or an empty one when built without arguments,
     * the way the original's deprecated no-argument constructor does.
     * @param {string[]} [args] the unrecognized options/arguments
     * @param {Option[]} [options] the processed options
     * @param {?Function} [deprecatedHandler] the deprecated option handler
     */
    constructor(args, options, deprecatedHandler) {
        /** The unrecognized options/arguments */
        this.args = args === undefined ? [] : args;
        /** The processed options */
        this.options = options === undefined ? [] : options;
        /** The deprecated option handler. */
        this.deprecatedHandler = deprecatedHandler === undefined
            ? DEPRECATED_HANDLER
            : deprecatedHandler;
    }

    /**
     * Adds a left-over unrecognized option/argument.
     * @param {?string} arg the unrecognized option/argument
     */
    addArg(arg) {
        if (arg !== null && arg !== undefined) {
            this.args.push(arg);
        }
    }

    /**
     * Adds an option to the command line. The values of the option are stored.
     * @param {?Option} option the processed option
     */
    addOption(option) {
        if (option !== null && option !== undefined) {
            this.options.push(option);
        }
    }

    /**
     * Gets the first element or null if values is null.
     */
    first(values) {
        return values === null || values === undefined ? null : values[0];
    }

    /**
     * Gets the value the supplier supplies, or null for a null supplier.
     */
    get(supplier) {
        return supplier === null || supplier === undefined ? null : supplier();
    }

    /**
     * Gets any left-over non-recognized options and arguments.
     * @returns {string[]} remaining items passed in but not parsed as a List
     */
    getArgList() {
        return this.args;
    }

    /**
     * Gets any left-over non-recognized options and arguments.
     * @returns {string[]} remaining items passed in but not parsed as an array
     */
    getArgs() {
        return [...this.args];
    }

    /**
     * Gets the number of times this option appears in the command line.
     * @param {string} optionChar the character name of the option
     * @returns {number} Number of times the option is present
     */
    getOptionCountChar(optionChar) {
        return this.getOptionCountByName(String(optionChar));
    }

    /**
     * Gets the number of times this option appears in the command line.
     * @param {?Option} option the option
     * @returns {number} Number of times the option is present
     */
    getOptionCount(option) {
        let count = 0;
        for (const opt of this.options) {
            if (objectsEqual(opt, option)) {
                count++;
            }
        }
        return count;
    }

    /**
     * Gets the number of times this option appears in the command line.
     * @param {?string} optionName the name of the option
     * @returns {number} Number of times the option is present
     */
    getOptionCountByName(optionName) {
        return this.getOptionCount(this.resolveOption(optionName));
    }

    /**
     * Gets the Object type of this Option.
     * @param {string} optionChar the name of the option
     * @returns {Object} the type of opt
     * @deprecated due to System.err message; use getParsedOptionValue(char) instead
     */
    getOptionObjectChar(optionChar) {
        return this.getOptionObject(String(optionChar));
    }

    /**
     * Gets the Object type of this Option.
     * @param {?string} optionName the name of the option
     * @returns {Object} the type of this Option
     * @deprecated due to System.err message; use getParsedOptionValue(String) instead
     */
    getOptionObject(optionName) {
        try {
            return this.getParsedOptionValueByName(optionName);
        } catch (pe) {
            if (pe instanceof ParseException) {
                stderrln(`Exception found converting ${optionName} to desired type: ${pe.getMessage()}`);
                return null;
            }
            throw pe;
        }
    }

    /**
     * Gets the map of values associated to the option.
     * @param {?Option} option the option
     * @returns {Properties} The Properties mapped by the option, never null
     */
    getOptionPropertiesOf(option) {
        const props = new Properties();
        for (const processedOption of this.options) {
            if (processedOption.equals(option)) {
                this.processPropertiesFromValues(props, processedOption.getValuesList());
            }
        }
        return props;
    }

    /**
     * Gets the map of values associated to the option.
     * @param {?string} optionName the name of the option
     * @returns {Properties} The Properties mapped by the option, never null
     */
    getOptionProperties(optionName) {
        const props = new Properties();
        for (const option of this.options) {
            if (optionName === option.getOpt() || optionName === option.getLongOpt()) {
                this.processPropertiesFromValues(props, option.getValuesList());
            }
        }
        return props;
    }

    /**
     * Gets an array of the processed Options.
     * @returns {Option[]} an array of the processed Options
     */
    getOptions() {
        return [...this.options];
    }

    /**
     * Gets the first argument, if any, of this option.
     * @param {string} optionChar the character name of the option
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise null
     */
    getOptionValueChar(optionChar) {
        return this.getOptionValueByName(String(optionChar));
    }

    /**
     * Gets the argument, if any, of an option.
     * @param {string} optionChar character name of the option
     * @param {?string} defaultValue is the default value to be returned if the option is not specified
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise defaultValue
     */
    getOptionValueCharDefault(optionChar, defaultValue) {
        return this.getOptionValueByNameSupplier(String(optionChar), () => defaultValue);
    }

    /**
     * Gets the argument, if any, of an option.
     * @param {string} optionChar the character name of the option
     * @param {?Function} defaultValue is a supplier for the default value to be returned if the option is not specified
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise defaultValue
     */
    getOptionValueCharSupplier(optionChar, defaultValue) {
        return this.getOptionValueByNameSupplier(String(optionChar), defaultValue);
    }

    /**
     * Gets the first argument, if any, of this option.
     * @param {?Option} option the option
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise null
     */
    getOptionValue(option) {
        return this.first(this.getOptionValuesOf(option));
    }

    /**
     * Gets the first argument, if any, of an option.
     * @param {?Option} option the option
     * @param {?string} defaultValue is the default value to be returned if the option is not specified
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise defaultValue
     */
    getOptionValueDefault(option, defaultValue) {
        return this.getOptionValueSupplier(option, () => defaultValue);
    }

    /**
     * Gets the first argument, if any, of an option.
     * @param {?Option} option the option
     * @param {?Function} defaultValue is a supplier for the default value to be returned if the option is not specified
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise defaultValue
     */
    getOptionValueSupplier(option, defaultValue) {
        const answer = this.getOptionValue(option);
        return answer !== null && answer !== undefined ? answer : this.get(defaultValue);
    }

    /**
     * Gets the first argument, if any, of this option group.
     * @param {?OptionGroup} optionGroup the option group
     * @returns {?string} Value of the argument if option group is selected, and has an argument, otherwise null
     */
    getOptionValueOfGroup(optionGroup) {
        return this.first(this.getOptionValuesOfGroup(optionGroup));
    }

    /**
     * Gets the first argument, if any, of an option group.
     * @param {?OptionGroup} optionGroup the option group
     * @param {?string} defaultValue the default value to be returned if the option group is not selected
     * @returns {?string} Value of the argument if option group is selected, and has an argument, otherwise defaultValue
     */
    getOptionValueOfGroupDefault(optionGroup, defaultValue) {
        return this.getOptionValueOfGroupSupplier(optionGroup, () => defaultValue);
    }

    /**
     * Gets the first argument, if any, of an option group.
     * @param {?OptionGroup} optionGroup the option group
     * @param {?Function} defaultValue is a supplier for the default value to be returned if the option group is not selected
     * @returns {?string} Value of the argument if option group is selected, and has an argument, otherwise defaultValue
     */
    getOptionValueOfGroupSupplier(optionGroup, defaultValue) {
        const answer = this.getOptionValueOfGroup(optionGroup);
        return answer !== null && answer !== undefined ? answer : this.get(defaultValue);
    }

    /**
     * Gets the first argument, if any, of this option.
     * @param {?string} optionName the name of the option
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise null
     */
    getOptionValueByName(optionName) {
        return this.getOptionValue(this.resolveOption(optionName));
    }

    /**
     * Gets the first argument, if any, of an option.
     * @param {?string} optionName name of the option
     * @param {?string} defaultValue is the default value to be returned if the option is not specified
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise defaultValue
     */
    getOptionValueByNameDefault(optionName, defaultValue) {
        return this.getOptionValueSupplier(this.resolveOption(optionName), () => defaultValue);
    }

    /**
     * Gets the first argument, if any, of an option.
     * @param {?string} optionName name of the option
     * @param {?Function} defaultValue is a supplier for the default value to be returned if the option is not specified
     * @returns {?string} Value of the argument if option is set, and has an argument, otherwise defaultValue
     */
    getOptionValueByNameSupplier(optionName, defaultValue) {
        return this.getOptionValueSupplier(this.resolveOption(optionName), defaultValue);
    }

    /**
     * Gets the array of values, if any, of an option.
     * @param {string} optionChar character name of the option
     * @returns {?string[]} Values of the argument if option is set, and has an argument, otherwise null
     */
    getOptionValuesChar(optionChar) {
        return this.getOptionValuesByName(String(optionChar));
    }

    /**
     * Gets the array of values, if any, of an option.
     * @param {?Option} option the option
     * @returns {?string[]} Values of the argument if option is set, and has an argument, otherwise null
     */
    getOptionValuesOf(option) {
        if (option === null || option === undefined) {
            return null;
        }
        const values = [];
        for (const processedOption of this.options) {
            if (processedOption.equals(option)) {
                if (option.isDeprecated()) {
                    this.handleDeprecated(option);
                }
                for (const value of processedOption.getValuesList()) {
                    values.push(value);
                }
            }
        }
        return values.length === 0 ? null : values;
    }

    /**
     * Gets the array of values, if any, of an option group.
     * @param {?OptionGroup} optionGroup the option group
     * @returns {?string[]} Values of the argument if option group is selected, and has an argument, otherwise null
     */
    getOptionValuesOfGroup(optionGroup) {
        if (optionGroup === null || optionGroup === undefined || !optionGroup.isSelected()) {
            return null;
        }
        return this.getOptionValuesByName(optionGroup.getSelected());
    }

    /**
     * Gets the array of values, if any, of an option.
     * @param {?string} optionName string name of the option
     * @returns {?string[]} Values of the argument if option is set, and has an argument, otherwise null
     */
    getOptionValuesByName(optionName) {
        return this.getOptionValuesOf(this.resolveOption(optionName));
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {string} optionChar the name of the option
     * @returns {Object} the value parsed into a particular object or null if the option is not set
     */
    getParsedOptionValueChar(optionChar) {
        return this.getParsedOptionValueByName(String(optionChar));
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {string} optionChar the name of the option
     * @param {?Function} defaultValue the supplier of the value to return if opt is not set
     * @returns {Object} the value parsed into a particular object or the defaultValue if the option is not set
     */
    getParsedOptionValueCharSupplier(optionChar, defaultValue) {
        return this.getParsedOptionValueByNameSupplier(String(optionChar), defaultValue);
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {string} optionChar the name of the option
     * @param {Object} defaultValue the default value to return if opt is not set
     * @returns {Object} the value parsed into a particular object or the defaultValue if the option is not set
     */
    getParsedOptionValueCharDefault(optionChar, defaultValue) {
        return this.getParsedOptionValueByNameDefault(String(optionChar), defaultValue);
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {?Option} option the option
     * @returns {Object} the value parsed into a particular object or null if the option is not set
     */
    getParsedOptionValue(option) {
        return this.getParsedOptionValueSupplier(option, () => null);
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {?Option} option the option
     * @param {?Function} defaultValue the supplier of the value to return if opt is not set
     * @returns {Object} the value parsed into a particular object or the defaultValue if the option is not set
     */
    getParsedOptionValueSupplier(option, defaultValue) {
        if (option === null || option === undefined) {
            return this.get(defaultValue);
        }
        const res = this.getOptionValue(option);
        try {
            if (res === null || res === undefined) {
                return this.get(defaultValue);
            }
            return option.getConverter()(res);
        } catch (e) {
            throw ParseException.wrap(javaError(e));
        }
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {?Option} option the option
     * @param {Object} defaultValue the default value to return if opt is not set
     * @returns {Object} the value parsed into a particular object or the defaultValue if the option is not set
     */
    getParsedOptionValueDefault(option, defaultValue) {
        return this.getParsedOptionValueSupplier(option, () => defaultValue);
    }

    /**
     * Gets a version of this OptionGroup converted to a particular type.
     * @param {?OptionGroup} optionGroup the option group
     * @returns {Object} the value parsed into a particular object or null if no option in the OptionGroup is set
     */
    getParsedOptionValueOfGroup(optionGroup) {
        return this.getParsedOptionValueOfGroupSupplier(optionGroup, () => null);
    }

    /**
     * Gets a version of this OptionGroup converted to a particular type.
     * @param {?OptionGroup} optionGroup the option group
     * @param {?Function} defaultValue the supplier of the value to return if opt is not set
     * @returns {Object} the value parsed into a particular object or the defaultValue if no option in the OptionGroup is set
     */
    getParsedOptionValueOfGroupSupplier(optionGroup, defaultValue) {
        if (optionGroup === null || optionGroup === undefined || !optionGroup.isSelected()) {
            return this.get(defaultValue);
        }
        return this.getParsedOptionValueByNameSupplier(optionGroup.getSelected(), defaultValue);
    }

    /**
     * Gets a version of this OptionGroup converted to a particular type.
     * @param {?OptionGroup} optionGroup the option group
     * @param {Object} defaultValue the default value to return if an option is not selected
     * @returns {Object} the value parsed into a particular object or the defaultValue if no option in the OptionGroup is set
     */
    getParsedOptionValueOfGroupDefault(optionGroup, defaultValue) {
        return this.getParsedOptionValueOfGroupSupplier(optionGroup, () => defaultValue);
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {?string} optionName the name of the option
     * @returns {Object} the value parsed into a particular object or null if the option is not set
     */
    getParsedOptionValueByName(optionName) {
        return this.getParsedOptionValue(this.resolveOption(optionName));
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {?string} optionName the name of the option
     * @param {?Function} defaultValue the supplier of the value to return if opt is not set
     * @returns {Object} the value parsed into a particular object or the defaultValue if the option is not set
     */
    getParsedOptionValueByNameSupplier(optionName, defaultValue) {
        return this.getParsedOptionValueSupplier(this.resolveOption(optionName), defaultValue);
    }

    /**
     * Gets a version of this Option converted to a particular type.
     * @param {?string} optionName the name of the option
     * @param {Object} defaultValue the default value to return if opt is not set
     * @returns {Object} the value parsed into a particular object or the defaultValue if the option is not set
     */
    getParsedOptionValueByNameDefault(optionName, defaultValue) {
        return this.getParsedOptionValueDefault(this.resolveOption(optionName), defaultValue);
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {string} optionChar the name of the option
     * @returns {?JArray} the values parsed into an array of objects or null if the option is not set
     */
    getParsedOptionValuesChar(optionChar) {
        return this.getParsedOptionValuesByName(String(optionChar));
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {string} optionChar the name of the option
     * @param {?Function} defaultValue the supplier of the value to return if opt is not set
     * @returns {?JArray} the values parsed into an array of objects or the defaultValue if the option is not set
     */
    getParsedOptionValuesCharSupplier(optionChar, defaultValue) {
        return this.getParsedOptionValuesByNameSupplier(String(optionChar), defaultValue);
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {string} optionChar the name of the option
     * @param {?JArray} defaultValue the default value to return if opt is not set
     * @returns {?JArray} the values parsed into an array of objects or the defaultValue if the option is not set
     */
    getParsedOptionValuesCharDefault(optionChar, defaultValue) {
        return this.getParsedOptionValuesByNameDefault(String(optionChar), defaultValue);
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {?Option} option the option
     * @returns {?JArray} the values parsed into an array of objects or null if the option is not set
     */
    getParsedOptionValues(option) {
        return this.getParsedOptionValuesSupplier(option, () => null);
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {?Option} option the option
     * @param {?Function} defaultValue the supplier of the value to return if opt is not set
     * @returns {?JArray} the values parsed into an array of objects or the defaultValue if the option is not set
     */
    getParsedOptionValuesSupplier(option, defaultValue) {
        if (option === null || option === undefined) {
            return this.get(defaultValue);
        }
        const clazz = option.getType();
        const values = this.getOptionValuesOf(option);
        if (values === null || values === undefined) {
            return this.get(defaultValue);
        }
        const result = arrayInstance(clazz, values.length);
        try {
            for (let i = 0; i < values.length; i++) {
                result.items[i] = clazz.cast(option.getConverter()(values[i]));
            }
            return result;
        } catch (e) {
            throw ParseException.wrap(javaError(e));
        }
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {?Option} option the option
     * @param {?JArray} defaultValue the default value to return if opt is not set
     * @returns {?JArray} the values parsed into an array of objects or the defaultValue if the option is not set
     */
    getParsedOptionValuesDefault(option, defaultValue) {
        return this.getParsedOptionValuesSupplier(option, () => defaultValue);
    }

    /**
     * Gets a version of this OptionGroup converted to an array of a particular type.
     * @param {?OptionGroup} optionGroup the option group
     * @returns {?JArray} the values parsed into an array of objects or null if no option in the OptionGroup is set
     */
    getParsedOptionValuesOfGroup(optionGroup) {
        return this.getParsedOptionValuesOfGroupSupplier(optionGroup, () => null);
    }

    /**
     * Gets a version of this OptionGroup converted to an array of a particular type.
     * @param {?OptionGroup} optionGroup the option group
     * @param {?Function} defaultValue the supplier of the value to return if opt is not set
     * @returns {?JArray} the values parsed into an array of objects or the defaultValue if no option in the OptionGroup is set
     */
    getParsedOptionValuesOfGroupSupplier(optionGroup, defaultValue) {
        if (optionGroup === null || optionGroup === undefined || !optionGroup.isSelected()) {
            return this.get(defaultValue);
        }
        return this.getParsedOptionValuesByNameSupplier(optionGroup.getSelected(), defaultValue);
    }

    /**
     * Gets a version of this OptionGroup converted to an array of a particular type.
     * @param {?OptionGroup} optionGroup the option group
     * @param {?JArray} defaultValue the default value to return if an option is not selected
     * @returns {?JArray} the values parsed into an array of objects or the defaultValue if no option in the OptionGroup is set
     */
    getParsedOptionValuesOfGroupDefault(optionGroup, defaultValue) {
        return this.getParsedOptionValuesOfGroupSupplier(optionGroup, () => defaultValue);
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {?string} optionName the name of the option
     * @returns {?JArray} the values parsed into an array of objects or null if the option is not set
     */
    getParsedOptionValuesByName(optionName) {
        return this.getParsedOptionValues(this.resolveOption(optionName));
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {?string} optionName the name of the option
     * @param {?Function} defaultValue the supplier of the value to return if opt is not set
     * @returns {?JArray} the values parsed into an array of objects or the defaultValue if the option is not set
     */
    getParsedOptionValuesByNameSupplier(optionName, defaultValue) {
        return this.getParsedOptionValuesSupplier(this.resolveOption(optionName), defaultValue);
    }

    /**
     * Gets a version of this Option converted to an array of a particular type.
     * @param {?string} optionName the name of the option
     * @param {?JArray} defaultValue the default value to return if opt is not set
     * @returns {?JArray} the values parsed into an array of objects or the defaultValue if the option is not set
     */
    getParsedOptionValuesByNameDefault(optionName, defaultValue) {
        return this.getParsedOptionValuesDefault(this.resolveOption(optionName), defaultValue);
    }

    /**
     * Handles deprecated options.
     * @param {Option} option a deprecated option
     */
    handleDeprecated(option) {
        if (this.deprecatedHandler !== null && this.deprecatedHandler !== undefined) {
            this.deprecatedHandler(option);
        }
    }

    /**
     * Tests to see if an option has been set.
     * @param {string} optionChar character name of the option
     * @returns {boolean} true if set, false if not
     */
    hasOptionChar(optionChar) {
        return this.hasOptionByName(String(optionChar));
    }

    /**
     * Tests to see if an option has been set.
     * @param {?Option} option the option to check
     * @returns {boolean} true if set, false if not
     */
    hasOption(option) {
        const result = this.options.some((opt) => opt.equals(option));
        if (result && option.isDeprecated()) {
            this.handleDeprecated(option);
        }
        return result;
    }

    /**
     * Tests to see if an option has been set.
     * @param {?OptionGroup} optionGroup the option group to check
     * @returns {boolean} true if set, false if not
     */
    hasOptionGroup(optionGroup) {
        if (optionGroup === null || optionGroup === undefined || !optionGroup.isSelected()) {
            return false;
        }
        return this.hasOptionByName(optionGroup.getSelected());
    }

    /**
     * Tests to see if an option has been set.
     * @param {?string} optionName Short name of the option
     * @returns {boolean} true if set, false if not
     */
    hasOptionByName(optionName) {
        return this.hasOption(this.resolveOption(optionName));
    }

    /**
     * Returns an iterator over the Option members of CommandLine.
     * @returns {Option[]} an Iterator over the processed Option members of this CommandLine
     */
    iterator() {
        return [...this.options];
    }

    /**
     * Parses a list of values as properties. All odd numbered values are property
     * keys and even numbered values are property values. If there are an odd
     * number of values the last value is assumed to be a boolean with a value of
     * "true".
     * @param {Properties} props the properties to update
     * @param {string[]} values the list of values to parse
     */
    processPropertiesFromValues(props, values) {
        for (let i = 0; i < values.length; i += 2) {
            props.put(values[i], i + 1 < values.length ? values[i + 1] : 'true');
        }
    }

    /**
     * Retrieves the option object given the long or short option as a String.
     * @param {?string} optionName short or long name of the option, may be null
     * @returns {?Option} Canonicalized option
     */
    resolveOption(optionName) {
        const actual = stripLeadingHyphens(optionName);
        if (actual !== null && actual !== undefined) {
            for (const opt of this.options) {
                if (actual === opt.getOpt() || actual === opt.getLongOpt()) {
                    return opt;
                }
            }
        }
        return null;
    }
}

/**
 * The array Array.newInstance(clazz, length) builds.
 * @param {Object} clazz the component class
 * @param {number} length the number of elements
 * @returns {JArray} the new array
 */
function arrayInstance(clazz, length) {
    return new JArray(arrayClassOf(clazz), new Array(length));
}

/** The array classes the values the parsers build belong to, by name. */
const ARRAY_CLASSES = new Map();

/**
 * The Class object of an array of the given component class, as the JVM names
 * it: an array of a reference type is "[L" plus its binary name plus ";".
 * @param {Object} clazz the component class
 * @returns {JClass} the array class
 */
function arrayClassOf(clazz) {
    const component = clazz.getName();
    const name = component.startsWith('[') ? `[${component}` : `[L${component};`;
    let arrayClass = ARRAY_CLASSES.get(name);
    if (arrayClass === undefined) {
        arrayClass = new JClass(name, false, (o) => o instanceof JArray && o.getClass() === arrayClass, true);
        ARRAY_CLASSES.set(name, arrayClass);
    }
    return arrayClass;
}

/**
 * Rethrows the exception when it is not one of the Java exceptions a catch of
 * Exception sees, so that the port's own faults surface.
 * @param {*} e the exception
 * @returns {JavaError} the Java exception
 */
function javaError(e) {
    if (!(e instanceof JavaError)) {
        throw e;
    }
    return e;
}
