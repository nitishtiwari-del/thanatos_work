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
 * Thrown when a required option has not been provided.
 *
 * @module
 */

import { ParseException } from './ParseException.js';
import { javaToString } from '../java/values.js';

/**
 * Builds the message from the missing options, which a list prints between brackets.
 *
 * @param {Array<*>} missingOptions the options that are missing, as keys and option groups.
 * @return {string} the message.
 */
function createMessage(missingOptions) {
    return `Missing required option${missingOptions.length === 1 ? '' : 's'}: `
        + missingOptions.map(javaToString).join(', ');
}

/**
 * Thrown when a required option has not been provided.
 */
export class MissingOptionException extends ParseException {
    /**
     * Constructs a new exception for the missing options, or with a message of its own.
     *
     * @param {?string|Array<*>} messageOrOptions the detail message, or the list of missing options and groups.
     */
    constructor(messageOrOptions) {
        if (Array.isArray(messageOrOptions)) {
            super(createMessage(messageOrOptions), 'org.apache.commons.cli.MissingOptionException');
            this.missingOptions = messageOrOptions;
            return;
        }
        super(messageOrOptions, 'org.apache.commons.cli.MissingOptionException');
        this.missingOptions = null;
    }

    /**
     * Gets the list of options or option groups missing in the command line parsed.
     *
     * @return {?Array<*>} the missing options, as option keys and option groups.
     */
    getMissingOptions() {
        return this.missingOptions;
    }
}
