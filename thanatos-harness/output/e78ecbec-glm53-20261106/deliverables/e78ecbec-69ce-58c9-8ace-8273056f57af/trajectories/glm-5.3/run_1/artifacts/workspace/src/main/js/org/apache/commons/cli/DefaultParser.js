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
 * The default parser of a command line.
 */

import { parseDouble } from '../../../../internal/java/numbers.js';
import { NumberFormatException } from '../../../../internal/java/exceptions.js';
import { EQUAL } from './Util.js';
import { stripLeadingHyphens, stripLeadingAndTrailingQuotes } from './Util.js';
import { AlreadySelectedException, AmbiguousOptionException, MissingArgumentException, MissingOptionException,
  ParseException, UnrecognizedOptionException } from './exceptions.js';
import { Option } from './Option.js';
import { Options } from './Options.js';
import { CommandLine, Builder as CommandLineBuilder,
  deprecatedHandler as defaultDeprecatedHandler } from './CommandLine.js';

/** The action of a parser that meets a token that names no option. */
export const NonOptionAction = {
  /** Parsing continues and the token is ignored. */
  IGNORE: 'IGNORE',
  /** Parsing continues and the token is added to the command line arguments. */
  SKIP: 'SKIP',
  /** Parsing stops and the remaining tokens are added to the command line arguments. */
  STOP: 'STOP',
  /** Parsing stops and an exception is thrown for the token. */
  THROW: 'THROW',
};

/**
 * The index of the first equal sign of a token, or -1 when it has none.
 *
 * @param {string} token the token
 * @returns {number} the index, or -1
 */
function indexOfEqual(token) {
  return token.indexOf(EQUAL);
}

/**
 * Builds a default parser with descriptive methods.
 */
export class Builder {
  #allowPartialMatching = true;
  #stripLeadingAndTrailingQuotes;
  #deprecatedHandler = defaultDeprecatedHandler;

  /**
   * Creates the parser, as the deprecated terminal of the builder does.
   *
   * @returns {DefaultParser} a new parser
   */
  build() {
    return this.get();
  }

  /**
   * Creates the parser.
   *
   * @returns {DefaultParser} a new parser
   */
  get() {
    return new DefaultParser(this.#allowPartialMatching, this.#stripLeadingAndTrailingQuotes,
      this.#deprecatedHandler);
  }

  /**
   * Sets whether partial matching of long options is enabled.
   *
   * @param {boolean} allowPartialMatching whether partial matching is enabled
   * @returns {Builder} this builder
   */
  setAllowPartialMatching(allowPartialMatching) {
    this.#allowPartialMatching = allowPartialMatching;
    return this;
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

  /**
   * Sets whether balanced leading and trailing quotes are stripped from option arguments.
   *
   * @param {boolean|null} strip whether the quotes are stripped
   * @returns {Builder} this builder
   */
  setStripLeadingAndTrailingQuotes(strip) {
    this.#stripLeadingAndTrailingQuotes = strip;
    return this;
  }
}

/**
 * The default parser of a command line.
 */
export class DefaultParser {
  #allowPartialMatching;
  #stripLeadingAndTrailingQuotes;
  #deprecatedHandler;
  cmd;
  options;
  stopAtNonOption;
  nonOptionAction;
  currentToken;
  currentOption;
  skipParsing;
  expectedOpts;

  /**
   * Constructs a parser with the policies it parses with.
   *
   * @param {boolean} allowPartialMatching whether partial matching of long options is enabled
   * @param {boolean|null} stripLeadingAndTrailingQuotes whether balanced quotes are stripped, or the historic
   *        behaviour when {@code null}
   * @param {function(Option)} deprecatedHandler the handler of a deprecated option
   */
  constructor(allowPartialMatching = true, stripLeadingAndTrailingQuotes = null,
    deprecatedHandler = defaultDeprecatedHandler) {
    this.#allowPartialMatching = allowPartialMatching;
    this.#stripLeadingAndTrailingQuotes = stripLeadingAndTrailingQuotes;
    this.#deprecatedHandler = deprecatedHandler;
  }

  /**
   * Answers a builder of a default parser.
   *
   * @returns {Builder} a new builder
   */
  static builder() {
    return new Builder();
  }

  /**
   * Adds a token to the arguments of the command line.
   *
   * @param {string} token the unrecognized option or argument
   */
  addArg(token) {
    this.cmd.addArg(token);
  }

  /**
   * Throws a missing argument exception when the current option did not receive the arguments it expects.
   *
   * @throws {ParseException} when the current option expects an argument it did not receive
   */
  #checkRequiredArgs() {
    if (this.currentOption !== null && this.currentOption !== undefined && this.currentOption.requiresArg()) {
      if (this.#isJavaProperty(this.currentOption.getKey())
        && this.currentOption.getValuesList().length === 1) {
        return;
      }
      throw new MissingArgumentException(this.currentOption);
    }
  }

  /**
   * Throws a missing option exception when a required option has not been provided.
   *
   * @throws {MissingOptionException} when a required option is missing
   */
  checkRequiredOptions() {
    if (this.expectedOpts.length !== 0) {
      throw new MissingOptionException([...this.expectedOpts]);
    }
  }

  /**
   * Answers the longest prefix of a token that is the long name of an option, for a value it holds (-Xmx512m).
   *
   * @param {string} token the token
   * @returns {string} the prefix, or {@code null}
   */
  #getLongPrefix(token) {
    const t = stripLeadingHyphens(token);
    let opt = null;
    for (let i = t.length - 2; i > 1; i--) {
      const prefix = t.substring(0, i);
      if (this.options.hasLongOption(prefix)) {
        opt = prefix;
        break;
      }
    }
    return opt;
  }

  /**
   * Answers the long names of the options a token matches, by the partial matching policy of the parser.
   *
   * @param {string} token the token, which may hold leading dashes
   * @returns {Array<string>} the matching option names, empty when none match
   */
  #getMatchingLongOptions(token) {
    if (this.#allowPartialMatching) {
      return this.options.getMatchingOptions(token);
    }
    const matches = [];
    if (this.options.hasLongOption(token)) {
      matches.push(this.options.getOption(token).getLongOpt());
    }
    return matches;
  }

  /**
   * Handles the short options a token holds, one for each character, until one names no option.
   *
   * @param {string} token the token to burst at the first character that names no option
   * @throws {ParseException} when the token names no option the parser knows
   */
  handleConcatenatedOptions(token) {
    for (let i = 1; i < token.length; i++) {
      const ch = token.charAt(i);
      if (!this.options.hasOption(ch)) {
        this.handleUnknownToken(this.nonOptionAction === NonOptionAction.STOP && i > 1
          ? token.substring(i) : token);
        break;
      }
      this.#handleOption(this.options.getOption(ch));
      if (this.currentOption != null && token.length !== i + 1) {
        // the trail of the token is the argument of the option
        this.currentOption.processValue(this.#stripDefaultOff(token.substring(i + 1)));
        break;
      }
    }
  }

  /**
   * Handles a token that names a long option.
   *
   * @param {string} token the token
   * @throws {ParseException} when the token names no option the parser knows
   */
  #handleLongOption(token) {
    if (indexOfEqual(token) === -1) {
      this.#handleLongOptionWithoutEqual(token);
    } else {
      this.#handleLongOptionWithEqual(token);
    }
  }

  /**
   * Handles a token that names a long option with its value after an equal sign.
   *
   * @param {string} token the token
   * @throws {ParseException} when the token names no option the parser knows
   */
  #handleLongOptionWithEqual(token) {
    const pos = indexOfEqual(token);
    const value = token.substring(pos + 1);
    const opt = token.substring(0, pos);
    const matchingOpts = this.#getMatchingLongOptions(opt);
    if (matchingOpts.length === 0) {
      this.handleUnknownToken(this.currentToken);
    } else if (matchingOpts.length > 1 && !this.options.hasLongOption(opt)) {
      throw new AmbiguousOptionException(opt, matchingOpts);
    } else {
      const key = this.options.hasLongOption(opt) ? opt : matchingOpts[0];
      const option = this.options.getOption(key);
      if (option.acceptsArg()) {
        this.#handleOption(option);
        this.currentOption.processValue(this.#stripDefaultOff(value));
        this.currentOption = null;
      } else {
        this.handleUnknownToken(this.currentToken);
      }
    }
  }

  /**
   * Handles a token that names a long option without a value.
   *
   * @param {string} token the token
   * @throws {ParseException} when the token names no option the parser knows
   */
  #handleLongOptionWithoutEqual(token) {
    const matchingOpts = this.#getMatchingLongOptions(token);
    if (matchingOpts.length === 0) {
      this.handleUnknownToken(this.currentToken);
    } else if (matchingOpts.length > 1 && !this.options.hasLongOption(token)) {
      throw new AmbiguousOptionException(token, matchingOpts);
    } else {
      const key = this.options.hasLongOption(token) ? token : matchingOpts[0];
      this.#handleOption(this.options.getOption(key));
    }
  }

  /**
   * Handles an option: the arguments of the previous one are checked, the required options are updated, and a copy
   * of the option joins the command line.
   *
   * @param {Option} option the option
   * @throws {AlreadySelectedException} when another option of its group is already selected
   */
  #handleOption(option) {
    this.#checkRequiredArgs();
    const copy = option.clone();
    this.#updateRequiredOptions(copy);
    this.cmd.addOption(copy);
    this.currentOption = copy.hasArg() ? copy : null;
  }

  /**
   * Sets the values of the options a set of properties names.
   *
   * @param {JavaProperties} properties the properties to process, which may be {@code null}
   * @throws {ParseException} when a property names an option the parser does not know
   */
  #handleProperties(properties) {
    if (properties === null) {
      return;
    }
    for (const option of properties.propertyNames()) {
      const opt = this.options.getOption(option);
      if (opt === null) {
        throw new UnrecognizedOptionException('Default option wasn\'t defined', option);
      }
      // when the option is part of a group, check whether another option of the group is selected
      const optionGroup = this.options.getOptionGroup(opt);
      const selected = optionGroup !== null && optionGroup.isSelected();
      if (!this.cmd.hasOption(option) && !selected) {
        const value = properties.getProperty(option);
        if (opt.hasArg()) {
          if (opt.isValuesEmpty()) {
            opt.processValue(this.#stripDefaultOff(value));
          }
        } else if (!(equalsIgnoreCase(value, 'yes') || equalsIgnoreCase(value, 'true')
          || equalsIgnoreCase(value, '1'))) {
          // the value is not yes, true or 1, so the option does not join the command line
          continue;
        }
        this.#handleOption(opt);
        this.currentOption = null;
      }
    }
  }

  /**
   * Handles a token that names a short or a long option, or a value.
   *
   * @param {string} hyphenToken the token
   * @throws {ParseException} when the token names no option the parser knows
   */
  #handleShortAndLongOption(hyphenToken) {
    const token = stripLeadingHyphens(hyphenToken);
    const pos = indexOfEqual(token);
    if (token.length === 1) {
      // -S
      if (this.options.hasShortOption(token)) {
        this.#handleOption(this.options.getOption(token));
      } else {
        this.handleUnknownToken(hyphenToken);
      }
    } else if (pos === -1) {
      // the token has no equal sign (-xxx)
      if (this.options.hasShortOption(token)) {
        this.#handleOption(this.options.getOption(token));
      } else if (this.#getMatchingLongOptions(token).length !== 0) {
        // -L or -l
        this.#handleLongOptionWithoutEqual(hyphenToken);
      } else {
        // a long prefix (-Xmx512m)
        const opt = this.#getLongPrefix(token);
        if (opt !== null && this.options.getOption(opt).acceptsArg()) {
          this.#handleOption(this.options.getOption(opt));
          this.currentOption.processValue(this.#stripDefaultOff(token.substring(opt.length)));
          this.currentOption = null;
        } else if (this.#isJavaProperty(token)) {
          // -SV1 (-Dflag)
          this.#handleOption(this.options.getOption(token.substring(0, 1)));
          this.currentOption.processValue(this.#stripDefaultOff(token.substring(1)));
          this.currentOption = null;
        } else {
          // -S1S2S3 or -S1S2V
          this.handleConcatenatedOptions(hyphenToken);
        }
      }
    } else {
      // the token has an equal sign (-xxx=yyy)
      const opt = token.substring(0, pos);
      const value = token.substring(pos + 1);
      if (opt.length === 1) {
        // -S=V
        const option = this.options.getOption(opt);
        if (option !== null && option.acceptsArg()) {
          this.#handleOption(option);
          this.currentOption.processValue(value);
          this.currentOption = null;
        } else {
          this.handleUnknownToken(hyphenToken);
        }
      } else if (this.#isJavaProperty(opt)) {
        // -SV1=V2 (-Dkey=value)
        this.#handleOption(this.options.getOption(opt.substring(0, 1)));
        this.currentOption.processValue(opt.substring(1));
        this.currentOption.processValue(value);
        this.currentOption = null;
      } else {
        // -L=V or -l=V
        this.#handleLongOptionWithEqual(hyphenToken);
      }
    }
  }

  /**
   * Handles a token of a command line.
   *
   * @param {string} token the token, which may be {@code null}
   * @throws {ParseException} when the token names no option the parser knows
   */
  #handleToken(token) {
    if (token !== null) {
      this.currentToken = token;
      if (this.skipParsing) {
        this.addArg(token);
      } else if (token === '--') {
        this.skipParsing = true;
      } else if (this.currentOption != null && this.currentOption.acceptsArg() && this.#isArgument(token)) {
        this.currentOption.processValue(this.#stripDefaultOn(token));
      } else if (token.startsWith('--')) {
        this.#handleLongOption(token);
      } else if (token.startsWith('-') && token !== '-') {
        this.#handleShortAndLongOption(token);
      } else {
        this.handleUnknownToken(token);
      }
      if (this.currentOption != null && !this.currentOption.acceptsArg()) {
        this.currentOption = null;
      }
    }
  }

  /**
   * Handles a token that names no option the parser knows.
   *
   * @param {string} token the token
   * @throws {ParseException} when the parser throws for a token that names no option
   */
  handleUnknownToken(token) {
    if (token.startsWith('-') && token.length > 1 && this.nonOptionAction === NonOptionAction.THROW) {
      throw new UnrecognizedOptionException(`Unrecognized option: ${token}`, token);
    }
    if (!token.startsWith('-') || token === '-' || token.length > 1
      && this.nonOptionAction !== NonOptionAction.IGNORE) {
      this.addArg(token);
    }
    if (this.nonOptionAction === NonOptionAction.STOP) {
      this.skipParsing = true;
    }
  }

  /**
   * Tests whether a token is a valid argument of the current option.
   *
   * @param {string} token the token
   * @returns {boolean} whether the token is an argument
   */
  #isArgument(token) {
    return !this.#isOption(token) || this.#isNegativeNumber(token);
  }

  /**
   * Tests whether a token is a Java-like property (-Dkey=value).
   *
   * @param {string} token the token
   * @returns {boolean} whether the token is a Java-like property
   */
  #isJavaProperty(token) {
    const opt = token.length === 0 ? null : token.substring(0, 1);
    const option = this.options.getOption(opt);
    return option !== null && (option.getArgs() >= 2 || option.getArgs() === Option.UNLIMITED_VALUES);
  }

  /**
   * Tests whether a token looks like a long option.
   *
   * @param {string} token the token
   * @returns {boolean} whether the token looks like a long option
   */
  #isLongOption(token) {
    if (token === null || !token.startsWith('-') || token.length === 1) {
      return false;
    }
    const pos = indexOfEqual(token);
    const t = pos === -1 ? token : token.substring(0, pos);
    if (this.#getMatchingLongOptions(t).length !== 0) {
      // a long or a partially matching long option (--L, -L, --L=V, -L=V, --l, --l=V)
      return true;
    }
    if (this.#getLongPrefix(token) !== null && !token.startsWith('--')) {
      // -LV
      return true;
    }
    return false;
  }

  /**
   * Tests whether a token is a negative number.
   *
   * @param {string} token the token
   * @returns {boolean} whether the token is a negative number
   */
  #isNegativeNumber(token) {
    return isParsableDouble(token);
  }

  /**
   * Tests whether a token looks like an option.
   *
   * @param {string} token the token
   * @returns {boolean} whether the token looks like an option
   */
  #isOption(token) {
    return this.#isLongOption(token) || this.#isShortOption(token);
  }

  /**
   * Tests whether a token looks like a short option.
   *
   * @param {string} token the token
   * @returns {boolean} whether the token looks like a short option
   */
  #isShortOption(token) {
    // short options (-S, -SV, -S=V, -SV1=V2, -S1S2)
    if (token === null || !token.startsWith('-') || token.length === 1) {
      return false;
    }
    // remove the leading "-" and the "=value"
    const pos = indexOfEqual(token);
    const optName = pos === -1 ? token.substring(1) : token.substring(1, pos);
    if (this.options.hasShortOption(optName)) {
      return true;
    }
    // several concatenated short options
    return optName.length !== 0 && this.options.hasShortOption(optName.charAt(0));
  }

  /**
   * Parses the arguments according to the options, the properties and the action for a token that names no option.
   *
   * @param {Options} options the options
   * @param {JavaProperties|null} properties the option name-value pairs, which may be {@code null}
   * @param {string} nonOptionAction the action for a token that names no option, which may be {@code null}
   * @param {Array<string>} argumentList the arguments, which may be {@code null}
   * @returns {CommandLine} the command line
   * @throws {ParseException} when the arguments do not parse
   */
  parseWithOptions(options, properties, nonOptionAction, argumentList) {
    this.options = options;
    this.nonOptionAction = nonOptionAction;
    this.skipParsing = false;
    this.currentOption = null;
    this.expectedOpts = [...options.getRequiredOptions()];
    // clear the data the groups hold
    for (const optionGroup of options.getOptionGroups()) {
      optionGroup.setSelected(null);
    }
    this.cmd = new CommandLineBuilder().setDeprecatedHandler(this.#deprecatedHandler).get();
    if (argumentList !== null) {
      for (const argument of argumentList) {
        this.#handleToken(argument);
      }
    }
    // check the arguments of the last option
    this.#checkRequiredArgs();
    // add the default options
    this.#handleProperties(properties);
    this.checkRequiredOptions();
    return this.cmd;
  }

  /**
   * Parses the arguments according to the options.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments
   * @returns {CommandLine} the command line
   * @throws {ParseException} when the arguments do not parse
   */
  /**
   * Answers a token with its balanced leading and trailing quotes stripped when the parser strips them, or the
   * token itself when it does not and none are set.
   *
   * @param {string} token the token
   * @returns {string} the token
   */
  #stripDefaultOff(token) {
    if (this.#stripLeadingAndTrailingQuotes !== null && this.#stripLeadingAndTrailingQuotes) {
      return stripLeadingAndTrailingQuotes(token);
    }
    return token;
  }

  /**
   * Answers a token with its balanced leading and trailing quotes stripped when the parser strips them or none are
   * set, or the token itself when it does not.
   *
   * @param {string} token the token
   * @returns {string} the token
   */
  #stripDefaultOn(token) {
    if (this.#stripLeadingAndTrailingQuotes === null || this.#stripLeadingAndTrailingQuotes) {
      return stripLeadingAndTrailingQuotes(token);
    }
    return token;
  }

  /**
   * Removes the option or its group from the list of the required elements, and makes the option the selected one
   * of its group.
   *
   * @param {Option} option the option
   * @throws {AlreadySelectedException} when another option of the group is already selected
   */
  #updateRequiredOptions(option) {
    if (option.isRequired()) {
      const key = option.getKey();
      const index = this.expectedOpts.indexOf(key);
      if (index >= 0) {
        this.expectedOpts.splice(index, 1);
      }
    }
    const optionGroup = this.options.getOptionGroup(option);
    if (optionGroup !== null) {
      if (optionGroup.isRequired()) {
        const index = this.expectedOpts.indexOf(optionGroup);
        if (index >= 0) {
          this.expectedOpts.splice(index, 1);
        }
      }
      optionGroup.setSelected(option);
    }
  }

  parse(options, argumentList) {
    return this.parseWithStop(options, argumentList, null);
  }

  /**
   * Parses the arguments according to the options and the properties.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments
   * @param {JavaProperties|null} properties the option name-value pairs
   * @returns {CommandLine} the command line
   * @throws {ParseException} when the arguments do not parse
   */
  parseWithProperties(options, argumentList, properties) {
    return this.parseWithStop(options, argumentList, properties, false);
  }

  /**
   * Parses the arguments according to the options, the properties and whether an unrecognized argument stops the
   * parsing.
   *
   * @param {Options} options the options
   * @param {Array<string>} argumentList the arguments
   * @param {JavaProperties|null} properties the option name-value pairs
   * @param {boolean} stopAtNonOption whether an unrecognized argument stops the parsing
   * @returns {CommandLine} the command line
   * @throws {ParseException} when the arguments do not parse
   */
  parseWithStop(options, argumentList, properties = null, stopAtNonOption = false) {
    return this.parseWithOptions(options, properties,
      stopAtNonOption ? NonOptionAction.STOP : NonOptionAction.THROW, argumentList);
  }
}

/**
 * Answers whether a string equals another one, whatever the case of their letters is.
 *
 * @param {string} value the string
 * @param {string} other the other string
 * @returns {boolean} whether the strings are equal
 */
function equalsIgnoreCase(value, other) {
  return value.toLowerCase() === other.toLowerCase();
}

/**
 * Answers whether a string parses as a double, as the runtime's parser does.
 *
 * @param {string} token the string
 * @returns {boolean} whether the string parses
 */
function isParsableDouble(token) {
  try {
    parseDouble(token);
    return true;
  } catch (e) {
    if (e instanceof NumberFormatException) {
      return false;
    }
    throw e;
  }
}
