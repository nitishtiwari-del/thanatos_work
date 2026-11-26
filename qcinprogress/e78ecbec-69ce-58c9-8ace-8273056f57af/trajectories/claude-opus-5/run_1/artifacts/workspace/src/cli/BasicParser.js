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
 * The basic parser, which passes the arguments through untouched.
 *
 * @deprecated since 1.3, use the {@link DefaultParser} instead.
 * @module
 */

import { Parser } from './Parser.js';

/**
 * The class BasicParser provides a very simple implementation of the {@link Parser#flatten} method.
 */
export class BasicParser extends Parser {
    /**
     * A simple implementation of {@link Parser#flatten}: the arguments pass through unchanged.
     *
     * @param {import('./Options.js').Options} options The command line {@link Options}.
     * @param {string[]} arguments_ The command line arguments to be parsed.
     * @param {boolean} stopAtNonOption Specifies whether to stop flattening when an unrecognized option is found.
     * @return {string[]} The {@code arguments} String array.
     */
    flatten(options, arguments_, stopAtNonOption) {
        void options;
        void stopAtNonOption;
        return arguments_;
    }
}
