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
 * A command line the parser answers: the options it found, the values they hold and the arguments left over.
 */

import { JavaProperties } from '../../../../internal/java/properties.js';
import { JArray } from '../../../../internal/java/objects.js';
import { ParseException } from './exceptions.js';
import { OptionGroup } from './OptionGroup.js';
import { Option } from './Option.js';
import { stripLeadingHyphens } from './Util.js';

/** The stdout the default handler of a deprecated option prints to, set by the front end to the request's buffer. */
let stdout = text => process.stdout.write(text);

/**
 * Answers the value a supplier supplies, or {@code null} when the supplier is {@code null}.
 *
 * @param {function()} supplier the supplier, which may be {@code null}
 * @returns {*} the value
 */
function get(supplier) {
  return supplier === null || supplier === undefined ? null : supplier();
}

/**
 * The default handler of a deprecated option, which prints the option's deprecation text to standard output.
 *
 * @param {Option} option the deprecated option
 */
export function deprecatedHandler(option) {
  stdout(`${option.toDeprecatedString()}\n`);
}

/**
 * Collects the text the default handler of a deprecated option prints, in the writer the front end sets for a
 * request.
 *
 * @param {function(string)} writer the writer that takes text
 */
export function setDeprecatedHandlerOutput(writer) {
  stdout = writer;
}

/**
 * Builds a command line with descriptive methods.
 */
export class Builder {
  #args = [];
  #options = [];
  #deprecatedHandler = deprecatedHandler;

  /**
   * Adds a left-over unrecognized option or argument.
   *
   * @param {string} arg the unrecognized option or argument
   * @returns {Builder} this builder
   */
  addArg(arg) {
    if (arg !== null) {
      this.#args.push(arg);
    }
    return this;
  }

  /**
   * Adds an option to the command line, with the values it holds.
   *
   * @param {Option} option the processed option
   * @returns {Builder} this builder
   */
  addOption(option) {
    if (option !== null) {
      this.#options.push(option);
    }
    return this;
  }

  /**
   * Creates the command line, as the deprecated terminal of the builder does.
   *
   * @returns {CommandLine} a new command line
   */
  build() {
    return this.get();
  }

  /**
   * Creates the command line.
   *
   * @returns {CommandLine} a new command line
   */
  get() {
    return new CommandLine(this.#args, this.#options, this.#deprecatedHandler);
  }

  /**
   * Sets the handler of a deprecated option.
   *
   * @param {function(Option)} handler the handler, which may be {@code null}
   * @returns {Builder} this builder
   */
  setDeprecatedHandler(handler) {
    this.#deprecatedHandler = handler;
    return this;
  }
}

/**
 * A command line.
 */
export class CommandLine {
  #args;
  #options;
  #deprecatedHandler;

  /**
   * Constructs a command line.
   *
   * @param {Array<string>} args the unrecognized options and arguments
   * @param {Array<Option>} options the processed options
   * @param {function(Option)} deprecatedHandler the handler of a deprecated option
   */
  constructor(args = [], options = [], deprecatedHandler = deprecatedHandler) {
    this.#args = args;
    this.#options = options;
    this.#deprecatedHandler = deprecatedHandler;
  }

  /**
   * Adds a left-over unrecognized option or argument.
   *
   * @param {string} arg the unrecognized option or argument
   */
  addArg(arg) {
    if (arg !== null) {
      this.#args.push(arg);
    }
  }

  /**
   * Adds an option to the command line, with the values it holds.
   *
   * @param {Option} option the processed option
   */
  addOption(option) {
    if (option !== null) {
      this.#options.push(option);
    }
  }

  /**
   * Answers the left-over unrecognized options and arguments.
   *
   * @returns {Array<string>} the left-over arguments
   */
  getArgList() {
    return this.#args;
  }

  /**
   * Answers the left-over unrecognized options and arguments.
   *
   * @returns {Array<string>} the left-over arguments
   */
  getArgs() {
    return [...this.#args];
  }

  /**
   * Answers the number of times the option a name names appears in the command line.
   *
   * @param {string} optionName the name of the option
   * @returns {number} the number of times the option is present
   */
  getOptionCount(optionName) {
    return this.getOptionCountOf(this.resolveOption(optionName));
  }

  /**
   * Answers the number of times the option a character names appears in the command line.
   *
   * @param {string} optionChar the character name of the option
   * @returns {number} the number of times the option is present
   */
  getOptionCountChar(optionChar) {
    return this.getOptionCount(optionChar);
  }

  /**
   * Answers the number of times an option appears in the command line.
   *
   * @param {Option} option the option
   * @returns {number} the number of times the option is present
   */
  getOptionCountOf(option) {
    return this.#options.filter(processed => processed.equals(option)).length;
  }

  /**
   * Answers the value of an option converted to the type the option names, printing the exception a failed
   * conversion raises and answering {@code null}, as the deprecated method does.
   *
   * @param {string|Option} optionOrName the name of the option, or the option
   * @returns {*} the value, or {@code null}
   */
  getOptionObject(optionOrName) {
    try {
      return this.getParsedOptionValue(optionOrName);
    } catch (e) {
      if (!(e instanceof ParseException)) {
        throw e;
      }
      stderr(`Exception found converting ${optionOrName} to desired type: ${e.message}\n`);
      return null;
    }
  }

  /**
   * Answers the properties the values of an option hold.
   *
   * @param {string|Option} optionOrName the option, or the name of one
   * @returns {JavaProperties} the properties, never {@code null}
   */
  getOptionProperties(optionOrName) {
    const props = new JavaProperties();
    for (const processedOption of this.#options) {
      const matches = typeof optionOrName === 'string'
        ? optionOrName === processedOption.getOpt() || optionOrName === processedOption.getLongOpt()
        : processedOption.equals(optionOrName);
      if (matches) {
        processPropertiesFromValues(props, processedOption.getValuesList());
      }
    }
    return props;
  }

  /**
   * Answers the processed options.
   *
   * @returns {Array<Option>} the processed options
   */
  getOptions() {
    return [...this.#options];
  }

  /**
   * Answers the first argument of the option a name names, if any.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @returns {string} the argument, or {@code null}
   */
  getOptionValue(option) {
    const values = this.getOptionValues(option);
    return values === null ? null : values[0];
  }

  /**
   * Answers the first argument of the option a character names, if any.
   *
   * @param {string} optionChar the character name of the option
   * @returns {string} the argument, or {@code null}
   */
  getOptionValueChar(optionChar) {
    return this.getOptionValue(optionChar);
  }

  /**
   * Answers the first argument of the option a name names, with a default value, if any.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @param {string} defaultValue the default value
   * @returns {string} the argument, or the default value
   */
  getOptionValueWithDefault(option, defaultValue) {
    return this.getOptionValueWithSupplier(option, () => defaultValue);
  }

  /**
   * Answers the first argument of the option a character names, with a default value, if any.
   *
   * @param {string} optionChar the character name of the option
   * @param {string} defaultValue the default value
   * @returns {string} the argument, or the default value
   */
  getOptionValueCharWithDefault(optionChar, defaultValue) {
    return this.getOptionValueWithDefault(optionChar, defaultValue);
  }

  /**
   * Answers the first argument of the option a name names, with a supplier of its default value, if any.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @param {function()} defaultValue the supplier of the default value, which may be {@code null}
   * @returns {string} the argument, or the default value
   */
  getOptionValueWithSupplier(option, defaultValue) {
    const answer = this.getOptionValue(option);
    return answer !== null ? answer : get(defaultValue);
  }

  /**
   * Answers the first argument of the option a character names, with a supplier of its default value, if any.
   *
   * @param {string} optionChar the character name of the option
   * @param {function()} defaultValue the supplier of the default value, which may be {@code null}
   * @returns {string} the argument, or the default value
   */
  getOptionValueCharWithSupplier(optionChar, defaultValue) {
    return this.getOptionValueWithSupplier(optionChar, defaultValue);
  }

  /**
   * Answers the array of values the option a name names holds, if any.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @returns {Array<string>} the values, or {@code null}
   */
  getOptionValues(option) {
    if (typeof option === 'string') {
      return this.getOptionValuesOf(this.resolveOption(option));
    }
    if (option instanceof OptionGroup) {
      return option.isSelected() ? this.getOptionValuesOf(option.getSelected()) : null;
    }
    return this.getOptionValuesOf(option);
  }

  /**
   * Answers the array of values the option a character names holds, if any.
   *
   * @param {string} optionChar the character name of the option
   * @returns {Array<string>} the values, or {@code null}
   */
  getOptionValuesChar(optionChar) {
    return this.getOptionValues(optionChar);
  }

  /**
   * Answers the array of values an option holds, if any.
   *
   * @param {Option} option the option, which may be {@code null}
   * @returns {Array<string>} the values, or {@code null}
   */
  getOptionValuesOf(option) {
    if (option === null) {
      return null;
    }
    const values = [];
    for (const processedOption of this.#options) {
      if (processedOption.equals(option)) {
        if (option.isDeprecated()) {
          this.#handleDeprecated(option);
        }
        values.push(...processedOption.getValuesList());
      }
    }
    return values.length === 0 ? null : values;
  }

  /**
   * Answers the value of the option a name names, converted to the type the option names.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @returns {*} the value, or {@code null}
   * @throws {ParseException} when the value does not convert
   */
  getParsedOptionValue(option) {
    if (typeof option === 'string') {
      return this.getParsedOptionValueOf(this.resolveOption(option));
    }
    if (option instanceof OptionGroup) {
      return option.isSelected() ? this.getParsedOptionValueOf(option.getSelected()) : null;
    }
    return this.getParsedOptionValueOf(option);
  }

  /**
   * Answers the value of the option a character names, converted to the type the option names.
   *
   * @param {string} optionChar the character name of the option
   * @returns {*} the value, or {@code null}
   * @throws {ParseException} when the value does not convert
   */
  getParsedOptionValueChar(optionChar) {
    return this.getParsedOptionValue(optionChar);
  }

  /**
   * Answers the value of the option a name names, converted to the type the option names, with a default value.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @param {*} defaultValue the default value
   * @returns {*} the value, or the default value
   * @throws {ParseException} when the value does not convert
   */
  getParsedOptionValueWithDefault(option, defaultValue) {
    return this.getParsedOptionValueWithSupplier(option, () => defaultValue);
  }

  /**
   * Answers the value of the option a character names, converted to the type the option names, with a default
   * value.
   *
   * @param {string} optionChar the character name of the option
   * @param {*} defaultValue the default value
   * @returns {*} the value, or the default value
   * @throws {ParseException} when the value does not convert
   */
  getParsedOptionValueCharWithDefault(optionChar, defaultValue) {
    return this.getParsedOptionValueWithDefault(optionChar, defaultValue);
  }

  /**
   * Answers the value of the option a name names, converted to the type the option names, with a supplier of its
   * default value.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @param {function()} defaultValue the supplier of the default value, which may be {@code null}
   * @returns {*} the value, or the default value
   * @throws {ParseException} when the value does not convert
   */
  getParsedOptionValueWithSupplier(option, defaultValue) {
    if (typeof option === 'string') {
      return this.getParsedOptionValueOfWithSupplier(this.resolveOption(option), defaultValue);
    }
    if (option instanceof OptionGroup) {
      return option.isSelected()
        ? this.getParsedOptionValueOfWithSupplier(option.getSelected(), defaultValue) : get(defaultValue);
    }
    return this.getParsedOptionValueOfWithSupplier(option, defaultValue);
  }

  /**
   * Answers the value of the option a character names, converted to the type the option names, with a supplier of
   * its default value.
   *
   * @param {string} optionChar the character name of the option
   * @param {function()} defaultValue the supplier of the default value, which may be {@code null}
   * @returns {*} the value, or the default value
   * @throws {ParseException} when the value does not convert
   */
  getParsedOptionValueCharWithSupplier(optionChar, defaultValue) {
    return this.getParsedOptionValueWithSupplier(optionChar, defaultValue);
  }

  /**
   * Answers the value of an option, converted to the type the option names.
   *
   * @param {Option} option the option, which may be {@code null}
   * @returns {*} the value, or {@code null}
   * @throws {ParseException} when the value does not convert
   */
  getParsedOptionValueOf(option) {
    return this.getParsedOptionValueOfWithSupplier(option, null);
  }

  /**
   * Answers the value of an option, converted to the type the option names, with a supplier of its default value.
   *
   * @param {Option} option the option, which may be {@code null}
   * @param {function()} defaultValue the supplier of the default value, which may be {@code null}
   * @returns {*} the value, or the default value
   * @throws {ParseException} when the value does not convert
   */
  getParsedOptionValueOfWithSupplier(option, defaultValue) {
    if (option === null) {
      return get(defaultValue);
    }
    const res = this.getOptionValue(option);
    try {
      if (res === null) {
        return get(defaultValue);
      }
      return option.getConverter().apply(res);
    } catch (e) {
      throw ParseException.wrap(e);
    }
  }

  /**
   * Answers the values of the option a name names, converted to the type the option names.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @returns {Array<*>} the values, or {@code null}
   * @throws {ParseException} when a value does not convert
   */
  getParsedOptionValues(option) {
    if (typeof option === 'string') {
      return this.getParsedOptionValuesOf(this.resolveOption(option));
    }
    if (option instanceof OptionGroup) {
      return option.isSelected() ? this.getParsedOptionValuesOf(option.getSelected()) : null;
    }
    return this.getParsedOptionValuesOf(option);
  }

  /**
   * Answers the values of the option a character names, converted to the type the option names.
   *
   * @param {string} optionChar the character name of the option
   * @returns {Array<*>} the values, or {@code null}
   * @throws {ParseException} when a value does not convert
   */
  getParsedOptionValuesChar(optionChar) {
    return this.getParsedOptionValues(optionChar);
  }

  /**
   * Answers the values of the option a name names, converted to the type the option names, with default values.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @param {Array<*>} defaultValue the default values
   * @returns {Array<*>} the values, or the default values
   * @throws {ParseException} when a value does not convert
   */
  getParsedOptionValuesWithDefault(option, defaultValue) {
    return this.getParsedOptionValuesWithSupplier(option, () => defaultValue);
  }

  /**
   * Answers the values of the option a character names, converted to the type the option names, with default
   * values.
   *
   * @param {string} optionChar the character name of the option
   * @param {Array<*>} defaultValue the default values
   * @returns {Array<*>} the values, or the default values
   * @throws {ParseException} when a value does not convert
   */
  getParsedOptionValuesCharWithDefault(optionChar, defaultValue) {
    return this.getParsedOptionValuesWithDefault(optionChar, defaultValue);
  }

  /**
   * Answers the values of the option a name names, converted to the type the option names, with a supplier of
   * their default values.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @param {function()} defaultValue the supplier of the default values, which may be {@code null}
   * @returns {Array<*>} the values, or the default values
   * @throws {ParseException} when a value does not convert
   */
  getParsedOptionValuesWithSupplier(option, defaultValue) {
    if (typeof option === 'string') {
      return this.getParsedOptionValuesOfWithSupplier(this.resolveOption(option), defaultValue);
    }
    if (option instanceof OptionGroup) {
      return option.isSelected()
        ? this.getParsedOptionValuesOfWithSupplier(option.getSelected(), defaultValue) : get(defaultValue);
    }
    return this.getParsedOptionValuesOfWithSupplier(option, defaultValue);
  }

  /**
   * Answers the values of the option a character names, converted to the type the option names, with a supplier of
   * their default values.
   *
   * @param {string} optionChar the character name of the option
   * @param {function()} defaultValue the supplier of the default values, which may be {@code null}
   * @returns {Array<*>} the values, or the default values
   * @throws {ParseException} when a value does not convert
   */
  getParsedOptionValuesCharWithSupplier(optionChar, defaultValue) {
    return this.getParsedOptionValuesWithSupplier(optionChar, defaultValue);
  }

  /**
   * Answers the values of an option, converted to the type the option names.
   *
   * @param {Option} option the option, which may be {@code null}
   * @returns {Array<*>} the values, or {@code null}
   * @throws {ParseException} when a value does not convert
   */
  getParsedOptionValuesOf(option) {
    return this.getParsedOptionValuesOfWithSupplier(option, null);
  }

  /**
   * Answers the values of an option, converted to the type the option names, with a supplier of their default
   * values.
   *
   * @param {Option} option the option, which may be {@code null}
   * @param {function()} defaultValue the supplier of the default values, which may be {@code null}
   * @returns {Array<*>} the values, or the default values
   * @throws {ParseException} when a value does not convert
   */
  getParsedOptionValuesOfWithSupplier(option, defaultValue) {
    if (option === null) {
      return get(defaultValue);
    }
    const values = this.getOptionValuesOf(option);
    if (values === null) {
      return get(defaultValue);
    }
    // the runtime makes an array of the type the option names, whose class the response reports
    const type = option.getType();
    const array = new JArray(type, values.length);
    try {
      for (let i = 0; i < values.length; i++) {
        // the runtime casts each value to the type the option names, which the conversion may miss
        array.set(i, type.cast(option.getConverter().apply(values[i])));
      }
    } catch (e) {
      throw ParseException.wrap(e);
    }
    return array;
  }

  /**
   * Tests whether the option a name names has been set.
   *
   * @param {string|Option|OptionGroup} option the name of the option, the option, or the group it belongs to
   * @returns {boolean} whether the option is set
   */
  hasOption(option) {
    if (typeof option === 'string') {
      return this.hasOptionOf(this.resolveOption(option));
    }
    if (option instanceof OptionGroup) {
      return option.isSelected() && this.hasOptionOf(option.getSelected());
    }
    return this.hasOptionOf(option);
  }

  /**
   * Tests whether the option a character names has been set.
   *
   * @param {string} optionChar the character name of the option
   * @returns {boolean} whether the option is set
   */
  hasOptionChar(optionChar) {
    return this.hasOption(optionChar);
  }

  /**
   * Tests whether an option has been set.
   *
   * @param {Option} option the option, which may be {@code null}
   * @returns {boolean} whether the option is set
   */
  hasOptionOf(option) {
    const result = this.#options.some(processed => processed.equals(option));
    if (result && option.isDeprecated()) {
      this.#handleDeprecated(option);
    }
    return result;
  }

  /**
   * Answers an iterator over the processed options, in the order they were added.
   *
   * @returns {Object} an iterator with {@code hasNext} and {@code next}
   */
  iterator() {
    const options = [...this.#options];
    let index = 0;
    return {
      hasNext() {
        return index < options.length;
      },
      next() {
        return options[index++];
      },
    };
  }

  /**
   * Handles a deprecated option, with the handler the command line keeps.
   *
   * @param {Option} option the deprecated option
   */
  #handleDeprecated(option) {
    if (this.#deprecatedHandler !== null) {
      this.#deprecatedHandler(option);
    }
  }

  /**
   * Answers the processed option a name names, of the options the command line holds.
   *
   * @param {string} optionName the name of the option, which may be {@code null}
   * @returns {Option} the option, or {@code null}
   */
  resolveOption(optionName) {
    const actual = stripLeadingHyphens(optionName);
    if (actual !== null) {
      return this.#options.find(option => actual === option.getOpt() || actual === option.getLongOpt()) || null;
    }
    return null;
  }
}

/**
 * Parses a list of values as properties: the odd values are keys, the even ones their values, and a last value
 * without one is a flag of value {@code "true"}.
 *
 * @param {JavaProperties} props the properties to update
 * @param {Array<string>} values the values to parse
 */
function processPropertiesFromValues(props, values) {
  for (let i = 0; i < values.length; i += 2) {
    props.put(values[i], i + 1 < values.length ? values[i + 1] : 'true');
  }
}

/** The stderr the deprecated conversion prints to, set by the front end to the request's buffer. */
let stderrWriter = text => process.stderr.write(text);

/**
 * Writes the text the deprecated conversion prints, to the writer the front end collects it in.
 *
 * @param {string} text the text
 */
function stderr(text) {
  stderrWriter(text);
}

/**
 * Collects the text the deprecated conversion prints, in the writer the front end sets for a request.
 *
 * @param {function(string)} writer the writer that takes text
 */
export function setStderr(writer) {
  stderrWriter = writer;
}
