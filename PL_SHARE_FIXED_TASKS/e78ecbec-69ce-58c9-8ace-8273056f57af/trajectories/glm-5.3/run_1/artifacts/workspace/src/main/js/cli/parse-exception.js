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
 * The exceptions thrown while a command line is parsed, the port of the
 * ParseException hierarchy of org.apache.commons.cli. Every error carries the
 * binary name of the Java class it stands for and the message getMessage()
 * would give; a ParseException built from a cause reports the cause's
 * toString() as its message, the way Throwable(Throwable) does.
 */

import { JavaError, UnsupportedOperationException } from '../java/errors.js';
import { format } from '../java/formatter.js';
import { APOS } from './char.js';

/** The package the exceptions of this module belong to. */
const PACKAGE = 'org.apache.commons.cli';

/**
 * Base for the exceptions thrown during the parsing of a command-line.
 */
export class ParseException extends JavaError {
    /**
     * Constructs a new ParseException with the specified detail message, or
     * wrapping the specified exception.
     * @param {string|JavaError} messageOrCause the detail message or the cause
     */
    constructor(messageOrCause) {
        super(`${PACKAGE}.ParseException`, typeof messageOrCause === 'string' ? messageOrCause : messageOrCause === undefined ? null : messageOrCause.toString());
        if (typeof messageOrCause !== 'string') {
            this.cause = messageOrCause;
        }
        this.name = this.className;
    }

    /**
     * Converts any exception except UnsupportedOperationException to a
     * ParseException: a ParseException is returned as it is, anything else is
     * wrapped in a new one.
     * @param {JavaError} e the exception to convert
     * @returns {ParseException} the ParseException
     * @throws {UnsupportedOperationException} when e is one; this solves a
     *         legacy expected exception problem
     */
    static wrap(e) {
        if (e instanceof UnsupportedOperationException) {
            throw e;
        }
        if (e instanceof ParseException) {
            return e;
        }
        return new ParseException(e);
    }

    /**
     * Gets the cause this exception was built with, if any.
     * @returns {?JavaError} the cause, or null
     */
    getCause() {
        return this.cause === undefined ? null : this.cause;
    }
}

/**
 * Thrown during parsing signaling an unrecognized option.
 */
export class UnrecognizedOptionException extends ParseException {
    /**
     * Constructs a new UnrecognizedOptionException with the specified detail
     * message and option.
     * @param {string} message the detail message
     * @param {?string} [option] the unrecognized option
     */
    constructor(message, option) {
        super(message);
        this.option = option === undefined ? null : option;
        this.className = `${PACKAGE}.UnrecognizedOptionException`;
        this.name = this.className;
    }

    /**
     * Gets the unrecognized option.
     * @returns {?string} the related option
     */
    getOption() {
        return this.option;
    }
}

/**
 * Thrown when an option can't be identified from a partial name.
 */
export class AmbiguousOptionException extends UnrecognizedOptionException {
    /**
     * Constructs a new AmbiguousOptionException.
     * @param {string} option the partial option name
     * @param {string[]} matchingOptions the options matching the name
     */
    constructor(option, matchingOptions) {
        super(createMessage(option, matchingOptions), option);
        this.matchingOptions = matchingOptions;
        this.className = `${PACKAGE}.AmbiguousOptionException`;
        this.name = this.className;
    }

    /**
     * Gets the options matching the partial name.
     * @returns {string[]} a collection of options matching the name
     */
    getMatchingOptions() {
        return this.matchingOptions;
    }
}

/**
 * Builds the message of an AmbiguousOptionException.
 */
function createMessage(option, matchingOptions) {
    let buf = `Ambiguous option: '${option}'  (could be: `;
    let first = true;
    for (const match of matchingOptions) {
        if (!first) {
            buf += ', ';
        }
        first = false;
        buf += `${APOS}${match}${APOS}`;
    }
    return `${buf})`;
}

/**
 * Thrown when more than one option in an option group has been provided.
 */
export class AlreadySelectedException extends ParseException {
    /**
     * Constructs a new AlreadySelectedException for the specified option group,
     * or with the specified detail message.
     * @param {Object|string} optionGroupOrMessage the option group, or the message
     * @param {Object} [option] the option that triggered the exception
     */
    constructor(optionGroupOrMessage, option) {
        if (typeof optionGroupOrMessage === 'string') {
            super(optionGroupOrMessage);
            this.optionGroup = null;
            this.option = null;
        } else {
            super(format("The option '%s' was specified but an option from this group has already been selected: '%s'",
                [option.getKey(), optionGroupOrMessage.getSelected()]));
            this.optionGroup = optionGroupOrMessage;
            this.option = option;
        }
        this.className = `${PACKAGE}.AlreadySelectedException`;
        this.name = this.className;
    }

    /**
     * Gets the option that was added to the group and triggered the exception.
     * @returns {?Object} the related option
     */
    getOption() {
        return this.option;
    }

    /**
     * Gets the option group where another option has been selected.
     * @returns {?Object} the related option group
     */
    getOptionGroup() {
        return this.optionGroup;
    }
}

/**
 * Thrown when an option requiring an argument is not provided with an
 * argument.
 */
export class MissingArgumentException extends ParseException {
    /**
     * Constructs a new MissingArgumentException with the option that requires
     * the argument, or with the specified detail message.
     * @param {Object|string} optionOrMessage the option or the message
     */
    constructor(optionOrMessage) {
        if (typeof optionOrMessage === 'string') {
            super(optionOrMessage);
            this.option = null;
        } else {
            super(`Missing argument for option: ${optionOrMessage.getKey()}`);
            this.option = optionOrMessage;
        }
        this.className = `${PACKAGE}.MissingArgumentException`;
        this.name = this.className;
    }

    /**
     * Gets the option requiring an argument that wasn't provided on the
     * command line.
     * @returns {?Object} the related option
     */
    getOption() {
        return this.option;
    }
}

/**
 * Thrown when a required option has not been provided.
 */
export class MissingOptionException extends ParseException {
    /**
     * Constructs a new MissingOptionException with the list of missing options,
     * or with the specified detail message.
     * @param {Array|string} missingOptionsOrMessage the missing options or the message
     */
    constructor(missingOptionsOrMessage) {
        if (typeof missingOptionsOrMessage === 'string') {
            super(missingOptionsOrMessage);
            this.missingOptions = null;
        } else {
            super(createMissingMessage(missingOptionsOrMessage));
            this.missingOptions = missingOptionsOrMessage;
        }
        this.className = `${PACKAGE}.MissingOptionException`;
        this.name = this.className;
    }

    /**
     * Gets the list of options or option groups missing in the command line
     * parsed: String instances for simple options and OptionGroup instances
     * for required option groups.
     * @returns {?Array} the missing options
     */
    getMissingOptions() {
        return this.missingOptions;
    }
}

/**
 * Builds the message of a MissingOptionException.
 */
function createMissingMessage(missingOptions) {
    let buf = 'Missing required option';
    buf += missingOptions.length === 1 ? '' : 's';
    buf += ': ';
    const string = `[${missingOptions.map((o) => String(o)).join(', ')}]`;
    return buf + string.substring(1, string.length - 1);
}

