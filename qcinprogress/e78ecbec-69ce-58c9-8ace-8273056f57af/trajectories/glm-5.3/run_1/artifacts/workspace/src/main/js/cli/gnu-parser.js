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
 * The deprecated GnuParser, the port of org.apache.commons.cli.GnuParser: long
 * options of the form --foo=value are split into two tokens.
 */

import { Parser } from './parser.js';
import { stripLeadingHyphens, EMPTY_STRING_ARRAY } from './util.js';
import { EQUAL } from './char.js';
import { indexOfEqual } from './default-parser.js';
import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/option-formatter.js';

/**
 * The deprecated GnuParser.
 */
export class GnuParser extends Parser {
    /**
     * Constructs a new instance.
     */
    constructor() {
        super();
    }

    /**
     * Flattens the arguments into atomic option and value tokens.
     * @param {Object} options the Options to parse the arguments by
     * @param {string[]} arguments the arguments that have to be flattened
     * @param {boolean} stopAtNonOption whether to stop flattening at a non option
     * @returns {string[]} a String array of the flattened arguments
     */
    flatten(options, args, stopAtNonOption) {
        const tokens = [];
        let eatTheRest = false;
        for (let i = 0; i < args.length; i++) {
            const arg = args[i];
            if (arg !== null && arg !== undefined) {
                if (DEFAULT_LONG_OPT_PREFIX === arg) {
                    eatTheRest = true;
                    tokens.push(DEFAULT_LONG_OPT_PREFIX);
                } else if (DEFAULT_OPT_PREFIX === arg) {
                    tokens.push(DEFAULT_OPT_PREFIX);
                } else if (arg.startsWith(DEFAULT_OPT_PREFIX)) {
                    const opt = stripLeadingHyphens(arg);
                    if (options.hasOption(opt)) {
                        tokens.push(arg);
                    } else {
                        const equalPos = indexOfEqual(opt);
                        if (equalPos !== -1 && options.hasOption(opt.substring(0, equalPos))) {
                            // the format is --foo=value or -foo=value
                            tokens.push(arg.substring(0, arg.indexOf(EQUAL))); // --foo
                            tokens.push(arg.substring(arg.indexOf(EQUAL) + 1)); // value
                        } else if (options.hasOption(arg.substring(0, 2))) {
                            // the format is a special properties option (-Dproperty=value)
                            tokens.push(arg.substring(0, 2)); // -D
                            tokens.push(arg.substring(2)); // property=value
                        } else {
                            eatTheRest = stopAtNonOption;
                            tokens.push(arg);
                        }
                    }
                } else {
                    tokens.push(arg);
                }
                if (eatTheRest) {
                    for (i++; i < args.length; i++) {
                        tokens.push(args[i]);
                    }
                }
            }
        }
        return tokens;
    }
}
