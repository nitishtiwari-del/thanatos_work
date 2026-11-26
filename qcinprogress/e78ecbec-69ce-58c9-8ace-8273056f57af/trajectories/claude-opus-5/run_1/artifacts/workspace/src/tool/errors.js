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
 * The errors of the command itself: a request that breaks the grammar, and the wrapper that carries a library
 * exception out of the part of a request where it may not be reported on its own.
 *
 * @module
 */

import { JavaThrowable } from '../java/errors.js';

/**
 * An error of the front end, which a response names "RequestError".
 */
export class RequestError extends JavaThrowable {
    /**
     * Constructs an error.
     *
     * @param {string} message the message of the error.
     */
    constructor(message) {
        super('RequestError', message);
    }
}

/**
 * A library exception thrown while a spec is built: it makes the request an error response.
 */
export class Wrapped extends Error {
    /**
     * Constructs a wrapper.
     *
     * @param {JavaThrowable} cause the exception to carry.
     */
    constructor(cause) {
        super(cause.toString());
        this.cause = cause;
    }
}
