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
 * The exceptions the library throws while a command line is parsed, each carrying the binary name of the Java class it
 * corresponds to. The base class of them all is {@code ParseException}.
 */

import { JavaError, UnsupportedOperationException } from '../../../../internal/java/exceptions.js';

/**
 * Base for exceptions thrown during parsing of a command line.
 */
export class ParseException extends JavaError {
  /** The binary name of the Java class of the exception, which the subclasses replace with their own. */
  static javaClassName = 'org.apache.commons.cli.ParseException';

  /**
   * Constructs a new parse exception with the specified detail message, or one wrapping the given error, whose
   * message is the string the error gives.
   *
   * @param {string|JavaError} messageOrCause the detail message, or the error to wrap
   */
  constructor(messageOrCause) {
    const cause = messageOrCause instanceof Error ? messageOrCause : null;
    super(new.target.javaClassName,
      cause ? (cause.toJavaString !== undefined ? cause.toJavaString() : String(cause)) : messageOrCause, cause);
  }

  /**
   * Converts any error except {@code UnsupportedOperationException} to a parse exception: an error that already is
   * one is returned, otherwise one is created that wraps it.
   *
   * @param {*} error the error to convert
   * @returns {ParseException} the parse exception
   */
  static wrap(error) {
    if (error instanceof UnsupportedOperationException) {
      throw error;
    }
    return error instanceof ParseException ? error : new ParseException(error);
  }
}

/**
 * Thrown when an option requiring an argument is not provided with an argument.
 */
export class MissingArgumentException extends ParseException {
  static javaClassName = 'org.apache.commons.cli.MissingArgumentException';

  #option;

  /**
   * Constructs a new missing argument exception for the option requiring the argument, or with a detail message.
   *
   * @param {import('./Option.js').Option|string} optionOrMessage the option that requires an argument, or the message
   */
  constructor(optionOrMessage) {
    super(typeof optionOrMessage === 'string' ? optionOrMessage : `Missing argument for option: ${optionOrMessage.getKey()}`);
    if (typeof optionOrMessage !== 'string') {
      this.#option = optionOrMessage;
    }
  }

  /** The option requiring an argument that was not provided. */
  getOption() {
    return this.#option;
  }
}

/**
 * Thrown during parsing signalling an unrecognized option.
 */
export class UnrecognizedOptionException extends ParseException {
  static javaClassName = 'org.apache.commons.cli.UnrecognizedOptionException';

  #option;

  /**
   * Constructs a new unrecognized option exception with the detail message and, when given, the option.
   *
   * @param {string} message the detail message
   * @param {string|null} option the unrecognized option
   */
  constructor(message, option = null) {
    super(message);
    this.#option = option;
  }

  /** The unrecognized option. */
  getOption() {
    return this.#option;
  }
}

/**
 * Exception thrown when an option cannot be identified from a partial name.
 */
export class AmbiguousOptionException extends UnrecognizedOptionException {
  static javaClassName = 'org.apache.commons.cli.AmbiguousOptionException';

  #matchingOptions;

  /**
   * Constructs a new ambiguous option exception for the partial option name and the options matching it.
   *
   * @param {string} option the partial option name
   * @param {Iterable<string>} matchingOptions the options matching the name
   */
  constructor(option, matchingOptions) {
    super(ambiguousMessage(option, matchingOptions), option);
    this.#matchingOptions = [...matchingOptions];
  }

  /** The options matching the partial name. */
  getMatchingOptions() {
    return this.#matchingOptions;
  }
}

function ambiguousMessage(option, matchingOptions) {
  let buf = `Ambiguous option: '${option}'  (could be: `;
  const names = [...matchingOptions];
  names.forEach((name, index) => {
    buf += `'${name}'`;
    if (index < names.length - 1) {
      buf += ', ';
    }
  });
  return `${buf})`;
}

/**
 * Thrown when a required option has not been provided.
 */
export class MissingOptionException extends ParseException {
  static javaClassName = 'org.apache.commons.cli.MissingOptionException';

  #missingOptions;

  /**
   * Constructs a new missing option exception for the list of missing options and groups, or with a detail message.
   *
   * @param {Array|string} missingOptionsOrMessage the missing options and groups, or the message
   */
  constructor(missingOptionsOrMessage) {
    super(Array.isArray(missingOptionsOrMessage) ? missingMessage(missingOptionsOrMessage) : missingOptionsOrMessage);
    if (Array.isArray(missingOptionsOrMessage)) {
      this.#missingOptions = missingOptionsOrMessage;
    }
  }

  /**
   * The options or option groups missing in the command line parsed: strings for simple options and option groups for
   * required option groups.
   */
  getMissingOptions() {
    return this.#missingOptions;
  }
}

function missingMessage(missingOptions) {
  const head = `Missing required option${missingOptions.length === 1 ? '' : 's'}: `;
  const string = listToString(missingOptions);
  return head + string.slice(1, -1);
}

/**
 * The string a Java list gives, the elements separated by ", " between "[]" as {@code AbstractCollection.toString}
 * writes them.
 */
function listToString(values) {
  return `[${values.map(value => `${value}`).join(', ')}]`;
}

/**
 * Thrown when more than one option in an option group has been provided.
 */
export class AlreadySelectedException extends ParseException {
  static javaClassName = 'org.apache.commons.cli.AlreadySelectedException';

  #optionGroup;
  #option;

  /**
   * Constructs a new already selected exception for an option group, or with a detail message.
   *
   * @param {import('./OptionGroup.js').OptionGroup|string} optionGroupOrMessage the group in which an option was
   *        already selected, or the message
   * @param {import('./Option.js').Option|null} option the option that triggered the exception
   */
  constructor(optionGroupOrMessage, option = null) {
    if (typeof optionGroupOrMessage === 'string') {
      super(optionGroupOrMessage);
      return;
    }
    super(`The option '${option.getKey()}' was specified but an option from this group has already been selected: `
      + `'${optionGroupOrMessage.getSelected()}'`);
    this.#optionGroup = optionGroupOrMessage;
    this.#option = option;
  }

  /** The option that was added to the group and triggered the exception. */
  getOption() {
    return this.#option;
  }

  /** The option group where another option has been selected. */
  getOptionGroup() {
    return this.#optionGroup;
  }
}
