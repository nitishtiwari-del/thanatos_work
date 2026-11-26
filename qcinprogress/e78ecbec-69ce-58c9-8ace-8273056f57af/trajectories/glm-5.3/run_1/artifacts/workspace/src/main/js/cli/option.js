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
 * Describes a single command-line option: the short name of the option, the
 * long name if any exists, a flag indicating if an argument is required for
 * this option, and a self-documenting description of the option. The port of
 * org.apache.commons.cli.Option.
 *
 * Java's overloads become one method each: where the overloads only differ in
 * the type of a selector (a char, a String, an Option), the method takes the
 * value as it comes; where they differ in the kind of an extra argument, the
 * method takes it as an optional parameter.
 */

import { APOS, EQUAL, SP } from './char.js';
import { validate } from './option-validator.js';
import { DEFAULT as DEFAULT_DEPRECATED } from './deprecated-attributes.js';
import { getDefault } from './type-handler.js';
import { requireNonNull } from '../java/errors.js';
import { IllegalArgumentException, IllegalStateException, UnsupportedOperationException } from '../java/errors.js';
import { IndexOutOfBoundsException } from '../java/errors.js';
import { stringHashCode } from '../java/hashtable.js';
import { charAt } from '../java/strings.js';
import { CLASS_STRING } from '../java/numbers.js';
import { equals as objectsEqual } from '../java/objects.js';

/**
 * The character that is the value separator when none was set: the Java char
 * default value, a null character.
 */
const NO_SEPARATOR = '\u0000';

/** The default type, String. */
const DEFAULT_TYPE = CLASS_STRING;

/**
 * Returns the input type or the default type (String) if null.
 * @param {?Object} type the candidate type
 * @returns {Object} the input type or the default type
 */
function toType(type) {
    return type !== null && type !== undefined ? type : DEFAULT_TYPE;
}

/**
 * Builds Option instances using descriptive methods.
 */
export class Builder {
    /**
     * Constructs a new builder with the minimum required parameters for an
     * Option instance.
     * @param {?string} option the short representation of the option
     */
    constructor(option) {
        /** The number of argument values this option can have. */
        this.argCount = UNINITIALIZED;
        /** The name of the argument for this option. */
        this.argNameValue = null;
        /** The converter to convert to type. */
        this.converterValue = null;
        /** Specifies whether this option is deprecated. */
        this.deprecatedValue = null;
        /** Description of the option. */
        this.description = null;
        /** The long representation of the option. */
        this.longOption = null;
        /** The name of the option. */
        this.optName = null;
        /** Specifies whether the argument value of this Option is optional. */
        this.optionalArgValue = false;
        /** Specifies whether this option is required to be present. */
        this.requiredValue = false;
        /** Specifies the version when this option was added. May be null. */
        this.sinceValue = null;
        /** The type of this Option. */
        this.typeValue = DEFAULT_TYPE;
        /** The character that is the value separator. */
        this.valueSeparatorValue = NO_SEPARATOR;
        this.option(option);
    }

    /**
     * Sets the display name for the argument value.
     * @param {?string} argName the display name for the argument value
     * @returns {Builder} this instance
     */
    argName(argName) {
        this.argNameValue = argName;
        return this;
    }

    /**
     * Constructs an Option with the values declared by this Builder.
     * @returns {Option} the new Option
     * @deprecated Use get().
     */
    build() {
        return this.get();
    }

    /**
     * Sets the converter for the option.
     * @param {?Function} converter the Converter to use
     * @returns {Builder} this instance
     */
    converter(converter) {
        this.converterValue = converter;
        return this;
    }

    /**
     * Marks this Option as deprecated, with the default attributes or with
     * the given ones.
     * @param {?Object} [deprecated] the deprecated attributes
     * @returns {Builder} this builder
     */
    deprecated(deprecated) {
        this.deprecatedValue = deprecated === undefined ? DEFAULT_DEPRECATED : deprecated;
        return this;
    }

    /**
     * Sets the description for this option.
     * @param {?string} description the description of the option
     * @returns {Builder} this instance
     */
    desc(description) {
        this.description = description;
        return this;
    }

    /**
     * Constructs an Option with the values declared by this Builder.
     * @returns {Option} the new Option
     */
    get() {
        return new Option(this);
    }

    /**
     * Tests whether the Option will require an argument.
     * @param {boolean} [hasArg] whether the Option takes an argument
     * @returns {Builder} this instance
     */
    hasArg(hasArg) {
        // set to UNINITIALIZED when no arg is specified to be compatible with OptionBuilder
        this.argCount = hasArg === undefined ? 1 : hasArg ? 1 : UNINITIALIZED;
        return this;
    }

    /**
     * Tests whether the Option can have unlimited argument values.
     * @returns {Builder} this builder
     */
    hasArgs() {
        this.argCount = UNLIMITED_VALUES;
        return this;
    }

    /**
     * Sets the long name of the Option.
     * @param {?string} longOption the long name of the Option
     * @returns {Builder} this builder
     */
    longOpt(longOption) {
        this.longOption = longOption;
        return this;
    }

    /**
     * Sets the number of argument values the Option can take.
     * @param {number} argCount the number of argument values
     * @returns {Builder} this builder
     */
    numberOfArgs(argCount) {
        this.argCount = argCount;
        return this;
    }

    /**
     * Sets the name of the Option.
     * @param {?string} option the name of the Option
     * @returns {Builder} this builder
     */
    option(option) {
        this.optName = validate(option);
        return this;
    }

    /**
     * Sets whether the Option can have an optional argument.
     * @param {boolean} optionalArg whether the Option can have an optional argument
     * @returns {Builder} this builder
     */
    optionalArg(optionalArg) {
        if (optionalArg && this.argCount === UNINITIALIZED) {
            this.argCount = 1;
        }
        this.optionalArgValue = optionalArg;
        return this;
    }

    /**
     * Marks this Option as required.
     * @param {boolean} [required] whether the Option is required
     * @returns {Builder} this builder
     */
    required(required) {
        this.requiredValue = required === undefined ? true : required;
        return this;
    }

    /**
     * Sets the version number when this option was first defined.
     * @param {?string} since the version number when this option was first defined
     * @returns {Builder} this builder
     */
    since(since) {
        this.sinceValue = since;
        return this;
    }

    /**
     * Sets the type of the Option.
     * @param {?Object} type the type of the Option
     * @returns {Builder} this builder
     */
    type(type) {
        this.typeValue = toType(type);
        return this;
    }

    /**
     * The Option will use the given character, or '=' when none is given, as a
     * means to separate argument values.
     * @param {string} [valueSeparator] the value separator
     * @returns {Builder} this builder
     */
    valueSeparator(valueSeparator) {
        this.valueSeparatorValue = valueSeparator === undefined ? EQUAL : valueSeparator;
        return this;
    }
}

/**
 * Describes a single command-line option. An Option is required to have at
 * least a short or a long name; once an Option has been added to an Options
 * instance its required flag should not be changed.
 */
export class Option {
    /**
     * Creates a new Builder for the option with the name.
     * @param {?string} option the short name of the option
     * @returns {Builder} a new Builder
     */
    static builder(option) {
        return builder(option);
    }

    /**
     * Constructs an Option from a Builder, or with the parameter lists of the
     * public constructors: (option, description), (option, hasArg, description)
     * or (option, longOption, hasArg, description).
     * @param {Builder|?string} option the builder, or the short name
     * @param {?string|boolean} second the long name, the argument flag or the description
     * @param {boolean|string} [third] the argument flag or the description
     * @param {?string} [description] the description
     * @throws {IllegalArgumentException} when the option name is not valid
     */
    constructor(option, second, third, description) {
        /** The number of argument values this option can have. */
        this.argCount = UNINITIALIZED;
        /** The name of the argument for this option. */
        this.argName = null;
        /** The explicit converter for this option. May be null. */
        this.converter = null;
        /** Specifies whether this option is deprecated, may be null. */
        this.deprecated = null;
        /** Description of the option. */
        this.description = null;
        /** The long representation of the option. */
        this.longOption = null;
        /** The name of the option. */
        this.optName = null;
        /** Specifies whether the argument value of this Option is optional. */
        this.optionalArg = false;
        /** Specifies whether this option is required to be present. */
        this.required = false;
        /** Specifies the version when this option was added. May be null. */
        this.since = null;
        /** The type of this Option. */
        this.type = DEFAULT_TYPE;
        /** The list of argument values. */
        this.values = [];
        /** The character that is the value separator. */
        this.valueSeparator = NO_SEPARATOR;
        if (option instanceof Builder) {
            const builder = option;
            if (builder.optName === null && builder.longOption === null) {
                throw new IllegalStateException('Either opt or longOpt must be specified');
            }
            this.argName = builder.argNameValue;
            this.description = builder.description;
            this.longOption = builder.longOption;
            this.argCount = builder.argCount;
            this.option = builder.optName;
            this.optionalArg = builder.optionalArgValue;
            this.deprecated = builder.deprecatedValue;
            this.required = builder.requiredValue;
            this.since = builder.sinceValue;
            this.type = builder.typeValue;
            this.valueSeparator = builder.valueSeparatorValue;
            this.converter = builder.converterValue;
            return;
        }
        if (typeof second === 'boolean') {
            // Option(String, boolean, String)
            this.init(option, null, second, third);
        } else if (typeof third === 'boolean') {
            // Option(String, String, boolean, String)
            this.init(option, second, third, description);
        } else {
            // Option(String, String)
            this.init(option, null, false, second);
        }
    }

    /**
     * The shared body of the public constructors.
     */
    init(option, longOption, hasArg, description) {
        // ensure that the option is valid
        this.deprecated = null;
        this.option = validate(option);
        this.longOption = longOption;
        // if hasArg is set then the number of arguments is 1
        if (hasArg) {
            this.argCount = 1;
        }
        this.description = description;
    }

    /**
     * Tests whether the option can accept more arguments.
     * @returns {boolean} false if the maximum number of arguments is reached
     */
    acceptsArg() {
        return (this.hasArg() || this.hasArgs() || this.hasOptionalArg()) && (this.argCount <= 0 || this.values.length < this.argCount);
    }

    /**
     * This method is not intended to be used. It was a piece of internal API
     * that was made public in 1.0; it always throws.
     * @deprecated Unused.
     * @throws {UnsupportedOperationException} always
     */
    addValue(value) {
        throw new UnsupportedOperationException('The addValue method is not intended for client use. Subclasses should use the processValue method instead.');
    }

    /**
     * Adds the value to this Option. If the number of arguments is greater than
     * zero and there is enough space in the list then the value is added,
     * otherwise a runtime exception is thrown.
     * @param {string} value the value to be added to this Option
     * @throws {IllegalArgumentException} when the list is full
     */
    add(value) {
        if (!this.acceptsArg()) {
            throw new IllegalArgumentException('Cannot add value, list full.');
        }
        // store value
        this.values.push(value);
    }

    /**
     * Clears the Option values. After a parse is complete, these are left with
     * data in them and they need clearing if another parse is done.
     */
    clearValues() {
        this.values.length = 0;
    }

    /**
     * A clone of this Option instance with a copy of the values list, of the
     * class Object.clone returns: the class this instance has.
     * @returns {Option} the clone
     */
    clone() {
        const copy = Object.create(Object.getPrototypeOf(this));
        Object.assign(copy, this);
        copy.values = [...this.values];
        return copy;
    }

    /**
     * Compares the long name and the short name of the two options the way
     * Objects.equals does.
     * @param {*} other the object to compare with
     * @returns {boolean} whether the two options are equal
     */
    equals(other) {
        if (this === other) {
            return true;
        }
        if (!(other instanceof Option)) {
            return false;
        }
        return objectsEqual(this.longOption, other.longOption)
            && objectsEqual(this.option, other.option);
    }

    /**
     * Gets the display name for the argument value.
     * @returns {?string} the display name for the argument value
     */
    getArgName() {
        return this.argName;
    }

    /**
     * Gets the number of argument values this Option can take: UNINITIALIZED
     * (-1) when the number has not been specified, UNLIMITED_VALUES (-2) when
     * this option takes an unlimited amount of values.
     * @returns {number} the number of argument values
     */
    getArgs() {
        return this.argCount;
    }

    /**
     * Gets the value to type converter, or the default converter for the type.
     * @returns {Function} the value to type converter
     */
    getConverter() {
        return this.converter === null || this.converter === undefined ? getDefault().getConverter(this.type) : this.converter;
    }

    /**
     * Gets deprecated attributes if any.
     * @returns {?Object} deprecated attributes or null
     */
    getDeprecated() {
        return this.deprecated;
    }

    /**
     * Gets the self-documenting description of this Option.
     * @returns {?string} the string description of this option
     */
    getDescription() {
        return this.description;
    }

    /**
     * Gets the id of this Option: the first character of the key. This is only
     * meaningful when the key is a single character; it is used for switch
     * statements.
     * @returns {number} the id of this Option
     */
    getId() {
        return charAt(this.getKey(), 0).charCodeAt(0);
    }

    /**
     * Gets the 'unique' Option identifier: the option value if set, or the long
     * value if the option value is not set.
     * @returns {?string} the 'unique' Option identifier
     */
    getKey() {
        // if 'opt' is null, then it is a 'long' option
        return this.option === null || this.option === undefined ? this.longOption : this.option;
    }

    /**
     * Gets the long name of this Option.
     * @returns {?string} the long name of this option, or null
     */
    getLongOpt() {
        return this.longOption;
    }

    /**
     * Gets the name of this Option.
     * @returns {?string} the name of this option
     */
    getOpt() {
        return this.option;
    }

    /**
     * Gets the version when this option was added.
     * @returns {?string} the version when this option was added, or null
     */
    getSince() {
        return this.since;
    }

    /**
     * Gets the type of this Option.
     * @returns {Object} the type of this option
     */
    getType() {
        return this.type;
    }

    /**
     * Gets the value, the value at an index, or the value with a default: the
     * overloads getValue(), getValue(int) and getValue(String) of the original.
     * @param {number|string} [indexOrDefaultValue] the index of the value, or
     *        the value to return when there is none
     * @returns {?string} the value of this Option or null
     * @throws {IndexOutOfBoundsException} when the index is out of range
     */
    getValue(indexOrDefaultValue) {
        if (indexOrDefaultValue === undefined) {
            return this.isValuesEmpty() ? null : this.values[0];
        }
        if (typeof indexOrDefaultValue === 'number') {
            if (this.isValuesEmpty()) {
                return null;
            }
            if (indexOrDefaultValue < 0 || indexOrDefaultValue >= this.values.length) {
                throw new IndexOutOfBoundsException(`Index ${indexOrDefaultValue} out of bounds for length ${this.values.length}`);
            }
            return this.values[indexOrDefaultValue];
        }
        const value = this.getValue();
        return value !== null && value !== undefined ? value : indexOrDefaultValue;
    }

    /**
     * Gets the values of this Option as a String array, or null if there are no
     * values.
     * @returns {?string[]} the values of this Option or null
     */
    getValues() {
        return this.isValuesEmpty() ? null : [...this.values];
    }

    /**
     * Gets the value separator character.
     * @returns {string} the value separator character
     */
    getValueSeparator() {
        return this.valueSeparator;
    }

    /**
     * Gets the values of this Option as a List. Will return an empty list if
     * there are no values.
     * @returns {string[]} the values of this Option
     */
    getValuesList() {
        return this.values;
    }

    /**
     * Tests whether this Option requires an argument.
     * @returns {boolean} whether an argument is required
     */
    hasArg() {
        return this.argCount > 0 || this.argCount === UNLIMITED_VALUES;
    }

    /**
     * Tests whether the display name for the argument value has been set.
     * @returns {boolean} whether the display name for the argument value has been set
     */
    hasArgName() {
        return this.argName !== null && this.argName !== undefined && this.argName.length > 0;
    }

    /**
     * Tests whether this Option can take many values.
     * @returns {boolean} whether multiple values are allowed
     */
    hasArgs() {
        return this.argCount > 1 || this.argCount === UNLIMITED_VALUES;
    }

    /**
     * Tests whether this Option has a long name.
     * @returns {boolean} whether a long name exists
     */
    hasLongOpt() {
        return this.longOption !== null && this.longOption !== undefined;
    }

    /**
     * Tests whether this Option can have an optional argument.
     * @returns {boolean} whether this Option can have an optional argument
     */
    hasOptionalArg() {
        return this.optionalArg;
    }

    /**
     * Tests whether this Option has specified a value separator.
     * @returns {boolean} whether this Option has specified a value separator
     */
    hasValueSeparator() {
        return this.valueSeparator.charCodeAt(0) > 0;
    }

    /**
     * The hash code Objects.hash gives for the long name and the short name.
     * @returns {number} the hash code
     */
    hashCode() {
        let result = 1;
        for (const value of [this.longOption, this.option]) {
            result = (Math.imul(result, 31) + (value === null || value === undefined ? 0 : stringHashCode(value))) | 0;
        }
        return result;
    }

    /**
     * Tests whether this Option is deprecated.
     * @returns {boolean} whether this Option is deprecated
     */
    isDeprecated() {
        return this.deprecated !== null && this.deprecated !== undefined;
    }

    /**
     * Tests whether this Option is required.
     * @returns {boolean} whether this Option is required
     */
    isRequired() {
        return this.required;
    }

    /**
     * Tests whether this Option has any values.
     * @returns {boolean} whether this Option has any values
     */
    isValuesEmpty() {
        return this.values.length === 0;
    }

    /**
     * Processes the value. If this Option has a value separator the value is
     * parsed into individual tokens; when n-1 tokens have been processed and
     * there are more value separators in the value, parsing ceases and the
     * remaining characters are added as a single token.
     * @param {?string} value the String to be processed
     * @throws {IllegalArgumentException} when the list is full
     */
    processValue(value) {
        if (this.argCount === UNINITIALIZED) {
            throw new IllegalStateException('NO_ARGS_ALLOWED');
        }
        let add = requireNonNull(value, 'value');
        // this Option has a separator character
        if (this.hasValueSeparator()) {
            // get the separator character
            const sep = this.getValueSeparator();
            // store the index for the value separator
            let index = add.indexOf(sep);
            // while there are more value separators
            while (index !== -1) {
                // next value to be added
                if (this.values.length === this.argCount - 1) {
                    break;
                }
                // store
                this.add(add.substring(0, index));
                // parse
                add = add.substring(index + 1);
                // get new index
                index = add.indexOf(sep);
            }
        }
        // store the actual value or the last value that has been parsed
        this.add(add);
    }

    /**
     * Tests whether the option requires more arguments to be valid.
     * @returns {boolean} false if the option doesn't require more arguments
     */
    requiresArg() {
        if (this.optionalArg) {
            return false;
        }
        return this.argCount === UNLIMITED_VALUES ? this.isValuesEmpty() : this.acceptsArg();
    }

    /**
     * Sets the display name for the argument value.
     * @param {?string} argName the display name for the argument value
     */
    setArgName(argName) {
        this.argName = argName;
    }

    /**
     * Sets the number of argument values this Option can take.
     * @param {number} num the number of argument values
     */
    setArgs(num) {
        this.argCount = num;
    }

    /**
     * Sets the value to type converter.
     * @param {?Function} converter the converter to convert the string value to the type
     */
    setConverter(converter) {
        this.converter = converter;
    }

    /**
     * Sets the self-documenting description of this Option.
     * @param {?string} description the description of this Option
     */
    setDescription(description) {
        this.description = description;
    }

    /**
     * Sets the long name of this Option.
     * @param {?string} longOpt the long name of this Option
     */
    setLongOpt(longOpt) {
        this.longOption = longOpt;
    }

    /**
     * Sets whether this Option can have an optional argument.
     * @param {boolean} optionalArg whether the Option can have an optional argument
     */
    setOptionalArg(optionalArg) {
        this.optionalArg = optionalArg;
    }

    /**
     * Sets whether this Option is mandatory.
     * @param {boolean} required whether this Option is mandatory
     */
    setRequired(required) {
        this.required = required;
    }

    /**
     * Sets the type of this Option.
     * @param {?Object} type the type of this Option
     */
    setType(type) {
        this.type = toType(type);
    }

    /**
     * Sets the value separator. For example if the argument value was a Java
     * property, the value separator would be '='.
     * @param {string} valueSeparator the value separator
     */
    setValueSeparator(valueSeparator) {
        this.valueSeparator = valueSeparator;
    }

    /**
     * The deprecation notice for this option, or an empty string.
     * @returns {string} the deprecation notice
     */
    toDeprecatedString() {
        if (!this.isDeprecated()) {
            return '';
        }
        let buf = `Option '${this.option}${APOS}`;
        if (this.longOption !== null && this.longOption !== undefined) {
            buf += `${APOS}${this.longOption}${APOS}`;
        }
        return `${buf}: ${this.deprecated}`;
    }

    /**
     * Creates a String suitable for debugging.
     * @returns {string} a String suitable for debugging
     */
    toString() {
        let buf = '[ ';
        buf += 'Option ';
        buf += this.option;
        if (this.longOption !== null && this.longOption !== undefined) {
            buf += SP + this.longOption;
        }
        if (this.isDeprecated()) {
            buf += SP + this.deprecated;
        }
        if (this.hasArgs()) {
            buf += '[ARG...]';
        } else if (this.hasArg()) {
            buf += ' [ARG]';
        }
        return `${buf} :: ${this.description} :: ${this.type} ]`;
    }
}

/** Specifies the number of argument values has not been specified. */
export const UNINITIALIZED = -1;

/** Specifies the number of argument values is infinite. */
export const UNLIMITED_VALUES = -2;

// The public static constants of the class.
Option.UNINITIALIZED = UNINITIALIZED;
Option.UNLIMITED_VALUES = UNLIMITED_VALUES;

/**
 * Returns a Builder to create an Option using descriptive methods.
 * @param {?string} option the short representation of the option
 * @returns {Builder} a new Builder instance
 */
export function builder(option) {
    return new Builder(option === undefined ? null : option);
}
