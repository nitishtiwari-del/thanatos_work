/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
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
 * A single command-line option: its short name, its long name when it has one, whether an argument is required for
 * it, and the description that documents it.
 */

import { IllegalArgumentException, IllegalStateException, NullPointerException,
  UnsupportedOperationException, IndexOutOfBoundsException } from '../../../../internal/java/exceptions.js';
import { stringHashCode } from '../../../../internal/java/chars.js';
import { TYPE } from '../../../../internal/java/objects.js';
import { SP, APOS } from './Util.js';
import { validate } from './OptionValidator.js';
import { DeprecatedAttributes } from './DeprecatedAttributes.js';
import { getDefault } from './TypeHandler.js';

/** The number of argument values has not been specified. */
export const UNINITIALIZED = -1;
/** The number of argument values is infinite. */
export const UNLIMITED_VALUES = -2;

/**
 * The class of the type of an option: {@code java.lang.String} when no type is set.
 *
 * @param {*} type the class of the type, which may be {@code null}
 * @returns {*} the class of the type
 */
function toType(type) {
  return type !== null && type !== undefined ? type : TYPE.STRING;
}

/**
 * Builds options with descriptive methods.
 */
class Builder {
  #argCount = UNINITIALIZED;
  #argName = null;
  #converter = null;
  #deprecated = null;
  #description = null;
  #longOption = null;
  #option = null;
  #optionalArg = false;
  #required = false;
  #since = null;
  #type = TYPE.STRING;
  #valueSeparator = '\0';

  /**
   * Constructs a new builder for the short name of the option.
   *
   * @param {string|null} option the short representation of the option
   */
  constructor(option) {
    this.option(option);
  }

  /**
   * The values the builder holds, for the option it builds. The option the builder creates reads them, as the
   * nested class the original reads them from its builder.
   *
   * @returns {Object} the values of the option
   */
  snapshot() {
    return {
      argCount: this.#argCount,
      argName: this.#argName,
      converter: this.#converter,
      deprecated: this.#deprecated,
      description: this.#description,
      longOption: this.#longOption,
      option: this.#option,
      optionalArg: this.#optionalArg,
      required: this.#required,
      since: this.#since,
      type: this.#type,
      valueSeparator: this.#valueSeparator,
    };
  }

  /**
   * Sets the display name for the argument value.
   *
   * @param {string} argName the display name for the argument value
   * @returns {Builder} this instance
   */
  argName(argName) {
    this.#argName = argName;
    return this;
  }

  /**
   * Constructs an option with the values this builder declares.
   *
   * @returns {Option} the new option
   */
  get() {
    return new Option(this);
  }

  /**
   * Constructs an option with the values this builder declares.
   *
   * @returns {Option} the new option
   */
  build() {
    return this.get();
  }

  /**
   * Sets the converter of the option.
   *
   * @param {Function} converter the converter to use
   * @returns {Builder} this instance
   */
  converter(converter) {
    this.#converter = converter;
    return this;
  }

  /**
   * Marks the option as deprecated.
   *
   * @returns {Builder} this builder
   */
  deprecated() {
    return this.deprecatedWith(DeprecatedAttributes.DEFAULT);
  }

  /**
   * Sets the deprecation attributes of the option.
   *
   * @param {DeprecatedAttributes} deprecated the deprecation attributes
   * @returns {Builder} this instance
   */
  deprecatedWith(deprecated) {
    this.#deprecated = deprecated;
    return this;
  }

  /**
   * Sets the description of the option.
   *
   * @param {string} description the description of the option
   * @returns {Builder} this instance
   */
  desc(description) {
    this.#description = description;
    return this;
  }

  /**
   * The option will require an argument.
   *
   * @returns {Builder} this instance
   */
  hasArg() {
    return this.hasArgWith(true);
  }

  /**
   * Sets whether the option has an argument.
   *
   * @param {boolean} hasArg whether the option takes an argument
   * @returns {Builder} this instance
   */
  hasArgWith(hasArg) {
    // set to UNINITIALIZED when no arg is specified to be compatible with OptionBuilder
    this.#argCount = hasArg ? 1 : UNINITIALIZED;
    return this;
  }

  /**
   * The option will have unlimited argument values.
   *
   * @returns {Builder} this builder
   */
  hasArgs() {
    this.#argCount = UNLIMITED_VALUES;
    return this;
  }

  /**
   * Sets the long name of the option.
   *
   * @param {string} longOption the long name of the option
   * @returns {Builder} this instance
   */
  longOpt(longOption) {
    this.#longOption = longOption;
    return this;
  }

  /**
   * Sets the number of argument values the option can take.
   *
   * @param {number} argCount the number of argument values
   * @returns {Builder} this instance
   */
  numberOfArgs(argCount) {
    this.#argCount = argCount;
    return this;
  }

  /**
   * Sets the name of the option.
   *
   * @param {string|null} option the name of the option
   * @returns {Builder} this instance
   * @throws {IllegalArgumentException} when the name holds a character that is not valid
   */
  option(option) {
    this.#option = validate(option);
    return this;
  }

  /**
   * Sets whether the option can have an optional argument.
   *
   * @param {boolean} optionalArg whether the option can have an optional argument
   * @returns {Builder} this instance
   */
  optionalArg(optionalArg) {
    if (optionalArg && this.#argCount === UNINITIALIZED) {
      this.#argCount = 1;
    }
    this.#optionalArg = optionalArg;
    return this;
  }

  /**
   * Marks the option as required.
   *
   * @returns {Builder} this builder
   */
  required() {
    return this.requiredWith(true);
  }

  /**
   * Sets whether the option is required.
   *
   * @param {boolean} required whether the option is required
   * @returns {Builder} this instance
   */
  requiredWith(required) {
    this.#required = required;
    return this;
  }

  /**
   * Sets the version number when the option was first defined.
   *
   * @param {string} since the version number
   * @returns {Builder} this instance
   */
  since(since) {
    this.#since = since;
    return this;
  }

  /**
   * Sets the type of the option.
   *
   * @param {*} type the class of the option's type, which may be {@code null}
   * @returns {Builder} this instance
   */
  type(type) {
    this.#type = toType(type);
    return this;
  }

  /**
   * The option will use '=' as a means to separate argument values.
   *
   * @returns {Builder} this builder
   */
  valueSeparator() {
    return this.valueSeparatorWith('=');
  }

  /**
   * The option will use the character as a means to separate argument values.
   *
   * @param {string} valueSeparator the value separator
   * @returns {Builder} this instance
   */
  valueSeparatorWith(valueSeparator) {
    this.#valueSeparator = valueSeparator;
    return this;
  }
}

/**
 * A single command-line option, which needs at least a short or a long name. Once an option has been added to a set
 * of options, its required flag should not be changed any more.
 */
export class Option {
  /** The number of argument values has not been specified. */
  static UNINITIALIZED = UNINITIALIZED;

  /** The number of argument values is infinite. */
  static UNLIMITED_VALUES = UNLIMITED_VALUES;

  /** Builds an option for a short name. */
  static builder(option) {
    return new Builder(option);
  }

  #argCount = UNINITIALIZED;
  #argName = null;
  #converter = null;
  #deprecated = null;
  #description = null;
  #longOption = null;
  #option = null;
  #optionalArg = false;
  #required = false;
  #since = null;
  #type = TYPE.STRING;
  #values = [];
  #valueSeparator = '\0';

  /**
   * Constructs an option, either from the builder that declares its values or from its public constructors:
   * {@code Option(String, String)}, {@code Option(String, boolean, String)} and
   * {@code Option(String, String, boolean, String)}.
   *
   * @param {Builder|string} option the builder of this option, or its short representation
   * @param {string|null|boolean} [longOption] the long representation, or whether it takes an argument
   * @param {boolean|string} [hasArg] whether it takes an argument, or its description
   * @param {string} [description] the description of this option
   * @throws {IllegalArgumentException} if there are any non valid option characters in the option
   * @throws {IllegalStateException} when neither the short nor the long name has been set
   */
  constructor(option, longOption, hasArg, description) {
    if (option instanceof Builder) {
      const spec = option.snapshot();
      if (spec.option === null && spec.longOption === null) {
        throw new IllegalStateException('Either opt or longOpt must be specified');
      }
      this.#argName = spec.argName;
      this.#description = spec.description;
      this.#longOption = spec.longOption;
      this.#argCount = spec.argCount;
      this.#option = spec.option;
      this.#optionalArg = spec.optionalArg;
      this.#deprecated = spec.deprecated;
      this.#required = spec.required;
      this.#since = spec.since;
      this.#type = spec.type;
      this.#valueSeparator = spec.valueSeparator;
      this.#converter = spec.converter;
      return;
    }
    this.#deprecated = null;
    switch (arguments.length) {
      case 2:
        // Option(String option, String description)
        this.#option = validate(option);
        this.#longOption = null;
        this.#description = longOption;
        return;
      case 3:
        // Option(String option, boolean hasArg, String description)
        this.#option = validate(option);
        this.#longOption = null;
        this.#description = hasArg;
        if (longOption) {
          this.#argCount = 1;
        }
        return;
      default:
        // Option(String option, String longOption, boolean hasArg, String description)
        this.#option = validate(option);
        this.#longOption = longOption;
        this.#description = description;
        if (hasArg) {
          this.#argCount = 1;
        }
    }
  }

  /** Tests whether the option can accept more arguments. */
  acceptsArg() {
    return (this.hasArg() || this.hasArgs() || this.hasOptionalArg()) && (this.#argCount <= 0 || this.#values.length < this.#argCount);
  }

  /**
   * Adds the value to this option, and raises a runtime error when the list of values is full.
   *
   * @param {string} value the value to add
   */
  #add(value) {
    if (!this.acceptsArg()) {
      throw new IllegalArgumentException('Cannot add value, list full.');
    }
    this.#values.push(value);
  }

  /**
   * The method the library does not intend clients to use.
   *
   * @returns {boolean} never
   * @throws {UnsupportedOperationException} always
   */
  addValue(value) {
    throw new UnsupportedOperationException('The addValue method is not intended for client use. Subclasses should use the processValue method instead.');
  }

  /** Clears the values of the option. */
  clearValues() {
    this.#values.length = 0;
  }

  /**
   * A copy of this option, with its own list of values.
   *
   * @returns {Option} the copy
   */
  clone() {
    const copy = new Option(new Builder(null).longOpt('copy'));
    copy.#argName = this.#argName;
    copy.#argCount = this.#argCount;
    copy.#converter = this.#converter;
    copy.#deprecated = this.#deprecated;
    copy.#description = this.#description;
    copy.#longOption = this.#longOption;
    copy.#option = this.#option;
    copy.#optionalArg = this.#optionalArg;
    copy.#required = this.#required;
    copy.#since = this.#since;
    copy.#type = this.#type;
    copy.#valueSeparator = this.#valueSeparator;
    copy.#values = [...this.#values];
    return copy;
  }

  /** Tests whether the other option has the same short and long names. */
  equals(obj) {
    if (this === obj) {
      return true;
    }
    if (!(obj instanceof Option)) {
      return false;
    }
    return this.#longOption === obj.#longOption && this.#option === obj.#option;
  }

  /** The display name for the argument value. */
  getArgName() {
    return this.#argName;
  }

  /** The number of argument values this option can take. */
  getArgs() {
    return this.#argCount;
  }

  /** The value to type converter. */
  getConverter() {
    return this.#converter !== null && this.#converter !== undefined ? this.#converter : getDefault().getConverter(this.#type);
  }

  /** The deprecation attributes, or null. */
  getDeprecated() {
    return this.#deprecated;
  }

  /** The self-documenting description of this option. */
  getDescription() {
    return this.#description;
  }

  /**
   * The id of this option, which is the first character of its key.
   *
   * @returns {number} the id
   * @throws {NullPointerException} when the option has no key
   */
  getId() {
    const key = this.getKey();
    if (key === null) {
      throw new NullPointerException();
    }
    return key.charCodeAt(0);
  }

  /** The unique identifier of the option: its short name, or its long name when it has none. */
  getKey() {
    // if the short name is null, then it is a 'long' option
    return this.#option === null ? this.#longOption : this.#option;
  }

  /** The long name of this option, or null when there is none. */
  getLongOpt() {
    return this.#longOption;
  }

  /** The short name of this option. */
  getOpt() {
    return this.#option;
  }

  /** The version when this option was added, or null when it is not set. */
  getSince() {
    return this.#since;
  }

  /** The type of this option, the class of its values. */
  getType() {
    return this.#type;
  }

  /**
   * The specified value of this option, or null when there is no value.
   *
   * @param {number} [index] the index of the value
   * @returns {string|null} the value of this option
   * @throws {IndexOutOfBoundsException} if the index is out of the range of the values of this option
   */
  getValue(index) {
    if (index === undefined) {
      return this.isValuesEmpty() ? null : this.#values[0];
    }
    if (this.isValuesEmpty()) {
      return null;
    }
    if (index < 0 || index >= this.#values.length) {
      throw new IndexOutOfBoundsException(index, this.#values.length);
    }
    return this.#values[index];
  }

  /**
   * The specified value of this option, or the default value when there is no value.
   *
   * @param {number|string} indexOrDefault the index of the value, or the default value
   * @param {string} [defaultValue] the default value
   * @returns {string|null} the value of this option
   */
  getValueOrDefault(indexOrDefault, defaultValue) {
    if (typeof indexOrDefault === 'number') {
      return this.getValue(indexOrDefault);
    }
    const value = this.getValue();
    return value !== null ? value : indexOrDefault;
  }

  /** The values of this option as an array, or null when there are no values. */
  getValues() {
    return this.isValuesEmpty() ? null : [...this.#values];
  }

  /** The value separator character. */
  getValueSeparator() {
    return this.#valueSeparator;
  }

  /** The values of this option as a list, which is empty when there are no values. */
  getValuesList() {
    return this.#values;
  }

  /** Tests whether this option requires an argument. */
  hasArg() {
    return this.#argCount > 0 || this.#argCount === UNLIMITED_VALUES;
  }

  /** Tests whether the display name for the argument value has been set. */
  hasArgName() {
    return this.#argName !== null && this.#argName.length > 0;
  }

  /** Tests whether this option can take many values. */
  hasArgs() {
    return this.#argCount > 1 || this.#argCount === UNLIMITED_VALUES;
  }

  /** The hash code of the option, which {@code Objects.hash} computes from its short and long names. */
  hashCode() {
    return ((31 + hashCodeOf(this.#longOption)) * 31 + hashCodeOf(this.#option)) | 0;
  }

  /** Tests whether this option has a long name. */
  hasLongOpt() {
    return this.#longOption !== null;
  }

  /** Tests whether this option can have an optional argument. */
  hasOptionalArg() {
    return this.#optionalArg;
  }

  /** Tests whether this option has specified a value separator. */
  hasValueSeparator() {
    return this.#valueSeparator.charCodeAt(0) > 0;
  }

  /** Tests whether this option is deprecated. */
  isDeprecated() {
    return this.#deprecated !== null;
  }

  /** Tests whether this option is required. */
  isRequired() {
    return this.#required;
  }

  /** Tests whether this option has any values. */
  isValuesEmpty() {
    return this.#values.length === 0;
  }

  /**
   * Processes the value. When this option has a value separator, the value is parsed into its tokens, and the last
   * token holds the characters after the last separator that fits.
   *
   * @param {string} value the string to be processed
   */
  processValue(value) {
    if (this.#argCount === UNINITIALIZED) {
      throw new IllegalStateException('NO_ARGS_ALLOWED');
    }
    if (value === null) {
      throw new NullPointerException('value');
    }
    let add = value;
    if (this.hasValueSeparator()) {
      const sep = this.#valueSeparator;
      let index = add.indexOf(sep);
      while (index !== -1) {
        if (this.#values.length === this.#argCount - 1) {
          break;
        }
        this.#add(add.substring(0, index));
        add = add.substring(index + 1);
        index = add.indexOf(sep);
      }
    }
    this.#add(add);
  }

  /** Tests whether the option requires more arguments to be valid. */
  requiresArg() {
    if (this.#optionalArg) {
      return false;
    }
    return this.#argCount === UNLIMITED_VALUES ? this.#values.length === 0 : this.acceptsArg();
  }

  /** Sets the display name for the argument value. */
  setArgName(argName) {
    this.#argName = argName;
  }

  /** Sets the number of argument values this option can take. */
  setArgs(num) {
    this.#argCount = num;
  }

  /** Sets the value to type converter. */
  setConverter(converter) {
    this.#converter = converter;
  }

  /** Sets the self-documenting description of this option. */
  setDescription(description) {
    this.#description = description;
  }

  /** Sets the long name of this option. */
  setLongOpt(longOpt) {
    this.#longOption = longOpt;
  }

  /** Sets whether this option can have an optional argument. */
  setOptionalArg(optionalArg) {
    this.#optionalArg = optionalArg;
  }

  /** Sets whether this option is mandatory. */
  setRequired(required) {
    this.#required = required;
  }

  /** Sets the type of this option, the class of its values. */
  setType(type) {
    this.#type = toType(type);
  }

  /** Sets the value separator. */
  setValueSeparator(valueSeparator) {
    this.#valueSeparator = valueSeparator;
  }

  /** The description of the deprecation of this option, which is empty when it is not deprecated. */
  toDeprecatedString() {
    if (!this.isDeprecated()) {
      return '';
    }
    let buf = `Option '${this.#option}${APOS}`;
    if (this.#longOption !== null) {
      buf += `${APOS}${this.#longOption}${APOS}`;
    }
    return `${buf}: ${this.#deprecated}`;
  }

  /** A string suitable for debugging, as the Java class writes it. */
  toString() {
    let buf = '[ Option ';
    buf += this.#option;
    if (this.#longOption !== null) {
      buf += SP + this.#longOption;
    }
    if (this.isDeprecated()) {
      buf += SP + this.#deprecated;
    }
    if (this.hasArgs()) {
      buf += '[ARG...]';
    } else if (this.hasArg()) {
      buf += ' [ARG]';
    }
    return `${buf} :: ${this.#description} :: ${this.#type} ]`;
  }
}

/**
 * The hash code of a string, as the Java class library computes it, which is zero for a null string.
 */
function hashCodeOf(string) {
  if (string === null) {
    return 0;
  }
  return stringHashCode(string);
}
