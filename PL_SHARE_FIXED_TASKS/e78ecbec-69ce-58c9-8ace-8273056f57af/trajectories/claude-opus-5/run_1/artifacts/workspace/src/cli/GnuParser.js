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
 * The GNU parser, which splits the long options it knows from their values.
 *
 * @deprecated since 1.3, use the {@link DefaultParser} instead.
 * @module
 */

import { DEFAULT_LONG_OPT_PREFIX, DEFAULT_OPT_PREFIX } from '../help/OptionFormatter.js';
import { EQUAL } from './Char.js';
import { Parser } from './Parser.js';
import { indexOfEqual } from './DefaultParser.js';
import { stripLeadingHyphens } from './Util.js';

/**
 * The class GnuParser provides an implementation of the {@link Parser#flatten} method.
 */
export class GnuParser extends Parser {
    /**
     * This flatten method does two things: it stops at the first non option token when {@code stopAtNonOption} is
     * set, and it splits a token the options know only up to its equal sign or its second character.
     *
     * @param {import('./Options.js').Options} options The Options to parse the arguments by.
     * @param {string[]} arguments_ The arguments to be flattened.
     * @param {boolean} stopAtNonOption Specifies whether to stop flattening when a non option is found.
     * @return {string[]} The flattened {@code arguments} String array.
     */
    flatten(options, arguments_, stopAtNonOption) {
        const tokens = [];
        let eatTheRest = false;
        for (let i = 0; i < arguments_.length; i++) {
            const arg = arguments_[i];
            if (arg !== null) {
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
                            tokens.push(arg.substring(0, arg.indexOf(EQUAL)));
                            tokens.push(arg.substring(arg.indexOf(EQUAL) + 1));
                        } else if (options.hasOption(arg.substring(0, 2))) {
                            tokens.push(arg.substring(0, 2));
                            tokens.push(arg.substring(2));
                        } else {
                            eatTheRest = stopAtNonOption;
                            tokens.push(arg);
                        }
                    }
                } else {
                    tokens.push(arg);
                }
                if (eatTheRest) {
                    for (i++; i < arguments_.length; i++) {
                        tokens.push(arguments_[i]);
                    }
                }
            }
        }
        return tokens;
    }
}
