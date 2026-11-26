/*
  Licensed to the Apache Software Foundation (ASF) under one
  or more contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.  The ASF licenses this file to You under the
  Apache License, Version 2.0 (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * OptionBuilder allows the user to create Options instances, which are used in the parsing of a command line. The
 * class keeps one static state the option it creates resets, as the original's static builder does.
 */

import { IllegalArgumentException, IllegalStateException } from '../../../../internal/java/exceptions.js';
import { TYPE } from '../../../../internal/java/objects.js';
import { Option, UNINITIALIZED } from './Option.js';
import { getDefault } from './TypeHandler.js';

/** The state the builder keeps, reset by the option it creates. */
let description = null;
let argName = null;
let longOption = null;
let type = TYPE.STRING;
let required = false;
let argCount = UNINITIALIZED;
let optionalArg = false;
let valueSeparator = '\0';

/**
 * Resets the builder state.
 */
function reset() {
  description = null;
  argName = null;
  longOption = null;
  type = TYPE.STRING;
  required = false;
  argCount = UNINITIALIZED;
  optionalArg = false;
  valueSeparator = '\0';
}

reset();

/** The instance the static methods of the original answer, for the calls that chain. */
const INSTANCE = {
  /**
   * Creates an option with a short name, from the state the builder holds.
   *
   * @param {string} opt the short name of the option
   * @returns {Option} the option
   */
  create(opt) {
    return createOpt(opt);
  },
  /**
   * Sets the number of argument values the option takes to one.
   */
  hasArg() {
    return hasArg();
  },
  /**
   * Sets whether the option takes an argument.
   */
  hasArgWith(hasArgValue) {
    return hasArgWith(hasArgValue);
  },
  /**
   * Sets the number of argument values the option takes to unlimited.
   */
  hasArgs() {
    return hasArgs();
  },
  /**
   * Sets the number of argument values the option takes.
   */
  hasArgsWith(num) {
    return hasArgsWith(num);
  },
  /**
   * Sets the option to take one optional argument.
   */
  hasOptionalArg() {
    return hasOptionalArg();
  },
  /**
   * Sets the option to take an unlimited number of optional arguments.
   */
  hasOptionalArgs() {
    return hasOptionalArgs();
  },
  /**
   * Sets the number of optional arguments the option takes.
   */
  hasOptionalArgsWith(numArgs) {
    return hasOptionalArgsWith(numArgs);
  },
  /**
   * Sets the option to be required.
   */
  isRequired() {
    return isRequired();
  },
  /**
   * Sets whether the option is required.
   */
  isRequiredWith(newRequired) {
    return isRequiredWith(newRequired);
  },
  /**
   * Sets the name of the option's argument.
   */
  withArgName(name) {
    return withArgName(name);
  },
  /**
   * Sets the description of the option.
   */
  withDescription(descriptionValue) {
    return withDescription(descriptionValue);
  },
  /**
   * Sets the long name of the option.
   */
  withLongOpt(longOpt) {
    return withLongOpt(longOpt);
  },
  /**
   * Sets the class of the option's type.
   */
  withType(newType) {
    return withType(newType);
  },
  /**
   * Sets the option to separate its values with the value separator.
   */
  withValueSeparator() {
    return withValueSeparator();
  },
  /**
   * Sets the character that separates the option's values.
   */
  withValueSeparatorWith(sep) {
    return withValueSeparatorWith(sep);
  },
};

/**
 * Creates an option from the state the builder holds, with no short name, which requires a long one.
 *
 * @returns {Option} the option
 * @throws {IllegalStateException} when no long name has been set
 */
export function create() {
  if (longOption === null) {
    reset();
    throw new IllegalStateException('longopt missing');
  }
  return createOpt(null);
}

/**
 * Creates an option from the state the builder holds, with the short name a string gives.
 *
 * @param {string} opt the short name of the option
 * @returns {Option} the option
 */
export function createString(opt) {
  return createOpt(opt);
}

/**
 * Creates an option from the state the builder holds, with the short name a character gives.
 *
 * @param {string} opt the character name of the option
 * @returns {Option} the option
 */
export function createChar(opt) {
  return createOpt(opt);
}

/**
 * Creates an option from the state the builder holds, resetting the builder.
 *
 * @param {string|null} opt the short name of the option
 * @returns {Option} the option
 */
function createOpt(opt) {
  let option;
  try {
    option = new Option(opt, description);
    option.setLongOpt(longOption);
    option.setRequired(required);
    option.setOptionalArg(optionalArg);
    option.setArgs(argCount);
    option.setType(type);
    option.setConverter(getDefault().getConverter(type));
    option.setValueSeparator(valueSeparator);
    option.setArgName(argName);
  } finally {
    reset();
  }
  return option;
}

/**
 * Sets the number of argument values the option takes to one.
 *
 * @returns {Object} the builder
 */
export function hasArg() {
  argCount = 1;
  return INSTANCE;
}

/**
 * Sets whether the option takes an argument.
 *
 * @param {boolean} hasArgValue whether the option takes an argument
 * @returns {Object} the builder
 */
export function hasArgWith(hasArgValue) {
  argCount = hasArgValue ? 1 : UNINITIALIZED;
  return INSTANCE;
}

/**
 * Sets the number of argument values the option takes to unlimited.
 *
 * @returns {Object} the builder
 */
export function hasArgs() {
  argCount = Option.UNLIMITED_VALUES;
  return INSTANCE;
}

/**
 * Sets the number of argument values the option takes.
 *
 * @param {number} num the number of argument values
 * @returns {Object} the builder
 */
export function hasArgsWith(num) {
  argCount = num;
  return INSTANCE;
}

/**
 * Sets the option to take one optional argument.
 *
 * @returns {Object} the builder
 */
export function hasOptionalArg() {
  argCount = 1;
  optionalArg = true;
  return INSTANCE;
}

/**
 * Sets the option to take an unlimited number of optional arguments.
 *
 * @returns {Object} the builder
 */
export function hasOptionalArgs() {
  argCount = Option.UNLIMITED_VALUES;
  optionalArg = true;
  return INSTANCE;
}

/**
 * Sets the number of optional arguments the option takes.
 *
 * @param {number} numArgs the number of optional arguments
 * @returns {Object} the builder
 */
export function hasOptionalArgsWith(numArgs) {
  argCount = numArgs;
  optionalArg = true;
  return INSTANCE;
}

/**
 * Sets the option to be required.
 *
 * @returns {Object} the builder
 */
export function isRequired() {
  required = true;
  return INSTANCE;
}

/**
 * Sets whether the option is required.
 *
 * @param {boolean} newRequired whether the option is required
 * @returns {Object} the builder
 */
export function isRequiredWith(newRequired) {
  required = newRequired;
  return INSTANCE;
}

/**
 * Sets the name of the option's argument.
 *
 * @param {string} name the name of the argument
 * @returns {Object} the builder
 */
export function withArgName(name) {
  argName = name;
  return INSTANCE;
}

/**
 * Sets the description of the option.
 *
 * @param {string} descriptionValue the description
 * @returns {Object} the builder
 */
export function withDescription(descriptionValue) {
  description = descriptionValue;
  return INSTANCE;
}

/**
 * Sets the long name of the option.
 *
 * @param {string} longOpt the long name
 * @returns {Object} the builder
 */
export function withLongOpt(longOpt) {
  longOption = longOpt;
  return INSTANCE;
}

/**
 * Sets the class of the option's type.
 *
 * @param {*} newType the class of the type
 * @returns {Object} the builder
 */
export function withType(newType) {
  type = newType;
  return INSTANCE;
}

/**
 * Sets the option to separate its values with the value separator.
 *
 * @returns {Object} the builder
 */
export function withValueSeparator() {
  valueSeparator = '=';
  return INSTANCE;
}

/**
 * Sets the character that separates the option's values.
 *
 * @param {string} sep the character
 * @returns {Object} the builder
 */
export function withValueSeparatorWith(sep) {
  valueSeparator = sep;
  return INSTANCE;
}
