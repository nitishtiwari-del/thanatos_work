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
 * OptionBuilder allows the user to create Options using descriptive methods.
 *
 * <p>
 * Its state is static, as in Java, and every option it creates resets it.
 * </p>
 *
 * @deprecated since 1.3, use {@link Option#builder} instead.
 * @module
 */

import { EQUAL, NUL } from './Char.js';
import { Option, UNINITIALIZED, UNLIMITED_VALUES } from './Option.js';
import { IllegalStateException } from '../java/errors.js';
import { STRING } from '../java/classes.js';
import { getDefault } from './TypeHandler.js';

/** The attributes of the option the next {@code create} call builds. */
const state = {
    argCount: UNINITIALIZED,
    argName: null,
    description: null,
    longOption: null,
    optionalArg: false,
    required: false,
    type: STRING,
    valueSeparator: NUL,
};

/** Resets the member variables to their default values. */
function reset() {
    state.description = null;
    state.argName = null;
    state.longOption = null;
    state.type = STRING;
    state.required = false;
    state.argCount = UNINITIALIZED;
    state.optionalArg = false;
    state.valueSeparator = NUL;
}

/**
 * Creates an Option using the current settings and the specified Option name.
 *
 * @param {?string|undefined} [opt] the name of the Option, or nothing to use the long name only.
 * @return {Option} the Option instance.
 * @throws {IllegalArgumentException} if the Option name is not valid.
 */
export function create(opt) {
    if (opt === undefined) {
        if (state.longOption === null) {
            reset();
            throw new IllegalStateException('longopt missing');
        }
        return create(null);
    }
    let option;
    try {
        option = new Option(opt, state.description);
        option.setLongOpt(state.longOption);
        option.setRequired(state.required);
        option.setOptionalArg(state.optionalArg);
        option.setArgs(state.argCount);
        option.setType(state.type);
        option.setConverter(getDefault().getConverter(state.type));
        option.setValueSeparator(state.valueSeparator);
        option.setArgName(state.argName);
    } finally {
        reset();
    }
    return option;
}

/**
 * The next Option created will require an argument value.
 *
 * @param {boolean} [hasArg] whether the Option takes an argument.
 * @return {object} the OptionBuilder instance.
 */
export function hasArg(hasArg = true) {
    state.argCount = hasArg ? 1 : UNINITIALIZED;
    return OptionBuilder;
}

/**
 * The next Option created can have unlimited argument values, or the given number of them.
 *
 * @param {number} [num] the number of args that the option can have.
 * @return {object} the OptionBuilder instance.
 */
export function hasArgs(num) {
    state.argCount = num === undefined ? UNLIMITED_VALUES : num;
    return OptionBuilder;
}

/**
 * The next Option can have an optional argument.
 *
 * @return {object} the OptionBuilder instance.
 */
export function hasOptionalArg() {
    state.argCount = 1;
    state.optionalArg = true;
    return OptionBuilder;
}

/**
 * The next Option can have unlimited optional argument values, or the given number of them.
 *
 * @param {number} [numArgs] the number of optional arguments.
 * @return {object} the OptionBuilder instance.
 */
export function hasOptionalArgs(numArgs) {
    state.argCount = numArgs === undefined ? UNLIMITED_VALUES : numArgs;
    state.optionalArg = true;
    return OptionBuilder;
}

/**
 * The next Option created will be required, or not.
 *
 * @param {boolean} [newRequired] whether the Option is required.
 * @return {object} the OptionBuilder instance.
 */
export function isRequired(newRequired = true) {
    state.required = newRequired;
    return OptionBuilder;
}

/**
 * The next Option created will have the specified argument value name.
 *
 * @param {?string} name the name for the argument value.
 * @return {object} the OptionBuilder instance.
 */
export function withArgName(name) {
    state.argName = name;
    return OptionBuilder;
}

/**
 * The next Option created will have the specified description.
 *
 * @param {?string} newDescription a description of the Option's purpose.
 * @return {object} the OptionBuilder instance.
 */
export function withDescription(newDescription) {
    state.description = newDescription;
    return OptionBuilder;
}

/**
 * The next Option created will have the following long option value.
 *
 * @param {?string} newLongopt the long option value.
 * @return {object} the OptionBuilder instance.
 */
export function withLongOpt(newLongopt) {
    state.longOption = newLongopt;
    return OptionBuilder;
}

/**
 * The next Option created will have a value that will be an instance of {@code type}.
 *
 * @param {?import('../java/classes.js').JavaClass} newType the type of the Options argument value.
 * @return {object} the OptionBuilder instance.
 */
export function withType(newType) {
    state.type = newType;
    return OptionBuilder;
}

/**
 * The next Option created uses the given value separator, the equal sign by default.
 *
 * @param {string} [sep] the value separator to be used for the argument values.
 * @return {object} the OptionBuilder instance.
 */
export function withValueSeparator(sep = EQUAL) {
    state.valueSeparator = sep;
    return OptionBuilder;
}

/** The OptionBuilder, whose methods describe the next option to create. */
export const OptionBuilder = {
    create,
    hasArg,
    hasArgs,
    hasOptionalArg,
    hasOptionalArgs,
    isRequired,
    withArgName,
    withDescription,
    withLongOpt,
    withType,
    withValueSeparator,
};
