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
 * Exception thrown during parsing signaling an unrecognized option was seen.
 *
 * @module
 */

import { ParseException } from './ParseException.js';

/**
 * Exception thrown during parsing signaling an unrecognized option was seen.
 */
export class UnrecognizedOptionException extends ParseException {
    /**
     * Constructs a new exception with the specified detail message.
     *
     * @param {?string} message the detail message.
     * @param {?string} [option] the unrecognized option.
     * @param {string} [javaClass] the binary name of the Java class of this exception.
     */
    constructor(message, option = null, javaClass = 'org.apache.commons.cli.UnrecognizedOptionException') {
        super(message, javaClass);
        this.option = option;
    }

    /**
     * Gets the unrecognized option.
     *
     * @return {?string} the related option.
     */
    getOption() {
        return this.option;
    }
}
