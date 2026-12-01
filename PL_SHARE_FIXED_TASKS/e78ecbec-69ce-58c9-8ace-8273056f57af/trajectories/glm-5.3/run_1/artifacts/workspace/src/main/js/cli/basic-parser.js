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
 * The deprecated BasicParser, the port of org.apache.commons.cli.BasicParser:
 * the arguments are the tokens, nothing is flattened.
 */

import { Parser } from './parser.js';

/**
 * The deprecated BasicParser.
 */
export class BasicParser extends Parser {
    /**
     * Constructs a new instance.
     */
    constructor() {
        super();
    }

    /**
     * Just echoes the arguments.
     * @param {Object} options the Options to parse the arguments by
     * @param {string[]} arguments the arguments that have to be flattened
     * @param {boolean} stopAtNonOption whether to stop flattening at a non option
     * @returns {string[]} the arguments as they are
     */
    flatten(options, args, stopAtNonOption) {
        // just echo the arguments
        return args;
    }
}
