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
 * Describes a single command-line option. It maintains information regarding the short-name of the option, the
 * long-name, if any exists, a flag indicating if an argument is required for this option, and a self-documenting
 * description of the option.
 *
 * @module
 */

import { APOS, EQUAL, NUL, SP } from './Char.js';
import {
    IllegalArgumentException,
    IllegalStateException,
    UnsupportedOperationException,
    requireNonNull,
} from '../java/errors.js';
import { arrayHashCode, charAt, listGet, stringHashCode } from '../java/lang.js';
import { DEFAULT as DEFAULT_DEPRECATED } from './DeprecatedAttributes.js';
import { STRING } from '../java/classes.js';
import { getDefault } from './TypeHandler.js';
import { validate } from './OptionValidator.js';

/** Specifies the number of argument values has not been specified. */
export const UNINITIALIZED = -1;

/** Specifies the number of argument values is infinite. */
export const UNLIMITED_VALUES = -2;

/**
 * Returns the type to use, which is {@code String} when none was given.
 *
 * @param {?import('../java/classes.js').JavaClass} type the type.
 * @return {import('../java/classes.js').JavaClass} the type, never null.
 */
function toType(type) {
    return type === null || type === undefined ? STRING : type;
}

/**
 * Builds {@code Option} instances.
 *
 * <p>
 * The attributes the builder collects live in one object, so that the methods that set them may carry the names of
 * the Java API.
 * </p>
 */
export class Builder {
    /**
     * Constructs a new builder for an option with the given short name.
     *
     * @param {?string} option the short name of the option.
     */
    constructor(option) {
        this.attributes = {
            argCount: UNINITIALIZED,
            argName: null,
            converter: null,
            deprecated: null,
            description: null,
            longOption: null,
            option: null,
            optionalArg: false,
            required: false,
            since: null,
            type: STRING,
            valueSeparator: NUL,
        };
        this.option(option);
    }

    /**
     * Sets the display name for the argument value.
     *
     * @param {?string} argName the display name for the argument value.
     * @return {Builder} this.
     */
    argName(argName) {
        this.attributes.argName = argName;
        return this;
    }

    /**
     * Constructs an Option with the values declared by this Builder.
     *
     * @return {Option} the new Option.
     */
    build() {
        return this.get();
    }

    /**
     * Sets the converter for the option.
     *
     * @param {?function(string): *} converter the converter.
     * @return {Builder} this.
     */
    converter(converter) {
        this.attributes.converter = converter;
        return this;
    }

    /**
     * Marks this option as deprecated.
     *
     * @param {?import('./DeprecatedAttributes.js').DeprecatedAttributes} [deprecated] the deprecation attributes.
     * @return {Builder} this.
     */
    deprecated(deprecated = DEFAULT_DEPRECATED) {
        this.attributes.deprecated = deprecated;
        return this;
    }

    /**
     * Sets the description for this option.
     *
     * @param {?string} description the description of the option.
     * @return {Builder} this.
     */
    desc(description) {
        this.attributes.description = description;
        return this;
    }

    /**
     * Constructs an Option with the values declared by this Builder.
     *
     * @return {Option} the new Option.
     */
    get() {
        return new Option(this);
    }

    /**
     * Indicates that the option requires an argument.
     *
     * @param {boolean} [hasArg] whether the option requires an argument.
     * @return {Builder} this.
     */
    hasArg(hasArg = true) {
        this.attributes.argCount = hasArg ? 1 : UNINITIALIZED;
        return this;
    }

    /**
     * Indicates that the option can have unlimited argument values.
     *
     * @return {Builder} this.
     */
    hasArgs() {
        this.attributes.argCount = UNLIMITED_VALUES;
        return this;
    }

    /**
     * Sets the long name of the Option.
     *
     * @param {?string} longOption the long name of the Option.
     * @return {Builder} this.
     */
    longOpt(longOption) {
        this.attributes.longOption = longOption;
        return this;
    }

    /**
     * Sets the number of argument values the Option can take.
     *
     * @param {number} argCount the number of argument values.
     * @return {Builder} this.
     */
    numberOfArgs(argCount) {
        this.attributes.argCount = argCount;
        return this;
    }

    /**
     * Sets the name of the Option.
     *
     * @param {?string} option the name of the Option.
     * @return {Builder} this.
     * @throws {IllegalArgumentException} if there are any non valid Option characters in {@code option}.
     */
    option(option) {
        this.attributes.option = validate(option === undefined ? null : option);
        return this;
    }

    /**
     * Sets whether the Option can have an optional argument.
     *
     * @param {boolean} optionalArg whether the Option can have an optional argument.
     * @return {Builder} this.
     */
    optionalArg(optionalArg) {
        if (optionalArg && this.attributes.argCount === UNINITIALIZED) {
            this.attributes.argCount = 1;
        }
        this.attributes.optionalArg = optionalArg;
        return this;
    }

    /**
     * Marks this Option as required.
     *
     * @param {boolean} [required] whether the Option is required.
     * @return {Builder} this.
     */
    required(required = true) {
        this.attributes.required = required;
        return this;
    }

    /**
     * Sets the version when this option was added.
     *
     * @param {?string} since the version when this option was added.
     * @return {Builder} this.
     */
    since(since) {
        this.attributes.since = since;
        return this;
    }

    /**
     * Sets the type of the Option.
     *
     * @param {?import('../java/classes.js').JavaClass} type the type of the Option.
     * @return {Builder} this.
     */
    type(type) {
        this.attributes.type = toType(type);
        return this;
    }

    /**
     * Sets the value separator.
     *
     * @param {string} [valueSeparator] the value separator, one character.
     * @return {Builder} this.
     */
    valueSeparator(valueSeparator = EQUAL) {
        this.attributes.valueSeparator = valueSeparator;
        return this;
    }
}

/**
 * Spreads the arguments of the three public constructors over the four of the widest one.
 *
 * @param {Array<*>} args the arguments the constructor was called with.
 * @return {Array<*>} the short name, the long name, the argument flag and the description.
 */
function constructorArguments(args) {
    if (args.length === 2) {
        return [args[0], null, false, args[1]];
    }
    if (args.length === 3) {
        return [args[0], null, args[1], args[2]];
    }
    return args;
}

/**
 * Describes a single command-line option.
 */
export class Option {
    /**
     * Constructs an Option from a builder, or from a short name, a long name, an argument flag and a description.
     *
     * @param {...*} args the builder, or the arguments of one of the three public constructors.
     */
    constructor(...args) {
        this.argCount = UNINITIALIZED;
        this.argName = null;
        this.converter = null;
        this.deprecated = null;
        this.description = null;
        this.longOption = null;
        this.option = null;
        this.optionalArg = false;
        this.required = false;
        this.since = null;
        this.type = STRING;
        this.values = [];
        this.valueSeparator = NUL;
        if (args[0] instanceof Builder) {
            const attributes = args[0].attributes;
            if (attributes.option === null && attributes.longOption === null) {
                throw new IllegalStateException('Either opt or longOpt must be specified');
            }
            Object.assign(this, attributes);
            return;
        }
        const [option, longOption, hasArg, description] = constructorArguments(args);
        this.option = validate(option);
        this.longOption = longOption;
        if (hasArg) {
            this.argCount = 1;
        }
        this.description = description;
    }

    /**
     * Returns a builder for an Option.
     *
     * @param {?string} [option] the short name of the Option.
     * @return {Builder} a new builder.
     */
    static builder(option = null) {
        return new Builder(option);
    }

    /**
     * Tests whether the option can accept more arguments.
     *
     * @return {boolean} false if the maximum number of arguments is reached.
     */
    acceptsArg() {
        return (this.hasArg() || this.hasArgs() || this.hasOptionalArg())
            && (this.argCount <= 0 || this.values.length < this.argCount);
    }

    /**
     * Adds a value to this Option.
     *
     * @param {string} value the value to add.
     */
    add(value) {
        if (!this.acceptsArg()) {
            throw new IllegalArgumentException('Cannot add value, list full.');
        }
        this.values.push(value);
    }

    /**
     * This method is not intended for client use.
     *
     * @param {string} value the value to add.
     * @return {never} never returns.
     */
    addValue(value) {
        void value;
        throw new UnsupportedOperationException('The addValue method is not intended for client use. Subclasses'
            + ' should use the processValue method instead.');
    }

    /** Clears the Option values. */
    clearValues() {
        this.values.length = 0;
    }

    /**
     * Returns a shallow copy of this Option, with a list of values of its own.
     *
     * @return {Option} a copy of this Option.
     */
    clone() {
        const copy = Object.assign(Object.create(Option.prototype), this);
        copy.values = [...this.values];
        return copy;
    }

    /**
     * Tests whether this Option is equal to another, which holds when their names agree.
     *
     * @param {*} obj the object to compare to.
     * @return {boolean} whether the objects are equal.
     */
    equals(obj) {
        if (this === obj) {
            return true;
        }
        if (!(obj instanceof Option)) {
            return false;
        }
        return this.longOption === obj.longOption && this.option === obj.option;
    }

    /**
     * Gets the display name for the argument value.
     *
     * @return {?string} the display name for the argument value.
     */
    getArgName() {
        return this.argName;
    }

    /**
     * Gets the number of argument values this Option can take.
     *
     * @return {number} the number of argument values.
     */
    getArgs() {
        return this.argCount;
    }

    /**
     * Gets the value to type converter.
     *
     * @return {function(string): *} the value to type converter.
     */
    getConverter() {
        return this.converter === null ? getDefault().getConverter(this.type) : this.converter;
    }

    /**
     * Gets the deprecated attributes.
     *
     * @return {?import('./DeprecatedAttributes.js').DeprecatedAttributes} the deprecated attributes.
     */
    getDeprecated() {
        return this.deprecated;
    }

    /**
     * Gets the self-documenting description of this Option.
     *
     * @return {?string} The string description of this option.
     */
    getDescription() {
        return this.description;
    }

    /**
     * Gets the id of this Option, the first character of the key.
     *
     * @return {number} the id of this Option.
     */
    getId() {
        return charAt(this.getKey(), 0).charCodeAt(0);
    }

    /**
     * Gets the key of this Option, the short name when there is one and the long name otherwise.
     *
     * @return {?string} the key.
     */
    getKey() {
        return this.option === null ? this.longOption : this.option;
    }

    /**
     * Gets the long name of this Option.
     *
     * @return {?string} the long name of this Option.
     */
    getLongOpt() {
        return this.longOption;
    }

    /**
     * Gets the name of this Option.
     *
     * @return {?string} the name of this Option.
     */
    getOpt() {
        return this.option;
    }

    /**
     * Gets the version when this option was added.
     *
     * @return {?string} the version when this option was added.
     */
    getSince() {
        return this.since;
    }

    /**
     * Gets the type of this Option.
     *
     * @return {*} the type of this Option.
     */
    getType() {
        return this.type;
    }

    /**
     * Gets a value of this Option: the first one, the one at an index, or the first one with a default.
     *
     * @param {number|?string} [indexOrDefault] the index of the value, or the default value.
     * @return {?string} the value.
     */
    getValue(indexOrDefault) {
        if (indexOrDefault === undefined) {
            return this.isValuesEmpty() ? null : this.values[0];
        }
        if (typeof indexOrDefault === 'number') {
            return this.isValuesEmpty() ? null : listGet(this.values, indexOrDefault);
        }
        const value = this.getValue();
        return value !== null ? value : indexOrDefault;
    }

    /**
     * Gets the values of this Option as an array.
     *
     * @return {?string[]} the values of this Option as an array, or null when there are none.
     */
    getValues() {
        return this.isValuesEmpty() ? null : [...this.values];
    }

    /**
     * Gets the value separator character.
     *
     * @return {string} the value separator character.
     */
    getValueSeparator() {
        return this.valueSeparator;
    }

    /**
     * Gets the values of this Option as a list.
     *
     * @return {string[]} the values of this Option as a list.
     */
    getValuesList() {
        return this.values;
    }

    /**
     * Tests whether this Option requires an argument.
     *
     * @return {boolean} whether this Option requires an argument.
     */
    hasArg() {
        return this.argCount > 0 || this.argCount === UNLIMITED_VALUES;
    }

    /**
     * Tests whether the display name for the argument value has been set.
     *
     * @return {boolean} whether the display name for the argument value has been set.
     */
    hasArgName() {
        return this.argName !== null && this.argName.length > 0;
    }

    /**
     * Tests whether this Option can take many values.
     *
     * @return {boolean} whether this Option can take many values.
     */
    hasArgs() {
        return this.argCount > 1 || this.argCount === UNLIMITED_VALUES;
    }

    /**
     * Computes the hash code of this Option, which its names decide.
     *
     * @return {number} the hash code.
     */
    hashCode() {
        return arrayHashCode(this.longOption === null ? null : stringHashCode(this.longOption),
            this.option === null ? null : stringHashCode(this.option));
    }

    /**
     * Tests whether this Option has a long name.
     *
     * @return {boolean} whether this Option has a long name.
     */
    hasLongOpt() {
        return this.longOption !== null;
    }

    /**
     * Tests whether this Option can have an optional argument.
     *
     * @return {boolean} whether this Option can have an optional argument.
     */
    hasOptionalArg() {
        return this.optionalArg;
    }

    /**
     * Tests whether this Option has a value separator.
     *
     * @return {boolean} whether this Option has a value separator.
     */
    hasValueSeparator() {
        return this.valueSeparator.charCodeAt(0) > 0;
    }

    /**
     * Tests whether this Option is deprecated.
     *
     * @return {boolean} whether this Option is deprecated.
     */
    isDeprecated() {
        return this.deprecated !== null;
    }

    /**
     * Tests whether this Option is required.
     *
     * @return {boolean} whether this Option is required.
     */
    isRequired() {
        return this.required;
    }

    /**
     * Tests whether this Option has no values.
     *
     * @return {boolean} whether this Option has no values.
     */
    isValuesEmpty() {
        return this.values.length === 0;
    }

    /**
     * Processes the value, splitting it at the value separator when there is one.
     *
     * @param {string} value the value to process.
     */
    processValue(value) {
        if (this.argCount === UNINITIALIZED) {
            throw new IllegalStateException('NO_ARGS_ALLOWED');
        }
        let add = requireNonNull(value, 'value');
        if (this.hasValueSeparator()) {
            const separator = this.getValueSeparator();
            let index = add.indexOf(separator);
            while (index !== -1) {
                if (this.values.length === this.argCount - 1) {
                    break;
                }
                this.add(add.substring(0, index));
                add = add.substring(index + 1);
                index = add.indexOf(separator);
            }
        }
        this.add(add);
    }

    /**
     * Tests whether the option requires more arguments to be valid.
     *
     * @return {boolean} whether the option requires more arguments.
     */
    requiresArg() {
        if (this.optionalArg) {
            return false;
        }
        return this.argCount === UNLIMITED_VALUES ? this.values.length === 0 : this.acceptsArg();
    }

    /**
     * Sets the display name for the argument value.
     *
     * @param {?string} argName the display name for the argument value.
     */
    setArgName(argName) {
        this.argName = argName;
    }

    /**
     * Sets the number of argument values this Option can take.
     *
     * @param {number} num the number of argument values.
     */
    setArgs(num) {
        this.argCount = num;
    }

    /**
     * Sets the value to type converter.
     *
     * @param {?function(string): *} converter the converter.
     */
    setConverter(converter) {
        this.converter = converter;
    }

    /**
     * Sets the self-documenting description of this Option.
     *
     * @param {?string} description the description of this option.
     */
    setDescription(description) {
        this.description = description;
    }

    /**
     * Sets the long name of this Option.
     *
     * @param {?string} longOpt the long name of this Option.
     */
    setLongOpt(longOpt) {
        this.longOption = longOpt;
    }

    /**
     * Sets whether this Option can have an optional argument.
     *
     * @param {boolean} optionalArg whether this Option can have an optional argument.
     */
    setOptionalArg(optionalArg) {
        this.optionalArg = optionalArg;
    }

    /**
     * Sets whether this Option is required.
     *
     * @param {boolean} required whether this Option is required.
     */
    setRequired(required) {
        this.required = required;
    }

    /**
     * Sets the type of this Option.
     *
     * @param {?import('../java/classes.js').JavaClass} type the type of this Option.
     */
    setType(type) {
        this.type = toType(type);
    }

    /**
     * Sets the value separator.
     *
     * @param {string} valueSeparator the value separator, one character.
     */
    setValueSeparator(valueSeparator) {
        this.valueSeparator = valueSeparator;
    }

    /**
     * Prints the deprecation notice of this Option.
     *
     * @return {string} the notice, empty when the Option is not deprecated.
     */
    toDeprecatedString() {
        if (!this.isDeprecated()) {
            return '';
        }
        let buf = `Option '${this.option}${APOS}`;
        if (this.longOption !== null) {
            buf += `${APOS}${this.longOption}${APOS}`;
        }
        return `${buf}: ${this.deprecated}`;
    }

    /**
     * Prints this Option in a self-documenting form.
     *
     * @return {string} the printed Option.
     */
    toString() {
        let buf = `[ Option ${this.option}`;
        if (this.longOption !== null) {
            buf += `${SP}${this.longOption}`;
        }
        if (this.isDeprecated()) {
            buf += `${SP}${this.deprecated}`;
        }
        if (this.hasArgs()) {
            buf += '[ARG...]';
        } else if (this.hasArg()) {
            buf += ' [ARG]';
        }
        return `${buf} :: ${this.description} :: ${this.type} ]`;
    }
}

/** An empty immutable array of options. */
export const EMPTY_ARRAY = [];
