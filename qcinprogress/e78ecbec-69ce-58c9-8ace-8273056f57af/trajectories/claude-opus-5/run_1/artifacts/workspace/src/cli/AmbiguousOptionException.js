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
 * Exception thrown when an option can't be identified from a partial name.
 *
 * @module
 */

import { APOS } from './Char.js';
import { UnrecognizedOptionException } from './UnrecognizedOptionException.js';

/**
 * Builds the message for an ambiguous option.
 *
 * @param {string} option the partial option name.
 * @param {string[]} matchingOptions the options matching the name.
 * @return {string} the message.
 */
function createMessage(option, matchingOptions) {
    let buf = `Ambiguous option: '${option}'  (could be: `;
    buf += matchingOptions.map(match => `${APOS}${match}${APOS}`).join(', ');
    return `${buf})`;
}

/**
 * Exception thrown when an option can't be identified from a partial name.
 */
export class AmbiguousOptionException extends UnrecognizedOptionException {
    /**
     * Constructs a new exception with the specified option and matching options.
     *
     * @param {string} option the partial option name.
     * @param {string[]} matchingOptions the options matching the name.
     */
    constructor(option, matchingOptions) {
        super(createMessage(option, matchingOptions), option, 'org.apache.commons.cli.AmbiguousOptionException');
        this.matchingOptions = matchingOptions;
    }

    /**
     * Gets the options matching the partial name.
     *
     * @return {string[]} a collection of options matching the partial name.
     */
    getMatchingOptions() {
        return this.matchingOptions;
    }
}
