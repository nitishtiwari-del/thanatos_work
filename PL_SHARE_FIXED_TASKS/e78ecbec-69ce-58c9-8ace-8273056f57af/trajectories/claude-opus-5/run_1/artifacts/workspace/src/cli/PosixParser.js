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
 * The POSIX parser, which bursts the short options it knows out of one token.
 *
 * @deprecated since 1.3, use the {@link DefaultParser} instead.
 * @module
 */

import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/OptionFormatter.js';
import { AmbiguousOptionException } from './AmbiguousOptionException.js';
import { Parser, TokenIterator } from './Parser.js';
import { indexOfEqual } from './DefaultParser.js';

/**
 * The class PosixParser provides an implementation of the {@link Parser#flatten} method.
 */
export class PosixParser extends Parser {
    /** Constructs a new instance. */
    constructor() {
        super();
        this.tokens = [];
        this.eatTheRest = false;
        this.currentOption = null;
        this.parsedOptions = null;
    }

    /**
     * Adds the remaining tokens to the processed tokens list.
     *
     * @param {TokenIterator} iter An iterator over the remaining tokens.
     */
    addRemaining(iter) {
        if (this.eatTheRest) {
            this.tokens.push(...iter.remaining());
        }
    }

    /**
     * Breaks {@code token} into its constituent parts using the following algorithm.
     *
     * @param {string} token The current token to be burst.
     * @param {boolean} stopAtNonOption Specifies whether to stop processing at the first non-option encountered.
     */
    burstToken(token, stopAtNonOption) {
        for (let i = 1; i < token.length; i++) {
            const ch = token.charAt(i);
            if (!this.parsedOptions.hasOption(ch)) {
                if (stopAtNonOption) {
                    this.processNonOptionToken(token.substring(i), true);
                } else {
                    this.tokens.push(token);
                }
                break;
            }
            this.tokens.push(DEFAULT_OPT_PREFIX + ch);
            this.currentOption = this.parsedOptions.getOption(ch);
            if (this.currentOption.hasArg() && token.length !== i + 1) {
                this.tokens.push(token.substring(i + 1));
                break;
            }
        }
    }

    /**
     * An implementation of {@link Parser#flatten} that bursts tokens and resolves partial long options.
     *
     * @param {import('./Options.js').Options} options The command line {@link Options}.
     * @param {string[]} arguments_ The command line arguments to be parsed.
     * @param {boolean} stopAtNonOption Specifies whether to stop flattening when an unrecognized option is found.
     * @return {string[]} The flattened {@code arguments} String array.
     */
    flatten(options, arguments_, stopAtNonOption) {
        this.init();
        this.parsedOptions = options;
        const iter = new TokenIterator(arguments_);
        while (iter.hasNext()) {
            const token = iter.next();
            if (token !== null) {
                if (DEFAULT_OPT_PREFIX === token || DEFAULT_LONG_OPT_PREFIX === token) {
                    this.tokens.push(token);
                } else if (token.startsWith(DEFAULT_LONG_OPT_PREFIX)) {
                    const pos = indexOfEqual(token);
                    const opt = pos === -1 ? token : token.substring(0, pos);
                    const matchingOpts = options.getMatchingOptions(opt);
                    if (matchingOpts.length === 0) {
                        this.processNonOptionToken(token, stopAtNonOption);
                    } else if (matchingOpts.length > 1) {
                        throw new AmbiguousOptionException(opt, matchingOpts);
                    } else {
                        this.currentOption = options.getOption(matchingOpts[0]);
                        this.tokens.push(DEFAULT_LONG_OPT_PREFIX + this.currentOption.getLongOpt());
                        if (pos !== -1) {
                            this.tokens.push(token.substring(pos + 1));
                        }
                    }
                } else if (token.startsWith(DEFAULT_OPT_PREFIX)) {
                    if (token.length === 2 || options.hasOption(token)) {
                        this.processOptionToken(token, stopAtNonOption);
                    } else if (options.getMatchingOptions(token).length !== 0) {
                        const matchingOpts = options.getMatchingOptions(token);
                        if (matchingOpts.length > 1) {
                            throw new AmbiguousOptionException(token, matchingOpts);
                        }
                        const opt = options.getOption(matchingOpts[0]);
                        this.processOptionToken(DEFAULT_OPT_PREFIX + opt.getLongOpt(), stopAtNonOption);
                    } else {
                        this.burstToken(token, stopAtNonOption);
                    }
                } else {
                    this.processNonOptionToken(token, stopAtNonOption);
                }
            }
            this.addRemaining(iter);
        }
        return this.tokens;
    }

    /** Resets the members to their initial state. */
    init() {
        this.eatTheRest = false;
        this.tokens.length = 0;
    }

    /**
     * Adds the special token "--" and the current {@code value} to the processed tokens list.
     *
     * @param {string} value The current token.
     * @param {boolean} stopAtNonOption Specifies whether flattening should stop at a non option.
     */
    processNonOptionToken(value, stopAtNonOption) {
        if (stopAtNonOption && (this.currentOption === null || !this.currentOption.hasArg())) {
            this.eatTheRest = true;
            this.tokens.push(DEFAULT_LONG_OPT_PREFIX);
        }
        this.tokens.push(value);
    }

    /**
     * Processes the token, which the options may or may not know.
     *
     * @param {string} token The current option token.
     * @param {boolean} stopAtNonOption Specifies whether flattening should stop at a non option.
     */
    processOptionToken(token, stopAtNonOption) {
        if (stopAtNonOption && !this.parsedOptions.hasOption(token)) {
            this.eatTheRest = true;
        }
        if (this.parsedOptions.hasOption(token)) {
            this.currentOption = this.parsedOptions.getOption(token);
        }
        this.tokens.push(token);
    }
}
