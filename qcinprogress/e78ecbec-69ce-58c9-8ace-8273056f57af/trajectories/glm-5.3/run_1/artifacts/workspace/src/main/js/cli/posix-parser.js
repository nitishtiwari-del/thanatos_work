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
 * The deprecated PosixParser, the port of org.apache.commons.cli.PosixParser:
 * tokens that look like concatenated short options are burst, and long options
 * are matched with the partial matching of Options.
 */

import { Parser } from './parser.js';
import { AmbiguousOptionException } from './parse-exception.js';
import { stripLeadingHyphens, EMPTY_STRING_ARRAY } from './util.js';
import { EQUAL } from './char.js';
import { indexOfEqual } from './default-parser.js';
import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/option-formatter.js';

/**
 * The deprecated PosixParser.
 */
export class PosixParser extends Parser {
    /**
     * Constructs a new instance.
     */
    constructor() {
        super();
        /** The flattened tokens of one parse. */
        this.tokens = [];
        /** Whether the rest of the arguments are copied verbatim. */
        this.eatTheRest = false;
        /** The option the last token named. */
        this.currentOption = null;
        /** The options of the current parse. */
        this.options = null;
    }

    /**
     * Adds the remaining arguments when a non option stopped the parse.
     * @param {number} index the index the arguments are at
     * @param {string[]} args the arguments
     * @returns {number} the index after the arguments
     */
    addRemaining(index, args) {
        if (this.eatTheRest) {
            while (index < args.length) {
                this.tokens.push(args[index++]);
            }
        }
        return index;
    }

    /**
     * Breaks token into its constituent parts.
     * @param {string} token the token
     * @param {boolean} stopAtNonOption whether to stop at a non option
     */
    burstToken(token, stopAtNonOption) {
        for (let i = 1; i < token.length; i++) {
            const ch = String(token.charAt(i));
            if (!this.options.hasOption(ch)) {
                if (stopAtNonOption) {
                    this.processNonOptionToken(token.substring(i), true);
                } else {
                    this.tokens.push(token);
                }
                break;
            }
            this.tokens.push(DEFAULT_OPT_PREFIX + ch);
            this.currentOption = this.options.getOption(ch);
            if (this.currentOption.hasArg() && token.length !== i + 1) {
                this.tokens.push(token.substring(i + 1));
                break;
            }
        }
    }

    /**
     * Flattens the arguments into atomic option and value tokens.
     * @param {Object} options the Options to parse the arguments by
     * @param {string[]} arguments the arguments that have to be flattened
     * @param {boolean} stopAtNonOption whether to stop flattening at a non option
     * @returns {string[]} a String array of the flattened arguments
     */
    flatten(options, args, stopAtNonOption) {
        this.init();
        this.options = options;
        // an iterator for the command line tokens
        let index = 0;
        // process each command line token
        while (index < args.length) {
            // get the next command line token
            const token = args[index++];
            if (token !== null && token !== undefined) {
                // single or double hyphen
                if (DEFAULT_OPT_PREFIX === token || DEFAULT_LONG_OPT_PREFIX === token) {
                    this.tokens.push(token);
                } else if (token.startsWith(DEFAULT_LONG_OPT_PREFIX)) {
                    // handle long option --foo or --foo=bar
                    const pos = indexOfEqual(token);
                    const opt = pos === -1 ? token : token.substring(0, pos); // --foo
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
                    } else if (options.getMatchingOptions(token).length > 0) {
                        const matchingOpts = options.getMatchingOptions(token);
                        if (matchingOpts.length > 1) {
                            throw new AmbiguousOptionException(token, matchingOpts);
                        }
                        const opt = options.getOption(matchingOpts[0]);
                        this.processOptionToken(DEFAULT_OPT_PREFIX + opt.getLongOpt(), stopAtNonOption);
                    }
                    // requires bursting
                    else {
                        this.burstToken(token, stopAtNonOption);
                    }
                } else {
                    this.processNonOptionToken(token, stopAtNonOption);
                }
            }
            index = this.addRemaining(index, args);
        }
        return [...this.tokens];
    }

    /**
     * Resets the tokens of a parse.
     */
    init() {
        this.eatTheRest = false;
        this.tokens = [];
    }

    /**
     * Processes a token that names no option.
     * @param {string} value the token
     * @param {boolean} stopAtNonOption whether to stop the parse
     */
    processNonOptionToken(value, stopAtNonOption) {
        if (stopAtNonOption && (this.currentOption === null || !this.currentOption.hasArg())) {
            this.eatTheRest = true;
            this.tokens.push(DEFAULT_LONG_OPT_PREFIX);
        }
        this.tokens.push(value);
    }

    /**
     * Processes a token that names an option.
     * @param {string} token the token
     * @param {boolean} stopAtNonOption whether to stop the parse
     */
    processOptionToken(token, stopAtNonOption) {
        if (stopAtNonOption && !this.options.hasOption(token)) {
            this.eatTheRest = true;
        }
        if (this.options.hasOption(token)) {
            this.currentOption = this.options.getOption(token);
        }
        this.tokens.push(token);
    }
}
