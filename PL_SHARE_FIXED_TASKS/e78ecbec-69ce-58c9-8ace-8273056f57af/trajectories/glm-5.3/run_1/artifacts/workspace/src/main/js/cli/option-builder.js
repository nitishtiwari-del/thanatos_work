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
 * <p>
 * This class is NOT thread safe. See
 * <a href="https://issues.apache.org/jira/browse/CLI-209">CLI-209</a>.
 * The port of org.apache.commons.cli.OptionBuilder. The original's static
 * state is the module's state here: the settings the next create call builds
 * an Option with, which the front end's every optionBuilder spec resets by
 * creating its option. The overloads of a name dispatch on the arguments
 * given.
 */

import { Option, UNINITIALIZED, UNLIMITED_VALUES } from './option.js';
import { CLASS_STRING } from '../java/numbers.js';
import { getDefault } from './type-handler.js';
import { IllegalStateException } from '../java/errors.js';
import { EQUAL } from './char.js';

/** Long option. */
let longOption;

/** Option description. */
let description;

/** Argument name. */
let argName;

/** Required test. */
let required;

/** The number of arguments. */
let argCount;

/** Option type. */
let type;

/** Option can have an optional argument value. */
let optionalArg;

/** Value separator for argument value. */
let valueSeparator;

/**
 * The static state, as the original's reset() sets it.
 */
function reset() {
    description = null;
    argName = null;
    longOption = null;
    type = CLASS_STRING;
    required = false;
    argCount = UNINITIALIZED;
    optionalArg = false;
    valueSeparator = String.fromCharCode(0);
}

// Ensure the consistency of the initial values.
reset();

/**
 * Creates an Option using the current settings, with the given option name or
 * none at all.
 * @param {?string} opt the String representation of the Option, or absent
 * @returns {Option} the Option instance
 * @throws {IllegalStateException} when no longOpt has been set and no name is given
 */
export function create(opt) {
    if (opt === undefined) {
        if (longOption === null) {
            reset();
            throw new IllegalStateException('longopt missing');
        }
        opt = null;
    }
    let option;
    try {
        // create the option
        option = new Option(opt, description);
        // set the option properties
        option.setLongOpt(longOption);
        option.setRequired(required);
        option.setOptionalArg(optionalArg);
        option.setArgs(argCount);
        option.setType(type);
        option.setConverter(getDefault().getConverter(type));
        option.setValueSeparator(valueSeparator);
        option.setArgName(argName);
    } finally {
        // reset the OptionBuilder properties
        reset();
    }
    // return the Option instance
    return option;
}

/**
 * The OptionBuilder instance: its methods set the settings of the next Option
 * the module creates.
 */
export const OptionBuilder = {
    /**
     * The next Option created will require an argument value, or one if the
     * flag is given.
     */
    hasArg(hasArgValue) {
        argCount = hasArgValue === undefined ? 1 : (hasArgValue ? 1 : UNINITIALIZED);
        return this;
    },

    /**
     * The next Option created can have unlimited argument values, or the given
     * number of them.
     */
    hasArgs(num) {
        argCount = num === undefined ? UNLIMITED_VALUES : num;
        return this;
    },

    /**
     * The next Option can have an optional argument, or the given number of
     * them.
     */
    hasOptionalArg() {
        argCount = 1;
        optionalArg = true;
        return this;
    },

    /**
     * The next Option can have an unlimited number of optional arguments, or
     * the given number of them.
     */
    hasOptionalArgs(numArgs) {
        argCount = numArgs === undefined ? UNLIMITED_VALUES : numArgs;
        optionalArg = true;
        return this;
    },

    /**
     * Creates an Option using the current settings.
     */
    create(opt) {
        return create(opt);
    },

    /**
     * The next Option created will be required, or as the given flag says.
     */
    isRequired(newRequired) {
        required = newRequired === undefined ? true : newRequired;
        return this;
    },

    /**
     * The next Option created will have the specified argument value name.
     */
    withArgName(name) {
        argName = name;
        return this;
    },

    /**
     * The next Option created will have the specified description.
     */
    withDescription(newDescription) {
        description = newDescription;
        return this;
    },

    /**
     * The next Option created will have the following long option value.
     */
    withLongOpt(newLongopt) {
        longOption = newLongopt;
        return this;
    },

    /**
     * The next Option created will have a value that will be an instance of
     * type.
     */
    withType(newType) {
        type = newType;
        return this;
    },

    /**
     * The next Option created uses the given value separator, or '='.
     */
    withValueSeparator(sep) {
        valueSeparator = sep === undefined ? EQUAL : sep;
        return this;
    },
};
